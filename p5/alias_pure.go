//go:build !(linux || darwin) || !arm64 && !amd64

package p5

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17809 github.com/goccy/linuxwasm2go/p82.Fn17809
func Fn17809(*base.Module, int64, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17878 github.com/goccy/linuxwasm2go/p81.Fn17878
func Fn17878(*base.Module, int64)
//go:linkname Fn17880 github.com/goccy/linuxwasm2go/p28.Fn17880
func Fn17880(*base.Module, int64, int32, int32)
//go:linkname Fn17885 github.com/goccy/linuxwasm2go/p81.Fn17885
func Fn17885(*base.Module, int64, int32, int32)
//go:linkname Fn17886 github.com/goccy/linuxwasm2go/p115.Fn17886
func Fn17886(*base.Module, int64, int32, int32)
//go:linkname Fn17887 github.com/goccy/linuxwasm2go/p108.Fn17887
func Fn17887(*base.Module, int64, int32, int32)
//go:linkname Fn17888 github.com/goccy/linuxwasm2go/p98.Fn17888
func Fn17888(*base.Module, int64, int32, int32, int32)
//go:linkname Fn17890 github.com/goccy/linuxwasm2go/p87.Fn17890
func Fn17890(*base.Module, int64, int32, int32, int32)
//go:linkname Fn17893 github.com/goccy/linuxwasm2go/p91.Fn17893
func Fn17893(*base.Module, int64, int32, int32)
//go:linkname Fn17894 github.com/goccy/linuxwasm2go/p108.Fn17894
func Fn17894(*base.Module, int64, int64, int64)
//go:linkname Fn17895 github.com/goccy/linuxwasm2go/p112.Fn17895
func Fn17895(*base.Module, int64)
//go:linkname Fn17897 github.com/goccy/linuxwasm2go/p69.Fn17897
func Fn17897(*base.Module, int64, int32)
//go:linkname Fn17898 github.com/goccy/linuxwasm2go/p53.Fn17898
func Fn17898(*base.Module, int64, int32, int32, int32)
//go:linkname Fn17899 github.com/goccy/linuxwasm2go/p107.Fn17899
func Fn17899(*base.Module, int64, float64)
