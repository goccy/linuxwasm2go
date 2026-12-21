//go:build !arm64 && (!amd64 || !amd64.v2)

package p9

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
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p103.Fn237
func Fn237(m *base.Module, l0 int64) int64
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p99.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p92.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p99.Fn781
func Fn781(m *base.Module, l0 int32) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p105.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1022 github.com/goccy/linuxwasm2go/p105.Fn1022
func Fn1022(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p105.Fn1070
func Fn1070(m *base.Module, l0 int64)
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
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p96.Fn1439
func Fn1439(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2239 github.com/goccy/linuxwasm2go/p103.Fn2239
func Fn2239(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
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
//go:linkname Fn3053 github.com/goccy/linuxwasm2go/p58.Fn3053
func Fn3053(m *base.Module, l0 int64) int32
//go:linkname Fn3078 github.com/goccy/linuxwasm2go/p80.Fn3078
func Fn3078(m *base.Module, l0 int64) int32
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p85.Fn3186
func Fn3186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3307 github.com/goccy/linuxwasm2go/p100.Fn3307
func Fn3307(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3354 github.com/goccy/linuxwasm2go/p98.Fn3354
func Fn3354(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3503 github.com/goccy/linuxwasm2go/p59.Fn3503
func Fn3503(m *base.Module, l0 int64) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p76.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p66.Fn3509
func Fn3509(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p24.Fn3517
func Fn3517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p66.Fn3519
func Fn3519(m *base.Module)
//go:linkname Fn3524 github.com/goccy/linuxwasm2go/p6.Fn3524
func Fn3524(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3535 github.com/goccy/linuxwasm2go/p25.Fn3535
func Fn3535(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3539 github.com/goccy/linuxwasm2go/p56.Fn3539
func Fn3539(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3542 github.com/goccy/linuxwasm2go/p59.Fn3542
func Fn3542(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3744 github.com/goccy/linuxwasm2go/p69.Fn3744
func Fn3744(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p82.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3824 github.com/goccy/linuxwasm2go/p76.Fn3824
func Fn3824(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3830 github.com/goccy/linuxwasm2go/p66.Fn3830
func Fn3830(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p69.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3834 github.com/goccy/linuxwasm2go/p104.Fn3834
func Fn3834(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn4842 github.com/goccy/linuxwasm2go/p101.Fn4842
func Fn4842(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn4845 github.com/goccy/linuxwasm2go/p92.Fn4845
func Fn4845(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4846 github.com/goccy/linuxwasm2go/p100.Fn4846
func Fn4846(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p36.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn4849 github.com/goccy/linuxwasm2go/p97.Fn4849
func Fn4849(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4863 github.com/goccy/linuxwasm2go/p95.Fn4863
func Fn4863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5076 github.com/goccy/linuxwasm2go/p62.Fn5076
func Fn5076(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p54.Fn5081
func Fn5081(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn5091 github.com/goccy/linuxwasm2go/p36.Fn5091
func Fn5091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5092 github.com/goccy/linuxwasm2go/p54.Fn5092
func Fn5092(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn5095 github.com/goccy/linuxwasm2go/p70.Fn5095
func Fn5095(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5100 github.com/goccy/linuxwasm2go/p27.Fn5100
func Fn5100(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5109 github.com/goccy/linuxwasm2go/p57.Fn5109
func Fn5109(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn5110 github.com/goccy/linuxwasm2go/p35.Fn5110
func Fn5110(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5200 github.com/goccy/linuxwasm2go/p104.Fn5200
func Fn5200(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5216 github.com/goccy/linuxwasm2go/p98.Fn5216
func Fn5216(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6669 github.com/goccy/linuxwasm2go/p103.Fn6669
func Fn6669(m *base.Module, l0 int64) int32
//go:linkname Fn6871 github.com/goccy/linuxwasm2go/p27.Fn6871
func Fn6871(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn6873 github.com/goccy/linuxwasm2go/p10.Fn6873
func Fn6873(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6876 github.com/goccy/linuxwasm2go/p19.Fn6876
func Fn6876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7476 github.com/goccy/linuxwasm2go/p47.Fn7476
func Fn7476(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p104.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p93.Fn8664
func Fn8664(m *base.Module, l0 int64) int32
//go:linkname Fn8671 github.com/goccy/linuxwasm2go/p105.Fn8671
func Fn8671(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8680 github.com/goccy/linuxwasm2go/p103.Fn8680
func Fn8680(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8684 github.com/goccy/linuxwasm2go/p98.Fn8684
func Fn8684(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p105.Fn8693
func Fn8693(m *base.Module, l0 int64)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8770 github.com/goccy/linuxwasm2go/p14.Fn8770
func Fn8770(m *base.Module, l0 int64) int32
//go:linkname Fn8774 github.com/goccy/linuxwasm2go/p14.Fn8774
func Fn8774(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8784 github.com/goccy/linuxwasm2go/p28.Fn8784
func Fn8784(m *base.Module, l0 int64)
//go:linkname Fn9244 github.com/goccy/linuxwasm2go/p101.Fn9244
func Fn9244(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9272 github.com/goccy/linuxwasm2go/p32.Fn9272
func Fn9272(m *base.Module, l0 int64) int32
//go:linkname Fn9302 github.com/goccy/linuxwasm2go/p101.Fn9302
func Fn9302(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9305 github.com/goccy/linuxwasm2go/p62.Fn9305
func Fn9305(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn9307 github.com/goccy/linuxwasm2go/p99.Fn9307
func Fn9307(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9308 github.com/goccy/linuxwasm2go/p89.Fn9308
func Fn9308(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn9335 github.com/goccy/linuxwasm2go/p102.Fn9335
func Fn9335(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9342 github.com/goccy/linuxwasm2go/p73.Fn9342
func Fn9342(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9345 github.com/goccy/linuxwasm2go/p49.Fn9345
func Fn9345(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9348 github.com/goccy/linuxwasm2go/p37.Fn9348
func Fn9348(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p96.Fn9353
func Fn9353(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9355 github.com/goccy/linuxwasm2go/p81.Fn9355
func Fn9355(m *base.Module, l0 int64) int32
//go:linkname Fn9459 github.com/goccy/linuxwasm2go/p53.Fn9459
func Fn9459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9462 github.com/goccy/linuxwasm2go/p75.Fn9462
func Fn9462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9465 github.com/goccy/linuxwasm2go/p57.Fn9465
func Fn9465(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p61.Fn9471
func Fn9471(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14643 github.com/goccy/linuxwasm2go/p99.Fn14643
func Fn14643(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14644 github.com/goccy/linuxwasm2go/p97.Fn14644
func Fn14644(m *base.Module, l0 int64, l1 int64, l2 int64) int64
