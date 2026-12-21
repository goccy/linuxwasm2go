//go:build !arm64 && (!amd64 || !amd64.v2)

package p41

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
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p104.Fn355
func Fn355(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p99.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn360 github.com/goccy/linuxwasm2go/p103.Fn360
func Fn360(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p98.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p105.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn679 github.com/goccy/linuxwasm2go/p104.Fn679
func Fn679(m *base.Module, l0 int64) int32
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p100.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p94.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p89.Fn770
func Fn770(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn771 github.com/goccy/linuxwasm2go/p99.Fn771
func Fn771(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p99.Fn781
func Fn781(m *base.Module, l0 int32) int32
//go:linkname Fn795 github.com/goccy/linuxwasm2go/p93.Fn795
func Fn795(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p97.Fn805
func Fn805(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p104.Fn1008
func Fn1008(m *base.Module) int64
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1042 github.com/goccy/linuxwasm2go/p100.Fn1042
func Fn1042(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p102.Fn1044
func Fn1044(m *base.Module, l0 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1047 github.com/goccy/linuxwasm2go/p100.Fn1047
func Fn1047(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p104.Fn1114
func Fn1114(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p82.Fn1115
func Fn1115(m *base.Module, l0 int64)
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
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1208 github.com/goccy/linuxwasm2go/p105.Fn1208
func Fn1208(m *base.Module, l0 int64) int32
//go:linkname Fn1258 github.com/goccy/linuxwasm2go/p56.Fn1258
func Fn1258(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1316 github.com/goccy/linuxwasm2go/p104.Fn1316
func Fn1316(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p100.Fn1340
func Fn1340(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1386 github.com/goccy/linuxwasm2go/p103.Fn1386
func Fn1386(m *base.Module)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p105.Fn1620
func Fn1620(m *base.Module) int32
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1861 github.com/goccy/linuxwasm2go/p82.Fn1861
func Fn1861(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p78.Fn1862
func Fn1862(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1864 github.com/goccy/linuxwasm2go/p81.Fn1864
func Fn1864(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p83.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p105.Fn1986
func Fn1986(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p86.Fn1988
func Fn1988(m *base.Module, l0 int64)
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2102 github.com/goccy/linuxwasm2go/p92.Fn2102
func Fn2102(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p43.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p56.Fn2148
func Fn2148(m *base.Module, l0 int64)
//go:linkname Fn2169 github.com/goccy/linuxwasm2go/p40.Fn2169
func Fn2169(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2171 github.com/goccy/linuxwasm2go/p86.Fn2171
func Fn2171(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p102.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2407 github.com/goccy/linuxwasm2go/p43.Fn2407
func Fn2407(m *base.Module, l0 int64) int64
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p105.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p69.Fn2695
func Fn2695(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2698 github.com/goccy/linuxwasm2go/p79.Fn2698
func Fn2698(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2867 github.com/goccy/linuxwasm2go/p84.Fn2867
func Fn2867(m *base.Module, l0 int64)
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p1.Fn3184
func Fn3184(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn3233 github.com/goccy/linuxwasm2go/p67.Fn3233
func Fn3233(m *base.Module, l0 int64) int32
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p89.Fn3267
func Fn3267(m *base.Module, l0 int64) int32
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p71.Fn3268
func Fn3268(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p96.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p91.Fn3398
func Fn3398(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3401 github.com/goccy/linuxwasm2go/p82.Fn3401
func Fn3401(m *base.Module, l0 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p76.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p103.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3863 github.com/goccy/linuxwasm2go/p102.Fn3863
func Fn3863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p97.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3944 github.com/goccy/linuxwasm2go/p72.Fn3944
func Fn3944(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p90.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3965 github.com/goccy/linuxwasm2go/p59.Fn3965
func Fn3965(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4380 github.com/goccy/linuxwasm2go/p89.Fn4380
func Fn4380(m *base.Module, l0 int64)
//go:linkname Fn4599 github.com/goccy/linuxwasm2go/p50.Fn4599
func Fn4599(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4600 github.com/goccy/linuxwasm2go/p103.Fn4600
func Fn4600(m *base.Module, l0 int64)
//go:linkname Fn4601 github.com/goccy/linuxwasm2go/p67.Fn4601
func Fn4601(m *base.Module, l0 int64)
//go:linkname Fn4604 github.com/goccy/linuxwasm2go/p67.Fn4604
func Fn4604(m *base.Module, l0 int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p104.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p101.Fn4681
func Fn4681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p76.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p99.Fn4731
func Fn4731(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p105.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p102.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p95.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p94.Fn4874
func Fn4874(m *base.Module, l0 int64) int32
//go:linkname Fn4878 github.com/goccy/linuxwasm2go/p93.Fn4878
func Fn4878(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4972 github.com/goccy/linuxwasm2go/p84.Fn4972
func Fn4972(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4975 github.com/goccy/linuxwasm2go/p61.Fn4975
func Fn4975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn4977 github.com/goccy/linuxwasm2go/p57.Fn4977
func Fn4977(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4991 github.com/goccy/linuxwasm2go/p28.Fn4991
func Fn4991(m *base.Module, l0 int64) int32
//go:linkname Fn5005 github.com/goccy/linuxwasm2go/p44.Fn5005
func Fn5005(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn5029 github.com/goccy/linuxwasm2go/p102.Fn5029
func Fn5029(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p82.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p50.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5332 github.com/goccy/linuxwasm2go/p60.Fn5332
func Fn5332(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p84.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p49.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5386 github.com/goccy/linuxwasm2go/p105.Fn5386
func Fn5386(m *base.Module, l0 int64) int32
//go:linkname Fn5683 github.com/goccy/linuxwasm2go/p57.Fn5683
func Fn5683(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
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
//go:linkname Fn6514 github.com/goccy/linuxwasm2go/p86.Fn6514
func Fn6514(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6515 github.com/goccy/linuxwasm2go/p81.Fn6515
func Fn6515(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6518 github.com/goccy/linuxwasm2go/p103.Fn6518
func Fn6518(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p92.Fn6519
func Fn6519(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6720 github.com/goccy/linuxwasm2go/p103.Fn6720
func Fn6720(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6947 github.com/goccy/linuxwasm2go/p51.Fn6947
func Fn6947(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6953 github.com/goccy/linuxwasm2go/p82.Fn6953
func Fn6953(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn7011 github.com/goccy/linuxwasm2go/p60.Fn7011
func Fn7011(m *base.Module, l0 int64)
//go:linkname Fn7356 github.com/goccy/linuxwasm2go/p104.Fn7356
func Fn7356(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p39.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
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
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p101.Fn7451
func Fn7451(m *base.Module, l0 int64) int32
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p104.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p101.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7476 github.com/goccy/linuxwasm2go/p47.Fn7476
func Fn7476(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p79.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p101.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn7566 github.com/goccy/linuxwasm2go/p66.Fn7566
func Fn7566(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p27.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn8419 github.com/goccy/linuxwasm2go/p90.Fn8419
func Fn8419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8425 github.com/goccy/linuxwasm2go/p92.Fn8425
func Fn8425(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p86.Fn8428
func Fn8428(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p105.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p103.Fn8667
func Fn8667(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8671 github.com/goccy/linuxwasm2go/p105.Fn8671
func Fn8671(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8680 github.com/goccy/linuxwasm2go/p103.Fn8680
func Fn8680(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8684 github.com/goccy/linuxwasm2go/p98.Fn8684
func Fn8684(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8705 github.com/goccy/linuxwasm2go/p87.Fn8705
func Fn8705(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p14.Fn8771
func Fn8771(m *base.Module, l0 int64)
//go:linkname Fn8846 github.com/goccy/linuxwasm2go/p96.Fn8846
func Fn8846(m *base.Module, l0 int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p57.Fn9251
func Fn9251(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn9296 github.com/goccy/linuxwasm2go/p81.Fn9296
func Fn9296(m *base.Module, l0 int64)
//go:linkname Fn9316 github.com/goccy/linuxwasm2go/p68.Fn9316
func Fn9316(m *base.Module, l0 int64) int32
//go:linkname Fn9971 github.com/goccy/linuxwasm2go/p43.Fn9971
func Fn9971(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9972 github.com/goccy/linuxwasm2go/p60.Fn9972
func Fn9972(m *base.Module, l0 int64)
//go:linkname Fn9978 github.com/goccy/linuxwasm2go/p58.Fn9978
func Fn9978(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9980 github.com/goccy/linuxwasm2go/p48.Fn9980
func Fn9980(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn9983 github.com/goccy/linuxwasm2go/p52.Fn9983
func Fn9983(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p96.Fn10181
func Fn10181(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10246 github.com/goccy/linuxwasm2go/p67.Fn10246
func Fn10246(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p50.Fn10248
func Fn10248(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p85.Fn10268
func Fn10268(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10287 github.com/goccy/linuxwasm2go/p100.Fn10287
func Fn10287(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10420 github.com/goccy/linuxwasm2go/p105.Fn10420
func Fn10420(m *base.Module, l0 int64)
//go:linkname Fn10427 github.com/goccy/linuxwasm2go/p104.Fn10427
func Fn10427(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10436 github.com/goccy/linuxwasm2go/p93.Fn10436
func Fn10436(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10471 github.com/goccy/linuxwasm2go/p104.Fn10471
func Fn10471(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10668 github.com/goccy/linuxwasm2go/p102.Fn10668
func Fn10668(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10840 github.com/goccy/linuxwasm2go/p83.Fn10840
func Fn10840(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11420 github.com/goccy/linuxwasm2go/p45.Fn11420
func Fn11420(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn11422 github.com/goccy/linuxwasm2go/p97.Fn11422
func Fn11422(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn11795 github.com/goccy/linuxwasm2go/p83.Fn11795
func Fn11795(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn12120 github.com/goccy/linuxwasm2go/p57.Fn12120
func Fn12120(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn12122 github.com/goccy/linuxwasm2go/p67.Fn12122
func Fn12122(m *base.Module, l0 int64) int64
//go:linkname Fn12139 github.com/goccy/linuxwasm2go/p71.Fn12139
func Fn12139(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12140 github.com/goccy/linuxwasm2go/p48.Fn12140
func Fn12140(m *base.Module, l0 int64)
//go:linkname Fn12236 github.com/goccy/linuxwasm2go/p91.Fn12236
func Fn12236(m *base.Module, l0 int64)
//go:linkname Fn12245 github.com/goccy/linuxwasm2go/p56.Fn12245
func Fn12245(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn12359 github.com/goccy/linuxwasm2go/p52.Fn12359
func Fn12359(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p99.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12388 github.com/goccy/linuxwasm2go/p50.Fn12388
func Fn12388(m *base.Module, l0 int64)
//go:linkname Fn12403 github.com/goccy/linuxwasm2go/p87.Fn12403
func Fn12403(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p60.Fn12421
func Fn12421(m *base.Module, l0 int64)
//go:linkname Fn12494 github.com/goccy/linuxwasm2go/p104.Fn12494
func Fn12494(m *base.Module, l0 int64)
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p24.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12581 github.com/goccy/linuxwasm2go/p103.Fn12581
func Fn12581(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12863 github.com/goccy/linuxwasm2go/p103.Fn12863
func Fn12863(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12895 github.com/goccy/linuxwasm2go/p49.Fn12895
func Fn12895(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p44.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13003 github.com/goccy/linuxwasm2go/p71.Fn13003
func Fn13003(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13445 github.com/goccy/linuxwasm2go/p97.Fn13445
func Fn13445(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13482 github.com/goccy/linuxwasm2go/p30.Fn13482
func Fn13482(m *base.Module, l0 int64)
//go:linkname Fn13496 github.com/goccy/linuxwasm2go/p70.Fn13496
func Fn13496(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn13497 github.com/goccy/linuxwasm2go/p74.Fn13497
func Fn13497(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p73.Fn13512
func Fn13512(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13963 github.com/goccy/linuxwasm2go/p71.Fn13963
func Fn13963(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p73.Fn13965
func Fn13965(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13969 github.com/goccy/linuxwasm2go/p88.Fn13969
func Fn13969(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13970 github.com/goccy/linuxwasm2go/p94.Fn13970
func Fn13970(m *base.Module, l0 int64)
//go:linkname Fn13983 github.com/goccy/linuxwasm2go/p66.Fn13983
func Fn13983(m *base.Module, l0 int64) int64
//go:linkname Fn13990 github.com/goccy/linuxwasm2go/p94.Fn13990
func Fn13990(m *base.Module, l0 int64)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p98.Fn14048
func Fn14048(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14058 github.com/goccy/linuxwasm2go/p60.Fn14058
func Fn14058(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p102.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14141 github.com/goccy/linuxwasm2go/p97.Fn14141
func Fn14141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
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
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p96.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14498 github.com/goccy/linuxwasm2go/p71.Fn14498
func Fn14498(m *base.Module, l0 int64) int32
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14550 github.com/goccy/linuxwasm2go/p100.Fn14550
func Fn14550(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14552 github.com/goccy/linuxwasm2go/p42.Fn14552
func Fn14552(m *base.Module, l0 int64) int64
//go:linkname Fn14564 github.com/goccy/linuxwasm2go/p80.Fn14564
func Fn14564(m *base.Module, l0 int32) int64
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14583 github.com/goccy/linuxwasm2go/p104.Fn14583
func Fn14583(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn15673 github.com/goccy/linuxwasm2go/p51.Fn15673
func Fn15673(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn15757 github.com/goccy/linuxwasm2go/p69.Fn15757
func Fn15757(m *base.Module, l0 int64, l1 int64, l2 int64) int32
