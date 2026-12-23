//go:build !(linux || darwin) || !arm64 && !amd64

package p30

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn290 github.com/goccy/linuxwasm2go/p113.Fn290
func Fn290(*base.Module, int64)
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn318 github.com/goccy/linuxwasm2go/p114.Fn318
func Fn318(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn468 github.com/goccy/linuxwasm2go/p110.Fn468
func Fn468(*base.Module, int32, int64, int32)
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p46.Fn567
func Fn567(*base.Module, int32, int64, int64)
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn650 github.com/goccy/linuxwasm2go/p83.Fn650
func Fn650(*base.Module, int64, int32, int32) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p115.Fn855
func Fn855(*base.Module)
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p108.Fn1221
func Fn1221(*base.Module, int64, int64, int32)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p114.Fn1228
func Fn1228(*base.Module, int64) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p112.Fn1229
func Fn1229(*base.Module, int64, int64)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p110.Fn1234
func Fn1234(*base.Module, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1244 github.com/goccy/linuxwasm2go/p110.Fn1244
func Fn1244(*base.Module, int64, int32, int64) int64
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1325 github.com/goccy/linuxwasm2go/p112.Fn1325
func Fn1325(*base.Module, int64)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p109.Fn1326
func Fn1326(*base.Module, int64) int32
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p108.Fn1332
func Fn1332(*base.Module, int64, int64) int32
//go:linkname Fn1334 github.com/goccy/linuxwasm2go/p108.Fn1334
func Fn1334(*base.Module, int64, int64) int32
//go:linkname Fn1337 github.com/goccy/linuxwasm2go/p113.Fn1337
func Fn1337(*base.Module) int32
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p102.Fn1338
func Fn1338(*base.Module)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p79.Fn1353
func Fn1353(*base.Module, int64, int32, int64)
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p105.Fn1357
func Fn1357(*base.Module, int64) int32
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p96.Fn1358
func Fn1358(*base.Module, int64, int32, int32)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p110.Fn1366
func Fn1366(*base.Module, int64)
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p109.Fn1367
func Fn1367(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1369 github.com/goccy/linuxwasm2go/p114.Fn1369
func Fn1369(*base.Module, int64)
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p66.Fn1383
func Fn1383(*base.Module, int64, int64, int64) int32
//go:linkname Fn1386 github.com/goccy/linuxwasm2go/p1.Fn1386
func Fn1386(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p65.Fn1388
func Fn1388(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p113.Fn1402
func Fn1402(*base.Module, int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p86.Fn1419
func Fn1419(*base.Module, int64)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p58.Fn1421
func Fn1421(*base.Module, int32, int64, int64) int32
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p112.Fn1452
func Fn1452(*base.Module)
//go:linkname Fn1453 github.com/goccy/linuxwasm2go/p112.Fn1453
func Fn1453(*base.Module)
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p111.Fn1454
func Fn1454(*base.Module) int32
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1468 github.com/goccy/linuxwasm2go/p90.Fn1468
func Fn1468(*base.Module, int64, int64) int32
//go:linkname Fn1469 github.com/goccy/linuxwasm2go/p92.Fn1469
func Fn1469(*base.Module, int64)
//go:linkname Fn1476 github.com/goccy/linuxwasm2go/p87.Fn1476
func Fn1476(*base.Module, int64, int64) int32
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1479 github.com/goccy/linuxwasm2go/p52.Fn1479
func Fn1479(*base.Module, int64, int64, int64) int32
//go:linkname Fn1481 github.com/goccy/linuxwasm2go/p97.Fn1481
func Fn1481(*base.Module, int64) int64
//go:linkname Fn1482 github.com/goccy/linuxwasm2go/p113.Fn1482
func Fn1482(*base.Module, int64, int64, int64) int32
//go:linkname Fn1570 github.com/goccy/linuxwasm2go/p111.Fn1570
func Fn1570(*base.Module, int64) int32
//go:linkname Fn1578 github.com/goccy/linuxwasm2go/p100.Fn1578
func Fn1578(*base.Module, int64)
//go:linkname Fn1582 github.com/goccy/linuxwasm2go/p72.Fn1582
func Fn1582(*base.Module, int64, int32, int32) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1782 github.com/goccy/linuxwasm2go/p104.Fn1782
func Fn1782(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2027 github.com/goccy/linuxwasm2go/p86.Fn2027
func Fn2027(*base.Module, int64, int64) int32
//go:linkname Fn2029 github.com/goccy/linuxwasm2go/p84.Fn2029
func Fn2029(*base.Module, int64, int64, int64) int64
//go:linkname Fn2031 github.com/goccy/linuxwasm2go/p60.Fn2031
func Fn2031(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn2059 github.com/goccy/linuxwasm2go/p43.Fn2059
func Fn2059(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p109.Fn2400
func Fn2400(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2485 github.com/goccy/linuxwasm2go/p114.Fn2485
func Fn2485(*base.Module, int64)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p33.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p115.Fn2558
func Fn2558(*base.Module, int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2746 github.com/goccy/linuxwasm2go/p112.Fn2746
func Fn2746(*base.Module, int64, int64) int64
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2779 github.com/goccy/linuxwasm2go/p105.Fn2779
func Fn2779(*base.Module, int64, int32, int64)
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2946 github.com/goccy/linuxwasm2go/p82.Fn2946
func Fn2946(*base.Module, int64, int64) int32
//go:linkname Fn2950 github.com/goccy/linuxwasm2go/p105.Fn2950
func Fn2950(*base.Module, int64, int64) int64
//go:linkname Fn2952 github.com/goccy/linuxwasm2go/p92.Fn2952
func Fn2952(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2953 github.com/goccy/linuxwasm2go/p100.Fn2953
func Fn2953(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn2997 github.com/goccy/linuxwasm2go/p58.Fn2997
func Fn2997(*base.Module, int64) int32
//go:linkname Fn3000 github.com/goccy/linuxwasm2go/p99.Fn3000
func Fn3000(*base.Module, int64) int32
//go:linkname Fn3078 github.com/goccy/linuxwasm2go/p65.Fn3078
func Fn3078(*base.Module, int64) int32
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3168 github.com/goccy/linuxwasm2go/p35.Fn3168
func Fn3168(*base.Module, int64)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p111.Fn3188
func Fn3188(*base.Module, int64, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3480 github.com/goccy/linuxwasm2go/p88.Fn3480
func Fn3480(*base.Module, int64, int32, int64)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3539 github.com/goccy/linuxwasm2go/p106.Fn3539
func Fn3539(*base.Module, int64, int64, int32) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3544 github.com/goccy/linuxwasm2go/p109.Fn3544
func Fn3544(*base.Module, int64)
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p55.Fn3614
func Fn3614(*base.Module, int64) int32
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3764 github.com/goccy/linuxwasm2go/p57.Fn3764
func Fn3764(*base.Module, int64) int32
//go:linkname Fn3788 github.com/goccy/linuxwasm2go/p87.Fn3788
func Fn3788(*base.Module, int64) int32
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4022 github.com/goccy/linuxwasm2go/p105.Fn4022
func Fn4022(*base.Module, int64, int64)
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4074 github.com/goccy/linuxwasm2go/p80.Fn4074
func Fn4074(*base.Module, int64, int64) int32
//go:linkname Fn4126 github.com/goccy/linuxwasm2go/p94.Fn4126
func Fn4126(*base.Module, int64, int32) int32
//go:linkname Fn4128 github.com/goccy/linuxwasm2go/p115.Fn4128
func Fn4128(*base.Module, int64) int32
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p68.Fn4129
func Fn4129(*base.Module, int64, int32) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p101.Fn4213
func Fn4213(*base.Module, int64) int32
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p104.Fn4216
func Fn4216(*base.Module, int64)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4227 github.com/goccy/linuxwasm2go/p72.Fn4227
func Fn4227(*base.Module, int64) int64
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4232 github.com/goccy/linuxwasm2go/p69.Fn4232
func Fn4232(*base.Module, int64, int64, int32) int64
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4248 github.com/goccy/linuxwasm2go/p56.Fn4248
func Fn4248(*base.Module, int64, int64, int32) int64
//go:linkname Fn4258 github.com/goccy/linuxwasm2go/p27.Fn4258
func Fn4258(*base.Module, int64, int64) int32
//go:linkname Fn4262 github.com/goccy/linuxwasm2go/p55.Fn4262
func Fn4262(*base.Module, int64, int64, int32)
//go:linkname Fn4265 github.com/goccy/linuxwasm2go/p62.Fn4265
func Fn4265(*base.Module, int64, int64, int32) int32
//go:linkname Fn4297 github.com/goccy/linuxwasm2go/p115.Fn4297
func Fn4297(*base.Module, int64) int64
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4469 github.com/goccy/linuxwasm2go/p76.Fn4469
func Fn4469(*base.Module, int64, int32)
//go:linkname Fn4504 github.com/goccy/linuxwasm2go/p112.Fn4504
func Fn4504(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4512 github.com/goccy/linuxwasm2go/p88.Fn4512
func Fn4512(*base.Module, int64, int64, int32) int64
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4549 github.com/goccy/linuxwasm2go/p83.Fn4549
func Fn4549(*base.Module, int64, int64) int32
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p74.Fn4555
func Fn4555(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p77.Fn4556
func Fn4556(*base.Module, int64)
//go:linkname Fn4559 github.com/goccy/linuxwasm2go/p114.Fn4559
func Fn4559(*base.Module, int64, int64) int32
//go:linkname Fn4830 github.com/goccy/linuxwasm2go/p110.Fn4830
func Fn4830(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn4914 github.com/goccy/linuxwasm2go/p84.Fn4914
func Fn4914(*base.Module, int64)
//go:linkname Fn4915 github.com/goccy/linuxwasm2go/p96.Fn4915
func Fn4915(*base.Module, int64, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p98.Fn4921
func Fn4921(*base.Module, int64)
//go:linkname Fn4923 github.com/goccy/linuxwasm2go/p82.Fn4923
func Fn4923(*base.Module, int64, int64, int64)
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5475 github.com/goccy/linuxwasm2go/p114.Fn5475
func Fn5475(*base.Module, int64, int64)
//go:linkname Fn5495 github.com/goccy/linuxwasm2go/p114.Fn5495
func Fn5495(*base.Module, int64, int64)
//go:linkname Fn5502 github.com/goccy/linuxwasm2go/p103.Fn5502
func Fn5502(*base.Module, int64, int64)
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn5526 github.com/goccy/linuxwasm2go/p55.Fn5526
func Fn5526(*base.Module, int64, int64) int64
//go:linkname Fn5546 github.com/goccy/linuxwasm2go/p92.Fn5546
func Fn5546(*base.Module, int64, int64) int32
//go:linkname Fn5549 github.com/goccy/linuxwasm2go/p78.Fn5549
func Fn5549(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5550 github.com/goccy/linuxwasm2go/p69.Fn5550
func Fn5550(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5551 github.com/goccy/linuxwasm2go/p81.Fn5551
func Fn5551(*base.Module, int64)
//go:linkname Fn5565 github.com/goccy/linuxwasm2go/p104.Fn5565
func Fn5565(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn5579 github.com/goccy/linuxwasm2go/p42.Fn5579
func Fn5579(*base.Module, int64, int64, int64) int32
//go:linkname Fn5580 github.com/goccy/linuxwasm2go/p97.Fn5580
func Fn5580(*base.Module, int64)
//go:linkname Fn5666 github.com/goccy/linuxwasm2go/p39.Fn5666
func Fn5666(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn5667 github.com/goccy/linuxwasm2go/p42.Fn5667
func Fn5667(*base.Module, int64, int64, int64) int32
//go:linkname Fn5838 github.com/goccy/linuxwasm2go/p48.Fn5838
func Fn5838(*base.Module, int64)
//go:linkname Fn6870 github.com/goccy/linuxwasm2go/p106.Fn6870
func Fn6870(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6873 github.com/goccy/linuxwasm2go/p105.Fn6873
func Fn6873(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn6878 github.com/goccy/linuxwasm2go/p73.Fn6878
func Fn6878(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6883 github.com/goccy/linuxwasm2go/p59.Fn6883
func Fn6883(*base.Module, int64, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6890 github.com/goccy/linuxwasm2go/p113.Fn6890
func Fn6890(*base.Module, int64) int32
//go:linkname Fn6931 github.com/goccy/linuxwasm2go/p103.Fn6931
func Fn6931(*base.Module, int64, int64) int32
//go:linkname Fn6968 github.com/goccy/linuxwasm2go/p46.Fn6968
func Fn6968(*base.Module, int64, int64) int64
//go:linkname Fn7040 github.com/goccy/linuxwasm2go/p101.Fn7040
func Fn7040(*base.Module, int64, int64, int32) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7527 github.com/goccy/linuxwasm2go/p112.Fn7527
func Fn7527(*base.Module, int64) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p40.Fn8251
func Fn8251(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8462 github.com/goccy/linuxwasm2go/p105.Fn8462
func Fn8462(*base.Module, int64, int64, int64) int64
//go:linkname Fn8959 github.com/goccy/linuxwasm2go/p90.Fn8959
func Fn8959(*base.Module, int64) int64
//go:linkname Fn8961 github.com/goccy/linuxwasm2go/p113.Fn8961
func Fn8961(*base.Module, int64)
//go:linkname Fn8962 github.com/goccy/linuxwasm2go/p103.Fn8962
func Fn8962(*base.Module, int64)
//go:linkname Fn8971 github.com/goccy/linuxwasm2go/p27.Fn8971
func Fn8971(*base.Module, int64) int32
//go:linkname Fn8972 github.com/goccy/linuxwasm2go/p29.Fn8972
func Fn8972(*base.Module, int64) int32
//go:linkname Fn8973 github.com/goccy/linuxwasm2go/p109.Fn8973
func Fn8973(*base.Module, int64) int32
//go:linkname Fn8982 github.com/goccy/linuxwasm2go/p22.Fn8982
func Fn8982(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn8991 github.com/goccy/linuxwasm2go/p110.Fn8991
func Fn8991(*base.Module, int64) int64
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9599 github.com/goccy/linuxwasm2go/p98.Fn9599
func Fn9599(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn9613 github.com/goccy/linuxwasm2go/p112.Fn9613
func Fn9613(*base.Module, int64, int64)
//go:linkname Fn9615 github.com/goccy/linuxwasm2go/p114.Fn9615
func Fn9615(*base.Module, int64, int64) int32
//go:linkname Fn9704 github.com/goccy/linuxwasm2go/p107.Fn9704
func Fn9704(*base.Module, int64) int64
//go:linkname Fn9753 github.com/goccy/linuxwasm2go/p105.Fn9753
func Fn9753(*base.Module, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn11207 github.com/goccy/linuxwasm2go/p68.Fn11207
func Fn11207(*base.Module, int64)
//go:linkname Fn11210 github.com/goccy/linuxwasm2go/p31.Fn11210
func Fn11210(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn11447 github.com/goccy/linuxwasm2go/p98.Fn11447
func Fn11447(*base.Module, int64, int32)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11488 github.com/goccy/linuxwasm2go/p113.Fn11488
func Fn11488(*base.Module, int64)
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11554 github.com/goccy/linuxwasm2go/p53.Fn11554
func Fn11554(*base.Module, int64)
//go:linkname Fn11627 github.com/goccy/linuxwasm2go/p79.Fn11627
func Fn11627(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn12886 github.com/goccy/linuxwasm2go/p109.Fn12886
func Fn12886(*base.Module, int64, int64, int32)
//go:linkname Fn12895 github.com/goccy/linuxwasm2go/p109.Fn12895
func Fn12895(*base.Module, int64, int64)
//go:linkname Fn12896 github.com/goccy/linuxwasm2go/p81.Fn12896
func Fn12896(*base.Module, int64, int64) int32
//go:linkname Fn12915 github.com/goccy/linuxwasm2go/p87.Fn12915
func Fn12915(*base.Module, int64, int64, int64) int32
//go:linkname Fn12985 github.com/goccy/linuxwasm2go/p85.Fn12985
func Fn12985(*base.Module, int64, int64) int32
//go:linkname Fn12987 github.com/goccy/linuxwasm2go/p80.Fn12987
func Fn12987(*base.Module, int64, int32, int64) int64
//go:linkname Fn13174 github.com/goccy/linuxwasm2go/p65.Fn13174
func Fn13174(*base.Module, int64, int64) int64
//go:linkname Fn13681 github.com/goccy/linuxwasm2go/p40.Fn13681
func Fn13681(*base.Module, int64, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn13689 github.com/goccy/linuxwasm2go/p114.Fn13689
func Fn13689(*base.Module, int64)
//go:linkname Fn13696 github.com/goccy/linuxwasm2go/p88.Fn13696
func Fn13696(*base.Module, int64) int32
//go:linkname Fn13698 github.com/goccy/linuxwasm2go/p114.Fn13698
func Fn13698(*base.Module, int64)
//go:linkname Fn13719 github.com/goccy/linuxwasm2go/p61.Fn13719
func Fn13719(*base.Module, int64) int32
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p109.Fn15737
func Fn15737(*base.Module, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15754 github.com/goccy/linuxwasm2go/p87.Fn15754
func Fn15754(*base.Module, int64)
//go:linkname Fn15755 github.com/goccy/linuxwasm2go/p114.Fn15755
func Fn15755(*base.Module, int64)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15821 github.com/goccy/linuxwasm2go/p104.Fn15821
func Fn15821(*base.Module, int64, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15862 github.com/goccy/linuxwasm2go/p113.Fn15862
func Fn15862(*base.Module, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15922 github.com/goccy/linuxwasm2go/p108.Fn15922
func Fn15922(*base.Module, int64, int64) int64
//go:linkname Fn15926 github.com/goccy/linuxwasm2go/p114.Fn15926
func Fn15926(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
//go:linkname Fn17078 github.com/goccy/linuxwasm2go/p51.Fn17078
func Fn17078(*base.Module, int64, int64)
//go:linkname Fn17079 github.com/goccy/linuxwasm2go/p4.Fn17079
func Fn17079(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn17093 github.com/goccy/linuxwasm2go/p65.Fn17093
func Fn17093(*base.Module, int64, int64, int64)
//go:linkname Fn17124 github.com/goccy/linuxwasm2go/p35.Fn17124
func Fn17124(*base.Module, int64, int64, int64, int64, int64)
