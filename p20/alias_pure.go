//go:build !(linux || darwin) || !arm64 && !amd64

package p20

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn17734 github.com/goccy/linuxwasm2go/p47.Fn17734
func Fn17734(*base.Module, int64, int64, int64, int64, int64, int32, int64)
//go:linkname Fn17735 github.com/goccy/linuxwasm2go/p52.Fn17735
func Fn17735(*base.Module, int64, int64, int64, int64, int64, int32, int64)
//go:linkname Fn18032 github.com/goccy/linuxwasm2go/p82.Fn18032
func Fn18032(*base.Module, int64, int64, int64)
//go:linkname Fn18064 github.com/goccy/linuxwasm2go/p86.Fn18064
func Fn18064(*base.Module, int64, int64)
//go:linkname Fn18066 github.com/goccy/linuxwasm2go/p110.Fn18066
func Fn18066(*base.Module, int64, int32)
//go:linkname Fn18082 github.com/goccy/linuxwasm2go/p56.Fn18082
func Fn18082(*base.Module, int64, int32, int32)
//go:linkname Fn18083 github.com/goccy/linuxwasm2go/p98.Fn18083
func Fn18083(*base.Module, int64, int32, int32)
//go:linkname Fn18086 github.com/goccy/linuxwasm2go/p45.Fn18086
func Fn18086(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn18088 github.com/goccy/linuxwasm2go/p76.Fn18088
func Fn18088(*base.Module, int64, int64, int64)
//go:linkname Fn18089 github.com/goccy/linuxwasm2go/p51.Fn18089
func Fn18089(*base.Module, int64, int32, int32, int32, int32, int32)
//go:linkname Fn18090 github.com/goccy/linuxwasm2go/p68.Fn18090
func Fn18090(*base.Module, int64, int32)
//go:linkname Fn18091 github.com/goccy/linuxwasm2go/p65.Fn18091
func Fn18091(*base.Module, int64, int32, int32, int32)
