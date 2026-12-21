//go:build !arm64 && (!amd64 || !amd64.v2)

package p80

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
//go:linkname Fn305 github.com/goccy/linuxwasm2go/p103.Fn305
func Fn305(m *base.Module, l0 int32)
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p83.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p98.Fn496
func Fn496(m *base.Module, l0 int32, l1 int64, l2 int64) int32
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
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p105.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn676 github.com/goccy/linuxwasm2go/p90.Fn676
func Fn676(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn680 github.com/goccy/linuxwasm2go/p95.Fn680
func Fn680(m *base.Module, l0 int64)
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p92.Fn704
func Fn704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn710 github.com/goccy/linuxwasm2go/p104.Fn710
func Fn710(m *base.Module, l0 int64)
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p100.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn759 github.com/goccy/linuxwasm2go/p105.Fn759
func Fn759(m *base.Module)
//go:linkname Fn766 github.com/goccy/linuxwasm2go/p77.Fn766
func Fn766(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p94.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn769 github.com/goccy/linuxwasm2go/p98.Fn769
func Fn769(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn800 github.com/goccy/linuxwasm2go/p76.Fn800
func Fn800(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p97.Fn805
func Fn805(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p83.Fn810
func Fn810(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p92.Fn820
func Fn820(m *base.Module, l0 int64) int64
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p55.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p104.Fn1008
func Fn1008(m *base.Module) int64
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p105.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1032 github.com/goccy/linuxwasm2go/p100.Fn1032
func Fn1032(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p69.Fn1033
func Fn1033(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1035 github.com/goccy/linuxwasm2go/p95.Fn1035
func Fn1035(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p105.Fn1109
func Fn1109(m *base.Module, l0 int64) int32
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
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p30.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int32, l2 int64) int32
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
//go:linkname Fn1146 github.com/goccy/linuxwasm2go/p78.Fn1146
func Fn1146(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1150 github.com/goccy/linuxwasm2go/p103.Fn1150
func Fn1150(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1167 github.com/goccy/linuxwasm2go/p104.Fn1167
func Fn1167(m *base.Module) int32
//go:linkname Fn1168 github.com/goccy/linuxwasm2go/p103.Fn1168
func Fn1168(m *base.Module, l0 int32)
//go:linkname Fn1171 github.com/goccy/linuxwasm2go/p68.Fn1171
func Fn1171(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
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
//go:linkname Fn1224 github.com/goccy/linuxwasm2go/p91.Fn1224
func Fn1224(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn1244 github.com/goccy/linuxwasm2go/p103.Fn1244
func Fn1244(m *base.Module, l0 int64) int64
//go:linkname Fn1258 github.com/goccy/linuxwasm2go/p56.Fn1258
func Fn1258(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p96.Fn1297
func Fn1297(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p100.Fn1340
func Fn1340(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p103.Fn1350
func Fn1350(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p87.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p76.Fn1376
func Fn1376(m *base.Module, l0 int64) int64
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p56.Fn1383
func Fn1383(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p92.Fn1384
func Fn1384(m *base.Module, l0 int64)
//go:linkname Fn1385 github.com/goccy/linuxwasm2go/p101.Fn1385
func Fn1385(m *base.Module, l0 int32) int64
//go:linkname Fn1387 github.com/goccy/linuxwasm2go/p74.Fn1387
func Fn1387(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p82.Fn1388
func Fn1388(m *base.Module, l0 int64) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p86.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1432 github.com/goccy/linuxwasm2go/p90.Fn1432
func Fn1432(m *base.Module, l0 int64)
//go:linkname Fn1436 github.com/goccy/linuxwasm2go/p33.Fn1436
func Fn1436(m *base.Module, l0 int32) int32
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p96.Fn1439
func Fn1439(m *base.Module, l0 int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p76.Fn1562
func Fn1562(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p86.Fn1597
func Fn1597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p76.Fn1598
func Fn1598(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p102.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p105.Fn1620
func Fn1620(m *base.Module) int32
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p64.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p105.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p100.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p100.Fn1971
func Fn1971(m *base.Module, l0 int64) int32
//go:linkname Fn1982 github.com/goccy/linuxwasm2go/p105.Fn1982
func Fn1982(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1984 github.com/goccy/linuxwasm2go/p55.Fn1984
func Fn1984(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2016 github.com/goccy/linuxwasm2go/p69.Fn2016
func Fn2016(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p62.Fn2092
func Fn2092(m *base.Module, l0 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2106 github.com/goccy/linuxwasm2go/p88.Fn2106
func Fn2106(m *base.Module)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p43.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p75.Fn2128
func Fn2128(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p104.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p102.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p31.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p47.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p101.Fn2438
func Fn2438(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p28.Fn2456
func Fn2456(m *base.Module)
//go:linkname Fn2457 github.com/goccy/linuxwasm2go/p92.Fn2457
func Fn2457(m *base.Module, l0 int64)
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p68.Fn2547
func Fn2547(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p60.Fn2599
func Fn2599(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p52.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p36.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2684 github.com/goccy/linuxwasm2go/p71.Fn2684
func Fn2684(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2688 github.com/goccy/linuxwasm2go/p69.Fn2688
func Fn2688(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p78.Fn2689
func Fn2689(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2690 github.com/goccy/linuxwasm2go/p44.Fn2690
func Fn2690(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p69.Fn2695
func Fn2695(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2696 github.com/goccy/linuxwasm2go/p69.Fn2696
func Fn2696(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2698 github.com/goccy/linuxwasm2go/p79.Fn2698
func Fn2698(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p89.Fn2704
func Fn2704(m *base.Module, l0 int64) int64
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p68.Fn2707
func Fn2707(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p38.Fn2709
func Fn2709(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2710 github.com/goccy/linuxwasm2go/p60.Fn2710
func Fn2710(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2867 github.com/goccy/linuxwasm2go/p84.Fn2867
func Fn2867(m *base.Module, l0 int64)
//go:linkname Fn2993 github.com/goccy/linuxwasm2go/p78.Fn2993
func Fn2993(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3013 github.com/goccy/linuxwasm2go/p43.Fn3013
func Fn3013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3040 github.com/goccy/linuxwasm2go/p101.Fn3040
func Fn3040(m *base.Module, l0 int64)
//go:linkname Fn3094 github.com/goccy/linuxwasm2go/p96.Fn3094
func Fn3094(m *base.Module, l0 int32, l1 int32, l2 int32)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3104 github.com/goccy/linuxwasm2go/p73.Fn3104
func Fn3104(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3320 github.com/goccy/linuxwasm2go/p82.Fn3320
func Fn3320(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3322 github.com/goccy/linuxwasm2go/p93.Fn3322
func Fn3322(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3342 github.com/goccy/linuxwasm2go/p88.Fn3342
func Fn3342(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3378 github.com/goccy/linuxwasm2go/p58.Fn3378
func Fn3378(m *base.Module, l0 int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p91.Fn3398
func Fn3398(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3401 github.com/goccy/linuxwasm2go/p82.Fn3401
func Fn3401(m *base.Module, l0 int64)
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p61.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p103.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p72.Fn3451
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p104.Fn3456
func Fn3456(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3503 github.com/goccy/linuxwasm2go/p59.Fn3503
func Fn3503(m *base.Module, l0 int64) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p74.Fn3516
func Fn3516(m *base.Module, l0 int64)
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p24.Fn3517
func Fn3517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p66.Fn3519
func Fn3519(m *base.Module)
//go:linkname Fn3530 github.com/goccy/linuxwasm2go/p64.Fn3530
func Fn3530(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3557 github.com/goccy/linuxwasm2go/p66.Fn3557
func Fn3557(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3558 github.com/goccy/linuxwasm2go/p38.Fn3558
func Fn3558(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p103.Fn3738
func Fn3738(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3784 github.com/goccy/linuxwasm2go/p73.Fn3784
func Fn3784(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3830 github.com/goccy/linuxwasm2go/p66.Fn3830
func Fn3830(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p69.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3864 github.com/goccy/linuxwasm2go/p103.Fn3864
func Fn3864(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3865 github.com/goccy/linuxwasm2go/p102.Fn3865
func Fn3865(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3926 github.com/goccy/linuxwasm2go/p105.Fn3926
func Fn3926(m *base.Module, l0 int64)
//go:linkname Fn3928 github.com/goccy/linuxwasm2go/p104.Fn3928
func Fn3928(m *base.Module, l0 int64)
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p45.Fn3938
func Fn3938(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p105.Fn3948
func Fn3948(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4184 github.com/goccy/linuxwasm2go/p83.Fn4184
func Fn4184(m *base.Module, l0 int64)
//go:linkname Fn4186 github.com/goccy/linuxwasm2go/p27.Fn4186
func Fn4186(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4199 github.com/goccy/linuxwasm2go/p52.Fn4199
func Fn4199(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4245 github.com/goccy/linuxwasm2go/p77.Fn4245
func Fn4245(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4517 github.com/goccy/linuxwasm2go/p95.Fn4517
func Fn4517(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4519 github.com/goccy/linuxwasm2go/p76.Fn4519
func Fn4519(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p97.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p95.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p62.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4926 github.com/goccy/linuxwasm2go/p72.Fn4926
func Fn4926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn5171 github.com/goccy/linuxwasm2go/p55.Fn5171
func Fn5171(m *base.Module, l0 int64)
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p82.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p59.Fn5428
func Fn5428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5434 github.com/goccy/linuxwasm2go/p72.Fn5434
func Fn5434(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn5512 github.com/goccy/linuxwasm2go/p72.Fn5512
func Fn5512(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5527 github.com/goccy/linuxwasm2go/p63.Fn5527
func Fn5527(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5529 github.com/goccy/linuxwasm2go/p36.Fn5529
func Fn5529(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5534 github.com/goccy/linuxwasm2go/p55.Fn5534
func Fn5534(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5566 github.com/goccy/linuxwasm2go/p72.Fn5566
func Fn5566(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5597 github.com/goccy/linuxwasm2go/p88.Fn5597
func Fn5597(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn5598 github.com/goccy/linuxwasm2go/p91.Fn5598
func Fn5598(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5636 github.com/goccy/linuxwasm2go/p47.Fn5636
func Fn5636(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p68.Fn5962
func Fn5962(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5963 github.com/goccy/linuxwasm2go/p60.Fn5963
func Fn5963(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5974 github.com/goccy/linuxwasm2go/p67.Fn5974
func Fn5974(m *base.Module, l0 int64)
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p40.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6092 github.com/goccy/linuxwasm2go/p102.Fn6092
func Fn6092(m *base.Module, l0 int64)
//go:linkname Fn6093 github.com/goccy/linuxwasm2go/p100.Fn6093
func Fn6093(m *base.Module, l0 int64)
//go:linkname Fn6434 github.com/goccy/linuxwasm2go/p79.Fn6434
func Fn6434(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6435 github.com/goccy/linuxwasm2go/p98.Fn6435
func Fn6435(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6455 github.com/goccy/linuxwasm2go/p66.Fn6455
func Fn6455(m *base.Module, l0 int64) int32
//go:linkname Fn6457 github.com/goccy/linuxwasm2go/p68.Fn6457
func Fn6457(m *base.Module, l0 int64) int32
//go:linkname Fn6613 github.com/goccy/linuxwasm2go/p104.Fn6613
func Fn6613(m *base.Module, l0 int64)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6683 github.com/goccy/linuxwasm2go/p101.Fn6683
func Fn6683(m *base.Module, l0 int64) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p102.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6730 github.com/goccy/linuxwasm2go/p102.Fn6730
func Fn6730(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6898 github.com/goccy/linuxwasm2go/p105.Fn6898
func Fn6898(m *base.Module, l0 int64) int32
//go:linkname Fn6950 github.com/goccy/linuxwasm2go/p88.Fn6950
func Fn6950(m *base.Module, l0 int64)
//go:linkname Fn6987 github.com/goccy/linuxwasm2go/p36.Fn6987
func Fn6987(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7018 github.com/goccy/linuxwasm2go/p105.Fn7018
func Fn7018(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn7138 github.com/goccy/linuxwasm2go/p35.Fn7138
func Fn7138(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7139 github.com/goccy/linuxwasm2go/p58.Fn7139
func Fn7139(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7143 github.com/goccy/linuxwasm2go/p70.Fn7143
func Fn7143(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7145 github.com/goccy/linuxwasm2go/p86.Fn7145
func Fn7145(m *base.Module, l0 int64) int32
//go:linkname Fn7147 github.com/goccy/linuxwasm2go/p90.Fn7147
func Fn7147(m *base.Module, l0 int64)
//go:linkname Fn7185 github.com/goccy/linuxwasm2go/p95.Fn7185
func Fn7185(m *base.Module, l0 int64)
//go:linkname Fn7209 github.com/goccy/linuxwasm2go/p102.Fn7209
func Fn7209(m *base.Module, l0 int64)
//go:linkname Fn7283 github.com/goccy/linuxwasm2go/p94.Fn7283
func Fn7283(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p100.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7360 github.com/goccy/linuxwasm2go/p98.Fn7360
func Fn7360(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p39.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7409 github.com/goccy/linuxwasm2go/p93.Fn7409
func Fn7409(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7435 github.com/goccy/linuxwasm2go/p55.Fn7435
func Fn7435(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7449 github.com/goccy/linuxwasm2go/p100.Fn7449
func Fn7449(m *base.Module, l0 int64) int32
//go:linkname Fn7450 github.com/goccy/linuxwasm2go/p95.Fn7450
func Fn7450(m *base.Module, l0 int64) int32
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p101.Fn7451
func Fn7451(m *base.Module, l0 int64) int32
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p99.Fn7456
func Fn7456(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7476 github.com/goccy/linuxwasm2go/p47.Fn7476
func Fn7476(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p27.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p92.Fn7585
func Fn7585(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7592 github.com/goccy/linuxwasm2go/p91.Fn7592
func Fn7592(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn7593 github.com/goccy/linuxwasm2go/p90.Fn7593
func Fn7593(m *base.Module, l0 int64) int32
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8059 github.com/goccy/linuxwasm2go/p77.Fn8059
func Fn8059(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p99.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p62.Fn8288
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p105.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8680 github.com/goccy/linuxwasm2go/p103.Fn8680
func Fn8680(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p105.Fn8693
func Fn8693(m *base.Module, l0 int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p103.Fn8700
func Fn8700(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9270 github.com/goccy/linuxwasm2go/p55.Fn9270
func Fn9270(m *base.Module, l0 int64)
//go:linkname Fn9319 github.com/goccy/linuxwasm2go/p101.Fn9319
func Fn9319(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn9320 github.com/goccy/linuxwasm2go/p102.Fn9320
func Fn9320(m *base.Module, l0 int64)
//go:linkname Fn9321 github.com/goccy/linuxwasm2go/p21.Fn9321
func Fn9321(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9323 github.com/goccy/linuxwasm2go/p96.Fn9323
func Fn9323(m *base.Module, l0 int64)
//go:linkname Fn9342 github.com/goccy/linuxwasm2go/p73.Fn9342
func Fn9342(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10075 github.com/goccy/linuxwasm2go/p62.Fn10075
func Fn10075(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn10140 github.com/goccy/linuxwasm2go/p92.Fn10140
func Fn10140(m *base.Module, l0 int64)
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10487 github.com/goccy/linuxwasm2go/p53.Fn10487
func Fn10487(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p71.Fn10509
func Fn10509(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p102.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10549 github.com/goccy/linuxwasm2go/p68.Fn10549
func Fn10549(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32, l7 int64) int32
//go:linkname Fn10561 github.com/goccy/linuxwasm2go/p101.Fn10561
func Fn10561(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10581 github.com/goccy/linuxwasm2go/p48.Fn10581
func Fn10581(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10592 github.com/goccy/linuxwasm2go/p75.Fn10592
func Fn10592(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn10608 github.com/goccy/linuxwasm2go/p76.Fn10608
func Fn10608(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10675 github.com/goccy/linuxwasm2go/p94.Fn10675
func Fn10675(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10730 github.com/goccy/linuxwasm2go/p69.Fn10730
func Fn10730(m *base.Module, l0 int64)
//go:linkname Fn10737 github.com/goccy/linuxwasm2go/p67.Fn10737
func Fn10737(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10853 github.com/goccy/linuxwasm2go/p101.Fn10853
func Fn10853(m *base.Module, l0 int64)
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p73.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10860 github.com/goccy/linuxwasm2go/p87.Fn10860
func Fn10860(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10868 github.com/goccy/linuxwasm2go/p95.Fn10868
func Fn10868(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10872 github.com/goccy/linuxwasm2go/p34.Fn10872
func Fn10872(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10961 github.com/goccy/linuxwasm2go/p95.Fn10961
func Fn10961(m *base.Module, l0 int64) int32
//go:linkname Fn11237 github.com/goccy/linuxwasm2go/p86.Fn11237
func Fn11237(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11256 github.com/goccy/linuxwasm2go/p54.Fn11256
func Fn11256(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p62.Fn11500
func Fn11500(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p101.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p104.Fn11603
func Fn11603(m *base.Module, l0 int64)
//go:linkname Fn11618 github.com/goccy/linuxwasm2go/p104.Fn11618
func Fn11618(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11620 github.com/goccy/linuxwasm2go/p104.Fn11620
func Fn11620(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p100.Fn11772
func Fn11772(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11866 github.com/goccy/linuxwasm2go/p54.Fn11866
func Fn11866(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64, l11 int32) int32
//go:linkname Fn11880 github.com/goccy/linuxwasm2go/p84.Fn11880
func Fn11880(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32) int32
//go:linkname Fn13421 github.com/goccy/linuxwasm2go/p104.Fn13421
func Fn13421(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13454 github.com/goccy/linuxwasm2go/p61.Fn13454
func Fn13454(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13706 github.com/goccy/linuxwasm2go/p66.Fn13706
func Fn13706(m *base.Module, l0 int64) int32
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13972 github.com/goccy/linuxwasm2go/p27.Fn13972
func Fn13972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p66.Fn14049
func Fn14049(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14062 github.com/goccy/linuxwasm2go/p73.Fn14062
func Fn14062(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14113 github.com/goccy/linuxwasm2go/p90.Fn14113
func Fn14113(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14116 github.com/goccy/linuxwasm2go/p70.Fn14116
func Fn14116(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p94.Fn14119
func Fn14119(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14388 github.com/goccy/linuxwasm2go/p50.Fn14388
func Fn14388(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p105.Fn14435
func Fn14435(m *base.Module, l0 int64)
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p98.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p44.Fn14464
func Fn14464(m *base.Module, l0 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p82.Fn14469
func Fn14469(m *base.Module, l0 int64)
//go:linkname Fn14484 github.com/goccy/linuxwasm2go/p105.Fn14484
func Fn14484(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14513 github.com/goccy/linuxwasm2go/p65.Fn14513
func Fn14513(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14514 github.com/goccy/linuxwasm2go/p57.Fn14514
func Fn14514(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p74.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14551 github.com/goccy/linuxwasm2go/p72.Fn14551
func Fn14551(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p105.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
