//go:build !(linux || darwin) || !arm64 && !amd64

package p112

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn157 github.com/goccy/linuxwasm2go/p113.Fn157
func Fn157(*base.Module, int32, int32)
//go:linkname Fn160 github.com/goccy/linuxwasm2go/p96.Fn160
func Fn160(*base.Module) int64
//go:linkname Fn162 github.com/goccy/linuxwasm2go/p108.Fn162
func Fn162(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p82.Fn167
func Fn167(*base.Module, int64, int64)
//go:linkname Fn194 github.com/goccy/linuxwasm2go/p58.Fn194
func Fn194(*base.Module, int64)
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p114.Fn207
func Fn207(*base.Module, int64)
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
//go:linkname Fn250 github.com/goccy/linuxwasm2go/p114.Fn250
func Fn250(*base.Module, int64) int64
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p76.Fn272
func Fn272(*base.Module, int64)
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p114.Fn278
func Fn278(*base.Module, int64)
//go:linkname Fn284 github.com/goccy/linuxwasm2go/p101.Fn284
func Fn284(*base.Module, int64, int32) int64
//go:linkname Fn310 github.com/goccy/linuxwasm2go/p113.Fn310
func Fn310(*base.Module, int64) int64
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn318 github.com/goccy/linuxwasm2go/p114.Fn318
func Fn318(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn337 github.com/goccy/linuxwasm2go/p68.Fn337
func Fn337(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn463 github.com/goccy/linuxwasm2go/p109.Fn463
func Fn463(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn473 github.com/goccy/linuxwasm2go/p64.Fn473
func Fn473(*base.Module, int64)
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p100.Fn555
func Fn555(*base.Module)
//go:linkname Fn559 github.com/goccy/linuxwasm2go/p94.Fn559
func Fn559(*base.Module, int64, int32) int32
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p46.Fn567
func Fn567(*base.Module, int32, int64, int64)
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p79.Fn574
func Fn574(*base.Module, int64, int32, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn594 github.com/goccy/linuxwasm2go/p110.Fn594
func Fn594(*base.Module, int64) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn637 github.com/goccy/linuxwasm2go/p115.Fn637
func Fn637(*base.Module, int64)
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn692 github.com/goccy/linuxwasm2go/p111.Fn692
func Fn692(*base.Module, int64, int32) int64
//go:linkname Fn693 github.com/goccy/linuxwasm2go/p111.Fn693
func Fn693(*base.Module, int64) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p114.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p110.Fn799
func Fn799(*base.Module, int64)
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn809 github.com/goccy/linuxwasm2go/p108.Fn809
func Fn809(*base.Module, int64, int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn830 github.com/goccy/linuxwasm2go/p103.Fn830
func Fn830(*base.Module)
//go:linkname Fn853 github.com/goccy/linuxwasm2go/p89.Fn853
func Fn853(*base.Module, int64, int64, int64) int64
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p88.Fn856
func Fn856(*base.Module, int64, int64)
//go:linkname Fn860 github.com/goccy/linuxwasm2go/p93.Fn860
func Fn860(*base.Module, int64, int32) int32
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
//go:linkname Fn875 github.com/goccy/linuxwasm2go/p110.Fn875
func Fn875(*base.Module, int64, int64) int32
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p86.Fn1031
func Fn1031(*base.Module, int64, int64) int32
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p108.Fn1221
func Fn1221(*base.Module, int64, int64, int32)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1224 github.com/goccy/linuxwasm2go/p110.Fn1224
func Fn1224(*base.Module, int64, int64, int32)
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p110.Fn1234
func Fn1234(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p109.Fn1239
func Fn1239(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p114.Fn1319
func Fn1319(*base.Module, int64)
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
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p113.Fn1347
func Fn1347(*base.Module, int64) int32
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p79.Fn1353
func Fn1353(*base.Module, int64, int32, int64)
//go:linkname Fn1362 github.com/goccy/linuxwasm2go/p111.Fn1362
func Fn1362(*base.Module, int64)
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
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1378 github.com/goccy/linuxwasm2go/p114.Fn1378
func Fn1378(*base.Module, int64)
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
//go:linkname Fn1447 github.com/goccy/linuxwasm2go/p108.Fn1447
func Fn1447(*base.Module, int32, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1482 github.com/goccy/linuxwasm2go/p113.Fn1482
func Fn1482(*base.Module, int64, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1572 github.com/goccy/linuxwasm2go/p114.Fn1572
func Fn1572(*base.Module, int64, int64, int64)
//go:linkname Fn1574 github.com/goccy/linuxwasm2go/p81.Fn1574
func Fn1574(*base.Module, int64)
//go:linkname Fn1585 github.com/goccy/linuxwasm2go/p104.Fn1585
func Fn1585(*base.Module)
//go:linkname Fn1587 github.com/goccy/linuxwasm2go/p105.Fn1587
func Fn1587(*base.Module)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p78.Fn1596
func Fn1596(*base.Module)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p105.Fn1597
func Fn1597(*base.Module, int64)
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p60.Fn1607
func Fn1607(*base.Module)
//go:linkname Fn1683 github.com/goccy/linuxwasm2go/p68.Fn1683
func Fn1683(*base.Module, int64, int64, int32) int64
//go:linkname Fn1686 github.com/goccy/linuxwasm2go/p81.Fn1686
func Fn1686(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1725 github.com/goccy/linuxwasm2go/p96.Fn1725
func Fn1725(*base.Module, int64) int32
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1747 github.com/goccy/linuxwasm2go/p110.Fn1747
func Fn1747(*base.Module, int32) int64
//go:linkname Fn1749 github.com/goccy/linuxwasm2go/p78.Fn1749
func Fn1749(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1752 github.com/goccy/linuxwasm2go/p114.Fn1752
func Fn1752(*base.Module, int64)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1781 github.com/goccy/linuxwasm2go/p101.Fn1781
func Fn1781(*base.Module, int64, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn1866 github.com/goccy/linuxwasm2go/p104.Fn1866
func Fn1866(*base.Module, int64, int64, int32) int32
//go:linkname Fn1937 github.com/goccy/linuxwasm2go/p71.Fn1937
func Fn1937(*base.Module, int32, int32, int64) int32
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p83.Fn1965
func Fn1965(*base.Module, int64, int64, int32) int32
//go:linkname Fn2002 github.com/goccy/linuxwasm2go/p98.Fn2002
func Fn2002(*base.Module, int64)
//go:linkname Fn2079 github.com/goccy/linuxwasm2go/p114.Fn2079
func Fn2079(*base.Module, int64, int64, int64)
//go:linkname Fn2130 github.com/goccy/linuxwasm2go/p93.Fn2130
func Fn2130(*base.Module, int64, int32) int32
//go:linkname Fn2131 github.com/goccy/linuxwasm2go/p96.Fn2131
func Fn2131(*base.Module, int64, int64) int32
//go:linkname Fn2132 github.com/goccy/linuxwasm2go/p94.Fn2132
func Fn2132(*base.Module, int64, int64) int32
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2414 github.com/goccy/linuxwasm2go/p11.Fn2414
func Fn2414(*base.Module, int64, int64) int64
//go:linkname Fn2461 github.com/goccy/linuxwasm2go/p94.Fn2461
func Fn2461(*base.Module, int64)
//go:linkname Fn2463 github.com/goccy/linuxwasm2go/p109.Fn2463
func Fn2463(*base.Module, int64) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2471 github.com/goccy/linuxwasm2go/p105.Fn2471
func Fn2471(*base.Module, int64)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2548 github.com/goccy/linuxwasm2go/p113.Fn2548
func Fn2548(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p64.Fn2555
func Fn2555(*base.Module, int64, int32)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2571 github.com/goccy/linuxwasm2go/p108.Fn2571
func Fn2571(*base.Module, int64)
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2617 github.com/goccy/linuxwasm2go/p104.Fn2617
func Fn2617(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2624 github.com/goccy/linuxwasm2go/p77.Fn2624
func Fn2624(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2631 github.com/goccy/linuxwasm2go/p111.Fn2631
func Fn2631(*base.Module, int64, int64)
//go:linkname Fn2632 github.com/goccy/linuxwasm2go/p85.Fn2632
func Fn2632(*base.Module, int64, int64, int64)
//go:linkname Fn2653 github.com/goccy/linuxwasm2go/p34.Fn2653
func Fn2653(*base.Module, int64) int32
//go:linkname Fn2676 github.com/goccy/linuxwasm2go/p46.Fn2676
func Fn2676(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2779 github.com/goccy/linuxwasm2go/p105.Fn2779
func Fn2779(*base.Module, int64, int32, int64)
//go:linkname Fn2786 github.com/goccy/linuxwasm2go/p59.Fn2786
func Fn2786(*base.Module, int32) int32
//go:linkname Fn2805 github.com/goccy/linuxwasm2go/p50.Fn2805
func Fn2805(*base.Module, int64, int64, int64)
//go:linkname Fn2812 github.com/goccy/linuxwasm2go/p111.Fn2812
func Fn2812(*base.Module, int32) int64
//go:linkname Fn2813 github.com/goccy/linuxwasm2go/p92.Fn2813
func Fn2813(*base.Module, int64, int64, int64) int32
//go:linkname Fn2815 github.com/goccy/linuxwasm2go/p104.Fn2815
func Fn2815(*base.Module, int64)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2867 github.com/goccy/linuxwasm2go/p114.Fn2867
func Fn2867(*base.Module) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2900 github.com/goccy/linuxwasm2go/p47.Fn2900
func Fn2900(*base.Module, int64) int32
//go:linkname Fn2904 github.com/goccy/linuxwasm2go/p79.Fn2904
func Fn2904(*base.Module, int64, int32) int32
//go:linkname Fn2945 github.com/goccy/linuxwasm2go/p99.Fn2945
func Fn2945(*base.Module, int64, int64)
//go:linkname Fn2949 github.com/goccy/linuxwasm2go/p90.Fn2949
func Fn2949(*base.Module, int64, int64, int32) int32
//go:linkname Fn2954 github.com/goccy/linuxwasm2go/p49.Fn2954
func Fn2954(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn2987 github.com/goccy/linuxwasm2go/p97.Fn2987
func Fn2987(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p110.Fn2989
func Fn2989(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3015 github.com/goccy/linuxwasm2go/p96.Fn3015
func Fn3015(*base.Module, int64, int64, int64) int32
//go:linkname Fn3019 github.com/goccy/linuxwasm2go/p84.Fn3019
func Fn3019(*base.Module, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn3161 github.com/goccy/linuxwasm2go/p93.Fn3161
func Fn3161(*base.Module, int64, int32, int64, int32)
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p111.Fn3188
func Fn3188(*base.Module, int64, int32)
//go:linkname Fn3195 github.com/goccy/linuxwasm2go/p77.Fn3195
func Fn3195(*base.Module, int64, int32)
//go:linkname Fn3222 github.com/goccy/linuxwasm2go/p39.Fn3222
func Fn3222(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3227 github.com/goccy/linuxwasm2go/p85.Fn3227
func Fn3227(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p76.Fn3255
func Fn3255(*base.Module, int64, int64, int32) int64
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p67.Fn3266
func Fn3266(*base.Module, int64, int32, int32) int64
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
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p101.Fn3531
func Fn3531(*base.Module, int64, int32)
//go:linkname Fn3605 github.com/goccy/linuxwasm2go/p31.Fn3605
func Fn3605(*base.Module, int64) int64
//go:linkname Fn3659 github.com/goccy/linuxwasm2go/p89.Fn3659
func Fn3659(*base.Module, int64, int32) int32
//go:linkname Fn3668 github.com/goccy/linuxwasm2go/p50.Fn3668
func Fn3668(*base.Module, int64, int64) int32
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3710 github.com/goccy/linuxwasm2go/p89.Fn3710
func Fn3710(*base.Module, int64, int64, int64) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3740 github.com/goccy/linuxwasm2go/p32.Fn3740
func Fn3740(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p104.Fn3752
func Fn3752(*base.Module, int64)
//go:linkname Fn3755 github.com/goccy/linuxwasm2go/p47.Fn3755
func Fn3755(*base.Module, int64)
//go:linkname Fn3762 github.com/goccy/linuxwasm2go/p93.Fn3762
func Fn3762(*base.Module, int64, int64, int32)
//go:linkname Fn3764 github.com/goccy/linuxwasm2go/p57.Fn3764
func Fn3764(*base.Module, int64) int32
//go:linkname Fn3777 github.com/goccy/linuxwasm2go/p108.Fn3777
func Fn3777(*base.Module, int64, int64) int32
//go:linkname Fn3779 github.com/goccy/linuxwasm2go/p107.Fn3779
func Fn3779(*base.Module, int64, int64, int64) int32
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3812 github.com/goccy/linuxwasm2go/p78.Fn3812
func Fn3812(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3826 github.com/goccy/linuxwasm2go/p97.Fn3826
func Fn3826(*base.Module, int64, int64) int32
//go:linkname Fn3836 github.com/goccy/linuxwasm2go/p67.Fn3836
func Fn3836(*base.Module, int64, int64, int64) int32
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p64.Fn3837
func Fn3837(*base.Module, int32, int64, int32) int64
//go:linkname Fn3838 github.com/goccy/linuxwasm2go/p43.Fn3838
func Fn3838(*base.Module, int64) int32
//go:linkname Fn3839 github.com/goccy/linuxwasm2go/p78.Fn3839
func Fn3839(*base.Module, int64)
//go:linkname Fn3844 github.com/goccy/linuxwasm2go/p101.Fn3844
func Fn3844(*base.Module, int64) int32
//go:linkname Fn3845 github.com/goccy/linuxwasm2go/p77.Fn3845
func Fn3845(*base.Module, int32, int64, int64) int32
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3886 github.com/goccy/linuxwasm2go/p80.Fn3886
func Fn3886(*base.Module, int64, int64, int32) int32
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3895 github.com/goccy/linuxwasm2go/p102.Fn3895
func Fn3895(*base.Module, int64, int64, int32) int32
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p56.Fn3898
func Fn3898(*base.Module, int64, int32) int64
//go:linkname Fn3900 github.com/goccy/linuxwasm2go/p51.Fn3900
func Fn3900(*base.Module, int64, int64) int32
//go:linkname Fn3906 github.com/goccy/linuxwasm2go/p93.Fn3906
func Fn3906(*base.Module, int64) int32
//go:linkname Fn3908 github.com/goccy/linuxwasm2go/p100.Fn3908
func Fn3908(*base.Module, int64, int64, int32) int64
//go:linkname Fn3912 github.com/goccy/linuxwasm2go/p81.Fn3912
func Fn3912(*base.Module, int64, int64) int64
//go:linkname Fn3918 github.com/goccy/linuxwasm2go/p87.Fn3918
func Fn3918(*base.Module, int64, int64, int64) int32
//go:linkname Fn3977 github.com/goccy/linuxwasm2go/p102.Fn3977
func Fn3977(*base.Module, int64)
//go:linkname Fn3982 github.com/goccy/linuxwasm2go/p95.Fn3982
func Fn3982(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p97.Fn3989
func Fn3989(*base.Module, int32, int64, int32, int64) int32
//go:linkname Fn3990 github.com/goccy/linuxwasm2go/p107.Fn3990
func Fn3990(*base.Module, int64, int32, int32)
//go:linkname Fn4006 github.com/goccy/linuxwasm2go/p50.Fn4006
func Fn4006(*base.Module, int64, int32, int64) int32
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4025 github.com/goccy/linuxwasm2go/p104.Fn4025
func Fn4025(*base.Module, int64) int64
//go:linkname Fn4060 github.com/goccy/linuxwasm2go/p81.Fn4060
func Fn4060(*base.Module, int64) int64
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p91.Fn4064
func Fn4064(*base.Module, int64, int64) int64
//go:linkname Fn4093 github.com/goccy/linuxwasm2go/p97.Fn4093
func Fn4093(*base.Module, int64)
//go:linkname Fn4102 github.com/goccy/linuxwasm2go/p111.Fn4102
func Fn4102(*base.Module) int32
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4109 github.com/goccy/linuxwasm2go/p95.Fn4109
func Fn4109(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4120 github.com/goccy/linuxwasm2go/p99.Fn4120
func Fn4120(*base.Module, int64, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4123 github.com/goccy/linuxwasm2go/p86.Fn4123
func Fn4123(*base.Module, int64)
//go:linkname Fn4144 github.com/goccy/linuxwasm2go/p114.Fn4144
func Fn4144(*base.Module, int64, int64, int32) int32
//go:linkname Fn4148 github.com/goccy/linuxwasm2go/p72.Fn4148
func Fn4148(*base.Module, int64, int64, int64) int32
//go:linkname Fn4150 github.com/goccy/linuxwasm2go/p75.Fn4150
func Fn4150(*base.Module, int64, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4218 github.com/goccy/linuxwasm2go/p99.Fn4218
func Fn4218(*base.Module, int64, int32) int32
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4260 github.com/goccy/linuxwasm2go/p30.Fn4260
func Fn4260(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4324 github.com/goccy/linuxwasm2go/p98.Fn4324
func Fn4324(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4395 github.com/goccy/linuxwasm2go/p87.Fn4395
func Fn4395(*base.Module, int64, int64, int32)
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p106.Fn4442
func Fn4442(*base.Module, int64) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4449 github.com/goccy/linuxwasm2go/p103.Fn4449
func Fn4449(*base.Module, int64, int32)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4462 github.com/goccy/linuxwasm2go/p113.Fn4462
func Fn4462(*base.Module, int64, int32) int32
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p74.Fn4555
func Fn4555(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p77.Fn4556
func Fn4556(*base.Module, int64)
//go:linkname Fn4559 github.com/goccy/linuxwasm2go/p114.Fn4559
func Fn4559(*base.Module, int64, int64) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p100.Fn4681
func Fn4681(*base.Module, int64, int64, int32) int64
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5042 github.com/goccy/linuxwasm2go/p92.Fn5042
func Fn5042(*base.Module, int64, int64, int64)
//go:linkname Fn5054 github.com/goccy/linuxwasm2go/p62.Fn5054
func Fn5054(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn5153 github.com/goccy/linuxwasm2go/p107.Fn5153
func Fn5153(*base.Module, int64, int64, int64) int32
//go:linkname Fn5243 github.com/goccy/linuxwasm2go/p84.Fn5243
func Fn5243(*base.Module, int64, int64, int64) int32
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5258 github.com/goccy/linuxwasm2go/p80.Fn5258
func Fn5258(*base.Module, int64, int64)
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5340 github.com/goccy/linuxwasm2go/p70.Fn5340
func Fn5340(*base.Module, int64)
//go:linkname Fn5346 github.com/goccy/linuxwasm2go/p108.Fn5346
func Fn5346(*base.Module, int64, int64, int64)
//go:linkname Fn5347 github.com/goccy/linuxwasm2go/p114.Fn5347
func Fn5347(*base.Module, int64)
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5429 github.com/goccy/linuxwasm2go/p85.Fn5429
func Fn5429(*base.Module, int64, int64, int64) int64
//go:linkname Fn5432 github.com/goccy/linuxwasm2go/p64.Fn5432
func Fn5432(*base.Module, int64)
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5502 github.com/goccy/linuxwasm2go/p103.Fn5502
func Fn5502(*base.Module, int64, int64)
//go:linkname Fn5503 github.com/goccy/linuxwasm2go/p109.Fn5503
func Fn5503(*base.Module, int64, int64) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5746 github.com/goccy/linuxwasm2go/p3.Fn5746
func Fn5746(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5886 github.com/goccy/linuxwasm2go/p71.Fn5886
func Fn5886(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p12.Fn6119
func Fn6119(*base.Module, int64)
//go:linkname Fn6310 github.com/goccy/linuxwasm2go/p101.Fn6310
func Fn6310(*base.Module, int64, int64) int64
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p106.Fn6312
func Fn6312(*base.Module, int64, int64, int64) int64
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6720 github.com/goccy/linuxwasm2go/p91.Fn6720
func Fn6720(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn6721 github.com/goccy/linuxwasm2go/p91.Fn6721
func Fn6721(*base.Module, int64, int32)
//go:linkname Fn6753 github.com/goccy/linuxwasm2go/p82.Fn6753
func Fn6753(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6834 github.com/goccy/linuxwasm2go/p36.Fn6834
func Fn6834(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p47.Fn6879
func Fn6879(*base.Module, int64) int32
//go:linkname Fn6904 github.com/goccy/linuxwasm2go/p87.Fn6904
func Fn6904(*base.Module, int64, int64)
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p83.Fn6986
func Fn6986(*base.Module, int64, int64) int64
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p103.Fn7019
func Fn7019(*base.Module, int64, int32) int64
//go:linkname Fn7220 github.com/goccy/linuxwasm2go/p61.Fn7220
func Fn7220(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p72.Fn7265
func Fn7265(*base.Module, int64, int64)
//go:linkname Fn7267 github.com/goccy/linuxwasm2go/p58.Fn7267
func Fn7267(*base.Module, int64, int64, int64) int32
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p49.Fn7411
func Fn7411(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7413 github.com/goccy/linuxwasm2go/p91.Fn7413
func Fn7413(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7416 github.com/goccy/linuxwasm2go/p106.Fn7416
func Fn7416(*base.Module, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p111.Fn7538
func Fn7538(*base.Module, int64) int32
//go:linkname Fn7570 github.com/goccy/linuxwasm2go/p113.Fn7570
func Fn7570(*base.Module, int64, int64)
//go:linkname Fn7685 github.com/goccy/linuxwasm2go/p103.Fn7685
func Fn7685(*base.Module, int64, int64)
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7747 github.com/goccy/linuxwasm2go/p114.Fn7747
func Fn7747(*base.Module, int64) int64
//go:linkname Fn7757 github.com/goccy/linuxwasm2go/p114.Fn7757
func Fn7757(*base.Module, int64) int32
//go:linkname Fn7773 github.com/goccy/linuxwasm2go/p102.Fn7773
func Fn7773(*base.Module, int64)
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7978 github.com/goccy/linuxwasm2go/p88.Fn7978
func Fn7978(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8019 github.com/goccy/linuxwasm2go/p86.Fn8019
func Fn8019(*base.Module, int64, int64, int32)
//go:linkname Fn8055 github.com/goccy/linuxwasm2go/p104.Fn8055
func Fn8055(*base.Module, int64)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8322 github.com/goccy/linuxwasm2go/p114.Fn8322
func Fn8322(*base.Module, int64) int32
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8367 github.com/goccy/linuxwasm2go/p23.Fn8367
func Fn8367(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8369 github.com/goccy/linuxwasm2go/p53.Fn8369
func Fn8369(*base.Module, int64, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8472 github.com/goccy/linuxwasm2go/p99.Fn8472
func Fn8472(*base.Module, int64, int32) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8504 github.com/goccy/linuxwasm2go/p111.Fn8504
func Fn8504(*base.Module, int64, int32) int32
//go:linkname Fn8546 github.com/goccy/linuxwasm2go/p74.Fn8546
func Fn8546(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p97.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p99.Fn8722
func Fn8722(*base.Module, int64)
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p113.Fn8723
func Fn8723(*base.Module, int64) int32
//go:linkname Fn8724 github.com/goccy/linuxwasm2go/p68.Fn8724
func Fn8724(*base.Module, int64, int64) int32
//go:linkname Fn8833 github.com/goccy/linuxwasm2go/p76.Fn8833
func Fn8833(*base.Module, int64, int64, int32) int32
//go:linkname Fn8879 github.com/goccy/linuxwasm2go/p42.Fn8879
func Fn8879(*base.Module, int64, int32)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn9040 github.com/goccy/linuxwasm2go/p111.Fn9040
func Fn9040(*base.Module, int64)
//go:linkname Fn9044 github.com/goccy/linuxwasm2go/p84.Fn9044
func Fn9044(*base.Module, int64)
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9187 github.com/goccy/linuxwasm2go/p48.Fn9187
func Fn9187(*base.Module, int64, int64, int64) int32
//go:linkname Fn9266 github.com/goccy/linuxwasm2go/p114.Fn9266
func Fn9266(*base.Module, int64)
//go:linkname Fn9350 github.com/goccy/linuxwasm2go/p107.Fn9350
func Fn9350(*base.Module, int64)
//go:linkname Fn9487 github.com/goccy/linuxwasm2go/p110.Fn9487
func Fn9487(*base.Module, int64)
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9509 github.com/goccy/linuxwasm2go/p110.Fn9509
func Fn9509(*base.Module, int64, int64, int32) int64
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9569 github.com/goccy/linuxwasm2go/p99.Fn9569
func Fn9569(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9574 github.com/goccy/linuxwasm2go/p101.Fn9574
func Fn9574(*base.Module, int64, int64)
//go:linkname Fn9598 github.com/goccy/linuxwasm2go/p114.Fn9598
func Fn9598(*base.Module, int64)
//go:linkname Fn9608 github.com/goccy/linuxwasm2go/p81.Fn9608
func Fn9608(*base.Module)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9611 github.com/goccy/linuxwasm2go/p113.Fn9611
func Fn9611(*base.Module, int64, int64, int64, int64)
//go:linkname Fn9643 github.com/goccy/linuxwasm2go/p105.Fn9643
func Fn9643(*base.Module, int64, int64) int32
//go:linkname Fn9644 github.com/goccy/linuxwasm2go/p105.Fn9644
func Fn9644(*base.Module, int64, int64)
//go:linkname Fn9649 github.com/goccy/linuxwasm2go/p82.Fn9649
func Fn9649(*base.Module, int64)
//go:linkname Fn9651 github.com/goccy/linuxwasm2go/p85.Fn9651
func Fn9651(*base.Module, int64) int32
//go:linkname Fn9654 github.com/goccy/linuxwasm2go/p99.Fn9654
func Fn9654(*base.Module, int64)
//go:linkname Fn9699 github.com/goccy/linuxwasm2go/p107.Fn9699
func Fn9699(*base.Module)
//go:linkname Fn9702 github.com/goccy/linuxwasm2go/p53.Fn9702
func Fn9702(*base.Module, int64) int32
//go:linkname Fn9714 github.com/goccy/linuxwasm2go/p91.Fn9714
func Fn9714(*base.Module, int64, int64)
//go:linkname Fn9715 github.com/goccy/linuxwasm2go/p89.Fn9715
func Fn9715(*base.Module, int64, int64, int64) int64
//go:linkname Fn9752 github.com/goccy/linuxwasm2go/p97.Fn9752
func Fn9752(*base.Module, int64, int64, int64) int32
//go:linkname Fn9787 github.com/goccy/linuxwasm2go/p113.Fn9787
func Fn9787(*base.Module, int64) int64
//go:linkname Fn9853 github.com/goccy/linuxwasm2go/p71.Fn9853
func Fn9853(*base.Module, int32) int32
//go:linkname Fn9894 github.com/goccy/linuxwasm2go/p81.Fn9894
func Fn9894(*base.Module) int32
//go:linkname Fn9948 github.com/goccy/linuxwasm2go/p109.Fn9948
func Fn9948(*base.Module, int64, int64)
//go:linkname Fn9950 github.com/goccy/linuxwasm2go/p90.Fn9950
func Fn9950(*base.Module, int64, int64) int32
//go:linkname Fn9967 github.com/goccy/linuxwasm2go/p95.Fn9967
func Fn9967(*base.Module, int64)
//go:linkname Fn9973 github.com/goccy/linuxwasm2go/p73.Fn9973
func Fn9973(*base.Module, int64, int32, int64) int64
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn9980 github.com/goccy/linuxwasm2go/p102.Fn9980
func Fn9980(*base.Module, int64, int64, int64) int32
//go:linkname Fn9996 github.com/goccy/linuxwasm2go/p83.Fn9996
func Fn9996(*base.Module, int64) int64
//go:linkname Fn10265 github.com/goccy/linuxwasm2go/p114.Fn10265
func Fn10265(*base.Module, int64)
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p114.Fn10268
func Fn10268(*base.Module, int64)
//go:linkname Fn10340 github.com/goccy/linuxwasm2go/p85.Fn10340
func Fn10340(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10362 github.com/goccy/linuxwasm2go/p39.Fn10362
func Fn10362(*base.Module, int64, int32) int32
//go:linkname Fn10574 github.com/goccy/linuxwasm2go/p87.Fn10574
func Fn10574(*base.Module, int64, int32) int32
//go:linkname Fn10689 github.com/goccy/linuxwasm2go/p86.Fn10689
func Fn10689(*base.Module, int64)
//go:linkname Fn10707 github.com/goccy/linuxwasm2go/p68.Fn10707
func Fn10707(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn10746 github.com/goccy/linuxwasm2go/p100.Fn10746
func Fn10746(*base.Module, int64, int32, int64) int32
//go:linkname Fn10923 github.com/goccy/linuxwasm2go/p64.Fn10923
func Fn10923(*base.Module, int64, int64)
//go:linkname Fn10987 github.com/goccy/linuxwasm2go/p20.Fn10987
func Fn10987(*base.Module, int32) int64
//go:linkname Fn10995 github.com/goccy/linuxwasm2go/p25.Fn10995
func Fn10995(*base.Module, int64) int32
//go:linkname Fn11108 github.com/goccy/linuxwasm2go/p104.Fn11108
func Fn11108(*base.Module, int64, int64) int32
//go:linkname Fn11109 github.com/goccy/linuxwasm2go/p95.Fn11109
func Fn11109(*base.Module, int64, int64)
//go:linkname Fn11145 github.com/goccy/linuxwasm2go/p105.Fn11145
func Fn11145(*base.Module, int64)
//go:linkname Fn11156 github.com/goccy/linuxwasm2go/p52.Fn11156
func Fn11156(*base.Module, int64, int64)
//go:linkname Fn11207 github.com/goccy/linuxwasm2go/p68.Fn11207
func Fn11207(*base.Module, int64)
//go:linkname Fn11210 github.com/goccy/linuxwasm2go/p31.Fn11210
func Fn11210(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn11381 github.com/goccy/linuxwasm2go/p108.Fn11381
func Fn11381(*base.Module, int64)
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11449 github.com/goccy/linuxwasm2go/p70.Fn11449
func Fn11449(*base.Module, int64, int64) int32
//go:linkname Fn11450 github.com/goccy/linuxwasm2go/p59.Fn11450
func Fn11450(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11459 github.com/goccy/linuxwasm2go/p16.Fn11459
func Fn11459(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11469 github.com/goccy/linuxwasm2go/p74.Fn11469
func Fn11469(*base.Module, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11575 github.com/goccy/linuxwasm2go/p75.Fn11575
func Fn11575(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn11655 github.com/goccy/linuxwasm2go/p108.Fn11655
func Fn11655(*base.Module, int64, int32) int64
//go:linkname Fn11660 github.com/goccy/linuxwasm2go/p82.Fn11660
func Fn11660(*base.Module, int64, int64, int64, int32)
//go:linkname Fn11667 github.com/goccy/linuxwasm2go/p82.Fn11667
func Fn11667(*base.Module, int64, int64) int32
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p11.Fn11681
func Fn11681(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11682 github.com/goccy/linuxwasm2go/p93.Fn11682
func Fn11682(*base.Module, int64) int32
//go:linkname Fn11730 github.com/goccy/linuxwasm2go/p99.Fn11730
func Fn11730(*base.Module, int64)
//go:linkname Fn11731 github.com/goccy/linuxwasm2go/p107.Fn11731
func Fn11731(*base.Module, int64)
//go:linkname Fn11732 github.com/goccy/linuxwasm2go/p109.Fn11732
func Fn11732(*base.Module, int64) int64
//go:linkname Fn11735 github.com/goccy/linuxwasm2go/p86.Fn11735
func Fn11735(*base.Module, int64, int64) int32
//go:linkname Fn11736 github.com/goccy/linuxwasm2go/p101.Fn11736
func Fn11736(*base.Module, int64, int64)
//go:linkname Fn11744 github.com/goccy/linuxwasm2go/p60.Fn11744
func Fn11744(*base.Module, int64, int64, int64) int32
//go:linkname Fn11745 github.com/goccy/linuxwasm2go/p60.Fn11745
func Fn11745(*base.Module, int64, int32, int64) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11783 github.com/goccy/linuxwasm2go/p99.Fn11783
func Fn11783(*base.Module, int64) int32
//go:linkname Fn11814 github.com/goccy/linuxwasm2go/p76.Fn11814
func Fn11814(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn11817 github.com/goccy/linuxwasm2go/p59.Fn11817
func Fn11817(*base.Module, int64, int32, int64) int32
//go:linkname Fn11834 github.com/goccy/linuxwasm2go/p36.Fn11834
func Fn11834(*base.Module, int64) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11841 github.com/goccy/linuxwasm2go/p65.Fn11841
func Fn11841(*base.Module, int64)
//go:linkname Fn11845 github.com/goccy/linuxwasm2go/p45.Fn11845
func Fn11845(*base.Module, int32, int64, int32, int64, int32, int32) int64
//go:linkname Fn11873 github.com/goccy/linuxwasm2go/p109.Fn11873
func Fn11873(*base.Module, int64, int32) int32
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p103.Fn11882
func Fn11882(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11970 github.com/goccy/linuxwasm2go/p75.Fn11970
func Fn11970(*base.Module, int64, int32) int32
//go:linkname Fn11987 github.com/goccy/linuxwasm2go/p111.Fn11987
func Fn11987(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12032 github.com/goccy/linuxwasm2go/p114.Fn12032
func Fn12032(*base.Module) int32
//go:linkname Fn12039 github.com/goccy/linuxwasm2go/p79.Fn12039
func Fn12039(*base.Module, int64)
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12242 github.com/goccy/linuxwasm2go/p102.Fn12242
func Fn12242(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn12462 github.com/goccy/linuxwasm2go/p85.Fn12462
func Fn12462(*base.Module, int64)
//go:linkname Fn12502 github.com/goccy/linuxwasm2go/p105.Fn12502
func Fn12502(*base.Module, int64)
//go:linkname Fn12531 github.com/goccy/linuxwasm2go/p113.Fn12531
func Fn12531(*base.Module, int64)
//go:linkname Fn12543 github.com/goccy/linuxwasm2go/p104.Fn12543
func Fn12543(*base.Module, int64)
//go:linkname Fn12575 github.com/goccy/linuxwasm2go/p108.Fn12575
func Fn12575(*base.Module, int64, int64) int32
//go:linkname Fn12623 github.com/goccy/linuxwasm2go/p33.Fn12623
func Fn12623(*base.Module, int64) int32
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12678 github.com/goccy/linuxwasm2go/p111.Fn12678
func Fn12678(*base.Module, int64, int64, int32)
//go:linkname Fn12681 github.com/goccy/linuxwasm2go/p113.Fn12681
func Fn12681(*base.Module, int64)
//go:linkname Fn12742 github.com/goccy/linuxwasm2go/p73.Fn12742
func Fn12742(*base.Module, int32) int32
//go:linkname Fn12792 github.com/goccy/linuxwasm2go/p92.Fn12792
func Fn12792(*base.Module, int64, int32) int32
//go:linkname Fn12793 github.com/goccy/linuxwasm2go/p94.Fn12793
func Fn12793(*base.Module, int64, int32)
//go:linkname Fn12859 github.com/goccy/linuxwasm2go/p26.Fn12859
func Fn12859(*base.Module, int64, int64, int32) int32
//go:linkname Fn12894 github.com/goccy/linuxwasm2go/p114.Fn12894
func Fn12894(*base.Module, int64, int64)
//go:linkname Fn12914 github.com/goccy/linuxwasm2go/p93.Fn12914
func Fn12914(*base.Module, int64, int64, int64) int64
//go:linkname Fn12937 github.com/goccy/linuxwasm2go/p113.Fn12937
func Fn12937(*base.Module, int64, int32, int64) int32
//go:linkname Fn12940 github.com/goccy/linuxwasm2go/p103.Fn12940
func Fn12940(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn13422 github.com/goccy/linuxwasm2go/p84.Fn13422
func Fn13422(*base.Module, int64, int64, int64)
//go:linkname Fn13428 github.com/goccy/linuxwasm2go/p29.Fn13428
func Fn13428(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn13493 github.com/goccy/linuxwasm2go/p114.Fn13493
func Fn13493(*base.Module, int64)
//go:linkname Fn13496 github.com/goccy/linuxwasm2go/p113.Fn13496
func Fn13496(*base.Module, int64, int64, int64) int32
//go:linkname Fn13510 github.com/goccy/linuxwasm2go/p42.Fn13510
func Fn13510(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn13592 github.com/goccy/linuxwasm2go/p79.Fn13592
func Fn13592(*base.Module, int64, int32)
//go:linkname Fn13610 github.com/goccy/linuxwasm2go/p65.Fn13610
func Fn13610(*base.Module, int64)
//go:linkname Fn13621 github.com/goccy/linuxwasm2go/p97.Fn13621
func Fn13621(*base.Module, int64)
//go:linkname Fn13721 github.com/goccy/linuxwasm2go/p72.Fn13721
func Fn13721(*base.Module, int64)
//go:linkname Fn13852 github.com/goccy/linuxwasm2go/p53.Fn13852
func Fn13852(*base.Module, int64, int64, int64) int32
//go:linkname Fn13856 github.com/goccy/linuxwasm2go/p96.Fn13856
func Fn13856(*base.Module, int64, int32)
//go:linkname Fn13859 github.com/goccy/linuxwasm2go/p91.Fn13859
func Fn13859(*base.Module, int64, int64, int64) int64
//go:linkname Fn13909 github.com/goccy/linuxwasm2go/p83.Fn13909
func Fn13909(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn13988 github.com/goccy/linuxwasm2go/p77.Fn13988
func Fn13988(*base.Module, int64, int64, int32) int32
//go:linkname Fn14008 github.com/goccy/linuxwasm2go/p97.Fn14008
func Fn14008(*base.Module, int64, int32) int32
//go:linkname Fn14040 github.com/goccy/linuxwasm2go/p51.Fn14040
func Fn14040(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p31.Fn14285
func Fn14285(*base.Module, int64, int32) int32
//go:linkname Fn14354 github.com/goccy/linuxwasm2go/p74.Fn14354
func Fn14354(*base.Module, int64, int32) int32
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14445 github.com/goccy/linuxwasm2go/p66.Fn14445
func Fn14445(*base.Module, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p106.Fn14455
func Fn14455(*base.Module, int64, int64)
//go:linkname Fn14483 github.com/goccy/linuxwasm2go/p93.Fn14483
func Fn14483(*base.Module, int64, int32)
//go:linkname Fn14486 github.com/goccy/linuxwasm2go/p102.Fn14486
func Fn14486(*base.Module, int64)
//go:linkname Fn14487 github.com/goccy/linuxwasm2go/p68.Fn14487
func Fn14487(*base.Module, int64)
//go:linkname Fn14491 github.com/goccy/linuxwasm2go/p64.Fn14491
func Fn14491(*base.Module, int64)
//go:linkname Fn14494 github.com/goccy/linuxwasm2go/p107.Fn14494
func Fn14494(*base.Module, int64)
//go:linkname Fn14499 github.com/goccy/linuxwasm2go/p64.Fn14499
func Fn14499(*base.Module, int64, int64, int32)
//go:linkname Fn14520 github.com/goccy/linuxwasm2go/p69.Fn14520
func Fn14520(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p115.Fn14522
func Fn14522(*base.Module, int32, int64)
//go:linkname Fn14954 github.com/goccy/linuxwasm2go/p37.Fn14954
func Fn14954(*base.Module, int64, int32, int64, int32, int64, int32, int32, int32, int32, int32)
//go:linkname Fn15336 github.com/goccy/linuxwasm2go/p100.Fn15336
func Fn15336(*base.Module, int64) int64
//go:linkname Fn15337 github.com/goccy/linuxwasm2go/p88.Fn15337
func Fn15337(*base.Module, int64, int32)
//go:linkname Fn15349 github.com/goccy/linuxwasm2go/p32.Fn15349
func Fn15349(*base.Module, int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15419 github.com/goccy/linuxwasm2go/p104.Fn15419
func Fn15419(*base.Module, int64, int64) int32
//go:linkname Fn15484 github.com/goccy/linuxwasm2go/p72.Fn15484
func Fn15484(*base.Module, int64, int64) int32
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15708 github.com/goccy/linuxwasm2go/p103.Fn15708
func Fn15708(*base.Module, int64, int64) int64
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15735 github.com/goccy/linuxwasm2go/p113.Fn15735
func Fn15735(*base.Module, int64, int64, int64)
//go:linkname Fn15748 github.com/goccy/linuxwasm2go/p108.Fn15748
func Fn15748(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15755 github.com/goccy/linuxwasm2go/p114.Fn15755
func Fn15755(*base.Module, int64)
//go:linkname Fn15756 github.com/goccy/linuxwasm2go/p111.Fn15756
func Fn15756(*base.Module, int64) int64
//go:linkname Fn15759 github.com/goccy/linuxwasm2go/p106.Fn15759
func Fn15759(*base.Module, int64) int32
//go:linkname Fn15760 github.com/goccy/linuxwasm2go/p113.Fn15760
func Fn15760(*base.Module, int64)
//go:linkname Fn15762 github.com/goccy/linuxwasm2go/p99.Fn15762
func Fn15762(*base.Module, int64, int64, int64) int64
//go:linkname Fn15765 github.com/goccy/linuxwasm2go/p56.Fn15765
func Fn15765(*base.Module, int64, int64, int64) int32
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p86.Fn15782
func Fn15782(*base.Module, int64) int64
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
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
//go:linkname Fn15852 github.com/goccy/linuxwasm2go/p79.Fn15852
func Fn15852(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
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
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
//go:linkname Fn17058 github.com/goccy/linuxwasm2go/p115.Fn17058
func Fn17058(*base.Module, int64)
