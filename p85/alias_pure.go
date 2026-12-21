//go:build !arm64 && (!amd64 || !amd64.v2)

package p85

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn120 github.com/goccy/linuxwasm2go/p62.Fn120
func Fn120(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn262 github.com/goccy/linuxwasm2go/p104.Fn262
func Fn262(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p74.Fn278
func Fn278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn294 github.com/goccy/linuxwasm2go/p74.Fn294
func Fn294(m *base.Module, l0 int64) int64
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
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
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
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn523 github.com/goccy/linuxwasm2go/p103.Fn523
func Fn523(m *base.Module, l0 int64)
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn531 github.com/goccy/linuxwasm2go/p101.Fn531
func Fn531(m *base.Module, l0 int64)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p35.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn615 github.com/goccy/linuxwasm2go/p101.Fn615
func Fn615(m *base.Module, l0 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn627 github.com/goccy/linuxwasm2go/p97.Fn627
func Fn627(m *base.Module)
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p78.Fn760
func Fn760(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn946 github.com/goccy/linuxwasm2go/p28.Fn946
func Fn946(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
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
//go:linkname Fn1042 github.com/goccy/linuxwasm2go/p100.Fn1042
func Fn1042(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p102.Fn1044
func Fn1044(m *base.Module, l0 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p53.Fn1080
func Fn1080(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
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
//go:linkname Fn1116 github.com/goccy/linuxwasm2go/p102.Fn1116
func Fn1116(m *base.Module, l0 int64)
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p97.Fn1123
func Fn1123(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1127 github.com/goccy/linuxwasm2go/p103.Fn1127
func Fn1127(m *base.Module) int32
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p93.Fn1128
func Fn1128(m *base.Module)
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p96.Fn1130
func Fn1130(m *base.Module, l0 int64)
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
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p79.Fn1183
func Fn1183(m *base.Module, l0 int64)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p55.Fn1185
func Fn1185(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1186 github.com/goccy/linuxwasm2go/p27.Fn1186
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1213 github.com/goccy/linuxwasm2go/p104.Fn1213
func Fn1213(m *base.Module)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p104.Fn1214
func Fn1214(m *base.Module)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p49.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p47.Fn1239
func Fn1239(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p104.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1291 github.com/goccy/linuxwasm2go/p96.Fn1291
func Fn1291(m *base.Module, l0 int64)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p96.Fn1297
func Fn1297(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p74.Fn1326
func Fn1326(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p105.Fn1346
func Fn1346(m *base.Module, l0 int64) int64
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p102.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1362 github.com/goccy/linuxwasm2go/p105.Fn1362
func Fn1362(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p103.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p87.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1386 github.com/goccy/linuxwasm2go/p103.Fn1386
func Fn1386(m *base.Module)
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p70.Fn1395
func Fn1395(m *base.Module, l0 int64, l1 int64, l2 int32)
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
//go:linkname Fn1441 github.com/goccy/linuxwasm2go/p87.Fn1441
func Fn1441(m *base.Module) int64
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p102.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p104.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1660 github.com/goccy/linuxwasm2go/p26.Fn1660
func Fn1660(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32) int64
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p56.Fn1706
func Fn1706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p100.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p86.Fn1988
func Fn1988(m *base.Module, l0 int64)
//go:linkname Fn1992 github.com/goccy/linuxwasm2go/p34.Fn1992
func Fn1992(m *base.Module, l0 int64)
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p55.Fn2009
func Fn2009(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2102 github.com/goccy/linuxwasm2go/p92.Fn2102
func Fn2102(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p56.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p56.Fn2148
func Fn2148(m *base.Module, l0 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p47.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p31.Fn2364
func Fn2364(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p66.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p70.Fn2447
func Fn2447(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p105.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p70.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2604 github.com/goccy/linuxwasm2go/p54.Fn2604
func Fn2604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2634 github.com/goccy/linuxwasm2go/p100.Fn2634
func Fn2634(m *base.Module, l0 int64)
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
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p31.Fn3029
func Fn3029(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p97.Fn3042
func Fn3042(m *base.Module, l0 int64)
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p69.Fn3052
func Fn3052(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3061 github.com/goccy/linuxwasm2go/p55.Fn3061
func Fn3061(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p100.Fn3171
func Fn3171(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3187 github.com/goccy/linuxwasm2go/p73.Fn3187
func Fn3187(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3260 github.com/goccy/linuxwasm2go/p81.Fn3260
func Fn3260(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p87.Fn3271
func Fn3271(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p33.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p101.Fn3368
func Fn3368(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3397 github.com/goccy/linuxwasm2go/p104.Fn3397
func Fn3397(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3401 github.com/goccy/linuxwasm2go/p82.Fn3401
func Fn3401(m *base.Module, l0 int64)
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p101.Fn3414
func Fn3414(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3583 github.com/goccy/linuxwasm2go/p51.Fn3583
func Fn3583(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3590 github.com/goccy/linuxwasm2go/p73.Fn3590
func Fn3590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p86.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3650 github.com/goccy/linuxwasm2go/p32.Fn3650
func Fn3650(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3702 github.com/goccy/linuxwasm2go/p101.Fn3702
func Fn3702(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3824 github.com/goccy/linuxwasm2go/p76.Fn3824
func Fn3824(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3871 github.com/goccy/linuxwasm2go/p86.Fn3871
func Fn3871(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p104.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn3926 github.com/goccy/linuxwasm2go/p105.Fn3926
func Fn3926(m *base.Module, l0 int64)
//go:linkname Fn3928 github.com/goccy/linuxwasm2go/p104.Fn3928
func Fn3928(m *base.Module, l0 int64)
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p105.Fn3948
func Fn3948(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p70.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p31.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4122 github.com/goccy/linuxwasm2go/p102.Fn4122
func Fn4122(m *base.Module, l0 int64)
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p92.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4238 github.com/goccy/linuxwasm2go/p96.Fn4238
func Fn4238(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p89.Fn4243
func Fn4243(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4262 github.com/goccy/linuxwasm2go/p92.Fn4262
func Fn4262(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn4271 github.com/goccy/linuxwasm2go/p88.Fn4271
func Fn4271(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4301 github.com/goccy/linuxwasm2go/p68.Fn4301
func Fn4301(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4385 github.com/goccy/linuxwasm2go/p88.Fn4385
func Fn4385(m *base.Module, l0 int64)
//go:linkname Fn4506 github.com/goccy/linuxwasm2go/p99.Fn4506
func Fn4506(m *base.Module, l0 int64)
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4511 github.com/goccy/linuxwasm2go/p90.Fn4511
func Fn4511(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4514 github.com/goccy/linuxwasm2go/p99.Fn4514
func Fn4514(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4606 github.com/goccy/linuxwasm2go/p105.Fn4606
func Fn4606(m *base.Module, l0 int64)
//go:linkname Fn4607 github.com/goccy/linuxwasm2go/p99.Fn4607
func Fn4607(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4608 github.com/goccy/linuxwasm2go/p104.Fn4608
func Fn4608(m *base.Module, l0 int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p104.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4686 github.com/goccy/linuxwasm2go/p95.Fn4686
func Fn4686(m *base.Module, l0 int64)
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p97.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4719 github.com/goccy/linuxwasm2go/p95.Fn4719
func Fn4719(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p105.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p102.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p95.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p94.Fn4874
func Fn4874(m *base.Module, l0 int64) int32
//go:linkname Fn4878 github.com/goccy/linuxwasm2go/p93.Fn4878
func Fn4878(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p63.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p56.Fn4890
func Fn4890(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4896 github.com/goccy/linuxwasm2go/p67.Fn4896
func Fn4896(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p2.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p2.Fn4997
func Fn4997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p2.Fn5001
func Fn5001(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5020 github.com/goccy/linuxwasm2go/p56.Fn5020
func Fn5020(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5030 github.com/goccy/linuxwasm2go/p50.Fn5030
func Fn5030(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5102 github.com/goccy/linuxwasm2go/p27.Fn5102
func Fn5102(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn5192 github.com/goccy/linuxwasm2go/p103.Fn5192
func Fn5192(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p82.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p84.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p49.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5370 github.com/goccy/linuxwasm2go/p75.Fn5370
func Fn5370(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5372 github.com/goccy/linuxwasm2go/p12.Fn5372
func Fn5372(m *base.Module, l0 int64)
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p63.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p63.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p40.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6086 github.com/goccy/linuxwasm2go/p56.Fn6086
func Fn6086(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6093 github.com/goccy/linuxwasm2go/p100.Fn6093
func Fn6093(m *base.Module, l0 int64)
//go:linkname Fn6120 github.com/goccy/linuxwasm2go/p44.Fn6120
func Fn6120(m *base.Module, l0 int64) int32
//go:linkname Fn6130 github.com/goccy/linuxwasm2go/p104.Fn6130
func Fn6130(m *base.Module, l0 int64) int64
//go:linkname Fn6145 github.com/goccy/linuxwasm2go/p80.Fn6145
func Fn6145(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6227 github.com/goccy/linuxwasm2go/p77.Fn6227
func Fn6227(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6260 github.com/goccy/linuxwasm2go/p94.Fn6260
func Fn6260(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6283 github.com/goccy/linuxwasm2go/p21.Fn6283
func Fn6283(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6469 github.com/goccy/linuxwasm2go/p34.Fn6469
func Fn6469(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6479 github.com/goccy/linuxwasm2go/p26.Fn6479
func Fn6479(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6480 github.com/goccy/linuxwasm2go/p38.Fn6480
func Fn6480(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6671 github.com/goccy/linuxwasm2go/p103.Fn6671
func Fn6671(m *base.Module, l0 int64) int32
//go:linkname Fn6680 github.com/goccy/linuxwasm2go/p102.Fn6680
func Fn6680(m *base.Module, l0 int64) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p102.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6711 github.com/goccy/linuxwasm2go/p102.Fn6711
func Fn6711(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p12.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6907 github.com/goccy/linuxwasm2go/p94.Fn6907
func Fn6907(m *base.Module, l0 int32) int64
//go:linkname Fn6908 github.com/goccy/linuxwasm2go/p44.Fn6908
func Fn6908(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6943 github.com/goccy/linuxwasm2go/p98.Fn6943
func Fn6943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6963 github.com/goccy/linuxwasm2go/p100.Fn6963
func Fn6963(m *base.Module, l0 int64) int32
//go:linkname Fn6972 github.com/goccy/linuxwasm2go/p71.Fn6972
func Fn6972(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn7018 github.com/goccy/linuxwasm2go/p105.Fn7018
func Fn7018(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn7138 github.com/goccy/linuxwasm2go/p35.Fn7138
func Fn7138(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7139 github.com/goccy/linuxwasm2go/p58.Fn7139
func Fn7139(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7145 github.com/goccy/linuxwasm2go/p86.Fn7145
func Fn7145(m *base.Module, l0 int64) int32
//go:linkname Fn7179 github.com/goccy/linuxwasm2go/p80.Fn7179
func Fn7179(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7209 github.com/goccy/linuxwasm2go/p102.Fn7209
func Fn7209(m *base.Module, l0 int64)
//go:linkname Fn7360 github.com/goccy/linuxwasm2go/p98.Fn7360
func Fn7360(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p97.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7438 github.com/goccy/linuxwasm2go/p83.Fn7438
func Fn7438(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p99.Fn7456
func Fn7456(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p104.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p101.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7464 github.com/goccy/linuxwasm2go/p61.Fn7464
func Fn7464(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int32
//go:linkname Fn7480 github.com/goccy/linuxwasm2go/p95.Fn7480
func Fn7480(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p79.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7581 github.com/goccy/linuxwasm2go/p101.Fn7581
func Fn7581(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p83.Fn7590
func Fn7590(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p45.Fn7611
func Fn7611(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7681 github.com/goccy/linuxwasm2go/p39.Fn7681
func Fn7681(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7683 github.com/goccy/linuxwasm2go/p61.Fn7683
func Fn7683(m *base.Module, l0 int64) int32
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p100.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p78.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p72.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p103.Fn8087
func Fn8087(m *base.Module, l0 int64) int64
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p70.Fn8192
func Fn8192(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p92.Fn8215
func Fn8215(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8227 github.com/goccy/linuxwasm2go/p104.Fn8227
func Fn8227(m *base.Module, l0 int64)
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p99.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8378 github.com/goccy/linuxwasm2go/p92.Fn8378
func Fn8378(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8419 github.com/goccy/linuxwasm2go/p90.Fn8419
func Fn8419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p86.Fn8428
func Fn8428(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8783 github.com/goccy/linuxwasm2go/p28.Fn8783
func Fn8783(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8848 github.com/goccy/linuxwasm2go/p89.Fn8848
func Fn8848(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p68.Fn9055
func Fn9055(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9097 github.com/goccy/linuxwasm2go/p79.Fn9097
func Fn9097(m *base.Module, l0 int64)
//go:linkname Fn9907 github.com/goccy/linuxwasm2go/p62.Fn9907
func Fn9907(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9944 github.com/goccy/linuxwasm2go/p104.Fn9944
func Fn9944(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9952 github.com/goccy/linuxwasm2go/p90.Fn9952
func Fn9952(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9954 github.com/goccy/linuxwasm2go/p62.Fn9954
func Fn9954(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9958 github.com/goccy/linuxwasm2go/p83.Fn9958
func Fn9958(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9960 github.com/goccy/linuxwasm2go/p91.Fn9960
func Fn9960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9962 github.com/goccy/linuxwasm2go/p68.Fn9962
func Fn9962(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p96.Fn10181
func Fn10181(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10356 github.com/goccy/linuxwasm2go/p89.Fn10356
func Fn10356(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p99.Fn10357
func Fn10357(m *base.Module, l0 int64)
//go:linkname Fn10361 github.com/goccy/linuxwasm2go/p50.Fn10361
func Fn10361(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10365 github.com/goccy/linuxwasm2go/p76.Fn10365
func Fn10365(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn10419 github.com/goccy/linuxwasm2go/p88.Fn10419
func Fn10419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10421 github.com/goccy/linuxwasm2go/p63.Fn10421
func Fn10421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10427 github.com/goccy/linuxwasm2go/p104.Fn10427
func Fn10427(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10470 github.com/goccy/linuxwasm2go/p103.Fn10470
func Fn10470(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p93.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10513 github.com/goccy/linuxwasm2go/p97.Fn10513
func Fn10513(m *base.Module, l0 int64) int32
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p47.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10532 github.com/goccy/linuxwasm2go/p95.Fn10532
func Fn10532(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10536 github.com/goccy/linuxwasm2go/p52.Fn10536
func Fn10536(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn10539 github.com/goccy/linuxwasm2go/p103.Fn10539
func Fn10539(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10561 github.com/goccy/linuxwasm2go/p101.Fn10561
func Fn10561(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10574 github.com/goccy/linuxwasm2go/p77.Fn10574
func Fn10574(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10575 github.com/goccy/linuxwasm2go/p91.Fn10575
func Fn10575(m *base.Module, l0 int64) int64
//go:linkname Fn10597 github.com/goccy/linuxwasm2go/p105.Fn10597
func Fn10597(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10608 github.com/goccy/linuxwasm2go/p76.Fn10608
func Fn10608(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10670 github.com/goccy/linuxwasm2go/p101.Fn10670
func Fn10670(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10724 github.com/goccy/linuxwasm2go/p31.Fn10724
func Fn10724(m *base.Module, l0 int64) int32
//go:linkname Fn10743 github.com/goccy/linuxwasm2go/p66.Fn10743
func Fn10743(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10748 github.com/goccy/linuxwasm2go/p66.Fn10748
func Fn10748(m *base.Module, l0 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p99.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10861 github.com/goccy/linuxwasm2go/p104.Fn10861
func Fn10861(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn10862 github.com/goccy/linuxwasm2go/p33.Fn10862
func Fn10862(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10986 github.com/goccy/linuxwasm2go/p63.Fn10986
func Fn10986(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11208 github.com/goccy/linuxwasm2go/p60.Fn11208
func Fn11208(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn11215 github.com/goccy/linuxwasm2go/p92.Fn11215
func Fn11215(m *base.Module, l0 int64)
//go:linkname Fn11219 github.com/goccy/linuxwasm2go/p74.Fn11219
func Fn11219(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11391 github.com/goccy/linuxwasm2go/p81.Fn11391
func Fn11391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11514 github.com/goccy/linuxwasm2go/p71.Fn11514
func Fn11514(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p104.Fn11603
func Fn11603(m *base.Module, l0 int64)
//go:linkname Fn11773 github.com/goccy/linuxwasm2go/p74.Fn11773
func Fn11773(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11778 github.com/goccy/linuxwasm2go/p65.Fn11778
func Fn11778(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11792 github.com/goccy/linuxwasm2go/p80.Fn11792
func Fn11792(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12230 github.com/goccy/linuxwasm2go/p100.Fn12230
func Fn12230(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12349 github.com/goccy/linuxwasm2go/p69.Fn12349
func Fn12349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int64
//go:linkname Fn12403 github.com/goccy/linuxwasm2go/p87.Fn12403
func Fn12403(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p90.Fn12432
func Fn12432(m *base.Module, l0 int64)
//go:linkname Fn12481 github.com/goccy/linuxwasm2go/p53.Fn12481
func Fn12481(m *base.Module, l0 int64)
//go:linkname Fn12494 github.com/goccy/linuxwasm2go/p104.Fn12494
func Fn12494(m *base.Module, l0 int64)
//go:linkname Fn12500 github.com/goccy/linuxwasm2go/p49.Fn12500
func Fn12500(m *base.Module, l0 int64)
//go:linkname Fn12501 github.com/goccy/linuxwasm2go/p81.Fn12501
func Fn12501(m *base.Module, l0 int64) int32
//go:linkname Fn12502 github.com/goccy/linuxwasm2go/p17.Fn12502
func Fn12502(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p24.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12626 github.com/goccy/linuxwasm2go/p69.Fn12626
func Fn12626(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12628 github.com/goccy/linuxwasm2go/p72.Fn12628
func Fn12628(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p28.Fn12723
func Fn12723(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12735 github.com/goccy/linuxwasm2go/p81.Fn12735
func Fn12735(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn12741 github.com/goccy/linuxwasm2go/p104.Fn12741
func Fn12741(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12819 github.com/goccy/linuxwasm2go/p66.Fn12819
func Fn12819(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12826 github.com/goccy/linuxwasm2go/p71.Fn12826
func Fn12826(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12841 github.com/goccy/linuxwasm2go/p60.Fn12841
func Fn12841(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn13026 github.com/goccy/linuxwasm2go/p79.Fn13026
func Fn13026(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn13385 github.com/goccy/linuxwasm2go/p101.Fn13385
func Fn13385(m *base.Module, l0 int64)
//go:linkname Fn13389 github.com/goccy/linuxwasm2go/p54.Fn13389
func Fn13389(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13390 github.com/goccy/linuxwasm2go/p78.Fn13390
func Fn13390(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13424 github.com/goccy/linuxwasm2go/p95.Fn13424
func Fn13424(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13482 github.com/goccy/linuxwasm2go/p30.Fn13482
func Fn13482(m *base.Module, l0 int64)
//go:linkname Fn13706 github.com/goccy/linuxwasm2go/p66.Fn13706
func Fn13706(m *base.Module, l0 int64) int32
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p105.Fn13925
func Fn13925(m *base.Module, l0 int64) int32
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13931 github.com/goccy/linuxwasm2go/p71.Fn13931
func Fn13931(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13959 github.com/goccy/linuxwasm2go/p64.Fn13959
func Fn13959(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p39.Fn14051
func Fn14051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p100.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p94.Fn14119
func Fn14119(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14256 github.com/goccy/linuxwasm2go/p95.Fn14256
func Fn14256(m *base.Module, l0 int64)
//go:linkname Fn14273 github.com/goccy/linuxwasm2go/p72.Fn14273
func Fn14273(m *base.Module, l0 int64)
//go:linkname Fn14274 github.com/goccy/linuxwasm2go/p92.Fn14274
func Fn14274(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14286 github.com/goccy/linuxwasm2go/p104.Fn14286
func Fn14286(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn14322 github.com/goccy/linuxwasm2go/p79.Fn14322
func Fn14322(m *base.Module, l0 int64)
//go:linkname Fn14424 github.com/goccy/linuxwasm2go/p73.Fn14424
func Fn14424(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14454 github.com/goccy/linuxwasm2go/p94.Fn14454
func Fn14454(m *base.Module, l0 int64)
//go:linkname Fn14459 github.com/goccy/linuxwasm2go/p104.Fn14459
func Fn14459(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p48.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p81.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p74.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14550 github.com/goccy/linuxwasm2go/p100.Fn14550
func Fn14550(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14552 github.com/goccy/linuxwasm2go/p42.Fn14552
func Fn14552(m *base.Module, l0 int64) int64
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p103.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14625 github.com/goccy/linuxwasm2go/p84.Fn14625
func Fn14625(m *base.Module, l0 int64)
//go:linkname Fn15791 github.com/goccy/linuxwasm2go/p18.Fn15791
func Fn15791(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15793 github.com/goccy/linuxwasm2go/p29.Fn15793
func Fn15793(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15794 github.com/goccy/linuxwasm2go/p6.Fn15794
func Fn15794(m *base.Module, l0 int64, l1 int32)
