//go:build !(linux || darwin) || !arm64 && !amd64

package p2

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn7732 github.com/goccy/linuxwasm2go/p10.Fn7732
func Fn7732(*base.Module, int64, int64, int64)
//go:linkname Fn16962 github.com/goccy/linuxwasm2go/p55.Fn16962
func Fn16962(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16966 github.com/goccy/linuxwasm2go/p42.Fn16966
func Fn16966(*base.Module, int64, int64, int32)
//go:linkname Fn16977 github.com/goccy/linuxwasm2go/p14.Fn16977
func Fn16977(*base.Module, int64, int64, int32)
//go:linkname Fn16979 github.com/goccy/linuxwasm2go/p65.Fn16979
func Fn16979(*base.Module, int64, int64, int32, int64, int64, int64)
//go:linkname Fn16980 github.com/goccy/linuxwasm2go/p13.Fn16980
func Fn16980(*base.Module, int64, int64, int32)
//go:linkname Fn17046 github.com/goccy/linuxwasm2go/p84.Fn17046
func Fn17046(*base.Module, int64, int64, int64)
//go:linkname Fn17047 github.com/goccy/linuxwasm2go/p68.Fn17047
func Fn17047(*base.Module, int64, int64, int64) int32
//go:linkname Fn17048 github.com/goccy/linuxwasm2go/p74.Fn17048
func Fn17048(*base.Module, int64, int64, int32) int32
//go:linkname Fn17049 github.com/goccy/linuxwasm2go/p83.Fn17049
func Fn17049(*base.Module, int64, int64, int32) int32
//go:linkname Fn17050 github.com/goccy/linuxwasm2go/p105.Fn17050
func Fn17050(*base.Module, int64, int64, int32) int32
//go:linkname Fn17051 github.com/goccy/linuxwasm2go/p89.Fn17051
func Fn17051(*base.Module, int64, int64, int64)
//go:linkname Fn17052 github.com/goccy/linuxwasm2go/p94.Fn17052
func Fn17052(*base.Module, int64, int64, int64)
//go:linkname Fn17053 github.com/goccy/linuxwasm2go/p109.Fn17053
func Fn17053(*base.Module, int64, int64, int64)
