//go:build !(linux || darwin) || !arm64 && !amd64

package p2

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn16475 github.com/goccy/linuxwasm2go/p71.Fn16475
func Fn16475(*base.Module, int64)
//go:linkname Fn16477 github.com/goccy/linuxwasm2go/p27.Fn16477
func Fn16477(*base.Module, int64, int64, int32)
//go:linkname Fn16478 github.com/goccy/linuxwasm2go/p1.Fn16478
func Fn16478(*base.Module, int64, int64, int64, int64)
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
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn16497 github.com/goccy/linuxwasm2go/p95.Fn16497
func Fn16497(*base.Module, int64)
//go:linkname Fn16498 github.com/goccy/linuxwasm2go/p117.Fn16498
func Fn16498(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16500 github.com/goccy/linuxwasm2go/p117.Fn16500
func Fn16500(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn16503 github.com/goccy/linuxwasm2go/p120.Fn16503
func Fn16503(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn16506 github.com/goccy/linuxwasm2go/p123.Fn16506
func Fn16506(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn16514 github.com/goccy/linuxwasm2go/p9.Fn16514
func Fn16514(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn16530 github.com/goccy/linuxwasm2go/p88.Fn16530
func Fn16530(*base.Module, int64, int64, int64) int64
//go:linkname Fn16531 github.com/goccy/linuxwasm2go/p89.Fn16531
func Fn16531(*base.Module, int64, int64, int64) int64
//go:linkname Fn16532 github.com/goccy/linuxwasm2go/p93.Fn16532
func Fn16532(*base.Module, int64, int32, int32) int32
//go:linkname Fn16533 github.com/goccy/linuxwasm2go/p93.Fn16533
func Fn16533(*base.Module, int64, int32, int32) int32
//go:linkname Fn16534 github.com/goccy/linuxwasm2go/p95.Fn16534
func Fn16534(*base.Module, int64, int32, int32) int32
//go:linkname Fn16535 github.com/goccy/linuxwasm2go/p95.Fn16535
func Fn16535(*base.Module, int64, int32, int32) int32
//go:linkname Fn16536 github.com/goccy/linuxwasm2go/p85.Fn16536
func Fn16536(*base.Module, int64, int64, int64) int64
//go:linkname Fn16537 github.com/goccy/linuxwasm2go/p86.Fn16537
func Fn16537(*base.Module, int64, int64, int64) int64
//go:linkname Fn16545 github.com/goccy/linuxwasm2go/p93.Fn16545
func Fn16545(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn16546 github.com/goccy/linuxwasm2go/p101.Fn16546
func Fn16546(*base.Module, int64, int64, int64, int64)
//go:linkname Fn16628 github.com/goccy/linuxwasm2go/p92.Fn16628
func Fn16628(*base.Module, int64, int64, int32, int64, int64, int32)
//go:linkname Fn16645 github.com/goccy/linuxwasm2go/p117.Fn16645
func Fn16645(*base.Module, int64, int64)
//go:linkname Fn17673 github.com/goccy/linuxwasm2go/p93.Fn17673
func Fn17673(*base.Module, int64)
//go:linkname Fn17677 github.com/goccy/linuxwasm2go/p96.Fn17677
func Fn17677(*base.Module, int64, int64)
//go:linkname Fn17678 github.com/goccy/linuxwasm2go/p21.Fn17678
func Fn17678(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17679 github.com/goccy/linuxwasm2go/p110.Fn17679
func Fn17679(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn17680 github.com/goccy/linuxwasm2go/p133.Fn17680
func Fn17680(*base.Module, int64, int64, int64) int64
//go:linkname Fn17681 github.com/goccy/linuxwasm2go/p115.Fn17681
func Fn17681(*base.Module, int64, int32, int64, int32)
//go:linkname Fn17682 github.com/goccy/linuxwasm2go/p119.Fn17682
func Fn17682(*base.Module, int64, int32, int64, int32)
//go:linkname Fn17683 github.com/goccy/linuxwasm2go/p48.Fn17683
func Fn17683(*base.Module, int64, int64, int64)
//go:linkname Fn17684 github.com/goccy/linuxwasm2go/p93.Fn17684
func Fn17684(*base.Module, int64, int64, int64, int64, int64, int64, int64)
//go:linkname Fn17685 github.com/goccy/linuxwasm2go/p61.Fn17685
func Fn17685(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17686 github.com/goccy/linuxwasm2go/p45.Fn17686
func Fn17686(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn17687 github.com/goccy/linuxwasm2go/p16.Fn17687
func Fn17687(*base.Module, int64, int64, int64) int32
//go:linkname Fn17688 github.com/goccy/linuxwasm2go/p40.Fn17688
func Fn17688(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn17689 github.com/goccy/linuxwasm2go/p100.Fn17689
func Fn17689(*base.Module, int64, int64, int64)
//go:linkname Fn17690 github.com/goccy/linuxwasm2go/p39.Fn17690
func Fn17690(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17691 github.com/goccy/linuxwasm2go/p65.Fn17691
func Fn17691(*base.Module, int64, int64)
//go:linkname Fn17692 github.com/goccy/linuxwasm2go/p8.Fn17692
func Fn17692(*base.Module, int64, int64)
//go:linkname Fn17694 github.com/goccy/linuxwasm2go/p79.Fn17694
func Fn17694(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn17771 github.com/goccy/linuxwasm2go/p93.Fn17771
func Fn17771(*base.Module, int64)
//go:linkname Fn17773 github.com/goccy/linuxwasm2go/p11.Fn17773
func Fn17773(*base.Module, int64, int64, int64, int32, int32, int64)
