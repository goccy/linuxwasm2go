//go:build !(linux || darwin) || !arm64 && !amd64

package p8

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
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p133.Fn3176
func Fn3176(*base.Module, int64, int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn5441 github.com/goccy/linuxwasm2go/p101.Fn5441
func Fn5441(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8257 github.com/goccy/linuxwasm2go/p94.Fn8257
func Fn8257(*base.Module, int64, int32)
//go:linkname Fn8258 github.com/goccy/linuxwasm2go/p89.Fn8258
func Fn8258(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8260 github.com/goccy/linuxwasm2go/p97.Fn8260
func Fn8260(*base.Module, int64, int64) int64
//go:linkname Fn8261 github.com/goccy/linuxwasm2go/p95.Fn8261
func Fn8261(*base.Module, int64, int32, int32)
//go:linkname Fn8267 github.com/goccy/linuxwasm2go/p96.Fn8267
func Fn8267(*base.Module, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8697 github.com/goccy/linuxwasm2go/p58.Fn8697
func Fn8697(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8717 github.com/goccy/linuxwasm2go/p91.Fn8717
func Fn8717(*base.Module, int64, int64, int64, int64, int32, int32, int32) int64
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
//go:linkname Fn17708 github.com/goccy/linuxwasm2go/p60.Fn17708
func Fn17708(*base.Module, int64, int64, int32)
//go:linkname Fn17719 github.com/goccy/linuxwasm2go/p21.Fn17719
func Fn17719(*base.Module, int64, int64, int32)
//go:linkname Fn17720 github.com/goccy/linuxwasm2go/p84.Fn17720
func Fn17720(*base.Module, int64, int64, int32, int64, int64, int64)
//go:linkname Fn17721 github.com/goccy/linuxwasm2go/p26.Fn17721
func Fn17721(*base.Module, int64, int64, int32)
