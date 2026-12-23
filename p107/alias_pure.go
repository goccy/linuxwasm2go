//go:build !(linux || darwin) || !arm64 && !amd64

package p107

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
//go:linkname Fn214 github.com/goccy/linuxwasm2go/p114.Fn214
func Fn214(*base.Module, int64, int64) int64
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
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn318 github.com/goccy/linuxwasm2go/p114.Fn318
func Fn318(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn370 github.com/goccy/linuxwasm2go/p72.Fn370
func Fn370(*base.Module, int32)
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn471 github.com/goccy/linuxwasm2go/p109.Fn471
func Fn471(*base.Module, int64, int32, int32)
//go:linkname Fn559 github.com/goccy/linuxwasm2go/p94.Fn559
func Fn559(*base.Module, int64, int32) int32
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p46.Fn567
func Fn567(*base.Module, int32, int64, int64)
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p79.Fn574
func Fn574(*base.Module, int64, int32, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn591 github.com/goccy/linuxwasm2go/p112.Fn591
func Fn591(*base.Module, int64)
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn594 github.com/goccy/linuxwasm2go/p110.Fn594
func Fn594(*base.Module, int64) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn688 github.com/goccy/linuxwasm2go/p113.Fn688
func Fn688(*base.Module, int64, int32) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p113.Fn757
func Fn757(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p104.Fn763
func Fn763(*base.Module, int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn804 github.com/goccy/linuxwasm2go/p115.Fn804
func Fn804(*base.Module, int64, int64) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn809 github.com/goccy/linuxwasm2go/p108.Fn809
func Fn809(*base.Module, int64, int64) int32
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p112.Fn810
func Fn810(*base.Module, int64, int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn873 github.com/goccy/linuxwasm2go/p110.Fn873
func Fn873(*base.Module, int64)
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
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1090 github.com/goccy/linuxwasm2go/p66.Fn1090
func Fn1090(*base.Module, int64) int32
//go:linkname Fn1116 github.com/goccy/linuxwasm2go/p76.Fn1116
func Fn1116(*base.Module, int64, int32)
//go:linkname Fn1145 github.com/goccy/linuxwasm2go/p73.Fn1145
func Fn1145(*base.Module, int64)
//go:linkname Fn1174 github.com/goccy/linuxwasm2go/p24.Fn1174
func Fn1174(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p114.Fn1228
func Fn1228(*base.Module, int64) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p112.Fn1229
func Fn1229(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1277 github.com/goccy/linuxwasm2go/p57.Fn1277
func Fn1277(*base.Module, int64, int32, int32, int32, int64, int32)
//go:linkname Fn1296 github.com/goccy/linuxwasm2go/p114.Fn1296
func Fn1296(*base.Module, int32) int32
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p104.Fn1297
func Fn1297(*base.Module) int32
//go:linkname Fn1298 github.com/goccy/linuxwasm2go/p108.Fn1298
func Fn1298(*base.Module, int32, int32) int32
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p114.Fn1319
func Fn1319(*base.Module, int64)
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p109.Fn1326
func Fn1326(*base.Module, int64) int32
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p108.Fn1332
func Fn1332(*base.Module, int64, int64) int32
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p33.Fn1333
func Fn1333(*base.Module, int64, int32, int64) int32
//go:linkname Fn1334 github.com/goccy/linuxwasm2go/p108.Fn1334
func Fn1334(*base.Module, int64, int64) int32
//go:linkname Fn1336 github.com/goccy/linuxwasm2go/p90.Fn1336
func Fn1336(*base.Module)
//go:linkname Fn1337 github.com/goccy/linuxwasm2go/p113.Fn1337
func Fn1337(*base.Module) int32
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p102.Fn1338
func Fn1338(*base.Module)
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
//go:linkname Fn1360 github.com/goccy/linuxwasm2go/p99.Fn1360
func Fn1360(*base.Module, int64)
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p114.Fn1361
func Fn1361(*base.Module, int64)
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
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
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
//go:linkname Fn1441 github.com/goccy/linuxwasm2go/p68.Fn1441
func Fn1441(*base.Module, int64)
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p114.Fn1445
func Fn1445(*base.Module, int64, int64)
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p112.Fn1452
func Fn1452(*base.Module)
//go:linkname Fn1453 github.com/goccy/linuxwasm2go/p112.Fn1453
func Fn1453(*base.Module)
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p111.Fn1454
func Fn1454(*base.Module) int32
//go:linkname Fn1456 github.com/goccy/linuxwasm2go/p114.Fn1456
func Fn1456(*base.Module, int64, int64)
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1468 github.com/goccy/linuxwasm2go/p90.Fn1468
func Fn1468(*base.Module, int64, int64) int32
//go:linkname Fn1469 github.com/goccy/linuxwasm2go/p92.Fn1469
func Fn1469(*base.Module, int64)
//go:linkname Fn1481 github.com/goccy/linuxwasm2go/p97.Fn1481
func Fn1481(*base.Module, int64) int64
//go:linkname Fn1482 github.com/goccy/linuxwasm2go/p113.Fn1482
func Fn1482(*base.Module, int64, int64, int64) int32
//go:linkname Fn1484 github.com/goccy/linuxwasm2go/p113.Fn1484
func Fn1484(*base.Module, int64) int64
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p97.Fn1502
func Fn1502(*base.Module, int32, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1559 github.com/goccy/linuxwasm2go/p114.Fn1559
func Fn1559(*base.Module, int64)
//go:linkname Fn1560 github.com/goccy/linuxwasm2go/p90.Fn1560
func Fn1560(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p101.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1563 github.com/goccy/linuxwasm2go/p114.Fn1563
func Fn1563(*base.Module, int64) int32
//go:linkname Fn1569 github.com/goccy/linuxwasm2go/p56.Fn1569
func Fn1569(*base.Module, int64)
//go:linkname Fn1570 github.com/goccy/linuxwasm2go/p111.Fn1570
func Fn1570(*base.Module, int64) int32
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p111.Fn1571
func Fn1571(*base.Module, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p78.Fn1596
func Fn1596(*base.Module)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p105.Fn1597
func Fn1597(*base.Module, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1686 github.com/goccy/linuxwasm2go/p81.Fn1686
func Fn1686(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1707 github.com/goccy/linuxwasm2go/p105.Fn1707
func Fn1707(*base.Module, int64, int64, int64)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p83.Fn1724
func Fn1724(*base.Module, int64, int32)
//go:linkname Fn1725 github.com/goccy/linuxwasm2go/p96.Fn1725
func Fn1725(*base.Module, int64) int32
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1744 github.com/goccy/linuxwasm2go/p105.Fn1744
func Fn1744(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1789 github.com/goccy/linuxwasm2go/p94.Fn1789
func Fn1789(*base.Module, int64)
//go:linkname Fn1798 github.com/goccy/linuxwasm2go/p97.Fn1798
func Fn1798(*base.Module, int64)
//go:linkname Fn1886 github.com/goccy/linuxwasm2go/p50.Fn1886
func Fn1886(*base.Module, int32, int64, int64) int32
//go:linkname Fn1895 github.com/goccy/linuxwasm2go/p88.Fn1895
func Fn1895(*base.Module, int64)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn1990 github.com/goccy/linuxwasm2go/p114.Fn1990
func Fn1990(*base.Module) int32
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p104.Fn2092
func Fn2092(*base.Module, int64)
//go:linkname Fn2119 github.com/goccy/linuxwasm2go/p59.Fn2119
func Fn2119(*base.Module, int64) int32
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p109.Fn2400
func Fn2400(*base.Module, int64)
//go:linkname Fn2414 github.com/goccy/linuxwasm2go/p11.Fn2414
func Fn2414(*base.Module, int64, int64) int64
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2513 github.com/goccy/linuxwasm2go/p104.Fn2513
func Fn2513(*base.Module, int64, int32) int32
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p109.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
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
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p72.Fn2601
func Fn2601(*base.Module, int64)
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2624 github.com/goccy/linuxwasm2go/p77.Fn2624
func Fn2624(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2637 github.com/goccy/linuxwasm2go/p63.Fn2637
func Fn2637(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn2655 github.com/goccy/linuxwasm2go/p58.Fn2655
func Fn2655(*base.Module, int64)
//go:linkname Fn2658 github.com/goccy/linuxwasm2go/p59.Fn2658
func Fn2658(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p112.Fn2741
func Fn2741(*base.Module, int64, int32) int64
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2751 github.com/goccy/linuxwasm2go/p110.Fn2751
func Fn2751(*base.Module, int64, int64) int64
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2762 github.com/goccy/linuxwasm2go/p84.Fn2762
func Fn2762(*base.Module, int64, int64) int32
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2868 github.com/goccy/linuxwasm2go/p44.Fn2868
func Fn2868(*base.Module, int64) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p52.Fn2969
func Fn2969(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2974 github.com/goccy/linuxwasm2go/p25.Fn2974
func Fn2974(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn2981 github.com/goccy/linuxwasm2go/p81.Fn2981
func Fn2981(*base.Module, int64, int64, int64) int32
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3019 github.com/goccy/linuxwasm2go/p84.Fn3019
func Fn3019(*base.Module, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn3115 github.com/goccy/linuxwasm2go/p72.Fn3115
func Fn3115(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3147 github.com/goccy/linuxwasm2go/p67.Fn3147
func Fn3147(*base.Module, int64, int32) int32
//go:linkname Fn3159 github.com/goccy/linuxwasm2go/p53.Fn3159
func Fn3159(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3226 github.com/goccy/linuxwasm2go/p98.Fn3226
func Fn3226(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p76.Fn3255
func Fn3255(*base.Module, int64, int64, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3370 github.com/goccy/linuxwasm2go/p51.Fn3370
func Fn3370(*base.Module, int64, int64)
//go:linkname Fn3385 github.com/goccy/linuxwasm2go/p58.Fn3385
func Fn3385(*base.Module, int64, int32, int64) int64
//go:linkname Fn3492 github.com/goccy/linuxwasm2go/p71.Fn3492
func Fn3492(*base.Module, int64, int64, int64) int64
//go:linkname Fn3539 github.com/goccy/linuxwasm2go/p106.Fn3539
func Fn3539(*base.Module, int64, int64, int32) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3659 github.com/goccy/linuxwasm2go/p89.Fn3659
func Fn3659(*base.Module, int64, int32) int32
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3694 github.com/goccy/linuxwasm2go/p113.Fn3694
func Fn3694(*base.Module, int64, int64, int32) int64
//go:linkname Fn3701 github.com/goccy/linuxwasm2go/p64.Fn3701
func Fn3701(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p56.Fn3705
func Fn3705(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3737 github.com/goccy/linuxwasm2go/p91.Fn3737
func Fn3737(*base.Module, int64, int64, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3748 github.com/goccy/linuxwasm2go/p96.Fn3748
func Fn3748(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3757 github.com/goccy/linuxwasm2go/p38.Fn3757
func Fn3757(*base.Module, int64, int64, int64) int64
//go:linkname Fn3761 github.com/goccy/linuxwasm2go/p115.Fn3761
func Fn3761(*base.Module, int64, int64)
//go:linkname Fn3763 github.com/goccy/linuxwasm2go/p72.Fn3763
func Fn3763(*base.Module, int64, int64) int64
//go:linkname Fn3788 github.com/goccy/linuxwasm2go/p87.Fn3788
func Fn3788(*base.Module, int64) int32
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p80.Fn3897
func Fn3897(*base.Module, int64, int32, int64) int32
//go:linkname Fn3942 github.com/goccy/linuxwasm2go/p27.Fn3942
func Fn3942(*base.Module, int64, int64, int32) int64
//go:linkname Fn3982 github.com/goccy/linuxwasm2go/p95.Fn3982
func Fn3982(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn3987 github.com/goccy/linuxwasm2go/p93.Fn3987
func Fn3987(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p94.Fn4021
func Fn4021(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4053 github.com/goccy/linuxwasm2go/p113.Fn4053
func Fn4053(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4060 github.com/goccy/linuxwasm2go/p81.Fn4060
func Fn4060(*base.Module, int64) int64
//go:linkname Fn4093 github.com/goccy/linuxwasm2go/p97.Fn4093
func Fn4093(*base.Module, int64)
//go:linkname Fn4097 github.com/goccy/linuxwasm2go/p108.Fn4097
func Fn4097(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4109 github.com/goccy/linuxwasm2go/p95.Fn4109
func Fn4109(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p114.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4123 github.com/goccy/linuxwasm2go/p86.Fn4123
func Fn4123(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4342 github.com/goccy/linuxwasm2go/p72.Fn4342
func Fn4342(*base.Module, int64, int64, int64) int32
//go:linkname Fn4348 github.com/goccy/linuxwasm2go/p76.Fn4348
func Fn4348(*base.Module, int64, int64, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p82.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p89.Fn4496
func Fn4496(*base.Module, int64) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4662 github.com/goccy/linuxwasm2go/p110.Fn4662
func Fn4662(*base.Module, int64, int32)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4674 github.com/goccy/linuxwasm2go/p105.Fn4674
func Fn4674(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn4745 github.com/goccy/linuxwasm2go/p110.Fn4745
func Fn4745(*base.Module, int64)
//go:linkname Fn4748 github.com/goccy/linuxwasm2go/p63.Fn4748
func Fn4748(*base.Module, int64)
//go:linkname Fn4753 github.com/goccy/linuxwasm2go/p103.Fn4753
func Fn4753(*base.Module, int64, int64)
//go:linkname Fn4766 github.com/goccy/linuxwasm2go/p81.Fn4766
func Fn4766(*base.Module, int64, int64)
//go:linkname Fn4819 github.com/goccy/linuxwasm2go/p34.Fn4819
func Fn4819(*base.Module, int32, int64, int32, int64, int64, int64) int32
//go:linkname Fn4935 github.com/goccy/linuxwasm2go/p94.Fn4935
func Fn4935(*base.Module, int64, int64)
//go:linkname Fn5038 github.com/goccy/linuxwasm2go/p74.Fn5038
func Fn5038(*base.Module, int64, int64) int32
//go:linkname Fn5042 github.com/goccy/linuxwasm2go/p92.Fn5042
func Fn5042(*base.Module, int64, int64, int64)
//go:linkname Fn5048 github.com/goccy/linuxwasm2go/p68.Fn5048
func Fn5048(*base.Module, int64, int64, int64)
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p69.Fn5081
func Fn5081(*base.Module, int64, int32)
//go:linkname Fn5123 github.com/goccy/linuxwasm2go/p96.Fn5123
func Fn5123(*base.Module, int64, int64)
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p112.Fn5418
func Fn5418(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5433 github.com/goccy/linuxwasm2go/p112.Fn5433
func Fn5433(*base.Module, int64)
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5473 github.com/goccy/linuxwasm2go/p113.Fn5473
func Fn5473(*base.Module, int64, int64) int64
//go:linkname Fn5474 github.com/goccy/linuxwasm2go/p114.Fn5474
func Fn5474(*base.Module, int64)
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p91.Fn5620
func Fn5620(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5716 github.com/goccy/linuxwasm2go/p91.Fn5716
func Fn5716(*base.Module, int64, int64) int32
//go:linkname Fn5723 github.com/goccy/linuxwasm2go/p80.Fn5723
func Fn5723(*base.Module, int64, int64, int32) int32
//go:linkname Fn5737 github.com/goccy/linuxwasm2go/p44.Fn5737
func Fn5737(*base.Module, int64, int64, int64) int32
//go:linkname Fn5773 github.com/goccy/linuxwasm2go/p111.Fn5773
func Fn5773(*base.Module, int64, int64) int32
//go:linkname Fn5779 github.com/goccy/linuxwasm2go/p14.Fn5779
func Fn5779(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p89.Fn5958
func Fn5958(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6026 github.com/goccy/linuxwasm2go/p86.Fn6026
func Fn6026(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6034 github.com/goccy/linuxwasm2go/p92.Fn6034
func Fn6034(*base.Module, int64, int64, int64) int32
//go:linkname Fn6035 github.com/goccy/linuxwasm2go/p3.Fn6035
func Fn6035(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6509 github.com/goccy/linuxwasm2go/p25.Fn6509
func Fn6509(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6634 github.com/goccy/linuxwasm2go/p47.Fn6634
func Fn6634(*base.Module, int64, int32)
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p47.Fn6879
func Fn6879(*base.Module, int64) int32
//go:linkname Fn6885 github.com/goccy/linuxwasm2go/p114.Fn6885
func Fn6885(*base.Module, int64) int32
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p114.Fn6887
func Fn6887(*base.Module, int64)
//go:linkname Fn6889 github.com/goccy/linuxwasm2go/p114.Fn6889
func Fn6889(*base.Module, int64) int64
//go:linkname Fn6899 github.com/goccy/linuxwasm2go/p114.Fn6899
func Fn6899(*base.Module, int64) int64
//go:linkname Fn6901 github.com/goccy/linuxwasm2go/p111.Fn6901
func Fn6901(*base.Module, int64, int64)
//go:linkname Fn6904 github.com/goccy/linuxwasm2go/p87.Fn6904
func Fn6904(*base.Module, int64, int64)
//go:linkname Fn6905 github.com/goccy/linuxwasm2go/p113.Fn6905
func Fn6905(*base.Module, int64) int64
//go:linkname Fn6909 github.com/goccy/linuxwasm2go/p115.Fn6909
func Fn6909(*base.Module, int64) int64
//go:linkname Fn6928 github.com/goccy/linuxwasm2go/p86.Fn6928
func Fn6928(*base.Module, int64)
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p83.Fn6986
func Fn6986(*base.Module, int64, int64) int64
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p103.Fn7019
func Fn7019(*base.Module, int64, int32) int64
//go:linkname Fn7045 github.com/goccy/linuxwasm2go/p115.Fn7045
func Fn7045(*base.Module, int64) int32
//go:linkname Fn7133 github.com/goccy/linuxwasm2go/p76.Fn7133
func Fn7133(*base.Module, int64, int32, int64) int32
//go:linkname Fn7220 github.com/goccy/linuxwasm2go/p61.Fn7220
func Fn7220(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn7281 github.com/goccy/linuxwasm2go/p114.Fn7281
func Fn7281(*base.Module, int64, int32) int64
//go:linkname Fn7329 github.com/goccy/linuxwasm2go/p97.Fn7329
func Fn7329(*base.Module, int64, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7526 github.com/goccy/linuxwasm2go/p96.Fn7526
func Fn7526(*base.Module, int64)
//go:linkname Fn7527 github.com/goccy/linuxwasm2go/p112.Fn7527
func Fn7527(*base.Module, int64) int32
//go:linkname Fn7528 github.com/goccy/linuxwasm2go/p112.Fn7528
func Fn7528(*base.Module, int64, int64) int32
//go:linkname Fn7592 github.com/goccy/linuxwasm2go/p112.Fn7592
func Fn7592(*base.Module, int64)
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7754 github.com/goccy/linuxwasm2go/p114.Fn7754
func Fn7754(*base.Module, int64) int32
//go:linkname Fn7772 github.com/goccy/linuxwasm2go/p88.Fn7772
func Fn7772(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p109.Fn8087
func Fn8087(*base.Module, int64)
//go:linkname Fn8101 github.com/goccy/linuxwasm2go/p114.Fn8101
func Fn8101(*base.Module, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p103.Fn8315
func Fn8315(*base.Module, int64, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8327 github.com/goccy/linuxwasm2go/p64.Fn8327
func Fn8327(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8335 github.com/goccy/linuxwasm2go/p108.Fn8335
func Fn8335(*base.Module, int64, int64) int32
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8346 github.com/goccy/linuxwasm2go/p103.Fn8346
func Fn8346(*base.Module, int64, int32, int64) int32
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8502 github.com/goccy/linuxwasm2go/p95.Fn8502
func Fn8502(*base.Module, int64, int64) int32
//go:linkname Fn8612 github.com/goccy/linuxwasm2go/p66.Fn8612
func Fn8612(*base.Module, int64, int64) int64
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p68.Fn8653
func Fn8653(*base.Module, int64) int64
//go:linkname Fn8686 github.com/goccy/linuxwasm2go/p71.Fn8686
func Fn8686(*base.Module, int64) int64
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p113.Fn8723
func Fn8723(*base.Module, int64) int32
//go:linkname Fn8725 github.com/goccy/linuxwasm2go/p112.Fn8725
func Fn8725(*base.Module, int64)
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p111.Fn8737
func Fn8737(*base.Module, int64) int64
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8993 github.com/goccy/linuxwasm2go/p105.Fn8993
func Fn8993(*base.Module, int64)
//go:linkname Fn9016 github.com/goccy/linuxwasm2go/p114.Fn9016
func Fn9016(*base.Module, int64, int64)
//go:linkname Fn9061 github.com/goccy/linuxwasm2go/p22.Fn9061
func Fn9061(*base.Module, int64, int64) int32
//go:linkname Fn9119 github.com/goccy/linuxwasm2go/p97.Fn9119
func Fn9119(*base.Module, int64, int64, int64)
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9133 github.com/goccy/linuxwasm2go/p111.Fn9133
func Fn9133(*base.Module, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9368 github.com/goccy/linuxwasm2go/p40.Fn9368
func Fn9368(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9558 github.com/goccy/linuxwasm2go/p93.Fn9558
func Fn9558(*base.Module, int64, int64)
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9598 github.com/goccy/linuxwasm2go/p114.Fn9598
func Fn9598(*base.Module, int64)
//go:linkname Fn9604 github.com/goccy/linuxwasm2go/p113.Fn9604
func Fn9604(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn9605 github.com/goccy/linuxwasm2go/p112.Fn9605
func Fn9605(*base.Module, int64, int32)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9681 github.com/goccy/linuxwasm2go/p15.Fn9681
func Fn9681(*base.Module, int64, int32) int32
//go:linkname Fn9905 github.com/goccy/linuxwasm2go/p87.Fn9905
func Fn9905(*base.Module, int64)
//go:linkname Fn9941 github.com/goccy/linuxwasm2go/p101.Fn9941
func Fn9941(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn9945 github.com/goccy/linuxwasm2go/p112.Fn9945
func Fn9945(*base.Module, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10147 github.com/goccy/linuxwasm2go/p79.Fn10147
func Fn10147(*base.Module, int64, int32, int32) int32
//go:linkname Fn10152 github.com/goccy/linuxwasm2go/p96.Fn10152
func Fn10152(*base.Module, int64)
//go:linkname Fn10177 github.com/goccy/linuxwasm2go/p63.Fn10177
func Fn10177(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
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
//go:linkname Fn10362 github.com/goccy/linuxwasm2go/p39.Fn10362
func Fn10362(*base.Module, int64, int32) int32
//go:linkname Fn10490 github.com/goccy/linuxwasm2go/p72.Fn10490
func Fn10490(*base.Module, int64) int32
//go:linkname Fn10673 github.com/goccy/linuxwasm2go/p111.Fn10673
func Fn10673(*base.Module, int64, int64)
//go:linkname Fn10674 github.com/goccy/linuxwasm2go/p94.Fn10674
func Fn10674(*base.Module, int64)
//go:linkname Fn10772 github.com/goccy/linuxwasm2go/p114.Fn10772
func Fn10772(*base.Module, int64) int64
//go:linkname Fn10796 github.com/goccy/linuxwasm2go/p56.Fn10796
func Fn10796(*base.Module, int64, int32)
//go:linkname Fn10966 github.com/goccy/linuxwasm2go/p112.Fn10966
func Fn10966(*base.Module, int64, int32)
//go:linkname Fn10979 github.com/goccy/linuxwasm2go/p113.Fn10979
func Fn10979(*base.Module, int64, int32)
//go:linkname Fn10994 github.com/goccy/linuxwasm2go/p85.Fn10994
func Fn10994(*base.Module, int64, int32)
//go:linkname Fn11163 github.com/goccy/linuxwasm2go/p99.Fn11163
func Fn11163(*base.Module, int64, int32, int64)
//go:linkname Fn11206 github.com/goccy/linuxwasm2go/p106.Fn11206
func Fn11206(*base.Module, int64)
//go:linkname Fn11267 github.com/goccy/linuxwasm2go/p63.Fn11267
func Fn11267(*base.Module, int64, int64)
//go:linkname Fn11382 github.com/goccy/linuxwasm2go/p114.Fn11382
func Fn11382(*base.Module, int32, int64)
//go:linkname Fn11414 github.com/goccy/linuxwasm2go/p71.Fn11414
func Fn11414(*base.Module, int32, int64, int32, int32, int64) int32
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11459 github.com/goccy/linuxwasm2go/p16.Fn11459
func Fn11459(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11548 github.com/goccy/linuxwasm2go/p44.Fn11548
func Fn11548(*base.Module, int64, int64, int32)
//go:linkname Fn11551 github.com/goccy/linuxwasm2go/p108.Fn11551
func Fn11551(*base.Module, int64, int32)
//go:linkname Fn11552 github.com/goccy/linuxwasm2go/p81.Fn11552
func Fn11552(*base.Module, int64)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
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
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11620 github.com/goccy/linuxwasm2go/p95.Fn11620
func Fn11620(*base.Module, int64, int64, int32)
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p11.Fn11681
func Fn11681(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11703 github.com/goccy/linuxwasm2go/p114.Fn11703
func Fn11703(*base.Module)
//go:linkname Fn11722 github.com/goccy/linuxwasm2go/p113.Fn11722
func Fn11722(*base.Module, int64, int64, int64)
//go:linkname Fn11730 github.com/goccy/linuxwasm2go/p99.Fn11730
func Fn11730(*base.Module, int64)
//go:linkname Fn11732 github.com/goccy/linuxwasm2go/p109.Fn11732
func Fn11732(*base.Module, int64) int64
//go:linkname Fn11733 github.com/goccy/linuxwasm2go/p31.Fn11733
func Fn11733(*base.Module, int64) int32
//go:linkname Fn11735 github.com/goccy/linuxwasm2go/p86.Fn11735
func Fn11735(*base.Module, int64, int64) int32
//go:linkname Fn11736 github.com/goccy/linuxwasm2go/p101.Fn11736
func Fn11736(*base.Module, int64, int64)
//go:linkname Fn11740 github.com/goccy/linuxwasm2go/p111.Fn11740
func Fn11740(*base.Module, int64, int64) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p68.Fn11780
func Fn11780(*base.Module, int64)
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p102.Fn11784
func Fn11784(*base.Module, int64)
//go:linkname Fn11794 github.com/goccy/linuxwasm2go/p71.Fn11794
func Fn11794(*base.Module, int64, int64, int64)
//go:linkname Fn11797 github.com/goccy/linuxwasm2go/p92.Fn11797
func Fn11797(*base.Module, int64)
//go:linkname Fn11800 github.com/goccy/linuxwasm2go/p72.Fn11800
func Fn11800(*base.Module, int64)
//go:linkname Fn11838 github.com/goccy/linuxwasm2go/p29.Fn11838
func Fn11838(*base.Module, int64, int32, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11897 github.com/goccy/linuxwasm2go/p99.Fn11897
func Fn11897(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11901 github.com/goccy/linuxwasm2go/p111.Fn11901
func Fn11901(*base.Module, int64)
//go:linkname Fn11914 github.com/goccy/linuxwasm2go/p80.Fn11914
func Fn11914(*base.Module, int64)
//go:linkname Fn11915 github.com/goccy/linuxwasm2go/p55.Fn11915
func Fn11915(*base.Module, int64, int32)
//go:linkname Fn11973 github.com/goccy/linuxwasm2go/p85.Fn11973
func Fn11973(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12132 github.com/goccy/linuxwasm2go/p56.Fn12132
func Fn12132(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p94.Fn12292
func Fn12292(*base.Module, int64, int32)
//go:linkname Fn12297 github.com/goccy/linuxwasm2go/p43.Fn12297
func Fn12297(*base.Module, int64, int64) int32
//go:linkname Fn12460 github.com/goccy/linuxwasm2go/p90.Fn12460
func Fn12460(*base.Module, int64, int64)
//go:linkname Fn12462 github.com/goccy/linuxwasm2go/p85.Fn12462
func Fn12462(*base.Module, int64)
//go:linkname Fn12530 github.com/goccy/linuxwasm2go/p112.Fn12530
func Fn12530(*base.Module, int64)
//go:linkname Fn12531 github.com/goccy/linuxwasm2go/p113.Fn12531
func Fn12531(*base.Module, int64)
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p110.Fn12590
func Fn12590(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn12591 github.com/goccy/linuxwasm2go/p79.Fn12591
func Fn12591(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12660 github.com/goccy/linuxwasm2go/p94.Fn12660
func Fn12660(*base.Module, int64, int64) int32
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12676 github.com/goccy/linuxwasm2go/p96.Fn12676
func Fn12676(*base.Module, int64, int32, int64) int32
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12739 github.com/goccy/linuxwasm2go/p83.Fn12739
func Fn12739(*base.Module, int64, int64)
//go:linkname Fn12834 github.com/goccy/linuxwasm2go/p79.Fn12834
func Fn12834(*base.Module, int64, int32) int64
//go:linkname Fn12859 github.com/goccy/linuxwasm2go/p26.Fn12859
func Fn12859(*base.Module, int64, int64, int32) int32
//go:linkname Fn12884 github.com/goccy/linuxwasm2go/p47.Fn12884
func Fn12884(*base.Module, int64, int64) int32
//go:linkname Fn12896 github.com/goccy/linuxwasm2go/p81.Fn12896
func Fn12896(*base.Module, int64, int64) int32
//go:linkname Fn12903 github.com/goccy/linuxwasm2go/p98.Fn12903
func Fn12903(*base.Module, int64, int64)
//go:linkname Fn12907 github.com/goccy/linuxwasm2go/p98.Fn12907
func Fn12907(*base.Module, int64, int64)
//go:linkname Fn12996 github.com/goccy/linuxwasm2go/p72.Fn12996
func Fn12996(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn13522 github.com/goccy/linuxwasm2go/p23.Fn13522
func Fn13522(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn13556 github.com/goccy/linuxwasm2go/p76.Fn13556
func Fn13556(*base.Module, int64)
//go:linkname Fn13763 github.com/goccy/linuxwasm2go/p98.Fn13763
func Fn13763(*base.Module, int64) int64
//go:linkname Fn13765 github.com/goccy/linuxwasm2go/p96.Fn13765
func Fn13765(*base.Module, int64) int64
//go:linkname Fn13960 github.com/goccy/linuxwasm2go/p84.Fn13960
func Fn13960(*base.Module, int64, int32, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14068 github.com/goccy/linuxwasm2go/p86.Fn14068
func Fn14068(*base.Module, int64, int32) int64
//go:linkname Fn14087 github.com/goccy/linuxwasm2go/p54.Fn14087
func Fn14087(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p104.Fn14091
func Fn14091(*base.Module, int64)
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p21.Fn14105
func Fn14105(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p114.Fn14119
func Fn14119(*base.Module, int64)
//go:linkname Fn14414 github.com/goccy/linuxwasm2go/p111.Fn14414
func Fn14414(*base.Module, int64, int32, int32)
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p98.Fn14437
func Fn14437(*base.Module, int64, int64, int64)
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p61.Fn14464
func Fn14464(*base.Module, int64)
//go:linkname Fn14483 github.com/goccy/linuxwasm2go/p93.Fn14483
func Fn14483(*base.Module, int64, int32)
//go:linkname Fn14486 github.com/goccy/linuxwasm2go/p102.Fn14486
func Fn14486(*base.Module, int64)
//go:linkname Fn14487 github.com/goccy/linuxwasm2go/p68.Fn14487
func Fn14487(*base.Module, int64)
//go:linkname Fn14488 github.com/goccy/linuxwasm2go/p111.Fn14488
func Fn14488(*base.Module, int64, int32)
//go:linkname Fn14489 github.com/goccy/linuxwasm2go/p109.Fn14489
func Fn14489(*base.Module, int64)
//go:linkname Fn14491 github.com/goccy/linuxwasm2go/p64.Fn14491
func Fn14491(*base.Module, int64)
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p101.Fn14519
func Fn14519(*base.Module, int32, int64, int64)
//go:linkname Fn14520 github.com/goccy/linuxwasm2go/p69.Fn14520
func Fn14520(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p115.Fn14522
func Fn14522(*base.Module, int32, int64)
//go:linkname Fn14526 github.com/goccy/linuxwasm2go/p56.Fn14526
func Fn14526(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn15201 github.com/goccy/linuxwasm2go/p115.Fn15201
func Fn15201(*base.Module, int64) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15234 github.com/goccy/linuxwasm2go/p76.Fn15234
func Fn15234(*base.Module, int64, int32)
//go:linkname Fn15326 github.com/goccy/linuxwasm2go/p72.Fn15326
func Fn15326(*base.Module, int64, int64) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15373 github.com/goccy/linuxwasm2go/p103.Fn15373
func Fn15373(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15566 github.com/goccy/linuxwasm2go/p94.Fn15566
func Fn15566(*base.Module, int64)
//go:linkname Fn15667 github.com/goccy/linuxwasm2go/p54.Fn15667
func Fn15667(*base.Module, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15726 github.com/goccy/linuxwasm2go/p101.Fn15726
func Fn15726(*base.Module, int64, int64, int64) int32
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p110.Fn15740
func Fn15740(*base.Module, int64)
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p86.Fn15782
func Fn15782(*base.Module, int64) int64
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p112.Fn15803
func Fn15803(*base.Module, int64, int64) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15845 github.com/goccy/linuxwasm2go/p70.Fn15845
func Fn15845(*base.Module, int64, int64, int64) int64
//go:linkname Fn15846 github.com/goccy/linuxwasm2go/p70.Fn15846
func Fn15846(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15878 github.com/goccy/linuxwasm2go/p109.Fn15878
func Fn15878(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn17021 github.com/goccy/linuxwasm2go/p73.Fn17021
func Fn17021(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
