//go:build !arm64 && (!amd64 || !amd64.v2)

package p105

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p102.Fn164
func Fn164(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn176 github.com/goccy/linuxwasm2go/p104.Fn176
func Fn176(m *base.Module, l0 int64)
//go:linkname Fn198 github.com/goccy/linuxwasm2go/p81.Fn198
func Fn198(m *base.Module) int64
//go:linkname Fn201 github.com/goccy/linuxwasm2go/p95.Fn201
func Fn201(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p101.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p56.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p95.Fn226
func Fn226(m *base.Module, l0 int64)
//go:linkname Fn245 github.com/goccy/linuxwasm2go/p51.Fn245
func Fn245(m *base.Module, l0 int64) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p79.Fn265
func Fn265(m *base.Module, l0 int32) int64
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p74.Fn278
func Fn278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn287 github.com/goccy/linuxwasm2go/p94.Fn287
func Fn287(m *base.Module) int32
//go:linkname Fn288 github.com/goccy/linuxwasm2go/p21.Fn288
func Fn288(m *base.Module, l0 int64)
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn305 github.com/goccy/linuxwasm2go/p103.Fn305
func Fn305(m *base.Module, l0 int32)
//go:linkname Fn311 github.com/goccy/linuxwasm2go/p86.Fn311
func Fn311(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn331 github.com/goccy/linuxwasm2go/p102.Fn331
func Fn331(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn332 github.com/goccy/linuxwasm2go/p102.Fn332
func Fn332(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p96.Fn333
func Fn333(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64, l7 int64) int32
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p55.Fn335
func Fn335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p83.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn395 github.com/goccy/linuxwasm2go/p85.Fn395
func Fn395(m *base.Module, l0 int64) int32
//go:linkname Fn397 github.com/goccy/linuxwasm2go/p93.Fn397
func Fn397(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn489 github.com/goccy/linuxwasm2go/p92.Fn489
func Fn489(m *base.Module)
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
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p100.Fn505
func Fn505(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn506 github.com/goccy/linuxwasm2go/p76.Fn506
func Fn506(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p70.Fn511
func Fn511(m *base.Module, l0 int64)
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn525 github.com/goccy/linuxwasm2go/p101.Fn525
func Fn525(m *base.Module, l0 int64)
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p64.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn550 github.com/goccy/linuxwasm2go/p82.Fn550
func Fn550(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn607 github.com/goccy/linuxwasm2go/p104.Fn607
func Fn607(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn612 github.com/goccy/linuxwasm2go/p101.Fn612
func Fn612(m *base.Module, l0 int64) int64
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p92.Fn704
func Fn704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn718 github.com/goccy/linuxwasm2go/p85.Fn718
func Fn718(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p100.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn722 github.com/goccy/linuxwasm2go/p99.Fn722
func Fn722(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p102.Fn723
func Fn723(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p92.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p97.Fn731
func Fn731(m *base.Module, l0 int64) int64
//go:linkname Fn742 github.com/goccy/linuxwasm2go/p75.Fn742
func Fn742(m *base.Module)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn793 github.com/goccy/linuxwasm2go/p104.Fn793
func Fn793(m *base.Module, l0 int64)
//go:linkname Fn796 github.com/goccy/linuxwasm2go/p104.Fn796
func Fn796(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p98.Fn797
func Fn797(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p61.Fn799
func Fn799(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn812 github.com/goccy/linuxwasm2go/p103.Fn812
func Fn812(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn829 github.com/goccy/linuxwasm2go/p24.Fn829
func Fn829(m *base.Module, l0 int32)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p43.Fn837
func Fn837(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p83.Fn855
func Fn855(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn882 github.com/goccy/linuxwasm2go/p70.Fn882
func Fn882(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p55.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn935 github.com/goccy/linuxwasm2go/p80.Fn935
func Fn935(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn970 github.com/goccy/linuxwasm2go/p83.Fn970
func Fn970(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p86.Fn971
func Fn971(m *base.Module, l0 int64) int64
//go:linkname Fn1012 github.com/goccy/linuxwasm2go/p99.Fn1012
func Fn1012(m *base.Module, l0 int64)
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
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1047 github.com/goccy/linuxwasm2go/p100.Fn1047
func Fn1047(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p75.Fn1087
func Fn1087(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1088 github.com/goccy/linuxwasm2go/p98.Fn1088
func Fn1088(m *base.Module, l0 int64) int32
//go:linkname Fn1091 github.com/goccy/linuxwasm2go/p65.Fn1091
func Fn1091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn1092 github.com/goccy/linuxwasm2go/p69.Fn1092
func Fn1092(m *base.Module, l0 int64)
//go:linkname Fn1111 github.com/goccy/linuxwasm2go/p104.Fn1111
func Fn1111(m *base.Module, l0 int64)
//go:linkname Fn1113 github.com/goccy/linuxwasm2go/p41.Fn1113
func Fn1113(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p104.Fn1114
func Fn1114(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p82.Fn1115
func Fn1115(m *base.Module, l0 int64)
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p104.Fn1120
func Fn1120(m *base.Module, l0 int64) int32
//go:linkname Fn1129 github.com/goccy/linuxwasm2go/p104.Fn1129
func Fn1129(m *base.Module, l0 int64)
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p96.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p104.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1137 github.com/goccy/linuxwasm2go/p103.Fn1137
func Fn1137(m *base.Module, l0 int64) int32
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p104.Fn1139
func Fn1139(m *base.Module, l0 int64)
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1180 github.com/goccy/linuxwasm2go/p32.Fn1180
func Fn1180(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1186 github.com/goccy/linuxwasm2go/p27.Fn1186
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1201 github.com/goccy/linuxwasm2go/p38.Fn1201
func Fn1201(m *base.Module, l0 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1209 github.com/goccy/linuxwasm2go/p99.Fn1209
func Fn1209(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1257 github.com/goccy/linuxwasm2go/p86.Fn1257
func Fn1257(m *base.Module, l0 int64)
//go:linkname Fn1258 github.com/goccy/linuxwasm2go/p56.Fn1258
func Fn1258(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p27.Fn1259
func Fn1259(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1292 github.com/goccy/linuxwasm2go/p95.Fn1292
func Fn1292(m *base.Module, l0 int64)
//go:linkname Fn1293 github.com/goccy/linuxwasm2go/p96.Fn1293
func Fn1293(m *base.Module, l0 int64) int32
//go:linkname Fn1296 github.com/goccy/linuxwasm2go/p93.Fn1296
func Fn1296(m *base.Module, l0 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1302 github.com/goccy/linuxwasm2go/p102.Fn1302
func Fn1302(m *base.Module)
//go:linkname Fn1312 github.com/goccy/linuxwasm2go/p104.Fn1312
func Fn1312(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn1316 github.com/goccy/linuxwasm2go/p104.Fn1316
func Fn1316(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p103.Fn1319
func Fn1319(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p100.Fn1340
func Fn1340(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p102.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p103.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p87.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1377 github.com/goccy/linuxwasm2go/p102.Fn1377
func Fn1377(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1379 github.com/goccy/linuxwasm2go/p64.Fn1379
func Fn1379(m *base.Module)
//go:linkname Fn1386 github.com/goccy/linuxwasm2go/p103.Fn1386
func Fn1386(m *base.Module)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p104.Fn1390
func Fn1390(m *base.Module, l0 int64)
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p103.Fn1396
func Fn1396(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p93.Fn1397
func Fn1397(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1443 github.com/goccy/linuxwasm2go/p33.Fn1443
func Fn1443(m *base.Module, l0 int64) int32
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p99.Fn1489
func Fn1489(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1490 github.com/goccy/linuxwasm2go/p49.Fn1490
func Fn1490(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p70.Fn1491
func Fn1491(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1684 github.com/goccy/linuxwasm2go/p96.Fn1684
func Fn1684(m *base.Module, l0 int64)
//go:linkname Fn1685 github.com/goccy/linuxwasm2go/p72.Fn1685
func Fn1685(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p69.Fn1716
func Fn1716(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1717 github.com/goccy/linuxwasm2go/p79.Fn1717
func Fn1717(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p100.Fn1718
func Fn1718(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p75.Fn1763
func Fn1763(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1766 github.com/goccy/linuxwasm2go/p79.Fn1766
func Fn1766(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1787 github.com/goccy/linuxwasm2go/p79.Fn1787
func Fn1787(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn1801 github.com/goccy/linuxwasm2go/p93.Fn1801
func Fn1801(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p100.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p102.Fn1925
func Fn1925(m *base.Module, l0 int64)
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p102.Fn1930
func Fn1930(m *base.Module, l0 int64)
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p83.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn2026 github.com/goccy/linuxwasm2go/p93.Fn2026
func Fn2026(m *base.Module, l0 int64)
//go:linkname Fn2030 github.com/goccy/linuxwasm2go/p86.Fn2030
func Fn2030(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2055 github.com/goccy/linuxwasm2go/p104.Fn2055
func Fn2055(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p88.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p61.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p43.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2124 github.com/goccy/linuxwasm2go/p64.Fn2124
func Fn2124(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p75.Fn2128
func Fn2128(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2130 github.com/goccy/linuxwasm2go/p104.Fn2130
func Fn2130(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2175 github.com/goccy/linuxwasm2go/p59.Fn2175
func Fn2175(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p104.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p31.Fn2364
func Fn2364(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2379 github.com/goccy/linuxwasm2go/p86.Fn2379
func Fn2379(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2393 github.com/goccy/linuxwasm2go/p87.Fn2393
func Fn2393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p70.Fn2447
func Fn2447(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p28.Fn2456
func Fn2456(m *base.Module)
//go:linkname Fn2475 github.com/goccy/linuxwasm2go/p65.Fn2475
func Fn2475(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2476 github.com/goccy/linuxwasm2go/p84.Fn2476
func Fn2476(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p98.Fn2567
func Fn2567(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2625 github.com/goccy/linuxwasm2go/p101.Fn2625
func Fn2625(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2634 github.com/goccy/linuxwasm2go/p100.Fn2634
func Fn2634(m *base.Module, l0 int64)
//go:linkname Fn2656 github.com/goccy/linuxwasm2go/p36.Fn2656
func Fn2656(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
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
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p89.Fn2704
func Fn2704(m *base.Module, l0 int64) int64
//go:linkname Fn2761 github.com/goccy/linuxwasm2go/p75.Fn2761
func Fn2761(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2821 github.com/goccy/linuxwasm2go/p85.Fn2821
func Fn2821(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2823 github.com/goccy/linuxwasm2go/p74.Fn2823
func Fn2823(m *base.Module, l0 int64) int32
//go:linkname Fn2829 github.com/goccy/linuxwasm2go/p69.Fn2829
func Fn2829(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p84.Fn2843
func Fn2843(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p75.Fn2876
func Fn2876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2878 github.com/goccy/linuxwasm2go/p63.Fn2878
func Fn2878(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2894 github.com/goccy/linuxwasm2go/p30.Fn2894
func Fn2894(m *base.Module, l0 int64) int64
//go:linkname Fn2907 github.com/goccy/linuxwasm2go/p95.Fn2907
func Fn2907(m *base.Module, l0 int64)
//go:linkname Fn2967 github.com/goccy/linuxwasm2go/p63.Fn2967
func Fn2967(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p98.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p100.Fn2985
func Fn2985(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2999 github.com/goccy/linuxwasm2go/p82.Fn2999
func Fn2999(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3013 github.com/goccy/linuxwasm2go/p43.Fn3013
func Fn3013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3025 github.com/goccy/linuxwasm2go/p93.Fn3025
func Fn3025(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p31.Fn3029
func Fn3029(m *base.Module, l0 int64)
//go:linkname Fn3037 github.com/goccy/linuxwasm2go/p90.Fn3037
func Fn3037(m *base.Module, l0 int64)
//go:linkname Fn3041 github.com/goccy/linuxwasm2go/p97.Fn3041
func Fn3041(m *base.Module, l0 int64)
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p97.Fn3042
func Fn3042(m *base.Module, l0 int64)
//go:linkname Fn3044 github.com/goccy/linuxwasm2go/p48.Fn3044
func Fn3044(m *base.Module, l0 int64)
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p90.Fn3051
func Fn3051(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3065 github.com/goccy/linuxwasm2go/p93.Fn3065
func Fn3065(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3075 github.com/goccy/linuxwasm2go/p48.Fn3075
func Fn3075(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3102 github.com/goccy/linuxwasm2go/p71.Fn3102
func Fn3102(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p104.Fn3178
func Fn3178(m *base.Module, l0 int64)
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p71.Fn3247
func Fn3247(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p96.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p86.Fn3275
func Fn3275(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn3281 github.com/goccy/linuxwasm2go/p103.Fn3281
func Fn3281(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3303 github.com/goccy/linuxwasm2go/p69.Fn3303
func Fn3303(m *base.Module, l0 int64) int64
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p90.Fn3311
func Fn3311(m *base.Module, l0 int64)
//go:linkname Fn3320 github.com/goccy/linuxwasm2go/p82.Fn3320
func Fn3320(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3326 github.com/goccy/linuxwasm2go/p103.Fn3326
func Fn3326(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3332 github.com/goccy/linuxwasm2go/p75.Fn3332
func Fn3332(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3341 github.com/goccy/linuxwasm2go/p70.Fn3341
func Fn3341(m *base.Module, l0 int64) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p42.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3351 github.com/goccy/linuxwasm2go/p96.Fn3351
func Fn3351(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3367 github.com/goccy/linuxwasm2go/p104.Fn3367
func Fn3367(m *base.Module, l0 int64)
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p101.Fn3368
func Fn3368(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3396 github.com/goccy/linuxwasm2go/p95.Fn3396
func Fn3396(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p61.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3413 github.com/goccy/linuxwasm2go/p98.Fn3413
func Fn3413(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p103.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3425 github.com/goccy/linuxwasm2go/p99.Fn3425
func Fn3425(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p48.Fn3429
func Fn3429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p76.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p24.Fn3517
func Fn3517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p66.Fn3519
func Fn3519(m *base.Module)
//go:linkname Fn3546 github.com/goccy/linuxwasm2go/p99.Fn3546
func Fn3546(m *base.Module, l0 int64)
//go:linkname Fn3581 github.com/goccy/linuxwasm2go/p101.Fn3581
func Fn3581(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3596 github.com/goccy/linuxwasm2go/p98.Fn3596
func Fn3596(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p40.Fn3614
func Fn3614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p86.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p66.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p66.Fn3653
func Fn3653(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3654 github.com/goccy/linuxwasm2go/p103.Fn3654
func Fn3654(m *base.Module, l0 int64)
//go:linkname Fn3667 github.com/goccy/linuxwasm2go/p55.Fn3667
func Fn3667(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3673 github.com/goccy/linuxwasm2go/p71.Fn3673
func Fn3673(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3695 github.com/goccy/linuxwasm2go/p104.Fn3695
func Fn3695(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn3696 github.com/goccy/linuxwasm2go/p103.Fn3696
func Fn3696(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn3702 github.com/goccy/linuxwasm2go/p101.Fn3702
func Fn3702(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p55.Fn3732
func Fn3732(m *base.Module, l0 int64)
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p76.Fn3752
func Fn3752(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p82.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3802 github.com/goccy/linuxwasm2go/p89.Fn3802
func Fn3802(m *base.Module, l0 int64)
//go:linkname Fn3826 github.com/goccy/linuxwasm2go/p85.Fn3826
func Fn3826(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3830 github.com/goccy/linuxwasm2go/p66.Fn3830
func Fn3830(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p103.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3863 github.com/goccy/linuxwasm2go/p102.Fn3863
func Fn3863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3869 github.com/goccy/linuxwasm2go/p70.Fn3869
func Fn3869(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3870 github.com/goccy/linuxwasm2go/p80.Fn3870
func Fn3870(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3871 github.com/goccy/linuxwasm2go/p86.Fn3871
func Fn3871(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p45.Fn3938
func Fn3938(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p90.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3965 github.com/goccy/linuxwasm2go/p59.Fn3965
func Fn3965(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3971 github.com/goccy/linuxwasm2go/p102.Fn3971
func Fn3971(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3979 github.com/goccy/linuxwasm2go/p41.Fn3979
func Fn3979(m *base.Module, l0 int64)
//go:linkname Fn3996 github.com/goccy/linuxwasm2go/p75.Fn3996
func Fn3996(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p79.Fn4014
func Fn4014(m *base.Module, l0 int64)
//go:linkname Fn4028 github.com/goccy/linuxwasm2go/p71.Fn4028
func Fn4028(m *base.Module, l0 int64)
//go:linkname Fn4083 github.com/goccy/linuxwasm2go/p75.Fn4083
func Fn4083(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4141 github.com/goccy/linuxwasm2go/p60.Fn4141
func Fn4141(m *base.Module, l0 int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p86.Fn4171
func Fn4171(m *base.Module, l0 int64) int64
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p84.Fn4173
func Fn4173(m *base.Module, l0 int64)
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p91.Fn4240
func Fn4240(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4261 github.com/goccy/linuxwasm2go/p98.Fn4261
func Fn4261(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4266 github.com/goccy/linuxwasm2go/p64.Fn4266
func Fn4266(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4275 github.com/goccy/linuxwasm2go/p78.Fn4275
func Fn4275(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4301 github.com/goccy/linuxwasm2go/p68.Fn4301
func Fn4301(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4349 github.com/goccy/linuxwasm2go/p51.Fn4349
func Fn4349(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p83.Fn4366
func Fn4366(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4380 github.com/goccy/linuxwasm2go/p89.Fn4380
func Fn4380(m *base.Module, l0 int64)
//go:linkname Fn4385 github.com/goccy/linuxwasm2go/p88.Fn4385
func Fn4385(m *base.Module, l0 int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p91.Fn4418
func Fn4418(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4420 github.com/goccy/linuxwasm2go/p97.Fn4420
func Fn4420(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4426 github.com/goccy/linuxwasm2go/p86.Fn4426
func Fn4426(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4506 github.com/goccy/linuxwasm2go/p99.Fn4506
func Fn4506(m *base.Module, l0 int64)
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4511 github.com/goccy/linuxwasm2go/p90.Fn4511
func Fn4511(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4533 github.com/goccy/linuxwasm2go/p31.Fn4533
func Fn4533(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p77.Fn4543
func Fn4543(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4546 github.com/goccy/linuxwasm2go/p96.Fn4546
func Fn4546(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4601 github.com/goccy/linuxwasm2go/p67.Fn4601
func Fn4601(m *base.Module, l0 int64)
//go:linkname Fn4604 github.com/goccy/linuxwasm2go/p67.Fn4604
func Fn4604(m *base.Module, l0 int64)
//go:linkname Fn4617 github.com/goccy/linuxwasm2go/p74.Fn4617
func Fn4617(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4645 github.com/goccy/linuxwasm2go/p61.Fn4645
func Fn4645(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p74.Fn4666
func Fn4666(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4674 github.com/goccy/linuxwasm2go/p101.Fn4674
func Fn4674(m *base.Module, l0 int64) int64
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p104.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p101.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4688 github.com/goccy/linuxwasm2go/p78.Fn4688
func Fn4688(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p17.Fn4691
func Fn4691(m *base.Module, l0 int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p103.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p97.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p93.Fn4730
func Fn4730(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4740 github.com/goccy/linuxwasm2go/p102.Fn4740
func Fn4740(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4763 github.com/goccy/linuxwasm2go/p100.Fn4763
func Fn4763(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4785 github.com/goccy/linuxwasm2go/p44.Fn4785
func Fn4785(m *base.Module, l0 int64) int32
//go:linkname Fn4806 github.com/goccy/linuxwasm2go/p85.Fn4806
func Fn4806(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4852 github.com/goccy/linuxwasm2go/p82.Fn4852
func Fn4852(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p88.Fn4873
func Fn4873(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4875 github.com/goccy/linuxwasm2go/p91.Fn4875
func Fn4875(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p2.Fn4997
func Fn4997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5041 github.com/goccy/linuxwasm2go/p69.Fn5041
func Fn5041(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5211 github.com/goccy/linuxwasm2go/p94.Fn5211
func Fn5211(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5223 github.com/goccy/linuxwasm2go/p39.Fn5223
func Fn5223(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5233 github.com/goccy/linuxwasm2go/p104.Fn5233
func Fn5233(m *base.Module, l0 int64) int32
//go:linkname Fn5284 github.com/goccy/linuxwasm2go/p72.Fn5284
func Fn5284(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5294 github.com/goccy/linuxwasm2go/p2.Fn5294
func Fn5294(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5301 github.com/goccy/linuxwasm2go/p94.Fn5301
func Fn5301(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5316 github.com/goccy/linuxwasm2go/p86.Fn5316
func Fn5316(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5361 github.com/goccy/linuxwasm2go/p66.Fn5361
func Fn5361(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5362 github.com/goccy/linuxwasm2go/p79.Fn5362
func Fn5362(m *base.Module, l0 int64)
//go:linkname Fn5370 github.com/goccy/linuxwasm2go/p75.Fn5370
func Fn5370(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5388 github.com/goccy/linuxwasm2go/p94.Fn5388
func Fn5388(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p63.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p67.Fn5418
func Fn5418(m *base.Module, l0 int64)
//go:linkname Fn5518 github.com/goccy/linuxwasm2go/p51.Fn5518
func Fn5518(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn5564 github.com/goccy/linuxwasm2go/p95.Fn5564
func Fn5564(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn5566 github.com/goccy/linuxwasm2go/p72.Fn5566
func Fn5566(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5569 github.com/goccy/linuxwasm2go/p53.Fn5569
func Fn5569(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5570 github.com/goccy/linuxwasm2go/p23.Fn5570
func Fn5570(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p102.Fn5594
func Fn5594(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5645 github.com/goccy/linuxwasm2go/p69.Fn5645
func Fn5645(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5850 github.com/goccy/linuxwasm2go/p95.Fn5850
func Fn5850(m *base.Module, l0 int64)
//go:linkname Fn5926 github.com/goccy/linuxwasm2go/p50.Fn5926
func Fn5926(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5943 github.com/goccy/linuxwasm2go/p72.Fn5943
func Fn5943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn6011 github.com/goccy/linuxwasm2go/p58.Fn6011
func Fn6011(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64)
//go:linkname Fn6103 github.com/goccy/linuxwasm2go/p90.Fn6103
func Fn6103(m *base.Module, l0 int64, l1 int32, l2 int32) int32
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
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p104.Fn6146
func Fn6146(m *base.Module, l0 int64) int64
//go:linkname Fn6151 github.com/goccy/linuxwasm2go/p98.Fn6151
func Fn6151(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6169 github.com/goccy/linuxwasm2go/p81.Fn6169
func Fn6169(m *base.Module, l0 int64)
//go:linkname Fn6192 github.com/goccy/linuxwasm2go/p86.Fn6192
func Fn6192(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6203 github.com/goccy/linuxwasm2go/p94.Fn6203
func Fn6203(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6216 github.com/goccy/linuxwasm2go/p95.Fn6216
func Fn6216(m *base.Module, l0 int64) int64
//go:linkname Fn6243 github.com/goccy/linuxwasm2go/p96.Fn6243
func Fn6243(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn6245 github.com/goccy/linuxwasm2go/p57.Fn6245
func Fn6245(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6283 github.com/goccy/linuxwasm2go/p21.Fn6283
func Fn6283(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p57.Fn6332
func Fn6332(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p100.Fn6336
func Fn6336(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6352 github.com/goccy/linuxwasm2go/p87.Fn6352
func Fn6352(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6354 github.com/goccy/linuxwasm2go/p69.Fn6354
func Fn6354(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn6397 github.com/goccy/linuxwasm2go/p50.Fn6397
func Fn6397(m *base.Module, l0 int64) int64
//go:linkname Fn6505 github.com/goccy/linuxwasm2go/p65.Fn6505
func Fn6505(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6602 github.com/goccy/linuxwasm2go/p50.Fn6602
func Fn6602(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6613 github.com/goccy/linuxwasm2go/p104.Fn6613
func Fn6613(m *base.Module, l0 int64)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6675 github.com/goccy/linuxwasm2go/p87.Fn6675
func Fn6675(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6686 github.com/goccy/linuxwasm2go/p103.Fn6686
func Fn6686(m *base.Module, l0 int64) int32
//go:linkname Fn6714 github.com/goccy/linuxwasm2go/p102.Fn6714
func Fn6714(m *base.Module, l0 int64)
//go:linkname Fn6718 github.com/goccy/linuxwasm2go/p103.Fn6718
func Fn6718(m *base.Module, l0 int64)
//go:linkname Fn6721 github.com/goccy/linuxwasm2go/p103.Fn6721
func Fn6721(m *base.Module, l0 int64)
//go:linkname Fn6764 github.com/goccy/linuxwasm2go/p102.Fn6764
func Fn6764(m *base.Module, l0 int64)
//go:linkname Fn6783 github.com/goccy/linuxwasm2go/p50.Fn6783
func Fn6783(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn6793 github.com/goccy/linuxwasm2go/p44.Fn6793
func Fn6793(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int64, l7 int64) int32
//go:linkname Fn6809 github.com/goccy/linuxwasm2go/p82.Fn6809
func Fn6809(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn6825 github.com/goccy/linuxwasm2go/p91.Fn6825
func Fn6825(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn6860 github.com/goccy/linuxwasm2go/p71.Fn6860
func Fn6860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6899 github.com/goccy/linuxwasm2go/p94.Fn6899
func Fn6899(m *base.Module, l0 int64) int32
//go:linkname Fn6900 github.com/goccy/linuxwasm2go/p98.Fn6900
func Fn6900(m *base.Module, l0 int64) int32
//go:linkname Fn6913 github.com/goccy/linuxwasm2go/p80.Fn6913
func Fn6913(m *base.Module, l0 int64)
//go:linkname Fn6949 github.com/goccy/linuxwasm2go/p83.Fn6949
func Fn6949(m *base.Module, l0 int64)
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p95.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn6972 github.com/goccy/linuxwasm2go/p71.Fn6972
func Fn6972(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p72.Fn6986
func Fn6986(m *base.Module, l0 int64) int32
//go:linkname Fn7012 github.com/goccy/linuxwasm2go/p84.Fn7012
func Fn7012(m *base.Module, l0 int64)
//go:linkname Fn7115 github.com/goccy/linuxwasm2go/p38.Fn7115
func Fn7115(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7370 github.com/goccy/linuxwasm2go/p99.Fn7370
func Fn7370(m *base.Module, l0 int64)
//go:linkname Fn7373 github.com/goccy/linuxwasm2go/p48.Fn7373
func Fn7373(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p39.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7390 github.com/goccy/linuxwasm2go/p96.Fn7390
func Fn7390(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7391 github.com/goccy/linuxwasm2go/p98.Fn7391
func Fn7391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p94.Fn7392
func Fn7392(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7396 github.com/goccy/linuxwasm2go/p102.Fn7396
func Fn7396(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p91.Fn7411
func Fn7411(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7412 github.com/goccy/linuxwasm2go/p89.Fn7412
func Fn7412(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7427 github.com/goccy/linuxwasm2go/p103.Fn7427
func Fn7427(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p97.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7429 github.com/goccy/linuxwasm2go/p101.Fn7429
func Fn7429(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7430 github.com/goccy/linuxwasm2go/p103.Fn7430
func Fn7430(m *base.Module, l0 int64)
//go:linkname Fn7431 github.com/goccy/linuxwasm2go/p75.Fn7431
func Fn7431(m *base.Module, l0 int64)
//go:linkname Fn7432 github.com/goccy/linuxwasm2go/p72.Fn7432
func Fn7432(m *base.Module, l0 int64) int64
//go:linkname Fn7433 github.com/goccy/linuxwasm2go/p98.Fn7433
func Fn7433(m *base.Module, l0 int64)
//go:linkname Fn7438 github.com/goccy/linuxwasm2go/p83.Fn7438
func Fn7438(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7442 github.com/goccy/linuxwasm2go/p103.Fn7442
func Fn7442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7443 github.com/goccy/linuxwasm2go/p100.Fn7443
func Fn7443(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7450 github.com/goccy/linuxwasm2go/p95.Fn7450
func Fn7450(m *base.Module, l0 int64) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7454 github.com/goccy/linuxwasm2go/p104.Fn7454
func Fn7454(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p99.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7480 github.com/goccy/linuxwasm2go/p95.Fn7480
func Fn7480(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7500 github.com/goccy/linuxwasm2go/p95.Fn7500
func Fn7500(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p27.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p100.Fn7582
func Fn7582(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7706 github.com/goccy/linuxwasm2go/p104.Fn7706
func Fn7706(m *base.Module, l0 int64) int64
//go:linkname Fn7710 github.com/goccy/linuxwasm2go/p27.Fn7710
func Fn7710(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7718 github.com/goccy/linuxwasm2go/p62.Fn7718
func Fn7718(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7764 github.com/goccy/linuxwasm2go/p46.Fn7764
func Fn7764(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn7818 github.com/goccy/linuxwasm2go/p98.Fn7818
func Fn7818(m *base.Module, l0 int64)
//go:linkname Fn7822 github.com/goccy/linuxwasm2go/p62.Fn7822
func Fn7822(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7823 github.com/goccy/linuxwasm2go/p59.Fn7823
func Fn7823(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7827 github.com/goccy/linuxwasm2go/p90.Fn7827
func Fn7827(m *base.Module, l0 int64)
//go:linkname Fn7929 github.com/goccy/linuxwasm2go/p89.Fn7929
func Fn7929(m *base.Module, l0 int64)
//go:linkname Fn7980 github.com/goccy/linuxwasm2go/p70.Fn7980
func Fn7980(m *base.Module, l0 int64)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8104 github.com/goccy/linuxwasm2go/p63.Fn8104
func Fn8104(m *base.Module, l0 int64)
//go:linkname Fn8107 github.com/goccy/linuxwasm2go/p97.Fn8107
func Fn8107(m *base.Module, l0 int64)
//go:linkname Fn8123 github.com/goccy/linuxwasm2go/p91.Fn8123
func Fn8123(m *base.Module, l0 int64)
//go:linkname Fn8196 github.com/goccy/linuxwasm2go/p35.Fn8196
func Fn8196(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p94.Fn8218
func Fn8218(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8220 github.com/goccy/linuxwasm2go/p61.Fn8220
func Fn8220(m *base.Module, l0 int64) int64
//go:linkname Fn8221 github.com/goccy/linuxwasm2go/p85.Fn8221
func Fn8221(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn8267 github.com/goccy/linuxwasm2go/p63.Fn8267
func Fn8267(m *base.Module, l0 int64)
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p99.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p86.Fn8314
func Fn8314(m *base.Module, l0 int64)
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p49.Fn8323
func Fn8323(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8342 github.com/goccy/linuxwasm2go/p101.Fn8342
func Fn8342(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8419 github.com/goccy/linuxwasm2go/p90.Fn8419
func Fn8419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p86.Fn8428
func Fn8428(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8445 github.com/goccy/linuxwasm2go/p98.Fn8445
func Fn8445(m *base.Module, l0 int64)
//go:linkname Fn8469 github.com/goccy/linuxwasm2go/p13.Fn8469
func Fn8469(m *base.Module, l0 int64)
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p104.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p93.Fn8664
func Fn8664(m *base.Module, l0 int64) int32
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p103.Fn8667
func Fn8667(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8703 github.com/goccy/linuxwasm2go/p80.Fn8703
func Fn8703(m *base.Module)
//go:linkname Fn8738 github.com/goccy/linuxwasm2go/p93.Fn8738
func Fn8738(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p58.Fn8744
func Fn8744(m *base.Module, l0 int64) int32
//go:linkname Fn8748 github.com/goccy/linuxwasm2go/p90.Fn8748
func Fn8748(m *base.Module, l0 int64)
//go:linkname Fn8774 github.com/goccy/linuxwasm2go/p14.Fn8774
func Fn8774(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8783 github.com/goccy/linuxwasm2go/p28.Fn8783
func Fn8783(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p98.Fn8792
func Fn8792(m *base.Module)
//go:linkname Fn8795 github.com/goccy/linuxwasm2go/p54.Fn8795
func Fn8795(m *base.Module, l0 int64) int32
//go:linkname Fn8840 github.com/goccy/linuxwasm2go/p104.Fn8840
func Fn8840(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p55.Fn8927
func Fn8927(m *base.Module)
//go:linkname Fn8946 github.com/goccy/linuxwasm2go/p86.Fn8946
func Fn8946(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8947 github.com/goccy/linuxwasm2go/p53.Fn8947
func Fn8947(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p93.Fn9024
func Fn9024(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9286 github.com/goccy/linuxwasm2go/p40.Fn9286
func Fn9286(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9296 github.com/goccy/linuxwasm2go/p81.Fn9296
func Fn9296(m *base.Module, l0 int64)
//go:linkname Fn9302 github.com/goccy/linuxwasm2go/p101.Fn9302
func Fn9302(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9323 github.com/goccy/linuxwasm2go/p96.Fn9323
func Fn9323(m *base.Module, l0 int64)
//go:linkname Fn9326 github.com/goccy/linuxwasm2go/p78.Fn9326
func Fn9326(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn9328 github.com/goccy/linuxwasm2go/p102.Fn9328
func Fn9328(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn9329 github.com/goccy/linuxwasm2go/p99.Fn9329
func Fn9329(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) int32
//go:linkname Fn9462 github.com/goccy/linuxwasm2go/p75.Fn9462
func Fn9462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9526 github.com/goccy/linuxwasm2go/p51.Fn9526
func Fn9526(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9674 github.com/goccy/linuxwasm2go/p68.Fn9674
func Fn9674(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9675 github.com/goccy/linuxwasm2go/p81.Fn9675
func Fn9675(m *base.Module, l0 int64)
//go:linkname Fn9956 github.com/goccy/linuxwasm2go/p33.Fn9956
func Fn9956(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn10004 github.com/goccy/linuxwasm2go/p93.Fn10004
func Fn10004(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10070 github.com/goccy/linuxwasm2go/p79.Fn10070
func Fn10070(m *base.Module, l0 int32)
//go:linkname Fn10140 github.com/goccy/linuxwasm2go/p92.Fn10140
func Fn10140(m *base.Module, l0 int64)
//go:linkname Fn10163 github.com/goccy/linuxwasm2go/p79.Fn10163
func Fn10163(m *base.Module, l0 int64)
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p96.Fn10181
func Fn10181(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p50.Fn10248
func Fn10248(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p99.Fn10357
func Fn10357(m *base.Module, l0 int64)
//go:linkname Fn10365 github.com/goccy/linuxwasm2go/p76.Fn10365
func Fn10365(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10451 github.com/goccy/linuxwasm2go/p101.Fn10451
func Fn10451(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10470 github.com/goccy/linuxwasm2go/p103.Fn10470
func Fn10470(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10484 github.com/goccy/linuxwasm2go/p94.Fn10484
func Fn10484(m *base.Module, l0 int64)
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10524 github.com/goccy/linuxwasm2go/p83.Fn10524
func Fn10524(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10576 github.com/goccy/linuxwasm2go/p39.Fn10576
func Fn10576(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10596 github.com/goccy/linuxwasm2go/p72.Fn10596
func Fn10596(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p76.Fn10634
func Fn10634(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10685 github.com/goccy/linuxwasm2go/p98.Fn10685
func Fn10685(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10696 github.com/goccy/linuxwasm2go/p79.Fn10696
func Fn10696(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10697 github.com/goccy/linuxwasm2go/p93.Fn10697
func Fn10697(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10724 github.com/goccy/linuxwasm2go/p31.Fn10724
func Fn10724(m *base.Module, l0 int64) int32
//go:linkname Fn10783 github.com/goccy/linuxwasm2go/p29.Fn10783
func Fn10783(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10786 github.com/goccy/linuxwasm2go/p62.Fn10786
func Fn10786(m *base.Module, l0 int64)
//go:linkname Fn10797 github.com/goccy/linuxwasm2go/p63.Fn10797
func Fn10797(m *base.Module, l0 int64)
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p70.Fn10805
func Fn10805(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p99.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10844 github.com/goccy/linuxwasm2go/p90.Fn10844
func Fn10844(m *base.Module, l0 int64)
//go:linkname Fn10858 github.com/goccy/linuxwasm2go/p51.Fn10858
func Fn10858(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10872 github.com/goccy/linuxwasm2go/p34.Fn10872
func Fn10872(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10914 github.com/goccy/linuxwasm2go/p69.Fn10914
func Fn10914(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p103.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10957 github.com/goccy/linuxwasm2go/p52.Fn10957
func Fn10957(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10983 github.com/goccy/linuxwasm2go/p72.Fn10983
func Fn10983(m *base.Module, l0 int64)
//go:linkname Fn11040 github.com/goccy/linuxwasm2go/p67.Fn11040
func Fn11040(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11043 github.com/goccy/linuxwasm2go/p74.Fn11043
func Fn11043(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11074 github.com/goccy/linuxwasm2go/p82.Fn11074
func Fn11074(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11075 github.com/goccy/linuxwasm2go/p89.Fn11075
func Fn11075(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11076 github.com/goccy/linuxwasm2go/p52.Fn11076
func Fn11076(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11097 github.com/goccy/linuxwasm2go/p97.Fn11097
func Fn11097(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn11418 github.com/goccy/linuxwasm2go/p93.Fn11418
func Fn11418(m *base.Module, l0 int64)
//go:linkname Fn11505 github.com/goccy/linuxwasm2go/p42.Fn11505
func Fn11505(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn11519 github.com/goccy/linuxwasm2go/p94.Fn11519
func Fn11519(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11601 github.com/goccy/linuxwasm2go/p102.Fn11601
func Fn11601(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11637 github.com/goccy/linuxwasm2go/p59.Fn11637
func Fn11637(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn11643 github.com/goccy/linuxwasm2go/p11.Fn11643
func Fn11643(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11783 github.com/goccy/linuxwasm2go/p66.Fn11783
func Fn11783(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11790 github.com/goccy/linuxwasm2go/p79.Fn11790
func Fn11790(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11796 github.com/goccy/linuxwasm2go/p98.Fn11796
func Fn11796(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11938 github.com/goccy/linuxwasm2go/p59.Fn11938
func Fn11938(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12161 github.com/goccy/linuxwasm2go/p43.Fn12161
func Fn12161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12330 github.com/goccy/linuxwasm2go/p86.Fn12330
func Fn12330(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12343 github.com/goccy/linuxwasm2go/p96.Fn12343
func Fn12343(m *base.Module, l0 int64)
//go:linkname Fn12345 github.com/goccy/linuxwasm2go/p93.Fn12345
func Fn12345(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12352 github.com/goccy/linuxwasm2go/p101.Fn12352
func Fn12352(m *base.Module, l0 int64)
//go:linkname Fn12359 github.com/goccy/linuxwasm2go/p52.Fn12359
func Fn12359(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn12382 github.com/goccy/linuxwasm2go/p75.Fn12382
func Fn12382(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12398 github.com/goccy/linuxwasm2go/p66.Fn12398
func Fn12398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p24.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12704 github.com/goccy/linuxwasm2go/p32.Fn12704
func Fn12704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12776 github.com/goccy/linuxwasm2go/p62.Fn12776
func Fn12776(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12819 github.com/goccy/linuxwasm2go/p66.Fn12819
func Fn12819(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12838 github.com/goccy/linuxwasm2go/p95.Fn12838
func Fn12838(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12910 github.com/goccy/linuxwasm2go/p51.Fn12910
func Fn12910(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12968 github.com/goccy/linuxwasm2go/p58.Fn12968
func Fn12968(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13017 github.com/goccy/linuxwasm2go/p103.Fn13017
func Fn13017(m *base.Module, l0 int64)
//go:linkname Fn13029 github.com/goccy/linuxwasm2go/p66.Fn13029
func Fn13029(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13031 github.com/goccy/linuxwasm2go/p93.Fn13031
func Fn13031(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13050 github.com/goccy/linuxwasm2go/p57.Fn13050
func Fn13050(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p89.Fn13200
func Fn13200(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13201 github.com/goccy/linuxwasm2go/p68.Fn13201
func Fn13201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13225 github.com/goccy/linuxwasm2go/p56.Fn13225
func Fn13225(m *base.Module, l0 int64)
//go:linkname Fn13229 github.com/goccy/linuxwasm2go/p95.Fn13229
func Fn13229(m *base.Module, l0 int64)
//go:linkname Fn13230 github.com/goccy/linuxwasm2go/p25.Fn13230
func Fn13230(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13241 github.com/goccy/linuxwasm2go/p94.Fn13241
func Fn13241(m *base.Module, l0 int64)
//go:linkname Fn13243 github.com/goccy/linuxwasm2go/p63.Fn13243
func Fn13243(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p59.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p88.Fn13249
func Fn13249(m *base.Module, l0 int64)
//go:linkname Fn13260 github.com/goccy/linuxwasm2go/p67.Fn13260
func Fn13260(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13262 github.com/goccy/linuxwasm2go/p95.Fn13262
func Fn13262(m *base.Module, l0 int64) int32
//go:linkname Fn13275 github.com/goccy/linuxwasm2go/p63.Fn13275
func Fn13275(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn13344 github.com/goccy/linuxwasm2go/p90.Fn13344
func Fn13344(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn13404 github.com/goccy/linuxwasm2go/p99.Fn13404
func Fn13404(m *base.Module, l0 int64)
//go:linkname Fn13421 github.com/goccy/linuxwasm2go/p104.Fn13421
func Fn13421(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13423 github.com/goccy/linuxwasm2go/p102.Fn13423
func Fn13423(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13464 github.com/goccy/linuxwasm2go/p99.Fn13464
func Fn13464(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13724 github.com/goccy/linuxwasm2go/p99.Fn13724
func Fn13724(m *base.Module, l0 int64) int32
//go:linkname Fn13789 github.com/goccy/linuxwasm2go/p54.Fn13789
func Fn13789(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn13809 github.com/goccy/linuxwasm2go/p72.Fn13809
func Fn13809(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14116 github.com/goccy/linuxwasm2go/p70.Fn14116
func Fn14116(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14125 github.com/goccy/linuxwasm2go/p89.Fn14125
func Fn14125(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn14126 github.com/goccy/linuxwasm2go/p102.Fn14126
func Fn14126(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p95.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14144 github.com/goccy/linuxwasm2go/p57.Fn14144
func Fn14144(m *base.Module, l0 int64) int32
//go:linkname Fn14145 github.com/goccy/linuxwasm2go/p84.Fn14145
func Fn14145(m *base.Module, l0 int64) int32
//go:linkname Fn14149 github.com/goccy/linuxwasm2go/p82.Fn14149
func Fn14149(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14150 github.com/goccy/linuxwasm2go/p80.Fn14150
func Fn14150(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p49.Fn14151
func Fn14151(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14157 github.com/goccy/linuxwasm2go/p80.Fn14157
func Fn14157(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14158 github.com/goccy/linuxwasm2go/p87.Fn14158
func Fn14158(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14161 github.com/goccy/linuxwasm2go/p62.Fn14161
func Fn14161(m *base.Module, l0 int64) int32
//go:linkname Fn14170 github.com/goccy/linuxwasm2go/p76.Fn14170
func Fn14170(m *base.Module, l0 int64) int32
//go:linkname Fn14180 github.com/goccy/linuxwasm2go/p77.Fn14180
func Fn14180(m *base.Module, l0 int64) int32
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p67.Fn14207
func Fn14207(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14293 github.com/goccy/linuxwasm2go/p93.Fn14293
func Fn14293(m *base.Module, l0 int64) int32
//go:linkname Fn14345 github.com/goccy/linuxwasm2go/p104.Fn14345
func Fn14345(m *base.Module, l0 int64) int64
//go:linkname Fn14428 github.com/goccy/linuxwasm2go/p95.Fn14428
func Fn14428(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14459 github.com/goccy/linuxwasm2go/p104.Fn14459
func Fn14459(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14470 github.com/goccy/linuxwasm2go/p104.Fn14470
func Fn14470(m *base.Module, l0 int64)
//go:linkname Fn14474 github.com/goccy/linuxwasm2go/p97.Fn14474
func Fn14474(m *base.Module, l0 int64) int32
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p48.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14543 github.com/goccy/linuxwasm2go/p93.Fn14543
func Fn14543(m *base.Module, l0 int64)
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p74.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14550 github.com/goccy/linuxwasm2go/p100.Fn14550
func Fn14550(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p64.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14560 github.com/goccy/linuxwasm2go/p64.Fn14560
func Fn14560(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p59.Fn14563
func Fn14563(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14579 github.com/goccy/linuxwasm2go/p100.Fn14579
func Fn14579(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14590 github.com/goccy/linuxwasm2go/p20.Fn14590
func Fn14590(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14593 github.com/goccy/linuxwasm2go/p82.Fn14593
func Fn14593(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14607 github.com/goccy/linuxwasm2go/p104.Fn14607
func Fn14607(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14609 github.com/goccy/linuxwasm2go/p103.Fn14609
func Fn14609(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p98.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p88.Fn14634
func Fn14634(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14635 github.com/goccy/linuxwasm2go/p99.Fn14635
func Fn14635(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p85.Fn14645
func Fn14645(m *base.Module, l0 int64)
