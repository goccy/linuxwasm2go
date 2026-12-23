//go:build !(linux || darwin) || !arm64 && !amd64

package p110

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn158 github.com/goccy/linuxwasm2go/p113.Fn158
func Fn158(*base.Module) int64
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn168 github.com/goccy/linuxwasm2go/p114.Fn168
func Fn168(*base.Module)
//go:linkname Fn195 github.com/goccy/linuxwasm2go/p111.Fn195
func Fn195(*base.Module, int64, int64)
//go:linkname Fn211 github.com/goccy/linuxwasm2go/p34.Fn211
func Fn211(*base.Module, int32)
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
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn245 github.com/goccy/linuxwasm2go/p21.Fn245
func Fn245(*base.Module, int32)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p114.Fn278
func Fn278(*base.Module, int64)
//go:linkname Fn284 github.com/goccy/linuxwasm2go/p101.Fn284
func Fn284(*base.Module, int64, int32) int64
//go:linkname Fn295 github.com/goccy/linuxwasm2go/p44.Fn295
func Fn295(*base.Module, int64) int32
//go:linkname Fn318 github.com/goccy/linuxwasm2go/p114.Fn318
func Fn318(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn370 github.com/goccy/linuxwasm2go/p72.Fn370
func Fn370(*base.Module, int32)
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p112.Fn427
func Fn427(*base.Module, int64, int64, int32) int32
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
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
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn621 github.com/goccy/linuxwasm2go/p103.Fn621
func Fn621(*base.Module, int64, int64)
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn688 github.com/goccy/linuxwasm2go/p113.Fn688
func Fn688(*base.Module, int64, int32) int64
//go:linkname Fn693 github.com/goccy/linuxwasm2go/p111.Fn693
func Fn693(*base.Module, int64) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn752 github.com/goccy/linuxwasm2go/p108.Fn752
func Fn752(*base.Module, int64, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p114.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn809 github.com/goccy/linuxwasm2go/p108.Fn809
func Fn809(*base.Module, int64, int64) int32
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p112.Fn810
func Fn810(*base.Module, int64, int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p80.Fn867
func Fn867(*base.Module, int64, int32) int64
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
//go:linkname Fn886 github.com/goccy/linuxwasm2go/p115.Fn886
func Fn886(*base.Module, int64)
//go:linkname Fn890 github.com/goccy/linuxwasm2go/p85.Fn890
func Fn890(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn897 github.com/goccy/linuxwasm2go/p112.Fn897
func Fn897(*base.Module, int64)
//go:linkname Fn902 github.com/goccy/linuxwasm2go/p114.Fn902
func Fn902(*base.Module, int64, int64, int32)
//go:linkname Fn903 github.com/goccy/linuxwasm2go/p107.Fn903
func Fn903(*base.Module, int64, int64, int32)
//go:linkname Fn905 github.com/goccy/linuxwasm2go/p103.Fn905
func Fn905(*base.Module, int64, int64)
//go:linkname Fn906 github.com/goccy/linuxwasm2go/p82.Fn906
func Fn906(*base.Module, int64, int32) int64
//go:linkname Fn912 github.com/goccy/linuxwasm2go/p83.Fn912
func Fn912(*base.Module, int64, int32)
//go:linkname Fn920 github.com/goccy/linuxwasm2go/p97.Fn920
func Fn920(*base.Module, int64, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn922 github.com/goccy/linuxwasm2go/p108.Fn922
func Fn922(*base.Module, int64, int64) int32
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p56.Fn1014
func Fn1014(*base.Module, int64)
//go:linkname Fn1019 github.com/goccy/linuxwasm2go/p62.Fn1019
func Fn1019(*base.Module, int64, int32)
//go:linkname Fn1021 github.com/goccy/linuxwasm2go/p77.Fn1021
func Fn1021(*base.Module, int64, int32)
//go:linkname Fn1072 github.com/goccy/linuxwasm2go/p18.Fn1072
func Fn1072(*base.Module, int32)
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1088 github.com/goccy/linuxwasm2go/p79.Fn1088
func Fn1088(*base.Module, int64, int32) int32
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p73.Fn1131
func Fn1131(*base.Module, int64, int32)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p81.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1159 github.com/goccy/linuxwasm2go/p93.Fn1159
func Fn1159(*base.Module, int64) int64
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
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p109.Fn1239
func Fn1239(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1277 github.com/goccy/linuxwasm2go/p57.Fn1277
func Fn1277(*base.Module, int64, int32, int32, int32, int64, int32)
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
//go:linkname Fn1325 github.com/goccy/linuxwasm2go/p112.Fn1325
func Fn1325(*base.Module, int64)
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p33.Fn1333
func Fn1333(*base.Module, int64, int32, int64) int32
//go:linkname Fn1336 github.com/goccy/linuxwasm2go/p90.Fn1336
func Fn1336(*base.Module)
//go:linkname Fn1337 github.com/goccy/linuxwasm2go/p113.Fn1337
func Fn1337(*base.Module) int32
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p102.Fn1338
func Fn1338(*base.Module)
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p114.Fn1339
func Fn1339(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p113.Fn1347
func Fn1347(*base.Module, int64) int32
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1360 github.com/goccy/linuxwasm2go/p99.Fn1360
func Fn1360(*base.Module, int64)
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p114.Fn1361
func Fn1361(*base.Module, int64)
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p109.Fn1367
func Fn1367(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1369 github.com/goccy/linuxwasm2go/p114.Fn1369
func Fn1369(*base.Module, int64)
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p114.Fn1371
func Fn1371(*base.Module, int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p114.Fn1374
func Fn1374(*base.Module, int64, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p86.Fn1419
func Fn1419(*base.Module, int64)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p58.Fn1421
func Fn1421(*base.Module, int32, int64, int64) int32
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p41.Fn1439
func Fn1439(*base.Module, int64)
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p114.Fn1445
func Fn1445(*base.Module, int64, int64)
//go:linkname Fn1447 github.com/goccy/linuxwasm2go/p108.Fn1447
func Fn1447(*base.Module, int32, int64)
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p112.Fn1452
func Fn1452(*base.Module)
//go:linkname Fn1453 github.com/goccy/linuxwasm2go/p112.Fn1453
func Fn1453(*base.Module)
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1482 github.com/goccy/linuxwasm2go/p113.Fn1482
func Fn1482(*base.Module, int64, int64, int64) int32
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p97.Fn1502
func Fn1502(*base.Module, int32, int64) int32
//go:linkname Fn1510 github.com/goccy/linuxwasm2go/p33.Fn1510
func Fn1510(*base.Module, int32, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1560 github.com/goccy/linuxwasm2go/p90.Fn1560
func Fn1560(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p101.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1564 github.com/goccy/linuxwasm2go/p66.Fn1564
func Fn1564(*base.Module, int64, int32) int32
//go:linkname Fn1574 github.com/goccy/linuxwasm2go/p81.Fn1574
func Fn1574(*base.Module, int64)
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
//go:linkname Fn1670 github.com/goccy/linuxwasm2go/p93.Fn1670
func Fn1670(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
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
//go:linkname Fn1725 github.com/goccy/linuxwasm2go/p96.Fn1725
func Fn1725(*base.Module, int64) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p111.Fn1728
func Fn1728(*base.Module, int64) int32
//go:linkname Fn1748 github.com/goccy/linuxwasm2go/p112.Fn1748
func Fn1748(*base.Module, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p89.Fn1762
func Fn1762(*base.Module, int64, int32) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1787 github.com/goccy/linuxwasm2go/p114.Fn1787
func Fn1787(*base.Module, int64, int32) int64
//go:linkname Fn1789 github.com/goccy/linuxwasm2go/p94.Fn1789
func Fn1789(*base.Module, int64)
//go:linkname Fn1792 github.com/goccy/linuxwasm2go/p89.Fn1792
func Fn1792(*base.Module)
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p58.Fn1794
func Fn1794(*base.Module, int32)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p83.Fn1797
func Fn1797(*base.Module, int64)
//go:linkname Fn1798 github.com/goccy/linuxwasm2go/p97.Fn1798
func Fn1798(*base.Module, int64)
//go:linkname Fn1820 github.com/goccy/linuxwasm2go/p57.Fn1820
func Fn1820(*base.Module, int32)
//go:linkname Fn1937 github.com/goccy/linuxwasm2go/p71.Fn1937
func Fn1937(*base.Module, int32, int32, int64) int32
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p83.Fn1965
func Fn1965(*base.Module, int64, int64, int32) int32
//go:linkname Fn1967 github.com/goccy/linuxwasm2go/p96.Fn1967
func Fn1967(*base.Module, int64, int64)
//go:linkname Fn1974 github.com/goccy/linuxwasm2go/p108.Fn1974
func Fn1974(*base.Module, int64)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p112.Fn1988
func Fn1988(*base.Module) int32
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p98.Fn1995
func Fn1995(*base.Module)
//go:linkname Fn2018 github.com/goccy/linuxwasm2go/p109.Fn2018
func Fn2018(*base.Module, int64)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p57.Fn2073
func Fn2073(*base.Module, int32)
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p106.Fn2221
func Fn2221(*base.Module, int64)
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p108.Fn2318
func Fn2318(*base.Module, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2343 github.com/goccy/linuxwasm2go/p34.Fn2343
func Fn2343(*base.Module, int64, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2414 github.com/goccy/linuxwasm2go/p11.Fn2414
func Fn2414(*base.Module, int64, int64) int64
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p114.Fn2456
func Fn2456(*base.Module, int32)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2475 github.com/goccy/linuxwasm2go/p89.Fn2475
func Fn2475(*base.Module, int64, int64, int64) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p108.Fn2481
func Fn2481(*base.Module, int64, int32)
//go:linkname Fn2537 github.com/goccy/linuxwasm2go/p60.Fn2537
func Fn2537(*base.Module, int64) int32
//go:linkname Fn2543 github.com/goccy/linuxwasm2go/p49.Fn2543
func Fn2543(*base.Module, int64, int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2678 github.com/goccy/linuxwasm2go/p57.Fn2678
func Fn2678(*base.Module, int64, int32, int64) int32
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2909 github.com/goccy/linuxwasm2go/p29.Fn2909
func Fn2909(*base.Module, int32, int64, int32)
//go:linkname Fn2913 github.com/goccy/linuxwasm2go/p107.Fn2913
func Fn2913(*base.Module, int64, int64, int64) int64
//go:linkname Fn2914 github.com/goccy/linuxwasm2go/p101.Fn2914
func Fn2914(*base.Module, int64, int64, int64) int64
//go:linkname Fn2949 github.com/goccy/linuxwasm2go/p90.Fn2949
func Fn2949(*base.Module, int64, int64, int32) int32
//go:linkname Fn2974 github.com/goccy/linuxwasm2go/p25.Fn2974
func Fn2974(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn2979 github.com/goccy/linuxwasm2go/p72.Fn2979
func Fn2979(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3015 github.com/goccy/linuxwasm2go/p96.Fn3015
func Fn3015(*base.Module, int64, int64, int64) int32
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p43.Fn3052
func Fn3052(*base.Module, int64, int64)
//go:linkname Fn3053 github.com/goccy/linuxwasm2go/p108.Fn3053
func Fn3053(*base.Module, int64)
//go:linkname Fn3119 github.com/goccy/linuxwasm2go/p97.Fn3119
func Fn3119(*base.Module, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p109.Fn3189
func Fn3189(*base.Module, int64, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p76.Fn3255
func Fn3255(*base.Module, int64, int64, int32) int64
//go:linkname Fn3261 github.com/goccy/linuxwasm2go/p84.Fn3261
func Fn3261(*base.Module, int64, int64, int64)
//go:linkname Fn3262 github.com/goccy/linuxwasm2go/p45.Fn3262
func Fn3262(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3406 github.com/goccy/linuxwasm2go/p80.Fn3406
func Fn3406(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3480 github.com/goccy/linuxwasm2go/p88.Fn3480
func Fn3480(*base.Module, int64, int32, int64)
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p104.Fn3513
func Fn3513(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3668 github.com/goccy/linuxwasm2go/p50.Fn3668
func Fn3668(*base.Module, int64, int64) int32
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3736 github.com/goccy/linuxwasm2go/p101.Fn3736
func Fn3736(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3737 github.com/goccy/linuxwasm2go/p91.Fn3737
func Fn3737(*base.Module, int64, int64, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3825 github.com/goccy/linuxwasm2go/p6.Fn3825
func Fn3825(*base.Module, int64) int32
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3886 github.com/goccy/linuxwasm2go/p80.Fn3886
func Fn3886(*base.Module, int64, int64, int32) int32
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn3990 github.com/goccy/linuxwasm2go/p107.Fn3990
func Fn3990(*base.Module, int64, int32, int32)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4018 github.com/goccy/linuxwasm2go/p66.Fn4018
func Fn4018(*base.Module, int64) int64
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p94.Fn4021
func Fn4021(*base.Module, int64)
//go:linkname Fn4027 github.com/goccy/linuxwasm2go/p94.Fn4027
func Fn4027(*base.Module, int64)
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p73.Fn4037
func Fn4037(*base.Module, int64, int64, int64)
//go:linkname Fn4044 github.com/goccy/linuxwasm2go/p112.Fn4044
func Fn4044(*base.Module, int64, int64) int32
//go:linkname Fn4053 github.com/goccy/linuxwasm2go/p113.Fn4053
func Fn4053(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4093 github.com/goccy/linuxwasm2go/p97.Fn4093
func Fn4093(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4109 github.com/goccy/linuxwasm2go/p95.Fn4109
func Fn4109(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4111 github.com/goccy/linuxwasm2go/p101.Fn4111
func Fn4111(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p114.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4148 github.com/goccy/linuxwasm2go/p72.Fn4148
func Fn4148(*base.Module, int64, int64, int64) int32
//go:linkname Fn4150 github.com/goccy/linuxwasm2go/p75.Fn4150
func Fn4150(*base.Module, int64, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p114.Fn4175
func Fn4175(*base.Module, int32) int32
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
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
//go:linkname Fn4246 github.com/goccy/linuxwasm2go/p51.Fn4246
func Fn4246(*base.Module, int64, int32) int32
//go:linkname Fn4254 github.com/goccy/linuxwasm2go/p65.Fn4254
func Fn4254(*base.Module, int32, int64, int32) int64
//go:linkname Fn4269 github.com/goccy/linuxwasm2go/p106.Fn4269
func Fn4269(*base.Module, int64)
//go:linkname Fn4314 github.com/goccy/linuxwasm2go/p80.Fn4314
func Fn4314(*base.Module, int64, int64, int64)
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4372 github.com/goccy/linuxwasm2go/p31.Fn4372
func Fn4372(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4462 github.com/goccy/linuxwasm2go/p113.Fn4462
func Fn4462(*base.Module, int64, int32) int32
//go:linkname Fn4471 github.com/goccy/linuxwasm2go/p64.Fn4471
func Fn4471(*base.Module, int64, int32) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p89.Fn4496
func Fn4496(*base.Module, int64) int32
//go:linkname Fn4505 github.com/goccy/linuxwasm2go/p111.Fn4505
func Fn4505(*base.Module, int64, int32) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p74.Fn4555
func Fn4555(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4562 github.com/goccy/linuxwasm2go/p85.Fn4562
func Fn4562(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4624 github.com/goccy/linuxwasm2go/p112.Fn4624
func Fn4624(*base.Module, int64, int64) int32
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p66.Fn4873
func Fn4873(*base.Module, int64)
//go:linkname Fn4909 github.com/goccy/linuxwasm2go/p98.Fn4909
func Fn4909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4910 github.com/goccy/linuxwasm2go/p28.Fn4910
func Fn4910(*base.Module, int64) int32
//go:linkname Fn4979 github.com/goccy/linuxwasm2go/p84.Fn4979
func Fn4979(*base.Module, int64, int64, int64) int32
//go:linkname Fn5042 github.com/goccy/linuxwasm2go/p92.Fn5042
func Fn5042(*base.Module, int64, int64, int64)
//go:linkname Fn5048 github.com/goccy/linuxwasm2go/p68.Fn5048
func Fn5048(*base.Module, int64, int64, int64)
//go:linkname Fn5059 github.com/goccy/linuxwasm2go/p101.Fn5059
func Fn5059(*base.Module, int64) int32
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p69.Fn5081
func Fn5081(*base.Module, int64, int32)
//go:linkname Fn5153 github.com/goccy/linuxwasm2go/p107.Fn5153
func Fn5153(*base.Module, int64, int64, int64) int32
//go:linkname Fn5243 github.com/goccy/linuxwasm2go/p84.Fn5243
func Fn5243(*base.Module, int64, int64, int64) int32
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5252 github.com/goccy/linuxwasm2go/p108.Fn5252
func Fn5252(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn5258 github.com/goccy/linuxwasm2go/p80.Fn5258
func Fn5258(*base.Module, int64, int64)
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5340 github.com/goccy/linuxwasm2go/p70.Fn5340
func Fn5340(*base.Module, int64)
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5433 github.com/goccy/linuxwasm2go/p112.Fn5433
func Fn5433(*base.Module, int64)
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5443 github.com/goccy/linuxwasm2go/p66.Fn5443
func Fn5443(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5459 github.com/goccy/linuxwasm2go/p104.Fn5459
func Fn5459(*base.Module, int64, int64, int32, int32, int32, int64, int64, int64) int64
//go:linkname Fn5473 github.com/goccy/linuxwasm2go/p113.Fn5473
func Fn5473(*base.Module, int64, int64) int64
//go:linkname Fn5474 github.com/goccy/linuxwasm2go/p114.Fn5474
func Fn5474(*base.Module, int64)
//go:linkname Fn5477 github.com/goccy/linuxwasm2go/p114.Fn5477
func Fn5477(*base.Module, int64)
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5502 github.com/goccy/linuxwasm2go/p103.Fn5502
func Fn5502(*base.Module, int64, int64)
//go:linkname Fn5505 github.com/goccy/linuxwasm2go/p85.Fn5505
func Fn5505(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn5746 github.com/goccy/linuxwasm2go/p3.Fn5746
func Fn5746(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5936 github.com/goccy/linuxwasm2go/p104.Fn5936
func Fn5936(*base.Module, int64, int32, int64) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p113.Fn6472
func Fn6472(*base.Module, int64, int32) int32
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p97.Fn6551
func Fn6551(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6649 github.com/goccy/linuxwasm2go/p25.Fn6649
func Fn6649(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn6706 github.com/goccy/linuxwasm2go/p57.Fn6706
func Fn6706(*base.Module, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p47.Fn6879
func Fn6879(*base.Module, int64) int32
//go:linkname Fn6904 github.com/goccy/linuxwasm2go/p87.Fn6904
func Fn6904(*base.Module, int64, int64)
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p83.Fn6986
func Fn6986(*base.Module, int64, int64) int64
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p103.Fn7019
func Fn7019(*base.Module, int64, int32) int64
//go:linkname Fn7274 github.com/goccy/linuxwasm2go/p93.Fn7274
func Fn7274(*base.Module, int64, int64)
//go:linkname Fn7275 github.com/goccy/linuxwasm2go/p81.Fn7275
func Fn7275(*base.Module, int64, int64)
//go:linkname Fn7278 github.com/goccy/linuxwasm2go/p113.Fn7278
func Fn7278(*base.Module, int64, int64)
//go:linkname Fn7283 github.com/goccy/linuxwasm2go/p78.Fn7283
func Fn7283(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p105.Fn7392
func Fn7392(*base.Module, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7550 github.com/goccy/linuxwasm2go/p111.Fn7550
func Fn7550(*base.Module, int64)
//go:linkname Fn7551 github.com/goccy/linuxwasm2go/p111.Fn7551
func Fn7551(*base.Module, int64)
//go:linkname Fn7552 github.com/goccy/linuxwasm2go/p112.Fn7552
func Fn7552(*base.Module, int64, int32, int64) int32
//go:linkname Fn7567 github.com/goccy/linuxwasm2go/p112.Fn7567
func Fn7567(*base.Module, int64) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7619 github.com/goccy/linuxwasm2go/p113.Fn7619
func Fn7619(*base.Module, int64)
//go:linkname Fn7774 github.com/goccy/linuxwasm2go/p108.Fn7774
func Fn7774(*base.Module, int64, int32)
//go:linkname Fn7802 github.com/goccy/linuxwasm2go/p107.Fn7802
func Fn7802(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p109.Fn7821
func Fn7821(*base.Module, int64) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7986 github.com/goccy/linuxwasm2go/p64.Fn7986
func Fn7986(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8223 github.com/goccy/linuxwasm2go/p107.Fn8223
func Fn8223(*base.Module, int64, int32, int32)
//go:linkname Fn8236 github.com/goccy/linuxwasm2go/p52.Fn8236
func Fn8236(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8253 github.com/goccy/linuxwasm2go/p105.Fn8253
func Fn8253(*base.Module, int64, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p107.Fn8254
func Fn8254(*base.Module, int64, int64)
//go:linkname Fn8255 github.com/goccy/linuxwasm2go/p103.Fn8255
func Fn8255(*base.Module, int64, int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8293 github.com/goccy/linuxwasm2go/p108.Fn8293
func Fn8293(*base.Module, int64, int64)
//go:linkname Fn8294 github.com/goccy/linuxwasm2go/p109.Fn8294
func Fn8294(*base.Module, int64)
//go:linkname Fn8295 github.com/goccy/linuxwasm2go/p79.Fn8295
func Fn8295(*base.Module, int64)
//go:linkname Fn8296 github.com/goccy/linuxwasm2go/p79.Fn8296
func Fn8296(*base.Module, int64) int64
//go:linkname Fn8297 github.com/goccy/linuxwasm2go/p104.Fn8297
func Fn8297(*base.Module, int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p60.Fn8299
func Fn8299(*base.Module, int64, int64) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
//go:linkname Fn8327 github.com/goccy/linuxwasm2go/p64.Fn8327
func Fn8327(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8346 github.com/goccy/linuxwasm2go/p103.Fn8346
func Fn8346(*base.Module, int64, int32, int64) int32
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p111.Fn8347
func Fn8347(*base.Module, int64, int32, int64) int32
//go:linkname Fn8381 github.com/goccy/linuxwasm2go/p92.Fn8381
func Fn8381(*base.Module, int64, int64, int64) int32
//go:linkname Fn8390 github.com/goccy/linuxwasm2go/p65.Fn8390
func Fn8390(*base.Module, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8449 github.com/goccy/linuxwasm2go/p92.Fn8449
func Fn8449(*base.Module, int64) int64
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8488 github.com/goccy/linuxwasm2go/p72.Fn8488
func Fn8488(*base.Module, int64)
//go:linkname Fn8503 github.com/goccy/linuxwasm2go/p49.Fn8503
func Fn8503(*base.Module, int64, int64) int32
//go:linkname Fn8571 github.com/goccy/linuxwasm2go/p78.Fn8571
func Fn8571(*base.Module, int64) int32
//go:linkname Fn8572 github.com/goccy/linuxwasm2go/p113.Fn8572
func Fn8572(*base.Module, int64)
//go:linkname Fn8713 github.com/goccy/linuxwasm2go/p107.Fn8713
func Fn8713(*base.Module, int64)
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p113.Fn8723
func Fn8723(*base.Module, int64) int32
//go:linkname Fn8725 github.com/goccy/linuxwasm2go/p112.Fn8725
func Fn8725(*base.Module, int64)
//go:linkname Fn9016 github.com/goccy/linuxwasm2go/p114.Fn9016
func Fn9016(*base.Module, int64, int64)
//go:linkname Fn9057 github.com/goccy/linuxwasm2go/p114.Fn9057
func Fn9057(*base.Module, int64)
//go:linkname Fn9118 github.com/goccy/linuxwasm2go/p102.Fn9118
func Fn9118(*base.Module, int64, int32, int64) int32
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9158 github.com/goccy/linuxwasm2go/p97.Fn9158
func Fn9158(*base.Module, int64)
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9576 github.com/goccy/linuxwasm2go/p114.Fn9576
func Fn9576(*base.Module, int64, int64)
//go:linkname Fn9604 github.com/goccy/linuxwasm2go/p113.Fn9604
func Fn9604(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn9608 github.com/goccy/linuxwasm2go/p81.Fn9608
func Fn9608(*base.Module)
//go:linkname Fn9699 github.com/goccy/linuxwasm2go/p107.Fn9699
func Fn9699(*base.Module)
//go:linkname Fn9746 github.com/goccy/linuxwasm2go/p77.Fn9746
func Fn9746(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn9788 github.com/goccy/linuxwasm2go/p105.Fn9788
func Fn9788(*base.Module, int64, int64) int64
//go:linkname Fn9967 github.com/goccy/linuxwasm2go/p95.Fn9967
func Fn9967(*base.Module, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10013 github.com/goccy/linuxwasm2go/p75.Fn10013
func Fn10013(*base.Module, int64, int32) int32
//go:linkname Fn10310 github.com/goccy/linuxwasm2go/p87.Fn10310
func Fn10310(*base.Module, int64)
//go:linkname Fn10317 github.com/goccy/linuxwasm2go/p95.Fn10317
func Fn10317(*base.Module, int64, int64, int32) int32
//go:linkname Fn10321 github.com/goccy/linuxwasm2go/p108.Fn10321
func Fn10321(*base.Module, int64, int64)
//go:linkname Fn10334 github.com/goccy/linuxwasm2go/p112.Fn10334
func Fn10334(*base.Module, int64)
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p105.Fn10337
func Fn10337(*base.Module, int64)
//go:linkname Fn10340 github.com/goccy/linuxwasm2go/p85.Fn10340
func Fn10340(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10665 github.com/goccy/linuxwasm2go/p52.Fn10665
func Fn10665(*base.Module, int64, int32, int32, int32)
//go:linkname Fn10673 github.com/goccy/linuxwasm2go/p111.Fn10673
func Fn10673(*base.Module, int64, int64)
//go:linkname Fn10674 github.com/goccy/linuxwasm2go/p94.Fn10674
func Fn10674(*base.Module, int64)
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p75.Fn10688
func Fn10688(*base.Module, int64, int64)
//go:linkname Fn10752 github.com/goccy/linuxwasm2go/p77.Fn10752
func Fn10752(*base.Module, int64, int64, int32, int64)
//go:linkname Fn10793 github.com/goccy/linuxwasm2go/p77.Fn10793
func Fn10793(*base.Module, int64, int32) int32
//go:linkname Fn10962 github.com/goccy/linuxwasm2go/p114.Fn10962
func Fn10962(*base.Module, int64, int32) int64
//go:linkname Fn10980 github.com/goccy/linuxwasm2go/p74.Fn10980
func Fn10980(*base.Module, int64, int64) int32
//go:linkname Fn11095 github.com/goccy/linuxwasm2go/p102.Fn11095
func Fn11095(*base.Module, int32)
//go:linkname Fn11104 github.com/goccy/linuxwasm2go/p83.Fn11104
func Fn11104(*base.Module, int64)
//go:linkname Fn11163 github.com/goccy/linuxwasm2go/p99.Fn11163
func Fn11163(*base.Module, int64, int32, int64)
//go:linkname Fn11206 github.com/goccy/linuxwasm2go/p106.Fn11206
func Fn11206(*base.Module, int64)
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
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
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11575 github.com/goccy/linuxwasm2go/p75.Fn11575
func Fn11575(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11605 github.com/goccy/linuxwasm2go/p36.Fn11605
func Fn11605(*base.Module, int64, int64, int64, int32)
//go:linkname Fn11613 github.com/goccy/linuxwasm2go/p105.Fn11613
func Fn11613(*base.Module, int64, int32) int32
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11667 github.com/goccy/linuxwasm2go/p82.Fn11667
func Fn11667(*base.Module, int64, int64) int32
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p11.Fn11681
func Fn11681(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11709 github.com/goccy/linuxwasm2go/p111.Fn11709
func Fn11709(*base.Module, int64, int32) int64
//go:linkname Fn11727 github.com/goccy/linuxwasm2go/p96.Fn11727
func Fn11727(*base.Module, int64)
//go:linkname Fn11735 github.com/goccy/linuxwasm2go/p86.Fn11735
func Fn11735(*base.Module, int64, int64) int32
//go:linkname Fn11736 github.com/goccy/linuxwasm2go/p101.Fn11736
func Fn11736(*base.Module, int64, int64)
//go:linkname Fn11743 github.com/goccy/linuxwasm2go/p104.Fn11743
func Fn11743(*base.Module, int64) int32
//go:linkname Fn11813 github.com/goccy/linuxwasm2go/p96.Fn11813
func Fn11813(*base.Module, int64, int32, int32) int32
//go:linkname Fn11824 github.com/goccy/linuxwasm2go/p84.Fn11824
func Fn11824(*base.Module, int64, int64, int64) int32
//go:linkname Fn11828 github.com/goccy/linuxwasm2go/p113.Fn11828
func Fn11828(*base.Module, int64, int64) int32
//go:linkname Fn11834 github.com/goccy/linuxwasm2go/p36.Fn11834
func Fn11834(*base.Module, int64) int32
//go:linkname Fn11837 github.com/goccy/linuxwasm2go/p101.Fn11837
func Fn11837(*base.Module, int64, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11845 github.com/goccy/linuxwasm2go/p45.Fn11845
func Fn11845(*base.Module, int32, int64, int32, int64, int32, int32) int64
//go:linkname Fn11852 github.com/goccy/linuxwasm2go/p68.Fn11852
func Fn11852(*base.Module, int64)
//go:linkname Fn11871 github.com/goccy/linuxwasm2go/p106.Fn11871
func Fn11871(*base.Module, int64, int32) int32
//go:linkname Fn11880 github.com/goccy/linuxwasm2go/p99.Fn11880
func Fn11880(*base.Module, int64)
//go:linkname Fn11881 github.com/goccy/linuxwasm2go/p101.Fn11881
func Fn11881(*base.Module, int64, int64, int64)
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p112.Fn11884
func Fn11884(*base.Module, int64, int64) int32
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p113.Fn11892
func Fn11892(*base.Module, int64)
//go:linkname Fn11893 github.com/goccy/linuxwasm2go/p100.Fn11893
func Fn11893(*base.Module, int64)
//go:linkname Fn11896 github.com/goccy/linuxwasm2go/p90.Fn11896
func Fn11896(*base.Module, int64, int32) int64
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11908 github.com/goccy/linuxwasm2go/p114.Fn11908
func Fn11908(*base.Module, int64, int64)
//go:linkname Fn12032 github.com/goccy/linuxwasm2go/p114.Fn12032
func Fn12032(*base.Module) int32
//go:linkname Fn12036 github.com/goccy/linuxwasm2go/p97.Fn12036
func Fn12036(*base.Module, int64)
//go:linkname Fn12096 github.com/goccy/linuxwasm2go/p73.Fn12096
func Fn12096(*base.Module, int64, int32, int64) int32
//go:linkname Fn12099 github.com/goccy/linuxwasm2go/p81.Fn12099
func Fn12099(*base.Module, int64, int32, int64) int32
//go:linkname Fn12267 github.com/goccy/linuxwasm2go/p113.Fn12267
func Fn12267(*base.Module, int64, int32, int64) int32
//go:linkname Fn12530 github.com/goccy/linuxwasm2go/p112.Fn12530
func Fn12530(*base.Module, int64)
//go:linkname Fn12531 github.com/goccy/linuxwasm2go/p113.Fn12531
func Fn12531(*base.Module, int64)
//go:linkname Fn12548 github.com/goccy/linuxwasm2go/p52.Fn12548
func Fn12548(*base.Module, int64)
//go:linkname Fn12551 github.com/goccy/linuxwasm2go/p111.Fn12551
func Fn12551(*base.Module, int64, int32)
//go:linkname Fn12585 github.com/goccy/linuxwasm2go/p61.Fn12585
func Fn12585(*base.Module, int64, int32, int64) int64
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12675 github.com/goccy/linuxwasm2go/p109.Fn12675
func Fn12675(*base.Module, int64, int64) int32
//go:linkname Fn12690 github.com/goccy/linuxwasm2go/p107.Fn12690
func Fn12690(*base.Module, int64, int32, int32, int64, int64, int64, int64, int64, int64)
//go:linkname Fn12691 github.com/goccy/linuxwasm2go/p108.Fn12691
func Fn12691(*base.Module, int64, int64, int64)
//go:linkname Fn12702 github.com/goccy/linuxwasm2go/p97.Fn12702
func Fn12702(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12717 github.com/goccy/linuxwasm2go/p100.Fn12717
func Fn12717(*base.Module, int64, int64) int32
//go:linkname Fn12742 github.com/goccy/linuxwasm2go/p73.Fn12742
func Fn12742(*base.Module, int32) int32
//go:linkname Fn12853 github.com/goccy/linuxwasm2go/p71.Fn12853
func Fn12853(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12862 github.com/goccy/linuxwasm2go/p71.Fn12862
func Fn12862(*base.Module, int64, int64, int64) int32
//go:linkname Fn12867 github.com/goccy/linuxwasm2go/p66.Fn12867
func Fn12867(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12893 github.com/goccy/linuxwasm2go/p105.Fn12893
func Fn12893(*base.Module, int64, int64, int32) int32
//go:linkname Fn12918 github.com/goccy/linuxwasm2go/p90.Fn12918
func Fn12918(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13040 github.com/goccy/linuxwasm2go/p100.Fn13040
func Fn13040(*base.Module, int64, int64)
//go:linkname Fn13064 github.com/goccy/linuxwasm2go/p64.Fn13064
func Fn13064(*base.Module, int64, int64, int64) int32
//go:linkname Fn13508 github.com/goccy/linuxwasm2go/p85.Fn13508
func Fn13508(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13509 github.com/goccy/linuxwasm2go/p28.Fn13509
func Fn13509(*base.Module, int64, int64, int64, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn13552 github.com/goccy/linuxwasm2go/p114.Fn13552
func Fn13552(*base.Module, int64)
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn13636 github.com/goccy/linuxwasm2go/p54.Fn13636
func Fn13636(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14320 github.com/goccy/linuxwasm2go/p39.Fn14320
func Fn14320(*base.Module, int64, int64, int64) int32
//go:linkname Fn14414 github.com/goccy/linuxwasm2go/p111.Fn14414
func Fn14414(*base.Module, int64, int32, int32)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p92.Fn14435
func Fn14435(*base.Module, int64, int64, int32) int64
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p60.Fn14440
func Fn14440(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p109.Fn14442
func Fn14442(*base.Module, int64, int64, int32)
//go:linkname Fn14443 github.com/goccy/linuxwasm2go/p97.Fn14443
func Fn14443(*base.Module, int64, int64)
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p106.Fn14448
func Fn14448(*base.Module, int64, int64, int32)
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p61.Fn14464
func Fn14464(*base.Module, int64)
//go:linkname Fn14483 github.com/goccy/linuxwasm2go/p93.Fn14483
func Fn14483(*base.Module, int64, int32)
//go:linkname Fn14485 github.com/goccy/linuxwasm2go/p103.Fn14485
func Fn14485(*base.Module, int64)
//go:linkname Fn14486 github.com/goccy/linuxwasm2go/p102.Fn14486
func Fn14486(*base.Module, int64)
//go:linkname Fn14487 github.com/goccy/linuxwasm2go/p68.Fn14487
func Fn14487(*base.Module, int64)
//go:linkname Fn14491 github.com/goccy/linuxwasm2go/p64.Fn14491
func Fn14491(*base.Module, int64)
//go:linkname Fn14493 github.com/goccy/linuxwasm2go/p95.Fn14493
func Fn14493(*base.Module, int64)
//go:linkname Fn14494 github.com/goccy/linuxwasm2go/p107.Fn14494
func Fn14494(*base.Module, int64)
//go:linkname Fn14501 github.com/goccy/linuxwasm2go/p112.Fn14501
func Fn14501(*base.Module, int64)
//go:linkname Fn14506 github.com/goccy/linuxwasm2go/p96.Fn14506
func Fn14506(*base.Module, int64, int64)
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p101.Fn14519
func Fn14519(*base.Module, int32, int64, int64)
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p115.Fn14522
func Fn14522(*base.Module, int32, int64)
//go:linkname Fn14529 github.com/goccy/linuxwasm2go/p55.Fn14529
func Fn14529(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14538 github.com/goccy/linuxwasm2go/p113.Fn14538
func Fn14538(*base.Module, int64)
//go:linkname Fn15201 github.com/goccy/linuxwasm2go/p115.Fn15201
func Fn15201(*base.Module, int64) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p112.Fn15362
func Fn15362(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15667 github.com/goccy/linuxwasm2go/p54.Fn15667
func Fn15667(*base.Module, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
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
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15744 github.com/goccy/linuxwasm2go/p113.Fn15744
func Fn15744(*base.Module, int64, int64, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p86.Fn15782
func Fn15782(*base.Module, int64) int64
//go:linkname Fn15783 github.com/goccy/linuxwasm2go/p78.Fn15783
func Fn15783(*base.Module, int64) int64
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p112.Fn15803
func Fn15803(*base.Module, int64, int64) int64
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p89.Fn15804
func Fn15804(*base.Module, int64, int64, int64) int32
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15813 github.com/goccy/linuxwasm2go/p62.Fn15813
func Fn15813(*base.Module, int64, int32)
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15836 github.com/goccy/linuxwasm2go/p109.Fn15836
func Fn15836(*base.Module, int64, int64) int32
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15841 github.com/goccy/linuxwasm2go/p111.Fn15841
func Fn15841(*base.Module, int64) int64
//go:linkname Fn15842 github.com/goccy/linuxwasm2go/p112.Fn15842
func Fn15842(*base.Module, int64) int64
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15877 github.com/goccy/linuxwasm2go/p114.Fn15877
func Fn15877(*base.Module, int64, int64, int32) int64
//go:linkname Fn15878 github.com/goccy/linuxwasm2go/p109.Fn15878
func Fn15878(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15889 github.com/goccy/linuxwasm2go/p49.Fn15889
func Fn15889(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn16962 github.com/goccy/linuxwasm2go/p55.Fn16962
func Fn16962(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17054 github.com/goccy/linuxwasm2go/p62.Fn17054
func Fn17054(*base.Module, int64)
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
//go:linkname Fn17058 github.com/goccy/linuxwasm2go/p115.Fn17058
func Fn17058(*base.Module, int64)
