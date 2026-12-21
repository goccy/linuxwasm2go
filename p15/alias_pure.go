//go:build !arm64 && (!amd64 || !amd64.v2)

package p15

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn98 github.com/goccy/linuxwasm2go/p74.Fn98
func Fn98(m *base.Module, l0 int64)
//go:linkname Fn100 github.com/goccy/linuxwasm2go/p95.Fn100
func Fn100(m *base.Module, l0 int64) int32
//go:linkname Fn112 github.com/goccy/linuxwasm2go/p71.Fn112
func Fn112(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p74.Fn278
func Fn278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn305 github.com/goccy/linuxwasm2go/p103.Fn305
func Fn305(m *base.Module, l0 int32)
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p98.Fn496
func Fn496(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p98.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p105.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p35.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn547 github.com/goccy/linuxwasm2go/p85.Fn547
func Fn547(m *base.Module, l0 int64)
//go:linkname Fn548 github.com/goccy/linuxwasm2go/p90.Fn548
func Fn548(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn560 github.com/goccy/linuxwasm2go/p70.Fn560
func Fn560(m *base.Module, l0 int64) int64
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p64.Fn565
func Fn565(m *base.Module, l0 int64)
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p101.Fn568
func Fn568(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn629 github.com/goccy/linuxwasm2go/p31.Fn629
func Fn629(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) int64
//go:linkname Fn675 github.com/goccy/linuxwasm2go/p104.Fn675
func Fn675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn676 github.com/goccy/linuxwasm2go/p90.Fn676
func Fn676(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p97.Fn677
func Fn677(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn759 github.com/goccy/linuxwasm2go/p105.Fn759
func Fn759(m *base.Module)
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p78.Fn760
func Fn760(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p39.Fn802
func Fn802(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p104.Fn1008
func Fn1008(m *base.Module) int64
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p81.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p99.Fn1029
func Fn1029(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p23.Fn1073
func Fn1073(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p104.Fn1139
func Fn1139(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p102.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p90.Fn1393
func Fn1393(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1423 github.com/goccy/linuxwasm2go/p95.Fn1423
func Fn1423(m *base.Module) int64
//go:linkname Fn1442 github.com/goccy/linuxwasm2go/p104.Fn1442
func Fn1442(m *base.Module) int64
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p103.Fn1678
func Fn1678(m *base.Module)
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p83.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2016 github.com/goccy/linuxwasm2go/p69.Fn2016
func Fn2016(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p105.Fn2112
func Fn2112(m *base.Module)
//go:linkname Fn2126 github.com/goccy/linuxwasm2go/p105.Fn2126
func Fn2126(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p104.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2261 github.com/goccy/linuxwasm2go/p104.Fn2261
func Fn2261(m *base.Module, l0 int64) int64
//go:linkname Fn2262 github.com/goccy/linuxwasm2go/p102.Fn2262
func Fn2262(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2264 github.com/goccy/linuxwasm2go/p78.Fn2264
func Fn2264(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2280 github.com/goccy/linuxwasm2go/p71.Fn2280
func Fn2280(m *base.Module, l0 int64) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2333 github.com/goccy/linuxwasm2go/p105.Fn2333
func Fn2333(m *base.Module) int32
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p72.Fn2348
func Fn2348(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p105.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p28.Fn2456
func Fn2456(m *base.Module)
//go:linkname Fn2603 github.com/goccy/linuxwasm2go/p86.Fn2603
func Fn2603(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2612 github.com/goccy/linuxwasm2go/p89.Fn2612
func Fn2612(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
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
//go:linkname Fn2696 github.com/goccy/linuxwasm2go/p69.Fn2696
func Fn2696(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2698 github.com/goccy/linuxwasm2go/p79.Fn2698
func Fn2698(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p68.Fn2707
func Fn2707(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2870 github.com/goccy/linuxwasm2go/p79.Fn2870
func Fn2870(m *base.Module, l0 int64)
//go:linkname Fn2881 github.com/goccy/linuxwasm2go/p42.Fn2881
func Fn2881(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64) int32
//go:linkname Fn2964 github.com/goccy/linuxwasm2go/p73.Fn2964
func Fn2964(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3126 github.com/goccy/linuxwasm2go/p61.Fn3126
func Fn3126(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p98.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p100.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p104.Fn3178
func Fn3178(m *base.Module, l0 int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p85.Fn3186
func Fn3186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p89.Fn3203
func Fn3203(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p88.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3238 github.com/goccy/linuxwasm2go/p68.Fn3238
func Fn3238(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p71.Fn3247
func Fn3247(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3375 github.com/goccy/linuxwasm2go/p103.Fn3375
func Fn3375(m *base.Module, l0 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3453 github.com/goccy/linuxwasm2go/p104.Fn3453
func Fn3453(m *base.Module, l0 int32) int32
//go:linkname Fn3455 github.com/goccy/linuxwasm2go/p100.Fn3455
func Fn3455(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3504 github.com/goccy/linuxwasm2go/p91.Fn3504
func Fn3504(m *base.Module, l0 int64) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p76.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3522 github.com/goccy/linuxwasm2go/p50.Fn3522
func Fn3522(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3537 github.com/goccy/linuxwasm2go/p9.Fn3537
func Fn3537(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3553 github.com/goccy/linuxwasm2go/p49.Fn3553
func Fn3553(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3825 github.com/goccy/linuxwasm2go/p97.Fn3825
func Fn3825(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p105.Fn3829
func Fn3829(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p69.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3834 github.com/goccy/linuxwasm2go/p104.Fn3834
func Fn3834(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3854 github.com/goccy/linuxwasm2go/p103.Fn3854
func Fn3854(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3855 github.com/goccy/linuxwasm2go/p101.Fn3855
func Fn3855(m *base.Module, l0 int64)
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4513 github.com/goccy/linuxwasm2go/p101.Fn4513
func Fn4513(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4518 github.com/goccy/linuxwasm2go/p96.Fn4518
func Fn4518(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p104.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p101.Fn4681
func Fn4681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p76.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p101.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p103.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p97.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4719 github.com/goccy/linuxwasm2go/p95.Fn4719
func Fn4719(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p105.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p102.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4764 github.com/goccy/linuxwasm2go/p103.Fn4764
func Fn4764(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6733 github.com/goccy/linuxwasm2go/p98.Fn6733
func Fn6733(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn6735 github.com/goccy/linuxwasm2go/p103.Fn6735
func Fn6735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6737 github.com/goccy/linuxwasm2go/p103.Fn6737
func Fn6737(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6903 github.com/goccy/linuxwasm2go/p104.Fn6903
func Fn6903(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7264 github.com/goccy/linuxwasm2go/p69.Fn7264
func Fn7264(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn7266 github.com/goccy/linuxwasm2go/p101.Fn7266
func Fn7266(m *base.Module, l0 int64) int32
//go:linkname Fn7276 github.com/goccy/linuxwasm2go/p59.Fn7276
func Fn7276(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7293 github.com/goccy/linuxwasm2go/p56.Fn7293
func Fn7293(m *base.Module, l0 int64) int32
//go:linkname Fn7354 github.com/goccy/linuxwasm2go/p55.Fn7354
func Fn7354(m *base.Module, l0 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7500 github.com/goccy/linuxwasm2go/p95.Fn7500
func Fn7500(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p49.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p101.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p104.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p14.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p93.Fn8664
func Fn8664(m *base.Module, l0 int64) int32
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p105.Fn8693
func Fn8693(m *base.Module, l0 int64)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p58.Fn8744
func Fn8744(m *base.Module, l0 int64) int32
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p94.Fn8747
func Fn8747(m *base.Module, l0 int64)
//go:linkname Fn8751 github.com/goccy/linuxwasm2go/p90.Fn8751
func Fn8751(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8795 github.com/goccy/linuxwasm2go/p54.Fn8795
func Fn8795(m *base.Module, l0 int64) int32
//go:linkname Fn9269 github.com/goccy/linuxwasm2go/p88.Fn9269
func Fn9269(m *base.Module, l0 int64)
//go:linkname Fn9326 github.com/goccy/linuxwasm2go/p78.Fn9326
func Fn9326(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn9332 github.com/goccy/linuxwasm2go/p84.Fn9332
func Fn9332(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9356 github.com/goccy/linuxwasm2go/p92.Fn9356
func Fn9356(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9357 github.com/goccy/linuxwasm2go/p96.Fn9357
func Fn9357(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10130 github.com/goccy/linuxwasm2go/p56.Fn10130
func Fn10130(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10132 github.com/goccy/linuxwasm2go/p91.Fn10132
func Fn10132(m *base.Module, l0 int64) int64
//go:linkname Fn10134 github.com/goccy/linuxwasm2go/p91.Fn10134
func Fn10134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10135 github.com/goccy/linuxwasm2go/p79.Fn10135
func Fn10135(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10136 github.com/goccy/linuxwasm2go/p71.Fn10136
func Fn10136(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10470 github.com/goccy/linuxwasm2go/p103.Fn10470
func Fn10470(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p71.Fn10509
func Fn10509(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10620 github.com/goccy/linuxwasm2go/p97.Fn10620
func Fn10620(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10666 github.com/goccy/linuxwasm2go/p104.Fn10666
func Fn10666(m *base.Module, l0 int64) int32
//go:linkname Fn10772 github.com/goccy/linuxwasm2go/p104.Fn10772
func Fn10772(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10773 github.com/goccy/linuxwasm2go/p103.Fn10773
func Fn10773(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10774 github.com/goccy/linuxwasm2go/p89.Fn10774
func Fn10774(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10787 github.com/goccy/linuxwasm2go/p48.Fn10787
func Fn10787(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p99.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p41.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12355 github.com/goccy/linuxwasm2go/p66.Fn12355
func Fn12355(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12385 github.com/goccy/linuxwasm2go/p73.Fn12385
func Fn12385(m *base.Module, l0 int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p90.Fn12432
func Fn12432(m *base.Module, l0 int64)
//go:linkname Fn12581 github.com/goccy/linuxwasm2go/p103.Fn12581
func Fn12581(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p100.Fn14438
func Fn14438(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p93.Fn14442
func Fn14442(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14459 github.com/goccy/linuxwasm2go/p104.Fn14459
func Fn14459(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p98.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p96.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14463 github.com/goccy/linuxwasm2go/p99.Fn14463
func Fn14463(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p44.Fn14464
func Fn14464(m *base.Module, l0 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p82.Fn14469
func Fn14469(m *base.Module, l0 int64)
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p104.Fn14475
func Fn14475(m *base.Module, l0 int64)
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p48.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14484 github.com/goccy/linuxwasm2go/p105.Fn14484
func Fn14484(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14609 github.com/goccy/linuxwasm2go/p103.Fn14609
func Fn14609(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
