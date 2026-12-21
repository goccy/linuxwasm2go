//go:build !arm64 && (!amd64 || !amd64.v2)

package p20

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
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn287 github.com/goccy/linuxwasm2go/p94.Fn287
func Fn287(m *base.Module) int32
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p99.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p85.Fn398
func Fn398(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p105.Fn405
func Fn405(m *base.Module, l0 int64, l1 int32, l2 int32)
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
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p100.Fn505
func Fn505(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p81.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p102.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p103.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1422 github.com/goccy/linuxwasm2go/p105.Fn1422
func Fn1422(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p104.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p105.Fn1986
func Fn1986(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p104.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2140 github.com/goccy/linuxwasm2go/p22.Fn2140
func Fn2140(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn2149 github.com/goccy/linuxwasm2go/p61.Fn2149
func Fn2149(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2150 github.com/goccy/linuxwasm2go/p58.Fn2150
func Fn2150(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2151 github.com/goccy/linuxwasm2go/p62.Fn2151
func Fn2151(m *base.Module, l0 int64) int32
//go:linkname Fn2153 github.com/goccy/linuxwasm2go/p65.Fn2153
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2168 github.com/goccy/linuxwasm2go/p37.Fn2168
func Fn2168(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p102.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2264 github.com/goccy/linuxwasm2go/p78.Fn2264
func Fn2264(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p105.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p70.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2546 github.com/goccy/linuxwasm2go/p71.Fn2546
func Fn2546(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32)
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p68.Fn2547
func Fn2547(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2612 github.com/goccy/linuxwasm2go/p89.Fn2612
func Fn2612(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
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
//go:linkname Fn2805 github.com/goccy/linuxwasm2go/p73.Fn2805
func Fn2805(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2813 github.com/goccy/linuxwasm2go/p53.Fn2813
func Fn2813(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2827 github.com/goccy/linuxwasm2go/p75.Fn2827
func Fn2827(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p94.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2964 github.com/goccy/linuxwasm2go/p73.Fn2964
func Fn2964(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p98.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p75.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p100.Fn3171
func Fn3171(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3214 github.com/goccy/linuxwasm2go/p83.Fn3214
func Fn3214(m *base.Module, l0 int64) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p88.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3332 github.com/goccy/linuxwasm2go/p75.Fn3332
func Fn3332(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p33.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p72.Fn3451
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p104.Fn3456
func Fn3456(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3460 github.com/goccy/linuxwasm2go/p105.Fn3460
func Fn3460(m *base.Module, l0 int32) int64
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p76.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p104.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3939 github.com/goccy/linuxwasm2go/p105.Fn3939
func Fn3939(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p105.Fn3948
func Fn3948(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3953 github.com/goccy/linuxwasm2go/p92.Fn3953
func Fn3953(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p90.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p92.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4845 github.com/goccy/linuxwasm2go/p92.Fn4845
func Fn4845(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4927 github.com/goccy/linuxwasm2go/p75.Fn4927
func Fn4927(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5199 github.com/goccy/linuxwasm2go/p104.Fn5199
func Fn5199(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5323 github.com/goccy/linuxwasm2go/p78.Fn5323
func Fn5323(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn5388 github.com/goccy/linuxwasm2go/p94.Fn5388
func Fn5388(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5392 github.com/goccy/linuxwasm2go/p101.Fn5392
func Fn5392(m *base.Module, l0 int64) int32
//go:linkname Fn5397 github.com/goccy/linuxwasm2go/p85.Fn5397
func Fn5397(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5681 github.com/goccy/linuxwasm2go/p83.Fn5681
func Fn5681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5684 github.com/goccy/linuxwasm2go/p70.Fn5684
func Fn5684(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5705 github.com/goccy/linuxwasm2go/p74.Fn5705
func Fn5705(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p89.Fn5706
func Fn5706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn5724 github.com/goccy/linuxwasm2go/p104.Fn5724
func Fn5724(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6666 github.com/goccy/linuxwasm2go/p77.Fn6666
func Fn6666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6894 github.com/goccy/linuxwasm2go/p74.Fn6894
func Fn6894(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6896 github.com/goccy/linuxwasm2go/p89.Fn6896
func Fn6896(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6943 github.com/goccy/linuxwasm2go/p98.Fn6943
func Fn6943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6963 github.com/goccy/linuxwasm2go/p100.Fn6963
func Fn6963(m *base.Module, l0 int64) int32
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p83.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p100.Fn7019
func Fn7019(m *base.Module, l0 int64)
//go:linkname Fn7020 github.com/goccy/linuxwasm2go/p104.Fn7020
func Fn7020(m *base.Module, l0 int64)
//go:linkname Fn7105 github.com/goccy/linuxwasm2go/p88.Fn7105
func Fn7105(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p91.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7454 github.com/goccy/linuxwasm2go/p104.Fn7454
func Fn7454(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p79.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p101.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p83.Fn7590
func Fn7590(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7705 github.com/goccy/linuxwasm2go/p105.Fn7705
func Fn7705(m *base.Module, l0 int64) int64
//go:linkname Fn7706 github.com/goccy/linuxwasm2go/p104.Fn7706
func Fn7706(m *base.Module, l0 int64) int64
//go:linkname Fn7710 github.com/goccy/linuxwasm2go/p27.Fn7710
func Fn7710(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p100.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn7730 github.com/goccy/linuxwasm2go/p76.Fn7730
func Fn7730(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7780 github.com/goccy/linuxwasm2go/p87.Fn7780
func Fn7780(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7792 github.com/goccy/linuxwasm2go/p70.Fn7792
func Fn7792(m *base.Module, l0 int64) int64
//go:linkname Fn7798 github.com/goccy/linuxwasm2go/p79.Fn7798
func Fn7798(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7804 github.com/goccy/linuxwasm2go/p87.Fn7804
func Fn7804(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7827 github.com/goccy/linuxwasm2go/p90.Fn7827
func Fn7827(m *base.Module, l0 int64)
//go:linkname Fn7829 github.com/goccy/linuxwasm2go/p65.Fn7829
func Fn7829(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p102.Fn7830
func Fn7830(m *base.Module, l0 int64)
//go:linkname Fn7836 github.com/goccy/linuxwasm2go/p90.Fn7836
func Fn7836(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7841 github.com/goccy/linuxwasm2go/p62.Fn7841
func Fn7841(m *base.Module, l0 int32)
//go:linkname Fn8059 github.com/goccy/linuxwasm2go/p77.Fn8059
func Fn8059(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8060 github.com/goccy/linuxwasm2go/p71.Fn8060
func Fn8060(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8063 github.com/goccy/linuxwasm2go/p66.Fn8063
func Fn8063(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8071 github.com/goccy/linuxwasm2go/p61.Fn8071
func Fn8071(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8075 github.com/goccy/linuxwasm2go/p72.Fn8075
func Fn8075(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8076 github.com/goccy/linuxwasm2go/p24.Fn8076
func Fn8076(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8077 github.com/goccy/linuxwasm2go/p58.Fn8077
func Fn8077(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p72.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p103.Fn8087
func Fn8087(m *base.Module, l0 int64) int64
//go:linkname Fn8130 github.com/goccy/linuxwasm2go/p48.Fn8130
func Fn8130(m *base.Module, l0 int64) int64
//go:linkname Fn8163 github.com/goccy/linuxwasm2go/p69.Fn8163
func Fn8163(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8164 github.com/goccy/linuxwasm2go/p68.Fn8164
func Fn8164(m *base.Module, l0 int64) int64
//go:linkname Fn8168 github.com/goccy/linuxwasm2go/p58.Fn8168
func Fn8168(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8273 github.com/goccy/linuxwasm2go/p82.Fn8273
func Fn8273(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p99.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p100.Fn8275
func Fn8275(m *base.Module, l0 int64)
//go:linkname Fn8284 github.com/goccy/linuxwasm2go/p93.Fn8284
func Fn8284(m *base.Module, l0 int64) int32
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p62.Fn8288
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn8290 github.com/goccy/linuxwasm2go/p72.Fn8290
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn8293 github.com/goccy/linuxwasm2go/p104.Fn8293
func Fn8293(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8297 github.com/goccy/linuxwasm2go/p71.Fn8297
func Fn8297(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8305 github.com/goccy/linuxwasm2go/p92.Fn8305
func Fn8305(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8363 github.com/goccy/linuxwasm2go/p105.Fn8363
func Fn8363(m *base.Module, l0 int64) int64
//go:linkname Fn8370 github.com/goccy/linuxwasm2go/p72.Fn8370
func Fn8370(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9651 github.com/goccy/linuxwasm2go/p48.Fn9651
func Fn9651(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn9656 github.com/goccy/linuxwasm2go/p99.Fn9656
func Fn9656(m *base.Module, l0 int64)
//go:linkname Fn9659 github.com/goccy/linuxwasm2go/p101.Fn9659
func Fn9659(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9662 github.com/goccy/linuxwasm2go/p104.Fn9662
func Fn9662(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9663 github.com/goccy/linuxwasm2go/p76.Fn9663
func Fn9663(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9747 github.com/goccy/linuxwasm2go/p72.Fn9747
func Fn9747(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10453 github.com/goccy/linuxwasm2go/p70.Fn10453
func Fn10453(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10454 github.com/goccy/linuxwasm2go/p67.Fn10454
func Fn10454(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p93.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10552 github.com/goccy/linuxwasm2go/p71.Fn10552
func Fn10552(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10599 github.com/goccy/linuxwasm2go/p77.Fn10599
func Fn10599(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn12302 github.com/goccy/linuxwasm2go/p42.Fn12302
func Fn12302(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12330 github.com/goccy/linuxwasm2go/p86.Fn12330
func Fn12330(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12741 github.com/goccy/linuxwasm2go/p104.Fn12741
func Fn12741(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12826 github.com/goccy/linuxwasm2go/p71.Fn12826
func Fn12826(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12837 github.com/goccy/linuxwasm2go/p85.Fn12837
func Fn12837(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12838 github.com/goccy/linuxwasm2go/p95.Fn12838
func Fn12838(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12841 github.com/goccy/linuxwasm2go/p60.Fn12841
func Fn12841(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12842 github.com/goccy/linuxwasm2go/p49.Fn12842
func Fn12842(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn12845 github.com/goccy/linuxwasm2go/p63.Fn12845
func Fn12845(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12863 github.com/goccy/linuxwasm2go/p103.Fn12863
func Fn12863(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p44.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13152 github.com/goccy/linuxwasm2go/p52.Fn13152
func Fn13152(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13153 github.com/goccy/linuxwasm2go/p84.Fn13153
func Fn13153(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13155 github.com/goccy/linuxwasm2go/p70.Fn13155
func Fn13155(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p56.Fn15736
func Fn15736(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p55.Fn15737
func Fn15737(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15738 github.com/goccy/linuxwasm2go/p53.Fn15738
func Fn15738(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p54.Fn15739
func Fn15739(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15742 github.com/goccy/linuxwasm2go/p55.Fn15742
func Fn15742(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn15743 github.com/goccy/linuxwasm2go/p51.Fn15743
func Fn15743(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn15745 github.com/goccy/linuxwasm2go/p67.Fn15745
func Fn15745(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
