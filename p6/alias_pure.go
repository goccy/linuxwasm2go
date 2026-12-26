//go:build !(linux || darwin) || !arm64 && !amd64

package p6

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16487 github.com/goccy/linuxwasm2go/p95.Fn16487
func Fn16487(*base.Module, int64, int64, int32) int32
//go:linkname Fn16501 github.com/goccy/linuxwasm2go/p77.Fn16501
func Fn16501(*base.Module, int64, int64, int64) int64
//go:linkname Fn16583 github.com/goccy/linuxwasm2go/p27.Fn16583
func Fn16583(*base.Module, int64, int64, int32) int32
//go:linkname Fn16584 github.com/goccy/linuxwasm2go/p88.Fn16584
func Fn16584(*base.Module, int64, int64) int32
//go:linkname Fn16585 github.com/goccy/linuxwasm2go/p68.Fn16585
func Fn16585(*base.Module, int64, int64) int32
//go:linkname Fn16636 github.com/goccy/linuxwasm2go/p67.Fn16636
func Fn16636(*base.Module, int64, int64, int32) int32
//go:linkname Fn16637 github.com/goccy/linuxwasm2go/p30.Fn16637
func Fn16637(*base.Module, int64, int64, int32) int32
//go:linkname Fn16638 github.com/goccy/linuxwasm2go/p92.Fn16638
func Fn16638(*base.Module, int64, int64, int64) int32
//go:linkname Fn17806 github.com/goccy/linuxwasm2go/p103.Fn17806
func Fn17806(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17963 github.com/goccy/linuxwasm2go/p61.Fn17963
func Fn17963(*base.Module, int64, int64, int32, int32)
//go:linkname Fn17969 github.com/goccy/linuxwasm2go/p81.Fn17969
func Fn17969(*base.Module, int64, int64, int64, int32, int32, int32, int32)
