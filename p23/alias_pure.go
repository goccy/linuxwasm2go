//go:build !arm64 && (!amd64 || !amd64.v2)

package p23

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn149 github.com/goccy/linuxwasm2go/p50.Fn149
func Fn149(m *base.Module, l0 int64)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn181 github.com/goccy/linuxwasm2go/p37.Fn181
func Fn181(m *base.Module, l0 int64)
//go:linkname Fn198 github.com/goccy/linuxwasm2go/p81.Fn198
func Fn198(m *base.Module) int64
//go:linkname Fn202 github.com/goccy/linuxwasm2go/p93.Fn202
func Fn202(m *base.Module, l0 int32) int32
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p101.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn316 github.com/goccy/linuxwasm2go/p102.Fn316
func Fn316(m *base.Module, l0 int64)
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p101.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p103.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p98.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p82.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p64.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn627 github.com/goccy/linuxwasm2go/p97.Fn627
func Fn627(m *base.Module)
//go:linkname Fn717 github.com/goccy/linuxwasm2go/p105.Fn717
func Fn717(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn722 github.com/goccy/linuxwasm2go/p99.Fn722
func Fn722(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p102.Fn723
func Fn723(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn817 github.com/goccy/linuxwasm2go/p104.Fn817
func Fn817(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn845 github.com/goccy/linuxwasm2go/p69.Fn845
func Fn845(m *base.Module, l0 int32)
//go:linkname Fn883 github.com/goccy/linuxwasm2go/p105.Fn883
func Fn883(m *base.Module)
//go:linkname Fn999 github.com/goccy/linuxwasm2go/p105.Fn999
func Fn999(m *base.Module)
//go:linkname Fn1011 github.com/goccy/linuxwasm2go/p57.Fn1011
func Fn1011(m *base.Module)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p81.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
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
//go:linkname Fn1075 github.com/goccy/linuxwasm2go/p33.Fn1075
func Fn1075(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1121 github.com/goccy/linuxwasm2go/p104.Fn1121
func Fn1121(m *base.Module, l0 int64) int32
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p104.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1201 github.com/goccy/linuxwasm2go/p38.Fn1201
func Fn1201(m *base.Module, l0 int64)
//go:linkname Fn1258 github.com/goccy/linuxwasm2go/p56.Fn1258
func Fn1258(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p27.Fn1259
func Fn1259(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1293 github.com/goccy/linuxwasm2go/p96.Fn1293
func Fn1293(m *base.Module, l0 int64) int32
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p84.Fn1300
func Fn1300(m *base.Module)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p100.Fn1341
func Fn1341(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1369 github.com/goccy/linuxwasm2go/p53.Fn1369
func Fn1369(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p76.Fn1376
func Fn1376(m *base.Module, l0 int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p99.Fn1382
func Fn1382(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p56.Fn1383
func Fn1383(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p92.Fn1384
func Fn1384(m *base.Module, l0 int64)
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p82.Fn1388
func Fn1388(m *base.Module, l0 int64) int32
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1435 github.com/goccy/linuxwasm2go/p103.Fn1435
func Fn1435(m *base.Module)
//go:linkname Fn1496 github.com/goccy/linuxwasm2go/p78.Fn1496
func Fn1496(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p86.Fn1597
func Fn1597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p76.Fn1598
func Fn1598(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p102.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p105.Fn1986
func Fn1986(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn2021 github.com/goccy/linuxwasm2go/p95.Fn2021
func Fn2021(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p61.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2075 github.com/goccy/linuxwasm2go/p85.Fn2075
func Fn2075(m *base.Module, l0 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2106 github.com/goccy/linuxwasm2go/p88.Fn2106
func Fn2106(m *base.Module)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p102.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2261 github.com/goccy/linuxwasm2go/p104.Fn2261
func Fn2261(m *base.Module, l0 int64) int64
//go:linkname Fn2262 github.com/goccy/linuxwasm2go/p102.Fn2262
func Fn2262(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2309 github.com/goccy/linuxwasm2go/p51.Fn2309
func Fn2309(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p31.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p47.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2417 github.com/goccy/linuxwasm2go/p75.Fn2417
func Fn2417(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2419 github.com/goccy/linuxwasm2go/p47.Fn2419
func Fn2419(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2421 github.com/goccy/linuxwasm2go/p71.Fn2421
func Fn2421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p105.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2537 github.com/goccy/linuxwasm2go/p60.Fn2537
func Fn2537(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2538 github.com/goccy/linuxwasm2go/p89.Fn2538
func Fn2538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn2603 github.com/goccy/linuxwasm2go/p86.Fn2603
func Fn2603(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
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
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p68.Fn2707
func Fn2707(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p38.Fn2709
func Fn2709(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p75.Fn2876
func Fn2876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3079 github.com/goccy/linuxwasm2go/p99.Fn3079
func Fn3079(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3095 github.com/goccy/linuxwasm2go/p104.Fn3095
func Fn3095(m *base.Module, l0 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3104 github.com/goccy/linuxwasm2go/p73.Fn3104
func Fn3104(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3105 github.com/goccy/linuxwasm2go/p104.Fn3105
func Fn3105(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p104.Fn3178
func Fn3178(m *base.Module, l0 int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3332 github.com/goccy/linuxwasm2go/p75.Fn3332
func Fn3332(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p33.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p101.Fn3368
func Fn3368(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p102.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p91.Fn3398
func Fn3398(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p103.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3460 github.com/goccy/linuxwasm2go/p105.Fn3460
func Fn3460(m *base.Module, l0 int32) int64
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p84.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p102.Fn3780
func Fn3780(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p97.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p90.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3973 github.com/goccy/linuxwasm2go/p105.Fn3973
func Fn3973(m *base.Module, l0 int64) int32
//go:linkname Fn3974 github.com/goccy/linuxwasm2go/p89.Fn3974
func Fn3974(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3975 github.com/goccy/linuxwasm2go/p99.Fn3975
func Fn3975(m *base.Module, l0 int64) int32
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4519 github.com/goccy/linuxwasm2go/p76.Fn4519
func Fn4519(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p94.Fn4874
func Fn4874(m *base.Module, l0 int64) int32
//go:linkname Fn4876 github.com/goccy/linuxwasm2go/p95.Fn4876
func Fn4876(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4878 github.com/goccy/linuxwasm2go/p93.Fn4878
func Fn4878(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p63.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p62.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p56.Fn4890
func Fn4890(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4893 github.com/goccy/linuxwasm2go/p2.Fn4893
func Fn4893(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4899 github.com/goccy/linuxwasm2go/p2.Fn4899
func Fn4899(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn4900 github.com/goccy/linuxwasm2go/p62.Fn4900
func Fn4900(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn4901 github.com/goccy/linuxwasm2go/p62.Fn4901
func Fn4901(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4926 github.com/goccy/linuxwasm2go/p72.Fn4926
func Fn4926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p2.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p48.Fn5094
func Fn5094(m *base.Module, l0 int64)
//go:linkname Fn5102 github.com/goccy/linuxwasm2go/p27.Fn5102
func Fn5102(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn5191 github.com/goccy/linuxwasm2go/p95.Fn5191
func Fn5191(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p84.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5357 github.com/goccy/linuxwasm2go/p98.Fn5357
func Fn5357(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p49.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5376 github.com/goccy/linuxwasm2go/p59.Fn5376
func Fn5376(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5508 github.com/goccy/linuxwasm2go/p52.Fn5508
func Fn5508(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5512 github.com/goccy/linuxwasm2go/p72.Fn5512
func Fn5512(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5529 github.com/goccy/linuxwasm2go/p36.Fn5529
func Fn5529(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p102.Fn5594
func Fn5594(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5809 github.com/goccy/linuxwasm2go/p75.Fn5809
func Fn5809(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6423 github.com/goccy/linuxwasm2go/p62.Fn6423
func Fn6423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6428 github.com/goccy/linuxwasm2go/p33.Fn6428
func Fn6428(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6434 github.com/goccy/linuxwasm2go/p79.Fn6434
func Fn6434(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6487 github.com/goccy/linuxwasm2go/p74.Fn6487
func Fn6487(m *base.Module, l0 int32) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6889 github.com/goccy/linuxwasm2go/p104.Fn6889
func Fn6889(m *base.Module, l0 int64)
//go:linkname Fn6891 github.com/goccy/linuxwasm2go/p85.Fn6891
func Fn6891(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6893 github.com/goccy/linuxwasm2go/p100.Fn6893
func Fn6893(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6894 github.com/goccy/linuxwasm2go/p74.Fn6894
func Fn6894(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6895 github.com/goccy/linuxwasm2go/p104.Fn6895
func Fn6895(m *base.Module, l0 int64) int32
//go:linkname Fn6896 github.com/goccy/linuxwasm2go/p89.Fn6896
func Fn6896(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6903 github.com/goccy/linuxwasm2go/p104.Fn6903
func Fn6903(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6911 github.com/goccy/linuxwasm2go/p105.Fn6911
func Fn6911(m *base.Module, l0 int64) int32
//go:linkname Fn6915 github.com/goccy/linuxwasm2go/p99.Fn6915
func Fn6915(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7100 github.com/goccy/linuxwasm2go/p38.Fn7100
func Fn7100(m *base.Module, l0 int64) int32
//go:linkname Fn7101 github.com/goccy/linuxwasm2go/p97.Fn7101
func Fn7101(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7129 github.com/goccy/linuxwasm2go/p94.Fn7129
func Fn7129(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7131 github.com/goccy/linuxwasm2go/p99.Fn7131
func Fn7131(m *base.Module, l0 int64)
//go:linkname Fn7132 github.com/goccy/linuxwasm2go/p101.Fn7132
func Fn7132(m *base.Module, l0 int64)
//go:linkname Fn7133 github.com/goccy/linuxwasm2go/p100.Fn7133
func Fn7133(m *base.Module, l0 int64)
//go:linkname Fn7238 github.com/goccy/linuxwasm2go/p104.Fn7238
func Fn7238(m *base.Module, l0 int64)
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p15.Fn7265
func Fn7265(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p100.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p39.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p91.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p93.Fn7423
func Fn7423(m *base.Module, l0 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p101.Fn7451
func Fn7451(m *base.Module, l0 int64) int32
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p104.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p101.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p79.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p49.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7735 github.com/goccy/linuxwasm2go/p62.Fn7735
func Fn7735(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7737 github.com/goccy/linuxwasm2go/p53.Fn7737
func Fn7737(m *base.Module, l0 int64) int32
//go:linkname Fn7803 github.com/goccy/linuxwasm2go/p91.Fn7803
func Fn7803(m *base.Module, l0 int64)
//go:linkname Fn7811 github.com/goccy/linuxwasm2go/p105.Fn7811
func Fn7811(m *base.Module, l0 int64)
//go:linkname Fn7922 github.com/goccy/linuxwasm2go/p64.Fn7922
func Fn7922(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p78.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p14.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p103.Fn8700
func Fn8700(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8817 github.com/goccy/linuxwasm2go/p29.Fn8817
func Fn8817(m *base.Module, l0 int64) int64
//go:linkname Fn8881 github.com/goccy/linuxwasm2go/p104.Fn8881
func Fn8881(m *base.Module, l0 int64) int64
//go:linkname Fn8956 github.com/goccy/linuxwasm2go/p53.Fn8956
func Fn8956(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8961 github.com/goccy/linuxwasm2go/p61.Fn8961
func Fn8961(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8972 github.com/goccy/linuxwasm2go/p77.Fn8972
func Fn8972(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10422 github.com/goccy/linuxwasm2go/p57.Fn10422
func Fn10422(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10458 github.com/goccy/linuxwasm2go/p100.Fn10458
func Fn10458(m *base.Module, l0 int64)
//go:linkname Fn10461 github.com/goccy/linuxwasm2go/p103.Fn10461
func Fn10461(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10487 github.com/goccy/linuxwasm2go/p53.Fn10487
func Fn10487(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p71.Fn10509
func Fn10509(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10517 github.com/goccy/linuxwasm2go/p96.Fn10517
func Fn10517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10530 github.com/goccy/linuxwasm2go/p49.Fn10530
func Fn10530(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p47.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10553 github.com/goccy/linuxwasm2go/p62.Fn10553
func Fn10553(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10589 github.com/goccy/linuxwasm2go/p87.Fn10589
func Fn10589(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10627 github.com/goccy/linuxwasm2go/p76.Fn10627
func Fn10627(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p76.Fn10634
func Fn10634(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10696 github.com/goccy/linuxwasm2go/p79.Fn10696
func Fn10696(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10697 github.com/goccy/linuxwasm2go/p93.Fn10697
func Fn10697(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10890 github.com/goccy/linuxwasm2go/p52.Fn10890
func Fn10890(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10914 github.com/goccy/linuxwasm2go/p69.Fn10914
func Fn10914(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p29.Fn11546
func Fn11546(m *base.Module, l0 int64) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p104.Fn11603
func Fn11603(m *base.Module, l0 int64)
//go:linkname Fn12390 github.com/goccy/linuxwasm2go/p100.Fn12390
func Fn12390(m *base.Module, l0 int64)
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p60.Fn12421
func Fn12421(m *base.Module, l0 int64)
//go:linkname Fn12482 github.com/goccy/linuxwasm2go/p85.Fn12482
func Fn12482(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p24.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12594 github.com/goccy/linuxwasm2go/p53.Fn12594
func Fn12594(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12803 github.com/goccy/linuxwasm2go/p100.Fn12803
func Fn12803(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p44.Fn14437
func Fn14437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p98.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p96.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p44.Fn14464
func Fn14464(m *base.Module, l0 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p48.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p81.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p103.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p98.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p105.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15767 github.com/goccy/linuxwasm2go/p105.Fn15767
func Fn15767(m *base.Module)
