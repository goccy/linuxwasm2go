//go:build !(linux || darwin) || !arm64 && !amd64

package p12

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn16599 github.com/goccy/linuxwasm2go/p64.Fn16599
func Fn16599(*base.Module, int64, int64, int64, int32, int32, int32, int64, int32)
//go:linkname Fn16600 github.com/goccy/linuxwasm2go/p78.Fn16600
func Fn16600(*base.Module, int64, int64, int64, int32, int32, int64, int32)
//go:linkname Fn16601 github.com/goccy/linuxwasm2go/p75.Fn16601
func Fn16601(*base.Module, int64, int64, int64, int32, int32, int64, int32)
//go:linkname Fn16604 github.com/goccy/linuxwasm2go/p28.Fn16604
func Fn16604(*base.Module, int64, int32)
//go:linkname Fn16605 github.com/goccy/linuxwasm2go/p76.Fn16605
func Fn16605(*base.Module, int64, int64, int64, int32, int64, int32)
//go:linkname Fn16607 github.com/goccy/linuxwasm2go/p89.Fn16607
func Fn16607(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn16608 github.com/goccy/linuxwasm2go/p44.Fn16608
func Fn16608(*base.Module, int64, int64, int64, int32, int64, int32)
//go:linkname Fn16609 github.com/goccy/linuxwasm2go/p62.Fn16609
func Fn16609(*base.Module, int64, int64, int64, int32, int64, int32)
//go:linkname Fn16610 github.com/goccy/linuxwasm2go/p43.Fn16610
func Fn16610(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn16611 github.com/goccy/linuxwasm2go/p76.Fn16611
func Fn16611(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17799 github.com/goccy/linuxwasm2go/p123.Fn17799
func Fn17799(*base.Module, int64, int32, int64)
//go:linkname Fn17807 github.com/goccy/linuxwasm2go/p116.Fn17807
func Fn17807(*base.Module, int64, int32)
//go:linkname Fn17809 github.com/goccy/linuxwasm2go/p82.Fn17809
func Fn17809(*base.Module, int64, int64, int64)
//go:linkname Fn17811 github.com/goccy/linuxwasm2go/p99.Fn17811
func Fn17811(*base.Module, int64, int64)
//go:linkname Fn17812 github.com/goccy/linuxwasm2go/p80.Fn17812
func Fn17812(*base.Module, int64, int32)
//go:linkname Fn17813 github.com/goccy/linuxwasm2go/p70.Fn17813
func Fn17813(*base.Module, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17842 github.com/goccy/linuxwasm2go/p41.Fn17842
func Fn17842(*base.Module, int64, int64, int64, int64, int32, int64, int32, int64) int64
//go:linkname Fn17849 github.com/goccy/linuxwasm2go/p30.Fn17849
func Fn17849(*base.Module, int64, int64, int32, int64, int32)
//go:linkname Fn17855 github.com/goccy/linuxwasm2go/p18.Fn17855
func Fn17855(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn17856 github.com/goccy/linuxwasm2go/p5.Fn17856
func Fn17856(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17858 github.com/goccy/linuxwasm2go/p16.Fn17858
func Fn17858(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17862 github.com/goccy/linuxwasm2go/p124.Fn17862
func Fn17862(*base.Module, int64, int64)
//go:linkname Fn17863 github.com/goccy/linuxwasm2go/p124.Fn17863
func Fn17863(*base.Module, int64, int32)
