//go:build !arm64 && (!amd64 || !amd64.v2)

package p58

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn204 github.com/goccy/linuxwasm2go/p105.Fn204
func Fn204(m *base.Module, l0 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p62.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p101.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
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
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p99.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn360 github.com/goccy/linuxwasm2go/p103.Fn360
func Fn360(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p100.Fn402
func Fn402(m *base.Module, l0 int32, l1 int64, l2 int32)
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
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p75.Fn1031
func Fn1031(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1039 github.com/goccy/linuxwasm2go/p95.Fn1039
func Fn1039(m *base.Module, l0 int64)
//go:linkname Fn1042 github.com/goccy/linuxwasm2go/p100.Fn1042
func Fn1042(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p102.Fn1044
func Fn1044(m *base.Module, l0 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p104.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1307 github.com/goccy/linuxwasm2go/p66.Fn1307
func Fn1307(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p100.Fn1341
func Fn1341(m *base.Module, l0 int64, l1 int64, l2 int64)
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
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p102.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p105.Fn1620
func Fn1620(m *base.Module) int32
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p103.Fn1678
func Fn1678(m *base.Module)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1880 github.com/goccy/linuxwasm2go/p102.Fn1880
func Fn1880(m *base.Module, l0 int64) int32
//go:linkname Fn1984 github.com/goccy/linuxwasm2go/p55.Fn1984
func Fn1984(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1992 github.com/goccy/linuxwasm2go/p34.Fn1992
func Fn1992(m *base.Module, l0 int64)
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2067 github.com/goccy/linuxwasm2go/p79.Fn2067
func Fn2067(m *base.Module, l0 int64) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p61.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2076 github.com/goccy/linuxwasm2go/p71.Fn2076
func Fn2076(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p62.Fn2092
func Fn2092(m *base.Module, l0 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2102 github.com/goccy/linuxwasm2go/p92.Fn2102
func Fn2102(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p105.Fn2112
func Fn2112(m *base.Module)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p43.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2126 github.com/goccy/linuxwasm2go/p105.Fn2126
func Fn2126(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p104.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p102.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2379 github.com/goccy/linuxwasm2go/p86.Fn2379
func Fn2379(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p105.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2537 github.com/goccy/linuxwasm2go/p60.Fn2537
func Fn2537(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2538 github.com/goccy/linuxwasm2go/p89.Fn2538
func Fn2538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2622 github.com/goccy/linuxwasm2go/p104.Fn2622
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int64) int64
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
//go:linkname Fn3000 github.com/goccy/linuxwasm2go/p72.Fn3000
func Fn3000(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p94.Fn3185
func Fn3185(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p90.Fn3311
func Fn3311(m *base.Module, l0 int64)
//go:linkname Fn3371 github.com/goccy/linuxwasm2go/p105.Fn3371
func Fn3371(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p84.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p82.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3802 github.com/goccy/linuxwasm2go/p89.Fn3802
func Fn3802(m *base.Module, l0 int64)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p78.Fn3837
func Fn3837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p104.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p45.Fn3938
func Fn3938(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p90.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4002 github.com/goccy/linuxwasm2go/p105.Fn4002
func Fn4002(m *base.Module, l0 int64)
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p70.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p31.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p86.Fn4171
func Fn4171(m *base.Module, l0 int64) int64
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p84.Fn4173
func Fn4173(m *base.Module, l0 int64)
//go:linkname Fn4181 github.com/goccy/linuxwasm2go/p98.Fn4181
func Fn4181(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p93.Fn4730
func Fn4730(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p105.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p95.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4810 github.com/goccy/linuxwasm2go/p65.Fn4810
func Fn4810(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4811 github.com/goccy/linuxwasm2go/p76.Fn4811
func Fn4811(m *base.Module, l0 int64)
//go:linkname Fn4825 github.com/goccy/linuxwasm2go/p95.Fn4825
func Fn4825(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4839 github.com/goccy/linuxwasm2go/p39.Fn4839
func Fn4839(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4840 github.com/goccy/linuxwasm2go/p89.Fn4840
func Fn4840(m *base.Module, l0 int64)
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p88.Fn4873
func Fn4873(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4875 github.com/goccy/linuxwasm2go/p91.Fn4875
func Fn4875(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p2.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p2.Fn4997
func Fn4997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5043 github.com/goccy/linuxwasm2go/p100.Fn5043
func Fn5043(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5171 github.com/goccy/linuxwasm2go/p55.Fn5171
func Fn5171(m *base.Module, l0 int64)
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5214 github.com/goccy/linuxwasm2go/p98.Fn5214
func Fn5214(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5216 github.com/goccy/linuxwasm2go/p98.Fn5216
func Fn5216(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p32.Fn5352
func Fn5352(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5364 github.com/goccy/linuxwasm2go/p63.Fn5364
func Fn5364(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p63.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5411 github.com/goccy/linuxwasm2go/p55.Fn5411
func Fn5411(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5434 github.com/goccy/linuxwasm2go/p72.Fn5434
func Fn5434(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn5704 github.com/goccy/linuxwasm2go/p96.Fn5704
func Fn5704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5705 github.com/goccy/linuxwasm2go/p74.Fn5705
func Fn5705(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5707 github.com/goccy/linuxwasm2go/p66.Fn5707
func Fn5707(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p56.Fn5712
func Fn5712(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5718 github.com/goccy/linuxwasm2go/p94.Fn5718
func Fn5718(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn5724 github.com/goccy/linuxwasm2go/p104.Fn5724
func Fn5724(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p68.Fn5962
func Fn5962(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5965 github.com/goccy/linuxwasm2go/p88.Fn5965
func Fn5965(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p79.Fn5966
func Fn5966(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p40.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6673 github.com/goccy/linuxwasm2go/p102.Fn6673
func Fn6673(m *base.Module, l0 int64)
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p102.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6725 github.com/goccy/linuxwasm2go/p102.Fn6725
func Fn6725(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn6726 github.com/goccy/linuxwasm2go/p103.Fn6726
func Fn6726(m *base.Module, l0 int64)
//go:linkname Fn6732 github.com/goccy/linuxwasm2go/p102.Fn6732
func Fn6732(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p12.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6946 github.com/goccy/linuxwasm2go/p97.Fn6946
func Fn6946(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6947 github.com/goccy/linuxwasm2go/p51.Fn6947
func Fn6947(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6950 github.com/goccy/linuxwasm2go/p88.Fn6950
func Fn6950(m *base.Module, l0 int64)
//go:linkname Fn6963 github.com/goccy/linuxwasm2go/p100.Fn6963
func Fn6963(m *base.Module, l0 int64) int32
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p83.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p100.Fn7019
func Fn7019(m *base.Module, l0 int64)
//go:linkname Fn7020 github.com/goccy/linuxwasm2go/p104.Fn7020
func Fn7020(m *base.Module, l0 int64)
//go:linkname Fn7136 github.com/goccy/linuxwasm2go/p94.Fn7136
func Fn7136(m *base.Module, l0 int64)
//go:linkname Fn7277 github.com/goccy/linuxwasm2go/p104.Fn7277
func Fn7277(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p39.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p39.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7386 github.com/goccy/linuxwasm2go/p92.Fn7386
func Fn7386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7390 github.com/goccy/linuxwasm2go/p96.Fn7390
func Fn7390(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7391 github.com/goccy/linuxwasm2go/p98.Fn7391
func Fn7391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p94.Fn7392
func Fn7392(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7393 github.com/goccy/linuxwasm2go/p75.Fn7393
func Fn7393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7402 github.com/goccy/linuxwasm2go/p73.Fn7402
func Fn7402(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7410 github.com/goccy/linuxwasm2go/p91.Fn7410
func Fn7410(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7424 github.com/goccy/linuxwasm2go/p47.Fn7424
func Fn7424(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7425 github.com/goccy/linuxwasm2go/p74.Fn7425
func Fn7425(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7442 github.com/goccy/linuxwasm2go/p103.Fn7442
func Fn7442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7443 github.com/goccy/linuxwasm2go/p100.Fn7443
func Fn7443(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7464 github.com/goccy/linuxwasm2go/p61.Fn7464
func Fn7464(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int32
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p99.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p101.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn7518 github.com/goccy/linuxwasm2go/p63.Fn7518
func Fn7518(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p27.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p105.Fn7576
func Fn7576(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p92.Fn7585
func Fn7585(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p45.Fn7611
func Fn7611(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p72.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p103.Fn8087
func Fn8087(m *base.Module, l0 int64) int64
//go:linkname Fn8163 github.com/goccy/linuxwasm2go/p69.Fn8163
func Fn8163(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8176 github.com/goccy/linuxwasm2go/p20.Fn8176
func Fn8176(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p62.Fn8288
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn8290 github.com/goccy/linuxwasm2go/p72.Fn8290
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p104.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p105.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn9226 github.com/goccy/linuxwasm2go/p63.Fn9226
func Fn9226(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9977 github.com/goccy/linuxwasm2go/p23.Fn9977
func Fn9977(m *base.Module, l0 int64) int32
//go:linkname Fn9979 github.com/goccy/linuxwasm2go/p81.Fn9979
func Fn9979(m *base.Module, l0 int64) int32
//go:linkname Fn10287 github.com/goccy/linuxwasm2go/p100.Fn10287
func Fn10287(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10358 github.com/goccy/linuxwasm2go/p104.Fn10358
func Fn10358(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn10420 github.com/goccy/linuxwasm2go/p105.Fn10420
func Fn10420(m *base.Module, l0 int64)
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
//go:linkname Fn10446 github.com/goccy/linuxwasm2go/p73.Fn10446
func Fn10446(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10453 github.com/goccy/linuxwasm2go/p70.Fn10453
func Fn10453(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10454 github.com/goccy/linuxwasm2go/p67.Fn10454
func Fn10454(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn10519 github.com/goccy/linuxwasm2go/p41.Fn10519
func Fn10519(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10530 github.com/goccy/linuxwasm2go/p49.Fn10530
func Fn10530(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p102.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10586 github.com/goccy/linuxwasm2go/p60.Fn10586
func Fn10586(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10589 github.com/goccy/linuxwasm2go/p87.Fn10589
func Fn10589(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10599 github.com/goccy/linuxwasm2go/p77.Fn10599
func Fn10599(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10601 github.com/goccy/linuxwasm2go/p91.Fn10601
func Fn10601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10665 github.com/goccy/linuxwasm2go/p104.Fn10665
func Fn10665(m *base.Module)
//go:linkname Fn10685 github.com/goccy/linuxwasm2go/p98.Fn10685
func Fn10685(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10707 github.com/goccy/linuxwasm2go/p68.Fn10707
func Fn10707(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10720 github.com/goccy/linuxwasm2go/p74.Fn10720
func Fn10720(m *base.Module, l0 int64) int32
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
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p99.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p73.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10873 github.com/goccy/linuxwasm2go/p84.Fn10873
func Fn10873(m *base.Module, l0 int64)
//go:linkname Fn10895 github.com/goccy/linuxwasm2go/p67.Fn10895
func Fn10895(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p103.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10921 github.com/goccy/linuxwasm2go/p105.Fn10921
func Fn10921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10976 github.com/goccy/linuxwasm2go/p105.Fn10976
func Fn10976(m *base.Module) int32
//go:linkname Fn10983 github.com/goccy/linuxwasm2go/p72.Fn10983
func Fn10983(m *base.Module, l0 int64)
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p90.Fn11202
func Fn11202(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11203 github.com/goccy/linuxwasm2go/p64.Fn11203
func Fn11203(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11204 github.com/goccy/linuxwasm2go/p69.Fn11204
func Fn11204(m *base.Module, l0 int64) int64
//go:linkname Fn11215 github.com/goccy/linuxwasm2go/p92.Fn11215
func Fn11215(m *base.Module, l0 int64)
//go:linkname Fn11216 github.com/goccy/linuxwasm2go/p103.Fn11216
func Fn11216(m *base.Module, l0 int64)
//go:linkname Fn11217 github.com/goccy/linuxwasm2go/p94.Fn11217
func Fn11217(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11221 github.com/goccy/linuxwasm2go/p103.Fn11221
func Fn11221(m *base.Module, l0 int64) int32
//go:linkname Fn11223 github.com/goccy/linuxwasm2go/p98.Fn11223
func Fn11223(m *base.Module, l0 int64)
//go:linkname Fn11278 github.com/goccy/linuxwasm2go/p73.Fn11278
func Fn11278(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn11393 github.com/goccy/linuxwasm2go/p77.Fn11393
func Fn11393(m *base.Module, l0 int64)
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p62.Fn11500
func Fn11500(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p89.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p101.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11514 github.com/goccy/linuxwasm2go/p71.Fn11514
func Fn11514(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p98.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11631 github.com/goccy/linuxwasm2go/p99.Fn11631
func Fn11631(m *base.Module, l0 int64)
//go:linkname Fn11632 github.com/goccy/linuxwasm2go/p92.Fn11632
func Fn11632(m *base.Module, l0 int64)
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p79.Fn11634
func Fn11634(m *base.Module, l0 int64) int32
//go:linkname Fn11635 github.com/goccy/linuxwasm2go/p97.Fn11635
func Fn11635(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11637 github.com/goccy/linuxwasm2go/p59.Fn11637
func Fn11637(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn11670 github.com/goccy/linuxwasm2go/p57.Fn11670
func Fn11670(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11671 github.com/goccy/linuxwasm2go/p88.Fn11671
func Fn11671(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11673 github.com/goccy/linuxwasm2go/p101.Fn11673
func Fn11673(m *base.Module, l0 int64)
//go:linkname Fn11705 github.com/goccy/linuxwasm2go/p61.Fn11705
func Fn11705(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11708 github.com/goccy/linuxwasm2go/p46.Fn11708
func Fn11708(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p90.Fn11784
func Fn11784(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11870 github.com/goccy/linuxwasm2go/p66.Fn11870
func Fn11870(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p41.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12227 github.com/goccy/linuxwasm2go/p74.Fn12227
func Fn12227(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12229 github.com/goccy/linuxwasm2go/p47.Fn12229
func Fn12229(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12232 github.com/goccy/linuxwasm2go/p53.Fn12232
func Fn12232(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p54.Fn12300
func Fn12300(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12332 github.com/goccy/linuxwasm2go/p64.Fn12332
func Fn12332(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64)
//go:linkname Fn12355 github.com/goccy/linuxwasm2go/p66.Fn12355
func Fn12355(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12385 github.com/goccy/linuxwasm2go/p73.Fn12385
func Fn12385(m *base.Module, l0 int64)
//go:linkname Fn12499 github.com/goccy/linuxwasm2go/p83.Fn12499
func Fn12499(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p24.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12650 github.com/goccy/linuxwasm2go/p59.Fn12650
func Fn12650(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn12969 github.com/goccy/linuxwasm2go/p68.Fn12969
func Fn12969(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn13464 github.com/goccy/linuxwasm2go/p99.Fn13464
func Fn13464(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13708 github.com/goccy/linuxwasm2go/p88.Fn13708
func Fn13708(m *base.Module, l0 int64) int32
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p105.Fn13925
func Fn13925(m *base.Module, l0 int64) int32
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p69.Fn13957
func Fn13957(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13958 github.com/goccy/linuxwasm2go/p96.Fn13958
func Fn13958(m *base.Module, l0 int64)
//go:linkname Fn13959 github.com/goccy/linuxwasm2go/p64.Fn13959
func Fn13959(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13961 github.com/goccy/linuxwasm2go/p89.Fn13961
func Fn13961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13974 github.com/goccy/linuxwasm2go/p46.Fn13974
func Fn13974(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13976 github.com/goccy/linuxwasm2go/p61.Fn13976
func Fn13976(m *base.Module, l0 int64)
//go:linkname Fn14006 github.com/goccy/linuxwasm2go/p64.Fn14006
func Fn14006(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14008 github.com/goccy/linuxwasm2go/p81.Fn14008
func Fn14008(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14010 github.com/goccy/linuxwasm2go/p62.Fn14010
func Fn14010(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14012 github.com/goccy/linuxwasm2go/p56.Fn14012
func Fn14012(m *base.Module, l0 int64)
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p100.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p95.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p67.Fn14207
func Fn14207(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14290 github.com/goccy/linuxwasm2go/p66.Fn14290
func Fn14290(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn14291 github.com/goccy/linuxwasm2go/p68.Fn14291
func Fn14291(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p33.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p44.Fn14437
func Fn14437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14459 github.com/goccy/linuxwasm2go/p104.Fn14459
func Fn14459(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p98.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p44.Fn14464
func Fn14464(m *base.Module, l0 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p82.Fn14469
func Fn14469(m *base.Module, l0 int64)
//go:linkname Fn14484 github.com/goccy/linuxwasm2go/p105.Fn14484
func Fn14484(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14538 github.com/goccy/linuxwasm2go/p88.Fn14538
func Fn14538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14547 github.com/goccy/linuxwasm2go/p56.Fn14547
func Fn14547(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p64.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p59.Fn14563
func Fn14563(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p103.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p98.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14629 github.com/goccy/linuxwasm2go/p98.Fn14629
func Fn14629(m *base.Module, l0 int64)
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14632 github.com/goccy/linuxwasm2go/p65.Fn14632
func Fn14632(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p88.Fn14634
func Fn14634(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p85.Fn14645
func Fn14645(m *base.Module, l0 int64)
