//go:build !(linux || darwin) || !arm64 && !amd64

package p9

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn292 github.com/goccy/linuxwasm2go/p113.Fn292
func Fn292(*base.Module, int64) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1212 github.com/goccy/linuxwasm2go/p114.Fn1212
func Fn1212(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p110.Fn1366
func Fn1366(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1806 github.com/goccy/linuxwasm2go/p104.Fn1806
func Fn1806(*base.Module, int64)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn7730 github.com/goccy/linuxwasm2go/p2.Fn7730
func Fn7730(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn7732 github.com/goccy/linuxwasm2go/p10.Fn7732
func Fn7732(*base.Module, int64, int64, int64)
//go:linkname Fn7735 github.com/goccy/linuxwasm2go/p20.Fn7735
func Fn7735(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8342 github.com/goccy/linuxwasm2go/p52.Fn8342
func Fn8342(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8367 github.com/goccy/linuxwasm2go/p23.Fn8367
func Fn8367(*base.Module, int64, int64, int64, int32)
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9569 github.com/goccy/linuxwasm2go/p99.Fn9569
func Fn9569(*base.Module, int64) int32
//go:linkname Fn9576 github.com/goccy/linuxwasm2go/p114.Fn9576
func Fn9576(*base.Module, int64, int64)
//go:linkname Fn9585 github.com/goccy/linuxwasm2go/p113.Fn9585
func Fn9585(*base.Module, int64, int64, int64)
//go:linkname Fn9589 github.com/goccy/linuxwasm2go/p106.Fn9589
func Fn9589(*base.Module, int64, int64) int32
//go:linkname Fn9598 github.com/goccy/linuxwasm2go/p114.Fn9598
func Fn9598(*base.Module, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9677 github.com/goccy/linuxwasm2go/p15.Fn9677
func Fn9677(*base.Module, int64) int32
//go:linkname Fn9681 github.com/goccy/linuxwasm2go/p15.Fn9681
func Fn9681(*base.Module, int64, int32) int32
//go:linkname Fn9691 github.com/goccy/linuxwasm2go/p30.Fn9691
func Fn9691(*base.Module, int64)
//go:linkname Fn10257 github.com/goccy/linuxwasm2go/p111.Fn10257
func Fn10257(*base.Module, int64, int32) int64
//go:linkname Fn10285 github.com/goccy/linuxwasm2go/p35.Fn10285
func Fn10285(*base.Module, int64) int32
//go:linkname Fn10316 github.com/goccy/linuxwasm2go/p110.Fn10316
func Fn10316(*base.Module, int64, int32) int32
//go:linkname Fn10319 github.com/goccy/linuxwasm2go/p68.Fn10319
func Fn10319(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10321 github.com/goccy/linuxwasm2go/p108.Fn10321
func Fn10321(*base.Module, int64, int64)
//go:linkname Fn10322 github.com/goccy/linuxwasm2go/p96.Fn10322
func Fn10322(*base.Module, int64, int64, int32) int32
//go:linkname Fn10333 github.com/goccy/linuxwasm2go/p110.Fn10333
func Fn10333(*base.Module, int32, int32) int64
//go:linkname Fn10334 github.com/goccy/linuxwasm2go/p112.Fn10334
func Fn10334(*base.Module, int64)
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p105.Fn10337
func Fn10337(*base.Module, int64)
//go:linkname Fn10340 github.com/goccy/linuxwasm2go/p85.Fn10340
func Fn10340(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10349 github.com/goccy/linuxwasm2go/p111.Fn10349
func Fn10349(*base.Module, int64, int32) int64
//go:linkname Fn10356 github.com/goccy/linuxwasm2go/p80.Fn10356
func Fn10356(*base.Module, int64, int32)
//go:linkname Fn10359 github.com/goccy/linuxwasm2go/p54.Fn10359
func Fn10359(*base.Module, int64, int32, int32) int32
//go:linkname Fn10362 github.com/goccy/linuxwasm2go/p39.Fn10362
func Fn10362(*base.Module, int64, int32) int32
//go:linkname Fn10367 github.com/goccy/linuxwasm2go/p105.Fn10367
func Fn10367(*base.Module, int64, int64) int32
//go:linkname Fn10369 github.com/goccy/linuxwasm2go/p88.Fn10369
func Fn10369(*base.Module, int64) int32
//go:linkname Fn10473 github.com/goccy/linuxwasm2go/p58.Fn10473
func Fn10473(*base.Module, int64, int64) int32
//go:linkname Fn10476 github.com/goccy/linuxwasm2go/p83.Fn10476
func Fn10476(*base.Module, int64, int64)
//go:linkname Fn10479 github.com/goccy/linuxwasm2go/p62.Fn10479
func Fn10479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn10485 github.com/goccy/linuxwasm2go/p67.Fn10485
func Fn10485(*base.Module, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn16993 github.com/goccy/linuxwasm2go/p36.Fn16993
func Fn16993(*base.Module, int64, int64, int64, int64, int64, int32, int64)
//go:linkname Fn16994 github.com/goccy/linuxwasm2go/p41.Fn16994
func Fn16994(*base.Module, int64, int64, int64, int64, int64, int32, int64)
//go:linkname Fn17103 github.com/goccy/linuxwasm2go/p63.Fn17103
func Fn17103(*base.Module, int64, int64, int64)
//go:linkname Fn17137 github.com/goccy/linuxwasm2go/p66.Fn17137
func Fn17137(*base.Module, int64, int64)
//go:linkname Fn17139 github.com/goccy/linuxwasm2go/p88.Fn17139
func Fn17139(*base.Module, int64, int32)
//go:linkname Fn17153 github.com/goccy/linuxwasm2go/p39.Fn17153
func Fn17153(*base.Module, int64, int32, int32)
//go:linkname Fn17154 github.com/goccy/linuxwasm2go/p77.Fn17154
func Fn17154(*base.Module, int64, int32, int32)
//go:linkname Fn17157 github.com/goccy/linuxwasm2go/p29.Fn17157
func Fn17157(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn17159 github.com/goccy/linuxwasm2go/p57.Fn17159
func Fn17159(*base.Module, int64, int64, int64)
//go:linkname Fn17160 github.com/goccy/linuxwasm2go/p34.Fn17160
func Fn17160(*base.Module, int64, int32, int32, int32, int32, int32)
//go:linkname Fn17161 github.com/goccy/linuxwasm2go/p50.Fn17161
func Fn17161(*base.Module, int64, int32)
//go:linkname Fn17162 github.com/goccy/linuxwasm2go/p46.Fn17162
func Fn17162(*base.Module, int64, int32, int32, int32)
