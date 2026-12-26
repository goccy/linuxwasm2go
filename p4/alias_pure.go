//go:build !(linux || darwin) || !arm64 && !amd64

package p4

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn16480 github.com/goccy/linuxwasm2go/p47.Fn16480
func Fn16480(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn16483 github.com/goccy/linuxwasm2go/p49.Fn16483
func Fn16483(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn16484 github.com/goccy/linuxwasm2go/p114.Fn16484
func Fn16484(*base.Module, int64, int64, int64, int64)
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
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn16499 github.com/goccy/linuxwasm2go/p134.Fn16499
func Fn16499(*base.Module, int64, int64) int32
//go:linkname Fn16500 github.com/goccy/linuxwasm2go/p117.Fn16500
func Fn16500(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn16501 github.com/goccy/linuxwasm2go/p77.Fn16501
func Fn16501(*base.Module, int64, int64, int64) int64
//go:linkname Fn16512 github.com/goccy/linuxwasm2go/p32.Fn16512
func Fn16512(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn16514 github.com/goccy/linuxwasm2go/p9.Fn16514
func Fn16514(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn16516 github.com/goccy/linuxwasm2go/p95.Fn16516
func Fn16516(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn16522 github.com/goccy/linuxwasm2go/p42.Fn16522
func Fn16522(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn16525 github.com/goccy/linuxwasm2go/p92.Fn16525
func Fn16525(*base.Module, int32, int32, int64, int32, int64) int64
//go:linkname Fn16526 github.com/goccy/linuxwasm2go/p92.Fn16526
func Fn16526(*base.Module, int32, int32, int64, int32, int64) int32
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
//go:linkname Fn16538 github.com/goccy/linuxwasm2go/p87.Fn16538
func Fn16538(*base.Module, int64, int64, int64, int64)
//go:linkname Fn16539 github.com/goccy/linuxwasm2go/p88.Fn16539
func Fn16539(*base.Module, int64, int64, int64, int64)
//go:linkname Fn16545 github.com/goccy/linuxwasm2go/p93.Fn16545
func Fn16545(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn16546 github.com/goccy/linuxwasm2go/p101.Fn16546
func Fn16546(*base.Module, int64, int64, int64, int64)
//go:linkname Fn16551 github.com/goccy/linuxwasm2go/p75.Fn16551
func Fn16551(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16552 github.com/goccy/linuxwasm2go/p100.Fn16552
func Fn16552(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn16553 github.com/goccy/linuxwasm2go/p51.Fn16553
func Fn16553(*base.Module, int64, int64, int64, int32, int32, int32, int32)
//go:linkname Fn16554 github.com/goccy/linuxwasm2go/p89.Fn16554
func Fn16554(*base.Module, int64, int64, int64, int32, int64, int64)
//go:linkname Fn16555 github.com/goccy/linuxwasm2go/p63.Fn16555
func Fn16555(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn16556 github.com/goccy/linuxwasm2go/p118.Fn16556
func Fn16556(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16557 github.com/goccy/linuxwasm2go/p116.Fn16557
func Fn16557(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn16558 github.com/goccy/linuxwasm2go/p112.Fn16558
func Fn16558(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn16559 github.com/goccy/linuxwasm2go/p109.Fn16559
func Fn16559(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn16567 github.com/goccy/linuxwasm2go/p86.Fn16567
func Fn16567(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16568 github.com/goccy/linuxwasm2go/p94.Fn16568
func Fn16568(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16579 github.com/goccy/linuxwasm2go/p94.Fn16579
func Fn16579(*base.Module, int64, int32, int64) int64
//go:linkname Fn16580 github.com/goccy/linuxwasm2go/p98.Fn16580
func Fn16580(*base.Module, int32, int32, int64) int32
