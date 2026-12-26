//go:build !(linux || darwin) || !arm64 && !amd64

package p13

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16475 github.com/goccy/linuxwasm2go/p71.Fn16475
func Fn16475(*base.Module, int64)
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16486 github.com/goccy/linuxwasm2go/p88.Fn16486
func Fn16486(*base.Module, int64, int64, int64) int32
//go:linkname Fn16487 github.com/goccy/linuxwasm2go/p95.Fn16487
func Fn16487(*base.Module, int64, int64, int32) int32
//go:linkname Fn16488 github.com/goccy/linuxwasm2go/p105.Fn16488
func Fn16488(*base.Module, int64, int64, int32) int32
//go:linkname Fn16489 github.com/goccy/linuxwasm2go/p127.Fn16489
func Fn16489(*base.Module, int64, int64, int32) int32
//go:linkname Fn16490 github.com/goccy/linuxwasm2go/p105.Fn16490
func Fn16490(*base.Module, int64, int64, int64)
//go:linkname Fn16491 github.com/goccy/linuxwasm2go/p111.Fn16491
func Fn16491(*base.Module, int64, int64, int64)
//go:linkname Fn16492 github.com/goccy/linuxwasm2go/p116.Fn16492
func Fn16492(*base.Module, int64, int64, int64)
//go:linkname Fn16493 github.com/goccy/linuxwasm2go/p131.Fn16493
func Fn16493(*base.Module, int64, int64, int64)
//go:linkname Fn16495 github.com/goccy/linuxwasm2go/p97.Fn16495
func Fn16495(*base.Module, int64, int64)
//go:linkname Fn16496 github.com/goccy/linuxwasm2go/p108.Fn16496
func Fn16496(*base.Module, int64, int64)
//go:linkname Fn16645 github.com/goccy/linuxwasm2go/p117.Fn16645
func Fn16645(*base.Module, int64, int64)
//go:linkname Fn17674 github.com/goccy/linuxwasm2go/p71.Fn17674
func Fn17674(*base.Module, int64, int64)
//go:linkname Fn17679 github.com/goccy/linuxwasm2go/p110.Fn17679
func Fn17679(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn17705 github.com/goccy/linuxwasm2go/p8.Fn17705
func Fn17705(*base.Module, int64, int64, int32)
//go:linkname Fn17771 github.com/goccy/linuxwasm2go/p93.Fn17771
func Fn17771(*base.Module, int64)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17820 github.com/goccy/linuxwasm2go/p41.Fn17820
func Fn17820(*base.Module, int64, int32)
//go:linkname Fn17840 github.com/goccy/linuxwasm2go/p66.Fn17840
func Fn17840(*base.Module, int64, int32, int32)
//go:linkname Fn17842 github.com/goccy/linuxwasm2go/p41.Fn17842
func Fn17842(*base.Module, int64, int64, int64, int64, int32, int64, int32, int64) int64
//go:linkname Fn17877 github.com/goccy/linuxwasm2go/p24.Fn17877
func Fn17877(*base.Module, int64, int64, int32, int32, int32, int32, int32)
//go:linkname Fn17911 github.com/goccy/linuxwasm2go/p35.Fn17911
func Fn17911(*base.Module, int64, int32, int32, int64, int32, int32)
//go:linkname Fn17913 github.com/goccy/linuxwasm2go/p51.Fn17913
func Fn17913(*base.Module, int64, int32, int32, int32, int32)
//go:linkname Fn17914 github.com/goccy/linuxwasm2go/p14.Fn17914
func Fn17914(*base.Module, int64, int64, int32)
//go:linkname Fn17915 github.com/goccy/linuxwasm2go/p46.Fn17915
func Fn17915(*base.Module, int64, int32, int32, int32)
//go:linkname Fn17916 github.com/goccy/linuxwasm2go/p36.Fn17916
func Fn17916(*base.Module, int64, int32, int32, int32)
//go:linkname Fn17918 github.com/goccy/linuxwasm2go/p24.Fn17918
func Fn17918(*base.Module, int64, int32, int32, int64, int64, int32)
//go:linkname Fn17919 github.com/goccy/linuxwasm2go/p90.Fn17919
func Fn17919(*base.Module, int64)
//go:linkname Fn17921 github.com/goccy/linuxwasm2go/p77.Fn17921
func Fn17921(*base.Module, int64, int32, int32)
//go:linkname Fn17956 github.com/goccy/linuxwasm2go/p69.Fn17956
func Fn17956(*base.Module, int64)
//go:linkname Fn17994 github.com/goccy/linuxwasm2go/p91.Fn17994
func Fn17994(*base.Module, int64) int32
//go:linkname Fn17995 github.com/goccy/linuxwasm2go/p82.Fn17995
func Fn17995(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17996 github.com/goccy/linuxwasm2go/p10.Fn17996
func Fn17996(*base.Module, int64, int64, int64, int32, int32, int64)
//go:linkname Fn17997 github.com/goccy/linuxwasm2go/p33.Fn17997
func Fn17997(*base.Module, int64, int32)
//go:linkname Fn17998 github.com/goccy/linuxwasm2go/p51.Fn17998
func Fn17998(*base.Module, int64, int32, int64)
//go:linkname Fn17999 github.com/goccy/linuxwasm2go/p11.Fn17999
func Fn17999(*base.Module, int64, int32)
