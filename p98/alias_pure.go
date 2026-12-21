//go:build !arm64 && (!amd64 || !amd64.v2)

package p98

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
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p103.Fn254
func Fn254(m *base.Module, l0 int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p16.Fn261
func Fn261(m *base.Module) int32
//go:linkname Fn262 github.com/goccy/linuxwasm2go/p104.Fn262
func Fn262(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p55.Fn335
func Fn335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn348 github.com/goccy/linuxwasm2go/p103.Fn348
func Fn348(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p99.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p83.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p105.Fn405
func Fn405(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn492 github.com/goccy/linuxwasm2go/p84.Fn492
func Fn492(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p101.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p103.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn499 github.com/goccy/linuxwasm2go/p44.Fn499
func Fn499(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p82.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p100.Fn505
func Fn505(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn506 github.com/goccy/linuxwasm2go/p76.Fn506
func Fn506(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn523 github.com/goccy/linuxwasm2go/p103.Fn523
func Fn523(m *base.Module, l0 int64)
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn525 github.com/goccy/linuxwasm2go/p101.Fn525
func Fn525(m *base.Module, l0 int64)
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn611 github.com/goccy/linuxwasm2go/p101.Fn611
func Fn611(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn675 github.com/goccy/linuxwasm2go/p104.Fn675
func Fn675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn676 github.com/goccy/linuxwasm2go/p90.Fn676
func Fn676(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn680 github.com/goccy/linuxwasm2go/p95.Fn680
func Fn680(m *base.Module, l0 int64)
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p100.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn722 github.com/goccy/linuxwasm2go/p99.Fn722
func Fn722(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p102.Fn723
func Fn723(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn729 github.com/goccy/linuxwasm2go/p91.Fn729
func Fn729(m *base.Module, l0 int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn793 github.com/goccy/linuxwasm2go/p104.Fn793
func Fn793(m *base.Module, l0 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p55.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p26.Fn984
func Fn984(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1002 github.com/goccy/linuxwasm2go/p103.Fn1002
func Fn1002(m *base.Module, l0 int64)
//go:linkname Fn1003 github.com/goccy/linuxwasm2go/p100.Fn1003
func Fn1003(m *base.Module) int64
//go:linkname Fn1004 github.com/goccy/linuxwasm2go/p104.Fn1004
func Fn1004(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1005 github.com/goccy/linuxwasm2go/p99.Fn1005
func Fn1005(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p104.Fn1008
func Fn1008(m *base.Module) int64
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p81.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p105.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p75.Fn1031
func Fn1031(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p69.Fn1033
func Fn1033(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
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
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p105.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p53.Fn1080
func Fn1080(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p105.Fn1109
func Fn1109(m *base.Module, l0 int64) int32
//go:linkname Fn1110 github.com/goccy/linuxwasm2go/p105.Fn1110
func Fn1110(m *base.Module, l0 int64)
//go:linkname Fn1111 github.com/goccy/linuxwasm2go/p104.Fn1111
func Fn1111(m *base.Module, l0 int64)
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p105.Fn1112
func Fn1112(m *base.Module, l0 int64)
//go:linkname Fn1113 github.com/goccy/linuxwasm2go/p41.Fn1113
func Fn1113(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p104.Fn1114
func Fn1114(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p82.Fn1115
func Fn1115(m *base.Module, l0 int64)
//go:linkname Fn1117 github.com/goccy/linuxwasm2go/p100.Fn1117
func Fn1117(m *base.Module, l0 int64) int32
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p104.Fn1120
func Fn1120(m *base.Module, l0 int64) int32
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p97.Fn1123
func Fn1123(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p30.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1125 github.com/goccy/linuxwasm2go/p97.Fn1125
func Fn1125(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1126 github.com/goccy/linuxwasm2go/p85.Fn1126
func Fn1126(m *base.Module)
//go:linkname Fn1127 github.com/goccy/linuxwasm2go/p103.Fn1127
func Fn1127(m *base.Module) int32
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p93.Fn1128
func Fn1128(m *base.Module)
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p96.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1134 github.com/goccy/linuxwasm2go/p101.Fn1134
func Fn1134(m *base.Module, l0 int64) int32
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p104.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p104.Fn1139
func Fn1139(m *base.Module, l0 int64)
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1167 github.com/goccy/linuxwasm2go/p104.Fn1167
func Fn1167(m *base.Module) int32
//go:linkname Fn1168 github.com/goccy/linuxwasm2go/p103.Fn1168
func Fn1168(m *base.Module, l0 int32)
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p79.Fn1183
func Fn1183(m *base.Module, l0 int64)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p55.Fn1185
func Fn1185(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1203 github.com/goccy/linuxwasm2go/p64.Fn1203
func Fn1203(m *base.Module, l0 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1213 github.com/goccy/linuxwasm2go/p104.Fn1213
func Fn1213(m *base.Module)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p104.Fn1214
func Fn1214(m *base.Module)
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p84.Fn1229
func Fn1229(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1230 github.com/goccy/linuxwasm2go/p84.Fn1230
func Fn1230(m *base.Module, l0 int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p89.Fn1241
func Fn1241(m *base.Module, l0 int64) int64
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p104.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1249 github.com/goccy/linuxwasm2go/p105.Fn1249
func Fn1249(m *base.Module, l0 int32) int64
//go:linkname Fn1257 github.com/goccy/linuxwasm2go/p86.Fn1257
func Fn1257(m *base.Module, l0 int64)
//go:linkname Fn1293 github.com/goccy/linuxwasm2go/p96.Fn1293
func Fn1293(m *base.Module, l0 int64) int32
//go:linkname Fn1296 github.com/goccy/linuxwasm2go/p93.Fn1296
func Fn1296(m *base.Module, l0 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p74.Fn1326
func Fn1326(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1348 github.com/goccy/linuxwasm2go/p96.Fn1348
func Fn1348(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p79.Fn1364
func Fn1364(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p88.Fn1365
func Fn1365(m *base.Module, l0 int64) int32
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p87.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p86.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1432 github.com/goccy/linuxwasm2go/p90.Fn1432
func Fn1432(m *base.Module, l0 int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p47.Fn1519
func Fn1519(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p105.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p78.Fn1862
func Fn1862(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1935 github.com/goccy/linuxwasm2go/p10.Fn1935
func Fn1935(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p83.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn2016 github.com/goccy/linuxwasm2go/p69.Fn2016
func Fn2016(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2057 github.com/goccy/linuxwasm2go/p99.Fn2057
func Fn2057(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p88.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p61.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p104.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p56.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2124 github.com/goccy/linuxwasm2go/p64.Fn2124
func Fn2124(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p56.Fn2148
func Fn2148(m *base.Module, l0 int64)
//go:linkname Fn2234 github.com/goccy/linuxwasm2go/p103.Fn2234
func Fn2234(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2255 github.com/goccy/linuxwasm2go/p76.Fn2255
func Fn2255(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p47.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2334 github.com/goccy/linuxwasm2go/p41.Fn2334
func Fn2334(m *base.Module, l0 int64) int32
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2423 github.com/goccy/linuxwasm2go/p26.Fn2423
func Fn2423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2426 github.com/goccy/linuxwasm2go/p97.Fn2426
func Fn2426(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2429 github.com/goccy/linuxwasm2go/p88.Fn2429
func Fn2429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2434 github.com/goccy/linuxwasm2go/p62.Fn2434
func Fn2434(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p77.Fn2467
func Fn2467(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p61.Fn2500
func Fn2500(m *base.Module, l0 int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p67.Fn2564
func Fn2564(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p100.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2648 github.com/goccy/linuxwasm2go/p101.Fn2648
func Fn2648(m *base.Module, l0 int64)
//go:linkname Fn2662 github.com/goccy/linuxwasm2go/p90.Fn2662
func Fn2662(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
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
//go:linkname Fn2890 github.com/goccy/linuxwasm2go/p54.Fn2890
func Fn2890(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2935 github.com/goccy/linuxwasm2go/p81.Fn2935
func Fn2935(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p82.Fn2948
func Fn2948(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p94.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2983 github.com/goccy/linuxwasm2go/p104.Fn2983
func Fn2983(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2990 github.com/goccy/linuxwasm2go/p59.Fn2990
func Fn2990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2994 github.com/goccy/linuxwasm2go/p53.Fn2994
func Fn2994(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p75.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3026 github.com/goccy/linuxwasm2go/p84.Fn3026
func Fn3026(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3040 github.com/goccy/linuxwasm2go/p101.Fn3040
func Fn3040(m *base.Module, l0 int64)
//go:linkname Fn3041 github.com/goccy/linuxwasm2go/p97.Fn3041
func Fn3041(m *base.Module, l0 int64)
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p97.Fn3042
func Fn3042(m *base.Module, l0 int64)
//go:linkname Fn3044 github.com/goccy/linuxwasm2go/p48.Fn3044
func Fn3044(m *base.Module, l0 int64)
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p69.Fn3052
func Fn3052(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3073 github.com/goccy/linuxwasm2go/p94.Fn3073
func Fn3073(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3078 github.com/goccy/linuxwasm2go/p80.Fn3078
func Fn3078(m *base.Module, l0 int64) int32
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p100.Fn3171
func Fn3171(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3187 github.com/goccy/linuxwasm2go/p73.Fn3187
func Fn3187(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3232 github.com/goccy/linuxwasm2go/p26.Fn3232
func Fn3232(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p4.Fn3334
func Fn3334(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3337 github.com/goccy/linuxwasm2go/p101.Fn3337
func Fn3337(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3341 github.com/goccy/linuxwasm2go/p70.Fn3341
func Fn3341(m *base.Module, l0 int64) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p42.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p33.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3372 github.com/goccy/linuxwasm2go/p96.Fn3372
func Fn3372(m *base.Module, l0 int64)
//go:linkname Fn3375 github.com/goccy/linuxwasm2go/p103.Fn3375
func Fn3375(m *base.Module, l0 int64)
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p104.Fn3380
func Fn3380(m *base.Module) int32
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p102.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3387 github.com/goccy/linuxwasm2go/p90.Fn3387
func Fn3387(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3394 github.com/goccy/linuxwasm2go/p104.Fn3394
func Fn3394(m *base.Module, l0 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3401 github.com/goccy/linuxwasm2go/p82.Fn3401
func Fn3401(m *base.Module, l0 int64)
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p72.Fn3451
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p104.Fn3456
func Fn3456(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p99.Fn3505
func Fn3505(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p40.Fn3614
func Fn3614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p86.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p66.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3625 github.com/goccy/linuxwasm2go/p69.Fn3625
func Fn3625(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3674 github.com/goccy/linuxwasm2go/p102.Fn3674
func Fn3674(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3688 github.com/goccy/linuxwasm2go/p102.Fn3688
func Fn3688(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p74.Fn3705
func Fn3705(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3729 github.com/goccy/linuxwasm2go/p81.Fn3729
func Fn3729(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3739 github.com/goccy/linuxwasm2go/p54.Fn3739
func Fn3739(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3771 github.com/goccy/linuxwasm2go/p82.Fn3771
func Fn3771(m *base.Module, l0 int64) int32
//go:linkname Fn3802 github.com/goccy/linuxwasm2go/p89.Fn3802
func Fn3802(m *base.Module, l0 int64)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3928 github.com/goccy/linuxwasm2go/p104.Fn3928
func Fn3928(m *base.Module, l0 int64)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3937 github.com/goccy/linuxwasm2go/p99.Fn3937
func Fn3937(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p97.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3973 github.com/goccy/linuxwasm2go/p105.Fn3973
func Fn3973(m *base.Module, l0 int64) int32
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p70.Fn4020
func Fn4020(m *base.Module, l0 int64)
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p56.Fn4021
func Fn4021(m *base.Module, l0 int64)
//go:linkname Fn4024 github.com/goccy/linuxwasm2go/p96.Fn4024
func Fn4024(m *base.Module, l0 int64)
//go:linkname Fn4025 github.com/goccy/linuxwasm2go/p103.Fn4025
func Fn4025(m *base.Module, l0 int64)
//go:linkname Fn4028 github.com/goccy/linuxwasm2go/p71.Fn4028
func Fn4028(m *base.Module, l0 int64)
//go:linkname Fn4030 github.com/goccy/linuxwasm2go/p85.Fn4030
func Fn4030(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p33.Fn4087
func Fn4087(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn4201 github.com/goccy/linuxwasm2go/p86.Fn4201
func Fn4201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4301 github.com/goccy/linuxwasm2go/p68.Fn4301
func Fn4301(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4305 github.com/goccy/linuxwasm2go/p84.Fn4305
func Fn4305(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4311 github.com/goccy/linuxwasm2go/p63.Fn4311
func Fn4311(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4344 github.com/goccy/linuxwasm2go/p69.Fn4344
func Fn4344(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p104.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p101.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p103.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4708 github.com/goccy/linuxwasm2go/p102.Fn4708
func Fn4708(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p93.Fn4730
func Fn4730(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4733 github.com/goccy/linuxwasm2go/p104.Fn4733
func Fn4733(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4734 github.com/goccy/linuxwasm2go/p104.Fn4734
func Fn4734(m *base.Module, l0 int64)
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p22.Fn5035
func Fn5035(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p32.Fn5352
func Fn5352(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5355 github.com/goccy/linuxwasm2go/p73.Fn5355
func Fn5355(m *base.Module, l0 int64)
//go:linkname Fn5761 github.com/goccy/linuxwasm2go/p18.Fn5761
func Fn5761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5851 github.com/goccy/linuxwasm2go/p43.Fn5851
func Fn5851(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5881 github.com/goccy/linuxwasm2go/p47.Fn5881
func Fn5881(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6022 github.com/goccy/linuxwasm2go/p95.Fn6022
func Fn6022(m *base.Module, l0 int64)
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p40.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6120 github.com/goccy/linuxwasm2go/p44.Fn6120
func Fn6120(m *base.Module, l0 int64) int32
//go:linkname Fn6126 github.com/goccy/linuxwasm2go/p104.Fn6126
func Fn6126(m *base.Module, l0 int64) int32
//go:linkname Fn6128 github.com/goccy/linuxwasm2go/p104.Fn6128
func Fn6128(m *base.Module, l0 int64)
//go:linkname Fn6130 github.com/goccy/linuxwasm2go/p104.Fn6130
func Fn6130(m *base.Module, l0 int64) int64
//go:linkname Fn6140 github.com/goccy/linuxwasm2go/p104.Fn6140
func Fn6140(m *base.Module, l0 int64) int64
//go:linkname Fn6142 github.com/goccy/linuxwasm2go/p102.Fn6142
func Fn6142(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6145 github.com/goccy/linuxwasm2go/p80.Fn6145
func Fn6145(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p104.Fn6146
func Fn6146(m *base.Module, l0 int64) int64
//go:linkname Fn6150 github.com/goccy/linuxwasm2go/p105.Fn6150
func Fn6150(m *base.Module, l0 int64) int64
//go:linkname Fn6169 github.com/goccy/linuxwasm2go/p81.Fn6169
func Fn6169(m *base.Module, l0 int64)
//go:linkname Fn6227 github.com/goccy/linuxwasm2go/p77.Fn6227
func Fn6227(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6260 github.com/goccy/linuxwasm2go/p94.Fn6260
func Fn6260(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6286 github.com/goccy/linuxwasm2go/p105.Fn6286
func Fn6286(m *base.Module, l0 int64) int32
//go:linkname Fn6338 github.com/goccy/linuxwasm2go/p64.Fn6338
func Fn6338(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn6374 github.com/goccy/linuxwasm2go/p70.Fn6374
func Fn6374(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6460 github.com/goccy/linuxwasm2go/p55.Fn6460
func Fn6460(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6521 github.com/goccy/linuxwasm2go/p104.Fn6521
func Fn6521(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6566 github.com/goccy/linuxwasm2go/p93.Fn6566
func Fn6566(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6668 github.com/goccy/linuxwasm2go/p102.Fn6668
func Fn6668(m *base.Module, l0 int64)
//go:linkname Fn6669 github.com/goccy/linuxwasm2go/p103.Fn6669
func Fn6669(m *base.Module, l0 int64) int32
//go:linkname Fn6670 github.com/goccy/linuxwasm2go/p102.Fn6670
func Fn6670(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6711 github.com/goccy/linuxwasm2go/p102.Fn6711
func Fn6711(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn6712 github.com/goccy/linuxwasm2go/p103.Fn6712
func Fn6712(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6734 github.com/goccy/linuxwasm2go/p102.Fn6734
func Fn6734(m *base.Module, l0 int64)
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p104.Fn6760
func Fn6760(m *base.Module, l0 int64)
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p12.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6895 github.com/goccy/linuxwasm2go/p104.Fn6895
func Fn6895(m *base.Module, l0 int64) int32
//go:linkname Fn6914 github.com/goccy/linuxwasm2go/p94.Fn6914
func Fn6914(m *base.Module, l0 int64)
//go:linkname Fn6950 github.com/goccy/linuxwasm2go/p88.Fn6950
func Fn6950(m *base.Module, l0 int64)
//go:linkname Fn6956 github.com/goccy/linuxwasm2go/p81.Fn6956
func Fn6956(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6968 github.com/goccy/linuxwasm2go/p81.Fn6968
func Fn6968(m *base.Module, l0 int64)
//go:linkname Fn6999 github.com/goccy/linuxwasm2go/p103.Fn6999
func Fn6999(m *base.Module, l0 int32) int32
//go:linkname Fn7119 github.com/goccy/linuxwasm2go/p81.Fn7119
func Fn7119(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn7226 github.com/goccy/linuxwasm2go/p100.Fn7226
func Fn7226(m *base.Module, l0 int64)
//go:linkname Fn7239 github.com/goccy/linuxwasm2go/p104.Fn7239
func Fn7239(m *base.Module, l0 int64)
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p100.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7431 github.com/goccy/linuxwasm2go/p75.Fn7431
func Fn7431(m *base.Module, l0 int64)
//go:linkname Fn7432 github.com/goccy/linuxwasm2go/p72.Fn7432
func Fn7432(m *base.Module, l0 int64) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7454 github.com/goccy/linuxwasm2go/p104.Fn7454
func Fn7454(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p104.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p101.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7469 github.com/goccy/linuxwasm2go/p99.Fn7469
func Fn7469(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p99.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7480 github.com/goccy/linuxwasm2go/p95.Fn7480
func Fn7480(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7518 github.com/goccy/linuxwasm2go/p63.Fn7518
func Fn7518(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p83.Fn7590
func Fn7590(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7610 github.com/goccy/linuxwasm2go/p88.Fn7610
func Fn7610(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p100.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn7759 github.com/goccy/linuxwasm2go/p63.Fn7759
func Fn7759(m *base.Module, l0 int64) int64
//go:linkname Fn7792 github.com/goccy/linuxwasm2go/p70.Fn7792
func Fn7792(m *base.Module, l0 int64) int64
//go:linkname Fn7828 github.com/goccy/linuxwasm2go/p103.Fn7828
func Fn7828(m *base.Module, l0 int64) int32
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p102.Fn7830
func Fn7830(m *base.Module, l0 int64)
//go:linkname Fn7842 github.com/goccy/linuxwasm2go/p101.Fn7842
func Fn7842(m *base.Module, l0 int64) int64
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p78.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8112 github.com/goccy/linuxwasm2go/p105.Fn8112
func Fn8112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8157 github.com/goccy/linuxwasm2go/p20.Fn8157
func Fn8157(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p92.Fn8215
func Fn8215(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8227 github.com/goccy/linuxwasm2go/p104.Fn8227
func Fn8227(m *base.Module, l0 int64)
//go:linkname Fn8229 github.com/goccy/linuxwasm2go/p101.Fn8229
func Fn8229(m *base.Module, l0 int64)
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p99.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8419 github.com/goccy/linuxwasm2go/p90.Fn8419
func Fn8419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8463 github.com/goccy/linuxwasm2go/p37.Fn8463
func Fn8463(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p49.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p85.Fn8653
func Fn8653(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p105.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p105.Fn8693
func Fn8693(m *base.Module, l0 int64)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p104.Fn8699
func Fn8699(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p103.Fn8700
func Fn8700(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8774 github.com/goccy/linuxwasm2go/p14.Fn8774
func Fn8774(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8990 github.com/goccy/linuxwasm2go/p90.Fn8990
func Fn8990(m *base.Module, l0 int64)
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p93.Fn9024
func Fn9024(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn9028 github.com/goccy/linuxwasm2go/p103.Fn9028
func Fn9028(m *base.Module, l0 int64)
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9226 github.com/goccy/linuxwasm2go/p63.Fn9226
func Fn9226(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9319 github.com/goccy/linuxwasm2go/p101.Fn9319
func Fn9319(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn9320 github.com/goccy/linuxwasm2go/p102.Fn9320
func Fn9320(m *base.Module, l0 int64)
//go:linkname Fn9321 github.com/goccy/linuxwasm2go/p21.Fn9321
func Fn9321(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9323 github.com/goccy/linuxwasm2go/p96.Fn9323
func Fn9323(m *base.Module, l0 int64)
//go:linkname Fn9326 github.com/goccy/linuxwasm2go/p78.Fn9326
func Fn9326(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn9348 github.com/goccy/linuxwasm2go/p37.Fn9348
func Fn9348(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9476 github.com/goccy/linuxwasm2go/p66.Fn9476
func Fn9476(m *base.Module, l0 int64) int32
//go:linkname Fn9756 github.com/goccy/linuxwasm2go/p104.Fn9756
func Fn9756(m *base.Module, l0 int64) int64
//go:linkname Fn9780 github.com/goccy/linuxwasm2go/p51.Fn9780
func Fn9780(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9948 github.com/goccy/linuxwasm2go/p102.Fn9948
func Fn9948(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9961 github.com/goccy/linuxwasm2go/p104.Fn9961
func Fn9961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10144 github.com/goccy/linuxwasm2go/p90.Fn10144
func Fn10144(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10185 github.com/goccy/linuxwasm2go/p97.Fn10185
func Fn10185(m *base.Module, l0 int64)
//go:linkname Fn10236 github.com/goccy/linuxwasm2go/p93.Fn10236
func Fn10236(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10245 github.com/goccy/linuxwasm2go/p58.Fn10245
func Fn10245(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10358 github.com/goccy/linuxwasm2go/p104.Fn10358
func Fn10358(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn10390 github.com/goccy/linuxwasm2go/p65.Fn10390
func Fn10390(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10419 github.com/goccy/linuxwasm2go/p88.Fn10419
func Fn10419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10429 github.com/goccy/linuxwasm2go/p86.Fn10429
func Fn10429(m *base.Module, l0 int64)
//go:linkname Fn10431 github.com/goccy/linuxwasm2go/p16.Fn10431
func Fn10431(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10487 github.com/goccy/linuxwasm2go/p53.Fn10487
func Fn10487(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p93.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10519 github.com/goccy/linuxwasm2go/p41.Fn10519
func Fn10519(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p47.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p102.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10561 github.com/goccy/linuxwasm2go/p101.Fn10561
func Fn10561(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p76.Fn10634
func Fn10634(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p15.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10665 github.com/goccy/linuxwasm2go/p104.Fn10665
func Fn10665(m *base.Module)
//go:linkname Fn10683 github.com/goccy/linuxwasm2go/p103.Fn10683
func Fn10683(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10691 github.com/goccy/linuxwasm2go/p91.Fn10691
func Fn10691(m *base.Module, l0 int64)
//go:linkname Fn10693 github.com/goccy/linuxwasm2go/p100.Fn10693
func Fn10693(m *base.Module, l0 int64) int64
//go:linkname Fn10694 github.com/goccy/linuxwasm2go/p29.Fn10694
func Fn10694(m *base.Module, l0 int64) int32
//go:linkname Fn10696 github.com/goccy/linuxwasm2go/p79.Fn10696
func Fn10696(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10697 github.com/goccy/linuxwasm2go/p93.Fn10697
func Fn10697(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10743 github.com/goccy/linuxwasm2go/p66.Fn10743
func Fn10743(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10746 github.com/goccy/linuxwasm2go/p81.Fn10746
func Fn10746(m *base.Module, l0 int64)
//go:linkname Fn10748 github.com/goccy/linuxwasm2go/p66.Fn10748
func Fn10748(m *base.Module, l0 int64)
//go:linkname Fn10783 github.com/goccy/linuxwasm2go/p29.Fn10783
func Fn10783(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10851 github.com/goccy/linuxwasm2go/p105.Fn10851
func Fn10851(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10857 github.com/goccy/linuxwasm2go/p74.Fn10857
func Fn10857(m *base.Module, l0 int64)
//go:linkname Fn10858 github.com/goccy/linuxwasm2go/p51.Fn10858
func Fn10858(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10917 github.com/goccy/linuxwasm2go/p78.Fn10917
func Fn10917(m *base.Module, l0 int64)
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p103.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10921 github.com/goccy/linuxwasm2go/p105.Fn10921
func Fn10921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn11076 github.com/goccy/linuxwasm2go/p52.Fn11076
func Fn11076(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11390 github.com/goccy/linuxwasm2go/p85.Fn11390
func Fn11390(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11393 github.com/goccy/linuxwasm2go/p77.Fn11393
func Fn11393(m *base.Module, l0 int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p102.Fn11456
func Fn11456(m *base.Module, l0 int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p103.Fn11457
func Fn11457(m *base.Module, l0 int64)
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p62.Fn11500
func Fn11500(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11505 github.com/goccy/linuxwasm2go/p42.Fn11505
func Fn11505(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p101.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11514 github.com/goccy/linuxwasm2go/p71.Fn11514
func Fn11514(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11583 github.com/goccy/linuxwasm2go/p87.Fn11583
func Fn11583(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11594 github.com/goccy/linuxwasm2go/p82.Fn11594
func Fn11594(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11599 github.com/goccy/linuxwasm2go/p88.Fn11599
func Fn11599(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11727 github.com/goccy/linuxwasm2go/p72.Fn11727
func Fn11727(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11738 github.com/goccy/linuxwasm2go/p3.Fn11738
func Fn11738(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11761 github.com/goccy/linuxwasm2go/p44.Fn11761
func Fn11761(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11773 github.com/goccy/linuxwasm2go/p74.Fn11773
func Fn11773(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p90.Fn11780
func Fn11780(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p90.Fn11784
func Fn11784(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11870 github.com/goccy/linuxwasm2go/p66.Fn11870
func Fn11870(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12120 github.com/goccy/linuxwasm2go/p57.Fn12120
func Fn12120(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn12122 github.com/goccy/linuxwasm2go/p67.Fn12122
func Fn12122(m *base.Module, l0 int64) int64
//go:linkname Fn12323 github.com/goccy/linuxwasm2go/p39.Fn12323
func Fn12323(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p20.Fn12335
func Fn12335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn12440 github.com/goccy/linuxwasm2go/p89.Fn12440
func Fn12440(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p87.Fn12497
func Fn12497(m *base.Module, l0 int64)
//go:linkname Fn12654 github.com/goccy/linuxwasm2go/p51.Fn12654
func Fn12654(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12756 github.com/goccy/linuxwasm2go/p77.Fn12756
func Fn12756(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32
//go:linkname Fn12862 github.com/goccy/linuxwasm2go/p83.Fn12862
func Fn12862(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12881 github.com/goccy/linuxwasm2go/p50.Fn12881
func Fn12881(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn12898 github.com/goccy/linuxwasm2go/p19.Fn12898
func Fn12898(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12912 github.com/goccy/linuxwasm2go/p105.Fn12912
func Fn12912(m *base.Module, l0 int64)
//go:linkname Fn13056 github.com/goccy/linuxwasm2go/p72.Fn13056
func Fn13056(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn13177 github.com/goccy/linuxwasm2go/p101.Fn13177
func Fn13177(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p89.Fn13200
func Fn13200(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13201 github.com/goccy/linuxwasm2go/p68.Fn13201
func Fn13201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13225 github.com/goccy/linuxwasm2go/p56.Fn13225
func Fn13225(m *base.Module, l0 int64)
//go:linkname Fn13239 github.com/goccy/linuxwasm2go/p85.Fn13239
func Fn13239(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn13274 github.com/goccy/linuxwasm2go/p92.Fn13274
func Fn13274(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn13275 github.com/goccy/linuxwasm2go/p63.Fn13275
func Fn13275(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p105.Fn13277
func Fn13277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn13281 github.com/goccy/linuxwasm2go/p51.Fn13281
func Fn13281(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p105.Fn13925
func Fn13925(m *base.Module, l0 int64) int32
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p69.Fn13957
func Fn13957(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p66.Fn14049
func Fn14049(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14096 github.com/goccy/linuxwasm2go/p94.Fn14096
func Fn14096(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p94.Fn14119
func Fn14119(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14143 github.com/goccy/linuxwasm2go/p94.Fn14143
func Fn14143(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p94.Fn14285
func Fn14285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14313 github.com/goccy/linuxwasm2go/p84.Fn14313
func Fn14313(m *base.Module, l0 int64)
//go:linkname Fn14388 github.com/goccy/linuxwasm2go/p50.Fn14388
func Fn14388(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p44.Fn14437
func Fn14437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p93.Fn14442
func Fn14442(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p103.Fn14455
func Fn14455(m *base.Module, l0 int64)
//go:linkname Fn14456 github.com/goccy/linuxwasm2go/p91.Fn14456
func Fn14456(m *base.Module, l0 int64) int64
//go:linkname Fn14459 github.com/goccy/linuxwasm2go/p104.Fn14459
func Fn14459(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14496 github.com/goccy/linuxwasm2go/p79.Fn14496
func Fn14496(m *base.Module, l0 int64) int64
//go:linkname Fn14517 github.com/goccy/linuxwasm2go/p103.Fn14517
func Fn14517(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p81.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14552 github.com/goccy/linuxwasm2go/p42.Fn14552
func Fn14552(m *base.Module, l0 int64) int64
//go:linkname Fn14555 github.com/goccy/linuxwasm2go/p102.Fn14555
func Fn14555(m *base.Module, l0 int64) int64
//go:linkname Fn14556 github.com/goccy/linuxwasm2go/p104.Fn14556
func Fn14556(m *base.Module, l0 int64) int64
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p64.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14560 github.com/goccy/linuxwasm2go/p64.Fn14560
func Fn14560(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14591 github.com/goccy/linuxwasm2go/p100.Fn14591
func Fn14591(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn14593 github.com/goccy/linuxwasm2go/p82.Fn14593
func Fn14593(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14607 github.com/goccy/linuxwasm2go/p104.Fn14607
func Fn14607(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14610 github.com/goccy/linuxwasm2go/p104.Fn14610
func Fn14610(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14639 github.com/goccy/linuxwasm2go/p65.Fn14639
func Fn14639(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn14641 github.com/goccy/linuxwasm2go/p77.Fn14641
func Fn14641(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p67.Fn15730
func Fn15730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
