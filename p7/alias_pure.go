//go:build !(linux || darwin) || !arm64 && !amd64

package p7

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn2525 github.com/goccy/linuxwasm2go/p84.Fn2525
func Fn2525(*base.Module, int64, int32) int64
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2594 github.com/goccy/linuxwasm2go/p78.Fn2594
func Fn2594(*base.Module, int64, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3895 github.com/goccy/linuxwasm2go/p102.Fn3895
func Fn3895(*base.Module, int64, int64, int32) int32
//go:linkname Fn5519 github.com/goccy/linuxwasm2go/p48.Fn5519
func Fn5519(*base.Module, int64)
//go:linkname Fn5520 github.com/goccy/linuxwasm2go/p82.Fn5520
func Fn5520(*base.Module, int64)
//go:linkname Fn5550 github.com/goccy/linuxwasm2go/p69.Fn5550
func Fn5550(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5551 github.com/goccy/linuxwasm2go/p81.Fn5551
func Fn5551(*base.Module, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8409 github.com/goccy/linuxwasm2go/p35.Fn8409
func Fn8409(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8410 github.com/goccy/linuxwasm2go/p40.Fn8410
func Fn8410(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8413 github.com/goccy/linuxwasm2go/p12.Fn8413
func Fn8413(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn8414 github.com/goccy/linuxwasm2go/p17.Fn8414
func Fn8414(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn8429 github.com/goccy/linuxwasm2go/p67.Fn8429
func Fn8429(*base.Module, int64, int64, int32, int64, int64, int32, int64)
//go:linkname Fn8432 github.com/goccy/linuxwasm2go/p69.Fn8432
func Fn8432(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn8433 github.com/goccy/linuxwasm2go/p65.Fn8433
func Fn8433(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn8437 github.com/goccy/linuxwasm2go/p71.Fn8437
func Fn8437(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11707 github.com/goccy/linuxwasm2go/p111.Fn11707
func Fn11707(*base.Module, int64, int64) int64
//go:linkname Fn11733 github.com/goccy/linuxwasm2go/p31.Fn11733
func Fn11733(*base.Module, int64) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn12039 github.com/goccy/linuxwasm2go/p79.Fn12039
func Fn12039(*base.Module, int64)
//go:linkname Fn12257 github.com/goccy/linuxwasm2go/p32.Fn12257
func Fn12257(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12451 github.com/goccy/linuxwasm2go/p113.Fn12451
func Fn12451(*base.Module, int64, int32) int32
//go:linkname Fn12663 github.com/goccy/linuxwasm2go/p93.Fn12663
func Fn12663(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12666 github.com/goccy/linuxwasm2go/p114.Fn12666
func Fn12666(*base.Module, int64) int32
//go:linkname Fn12668 github.com/goccy/linuxwasm2go/p60.Fn12668
func Fn12668(*base.Module, int64, int64) int32
//go:linkname Fn14714 github.com/goccy/linuxwasm2go/p112.Fn14714
func Fn14714(*base.Module, int64)
//go:linkname Fn14715 github.com/goccy/linuxwasm2go/p113.Fn14715
func Fn14715(*base.Module, int64, int64)
//go:linkname Fn14981 github.com/goccy/linuxwasm2go/p72.Fn14981
func Fn14981(*base.Module, int64) int32
//go:linkname Fn15207 github.com/goccy/linuxwasm2go/p90.Fn15207
func Fn15207(*base.Module, int64, int32)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15373 github.com/goccy/linuxwasm2go/p103.Fn15373
func Fn15373(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15389 github.com/goccy/linuxwasm2go/p74.Fn15389
func Fn15389(*base.Module, int64, int32, int64)
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15458 github.com/goccy/linuxwasm2go/p110.Fn15458
func Fn15458(*base.Module, int64)
//go:linkname Fn15464 github.com/goccy/linuxwasm2go/p51.Fn15464
func Fn15464(*base.Module, int64) int32
//go:linkname Fn15468 github.com/goccy/linuxwasm2go/p75.Fn15468
func Fn15468(*base.Module, int64) int32
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15919 github.com/goccy/linuxwasm2go/p70.Fn15919
func Fn15919(*base.Module, int64, int64, int32) int64
//go:linkname Fn15924 github.com/goccy/linuxwasm2go/p87.Fn15924
func Fn15924(*base.Module, int64, int32) int32
