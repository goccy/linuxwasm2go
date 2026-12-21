//go:build !arm64 && (!amd64 || !amd64.v2)

package p90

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
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p56.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p95.Fn226
func Fn226(m *base.Module, l0 int64)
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
//go:linkname Fn329 github.com/goccy/linuxwasm2go/p75.Fn329
func Fn329(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p55.Fn335
func Fn335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p99.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn366 github.com/goccy/linuxwasm2go/p105.Fn366
func Fn366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p85.Fn398
func Fn398(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p98.Fn496
func Fn496(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p101.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p103.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p98.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p82.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p105.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn675 github.com/goccy/linuxwasm2go/p104.Fn675
func Fn675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn681 github.com/goccy/linuxwasm2go/p77.Fn681
func Fn681(m *base.Module, l0 int64)
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p92.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn729 github.com/goccy/linuxwasm2go/p91.Fn729
func Fn729(m *base.Module, l0 int64)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p99.Fn781
func Fn781(m *base.Module, l0 int32) int32
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn819 github.com/goccy/linuxwasm2go/p64.Fn819
func Fn819(m *base.Module, l0 int64)
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p92.Fn820
func Fn820(m *base.Module, l0 int64) int64
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p81.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p105.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p99.Fn1029
func Fn1029(m *base.Module, l0 int64, l1 int64, l2 int32)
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
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p105.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1091 github.com/goccy/linuxwasm2go/p65.Fn1091
func Fn1091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn1092 github.com/goccy/linuxwasm2go/p69.Fn1092
func Fn1092(m *base.Module, l0 int64)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p105.Fn1109
func Fn1109(m *base.Module, l0 int64) int32
//go:linkname Fn1110 github.com/goccy/linuxwasm2go/p105.Fn1110
func Fn1110(m *base.Module, l0 int64)
//go:linkname Fn1111 github.com/goccy/linuxwasm2go/p104.Fn1111
func Fn1111(m *base.Module, l0 int64)
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p105.Fn1112
func Fn1112(m *base.Module, l0 int64)
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p104.Fn1114
func Fn1114(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p82.Fn1115
func Fn1115(m *base.Module, l0 int64)
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p104.Fn1120
func Fn1120(m *base.Module, l0 int64) int32
//go:linkname Fn1127 github.com/goccy/linuxwasm2go/p103.Fn1127
func Fn1127(m *base.Module) int32
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p93.Fn1128
func Fn1128(m *base.Module)
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p96.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1133 github.com/goccy/linuxwasm2go/p95.Fn1133
func Fn1133(m *base.Module, l0 int64) int32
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
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1213 github.com/goccy/linuxwasm2go/p104.Fn1213
func Fn1213(m *base.Module)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p104.Fn1214
func Fn1214(m *base.Module)
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p104.Fn1215
func Fn1215(m *base.Module) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p105.Fn1225
func Fn1225(m *base.Module) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p84.Fn1229
func Fn1229(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1230 github.com/goccy/linuxwasm2go/p84.Fn1230
func Fn1230(m *base.Module, l0 int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p49.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p89.Fn1241
func Fn1241(m *base.Module, l0 int64) int64
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p104.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p84.Fn1300
func Fn1300(m *base.Module)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p100.Fn1340
func Fn1340(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p87.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1385 github.com/goccy/linuxwasm2go/p101.Fn1385
func Fn1385(m *base.Module, l0 int32) int64
//go:linkname Fn1386 github.com/goccy/linuxwasm2go/p103.Fn1386
func Fn1386(m *base.Module)
//go:linkname Fn1387 github.com/goccy/linuxwasm2go/p74.Fn1387
func Fn1387(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p82.Fn1388
func Fn1388(m *base.Module, l0 int64) int32
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p96.Fn1439
func Fn1439(m *base.Module, l0 int64)
//go:linkname Fn1490 github.com/goccy/linuxwasm2go/p49.Fn1490
func Fn1490(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p70.Fn1491
func Fn1491(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p105.Fn1620
func Fn1620(m *base.Module) int32
//go:linkname Fn1639 github.com/goccy/linuxwasm2go/p76.Fn1639
func Fn1639(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p104.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p72.Fn1675
func Fn1675(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p78.Fn1862
func Fn1862(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p100.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1993 github.com/goccy/linuxwasm2go/p105.Fn1993
func Fn1993(m *base.Module, l0 int64)
//go:linkname Fn2033 github.com/goccy/linuxwasm2go/p76.Fn2033
func Fn2033(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2034 github.com/goccy/linuxwasm2go/p74.Fn2034
func Fn2034(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p30.Fn2061
func Fn2061(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p61.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p105.Fn2112
func Fn2112(m *base.Module)
//go:linkname Fn2153 github.com/goccy/linuxwasm2go/p65.Fn2153
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p104.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p102.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2261 github.com/goccy/linuxwasm2go/p104.Fn2261
func Fn2261(m *base.Module, l0 int64) int64
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p31.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p47.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2336 github.com/goccy/linuxwasm2go/p89.Fn2336
func Fn2336(m *base.Module, l0 int64) int64
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2389 github.com/goccy/linuxwasm2go/p48.Fn2389
func Fn2389(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2394 github.com/goccy/linuxwasm2go/p98.Fn2394
func Fn2394(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p105.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p70.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2514 github.com/goccy/linuxwasm2go/p49.Fn2514
func Fn2514(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2518 github.com/goccy/linuxwasm2go/p104.Fn2518
func Fn2518(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2568 github.com/goccy/linuxwasm2go/p89.Fn2568
func Fn2568(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn2582 github.com/goccy/linuxwasm2go/p105.Fn2582
func Fn2582(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2632 github.com/goccy/linuxwasm2go/p79.Fn2632
func Fn2632(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2651 github.com/goccy/linuxwasm2go/p36.Fn2651
func Fn2651(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2659 github.com/goccy/linuxwasm2go/p75.Fn2659
func Fn2659(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p76.Fn2660
func Fn2660(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn2676 github.com/goccy/linuxwasm2go/p74.Fn2676
func Fn2676(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p52.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p36.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2694 github.com/goccy/linuxwasm2go/p69.Fn2694
func Fn2694(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p69.Fn2695
func Fn2695(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2696 github.com/goccy/linuxwasm2go/p69.Fn2696
func Fn2696(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p68.Fn2707
func Fn2707(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2723 github.com/goccy/linuxwasm2go/p69.Fn2723
func Fn2723(m *base.Module, l0 int64) int32
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p78.Fn2818
func Fn2818(m *base.Module, l0 int64) int64
//go:linkname Fn2827 github.com/goccy/linuxwasm2go/p75.Fn2827
func Fn2827(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn2829 github.com/goccy/linuxwasm2go/p69.Fn2829
func Fn2829(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p84.Fn2830
func Fn2830(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2890 github.com/goccy/linuxwasm2go/p54.Fn2890
func Fn2890(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2900 github.com/goccy/linuxwasm2go/p64.Fn2900
func Fn2900(m *base.Module, l0 int64)
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p94.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2964 github.com/goccy/linuxwasm2go/p73.Fn2964
func Fn2964(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p75.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3065 github.com/goccy/linuxwasm2go/p93.Fn3065
func Fn3065(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3075 github.com/goccy/linuxwasm2go/p48.Fn3075
func Fn3075(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p56.Fn3087
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn3145 github.com/goccy/linuxwasm2go/p72.Fn3145
func Fn3145(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p98.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p100.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p94.Fn3185
func Fn3185(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p88.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3303 github.com/goccy/linuxwasm2go/p69.Fn3303
func Fn3303(m *base.Module, l0 int64) int64
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p86.Fn3312
func Fn3312(m *base.Module, l0 int64)
//go:linkname Fn3320 github.com/goccy/linuxwasm2go/p82.Fn3320
func Fn3320(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3322 github.com/goccy/linuxwasm2go/p93.Fn3322
func Fn3322(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3326 github.com/goccy/linuxwasm2go/p103.Fn3326
func Fn3326(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3339 github.com/goccy/linuxwasm2go/p95.Fn3339
func Fn3339(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p42.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3366 github.com/goccy/linuxwasm2go/p102.Fn3366
func Fn3366(m *base.Module, l0 int64)
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p101.Fn3368
func Fn3368(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3372 github.com/goccy/linuxwasm2go/p96.Fn3372
func Fn3372(m *base.Module, l0 int64)
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p102.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p104.Fn3382
func Fn3382(m *base.Module, l0 int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3395 github.com/goccy/linuxwasm2go/p101.Fn3395
func Fn3395(m *base.Module, l0 int64) int64
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p61.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p72.Fn3451
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p104.Fn3456
func Fn3456(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p66.Fn3509
func Fn3509(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p74.Fn3516
func Fn3516(m *base.Module, l0 int64)
//go:linkname Fn3524 github.com/goccy/linuxwasm2go/p6.Fn3524
func Fn3524(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p66.Fn3653
func Fn3653(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3654 github.com/goccy/linuxwasm2go/p103.Fn3654
func Fn3654(m *base.Module, l0 int64)
//go:linkname Fn3688 github.com/goccy/linuxwasm2go/p102.Fn3688
func Fn3688(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3701 github.com/goccy/linuxwasm2go/p100.Fn3701
func Fn3701(m *base.Module, l0 int64)
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p82.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p103.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3899 github.com/goccy/linuxwasm2go/p103.Fn3899
func Fn3899(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p104.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn3926 github.com/goccy/linuxwasm2go/p105.Fn3926
func Fn3926(m *base.Module, l0 int64)
//go:linkname Fn3928 github.com/goccy/linuxwasm2go/p104.Fn3928
func Fn3928(m *base.Module, l0 int64)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p97.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p105.Fn3948
func Fn3948(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4122 github.com/goccy/linuxwasm2go/p102.Fn4122
func Fn4122(m *base.Module, l0 int64)
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p92.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p26.Fn4178
func Fn4178(m *base.Module, l0 int64) int32
//go:linkname Fn4290 github.com/goccy/linuxwasm2go/p93.Fn4290
func Fn4290(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p91.Fn4418
func Fn4418(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4420 github.com/goccy/linuxwasm2go/p97.Fn4420
func Fn4420(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4506 github.com/goccy/linuxwasm2go/p99.Fn4506
func Fn4506(m *base.Module, l0 int64)
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4601 github.com/goccy/linuxwasm2go/p67.Fn4601
func Fn4601(m *base.Module, l0 int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p101.Fn4672
func Fn4672(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p104.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4682 github.com/goccy/linuxwasm2go/p75.Fn4682
func Fn4682(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p76.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p101.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p103.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p105.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4755 github.com/goccy/linuxwasm2go/p104.Fn4755
func Fn4755(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p95.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4764 github.com/goccy/linuxwasm2go/p103.Fn4764
func Fn4764(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4866 github.com/goccy/linuxwasm2go/p67.Fn4866
func Fn4866(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn4872 github.com/goccy/linuxwasm2go/p92.Fn4872
func Fn4872(m *base.Module, l0 int64) int32
//go:linkname Fn4878 github.com/goccy/linuxwasm2go/p93.Fn4878
func Fn4878(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4960 github.com/goccy/linuxwasm2go/p2.Fn4960
func Fn4960(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int64
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p2.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5091 github.com/goccy/linuxwasm2go/p36.Fn5091
func Fn5091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5135 github.com/goccy/linuxwasm2go/p73.Fn5135
func Fn5135(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64)
//go:linkname Fn5145 github.com/goccy/linuxwasm2go/p22.Fn5145
func Fn5145(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5211 github.com/goccy/linuxwasm2go/p94.Fn5211
func Fn5211(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5235 github.com/goccy/linuxwasm2go/p63.Fn5235
func Fn5235(m *base.Module, l0 int64)
//go:linkname Fn5317 github.com/goccy/linuxwasm2go/p80.Fn5317
func Fn5317(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p50.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p49.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5386 github.com/goccy/linuxwasm2go/p105.Fn5386
func Fn5386(m *base.Module, l0 int64) int32
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p50.Fn5413
func Fn5413(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5510 github.com/goccy/linuxwasm2go/p74.Fn5510
func Fn5510(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5512 github.com/goccy/linuxwasm2go/p72.Fn5512
func Fn5512(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5527 github.com/goccy/linuxwasm2go/p63.Fn5527
func Fn5527(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5533 github.com/goccy/linuxwasm2go/p45.Fn5533
func Fn5533(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5534 github.com/goccy/linuxwasm2go/p55.Fn5534
func Fn5534(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5557 github.com/goccy/linuxwasm2go/p87.Fn5557
func Fn5557(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5566 github.com/goccy/linuxwasm2go/p72.Fn5566
func Fn5566(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5595 github.com/goccy/linuxwasm2go/p73.Fn5595
func Fn5595(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p23.Fn5617
func Fn5617(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p99.Fn5924
func Fn5924(m *base.Module, l0 int64)
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p40.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6086 github.com/goccy/linuxwasm2go/p56.Fn6086
func Fn6086(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6092 github.com/goccy/linuxwasm2go/p102.Fn6092
func Fn6092(m *base.Module, l0 int64)
//go:linkname Fn6093 github.com/goccy/linuxwasm2go/p100.Fn6093
func Fn6093(m *base.Module, l0 int64)
//go:linkname Fn6269 github.com/goccy/linuxwasm2go/p63.Fn6269
func Fn6269(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6684 github.com/goccy/linuxwasm2go/p102.Fn6684
func Fn6684(m *base.Module, l0 int64) int32
//go:linkname Fn6688 github.com/goccy/linuxwasm2go/p102.Fn6688
func Fn6688(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6694 github.com/goccy/linuxwasm2go/p102.Fn6694
func Fn6694(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6704 github.com/goccy/linuxwasm2go/p97.Fn6704
func Fn6704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6709 github.com/goccy/linuxwasm2go/p103.Fn6709
func Fn6709(m *base.Module, l0 int64) int32
//go:linkname Fn6712 github.com/goccy/linuxwasm2go/p103.Fn6712
func Fn6712(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6738 github.com/goccy/linuxwasm2go/p103.Fn6738
func Fn6738(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p12.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6903 github.com/goccy/linuxwasm2go/p104.Fn6903
func Fn6903(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6911 github.com/goccy/linuxwasm2go/p105.Fn6911
func Fn6911(m *base.Module, l0 int64) int32
//go:linkname Fn6948 github.com/goccy/linuxwasm2go/p99.Fn6948
func Fn6948(m *base.Module, l0 int32) int64
//go:linkname Fn6950 github.com/goccy/linuxwasm2go/p88.Fn6950
func Fn6950(m *base.Module, l0 int64)
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p95.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn6956 github.com/goccy/linuxwasm2go/p81.Fn6956
func Fn6956(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6957 github.com/goccy/linuxwasm2go/p78.Fn6957
func Fn6957(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7348 github.com/goccy/linuxwasm2go/p104.Fn7348
func Fn7348(m *base.Module, l0 int64) int32
//go:linkname Fn7402 github.com/goccy/linuxwasm2go/p73.Fn7402
func Fn7402(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7409 github.com/goccy/linuxwasm2go/p93.Fn7409
func Fn7409(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p91.Fn7411
func Fn7411(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p101.Fn7451
func Fn7451(m *base.Module, l0 int64) int32
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p104.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p101.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p99.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7487 github.com/goccy/linuxwasm2go/p75.Fn7487
func Fn7487(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p92.Fn7585
func Fn7585(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7594 github.com/goccy/linuxwasm2go/p37.Fn7594
func Fn7594(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn7601 github.com/goccy/linuxwasm2go/p100.Fn7601
func Fn7601(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7677 github.com/goccy/linuxwasm2go/p71.Fn7677
func Fn7677(m *base.Module, l0 int64) int32
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p104.Fn7678
func Fn7678(m *base.Module, l0 int64)
//go:linkname Fn7735 github.com/goccy/linuxwasm2go/p62.Fn7735
func Fn7735(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p78.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p102.Fn8022
func Fn8022(m *base.Module, l0 int32) int32
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p72.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8137 github.com/goccy/linuxwasm2go/p101.Fn8137
func Fn8137(m *base.Module, l0 int64)
//go:linkname Fn8184 github.com/goccy/linuxwasm2go/p49.Fn8184
func Fn8184(m *base.Module, l0 int64)
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p100.Fn8275
func Fn8275(m *base.Module, l0 int64)
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p91.Fn8375
func Fn8375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8376 github.com/goccy/linuxwasm2go/p72.Fn8376
func Fn8376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8378 github.com/goccy/linuxwasm2go/p92.Fn8378
func Fn8378(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8381 github.com/goccy/linuxwasm2go/p96.Fn8381
func Fn8381(m *base.Module, l0 int64)
//go:linkname Fn8417 github.com/goccy/linuxwasm2go/p59.Fn8417
func Fn8417(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p86.Fn8428
func Fn8428(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p49.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8610 github.com/goccy/linuxwasm2go/p99.Fn8610
func Fn8610(m *base.Module, l0 int64)
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p104.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p14.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p103.Fn8667
func Fn8667(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p105.Fn8693
func Fn8693(m *base.Module, l0 int64)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p104.Fn8699
func Fn8699(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p103.Fn8700
func Fn8700(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p58.Fn8744
func Fn8744(m *base.Module, l0 int64) int32
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p94.Fn8747
func Fn8747(m *base.Module, l0 int64)
//go:linkname Fn8839 github.com/goccy/linuxwasm2go/p96.Fn8839
func Fn8839(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8976 github.com/goccy/linuxwasm2go/p104.Fn8976
func Fn8976(m *base.Module, l0 int64)
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9108 github.com/goccy/linuxwasm2go/p55.Fn9108
func Fn9108(m *base.Module, l0 int64, l1 int64, l2 int64) int64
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
//go:linkname Fn9329 github.com/goccy/linuxwasm2go/p99.Fn9329
func Fn9329(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) int32
//go:linkname Fn9348 github.com/goccy/linuxwasm2go/p37.Fn9348
func Fn9348(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9476 github.com/goccy/linuxwasm2go/p66.Fn9476
func Fn9476(m *base.Module, l0 int64) int32
//go:linkname Fn9560 github.com/goccy/linuxwasm2go/p75.Fn9560
func Fn9560(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p80.Fn9587
func Fn9587(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn9972 github.com/goccy/linuxwasm2go/p60.Fn9972
func Fn9972(m *base.Module, l0 int64)
//go:linkname Fn10126 github.com/goccy/linuxwasm2go/p96.Fn10126
func Fn10126(m *base.Module, l0 int64)
//go:linkname Fn10134 github.com/goccy/linuxwasm2go/p91.Fn10134
func Fn10134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10135 github.com/goccy/linuxwasm2go/p79.Fn10135
func Fn10135(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10176 github.com/goccy/linuxwasm2go/p46.Fn10176
func Fn10176(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10325 github.com/goccy/linuxwasm2go/p25.Fn10325
func Fn10325(m *base.Module, l0 int64) int32
//go:linkname Fn10356 github.com/goccy/linuxwasm2go/p89.Fn10356
func Fn10356(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p99.Fn10357
func Fn10357(m *base.Module, l0 int64)
//go:linkname Fn10384 github.com/goccy/linuxwasm2go/p72.Fn10384
func Fn10384(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10440 github.com/goccy/linuxwasm2go/p63.Fn10440
func Fn10440(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10446 github.com/goccy/linuxwasm2go/p73.Fn10446
func Fn10446(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10471 github.com/goccy/linuxwasm2go/p104.Fn10471
func Fn10471(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10487 github.com/goccy/linuxwasm2go/p53.Fn10487
func Fn10487(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10501 github.com/goccy/linuxwasm2go/p86.Fn10501
func Fn10501(m *base.Module, l0 int64, l1 int32) int64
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
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p102.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10606 github.com/goccy/linuxwasm2go/p101.Fn10606
func Fn10606(m *base.Module, l0 int64)
//go:linkname Fn10627 github.com/goccy/linuxwasm2go/p76.Fn10627
func Fn10627(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p76.Fn10634
func Fn10634(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10684 github.com/goccy/linuxwasm2go/p76.Fn10684
func Fn10684(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p89.Fn10688
func Fn10688(m *base.Module, l0 int64)
//go:linkname Fn10718 github.com/goccy/linuxwasm2go/p104.Fn10718
func Fn10718(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10841 github.com/goccy/linuxwasm2go/p95.Fn10841
func Fn10841(m *base.Module, l0 int64)
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p99.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10845 github.com/goccy/linuxwasm2go/p99.Fn10845
func Fn10845(m *base.Module, l0 int64)
//go:linkname Fn10851 github.com/goccy/linuxwasm2go/p105.Fn10851
func Fn10851(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10854 github.com/goccy/linuxwasm2go/p100.Fn10854
func Fn10854(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p73.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10997 github.com/goccy/linuxwasm2go/p34.Fn10997
func Fn10997(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11203 github.com/goccy/linuxwasm2go/p64.Fn11203
func Fn11203(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11207 github.com/goccy/linuxwasm2go/p83.Fn11207
func Fn11207(m *base.Module, l0 int64)
//go:linkname Fn11505 github.com/goccy/linuxwasm2go/p42.Fn11505
func Fn11505(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p89.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p101.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p98.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11550 github.com/goccy/linuxwasm2go/p99.Fn11550
func Fn11550(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn11594 github.com/goccy/linuxwasm2go/p82.Fn11594
func Fn11594(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11817 github.com/goccy/linuxwasm2go/p62.Fn11817
func Fn11817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p41.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12227 github.com/goccy/linuxwasm2go/p74.Fn12227
func Fn12227(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12321 github.com/goccy/linuxwasm2go/p78.Fn12321
func Fn12321(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12322 github.com/goccy/linuxwasm2go/p26.Fn12322
func Fn12322(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32
//go:linkname Fn12324 github.com/goccy/linuxwasm2go/p97.Fn12324
func Fn12324(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p99.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12385 github.com/goccy/linuxwasm2go/p73.Fn12385
func Fn12385(m *base.Module, l0 int64)
//go:linkname Fn12403 github.com/goccy/linuxwasm2go/p87.Fn12403
func Fn12403(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p44.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p57.Fn12963
func Fn12963(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12969 github.com/goccy/linuxwasm2go/p68.Fn12969
func Fn12969(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn13097 github.com/goccy/linuxwasm2go/p79.Fn13097
func Fn13097(m *base.Module, l0 int64)
//go:linkname Fn13098 github.com/goccy/linuxwasm2go/p100.Fn13098
func Fn13098(m *base.Module, l0 int64)
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14322 github.com/goccy/linuxwasm2go/p79.Fn14322
func Fn14322(m *base.Module, l0 int64)
//go:linkname Fn14361 github.com/goccy/linuxwasm2go/p65.Fn14361
func Fn14361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p105.Fn14435
func Fn14435(m *base.Module, l0 int64)
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p98.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p96.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14463 github.com/goccy/linuxwasm2go/p99.Fn14463
func Fn14463(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p44.Fn14464
func Fn14464(m *base.Module, l0 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p82.Fn14469
func Fn14469(m *base.Module, l0 int64)
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p104.Fn14475
func Fn14475(m *base.Module, l0 int64)
//go:linkname Fn14484 github.com/goccy/linuxwasm2go/p105.Fn14484
func Fn14484(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14529 github.com/goccy/linuxwasm2go/p56.Fn14529
func Fn14529(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14534 github.com/goccy/linuxwasm2go/p85.Fn14534
func Fn14534(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14535 github.com/goccy/linuxwasm2go/p95.Fn14535
func Fn14535(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p81.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14543 github.com/goccy/linuxwasm2go/p93.Fn14543
func Fn14543(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14550 github.com/goccy/linuxwasm2go/p100.Fn14550
func Fn14550(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p103.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14594 github.com/goccy/linuxwasm2go/p101.Fn14594
func Fn14594(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p98.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p88.Fn14634
func Fn14634(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p105.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
