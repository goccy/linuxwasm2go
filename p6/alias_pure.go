//go:build !arm64 && (!amd64 || !amd64.v2)

package p6

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn1111 github.com/goccy/linuxwasm2go/p104.Fn1111
func Fn1111(m *base.Module, l0 int64)
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p105.Fn1112
func Fn1112(m *base.Module, l0 int64)
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p104.Fn1114
func Fn1114(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p82.Fn1115
func Fn1115(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p66.Fn3509
func Fn3509(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p24.Fn3517
func Fn3517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7532 github.com/goccy/linuxwasm2go/p32.Fn7532
func Fn7532(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7533 github.com/goccy/linuxwasm2go/p37.Fn7533
func Fn7533(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7536 github.com/goccy/linuxwasm2go/p12.Fn7536
func Fn7536(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn7537 github.com/goccy/linuxwasm2go/p16.Fn7537
func Fn7537(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn7552 github.com/goccy/linuxwasm2go/p62.Fn7552
func Fn7552(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn7555 github.com/goccy/linuxwasm2go/p64.Fn7555
func Fn7555(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn7556 github.com/goccy/linuxwasm2go/p59.Fn7556
func Fn7556(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) int64
//go:linkname Fn7560 github.com/goccy/linuxwasm2go/p65.Fn7560
func Fn7560(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn13439 github.com/goccy/linuxwasm2go/p103.Fn13439
func Fn13439(m *base.Module, l0 int64)
//go:linkname Fn13440 github.com/goccy/linuxwasm2go/p104.Fn13440
func Fn13440(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13706 github.com/goccy/linuxwasm2go/p66.Fn13706
func Fn13706(m *base.Module, l0 int64) int32
//go:linkname Fn13930 github.com/goccy/linuxwasm2go/p85.Fn13930
func Fn13930(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p100.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14096 github.com/goccy/linuxwasm2go/p94.Fn14096
func Fn14096(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p68.Fn14112
func Fn14112(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p101.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14187 github.com/goccy/linuxwasm2go/p47.Fn14187
func Fn14187(m *base.Module, l0 int64) int32
//go:linkname Fn14191 github.com/goccy/linuxwasm2go/p69.Fn14191
func Fn14191(m *base.Module, l0 int64) int32
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn15920 github.com/goccy/linuxwasm2go/p58.Fn15920
func Fn15920(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p49.Fn15921
func Fn15921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15924 github.com/goccy/linuxwasm2go/p39.Fn15924
func Fn15924(m *base.Module, l0 int64, l1 int32, l2 int32)
