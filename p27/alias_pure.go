//go:build !(linux || darwin) || !arm64 && !amd64

package p27

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1097 github.com/goccy/linuxwasm2go/p137.Fn1097
func Fn1097(*base.Module, int64, int64) int64
//go:linkname Fn1181 github.com/goccy/linuxwasm2go/p101.Fn1181
func Fn1181(*base.Module, int64, int32)
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p52.Fn1439
func Fn1439(*base.Module, int64, int64, int32)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p133.Fn1873
func Fn1873(*base.Module, int64, int64)
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p87.Fn3505
func Fn3505(*base.Module, int64, int32, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8831 github.com/goccy/linuxwasm2go/p106.Fn8831
func Fn8831(*base.Module, int64, int64, int64) int32
//go:linkname Fn9416 github.com/goccy/linuxwasm2go/p125.Fn9416
func Fn9416(*base.Module, int64)
//go:linkname Fn9448 github.com/goccy/linuxwasm2go/p128.Fn9448
func Fn9448(*base.Module, int64)
//go:linkname Fn9551 github.com/goccy/linuxwasm2go/p112.Fn9551
func Fn9551(*base.Module, int64, int64, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9784 github.com/goccy/linuxwasm2go/p102.Fn9784
func Fn9784(*base.Module, int64, int64)
//go:linkname Fn9786 github.com/goccy/linuxwasm2go/p123.Fn9786
func Fn9786(*base.Module, int64, int32, int64) int64
//go:linkname Fn9788 github.com/goccy/linuxwasm2go/p122.Fn9788
func Fn9788(*base.Module, int64, int32) int32
//go:linkname Fn9791 github.com/goccy/linuxwasm2go/p106.Fn9791
func Fn9791(*base.Module, int64, int32)
//go:linkname Fn9835 github.com/goccy/linuxwasm2go/p89.Fn9835
func Fn9835(*base.Module, int64, int32) int32
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16480 github.com/goccy/linuxwasm2go/p47.Fn16480
func Fn16480(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn16483 github.com/goccy/linuxwasm2go/p49.Fn16483
func Fn16483(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16486 github.com/goccy/linuxwasm2go/p88.Fn16486
func Fn16486(*base.Module, int64, int64, int64) int32
//go:linkname Fn16487 github.com/goccy/linuxwasm2go/p95.Fn16487
func Fn16487(*base.Module, int64, int64, int32) int32
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn16501 github.com/goccy/linuxwasm2go/p77.Fn16501
func Fn16501(*base.Module, int64, int64, int64) int64
//go:linkname Fn16512 github.com/goccy/linuxwasm2go/p32.Fn16512
func Fn16512(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn16513 github.com/goccy/linuxwasm2go/p89.Fn16513
func Fn16513(*base.Module, int64, int64, int64, int64)
//go:linkname Fn16514 github.com/goccy/linuxwasm2go/p9.Fn16514
func Fn16514(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn16515 github.com/goccy/linuxwasm2go/p97.Fn16515
func Fn16515(*base.Module, int64, int64, int64, int64, int32, int32, int32, int32, int32)
//go:linkname Fn16516 github.com/goccy/linuxwasm2go/p95.Fn16516
func Fn16516(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn16642 github.com/goccy/linuxwasm2go/p88.Fn16642
func Fn16642(*base.Module, int64, int64, int64)
