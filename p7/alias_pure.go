//go:build !arm64 && (!amd64 || !amd64.v2)

package p7

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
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
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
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
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p30.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p96.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p104.Fn1139
func Fn1139(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1311 github.com/goccy/linuxwasm2go/p85.Fn1311
func Fn1311(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p105.Fn1322
func Fn1322(m *base.Module, l0 int64) int64
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p56.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p56.Fn2148
func Fn2148(m *base.Module, l0 int64)
//go:linkname Fn2174 github.com/goccy/linuxwasm2go/p88.Fn2174
func Fn2174(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p100.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3050 github.com/goccy/linuxwasm2go/p105.Fn3050
func Fn3050(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p94.Fn3185
func Fn3185(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3727 github.com/goccy/linuxwasm2go/p93.Fn3727
func Fn3727(m *base.Module, l0 int32)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6916 github.com/goccy/linuxwasm2go/p93.Fn6916
func Fn6916(m *base.Module, l0 int32)
//go:linkname Fn7373 github.com/goccy/linuxwasm2go/p48.Fn7373
func Fn7373(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p101.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn8220 github.com/goccy/linuxwasm2go/p61.Fn8220
func Fn8220(m *base.Module, l0 int64) int64
//go:linkname Fn8227 github.com/goccy/linuxwasm2go/p104.Fn8227
func Fn8227(m *base.Module, l0 int64)
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8440 github.com/goccy/linuxwasm2go/p104.Fn8440
func Fn8440(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8441 github.com/goccy/linuxwasm2go/p104.Fn8441
func Fn8441(m *base.Module, l0 int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p65.Fn8448
func Fn8448(m *base.Module, l0 int64)
//go:linkname Fn8559 github.com/goccy/linuxwasm2go/p75.Fn8559
func Fn8559(m *base.Module, l0 int64) int32
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p49.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9094 github.com/goccy/linuxwasm2go/p99.Fn9094
func Fn9094(m *base.Module, l0 int64)
//go:linkname Fn10668 github.com/goccy/linuxwasm2go/p102.Fn10668
func Fn10668(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10694 github.com/goccy/linuxwasm2go/p29.Fn10694
func Fn10694(m *base.Module, l0 int64) int32
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10983 github.com/goccy/linuxwasm2go/p72.Fn10983
func Fn10983(m *base.Module, l0 int64)
//go:linkname Fn11201 github.com/goccy/linuxwasm2go/p30.Fn11201
func Fn11201(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11382 github.com/goccy/linuxwasm2go/p104.Fn11382
func Fn11382(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11586 github.com/goccy/linuxwasm2go/p86.Fn11586
func Fn11586(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11589 github.com/goccy/linuxwasm2go/p104.Fn11589
func Fn11589(m *base.Module, l0 int64) int32
//go:linkname Fn11591 github.com/goccy/linuxwasm2go/p54.Fn11591
func Fn11591(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p103.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p98.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14632 github.com/goccy/linuxwasm2go/p65.Fn14632
func Fn14632(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14637 github.com/goccy/linuxwasm2go/p86.Fn14637
func Fn14637(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn15791 github.com/goccy/linuxwasm2go/p18.Fn15791
func Fn15791(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15793 github.com/goccy/linuxwasm2go/p29.Fn15793
func Fn15793(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15794 github.com/goccy/linuxwasm2go/p6.Fn15794
func Fn15794(m *base.Module, l0 int64, l1 int32)
