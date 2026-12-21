//go:build !arm64 && (!amd64 || !amd64.v2)

package p8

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
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p101.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn215 github.com/goccy/linuxwasm2go/p104.Fn215
func Fn215(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p104.Fn217
func Fn217(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p56.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p101.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p103.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p98.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p82.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p105.Fn1112
func Fn1112(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p82.Fn1115
func Fn1115(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p104.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2417 github.com/goccy/linuxwasm2go/p75.Fn2417
func Fn2417(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2419 github.com/goccy/linuxwasm2go/p47.Fn2419
func Fn2419(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2421 github.com/goccy/linuxwasm2go/p71.Fn2421
func Fn2421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2469 github.com/goccy/linuxwasm2go/p58.Fn2469
func Fn2469(m *base.Module, l0 int64)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p70.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p61.Fn2500
func Fn2500(m *base.Module, l0 int64)
//go:linkname Fn2501 github.com/goccy/linuxwasm2go/p100.Fn2501
func Fn2501(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2502 github.com/goccy/linuxwasm2go/p99.Fn2502
func Fn2502(m *base.Module, l0 int64)
//go:linkname Fn2503 github.com/goccy/linuxwasm2go/p23.Fn2503
func Fn2503(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn2527 github.com/goccy/linuxwasm2go/p94.Fn2527
func Fn2527(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2528 github.com/goccy/linuxwasm2go/p60.Fn2528
func Fn2528(m *base.Module, l0 int64) int32
//go:linkname Fn2569 github.com/goccy/linuxwasm2go/p42.Fn2569
func Fn2569(m *base.Module, l0 int64) int64
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p91.Fn2570
func Fn2570(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32) int64
//go:linkname Fn2576 github.com/goccy/linuxwasm2go/p96.Fn2576
func Fn2576(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p100.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p78.Fn2818
func Fn2818(m *base.Module, l0 int64) int64
//go:linkname Fn2872 github.com/goccy/linuxwasm2go/p70.Fn2872
func Fn2872(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2921 github.com/goccy/linuxwasm2go/p75.Fn2921
func Fn2921(m *base.Module, l0 int64) int32
//go:linkname Fn2923 github.com/goccy/linuxwasm2go/p93.Fn2923
func Fn2923(m *base.Module, l0 int64) int32
//go:linkname Fn2925 github.com/goccy/linuxwasm2go/p63.Fn2925
func Fn2925(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p92.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7410 github.com/goccy/linuxwasm2go/p91.Fn7410
func Fn7410(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13468 github.com/goccy/linuxwasm2go/p74.Fn13468
func Fn13468(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p73.Fn13512
func Fn13512(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13961 github.com/goccy/linuxwasm2go/p89.Fn13961
func Fn13961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13964 github.com/goccy/linuxwasm2go/p78.Fn13964
func Fn13964(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p73.Fn13965
func Fn13965(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13974 github.com/goccy/linuxwasm2go/p46.Fn13974
func Fn13974(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13979 github.com/goccy/linuxwasm2go/p58.Fn13979
func Fn13979(m *base.Module, l0 int64) int32
//go:linkname Fn13994 github.com/goccy/linuxwasm2go/p59.Fn13994
func Fn13994(m *base.Module, l0 int64)
//go:linkname Fn13996 github.com/goccy/linuxwasm2go/p78.Fn13996
func Fn13996(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13997 github.com/goccy/linuxwasm2go/p100.Fn13997
func Fn13997(m *base.Module, l0 int64)
//go:linkname Fn13999 github.com/goccy/linuxwasm2go/p84.Fn13999
func Fn13999(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn14000 github.com/goccy/linuxwasm2go/p89.Fn14000
func Fn14000(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14001 github.com/goccy/linuxwasm2go/p42.Fn14001
func Fn14001(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn14006 github.com/goccy/linuxwasm2go/p64.Fn14006
func Fn14006(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14058 github.com/goccy/linuxwasm2go/p60.Fn14058
func Fn14058(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14518 github.com/goccy/linuxwasm2go/p81.Fn14518
func Fn14518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p40.Fn14519
func Fn14519(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p98.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14643 github.com/goccy/linuxwasm2go/p99.Fn14643
func Fn14643(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn15702 github.com/goccy/linuxwasm2go/p33.Fn15702
func Fn15702(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15703 github.com/goccy/linuxwasm2go/p38.Fn15703
func Fn15703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p105.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15814 github.com/goccy/linuxwasm2go/p58.Fn15814
func Fn15814(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15847 github.com/goccy/linuxwasm2go/p61.Fn15847
func Fn15847(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15849 github.com/goccy/linuxwasm2go/p81.Fn15849
func Fn15849(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15863 github.com/goccy/linuxwasm2go/p36.Fn15863
func Fn15863(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15864 github.com/goccy/linuxwasm2go/p71.Fn15864
func Fn15864(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15867 github.com/goccy/linuxwasm2go/p26.Fn15867
func Fn15867(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn15869 github.com/goccy/linuxwasm2go/p53.Fn15869
func Fn15869(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15870 github.com/goccy/linuxwasm2go/p32.Fn15870
func Fn15870(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p46.Fn15871
func Fn15871(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15872 github.com/goccy/linuxwasm2go/p43.Fn15872
func Fn15872(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
