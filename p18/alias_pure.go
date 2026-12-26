//go:build !(linux || darwin) || !arm64 && !amd64

package p18

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn3106 github.com/goccy/linuxwasm2go/p137.Fn3106
func Fn3106(*base.Module, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p116.Fn3514
func Fn3514(*base.Module, int64) int64
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn8143 github.com/goccy/linuxwasm2go/p138.Fn8143
func Fn8143(*base.Module) int64
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p135.Fn8704
func Fn8704(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8811 github.com/goccy/linuxwasm2go/p76.Fn8811
func Fn8811(*base.Module, int64, int64, int64, int32)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn15221 github.com/goccy/linuxwasm2go/p123.Fn15221
func Fn15221(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn15223 github.com/goccy/linuxwasm2go/p123.Fn15223
func Fn15223(*base.Module, int64, int64, int32) int64
//go:linkname Fn15274 github.com/goccy/linuxwasm2go/p131.Fn15274
func Fn15274(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn15543 github.com/goccy/linuxwasm2go/p113.Fn15543
func Fn15543(*base.Module, int64, int32)
//go:linkname Fn15785 github.com/goccy/linuxwasm2go/p45.Fn15785
func Fn15785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15862 github.com/goccy/linuxwasm2go/p92.Fn15862
func Fn15862(*base.Module, int64, int64) int32
//go:linkname Fn15864 github.com/goccy/linuxwasm2go/p59.Fn15864
func Fn15864(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15866 github.com/goccy/linuxwasm2go/p77.Fn15866
func Fn15866(*base.Module, int64, int32) int32
//go:linkname Fn15867 github.com/goccy/linuxwasm2go/p97.Fn15867
func Fn15867(*base.Module, int64)
//go:linkname Fn15869 github.com/goccy/linuxwasm2go/p85.Fn15869
func Fn15869(*base.Module, int64)
//go:linkname Fn15875 github.com/goccy/linuxwasm2go/p101.Fn15875
func Fn15875(*base.Module, int64, int64, int64, int32)
//go:linkname Fn15885 github.com/goccy/linuxwasm2go/p49.Fn15885
func Fn15885(*base.Module, int64)
//go:linkname Fn15886 github.com/goccy/linuxwasm2go/p96.Fn15886
func Fn15886(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15892 github.com/goccy/linuxwasm2go/p94.Fn15892
func Fn15892(*base.Module, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p135.Fn15898
func Fn15898(*base.Module, int64, int64)
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15955 github.com/goccy/linuxwasm2go/p126.Fn15955
func Fn15955(*base.Module, int64, int64) int32
//go:linkname Fn16020 github.com/goccy/linuxwasm2go/p93.Fn16020
func Fn16020(*base.Module, int64, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17997 github.com/goccy/linuxwasm2go/p33.Fn17997
func Fn17997(*base.Module, int64, int32)
//go:linkname Fn17998 github.com/goccy/linuxwasm2go/p51.Fn17998
func Fn17998(*base.Module, int64, int32, int64)
//go:linkname Fn17999 github.com/goccy/linuxwasm2go/p11.Fn17999
func Fn17999(*base.Module, int64, int32)
