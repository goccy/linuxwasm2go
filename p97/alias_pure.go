//go:build !(linux || darwin) || !arm64 && !amd64

package p97

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn250 github.com/goccy/linuxwasm2go/p114.Fn250
func Fn250(*base.Module, int64) int64
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn396 github.com/goccy/linuxwasm2go/p82.Fn396
func Fn396(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn453 github.com/goccy/linuxwasm2go/p64.Fn453
func Fn453(*base.Module, int32, int64, int64, int32, int32) int32
//go:linkname Fn479 github.com/goccy/linuxwasm2go/p73.Fn479
func Fn479(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn485 github.com/goccy/linuxwasm2go/p101.Fn485
func Fn485(*base.Module, int64, int64)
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
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p79.Fn574
func Fn574(*base.Module, int64, int32, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn600 github.com/goccy/linuxwasm2go/p111.Fn600
func Fn600(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p104.Fn709
func Fn709(*base.Module)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p113.Fn757
func Fn757(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p105.Fn765
func Fn765(*base.Module, int64)
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn872 github.com/goccy/linuxwasm2go/p109.Fn872
func Fn872(*base.Module, int64, int32, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p79.Fn916
func Fn916(*base.Module, int64, int32) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p76.Fn917
func Fn917(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1201 github.com/goccy/linuxwasm2go/p70.Fn1201
func Fn1201(*base.Module)
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p110.Fn1234
func Fn1234(*base.Module, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1269 github.com/goccy/linuxwasm2go/p112.Fn1269
func Fn1269(*base.Module, int32) int64
//go:linkname Fn1290 github.com/goccy/linuxwasm2go/p71.Fn1290
func Fn1290(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn1291 github.com/goccy/linuxwasm2go/p76.Fn1291
func Fn1291(*base.Module, int64)
//go:linkname Fn1296 github.com/goccy/linuxwasm2go/p114.Fn1296
func Fn1296(*base.Module, int32) int32
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p45.Fn1322
func Fn1322(*base.Module, int64, int32) int32
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p114.Fn1371
func Fn1371(*base.Module, int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p114.Fn1374
func Fn1374(*base.Module, int64, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1378 github.com/goccy/linuxwasm2go/p114.Fn1378
func Fn1378(*base.Module, int64)
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p66.Fn1383
func Fn1383(*base.Module, int64, int64, int64) int32
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p65.Fn1388
func Fn1388(*base.Module, int64, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p111.Fn1454
func Fn1454(*base.Module) int32
//go:linkname Fn1458 github.com/goccy/linuxwasm2go/p62.Fn1458
func Fn1458(*base.Module, int64) int32
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1466 github.com/goccy/linuxwasm2go/p50.Fn1466
func Fn1466(*base.Module, int64, int32) int32
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p94.Fn1501
func Fn1501(*base.Module, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p111.Fn1571
func Fn1571(*base.Module, int64, int32)
//go:linkname Fn1574 github.com/goccy/linuxwasm2go/p81.Fn1574
func Fn1574(*base.Module, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p78.Fn1596
func Fn1596(*base.Module)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p105.Fn1597
func Fn1597(*base.Module, int64)
//go:linkname Fn1602 github.com/goccy/linuxwasm2go/p114.Fn1602
func Fn1602(*base.Module) int64
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1676 github.com/goccy/linuxwasm2go/p94.Fn1676
func Fn1676(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn1685 github.com/goccy/linuxwasm2go/p104.Fn1685
func Fn1685(*base.Module, int64, int64)
//go:linkname Fn1686 github.com/goccy/linuxwasm2go/p81.Fn1686
func Fn1686(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1748 github.com/goccy/linuxwasm2go/p112.Fn1748
func Fn1748(*base.Module, int64)
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1789 github.com/goccy/linuxwasm2go/p94.Fn1789
func Fn1789(*base.Module, int64)
//go:linkname Fn1790 github.com/goccy/linuxwasm2go/p114.Fn1790
func Fn1790(*base.Module) int64
//go:linkname Fn1802 github.com/goccy/linuxwasm2go/p113.Fn1802
func Fn1802(*base.Module)
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p85.Fn1862
func Fn1862(*base.Module, int64, int32, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p83.Fn1965
func Fn1965(*base.Module, int64, int64, int32) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2002 github.com/goccy/linuxwasm2go/p98.Fn2002
func Fn2002(*base.Module, int64)
//go:linkname Fn2029 github.com/goccy/linuxwasm2go/p84.Fn2029
func Fn2029(*base.Module, int64, int64, int64) int64
//go:linkname Fn2084 github.com/goccy/linuxwasm2go/p114.Fn2084
func Fn2084(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p104.Fn2092
func Fn2092(*base.Module, int64)
//go:linkname Fn2135 github.com/goccy/linuxwasm2go/p105.Fn2135
func Fn2135(*base.Module, int64, int64) int64
//go:linkname Fn2136 github.com/goccy/linuxwasm2go/p108.Fn2136
func Fn2136(*base.Module, int64) int64
//go:linkname Fn2300 github.com/goccy/linuxwasm2go/p21.Fn2300
func Fn2300(*base.Module, int64, int64)
//go:linkname Fn2302 github.com/goccy/linuxwasm2go/p21.Fn2302
func Fn2302(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn2310 github.com/goccy/linuxwasm2go/p21.Fn2310
func Fn2310(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p112.Fn2348
func Fn2348(*base.Module, int64) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2658 github.com/goccy/linuxwasm2go/p59.Fn2658
func Fn2658(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2912 github.com/goccy/linuxwasm2go/p65.Fn2912
func Fn2912(*base.Module, int64, int64)
//go:linkname Fn2917 github.com/goccy/linuxwasm2go/p64.Fn2917
func Fn2917(*base.Module, int64, int64)
//go:linkname Fn2951 github.com/goccy/linuxwasm2go/p72.Fn2951
func Fn2951(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn2974 github.com/goccy/linuxwasm2go/p25.Fn2974
func Fn2974(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3044 github.com/goccy/linuxwasm2go/p108.Fn3044
func Fn3044(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p67.Fn3051
func Fn3051(*base.Module, int64)
//go:linkname Fn3054 github.com/goccy/linuxwasm2go/p25.Fn3054
func Fn3054(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn3120 github.com/goccy/linuxwasm2go/p45.Fn3120
func Fn3120(*base.Module, int64) int64
//go:linkname Fn3127 github.com/goccy/linuxwasm2go/p105.Fn3127
func Fn3127(*base.Module, int64, int64) int32
//go:linkname Fn3143 github.com/goccy/linuxwasm2go/p111.Fn3143
func Fn3143(*base.Module, int64, int64) int32
//go:linkname Fn3144 github.com/goccy/linuxwasm2go/p111.Fn3144
func Fn3144(*base.Module, int64, int64) int32
//go:linkname Fn3146 github.com/goccy/linuxwasm2go/p108.Fn3146
func Fn3146(*base.Module, int64, int64, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p109.Fn3189
func Fn3189(*base.Module, int64, int32)
//go:linkname Fn3243 github.com/goccy/linuxwasm2go/p81.Fn3243
func Fn3243(*base.Module, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p100.Fn3246
func Fn3246(*base.Module, int64, int64)
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p41.Fn3247
func Fn3247(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3253 github.com/goccy/linuxwasm2go/p35.Fn3253
func Fn3253(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3262 github.com/goccy/linuxwasm2go/p45.Fn3262
func Fn3262(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p81.Fn3273
func Fn3273(*base.Module, int64, int64) int32
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3291 github.com/goccy/linuxwasm2go/p36.Fn3291
func Fn3291(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn3310 github.com/goccy/linuxwasm2go/p74.Fn3310
func Fn3310(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3396 github.com/goccy/linuxwasm2go/p83.Fn3396
func Fn3396(*base.Module, int64) int64
//go:linkname Fn3406 github.com/goccy/linuxwasm2go/p80.Fn3406
func Fn3406(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3492 github.com/goccy/linuxwasm2go/p71.Fn3492
func Fn3492(*base.Module, int64, int64, int64) int64
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3664 github.com/goccy/linuxwasm2go/p75.Fn3664
func Fn3664(*base.Module, int64, int32, int32) int32
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3737 github.com/goccy/linuxwasm2go/p91.Fn3737
func Fn3737(*base.Module, int64, int64, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3762 github.com/goccy/linuxwasm2go/p93.Fn3762
func Fn3762(*base.Module, int64, int64, int32)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3812 github.com/goccy/linuxwasm2go/p78.Fn3812
func Fn3812(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3815 github.com/goccy/linuxwasm2go/p114.Fn3815
func Fn3815(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3884 github.com/goccy/linuxwasm2go/p107.Fn3884
func Fn3884(*base.Module, int64) int64
//go:linkname Fn3885 github.com/goccy/linuxwasm2go/p109.Fn3885
func Fn3885(*base.Module, int64)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3888 github.com/goccy/linuxwasm2go/p114.Fn3888
func Fn3888(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p80.Fn3897
func Fn3897(*base.Module, int64, int32, int64) int32
//go:linkname Fn3908 github.com/goccy/linuxwasm2go/p100.Fn3908
func Fn3908(*base.Module, int64, int64, int32) int64
//go:linkname Fn3909 github.com/goccy/linuxwasm2go/p114.Fn3909
func Fn3909(*base.Module, int64)
//go:linkname Fn3911 github.com/goccy/linuxwasm2go/p88.Fn3911
func Fn3911(*base.Module, int32, int64, int32, int64, int64, int64) int32
//go:linkname Fn3913 github.com/goccy/linuxwasm2go/p96.Fn3913
func Fn3913(*base.Module, int64, int32, int64) int32
//go:linkname Fn3942 github.com/goccy/linuxwasm2go/p27.Fn3942
func Fn3942(*base.Module, int64, int64, int32) int64
//go:linkname Fn3956 github.com/goccy/linuxwasm2go/p78.Fn3956
func Fn3956(*base.Module, int32, int64) int32
//go:linkname Fn3961 github.com/goccy/linuxwasm2go/p85.Fn3961
func Fn3961(*base.Module, int64, int32, int64) int32
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn3996 github.com/goccy/linuxwasm2go/p92.Fn3996
func Fn3996(*base.Module, int64, int64) int32
//go:linkname Fn4013 github.com/goccy/linuxwasm2go/p113.Fn4013
func Fn4013(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4018 github.com/goccy/linuxwasm2go/p66.Fn4018
func Fn4018(*base.Module, int64) int64
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p99.Fn4020
func Fn4020(*base.Module, int64, int64) int32
//go:linkname Fn4027 github.com/goccy/linuxwasm2go/p94.Fn4027
func Fn4027(*base.Module, int64)
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p73.Fn4037
func Fn4037(*base.Module, int64, int64, int64)
//go:linkname Fn4044 github.com/goccy/linuxwasm2go/p112.Fn4044
func Fn4044(*base.Module, int64, int64) int32
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4053 github.com/goccy/linuxwasm2go/p113.Fn4053
func Fn4053(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4060 github.com/goccy/linuxwasm2go/p81.Fn4060
func Fn4060(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p114.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4120 github.com/goccy/linuxwasm2go/p99.Fn4120
func Fn4120(*base.Module, int64, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p52.Fn4151
func Fn4151(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p101.Fn4213
func Fn4213(*base.Module, int64) int32
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p104.Fn4216
func Fn4216(*base.Module, int64)
//go:linkname Fn4219 github.com/goccy/linuxwasm2go/p113.Fn4219
func Fn4219(*base.Module)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4242 github.com/goccy/linuxwasm2go/p101.Fn4242
func Fn4242(*base.Module, int64)
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4348 github.com/goccy/linuxwasm2go/p76.Fn4348
func Fn4348(*base.Module, int64, int64, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4509 github.com/goccy/linuxwasm2go/p79.Fn4509
func Fn4509(*base.Module, int64, int64) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4584 github.com/goccy/linuxwasm2go/p114.Fn4584
func Fn4584(*base.Module, int64)
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4741 github.com/goccy/linuxwasm2go/p101.Fn4741
func Fn4741(*base.Module, int64)
//go:linkname Fn4819 github.com/goccy/linuxwasm2go/p34.Fn4819
func Fn4819(*base.Module, int32, int64, int32, int64, int64, int64) int32
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p66.Fn4873
func Fn4873(*base.Module, int64)
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p112.Fn5418
func Fn5418(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5440 github.com/goccy/linuxwasm2go/p76.Fn5440
func Fn5440(*base.Module, int64, int32)
//go:linkname Fn5473 github.com/goccy/linuxwasm2go/p113.Fn5473
func Fn5473(*base.Module, int64, int64) int64
//go:linkname Fn5474 github.com/goccy/linuxwasm2go/p114.Fn5474
func Fn5474(*base.Module, int64)
//go:linkname Fn5542 github.com/goccy/linuxwasm2go/p108.Fn5542
func Fn5542(*base.Module, int64)
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p105.Fn5552
func Fn5552(*base.Module, int64)
//go:linkname Fn5779 github.com/goccy/linuxwasm2go/p14.Fn5779
func Fn5779(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn5844 github.com/goccy/linuxwasm2go/p27.Fn5844
func Fn5844(*base.Module, int64, int32) int32
//go:linkname Fn5878 github.com/goccy/linuxwasm2go/p39.Fn5878
func Fn5878(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6275 github.com/goccy/linuxwasm2go/p39.Fn6275
func Fn6275(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6680 github.com/goccy/linuxwasm2go/p54.Fn6680
func Fn6680(*base.Module, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn6697 github.com/goccy/linuxwasm2go/p79.Fn6697
func Fn6697(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn7275 github.com/goccy/linuxwasm2go/p81.Fn7275
func Fn7275(*base.Module, int64, int64)
//go:linkname Fn7434 github.com/goccy/linuxwasm2go/p51.Fn7434
func Fn7434(*base.Module, int64, int64) int32
//go:linkname Fn7455 github.com/goccy/linuxwasm2go/p86.Fn7455
func Fn7455(*base.Module, int64, int64, int32) int32
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p111.Fn7456
func Fn7456(*base.Module, int64) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p77.Fn7459
func Fn7459(*base.Module, int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7536 github.com/goccy/linuxwasm2go/p112.Fn7536
func Fn7536(*base.Module, int64) int32
//go:linkname Fn7542 github.com/goccy/linuxwasm2go/p111.Fn7542
func Fn7542(*base.Module, int64) int32
//go:linkname Fn7546 github.com/goccy/linuxwasm2go/p111.Fn7546
func Fn7546(*base.Module, int64, int64, int64) int32
//go:linkname Fn7561 github.com/goccy/linuxwasm2go/p111.Fn7561
func Fn7561(*base.Module, int64)
//go:linkname Fn7569 github.com/goccy/linuxwasm2go/p111.Fn7569
func Fn7569(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn7753 github.com/goccy/linuxwasm2go/p81.Fn7753
func Fn7753(*base.Module, int64, int32) int32
//go:linkname Fn7807 github.com/goccy/linuxwasm2go/p108.Fn7807
func Fn7807(*base.Module, int32) int64
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p91.Fn8004
func Fn8004(*base.Module, int64) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p75.Fn8005
func Fn8005(*base.Module, int64, int64)
//go:linkname Fn8071 github.com/goccy/linuxwasm2go/p35.Fn8071
func Fn8071(*base.Module, int64) int32
//go:linkname Fn8201 github.com/goccy/linuxwasm2go/p70.Fn8201
func Fn8201(*base.Module, int64, int64) int64
//go:linkname Fn8233 github.com/goccy/linuxwasm2go/p108.Fn8233
func Fn8233(*base.Module, int64)
//go:linkname Fn8234 github.com/goccy/linuxwasm2go/p78.Fn8234
func Fn8234(*base.Module, int64, int32, int32) int32
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8277 github.com/goccy/linuxwasm2go/p113.Fn8277
func Fn8277(*base.Module, int64) int64
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p99.Fn8285
func Fn8285(*base.Module, int64, int64)
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8367 github.com/goccy/linuxwasm2go/p23.Fn8367
func Fn8367(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8386 github.com/goccy/linuxwasm2go/p111.Fn8386
func Fn8386(*base.Module, int64, int64)
//go:linkname Fn8390 github.com/goccy/linuxwasm2go/p65.Fn8390
func Fn8390(*base.Module, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8469 github.com/goccy/linuxwasm2go/p100.Fn8469
func Fn8469(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8569 github.com/goccy/linuxwasm2go/p19.Fn8569
func Fn8569(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn8571 github.com/goccy/linuxwasm2go/p78.Fn8571
func Fn8571(*base.Module, int64) int32
//go:linkname Fn8572 github.com/goccy/linuxwasm2go/p113.Fn8572
func Fn8572(*base.Module, int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p98.Fn8700
func Fn8700(*base.Module, int64, int64, int32) int32
//go:linkname Fn8929 github.com/goccy/linuxwasm2go/p66.Fn8929
func Fn8929(*base.Module, int64)
//go:linkname Fn9240 github.com/goccy/linuxwasm2go/p108.Fn9240
func Fn9240(*base.Module, int64, int32) int64
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9252 github.com/goccy/linuxwasm2go/p113.Fn9252
func Fn9252(*base.Module, int64, int64, int64)
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9574 github.com/goccy/linuxwasm2go/p101.Fn9574
func Fn9574(*base.Module, int64, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9681 github.com/goccy/linuxwasm2go/p15.Fn9681
func Fn9681(*base.Module, int64, int32) int32
//go:linkname Fn9690 github.com/goccy/linuxwasm2go/p30.Fn9690
func Fn9690(*base.Module, int64, int64, int64)
//go:linkname Fn9714 github.com/goccy/linuxwasm2go/p91.Fn9714
func Fn9714(*base.Module, int64, int64)
//go:linkname Fn9946 github.com/goccy/linuxwasm2go/p93.Fn9946
func Fn9946(*base.Module, int64, int32) int64
//go:linkname Fn9948 github.com/goccy/linuxwasm2go/p109.Fn9948
func Fn9948(*base.Module, int64, int64)
//go:linkname Fn9973 github.com/goccy/linuxwasm2go/p73.Fn9973
func Fn9973(*base.Module, int64, int32, int64) int64
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10015 github.com/goccy/linuxwasm2go/p87.Fn10015
func Fn10015(*base.Module, int64)
//go:linkname Fn10146 github.com/goccy/linuxwasm2go/p93.Fn10146
func Fn10146(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn10147 github.com/goccy/linuxwasm2go/p79.Fn10147
func Fn10147(*base.Module, int64, int32, int32) int32
//go:linkname Fn10152 github.com/goccy/linuxwasm2go/p96.Fn10152
func Fn10152(*base.Module, int64)
//go:linkname Fn10167 github.com/goccy/linuxwasm2go/p73.Fn10167
func Fn10167(*base.Module, int64, int64, int32)
//go:linkname Fn10187 github.com/goccy/linuxwasm2go/p77.Fn10187
func Fn10187(*base.Module, int64, int64)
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
//go:linkname Fn10613 github.com/goccy/linuxwasm2go/p39.Fn10613
func Fn10613(*base.Module, int64, int64, int64)
//go:linkname Fn11447 github.com/goccy/linuxwasm2go/p98.Fn11447
func Fn11447(*base.Module, int64, int32)
//go:linkname Fn11449 github.com/goccy/linuxwasm2go/p70.Fn11449
func Fn11449(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p114.Fn11500
func Fn11500(*base.Module, int64, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11561 github.com/goccy/linuxwasm2go/p52.Fn11561
func Fn11561(*base.Module, int64, int32) int64
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11568 github.com/goccy/linuxwasm2go/p112.Fn11568
func Fn11568(*base.Module, int64, int32) int64
//go:linkname Fn11571 github.com/goccy/linuxwasm2go/p111.Fn11571
func Fn11571(*base.Module, int64, int32)
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11584 github.com/goccy/linuxwasm2go/p105.Fn11584
func Fn11584(*base.Module, int64) int32
//go:linkname Fn11587 github.com/goccy/linuxwasm2go/p96.Fn11587
func Fn11587(*base.Module, int64)
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11605 github.com/goccy/linuxwasm2go/p36.Fn11605
func Fn11605(*base.Module, int64, int64, int64, int32)
//go:linkname Fn11703 github.com/goccy/linuxwasm2go/p114.Fn11703
func Fn11703(*base.Module)
//go:linkname Fn11704 github.com/goccy/linuxwasm2go/p113.Fn11704
func Fn11704(*base.Module, int64) int32
//go:linkname Fn11724 github.com/goccy/linuxwasm2go/p107.Fn11724
func Fn11724(*base.Module, int64, int64) int32
//go:linkname Fn11764 github.com/goccy/linuxwasm2go/p113.Fn11764
func Fn11764(*base.Module, int64, int64)
//go:linkname Fn11794 github.com/goccy/linuxwasm2go/p71.Fn11794
func Fn11794(*base.Module, int64, int64, int64)
//go:linkname Fn11797 github.com/goccy/linuxwasm2go/p92.Fn11797
func Fn11797(*base.Module, int64)
//go:linkname Fn11800 github.com/goccy/linuxwasm2go/p72.Fn11800
func Fn11800(*base.Module, int64)
//go:linkname Fn11808 github.com/goccy/linuxwasm2go/p49.Fn11808
func Fn11808(*base.Module, int64, int64)
//go:linkname Fn11838 github.com/goccy/linuxwasm2go/p29.Fn11838
func Fn11838(*base.Module, int64, int32, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn12039 github.com/goccy/linuxwasm2go/p79.Fn12039
func Fn12039(*base.Module, int64)
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12271 github.com/goccy/linuxwasm2go/p100.Fn12271
func Fn12271(*base.Module, int64)
//go:linkname Fn12272 github.com/goccy/linuxwasm2go/p112.Fn12272
func Fn12272(*base.Module, int64)
//go:linkname Fn12274 github.com/goccy/linuxwasm2go/p114.Fn12274
func Fn12274(*base.Module, int64) int32
//go:linkname Fn12462 github.com/goccy/linuxwasm2go/p85.Fn12462
func Fn12462(*base.Module, int64)
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12627 github.com/goccy/linuxwasm2go/p108.Fn12627
func Fn12627(*base.Module, int64, int32, int32, int64, int32, int32) int64
//go:linkname Fn13462 github.com/goccy/linuxwasm2go/p54.Fn13462
func Fn13462(*base.Module, int64, int64) int64
//go:linkname Fn13496 github.com/goccy/linuxwasm2go/p113.Fn13496
func Fn13496(*base.Module, int64, int64, int64) int32
//go:linkname Fn13508 github.com/goccy/linuxwasm2go/p85.Fn13508
func Fn13508(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13509 github.com/goccy/linuxwasm2go/p28.Fn13509
func Fn13509(*base.Module, int64, int64, int64, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn13511 github.com/goccy/linuxwasm2go/p103.Fn13511
func Fn13511(*base.Module, int64, int64) int32
//go:linkname Fn13522 github.com/goccy/linuxwasm2go/p23.Fn13522
func Fn13522(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p28.Fn13525
func Fn13525(*base.Module, int64, int32, int32, int64, int64) int32
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn13574 github.com/goccy/linuxwasm2go/p79.Fn13574
func Fn13574(*base.Module, int64)
//go:linkname Fn13592 github.com/goccy/linuxwasm2go/p79.Fn13592
func Fn13592(*base.Module, int64, int32)
//go:linkname Fn13694 github.com/goccy/linuxwasm2go/p90.Fn13694
func Fn13694(*base.Module, int64, int32, int32)
//go:linkname Fn13698 github.com/goccy/linuxwasm2go/p114.Fn13698
func Fn13698(*base.Module, int64)
//go:linkname Fn13906 github.com/goccy/linuxwasm2go/p36.Fn13906
func Fn13906(*base.Module, int64, int64) int32
//go:linkname Fn14040 github.com/goccy/linuxwasm2go/p51.Fn14040
func Fn14040(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn14117 github.com/goccy/linuxwasm2go/p55.Fn14117
func Fn14117(*base.Module, int64, int64, int32) int32
//go:linkname Fn14166 github.com/goccy/linuxwasm2go/p100.Fn14166
func Fn14166(*base.Module, int64, int64, int32) int32
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p92.Fn14435
func Fn14435(*base.Module, int64, int64, int32) int64
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p60.Fn14440
func Fn14440(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p102.Fn14441
func Fn14441(*base.Module, int64, int64)
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p109.Fn14442
func Fn14442(*base.Module, int64, int64, int32)
//go:linkname Fn14659 github.com/goccy/linuxwasm2go/p110.Fn14659
func Fn14659(*base.Module, int64, int64)
//go:linkname Fn14729 github.com/goccy/linuxwasm2go/p66.Fn14729
func Fn14729(*base.Module, int64, int64) int32
//go:linkname Fn14739 github.com/goccy/linuxwasm2go/p109.Fn14739
func Fn14739(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn14747 github.com/goccy/linuxwasm2go/p105.Fn14747
func Fn14747(*base.Module, int64, int32)
//go:linkname Fn14768 github.com/goccy/linuxwasm2go/p32.Fn14768
func Fn14768(*base.Module, int64, int32)
//go:linkname Fn15205 github.com/goccy/linuxwasm2go/p94.Fn15205
func Fn15205(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15242 github.com/goccy/linuxwasm2go/p80.Fn15242
func Fn15242(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15419 github.com/goccy/linuxwasm2go/p104.Fn15419
func Fn15419(*base.Module, int64, int64) int32
//go:linkname Fn15426 github.com/goccy/linuxwasm2go/p89.Fn15426
func Fn15426(*base.Module, int64, int32) int32
//go:linkname Fn15428 github.com/goccy/linuxwasm2go/p54.Fn15428
func Fn15428(*base.Module, int64, int32) int32
//go:linkname Fn15433 github.com/goccy/linuxwasm2go/p90.Fn15433
func Fn15433(*base.Module, int64, int32) int32
//go:linkname Fn15434 github.com/goccy/linuxwasm2go/p87.Fn15434
func Fn15434(*base.Module, int64, int32) int32
//go:linkname Fn15435 github.com/goccy/linuxwasm2go/p95.Fn15435
func Fn15435(*base.Module, int64, int32) int32
//go:linkname Fn15438 github.com/goccy/linuxwasm2go/p68.Fn15438
func Fn15438(*base.Module, int64) int32
//go:linkname Fn15484 github.com/goccy/linuxwasm2go/p72.Fn15484
func Fn15484(*base.Module, int64, int64) int32
//go:linkname Fn15550 github.com/goccy/linuxwasm2go/p93.Fn15550
func Fn15550(*base.Module, int64)
//go:linkname Fn15551 github.com/goccy/linuxwasm2go/p78.Fn15551
func Fn15551(*base.Module, int64)
//go:linkname Fn15552 github.com/goccy/linuxwasm2go/p98.Fn15552
func Fn15552(*base.Module, int64, int32)
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15728 github.com/goccy/linuxwasm2go/p93.Fn15728
func Fn15728(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p110.Fn15740
func Fn15740(*base.Module, int64)
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15820 github.com/goccy/linuxwasm2go/p92.Fn15820
func Fn15820(*base.Module, int64, int64)
//go:linkname Fn15821 github.com/goccy/linuxwasm2go/p104.Fn15821
func Fn15821(*base.Module, int64, int64)
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15836 github.com/goccy/linuxwasm2go/p109.Fn15836
func Fn15836(*base.Module, int64, int64) int32
//go:linkname Fn15837 github.com/goccy/linuxwasm2go/p79.Fn15837
func Fn15837(*base.Module, int64, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15927 github.com/goccy/linuxwasm2go/p71.Fn15927
func Fn15927(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn17047 github.com/goccy/linuxwasm2go/p68.Fn17047
func Fn17047(*base.Module, int64, int64, int64) int32
