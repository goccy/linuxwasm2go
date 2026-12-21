//go:build !arm64 && (!amd64 || !amd64.v2)

package p11

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p53.Fn163
func Fn163(m *base.Module, l0 int64)
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p105.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn288 github.com/goccy/linuxwasm2go/p21.Fn288
func Fn288(m *base.Module, l0 int64)
//go:linkname Fn293 github.com/goccy/linuxwasm2go/p105.Fn293
func Fn293(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn377 github.com/goccy/linuxwasm2go/p92.Fn377
func Fn377(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn382 github.com/goccy/linuxwasm2go/p62.Fn382
func Fn382(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn395 github.com/goccy/linuxwasm2go/p85.Fn395
func Fn395(m *base.Module, l0 int64) int32
//go:linkname Fn410 github.com/goccy/linuxwasm2go/p96.Fn410
func Fn410(m *base.Module, l0 int64)
//go:linkname Fn413 github.com/goccy/linuxwasm2go/p70.Fn413
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn416 github.com/goccy/linuxwasm2go/p82.Fn416
func Fn416(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn417 github.com/goccy/linuxwasm2go/p88.Fn417
func Fn417(m *base.Module, l0 int64) int32
//go:linkname Fn492 github.com/goccy/linuxwasm2go/p84.Fn492
func Fn492(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn528 github.com/goccy/linuxwasm2go/p101.Fn528
func Fn528(m *base.Module, l0 int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn602 github.com/goccy/linuxwasm2go/p104.Fn602
func Fn602(m *base.Module, l0 int64) int64
//go:linkname Fn616 github.com/goccy/linuxwasm2go/p97.Fn616
func Fn616(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn627 github.com/goccy/linuxwasm2go/p97.Fn627
func Fn627(m *base.Module)
//go:linkname Fn676 github.com/goccy/linuxwasm2go/p90.Fn676
func Fn676(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p100.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p92.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn729 github.com/goccy/linuxwasm2go/p91.Fn729
func Fn729(m *base.Module, l0 int64)
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p94.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn772 github.com/goccy/linuxwasm2go/p100.Fn772
func Fn772(m *base.Module, l0 int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn800 github.com/goccy/linuxwasm2go/p76.Fn800
func Fn800(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn814 github.com/goccy/linuxwasm2go/p105.Fn814
func Fn814(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p26.Fn984
func Fn984(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p81.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1035 github.com/goccy/linuxwasm2go/p95.Fn1035
func Fn1035(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1048 github.com/goccy/linuxwasm2go/p100.Fn1048
func Fn1048(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p105.Fn1070
func Fn1070(m *base.Module, l0 int64)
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
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p96.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p104.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1137 github.com/goccy/linuxwasm2go/p103.Fn1137
func Fn1137(m *base.Module, l0 int64) int32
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
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p105.Fn1346
func Fn1346(m *base.Module, l0 int64) int64
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p102.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p103.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1835 github.com/goccy/linuxwasm2go/p85.Fn1835
func Fn1835(m *base.Module, l0 int64)
//go:linkname Fn1836 github.com/goccy/linuxwasm2go/p101.Fn1836
func Fn1836(m *base.Module)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1861 github.com/goccy/linuxwasm2go/p82.Fn1861
func Fn1861(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p100.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn2235 github.com/goccy/linuxwasm2go/p104.Fn2235
func Fn2235(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn2340 github.com/goccy/linuxwasm2go/p104.Fn2340
func Fn2340(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p89.Fn2704
func Fn2704(m *base.Module, l0 int64) int64
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p68.Fn2707
func Fn2707(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2959 github.com/goccy/linuxwasm2go/p105.Fn2959
func Fn2959(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2964 github.com/goccy/linuxwasm2go/p73.Fn2964
func Fn2964(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p98.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2983 github.com/goccy/linuxwasm2go/p104.Fn2983
func Fn2983(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2986 github.com/goccy/linuxwasm2go/p65.Fn2986
func Fn2986(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2991 github.com/goccy/linuxwasm2go/p69.Fn2991
func Fn2991(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2992 github.com/goccy/linuxwasm2go/p100.Fn2992
func Fn2992(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3022 github.com/goccy/linuxwasm2go/p86.Fn3022
func Fn3022(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p98.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p100.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3198 github.com/goccy/linuxwasm2go/p92.Fn3198
func Fn3198(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3199 github.com/goccy/linuxwasm2go/p104.Fn3199
func Fn3199(m *base.Module, l0 int64)
//go:linkname Fn3208 github.com/goccy/linuxwasm2go/p75.Fn3208
func Fn3208(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3209 github.com/goccy/linuxwasm2go/p100.Fn3209
func Fn3209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3212 github.com/goccy/linuxwasm2go/p103.Fn3212
func Fn3212(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3213 github.com/goccy/linuxwasm2go/p100.Fn3213
func Fn3213(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p99.Fn3221
func Fn3221(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3228 github.com/goccy/linuxwasm2go/p67.Fn3228
func Fn3228(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p88.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p71.Fn3244
func Fn3244(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p63.Fn3246
func Fn3246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p71.Fn3247
func Fn3247(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p45.Fn3255
func Fn3255(m *base.Module, l0 int64) int32
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p96.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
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
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p104.Fn3380
func Fn3380(m *base.Module) int32
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p102.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p104.Fn3382
func Fn3382(m *base.Module, l0 int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p83.Fn3389
func Fn3389(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3390 github.com/goccy/linuxwasm2go/p97.Fn3390
func Fn3390(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3402 github.com/goccy/linuxwasm2go/p103.Fn3402
func Fn3402(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3418 github.com/goccy/linuxwasm2go/p101.Fn3418
func Fn3418(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p48.Fn3429
func Fn3429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3447 github.com/goccy/linuxwasm2go/p56.Fn3447
func Fn3447(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3449 github.com/goccy/linuxwasm2go/p93.Fn3449
func Fn3449(m *base.Module, l0 int64)
//go:linkname Fn3459 github.com/goccy/linuxwasm2go/p102.Fn3459
func Fn3459(m *base.Module, l0 int64) int64
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p99.Fn3505
func Fn3505(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p76.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3527 github.com/goccy/linuxwasm2go/p63.Fn3527
func Fn3527(m *base.Module, l0 int64) int64
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p40.Fn3614
func Fn3614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p86.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p66.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3799 github.com/goccy/linuxwasm2go/p94.Fn3799
func Fn3799(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4280 github.com/goccy/linuxwasm2go/p104.Fn4280
func Fn4280(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p90.Fn4281
func Fn4281(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4290 github.com/goccy/linuxwasm2go/p93.Fn4290
func Fn4290(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p102.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6104 github.com/goccy/linuxwasm2go/p67.Fn6104
func Fn6104(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6111 github.com/goccy/linuxwasm2go/p97.Fn6111
func Fn6111(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn6114 github.com/goccy/linuxwasm2go/p97.Fn6114
func Fn6114(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p79.Fn6115
func Fn6115(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6131 github.com/goccy/linuxwasm2go/p103.Fn6131
func Fn6131(m *base.Module, l0 int64) int32
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p104.Fn6152
func Fn6152(m *base.Module, l0 int64) int64
//go:linkname Fn6153 github.com/goccy/linuxwasm2go/p103.Fn6153
func Fn6153(m *base.Module, l0 int64) int64
//go:linkname Fn6154 github.com/goccy/linuxwasm2go/p102.Fn6154
func Fn6154(m *base.Module, l0 int64) int64
//go:linkname Fn6169 github.com/goccy/linuxwasm2go/p81.Fn6169
func Fn6169(m *base.Module, l0 int64)
//go:linkname Fn6172 github.com/goccy/linuxwasm2go/p95.Fn6172
func Fn6172(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6236 github.com/goccy/linuxwasm2go/p72.Fn6236
func Fn6236(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6238 github.com/goccy/linuxwasm2go/p72.Fn6238
func Fn6238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn6271 github.com/goccy/linuxwasm2go/p76.Fn6271
func Fn6271(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6273 github.com/goccy/linuxwasm2go/p69.Fn6273
func Fn6273(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6281 github.com/goccy/linuxwasm2go/p92.Fn6281
func Fn6281(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6298 github.com/goccy/linuxwasm2go/p66.Fn6298
func Fn6298(m *base.Module, l0 int64)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6704 github.com/goccy/linuxwasm2go/p97.Fn6704
func Fn6704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6842 github.com/goccy/linuxwasm2go/p105.Fn6842
func Fn6842(m *base.Module) int64
//go:linkname Fn7348 github.com/goccy/linuxwasm2go/p104.Fn7348
func Fn7348(m *base.Module, l0 int64) int32
//go:linkname Fn7352 github.com/goccy/linuxwasm2go/p22.Fn7352
func Fn7352(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p100.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7356 github.com/goccy/linuxwasm2go/p104.Fn7356
func Fn7356(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7395 github.com/goccy/linuxwasm2go/p102.Fn7395
func Fn7395(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7442 github.com/goccy/linuxwasm2go/p103.Fn7442
func Fn7442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7443 github.com/goccy/linuxwasm2go/p100.Fn7443
func Fn7443(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p101.Fn7451
func Fn7451(m *base.Module, l0 int64) int32
//go:linkname Fn7482 github.com/goccy/linuxwasm2go/p102.Fn7482
func Fn7482(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7497 github.com/goccy/linuxwasm2go/p53.Fn7497
func Fn7497(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p27.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7589 github.com/goccy/linuxwasm2go/p104.Fn7589
func Fn7589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn7661 github.com/goccy/linuxwasm2go/p103.Fn7661
func Fn7661(m *base.Module, l0 int64)
//go:linkname Fn7677 github.com/goccy/linuxwasm2go/p71.Fn7677
func Fn7677(m *base.Module, l0 int64) int32
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p104.Fn7678
func Fn7678(m *base.Module, l0 int64)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8101 github.com/goccy/linuxwasm2go/p24.Fn8101
func Fn8101(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8107 github.com/goccy/linuxwasm2go/p97.Fn8107
func Fn8107(m *base.Module, l0 int64)
//go:linkname Fn8109 github.com/goccy/linuxwasm2go/p68.Fn8109
func Fn8109(m *base.Module, l0 int64) int32
//go:linkname Fn8111 github.com/goccy/linuxwasm2go/p85.Fn8111
func Fn8111(m *base.Module, l0 int64) int64
//go:linkname Fn8120 github.com/goccy/linuxwasm2go/p103.Fn8120
func Fn8120(m *base.Module, l0 int64)
//go:linkname Fn8121 github.com/goccy/linuxwasm2go/p64.Fn8121
func Fn8121(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8136 github.com/goccy/linuxwasm2go/p101.Fn8136
func Fn8136(m *base.Module, l0 int64)
//go:linkname Fn8142 github.com/goccy/linuxwasm2go/p70.Fn8142
func Fn8142(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8153 github.com/goccy/linuxwasm2go/p104.Fn8153
func Fn8153(m *base.Module, l0 int64)
//go:linkname Fn8178 github.com/goccy/linuxwasm2go/p102.Fn8178
func Fn8178(m *base.Module, l0 int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p89.Fn8254
func Fn8254(m *base.Module, l0 int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p104.Fn8256
func Fn8256(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8259 github.com/goccy/linuxwasm2go/p77.Fn8259
func Fn8259(m *base.Module, l0 int64)
//go:linkname Fn8267 github.com/goccy/linuxwasm2go/p63.Fn8267
func Fn8267(m *base.Module, l0 int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p100.Fn8270
func Fn8270(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8272 github.com/goccy/linuxwasm2go/p101.Fn8272
func Fn8272(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p99.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8276 github.com/goccy/linuxwasm2go/p92.Fn8276
func Fn8276(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p103.Fn8315
func Fn8315(m *base.Module, l0 int64)
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8351 github.com/goccy/linuxwasm2go/p81.Fn8351
func Fn8351(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn8353 github.com/goccy/linuxwasm2go/p84.Fn8353
func Fn8353(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8548 github.com/goccy/linuxwasm2go/p87.Fn8548
func Fn8548(m *base.Module, l0 int64)
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p49.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8619 github.com/goccy/linuxwasm2go/p42.Fn8619
func Fn8619(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p14.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p105.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8843 github.com/goccy/linuxwasm2go/p101.Fn8843
func Fn8843(m *base.Module, l0 int64)
//go:linkname Fn10355 github.com/goccy/linuxwasm2go/p104.Fn10355
func Fn10355(m *base.Module, l0 int64) int64
//go:linkname Fn10356 github.com/goccy/linuxwasm2go/p89.Fn10356
func Fn10356(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10360 github.com/goccy/linuxwasm2go/p93.Fn10360
func Fn10360(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10363 github.com/goccy/linuxwasm2go/p101.Fn10363
func Fn10363(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn10365 github.com/goccy/linuxwasm2go/p76.Fn10365
func Fn10365(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p71.Fn10509
func Fn10509(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10555 github.com/goccy/linuxwasm2go/p96.Fn10555
func Fn10555(m *base.Module, l0 int64) int32
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10841 github.com/goccy/linuxwasm2go/p95.Fn10841
func Fn10841(m *base.Module, l0 int64)
//go:linkname Fn10845 github.com/goccy/linuxwasm2go/p99.Fn10845
func Fn10845(m *base.Module, l0 int64)
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p103.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10921 github.com/goccy/linuxwasm2go/p105.Fn10921
func Fn10921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn11614 github.com/goccy/linuxwasm2go/p89.Fn11614
func Fn11614(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn11628 github.com/goccy/linuxwasm2go/p67.Fn11628
func Fn11628(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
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
//go:linkname Fn11642 github.com/goccy/linuxwasm2go/p58.Fn11642
func Fn11642(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn11670 github.com/goccy/linuxwasm2go/p57.Fn11670
func Fn11670(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11673 github.com/goccy/linuxwasm2go/p101.Fn11673
func Fn11673(m *base.Module, l0 int64)
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p92.Fn11681
func Fn11681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn11697 github.com/goccy/linuxwasm2go/p101.Fn11697
func Fn11697(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11701 github.com/goccy/linuxwasm2go/p94.Fn11701
func Fn11701(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12751 github.com/goccy/linuxwasm2go/p84.Fn12751
func Fn12751(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12888 github.com/goccy/linuxwasm2go/p56.Fn12888
func Fn12888(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int32)
//go:linkname Fn12891 github.com/goccy/linuxwasm2go/p51.Fn12891
func Fn12891(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p57.Fn12963
func Fn12963(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12965 github.com/goccy/linuxwasm2go/p39.Fn12965
func Fn12965(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12966 github.com/goccy/linuxwasm2go/p33.Fn12966
func Fn12966(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12967 github.com/goccy/linuxwasm2go/p65.Fn12967
func Fn12967(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12968 github.com/goccy/linuxwasm2go/p58.Fn12968
func Fn12968(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12969 github.com/goccy/linuxwasm2go/p68.Fn12969
func Fn12969(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn13110 github.com/goccy/linuxwasm2go/p95.Fn13110
func Fn13110(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn13411 github.com/goccy/linuxwasm2go/p92.Fn13411
func Fn13411(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn13413 github.com/goccy/linuxwasm2go/p92.Fn13413
func Fn13413(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13464 github.com/goccy/linuxwasm2go/p99.Fn13464
func Fn13464(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13733 github.com/goccy/linuxwasm2go/p84.Fn13733
func Fn13733(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13972 github.com/goccy/linuxwasm2go/p27.Fn13972
func Fn13972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p66.Fn14049
func Fn14049(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p39.Fn14051
func Fn14051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14053 github.com/goccy/linuxwasm2go/p53.Fn14053
func Fn14053(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14054 github.com/goccy/linuxwasm2go/p70.Fn14054
func Fn14054(m *base.Module, l0 int64)
//go:linkname Fn14056 github.com/goccy/linuxwasm2go/p59.Fn14056
func Fn14056(m *base.Module, l0 int64)
//go:linkname Fn14062 github.com/goccy/linuxwasm2go/p73.Fn14062
func Fn14062(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn14072 github.com/goccy/linuxwasm2go/p30.Fn14072
func Fn14072(m *base.Module, l0 int64)
//go:linkname Fn14073 github.com/goccy/linuxwasm2go/p68.Fn14073
func Fn14073(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14079 github.com/goccy/linuxwasm2go/p67.Fn14079
func Fn14079(m *base.Module, l0 int64) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p102.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p100.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p95.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p67.Fn14207
func Fn14207(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p64.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14560 github.com/goccy/linuxwasm2go/p64.Fn14560
func Fn14560(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14576 github.com/goccy/linuxwasm2go/p104.Fn14576
func Fn14576(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14636 github.com/goccy/linuxwasm2go/p81.Fn14636
func Fn14636(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14637 github.com/goccy/linuxwasm2go/p86.Fn14637
func Fn14637(m *base.Module, l0 int64, l1 int32) int32
