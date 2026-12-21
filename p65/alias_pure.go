//go:build !arm64 && (!amd64 || !amd64.v2)

package p65

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn124 github.com/goccy/linuxwasm2go/p105.Fn124
func Fn124(m *base.Module)
//go:linkname Fn135 github.com/goccy/linuxwasm2go/p97.Fn135
func Fn135(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p62.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p101.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn276 github.com/goccy/linuxwasm2go/p88.Fn276
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int64) int32
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p74.Fn278
func Fn278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn372 github.com/goccy/linuxwasm2go/p83.Fn372
func Fn372(m *base.Module, l0 int64)
//go:linkname Fn382 github.com/goccy/linuxwasm2go/p62.Fn382
func Fn382(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn419 github.com/goccy/linuxwasm2go/p93.Fn419
func Fn419(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn528 github.com/goccy/linuxwasm2go/p101.Fn528
func Fn528(m *base.Module, l0 int64)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p35.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p64.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn678 github.com/goccy/linuxwasm2go/p99.Fn678
func Fn678(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn681 github.com/goccy/linuxwasm2go/p77.Fn681
func Fn681(m *base.Module, l0 int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn812 github.com/goccy/linuxwasm2go/p103.Fn812
func Fn812(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p92.Fn820
func Fn820(m *base.Module, l0 int64) int64
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p104.Fn1008
func Fn1008(m *base.Module) int64
//go:linkname Fn1012 github.com/goccy/linuxwasm2go/p99.Fn1012
func Fn1012(m *base.Module, l0 int64)
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p99.Fn1029
func Fn1029(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p105.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p53.Fn1080
func Fn1080(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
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
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p30.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p96.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p104.Fn1139
func Fn1139(m *base.Module, l0 int64)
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
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1296 github.com/goccy/linuxwasm2go/p93.Fn1296
func Fn1296(m *base.Module, l0 int64)
//go:linkname Fn1299 github.com/goccy/linuxwasm2go/p88.Fn1299
func Fn1299(m *base.Module, l0 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1348 github.com/goccy/linuxwasm2go/p96.Fn1348
func Fn1348(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p102.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p103.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p87.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p76.Fn1376
func Fn1376(m *base.Module, l0 int64) int64
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p56.Fn1383
func Fn1383(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p92.Fn1384
func Fn1384(m *base.Module, l0 int64)
//go:linkname Fn1385 github.com/goccy/linuxwasm2go/p101.Fn1385
func Fn1385(m *base.Module, l0 int32) int64
//go:linkname Fn1386 github.com/goccy/linuxwasm2go/p103.Fn1386
func Fn1386(m *base.Module)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1412 github.com/goccy/linuxwasm2go/p97.Fn1412
func Fn1412(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p86.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1432 github.com/goccy/linuxwasm2go/p90.Fn1432
func Fn1432(m *base.Module, l0 int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p76.Fn1562
func Fn1562(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p73.Fn1596
func Fn1596(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p102.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1707 github.com/goccy/linuxwasm2go/p97.Fn1707
func Fn1707(m *base.Module, l0 int64)
//go:linkname Fn1824 github.com/goccy/linuxwasm2go/p94.Fn1824
func Fn1824(m *base.Module, l0 int64)
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1982 github.com/goccy/linuxwasm2go/p105.Fn1982
func Fn1982(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1989 github.com/goccy/linuxwasm2go/p98.Fn1989
func Fn1989(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2033 github.com/goccy/linuxwasm2go/p76.Fn2033
func Fn2033(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2034 github.com/goccy/linuxwasm2go/p74.Fn2034
func Fn2034(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p88.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p104.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p56.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p105.Fn2112
func Fn2112(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2124 github.com/goccy/linuxwasm2go/p64.Fn2124
func Fn2124(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p56.Fn2148
func Fn2148(m *base.Module, l0 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p31.Fn2364
func Fn2364(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2389 github.com/goccy/linuxwasm2go/p48.Fn2389
func Fn2389(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2398 github.com/goccy/linuxwasm2go/p35.Fn2398
func Fn2398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p19.Fn2473
func Fn2473(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn2477 github.com/goccy/linuxwasm2go/p102.Fn2477
func Fn2477(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p73.Fn2614
func Fn2614(m *base.Module, l0 int32) int32
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2621 github.com/goccy/linuxwasm2go/p100.Fn2621
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p100.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2648 github.com/goccy/linuxwasm2go/p101.Fn2648
func Fn2648(m *base.Module, l0 int64)
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p52.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p36.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2682 github.com/goccy/linuxwasm2go/p79.Fn2682
func Fn2682(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2683 github.com/goccy/linuxwasm2go/p79.Fn2683
func Fn2683(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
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
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2702 github.com/goccy/linuxwasm2go/p44.Fn2702
func Fn2702(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2703 github.com/goccy/linuxwasm2go/p38.Fn2703
func Fn2703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2710 github.com/goccy/linuxwasm2go/p60.Fn2710
func Fn2710(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2722 github.com/goccy/linuxwasm2go/p61.Fn2722
func Fn2722(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2851 github.com/goccy/linuxwasm2go/p87.Fn2851
func Fn2851(m *base.Module, l0 int64)
//go:linkname Fn2862 github.com/goccy/linuxwasm2go/p71.Fn2862
func Fn2862(m *base.Module, l0 int64) int64
//go:linkname Fn2890 github.com/goccy/linuxwasm2go/p54.Fn2890
func Fn2890(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2896 github.com/goccy/linuxwasm2go/p57.Fn2896
func Fn2896(m *base.Module, l0 int64) int64
//go:linkname Fn2900 github.com/goccy/linuxwasm2go/p64.Fn2900
func Fn2900(m *base.Module, l0 int64)
//go:linkname Fn2935 github.com/goccy/linuxwasm2go/p81.Fn2935
func Fn2935(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p82.Fn2948
func Fn2948(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2953 github.com/goccy/linuxwasm2go/p68.Fn2953
func Fn2953(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn2964 github.com/goccy/linuxwasm2go/p73.Fn2964
func Fn2964(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2967 github.com/goccy/linuxwasm2go/p63.Fn2967
func Fn2967(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p98.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2991 github.com/goccy/linuxwasm2go/p69.Fn2991
func Fn2991(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3000 github.com/goccy/linuxwasm2go/p72.Fn3000
func Fn3000(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3105 github.com/goccy/linuxwasm2go/p104.Fn3105
func Fn3105(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3144 github.com/goccy/linuxwasm2go/p93.Fn3144
func Fn3144(m *base.Module, l0 int64)
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p98.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p100.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3199 github.com/goccy/linuxwasm2go/p104.Fn3199
func Fn3199(m *base.Module, l0 int64)
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p89.Fn3203
func Fn3203(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3209 github.com/goccy/linuxwasm2go/p100.Fn3209
func Fn3209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3213 github.com/goccy/linuxwasm2go/p100.Fn3213
func Fn3213(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p88.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3238 github.com/goccy/linuxwasm2go/p68.Fn3238
func Fn3238(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p74.Fn3242
func Fn3242(m *base.Module, l0 int32, l1 int64, l2 int32) int32
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p71.Fn3244
func Fn3244(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3245 github.com/goccy/linuxwasm2go/p71.Fn3245
func Fn3245(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p63.Fn3246
func Fn3246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3253 github.com/goccy/linuxwasm2go/p63.Fn3253
func Fn3253(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32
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
//go:linkname Fn3342 github.com/goccy/linuxwasm2go/p88.Fn3342
func Fn3342(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3401 github.com/goccy/linuxwasm2go/p82.Fn3401
func Fn3401(m *base.Module, l0 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p72.Fn3451
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p104.Fn3456
func Fn3456(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3491 github.com/goccy/linuxwasm2go/p88.Fn3491
func Fn3491(m *base.Module, l0 int64) int32
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p101.Fn3494
func Fn3494(m *base.Module, l0 int64)
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p99.Fn3505
func Fn3505(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p74.Fn3516
func Fn3516(m *base.Module, l0 int64)
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p103.Fn3738
func Fn3738(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p62.Fn3751
func Fn3751(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3784 github.com/goccy/linuxwasm2go/p73.Fn3784
func Fn3784(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3859 github.com/goccy/linuxwasm2go/p105.Fn3859
func Fn3859(m *base.Module, l0 int64)
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p70.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p31.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4010 github.com/goccy/linuxwasm2go/p102.Fn4010
func Fn4010(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4122 github.com/goccy/linuxwasm2go/p102.Fn4122
func Fn4122(m *base.Module, l0 int64)
//go:linkname Fn4185 github.com/goccy/linuxwasm2go/p71.Fn4185
func Fn4185(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p94.Fn4874
func Fn4874(m *base.Module, l0 int64) int32
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p2.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5030 github.com/goccy/linuxwasm2go/p50.Fn5030
func Fn5030(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5133 github.com/goccy/linuxwasm2go/p36.Fn5133
func Fn5133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5140 github.com/goccy/linuxwasm2go/p44.Fn5140
func Fn5140(m *base.Module, l0 int64) int32
//go:linkname Fn5142 github.com/goccy/linuxwasm2go/p69.Fn5142
func Fn5142(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p82.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5317 github.com/goccy/linuxwasm2go/p80.Fn5317
func Fn5317(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p50.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p84.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5510 github.com/goccy/linuxwasm2go/p74.Fn5510
func Fn5510(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5512 github.com/goccy/linuxwasm2go/p72.Fn5512
func Fn5512(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5533 github.com/goccy/linuxwasm2go/p45.Fn5533
func Fn5533(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5534 github.com/goccy/linuxwasm2go/p55.Fn5534
func Fn5534(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p102.Fn5594
func Fn5594(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5595 github.com/goccy/linuxwasm2go/p73.Fn5595
func Fn5595(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5851 github.com/goccy/linuxwasm2go/p43.Fn5851
func Fn5851(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5854 github.com/goccy/linuxwasm2go/p98.Fn5854
func Fn5854(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5888 github.com/goccy/linuxwasm2go/p31.Fn5888
func Fn5888(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn5889 github.com/goccy/linuxwasm2go/p63.Fn5889
func Fn5889(m *base.Module, l0 int64) int32
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p40.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6140 github.com/goccy/linuxwasm2go/p104.Fn6140
func Fn6140(m *base.Module, l0 int64) int64
//go:linkname Fn6201 github.com/goccy/linuxwasm2go/p95.Fn6201
func Fn6201(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6236 github.com/goccy/linuxwasm2go/p72.Fn6236
func Fn6236(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6281 github.com/goccy/linuxwasm2go/p92.Fn6281
func Fn6281(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6374 github.com/goccy/linuxwasm2go/p70.Fn6374
func Fn6374(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p102.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6695 github.com/goccy/linuxwasm2go/p101.Fn6695
func Fn6695(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6827 github.com/goccy/linuxwasm2go/p99.Fn6827
func Fn6827(m *base.Module, l0 int64) int32
//go:linkname Fn6903 github.com/goccy/linuxwasm2go/p104.Fn6903
func Fn6903(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6911 github.com/goccy/linuxwasm2go/p105.Fn6911
func Fn6911(m *base.Module, l0 int64) int32
//go:linkname Fn6965 github.com/goccy/linuxwasm2go/p76.Fn6965
func Fn6965(m *base.Module, l0 int64)
//go:linkname Fn7145 github.com/goccy/linuxwasm2go/p86.Fn7145
func Fn7145(m *base.Module, l0 int64) int32
//go:linkname Fn7159 github.com/goccy/linuxwasm2go/p78.Fn7159
func Fn7159(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7168 github.com/goccy/linuxwasm2go/p25.Fn7168
func Fn7168(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7171 github.com/goccy/linuxwasm2go/p42.Fn7171
func Fn7171(m *base.Module, l0 int64) int32
//go:linkname Fn7193 github.com/goccy/linuxwasm2go/p104.Fn7193
func Fn7193(m *base.Module, l0 int64)
//go:linkname Fn7210 github.com/goccy/linuxwasm2go/p31.Fn7210
func Fn7210(m *base.Module, l0 int64) int32
//go:linkname Fn7224 github.com/goccy/linuxwasm2go/p72.Fn7224
func Fn7224(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7279 github.com/goccy/linuxwasm2go/p104.Fn7279
func Fn7279(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p100.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7369 github.com/goccy/linuxwasm2go/p98.Fn7369
func Fn7369(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7390 github.com/goccy/linuxwasm2go/p96.Fn7390
func Fn7390(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7391 github.com/goccy/linuxwasm2go/p98.Fn7391
func Fn7391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p94.Fn7392
func Fn7392(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7393 github.com/goccy/linuxwasm2go/p75.Fn7393
func Fn7393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7395 github.com/goccy/linuxwasm2go/p102.Fn7395
func Fn7395(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7399 github.com/goccy/linuxwasm2go/p34.Fn7399
func Fn7399(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn7402 github.com/goccy/linuxwasm2go/p73.Fn7402
func Fn7402(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7405 github.com/goccy/linuxwasm2go/p28.Fn7405
func Fn7405(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn7442 github.com/goccy/linuxwasm2go/p103.Fn7442
func Fn7442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7443 github.com/goccy/linuxwasm2go/p100.Fn7443
func Fn7443(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p99.Fn7456
func Fn7456(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7475 github.com/goccy/linuxwasm2go/p94.Fn7475
func Fn7475(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p49.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p27.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7675 github.com/goccy/linuxwasm2go/p18.Fn7675
func Fn7675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn7677 github.com/goccy/linuxwasm2go/p71.Fn7677
func Fn7677(m *base.Module, l0 int64) int32
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p104.Fn7678
func Fn7678(m *base.Module, l0 int64)
//go:linkname Fn7679 github.com/goccy/linuxwasm2go/p58.Fn7679
func Fn7679(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7680 github.com/goccy/linuxwasm2go/p68.Fn7680
func Fn7680(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p100.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn7722 github.com/goccy/linuxwasm2go/p64.Fn7722
func Fn7722(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7723 github.com/goccy/linuxwasm2go/p66.Fn7723
func Fn7723(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7831 github.com/goccy/linuxwasm2go/p103.Fn7831
func Fn7831(m *base.Module, l0 int64)
//go:linkname Fn7832 github.com/goccy/linuxwasm2go/p102.Fn7832
func Fn7832(m *base.Module, l0 int64) int32
//go:linkname Fn7833 github.com/goccy/linuxwasm2go/p98.Fn7833
func Fn7833(m *base.Module, l0 int64) int32
//go:linkname Fn7920 github.com/goccy/linuxwasm2go/p86.Fn7920
func Fn7920(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p72.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p103.Fn8087
func Fn8087(m *base.Module, l0 int64) int64
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p70.Fn8192
func Fn8192(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8374 github.com/goccy/linuxwasm2go/p73.Fn8374
func Fn8374(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p91.Fn8375
func Fn8375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8376 github.com/goccy/linuxwasm2go/p72.Fn8376
func Fn8376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8378 github.com/goccy/linuxwasm2go/p92.Fn8378
func Fn8378(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8379 github.com/goccy/linuxwasm2go/p62.Fn8379
func Fn8379(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn8381 github.com/goccy/linuxwasm2go/p96.Fn8381
func Fn8381(m *base.Module, l0 int64)
//go:linkname Fn8419 github.com/goccy/linuxwasm2go/p90.Fn8419
func Fn8419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p86.Fn8428
func Fn8428(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8441 github.com/goccy/linuxwasm2go/p104.Fn8441
func Fn8441(m *base.Module, l0 int64)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8976 github.com/goccy/linuxwasm2go/p104.Fn8976
func Fn8976(m *base.Module, l0 int64)
//go:linkname Fn9026 github.com/goccy/linuxwasm2go/p98.Fn9026
func Fn9026(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9032 github.com/goccy/linuxwasm2go/p97.Fn9032
func Fn9032(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9093 github.com/goccy/linuxwasm2go/p44.Fn9093
func Fn9093(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn9094 github.com/goccy/linuxwasm2go/p99.Fn9094
func Fn9094(m *base.Module, l0 int64)
//go:linkname Fn9181 github.com/goccy/linuxwasm2go/p89.Fn9181
func Fn9181(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10144 github.com/goccy/linuxwasm2go/p90.Fn10144
func Fn10144(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10185 github.com/goccy/linuxwasm2go/p97.Fn10185
func Fn10185(m *base.Module, l0 int64)
//go:linkname Fn10245 github.com/goccy/linuxwasm2go/p58.Fn10245
func Fn10245(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10356 github.com/goccy/linuxwasm2go/p89.Fn10356
func Fn10356(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p99.Fn10357
func Fn10357(m *base.Module, l0 int64)
//go:linkname Fn10365 github.com/goccy/linuxwasm2go/p76.Fn10365
func Fn10365(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn10388 github.com/goccy/linuxwasm2go/p83.Fn10388
func Fn10388(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn10418 github.com/goccy/linuxwasm2go/p104.Fn10418
func Fn10418(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p47.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10561 github.com/goccy/linuxwasm2go/p101.Fn10561
func Fn10561(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10622 github.com/goccy/linuxwasm2go/p99.Fn10622
func Fn10622(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10629 github.com/goccy/linuxwasm2go/p102.Fn10629
func Fn10629(m *base.Module, l0 int64)
//go:linkname Fn10715 github.com/goccy/linuxwasm2go/p96.Fn10715
func Fn10715(m *base.Module, l0 int64)
//go:linkname Fn10718 github.com/goccy/linuxwasm2go/p104.Fn10718
func Fn10718(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11052 github.com/goccy/linuxwasm2go/p74.Fn11052
func Fn11052(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11189 github.com/goccy/linuxwasm2go/p99.Fn11189
func Fn11189(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11275 github.com/goccy/linuxwasm2go/p87.Fn11275
func Fn11275(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11390 github.com/goccy/linuxwasm2go/p85.Fn11390
func Fn11390(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p79.Fn11634
func Fn11634(m *base.Module, l0 int64) int32
//go:linkname Fn11697 github.com/goccy/linuxwasm2go/p101.Fn11697
func Fn11697(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11738 github.com/goccy/linuxwasm2go/p3.Fn11738
func Fn11738(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11746 github.com/goccy/linuxwasm2go/p60.Fn11746
func Fn11746(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn12278 github.com/goccy/linuxwasm2go/p85.Fn12278
func Fn12278(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12453 github.com/goccy/linuxwasm2go/p83.Fn12453
func Fn12453(m *base.Module, l0 int64)
//go:linkname Fn12616 github.com/goccy/linuxwasm2go/p44.Fn12616
func Fn12616(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12689 github.com/goccy/linuxwasm2go/p40.Fn12689
func Fn12689(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12968 github.com/goccy/linuxwasm2go/p58.Fn12968
func Fn12968(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13022 github.com/goccy/linuxwasm2go/p42.Fn13022
func Fn13022(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32) int32
//go:linkname Fn13442 github.com/goccy/linuxwasm2go/p89.Fn13442
func Fn13442(m *base.Module, l0 int64)
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p105.Fn13925
func Fn13925(m *base.Module, l0 int64) int32
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn14063 github.com/goccy/linuxwasm2go/p74.Fn14063
func Fn14063(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p102.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14113 github.com/goccy/linuxwasm2go/p90.Fn14113
func Fn14113(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p94.Fn14119
func Fn14119(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p101.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p33.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14379 github.com/goccy/linuxwasm2go/p104.Fn14379
func Fn14379(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p48.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14490 github.com/goccy/linuxwasm2go/p47.Fn14490
func Fn14490(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14494 github.com/goccy/linuxwasm2go/p13.Fn14494
func Fn14494(m *base.Module, l0 int64)
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p72.Fn14497
func Fn14497(m *base.Module, l0 int64) int64
//go:linkname Fn14499 github.com/goccy/linuxwasm2go/p40.Fn14499
func Fn14499(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14517 github.com/goccy/linuxwasm2go/p103.Fn14517
func Fn14517(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14518 github.com/goccy/linuxwasm2go/p81.Fn14518
func Fn14518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p40.Fn14519
func Fn14519(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14536 github.com/goccy/linuxwasm2go/p104.Fn14536
func Fn14536(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p74.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14550 github.com/goccy/linuxwasm2go/p100.Fn14550
func Fn14550(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14590 github.com/goccy/linuxwasm2go/p20.Fn14590
func Fn14590(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14611 github.com/goccy/linuxwasm2go/p39.Fn14611
func Fn14611(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p88.Fn14634
func Fn14634(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn15811 github.com/goccy/linuxwasm2go/p34.Fn15811
func Fn15811(m *base.Module, l0 int64)
