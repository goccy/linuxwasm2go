//go:build !arm64 && (!amd64 || !amd64.v2)

package p53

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
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p79.Fn265
func Fn265(m *base.Module, l0 int32) int64
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p105.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn372 github.com/goccy/linuxwasm2go/p83.Fn372
func Fn372(m *base.Module, l0 int64)
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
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
//go:linkname Fn500 github.com/goccy/linuxwasm2go/p76.Fn500
func Fn500(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p98.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p82.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p100.Fn505
func Fn505(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn528 github.com/goccy/linuxwasm2go/p101.Fn528
func Fn528(m *base.Module, l0 int64)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p35.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p64.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn550 github.com/goccy/linuxwasm2go/p82.Fn550
func Fn550(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn616 github.com/goccy/linuxwasm2go/p97.Fn616
func Fn616(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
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
//go:linkname Fn1036 github.com/goccy/linuxwasm2go/p104.Fn1036
func Fn1036(m *base.Module, l0 int64) int64
//go:linkname Fn1039 github.com/goccy/linuxwasm2go/p95.Fn1039
func Fn1039(m *base.Module, l0 int64)
//go:linkname Fn1043 github.com/goccy/linuxwasm2go/p101.Fn1043
func Fn1043(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p102.Fn1044
func Fn1044(m *base.Module, l0 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p105.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1079 github.com/goccy/linuxwasm2go/p85.Fn1079
func Fn1079(m *base.Module, l0 int64, l1 int32, l2 int32)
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
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1186 github.com/goccy/linuxwasm2go/p27.Fn1186
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p71.Fn1454
func Fn1454(m *base.Module, l0 int32)
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p64.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p59.Fn1724
func Fn1724(m *base.Module, l0 int64)
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p86.Fn1988
func Fn1988(m *base.Module, l0 int64)
//go:linkname Fn1989 github.com/goccy/linuxwasm2go/p98.Fn1989
func Fn1989(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p43.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p104.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p47.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2351 github.com/goccy/linuxwasm2go/p15.Fn2351
func Fn2351(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2540 github.com/goccy/linuxwasm2go/p87.Fn2540
func Fn2540(m *base.Module, l0 int64) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p54.Fn2556
func Fn2556(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2617 github.com/goccy/linuxwasm2go/p65.Fn2617
func Fn2617(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn2619 github.com/goccy/linuxwasm2go/p17.Fn2619
func Fn2619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p69.Fn2695
func Fn2695(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2794 github.com/goccy/linuxwasm2go/p57.Fn2794
func Fn2794(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p101.Fn2803
func Fn2803(m *base.Module, l0 int64)
//go:linkname Fn2808 github.com/goccy/linuxwasm2go/p74.Fn2808
func Fn2808(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2812 github.com/goccy/linuxwasm2go/p67.Fn2812
func Fn2812(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p78.Fn2818
func Fn2818(m *base.Module, l0 int64) int64
//go:linkname Fn2967 github.com/goccy/linuxwasm2go/p63.Fn2967
func Fn2967(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2999 github.com/goccy/linuxwasm2go/p82.Fn2999
func Fn2999(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p56.Fn3087
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn3104 github.com/goccy/linuxwasm2go/p73.Fn3104
func Fn3104(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3105 github.com/goccy/linuxwasm2go/p104.Fn3105
func Fn3105(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3137 github.com/goccy/linuxwasm2go/p105.Fn3137
func Fn3137(m *base.Module, l0 int64)
//go:linkname Fn3138 github.com/goccy/linuxwasm2go/p105.Fn3138
func Fn3138(m *base.Module, l0 int64)
//go:linkname Fn3147 github.com/goccy/linuxwasm2go/p92.Fn3147
func Fn3147(m *base.Module, l0 int64)
//go:linkname Fn3148 github.com/goccy/linuxwasm2go/p91.Fn3148
func Fn3148(m *base.Module, l0 int64)
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p96.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3353 github.com/goccy/linuxwasm2go/p38.Fn3353
func Fn3353(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3354 github.com/goccy/linuxwasm2go/p98.Fn3354
func Fn3354(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3366 github.com/goccy/linuxwasm2go/p102.Fn3366
func Fn3366(m *base.Module, l0 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p72.Fn3451
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p104.Fn3456
func Fn3456(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p102.Fn3780
func Fn3780(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3799 github.com/goccy/linuxwasm2go/p94.Fn3799
func Fn3799(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p78.Fn3837
func Fn3837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p70.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p31.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4122 github.com/goccy/linuxwasm2go/p102.Fn4122
func Fn4122(m *base.Module, l0 int64)
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p63.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4981 github.com/goccy/linuxwasm2go/p62.Fn4981
func Fn4981(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p2.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4991 github.com/goccy/linuxwasm2go/p28.Fn4991
func Fn4991(m *base.Module, l0 int64) int32
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p50.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5332 github.com/goccy/linuxwasm2go/p60.Fn5332
func Fn5332(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5794 github.com/goccy/linuxwasm2go/p73.Fn5794
func Fn5794(m *base.Module, l0 int64) int32
//go:linkname Fn5804 github.com/goccy/linuxwasm2go/p75.Fn5804
func Fn5804(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn6397 github.com/goccy/linuxwasm2go/p50.Fn6397
func Fn6397(m *base.Module, l0 int64) int64
//go:linkname Fn6434 github.com/goccy/linuxwasm2go/p79.Fn6434
func Fn6434(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6437 github.com/goccy/linuxwasm2go/p46.Fn6437
func Fn6437(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6438 github.com/goccy/linuxwasm2go/p72.Fn6438
func Fn6438(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6464 github.com/goccy/linuxwasm2go/p59.Fn6464
func Fn6464(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn6505 github.com/goccy/linuxwasm2go/p65.Fn6505
func Fn6505(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p102.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6732 github.com/goccy/linuxwasm2go/p102.Fn6732
func Fn6732(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6736 github.com/goccy/linuxwasm2go/p103.Fn6736
func Fn6736(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6829 github.com/goccy/linuxwasm2go/p103.Fn6829
func Fn6829(m *base.Module, l0 int64)
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p12.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6903 github.com/goccy/linuxwasm2go/p104.Fn6903
func Fn6903(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6911 github.com/goccy/linuxwasm2go/p105.Fn6911
func Fn6911(m *base.Module, l0 int64) int32
//go:linkname Fn6915 github.com/goccy/linuxwasm2go/p99.Fn6915
func Fn6915(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6953 github.com/goccy/linuxwasm2go/p82.Fn6953
func Fn6953(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p83.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7100 github.com/goccy/linuxwasm2go/p38.Fn7100
func Fn7100(m *base.Module, l0 int64) int32
//go:linkname Fn7141 github.com/goccy/linuxwasm2go/p96.Fn7141
func Fn7141(m *base.Module, l0 int64)
//go:linkname Fn7238 github.com/goccy/linuxwasm2go/p104.Fn7238
func Fn7238(m *base.Module, l0 int64)
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p15.Fn7265
func Fn7265(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7279 github.com/goccy/linuxwasm2go/p104.Fn7279
func Fn7279(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7352 github.com/goccy/linuxwasm2go/p22.Fn7352
func Fn7352(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p100.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p39.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7393 github.com/goccy/linuxwasm2go/p75.Fn7393
func Fn7393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7395 github.com/goccy/linuxwasm2go/p102.Fn7395
func Fn7395(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7396 github.com/goccy/linuxwasm2go/p102.Fn7396
func Fn7396(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7410 github.com/goccy/linuxwasm2go/p91.Fn7410
func Fn7410(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7427 github.com/goccy/linuxwasm2go/p103.Fn7427
func Fn7427(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7442 github.com/goccy/linuxwasm2go/p103.Fn7442
func Fn7442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7443 github.com/goccy/linuxwasm2go/p100.Fn7443
func Fn7443(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7449 github.com/goccy/linuxwasm2go/p100.Fn7449
func Fn7449(m *base.Module, l0 int64) int32
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p101.Fn7451
func Fn7451(m *base.Module, l0 int64) int32
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p49.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7549 github.com/goccy/linuxwasm2go/p18.Fn7549
func Fn7549(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p27.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7578 github.com/goccy/linuxwasm2go/p96.Fn7578
func Fn7578(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7587 github.com/goccy/linuxwasm2go/p90.Fn7587
func Fn7587(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7735 github.com/goccy/linuxwasm2go/p62.Fn7735
func Fn7735(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7805 github.com/goccy/linuxwasm2go/p90.Fn7805
func Fn7805(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p78.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p102.Fn8022
func Fn8022(m *base.Module, l0 int32) int32
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p99.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8378 github.com/goccy/linuxwasm2go/p92.Fn8378
func Fn8378(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8381 github.com/goccy/linuxwasm2go/p96.Fn8381
func Fn8381(m *base.Module, l0 int64)
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8808 github.com/goccy/linuxwasm2go/p74.Fn8808
func Fn8808(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p70.Fn8838
func Fn8838(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8839 github.com/goccy/linuxwasm2go/p96.Fn8839
func Fn8839(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8951 github.com/goccy/linuxwasm2go/p49.Fn8951
func Fn8951(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn9050 github.com/goccy/linuxwasm2go/p87.Fn9050
func Fn9050(m *base.Module, l0 int64)
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9078 github.com/goccy/linuxwasm2go/p73.Fn9078
func Fn9078(m *base.Module, l0 int64) int64
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p101.Fn9572
func Fn9572(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10267 github.com/goccy/linuxwasm2go/p64.Fn10267
func Fn10267(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10426 github.com/goccy/linuxwasm2go/p101.Fn10426
func Fn10426(m *base.Module, l0 int64) int64
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10501 github.com/goccy/linuxwasm2go/p86.Fn10501
func Fn10501(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p93.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10607 github.com/goccy/linuxwasm2go/p49.Fn10607
func Fn10607(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p15.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10704 github.com/goccy/linuxwasm2go/p73.Fn10704
func Fn10704(m *base.Module, l0 int64) int32
//go:linkname Fn10749 github.com/goccy/linuxwasm2go/p99.Fn10749
func Fn10749(m *base.Module, l0 int64) int64
//go:linkname Fn10786 github.com/goccy/linuxwasm2go/p62.Fn10786
func Fn10786(m *base.Module, l0 int64)
//go:linkname Fn10790 github.com/goccy/linuxwasm2go/p43.Fn10790
func Fn10790(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p91.Fn10824
func Fn10824(m *base.Module, l0 int64)
//go:linkname Fn10840 github.com/goccy/linuxwasm2go/p83.Fn10840
func Fn10840(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p99.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p73.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10862 github.com/goccy/linuxwasm2go/p33.Fn10862
func Fn10862(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10869 github.com/goccy/linuxwasm2go/p54.Fn10869
func Fn10869(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10927 github.com/goccy/linuxwasm2go/p67.Fn10927
func Fn10927(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10931 github.com/goccy/linuxwasm2go/p101.Fn10931
func Fn10931(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10976 github.com/goccy/linuxwasm2go/p105.Fn10976
func Fn10976(m *base.Module) int32
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p62.Fn11500
func Fn11500(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11502 github.com/goccy/linuxwasm2go/p86.Fn11502
func Fn11502(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11505 github.com/goccy/linuxwasm2go/p42.Fn11505
func Fn11505(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn11511 github.com/goccy/linuxwasm2go/p57.Fn11511
func Fn11511(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11602 github.com/goccy/linuxwasm2go/p44.Fn11602
func Fn11602(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11631 github.com/goccy/linuxwasm2go/p99.Fn11631
func Fn11631(m *base.Module, l0 int64)
//go:linkname Fn11632 github.com/goccy/linuxwasm2go/p92.Fn11632
func Fn11632(m *base.Module, l0 int64)
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p79.Fn11634
func Fn11634(m *base.Module, l0 int64) int32
//go:linkname Fn11673 github.com/goccy/linuxwasm2go/p101.Fn11673
func Fn11673(m *base.Module, l0 int64)
//go:linkname Fn11725 github.com/goccy/linuxwasm2go/p45.Fn11725
func Fn11725(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11788 github.com/goccy/linuxwasm2go/p92.Fn11788
func Fn11788(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11805 github.com/goccy/linuxwasm2go/p97.Fn11805
func Fn11805(m *base.Module, l0 int64)
//go:linkname Fn11806 github.com/goccy/linuxwasm2go/p90.Fn11806
func Fn11806(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn11905 github.com/goccy/linuxwasm2go/p69.Fn11905
func Fn11905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p41.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12228 github.com/goccy/linuxwasm2go/p56.Fn12228
func Fn12228(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64)
//go:linkname Fn12274 github.com/goccy/linuxwasm2go/p50.Fn12274
func Fn12274(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p54.Fn12300
func Fn12300(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12309 github.com/goccy/linuxwasm2go/p104.Fn12309
func Fn12309(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12312 github.com/goccy/linuxwasm2go/p76.Fn12312
func Fn12312(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12320 github.com/goccy/linuxwasm2go/p101.Fn12320
func Fn12320(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32) int32
//go:linkname Fn12324 github.com/goccy/linuxwasm2go/p97.Fn12324
func Fn12324(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12325 github.com/goccy/linuxwasm2go/p95.Fn12325
func Fn12325(m *base.Module, l0 int64)
//go:linkname Fn12359 github.com/goccy/linuxwasm2go/p52.Fn12359
func Fn12359(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn12462 github.com/goccy/linuxwasm2go/p85.Fn12462
func Fn12462(m *base.Module, l0 int64)
//go:linkname Fn12736 github.com/goccy/linuxwasm2go/p97.Fn12736
func Fn12736(m *base.Module, l0 int64)
//go:linkname Fn12834 github.com/goccy/linuxwasm2go/p47.Fn12834
func Fn12834(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn12868 github.com/goccy/linuxwasm2go/p68.Fn12868
func Fn12868(m *base.Module, l0 int64) int32
//go:linkname Fn12895 github.com/goccy/linuxwasm2go/p49.Fn12895
func Fn12895(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p44.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12970 github.com/goccy/linuxwasm2go/p76.Fn12970
func Fn12970(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn13003 github.com/goccy/linuxwasm2go/p71.Fn13003
func Fn13003(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13201 github.com/goccy/linuxwasm2go/p68.Fn13201
func Fn13201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13241 github.com/goccy/linuxwasm2go/p94.Fn13241
func Fn13241(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p59.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p88.Fn13249
func Fn13249(m *base.Module, l0 int64)
//go:linkname Fn13260 github.com/goccy/linuxwasm2go/p67.Fn13260
func Fn13260(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13972 github.com/goccy/linuxwasm2go/p27.Fn13972
func Fn13972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p39.Fn14051
func Fn14051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14054 github.com/goccy/linuxwasm2go/p70.Fn14054
func Fn14054(m *base.Module, l0 int64)
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p100.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14170 github.com/goccy/linuxwasm2go/p76.Fn14170
func Fn14170(m *base.Module, l0 int64) int32
//go:linkname Fn14172 github.com/goccy/linuxwasm2go/p80.Fn14172
func Fn14172(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p101.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p94.Fn14285
func Fn14285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14292 github.com/goccy/linuxwasm2go/p69.Fn14292
func Fn14292(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn14296 github.com/goccy/linuxwasm2go/p68.Fn14296
func Fn14296(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int64) int64
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p33.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p96.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p48.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14512 github.com/goccy/linuxwasm2go/p74.Fn14512
func Fn14512(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14518 github.com/goccy/linuxwasm2go/p81.Fn14518
func Fn14518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p40.Fn14519
func Fn14519(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14527 github.com/goccy/linuxwasm2go/p57.Fn14527
func Fn14527(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p74.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p64.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p59.Fn14563
func Fn14563(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14579 github.com/goccy/linuxwasm2go/p100.Fn14579
func Fn14579(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14584 github.com/goccy/linuxwasm2go/p63.Fn14584
func Fn14584(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p88.Fn14634
func Fn14634(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn15745 github.com/goccy/linuxwasm2go/p67.Fn15745
func Fn15745(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p60.Fn15804
func Fn15804(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15833 github.com/goccy/linuxwasm2go/p32.Fn15833
func Fn15833(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
