//go:build !arm64 && (!amd64 || !amd64.v2)

package p38

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p62.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p101.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p16.Fn261
func Fn261(m *base.Module) int32
//go:linkname Fn262 github.com/goccy/linuxwasm2go/p104.Fn262
func Fn262(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p105.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn372 github.com/goccy/linuxwasm2go/p83.Fn372
func Fn372(m *base.Module, l0 int64)
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p101.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p103.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn499 github.com/goccy/linuxwasm2go/p44.Fn499
func Fn499(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p98.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p82.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn675 github.com/goccy/linuxwasm2go/p104.Fn675
func Fn675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn681 github.com/goccy/linuxwasm2go/p77.Fn681
func Fn681(m *base.Module, l0 int64)
//go:linkname Fn768 github.com/goccy/linuxwasm2go/p94.Fn768
func Fn768(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn769 github.com/goccy/linuxwasm2go/p98.Fn769
func Fn769(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p39.Fn802
func Fn802(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn826 github.com/goccy/linuxwasm2go/p102.Fn826
func Fn826(m *base.Module, l0 int64) int64
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p26.Fn984
func Fn984(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1012 github.com/goccy/linuxwasm2go/p99.Fn1012
func Fn1012(m *base.Module, l0 int64)
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p75.Fn1031
func Fn1031(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p69.Fn1033
func Fn1033(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1035 github.com/goccy/linuxwasm2go/p95.Fn1035
func Fn1035(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1036 github.com/goccy/linuxwasm2go/p104.Fn1036
func Fn1036(m *base.Module, l0 int64) int64
//go:linkname Fn1037 github.com/goccy/linuxwasm2go/p102.Fn1037
func Fn1037(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1039 github.com/goccy/linuxwasm2go/p95.Fn1039
func Fn1039(m *base.Module, l0 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1079 github.com/goccy/linuxwasm2go/p85.Fn1079
func Fn1079(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p105.Fn1109
func Fn1109(m *base.Module, l0 int64) int32
//go:linkname Fn1111 github.com/goccy/linuxwasm2go/p104.Fn1111
func Fn1111(m *base.Module, l0 int64)
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p105.Fn1112
func Fn1112(m *base.Module, l0 int64)
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p104.Fn1114
func Fn1114(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p82.Fn1115
func Fn1115(m *base.Module, l0 int64)
//go:linkname Fn1126 github.com/goccy/linuxwasm2go/p85.Fn1126
func Fn1126(m *base.Module)
//go:linkname Fn1127 github.com/goccy/linuxwasm2go/p103.Fn1127
func Fn1127(m *base.Module) int32
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p93.Fn1128
func Fn1128(m *base.Module)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p104.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1145 github.com/goccy/linuxwasm2go/p93.Fn1145
func Fn1145(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p79.Fn1183
func Fn1183(m *base.Module, l0 int64)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p55.Fn1185
func Fn1185(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1202 github.com/goccy/linuxwasm2go/p86.Fn1202
func Fn1202(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1203 github.com/goccy/linuxwasm2go/p64.Fn1203
func Fn1203(m *base.Module, l0 int64)
//go:linkname Fn1213 github.com/goccy/linuxwasm2go/p104.Fn1213
func Fn1213(m *base.Module)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p104.Fn1214
func Fn1214(m *base.Module)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p87.Fn1222
func Fn1222(m *base.Module, l0 int64) int32
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p49.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p104.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1244 github.com/goccy/linuxwasm2go/p103.Fn1244
func Fn1244(m *base.Module, l0 int64) int64
//go:linkname Fn1298 github.com/goccy/linuxwasm2go/p95.Fn1298
func Fn1298(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p102.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p103.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p88.Fn1365
func Fn1365(m *base.Module, l0 int64) int32
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p64.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p105.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p78.Fn1862
func Fn1862(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1863 github.com/goccy/linuxwasm2go/p82.Fn1863
func Fn1863(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p102.Fn1925
func Fn1925(m *base.Module, l0 int64)
//go:linkname Fn1970 github.com/goccy/linuxwasm2go/p100.Fn1970
func Fn1970(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p100.Fn1973
func Fn1973(m *base.Module, l0 int64) int32
//go:linkname Fn1984 github.com/goccy/linuxwasm2go/p55.Fn1984
func Fn1984(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p86.Fn1988
func Fn1988(m *base.Module, l0 int64)
//go:linkname Fn1993 github.com/goccy/linuxwasm2go/p105.Fn1993
func Fn1993(m *base.Module, l0 int64)
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn1998 github.com/goccy/linuxwasm2go/p105.Fn1998
func Fn1998(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p61.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p43.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2131 github.com/goccy/linuxwasm2go/p102.Fn2131
func Fn2131(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2132 github.com/goccy/linuxwasm2go/p77.Fn2132
func Fn2132(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p31.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2389 github.com/goccy/linuxwasm2go/p48.Fn2389
func Fn2389(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p101.Fn2438
func Fn2438(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p19.Fn2473
func Fn2473(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn2484 github.com/goccy/linuxwasm2go/p105.Fn2484
func Fn2484(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2540 github.com/goccy/linuxwasm2go/p87.Fn2540
func Fn2540(m *base.Module, l0 int64) int32
//go:linkname Fn2580 github.com/goccy/linuxwasm2go/p96.Fn2580
func Fn2580(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2621 github.com/goccy/linuxwasm2go/p100.Fn2621
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p52.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p36.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p69.Fn2695
func Fn2695(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2696 github.com/goccy/linuxwasm2go/p69.Fn2696
func Fn2696(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p90.Fn2706
func Fn2706(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2730 github.com/goccy/linuxwasm2go/p104.Fn2730
func Fn2730(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2733 github.com/goccy/linuxwasm2go/p99.Fn2733
func Fn2733(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2734 github.com/goccy/linuxwasm2go/p104.Fn2734
func Fn2734(m *base.Module, l0 int64)
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p68.Fn2736
func Fn2736(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2737 github.com/goccy/linuxwasm2go/p62.Fn2737
func Fn2737(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p86.Fn2740
func Fn2740(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2743 github.com/goccy/linuxwasm2go/p67.Fn2743
func Fn2743(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p98.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p75.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3026 github.com/goccy/linuxwasm2go/p84.Fn3026
func Fn3026(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3119 github.com/goccy/linuxwasm2go/p89.Fn3119
func Fn3119(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p98.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p100.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p4.Fn3334
func Fn3334(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3337 github.com/goccy/linuxwasm2go/p101.Fn3337
func Fn3337(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p33.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p104.Fn3380
func Fn3380(m *base.Module) int32
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3394 github.com/goccy/linuxwasm2go/p104.Fn3394
func Fn3394(m *base.Module, l0 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3426 github.com/goccy/linuxwasm2go/p66.Fn3426
func Fn3426(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p69.Fn3428
func Fn3428(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p66.Fn3519
func Fn3519(m *base.Module)
//go:linkname Fn3707 github.com/goccy/linuxwasm2go/p74.Fn3707
func Fn3707(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3744 github.com/goccy/linuxwasm2go/p69.Fn3744
func Fn3744(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p97.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3944 github.com/goccy/linuxwasm2go/p72.Fn3944
func Fn3944(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn4184 github.com/goccy/linuxwasm2go/p83.Fn4184
func Fn4184(m *base.Module, l0 int64)
//go:linkname Fn4188 github.com/goccy/linuxwasm2go/p84.Fn4188
func Fn4188(m *base.Module, l0 int64)
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p75.Fn4190
func Fn4190(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p70.Fn4191
func Fn4191(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4193 github.com/goccy/linuxwasm2go/p84.Fn4193
func Fn4193(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4269 github.com/goccy/linuxwasm2go/p70.Fn4269
func Fn4269(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4729 github.com/goccy/linuxwasm2go/p102.Fn4729
func Fn4729(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4872 github.com/goccy/linuxwasm2go/p92.Fn4872
func Fn4872(m *base.Module, l0 int64) int32
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p88.Fn4873
func Fn4873(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p94.Fn4874
func Fn4874(m *base.Module, l0 int64) int32
//go:linkname Fn4875 github.com/goccy/linuxwasm2go/p91.Fn4875
func Fn4875(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4878 github.com/goccy/linuxwasm2go/p93.Fn4878
func Fn4878(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p63.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p56.Fn4890
func Fn4890(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4896 github.com/goccy/linuxwasm2go/p67.Fn4896
func Fn4896(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4899 github.com/goccy/linuxwasm2go/p2.Fn4899
func Fn4899(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p36.Fn4922
func Fn4922(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p55.Fn4985
func Fn4985(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p2.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4991 github.com/goccy/linuxwasm2go/p28.Fn4991
func Fn4991(m *base.Module, l0 int64) int32
//go:linkname Fn5020 github.com/goccy/linuxwasm2go/p56.Fn5020
func Fn5020(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5027 github.com/goccy/linuxwasm2go/p99.Fn5027
func Fn5027(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5029 github.com/goccy/linuxwasm2go/p102.Fn5029
func Fn5029(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5102 github.com/goccy/linuxwasm2go/p27.Fn5102
func Fn5102(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5216 github.com/goccy/linuxwasm2go/p98.Fn5216
func Fn5216(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5321 github.com/goccy/linuxwasm2go/p74.Fn5321
func Fn5321(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p50.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5332 github.com/goccy/linuxwasm2go/p60.Fn5332
func Fn5332(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p84.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5356 github.com/goccy/linuxwasm2go/p93.Fn5356
func Fn5356(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p49.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5365 github.com/goccy/linuxwasm2go/p57.Fn5365
func Fn5365(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5369 github.com/goccy/linuxwasm2go/p105.Fn5369
func Fn5369(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p63.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p102.Fn5419
func Fn5419(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6438 github.com/goccy/linuxwasm2go/p72.Fn6438
func Fn6438(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6486 github.com/goccy/linuxwasm2go/p29.Fn6486
func Fn6486(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6504 github.com/goccy/linuxwasm2go/p76.Fn6504
func Fn6504(m *base.Module, l0 int64)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6667 github.com/goccy/linuxwasm2go/p102.Fn6667
func Fn6667(m *base.Module, l0 int64)
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6727 github.com/goccy/linuxwasm2go/p103.Fn6727
func Fn6727(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6732 github.com/goccy/linuxwasm2go/p102.Fn6732
func Fn6732(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6947 github.com/goccy/linuxwasm2go/p51.Fn6947
func Fn6947(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn7011 github.com/goccy/linuxwasm2go/p60.Fn7011
func Fn7011(m *base.Module, l0 int64)
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p39.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p39.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7386 github.com/goccy/linuxwasm2go/p92.Fn7386
func Fn7386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7387 github.com/goccy/linuxwasm2go/p40.Fn7387
func Fn7387(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p91.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7442 github.com/goccy/linuxwasm2go/p103.Fn7442
func Fn7442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7443 github.com/goccy/linuxwasm2go/p100.Fn7443
func Fn7443(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p104.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p101.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7463 github.com/goccy/linuxwasm2go/p72.Fn7463
func Fn7463(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7476 github.com/goccy/linuxwasm2go/p47.Fn7476
func Fn7476(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7480 github.com/goccy/linuxwasm2go/p95.Fn7480
func Fn7480(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p79.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p49.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7610 github.com/goccy/linuxwasm2go/p88.Fn7610
func Fn7610(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p45.Fn7611
func Fn7611(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7612 github.com/goccy/linuxwasm2go/p102.Fn7612
func Fn7612(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7615 github.com/goccy/linuxwasm2go/p73.Fn7615
func Fn7615(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p78.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p104.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p14.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p105.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p103.Fn8667
func Fn8667(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10186 github.com/goccy/linuxwasm2go/p67.Fn10186
func Fn10186(m *base.Module, l0 int64)
//go:linkname Fn10189 github.com/goccy/linuxwasm2go/p29.Fn10189
func Fn10189(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn10419 github.com/goccy/linuxwasm2go/p88.Fn10419
func Fn10419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10420 github.com/goccy/linuxwasm2go/p105.Fn10420
func Fn10420(m *base.Module, l0 int64)
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10429 github.com/goccy/linuxwasm2go/p86.Fn10429
func Fn10429(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10453 github.com/goccy/linuxwasm2go/p70.Fn10453
func Fn10453(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10470 github.com/goccy/linuxwasm2go/p103.Fn10470
func Fn10470(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p71.Fn10509
func Fn10509(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p93.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10517 github.com/goccy/linuxwasm2go/p96.Fn10517
func Fn10517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10530 github.com/goccy/linuxwasm2go/p49.Fn10530
func Fn10530(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10564 github.com/goccy/linuxwasm2go/p42.Fn10564
func Fn10564(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10596 github.com/goccy/linuxwasm2go/p72.Fn10596
func Fn10596(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn10599 github.com/goccy/linuxwasm2go/p77.Fn10599
func Fn10599(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10606 github.com/goccy/linuxwasm2go/p101.Fn10606
func Fn10606(m *base.Module, l0 int64)
//go:linkname Fn10607 github.com/goccy/linuxwasm2go/p49.Fn10607
func Fn10607(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p15.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10649 github.com/goccy/linuxwasm2go/p85.Fn10649
func Fn10649(m *base.Module, l0 int64) int32
//go:linkname Fn10684 github.com/goccy/linuxwasm2go/p76.Fn10684
func Fn10684(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10713 github.com/goccy/linuxwasm2go/p97.Fn10713
func Fn10713(m *base.Module, l0 int64)
//go:linkname Fn10757 github.com/goccy/linuxwasm2go/p61.Fn10757
func Fn10757(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10787 github.com/goccy/linuxwasm2go/p48.Fn10787
func Fn10787(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10986 github.com/goccy/linuxwasm2go/p63.Fn10986
func Fn10986(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11222 github.com/goccy/linuxwasm2go/p82.Fn11222
func Fn11222(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p102.Fn11456
func Fn11456(m *base.Module, l0 int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p103.Fn11457
func Fn11457(m *base.Module, l0 int64)
//go:linkname Fn11503 github.com/goccy/linuxwasm2go/p97.Fn11503
func Fn11503(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p98.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11770 github.com/goccy/linuxwasm2go/p97.Fn11770
func Fn11770(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12287 github.com/goccy/linuxwasm2go/p17.Fn12287
func Fn12287(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12376 github.com/goccy/linuxwasm2go/p88.Fn12376
func Fn12376(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p99.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12385 github.com/goccy/linuxwasm2go/p73.Fn12385
func Fn12385(m *base.Module, l0 int64)
//go:linkname Fn12388 github.com/goccy/linuxwasm2go/p50.Fn12388
func Fn12388(m *base.Module, l0 int64)
//go:linkname Fn12403 github.com/goccy/linuxwasm2go/p87.Fn12403
func Fn12403(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12492 github.com/goccy/linuxwasm2go/p54.Fn12492
func Fn12492(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32
//go:linkname Fn12494 github.com/goccy/linuxwasm2go/p104.Fn12494
func Fn12494(m *base.Module, l0 int64)
//go:linkname Fn12507 github.com/goccy/linuxwasm2go/p44.Fn12507
func Fn12507(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p24.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12526 github.com/goccy/linuxwasm2go/p70.Fn12526
func Fn12526(m *base.Module, l0 int64)
//go:linkname Fn12579 github.com/goccy/linuxwasm2go/p50.Fn12579
func Fn12579(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13063 github.com/goccy/linuxwasm2go/p65.Fn13063
func Fn13063(m *base.Module, l0 int64) int32
//go:linkname Fn13065 github.com/goccy/linuxwasm2go/p62.Fn13065
func Fn13065(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn13076 github.com/goccy/linuxwasm2go/p67.Fn13076
func Fn13076(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn13096 github.com/goccy/linuxwasm2go/p69.Fn13096
func Fn13096(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13146 github.com/goccy/linuxwasm2go/p98.Fn13146
func Fn13146(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13211 github.com/goccy/linuxwasm2go/p97.Fn13211
func Fn13211(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13239 github.com/goccy/linuxwasm2go/p85.Fn13239
func Fn13239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13241 github.com/goccy/linuxwasm2go/p94.Fn13241
func Fn13241(m *base.Module, l0 int64)
//go:linkname Fn13242 github.com/goccy/linuxwasm2go/p94.Fn13242
func Fn13242(m *base.Module, l0 int64)
//go:linkname Fn13243 github.com/goccy/linuxwasm2go/p63.Fn13243
func Fn13243(m *base.Module, l0 int64)
//go:linkname Fn13244 github.com/goccy/linuxwasm2go/p102.Fn13244
func Fn13244(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13245 github.com/goccy/linuxwasm2go/p100.Fn13245
func Fn13245(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p59.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p102.Fn13248
func Fn13248(m *base.Module, l0 int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p88.Fn13249
func Fn13249(m *base.Module, l0 int64)
//go:linkname Fn13250 github.com/goccy/linuxwasm2go/p98.Fn13250
func Fn13250(m *base.Module, l0 int64)
//go:linkname Fn13255 github.com/goccy/linuxwasm2go/p63.Fn13255
func Fn13255(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p105.Fn13277
func Fn13277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn13442 github.com/goccy/linuxwasm2go/p89.Fn13442
func Fn13442(m *base.Module, l0 int64)
//go:linkname Fn13485 github.com/goccy/linuxwasm2go/p41.Fn13485
func Fn13485(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13527 github.com/goccy/linuxwasm2go/p101.Fn13527
func Fn13527(m *base.Module, l0 int64)
//go:linkname Fn13723 github.com/goccy/linuxwasm2go/p89.Fn13723
func Fn13723(m *base.Module, l0 int64)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p98.Fn14048
func Fn14048(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p102.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14089 github.com/goccy/linuxwasm2go/p102.Fn14089
func Fn14089(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14141 github.com/goccy/linuxwasm2go/p97.Fn14141
func Fn14141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p101.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p105.Fn14435
func Fn14435(m *base.Module, l0 int64)
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p98.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14647 github.com/goccy/linuxwasm2go/p100.Fn14647
func Fn14647(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn15711 github.com/goccy/linuxwasm2go/p75.Fn15711
func Fn15711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
