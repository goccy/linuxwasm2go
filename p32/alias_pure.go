//go:build !arm64 && (!amd64 || !amd64.v2)

package p32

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
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn285 github.com/goccy/linuxwasm2go/p39.Fn285
func Fn285(m *base.Module, l0 int64)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn305 github.com/goccy/linuxwasm2go/p103.Fn305
func Fn305(m *base.Module, l0 int32)
//go:linkname Fn372 github.com/goccy/linuxwasm2go/p83.Fn372
func Fn372(m *base.Module, l0 int64)
//go:linkname Fn378 github.com/goccy/linuxwasm2go/p97.Fn378
func Fn378(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn384 github.com/goccy/linuxwasm2go/p104.Fn384
func Fn384(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn411 github.com/goccy/linuxwasm2go/p64.Fn411
func Fn411(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p48.Fn477
func Fn477(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p98.Fn496
func Fn496(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p101.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p103.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p82.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn525 github.com/goccy/linuxwasm2go/p101.Fn525
func Fn525(m *base.Module, l0 int64)
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p92.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn935 github.com/goccy/linuxwasm2go/p80.Fn935
func Fn935(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p105.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1035 github.com/goccy/linuxwasm2go/p95.Fn1035
func Fn1035(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1146 github.com/goccy/linuxwasm2go/p78.Fn1146
func Fn1146(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1150 github.com/goccy/linuxwasm2go/p103.Fn1150
func Fn1150(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p49.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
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
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p103.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p76.Fn1376
func Fn1376(m *base.Module, l0 int64) int64
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p56.Fn1383
func Fn1383(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p92.Fn1384
func Fn1384(m *base.Module, l0 int64)
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p82.Fn1388
func Fn1388(m *base.Module, l0 int64) int32
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p96.Fn1439
func Fn1439(m *base.Module, l0 int64)
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p102.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p105.Fn1620
func Fn1620(m *base.Module) int32
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p102.Fn1925
func Fn1925(m *base.Module, l0 int64)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p28.Fn2456
func Fn2456(m *base.Module)
//go:linkname Fn2512 github.com/goccy/linuxwasm2go/p49.Fn2512
func Fn2512(m *base.Module, l0 int64) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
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
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p61.Fn2825
func Fn2825(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2827 github.com/goccy/linuxwasm2go/p75.Fn2827
func Fn2827(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3040 github.com/goccy/linuxwasm2go/p101.Fn3040
func Fn3040(m *base.Module, l0 int64)
//go:linkname Fn3046 github.com/goccy/linuxwasm2go/p38.Fn3046
func Fn3046(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3079 github.com/goccy/linuxwasm2go/p99.Fn3079
func Fn3079(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3104 github.com/goccy/linuxwasm2go/p73.Fn3104
func Fn3104(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3282 github.com/goccy/linuxwasm2go/p85.Fn3282
func Fn3282(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3332 github.com/goccy/linuxwasm2go/p75.Fn3332
func Fn3332(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p104.Fn3382
func Fn3382(m *base.Module, l0 int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p83.Fn3389
func Fn3389(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3433 github.com/goccy/linuxwasm2go/p100.Fn3433
func Fn3433(m *base.Module, l0 int64)
//go:linkname Fn3491 github.com/goccy/linuxwasm2go/p88.Fn3491
func Fn3491(m *base.Module, l0 int64) int32
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p101.Fn3494
func Fn3494(m *base.Module, l0 int64)
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p66.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p104.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p70.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p31.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p97.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4844 github.com/goccy/linuxwasm2go/p90.Fn4844
func Fn4844(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4953 github.com/goccy/linuxwasm2go/p68.Fn4953
func Fn4953(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p54.Fn5081
func Fn5081(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5377 github.com/goccy/linuxwasm2go/p48.Fn5377
func Fn5377(m *base.Module, l0 int64) int32
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p63.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p63.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5401 github.com/goccy/linuxwasm2go/p97.Fn5401
func Fn5401(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5402 github.com/goccy/linuxwasm2go/p89.Fn5402
func Fn5402(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn5535 github.com/goccy/linuxwasm2go/p84.Fn5535
func Fn5535(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5553 github.com/goccy/linuxwasm2go/p43.Fn5553
func Fn5553(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6155 github.com/goccy/linuxwasm2go/p104.Fn6155
func Fn6155(m *base.Module, l0 int64) int64
//go:linkname Fn6156 github.com/goccy/linuxwasm2go/p105.Fn6156
func Fn6156(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6269 github.com/goccy/linuxwasm2go/p63.Fn6269
func Fn6269(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6271 github.com/goccy/linuxwasm2go/p76.Fn6271
func Fn6271(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6277 github.com/goccy/linuxwasm2go/p60.Fn6277
func Fn6277(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6322 github.com/goccy/linuxwasm2go/p80.Fn6322
func Fn6322(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6327 github.com/goccy/linuxwasm2go/p82.Fn6327
func Fn6327(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6328 github.com/goccy/linuxwasm2go/p78.Fn6328
func Fn6328(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn6350 github.com/goccy/linuxwasm2go/p61.Fn6350
func Fn6350(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6664 github.com/goccy/linuxwasm2go/p103.Fn6664
func Fn6664(m *base.Module, l0 int32) int32
//go:linkname Fn6682 github.com/goccy/linuxwasm2go/p101.Fn6682
func Fn6682(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6683 github.com/goccy/linuxwasm2go/p101.Fn6683
func Fn6683(m *base.Module, l0 int64) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6737 github.com/goccy/linuxwasm2go/p103.Fn6737
func Fn6737(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn7097 github.com/goccy/linuxwasm2go/p103.Fn7097
func Fn7097(m *base.Module, l0 int64) int32
//go:linkname Fn7348 github.com/goccy/linuxwasm2go/p104.Fn7348
func Fn7348(m *base.Module, l0 int64) int32
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p100.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7377 github.com/goccy/linuxwasm2go/p68.Fn7377
func Fn7377(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7424 github.com/goccy/linuxwasm2go/p47.Fn7424
func Fn7424(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7425 github.com/goccy/linuxwasm2go/p74.Fn7425
func Fn7425(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7427 github.com/goccy/linuxwasm2go/p103.Fn7427
func Fn7427(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7435 github.com/goccy/linuxwasm2go/p55.Fn7435
func Fn7435(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p101.Fn7451
func Fn7451(m *base.Module, l0 int64) int32
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7487 github.com/goccy/linuxwasm2go/p75.Fn7487
func Fn7487(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p49.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7561 github.com/goccy/linuxwasm2go/p24.Fn7561
func Fn7561(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn7586 github.com/goccy/linuxwasm2go/p90.Fn7586
func Fn7586(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7587 github.com/goccy/linuxwasm2go/p90.Fn7587
func Fn7587(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p78.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p102.Fn8022
func Fn8022(m *base.Module, l0 int32) int32
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p62.Fn8288
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p103.Fn8667
func Fn8667(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8774 github.com/goccy/linuxwasm2go/p14.Fn8774
func Fn8774(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8783 github.com/goccy/linuxwasm2go/p28.Fn8783
func Fn8783(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8784 github.com/goccy/linuxwasm2go/p28.Fn8784
func Fn8784(m *base.Module, l0 int64)
//go:linkname Fn9252 github.com/goccy/linuxwasm2go/p105.Fn9252
func Fn9252(m *base.Module, l0 int64)
//go:linkname Fn9255 github.com/goccy/linuxwasm2go/p105.Fn9255
func Fn9255(m *base.Module, l0 int64)
//go:linkname Fn9269 github.com/goccy/linuxwasm2go/p88.Fn9269
func Fn9269(m *base.Module, l0 int64)
//go:linkname Fn9273 github.com/goccy/linuxwasm2go/p96.Fn9273
func Fn9273(m *base.Module, l0 int64)
//go:linkname Fn9274 github.com/goccy/linuxwasm2go/p26.Fn9274
func Fn9274(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn9275 github.com/goccy/linuxwasm2go/p72.Fn9275
func Fn9275(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9304 github.com/goccy/linuxwasm2go/p92.Fn9304
func Fn9304(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9305 github.com/goccy/linuxwasm2go/p62.Fn9305
func Fn9305(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn9306 github.com/goccy/linuxwasm2go/p104.Fn9306
func Fn9306(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9307 github.com/goccy/linuxwasm2go/p99.Fn9307
func Fn9307(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn9345 github.com/goccy/linuxwasm2go/p49.Fn9345
func Fn9345(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9355 github.com/goccy/linuxwasm2go/p81.Fn9355
func Fn9355(m *base.Module, l0 int64) int32
//go:linkname Fn10101 github.com/goccy/linuxwasm2go/p83.Fn10101
func Fn10101(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10121 github.com/goccy/linuxwasm2go/p97.Fn10121
func Fn10121(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10446 github.com/goccy/linuxwasm2go/p73.Fn10446
func Fn10446(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10507 github.com/goccy/linuxwasm2go/p44.Fn10507
func Fn10507(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p93.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p47.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10576 github.com/goccy/linuxwasm2go/p39.Fn10576
func Fn10576(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10582 github.com/goccy/linuxwasm2go/p95.Fn10582
func Fn10582(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10614 github.com/goccy/linuxwasm2go/p48.Fn10614
func Fn10614(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10664 github.com/goccy/linuxwasm2go/p91.Fn10664
func Fn10664(m *base.Module, l0 int64)
//go:linkname Fn10703 github.com/goccy/linuxwasm2go/p99.Fn10703
func Fn10703(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10704 github.com/goccy/linuxwasm2go/p73.Fn10704
func Fn10704(m *base.Module, l0 int64) int32
//go:linkname Fn10724 github.com/goccy/linuxwasm2go/p31.Fn10724
func Fn10724(m *base.Module, l0 int64) int32
//go:linkname Fn10726 github.com/goccy/linuxwasm2go/p86.Fn10726
func Fn10726(m *base.Module, l0 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p99.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p73.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10860 github.com/goccy/linuxwasm2go/p87.Fn10860
func Fn10860(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10862 github.com/goccy/linuxwasm2go/p33.Fn10862
func Fn10862(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10872 github.com/goccy/linuxwasm2go/p34.Fn10872
func Fn10872(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn11051 github.com/goccy/linuxwasm2go/p95.Fn11051
func Fn11051(m *base.Module, l0 int64) int32
//go:linkname Fn11437 github.com/goccy/linuxwasm2go/p75.Fn11437
func Fn11437(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11583 github.com/goccy/linuxwasm2go/p87.Fn11583
func Fn11583(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11602 github.com/goccy/linuxwasm2go/p44.Fn11602
func Fn11602(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p41.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12230 github.com/goccy/linuxwasm2go/p100.Fn12230
func Fn12230(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12234 github.com/goccy/linuxwasm2go/p77.Fn12234
func Fn12234(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12240 github.com/goccy/linuxwasm2go/p28.Fn12240
func Fn12240(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn12707 github.com/goccy/linuxwasm2go/p76.Fn12707
func Fn12707(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn12752 github.com/goccy/linuxwasm2go/p101.Fn12752
func Fn12752(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12800 github.com/goccy/linuxwasm2go/p101.Fn12800
func Fn12800(m *base.Module) int32
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p44.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13097 github.com/goccy/linuxwasm2go/p79.Fn13097
func Fn13097(m *base.Module, l0 int64)
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p94.Fn14285
func Fn14285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14288 github.com/goccy/linuxwasm2go/p85.Fn14288
func Fn14288(m *base.Module, l0 int64)
//go:linkname Fn14298 github.com/goccy/linuxwasm2go/p96.Fn14298
func Fn14298(m *base.Module, l0 int64) int64
//go:linkname Fn14299 github.com/goccy/linuxwasm2go/p97.Fn14299
func Fn14299(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14306 github.com/goccy/linuxwasm2go/p101.Fn14306
func Fn14306(m *base.Module, l0 int64)
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p33.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p44.Fn14437
func Fn14437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14527 github.com/goccy/linuxwasm2go/p57.Fn14527
func Fn14527(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14530 github.com/goccy/linuxwasm2go/p68.Fn14530
func Fn14530(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn14542 github.com/goccy/linuxwasm2go/p99.Fn14542
func Fn14542(m *base.Module, l0 int32)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14565 github.com/goccy/linuxwasm2go/p73.Fn14565
func Fn14565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14583 github.com/goccy/linuxwasm2go/p104.Fn14583
func Fn14583(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14610 github.com/goccy/linuxwasm2go/p104.Fn14610
func Fn14610(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p105.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p60.Fn15804
func Fn15804(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15814 github.com/goccy/linuxwasm2go/p58.Fn15814
func Fn15814(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15847 github.com/goccy/linuxwasm2go/p61.Fn15847
func Fn15847(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15864 github.com/goccy/linuxwasm2go/p71.Fn15864
func Fn15864(m *base.Module, l0 int64, l1 int32, l2 int32)
