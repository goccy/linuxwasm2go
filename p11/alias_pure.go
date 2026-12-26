//go:build !(linux || darwin) || !arm64 && !amd64

package p11

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn16645 github.com/goccy/linuxwasm2go/p117.Fn16645
func Fn16645(*base.Module, int64, int64)
//go:linkname Fn17775 github.com/goccy/linuxwasm2go/p28.Fn17775
func Fn17775(*base.Module, int64, int64)
//go:linkname Fn17776 github.com/goccy/linuxwasm2go/p91.Fn17776
func Fn17776(*base.Module, int64, int64, int64)
//go:linkname Fn17779 github.com/goccy/linuxwasm2go/p48.Fn17779
func Fn17779(*base.Module, int64, int64)
//go:linkname Fn17780 github.com/goccy/linuxwasm2go/p61.Fn17780
func Fn17780(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17781 github.com/goccy/linuxwasm2go/p3.Fn17781
func Fn17781(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17783 github.com/goccy/linuxwasm2go/p39.Fn17783
func Fn17783(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17785 github.com/goccy/linuxwasm2go/p58.Fn17785
func Fn17785(*base.Module, int64, int64, int32, int64)
//go:linkname Fn17786 github.com/goccy/linuxwasm2go/p25.Fn17786
func Fn17786(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn17787 github.com/goccy/linuxwasm2go/p97.Fn17787
func Fn17787(*base.Module, int64, int64)
//go:linkname Fn17790 github.com/goccy/linuxwasm2go/p19.Fn17790
func Fn17790(*base.Module, int64, int64, int32)
//go:linkname Fn17792 github.com/goccy/linuxwasm2go/p42.Fn17792
func Fn17792(*base.Module, int64)
//go:linkname Fn17793 github.com/goccy/linuxwasm2go/p80.Fn17793
func Fn17793(*base.Module, int64, int64, int32)
//go:linkname Fn18141 github.com/goccy/linuxwasm2go/p83.Fn18141
func Fn18141(*base.Module, int64, int32, int32)
//go:linkname Fn18142 github.com/goccy/linuxwasm2go/p72.Fn18142
func Fn18142(*base.Module, int64, int32, int32)
//go:linkname Fn18145 github.com/goccy/linuxwasm2go/p59.Fn18145
func Fn18145(*base.Module, int64, int32, int32)
