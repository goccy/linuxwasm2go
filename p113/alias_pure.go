//go:build !(linux || darwin) || !arm64 && !amd64

package p113

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn156 github.com/goccy/linuxwasm2go/p114.Fn156
func Fn156(*base.Module, int32) int64
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p104.Fn222
func Fn222(*base.Module, int64)
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn244 github.com/goccy/linuxwasm2go/p112.Fn244
func Fn244(*base.Module) int64
//go:linkname Fn248 github.com/goccy/linuxwasm2go/p91.Fn248
func Fn248(*base.Module, int64)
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
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p85.Fn335
func Fn335(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn338 github.com/goccy/linuxwasm2go/p91.Fn338
func Fn338(*base.Module, int32, int64, int32)
//go:linkname Fn340 github.com/goccy/linuxwasm2go/p111.Fn340
func Fn340(*base.Module, int32, int32)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn396 github.com/goccy/linuxwasm2go/p82.Fn396
func Fn396(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn464 github.com/goccy/linuxwasm2go/p101.Fn464
func Fn464(*base.Module, int32, int64, int64) int32
//go:linkname Fn473 github.com/goccy/linuxwasm2go/p64.Fn473
func Fn473(*base.Module, int64)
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
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn637 github.com/goccy/linuxwasm2go/p115.Fn637
func Fn637(*base.Module, int64)
//go:linkname Fn650 github.com/goccy/linuxwasm2go/p83.Fn650
func Fn650(*base.Module, int64, int32, int32) int32
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn690 github.com/goccy/linuxwasm2go/p111.Fn690
func Fn690(*base.Module, int32) int64
//go:linkname Fn693 github.com/goccy/linuxwasm2go/p111.Fn693
func Fn693(*base.Module, int64) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn711 github.com/goccy/linuxwasm2go/p73.Fn711
func Fn711(*base.Module, int64, int64, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p104.Fn763
func Fn763(*base.Module, int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p114.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn798 github.com/goccy/linuxwasm2go/p110.Fn798
func Fn798(*base.Module, int64)
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn809 github.com/goccy/linuxwasm2go/p108.Fn809
func Fn809(*base.Module, int64, int64) int32
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p112.Fn810
func Fn810(*base.Module, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
//go:linkname Fn873 github.com/goccy/linuxwasm2go/p110.Fn873
func Fn873(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn897 github.com/goccy/linuxwasm2go/p112.Fn897
func Fn897(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn975 github.com/goccy/linuxwasm2go/p50.Fn975
func Fn975(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1006 github.com/goccy/linuxwasm2go/p80.Fn1006
func Fn1006(*base.Module, int64) int32
//go:linkname Fn1007 github.com/goccy/linuxwasm2go/p91.Fn1007
func Fn1007(*base.Module, int64, int64) int32
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p86.Fn1031
func Fn1031(*base.Module, int64, int64) int32
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1174 github.com/goccy/linuxwasm2go/p24.Fn1174
func Fn1174(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p92.Fn1207
func Fn1207(*base.Module, int64)
//go:linkname Fn1210 github.com/goccy/linuxwasm2go/p114.Fn1210
func Fn1210(*base.Module, int64) int32
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1224 github.com/goccy/linuxwasm2go/p110.Fn1224
func Fn1224(*base.Module, int64, int64, int32)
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
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1325 github.com/goccy/linuxwasm2go/p112.Fn1325
func Fn1325(*base.Module, int64)
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p108.Fn1332
func Fn1332(*base.Module, int64, int64) int32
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
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p35.Fn1415
func Fn1415(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p101.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1573 github.com/goccy/linuxwasm2go/p52.Fn1573
func Fn1573(*base.Module, int64, int64, int32)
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
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p60.Fn1607
func Fn1607(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1684 github.com/goccy/linuxwasm2go/p81.Fn1684
func Fn1684(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1685 github.com/goccy/linuxwasm2go/p104.Fn1685
func Fn1685(*base.Module, int64, int64)
//go:linkname Fn1686 github.com/goccy/linuxwasm2go/p81.Fn1686
func Fn1686(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1725 github.com/goccy/linuxwasm2go/p96.Fn1725
func Fn1725(*base.Module, int64) int32
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p111.Fn1728
func Fn1728(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1749 github.com/goccy/linuxwasm2go/p78.Fn1749
func Fn1749(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p89.Fn1762
func Fn1762(*base.Module, int64, int32) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1803 github.com/goccy/linuxwasm2go/p35.Fn1803
func Fn1803(*base.Module, int32) int32
//go:linkname Fn1820 github.com/goccy/linuxwasm2go/p57.Fn1820
func Fn1820(*base.Module, int32)
//go:linkname Fn1821 github.com/goccy/linuxwasm2go/p58.Fn1821
func Fn1821(*base.Module, int64, int32, int32) int32
//go:linkname Fn1937 github.com/goccy/linuxwasm2go/p71.Fn1937
func Fn1937(*base.Module, int32, int32, int64) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn1990 github.com/goccy/linuxwasm2go/p114.Fn1990
func Fn1990(*base.Module) int32
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p57.Fn2073
func Fn2073(*base.Module, int32)
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p95.Fn2077
func Fn2077(*base.Module, int32, int64) int32
//go:linkname Fn2079 github.com/goccy/linuxwasm2go/p114.Fn2079
func Fn2079(*base.Module, int64, int64, int64)
//go:linkname Fn2084 github.com/goccy/linuxwasm2go/p114.Fn2084
func Fn2084(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2138 github.com/goccy/linuxwasm2go/p64.Fn2138
func Fn2138(*base.Module, int64)
//go:linkname Fn2282 github.com/goccy/linuxwasm2go/p67.Fn2282
func Fn2282(*base.Module)
//go:linkname Fn2289 github.com/goccy/linuxwasm2go/p50.Fn2289
func Fn2289(*base.Module, int64, int32)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2474 github.com/goccy/linuxwasm2go/p114.Fn2474
func Fn2474(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2485 github.com/goccy/linuxwasm2go/p114.Fn2485
func Fn2485(*base.Module, int64)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p66.Fn2500
func Fn2500(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn2508 github.com/goccy/linuxwasm2go/p79.Fn2508
func Fn2508(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2513 github.com/goccy/linuxwasm2go/p104.Fn2513
func Fn2513(*base.Module, int64, int32) int32
//go:linkname Fn2518 github.com/goccy/linuxwasm2go/p101.Fn2518
func Fn2518(*base.Module, int64)
//go:linkname Fn2522 github.com/goccy/linuxwasm2go/p92.Fn2522
func Fn2522(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p73.Fn2547
func Fn2547(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2624 github.com/goccy/linuxwasm2go/p77.Fn2624
func Fn2624(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2631 github.com/goccy/linuxwasm2go/p111.Fn2631
func Fn2631(*base.Module, int64, int64)
//go:linkname Fn2637 github.com/goccy/linuxwasm2go/p63.Fn2637
func Fn2637(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p112.Fn2741
func Fn2741(*base.Module, int64, int32) int64
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2864 github.com/goccy/linuxwasm2go/p30.Fn2864
func Fn2864(*base.Module, int64) int32
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2870 github.com/goccy/linuxwasm2go/p97.Fn2870
func Fn2870(*base.Module, int64) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2923 github.com/goccy/linuxwasm2go/p111.Fn2923
func Fn2923(*base.Module, int64, int64, int64)
//go:linkname Fn2946 github.com/goccy/linuxwasm2go/p82.Fn2946
func Fn2946(*base.Module, int64, int64) int32
//go:linkname Fn2949 github.com/goccy/linuxwasm2go/p90.Fn2949
func Fn2949(*base.Module, int64, int64, int32) int32
//go:linkname Fn2984 github.com/goccy/linuxwasm2go/p109.Fn2984
func Fn2984(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p65.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn2987 github.com/goccy/linuxwasm2go/p97.Fn2987
func Fn2987(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3004 github.com/goccy/linuxwasm2go/p85.Fn3004
func Fn3004(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3025 github.com/goccy/linuxwasm2go/p22.Fn3025
func Fn3025(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3027 github.com/goccy/linuxwasm2go/p71.Fn3027
func Fn3027(*base.Module, int64, int64, int64) int64
//go:linkname Fn3107 github.com/goccy/linuxwasm2go/p59.Fn3107
func Fn3107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3129 github.com/goccy/linuxwasm2go/p91.Fn3129
func Fn3129(*base.Module, int64) int64
//go:linkname Fn3139 github.com/goccy/linuxwasm2go/p48.Fn3139
func Fn3139(*base.Module, int32, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3168 github.com/goccy/linuxwasm2go/p35.Fn3168
func Fn3168(*base.Module, int64)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p111.Fn3188
func Fn3188(*base.Module, int64, int32)
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p109.Fn3189
func Fn3189(*base.Module, int64, int32)
//go:linkname Fn3200 github.com/goccy/linuxwasm2go/p81.Fn3200
func Fn3200(*base.Module)
//go:linkname Fn3213 github.com/goccy/linuxwasm2go/p39.Fn3213
func Fn3213(*base.Module, int64, int64)
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p45.Fn3242
func Fn3242(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p100.Fn3246
func Fn3246(*base.Module, int64, int64)
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p41.Fn3247
func Fn3247(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p76.Fn3255
func Fn3255(*base.Module, int64, int64, int32) int64
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p71.Fn3256
func Fn3256(*base.Module, int64, int32, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p81.Fn3273
func Fn3273(*base.Module, int64, int64) int32
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p94.Fn3275
func Fn3275(*base.Module, int64) int64
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3489 github.com/goccy/linuxwasm2go/p102.Fn3489
func Fn3489(*base.Module, int64, int32, int64)
//go:linkname Fn3512 github.com/goccy/linuxwasm2go/p44.Fn3512
func Fn3512(*base.Module, int64, int32, int32) int32
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p73.Fn3515
func Fn3515(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3544 github.com/goccy/linuxwasm2go/p109.Fn3544
func Fn3544(*base.Module, int64)
//go:linkname Fn3618 github.com/goccy/linuxwasm2go/p104.Fn3618
func Fn3618(*base.Module, int64)
//go:linkname Fn3659 github.com/goccy/linuxwasm2go/p89.Fn3659
func Fn3659(*base.Module, int64, int32) int32
//go:linkname Fn3668 github.com/goccy/linuxwasm2go/p50.Fn3668
func Fn3668(*base.Module, int64, int64) int32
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
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p112.Fn3753
func Fn3753(*base.Module, int64)
//go:linkname Fn3755 github.com/goccy/linuxwasm2go/p47.Fn3755
func Fn3755(*base.Module, int64)
//go:linkname Fn3784 github.com/goccy/linuxwasm2go/p107.Fn3784
func Fn3784(*base.Module, int64, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3812 github.com/goccy/linuxwasm2go/p78.Fn3812
func Fn3812(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3860 github.com/goccy/linuxwasm2go/p68.Fn3860
func Fn3860(*base.Module, int64, int64) int64
//go:linkname Fn3880 github.com/goccy/linuxwasm2go/p108.Fn3880
func Fn3880(*base.Module, int64, int32) int64
//go:linkname Fn3883 github.com/goccy/linuxwasm2go/p95.Fn3883
func Fn3883(*base.Module, int64) int64
//go:linkname Fn3885 github.com/goccy/linuxwasm2go/p109.Fn3885
func Fn3885(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3895 github.com/goccy/linuxwasm2go/p102.Fn3895
func Fn3895(*base.Module, int64, int64, int32) int32
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn3912 github.com/goccy/linuxwasm2go/p81.Fn3912
func Fn3912(*base.Module, int64, int64) int64
//go:linkname Fn3919 github.com/goccy/linuxwasm2go/p109.Fn3919
func Fn3919(*base.Module, int64, int64, int64) int64
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p72.Fn3938
func Fn3938(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3972 github.com/goccy/linuxwasm2go/p112.Fn3972
func Fn3972(*base.Module, int64, int64) int64
//go:linkname Fn3988 github.com/goccy/linuxwasm2go/p100.Fn3988
func Fn3988(*base.Module, int32, int64, int64, int64) int64
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4060 github.com/goccy/linuxwasm2go/p81.Fn4060
func Fn4060(*base.Module, int64) int64
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4097 github.com/goccy/linuxwasm2go/p108.Fn4097
func Fn4097(*base.Module, int64)
//go:linkname Fn4104 github.com/goccy/linuxwasm2go/p111.Fn4104
func Fn4104(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4113 github.com/goccy/linuxwasm2go/p72.Fn4113
func Fn4113(*base.Module, int64, int64) int64
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4123 github.com/goccy/linuxwasm2go/p86.Fn4123
func Fn4123(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p114.Fn4175
func Fn4175(*base.Module, int32) int32
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p110.Fn4177
func Fn4177(*base.Module, int32, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4181 github.com/goccy/linuxwasm2go/p112.Fn4181
func Fn4181(*base.Module, int64) int64
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4187 github.com/goccy/linuxwasm2go/p108.Fn4187
func Fn4187(*base.Module, int32) int64
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4311 github.com/goccy/linuxwasm2go/p110.Fn4311
func Fn4311(*base.Module, int64, int64, int64)
//go:linkname Fn4319 github.com/goccy/linuxwasm2go/p107.Fn4319
func Fn4319(*base.Module, int64, int64, int32) int64
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4344 github.com/goccy/linuxwasm2go/p65.Fn4344
func Fn4344(*base.Module, int32, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn4348 github.com/goccy/linuxwasm2go/p76.Fn4348
func Fn4348(*base.Module, int64, int64, int64) int64
//go:linkname Fn4349 github.com/goccy/linuxwasm2go/p107.Fn4349
func Fn4349(*base.Module, int32, int64, int32, int64) int64
//go:linkname Fn4360 github.com/goccy/linuxwasm2go/p97.Fn4360
func Fn4360(*base.Module, int64, int64, int64) int64
//go:linkname Fn4374 github.com/goccy/linuxwasm2go/p83.Fn4374
func Fn4374(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4476 github.com/goccy/linuxwasm2go/p67.Fn4476
func Fn4476(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p89.Fn4496
func Fn4496(*base.Module, int64) int32
//go:linkname Fn4509 github.com/goccy/linuxwasm2go/p79.Fn4509
func Fn4509(*base.Module, int64, int64) int32
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p96.Fn4527
func Fn4527(*base.Module, int64)
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4551 github.com/goccy/linuxwasm2go/p93.Fn4551
func Fn4551(*base.Module, int64, int64, int64) int32
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p74.Fn4555
func Fn4555(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p100.Fn4681
func Fn4681(*base.Module, int64, int64, int32) int64
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4755 github.com/goccy/linuxwasm2go/p88.Fn4755
func Fn4755(*base.Module, int64)
//go:linkname Fn4831 github.com/goccy/linuxwasm2go/p102.Fn4831
func Fn4831(*base.Module, int64, int32, int64) int64
//go:linkname Fn4854 github.com/goccy/linuxwasm2go/p112.Fn4854
func Fn4854(*base.Module, int64)
//go:linkname Fn4903 github.com/goccy/linuxwasm2go/p83.Fn4903
func Fn4903(*base.Module, int64) int64
//go:linkname Fn4905 github.com/goccy/linuxwasm2go/p84.Fn4905
func Fn4905(*base.Module, int64)
//go:linkname Fn4982 github.com/goccy/linuxwasm2go/p79.Fn4982
func Fn4982(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5008 github.com/goccy/linuxwasm2go/p92.Fn5008
func Fn5008(*base.Module, int64, int64, int64) int64
//go:linkname Fn5117 github.com/goccy/linuxwasm2go/p95.Fn5117
func Fn5117(*base.Module, int64, int64)
//go:linkname Fn5126 github.com/goccy/linuxwasm2go/p85.Fn5126
func Fn5126(*base.Module, int64, int64) int64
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
//go:linkname Fn5343 github.com/goccy/linuxwasm2go/p70.Fn5343
func Fn5343(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5422 github.com/goccy/linuxwasm2go/p111.Fn5422
func Fn5422(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5429 github.com/goccy/linuxwasm2go/p85.Fn5429
func Fn5429(*base.Module, int64, int64, int64) int64
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5448 github.com/goccy/linuxwasm2go/p112.Fn5448
func Fn5448(*base.Module, int64, int64) int32
//go:linkname Fn5475 github.com/goccy/linuxwasm2go/p114.Fn5475
func Fn5475(*base.Module, int64, int64)
//go:linkname Fn5477 github.com/goccy/linuxwasm2go/p114.Fn5477
func Fn5477(*base.Module, int64)
//go:linkname Fn5480 github.com/goccy/linuxwasm2go/p111.Fn5480
func Fn5480(*base.Module, int64, int64, int64) int32
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn5492 github.com/goccy/linuxwasm2go/p109.Fn5492
func Fn5492(*base.Module, int64)
//go:linkname Fn5502 github.com/goccy/linuxwasm2go/p103.Fn5502
func Fn5502(*base.Module, int64, int64)
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn5551 github.com/goccy/linuxwasm2go/p81.Fn5551
func Fn5551(*base.Module, int64)
//go:linkname Fn5560 github.com/goccy/linuxwasm2go/p21.Fn5560
func Fn5560(*base.Module, int64) int32
//go:linkname Fn5571 github.com/goccy/linuxwasm2go/p19.Fn5571
func Fn5571(*base.Module, int64) int32
//go:linkname Fn5585 github.com/goccy/linuxwasm2go/p100.Fn5585
func Fn5585(*base.Module, int64, int32, int64) int64
//go:linkname Fn5587 github.com/goccy/linuxwasm2go/p40.Fn5587
func Fn5587(*base.Module, int64, int32, int32) int64
//go:linkname Fn5590 github.com/goccy/linuxwasm2go/p52.Fn5590
func Fn5590(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn5595 github.com/goccy/linuxwasm2go/p106.Fn5595
func Fn5595(*base.Module, int64, int64) int32
//go:linkname Fn5616 github.com/goccy/linuxwasm2go/p96.Fn5616
func Fn5616(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p99.Fn5618
func Fn5618(*base.Module, int64, int32, int64) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5779 github.com/goccy/linuxwasm2go/p14.Fn5779
func Fn5779(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5965 github.com/goccy/linuxwasm2go/p103.Fn5965
func Fn5965(*base.Module, int64, int32, int32)
//go:linkname Fn5969 github.com/goccy/linuxwasm2go/p41.Fn5969
func Fn5969(*base.Module, int64, int64, int32)
//go:linkname Fn6030 github.com/goccy/linuxwasm2go/p79.Fn6030
func Fn6030(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6040 github.com/goccy/linuxwasm2go/p3.Fn6040
func Fn6040(*base.Module, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6047 github.com/goccy/linuxwasm2go/p102.Fn6047
func Fn6047(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6062 github.com/goccy/linuxwasm2go/p92.Fn6062
func Fn6062(*base.Module, int64, int32, int64)
//go:linkname Fn6091 github.com/goccy/linuxwasm2go/p95.Fn6091
func Fn6091(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6196 github.com/goccy/linuxwasm2go/p36.Fn6196
func Fn6196(*base.Module, int64, int64) int32
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6457 github.com/goccy/linuxwasm2go/p63.Fn6457
func Fn6457(*base.Module, int64, int64) int32
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p97.Fn6551
func Fn6551(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6684 github.com/goccy/linuxwasm2go/p106.Fn6684
func Fn6684(*base.Module, int64) int32
//go:linkname Fn6778 github.com/goccy/linuxwasm2go/p104.Fn6778
func Fn6778(*base.Module, int64)
//go:linkname Fn6824 github.com/goccy/linuxwasm2go/p96.Fn6824
func Fn6824(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn6834 github.com/goccy/linuxwasm2go/p36.Fn6834
func Fn6834(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn6848 github.com/goccy/linuxwasm2go/p108.Fn6848
func Fn6848(*base.Module, int64)
//go:linkname Fn6851 github.com/goccy/linuxwasm2go/p112.Fn6851
func Fn6851(*base.Module, int64)
//go:linkname Fn7188 github.com/goccy/linuxwasm2go/p35.Fn7188
func Fn7188(*base.Module, int64, int64) int64
//go:linkname Fn7246 github.com/goccy/linuxwasm2go/p31.Fn7246
func Fn7246(*base.Module, int64, int64) int32
//go:linkname Fn7281 github.com/goccy/linuxwasm2go/p114.Fn7281
func Fn7281(*base.Module, int64, int32) int64
//go:linkname Fn7329 github.com/goccy/linuxwasm2go/p97.Fn7329
func Fn7329(*base.Module, int64, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7549 github.com/goccy/linuxwasm2go/p108.Fn7549
func Fn7549(*base.Module, int64) int32
//go:linkname Fn7553 github.com/goccy/linuxwasm2go/p110.Fn7553
func Fn7553(*base.Module, int64, int64, int64) int32
//go:linkname Fn7571 github.com/goccy/linuxwasm2go/p112.Fn7571
func Fn7571(*base.Module, int64)
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7685 github.com/goccy/linuxwasm2go/p103.Fn7685
func Fn7685(*base.Module, int64, int64)
//go:linkname Fn7690 github.com/goccy/linuxwasm2go/p60.Fn7690
func Fn7690(*base.Module, int64) int32
//go:linkname Fn7747 github.com/goccy/linuxwasm2go/p114.Fn7747
func Fn7747(*base.Module, int64) int64
//go:linkname Fn7754 github.com/goccy/linuxwasm2go/p114.Fn7754
func Fn7754(*base.Module, int64) int32
//go:linkname Fn7773 github.com/goccy/linuxwasm2go/p102.Fn7773
func Fn7773(*base.Module, int64)
//go:linkname Fn7802 github.com/goccy/linuxwasm2go/p107.Fn7802
func Fn7802(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn7809 github.com/goccy/linuxwasm2go/p95.Fn7809
func Fn7809(*base.Module, int64)
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7815 github.com/goccy/linuxwasm2go/p73.Fn7815
func Fn7815(*base.Module, int64, int32)
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p109.Fn7821
func Fn7821(*base.Module, int64) int32
//go:linkname Fn7826 github.com/goccy/linuxwasm2go/p72.Fn7826
func Fn7826(*base.Module, int64)
//go:linkname Fn7829 github.com/goccy/linuxwasm2go/p97.Fn7829
func Fn7829(*base.Module, int64)
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p77.Fn7830
func Fn7830(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn7857 github.com/goccy/linuxwasm2go/p112.Fn7857
func Fn7857(*base.Module, int32) int32
//go:linkname Fn7871 github.com/goccy/linuxwasm2go/p87.Fn7871
func Fn7871(*base.Module, int64)
//go:linkname Fn7997 github.com/goccy/linuxwasm2go/p37.Fn7997
func Fn7997(*base.Module, int64, int32, int32) int32
//go:linkname Fn7998 github.com/goccy/linuxwasm2go/p58.Fn7998
func Fn7998(*base.Module, int64, int32)
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p109.Fn8087
func Fn8087(*base.Module, int64)
//go:linkname Fn8101 github.com/goccy/linuxwasm2go/p114.Fn8101
func Fn8101(*base.Module, int64)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8233 github.com/goccy/linuxwasm2go/p108.Fn8233
func Fn8233(*base.Module, int64)
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p99.Fn8275
func Fn8275(*base.Module, int64, int64, int64) int64
//go:linkname Fn8276 github.com/goccy/linuxwasm2go/p97.Fn8276
func Fn8276(*base.Module, int64, int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p60.Fn8299
func Fn8299(*base.Module, int64, int64) int32
//go:linkname Fn8306 github.com/goccy/linuxwasm2go/p108.Fn8306
func Fn8306(*base.Module, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p110.Fn8314
func Fn8314(*base.Module, int64) int32
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p103.Fn8315
func Fn8315(*base.Module, int64, int64) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8327 github.com/goccy/linuxwasm2go/p64.Fn8327
func Fn8327(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8328 github.com/goccy/linuxwasm2go/p60.Fn8328
func Fn8328(*base.Module, int64, int64, int32) int32
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8346 github.com/goccy/linuxwasm2go/p103.Fn8346
func Fn8346(*base.Module, int64, int32, int64) int32
//go:linkname Fn8356 github.com/goccy/linuxwasm2go/p106.Fn8356
func Fn8356(*base.Module, int32, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8390 github.com/goccy/linuxwasm2go/p65.Fn8390
func Fn8390(*base.Module, int64)
//go:linkname Fn8398 github.com/goccy/linuxwasm2go/p77.Fn8398
func Fn8398(*base.Module, int64, int64, int64)
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8470 github.com/goccy/linuxwasm2go/p98.Fn8470
func Fn8470(*base.Module, int64, int32) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8571 github.com/goccy/linuxwasm2go/p78.Fn8571
func Fn8571(*base.Module, int64) int32
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p99.Fn8722
func Fn8722(*base.Module, int64)
//go:linkname Fn8727 github.com/goccy/linuxwasm2go/p112.Fn8727
func Fn8727(*base.Module, int64) int32
//go:linkname Fn8728 github.com/goccy/linuxwasm2go/p107.Fn8728
func Fn8728(*base.Module, int64) int32
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8920 github.com/goccy/linuxwasm2go/p82.Fn8920
func Fn8920(*base.Module) int32
//go:linkname Fn8960 github.com/goccy/linuxwasm2go/p58.Fn8960
func Fn8960(*base.Module, int64)
//go:linkname Fn8993 github.com/goccy/linuxwasm2go/p105.Fn8993
func Fn8993(*base.Module, int64)
//go:linkname Fn9117 github.com/goccy/linuxwasm2go/p95.Fn9117
func Fn9117(*base.Module, int32, int64, int64) int32
//go:linkname Fn9119 github.com/goccy/linuxwasm2go/p97.Fn9119
func Fn9119(*base.Module, int64, int64, int64)
//go:linkname Fn9166 github.com/goccy/linuxwasm2go/p70.Fn9166
func Fn9166(*base.Module, int64, int64, int64) int32
//go:linkname Fn9167 github.com/goccy/linuxwasm2go/p61.Fn9167
func Fn9167(*base.Module, int64)
//go:linkname Fn9174 github.com/goccy/linuxwasm2go/p109.Fn9174
func Fn9174(*base.Module, int64, int64, int32) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9182 github.com/goccy/linuxwasm2go/p105.Fn9182
func Fn9182(*base.Module, int64, int64, int64) int32
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9266 github.com/goccy/linuxwasm2go/p114.Fn9266
func Fn9266(*base.Module, int64)
//go:linkname Fn9267 github.com/goccy/linuxwasm2go/p115.Fn9267
func Fn9267(*base.Module, int64) int64
//go:linkname Fn9282 github.com/goccy/linuxwasm2go/p99.Fn9282
func Fn9282(*base.Module, int64, int64)
//go:linkname Fn9381 github.com/goccy/linuxwasm2go/p109.Fn9381
func Fn9381(*base.Module, int64)
//go:linkname Fn9385 github.com/goccy/linuxwasm2go/p107.Fn9385
func Fn9385(*base.Module, int64)
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9502 github.com/goccy/linuxwasm2go/p102.Fn9502
func Fn9502(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9598 github.com/goccy/linuxwasm2go/p114.Fn9598
func Fn9598(*base.Module, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9610 github.com/goccy/linuxwasm2go/p95.Fn9610
func Fn9610(*base.Module, int32, int64, int64, int64)
//go:linkname Fn9644 github.com/goccy/linuxwasm2go/p105.Fn9644
func Fn9644(*base.Module, int64, int64)
//go:linkname Fn9657 github.com/goccy/linuxwasm2go/p92.Fn9657
func Fn9657(*base.Module, int64, int64, int64) int32
//go:linkname Fn9702 github.com/goccy/linuxwasm2go/p53.Fn9702
func Fn9702(*base.Module, int64) int32
//go:linkname Fn9848 github.com/goccy/linuxwasm2go/p94.Fn9848
func Fn9848(*base.Module) int32
//go:linkname Fn9860 github.com/goccy/linuxwasm2go/p91.Fn9860
func Fn9860(*base.Module, int64, int32)
//go:linkname Fn9905 github.com/goccy/linuxwasm2go/p87.Fn9905
func Fn9905(*base.Module, int64)
//go:linkname Fn9943 github.com/goccy/linuxwasm2go/p107.Fn9943
func Fn9943(*base.Module, int64, int64)
//go:linkname Fn9949 github.com/goccy/linuxwasm2go/p106.Fn9949
func Fn9949(*base.Module, int64, int64, int32)
//go:linkname Fn9952 github.com/goccy/linuxwasm2go/p94.Fn9952
func Fn9952(*base.Module, int64, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10265 github.com/goccy/linuxwasm2go/p114.Fn10265
func Fn10265(*base.Module, int64)
//go:linkname Fn10266 github.com/goccy/linuxwasm2go/p114.Fn10266
func Fn10266(*base.Module, int64) int64
//go:linkname Fn10317 github.com/goccy/linuxwasm2go/p95.Fn10317
func Fn10317(*base.Module, int64, int64, int32) int32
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
//go:linkname Fn10535 github.com/goccy/linuxwasm2go/p96.Fn10535
func Fn10535(*base.Module, int64)
//go:linkname Fn10674 github.com/goccy/linuxwasm2go/p94.Fn10674
func Fn10674(*base.Module, int64)
//go:linkname Fn10793 github.com/goccy/linuxwasm2go/p77.Fn10793
func Fn10793(*base.Module, int64, int32) int32
//go:linkname Fn10978 github.com/goccy/linuxwasm2go/p99.Fn10978
func Fn10978(*base.Module, int64, int64) int32
//go:linkname Fn11381 github.com/goccy/linuxwasm2go/p108.Fn11381
func Fn11381(*base.Module, int64)
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11449 github.com/goccy/linuxwasm2go/p70.Fn11449
func Fn11449(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p94.Fn11457
func Fn11457(*base.Module, int64)
//go:linkname Fn11468 github.com/goccy/linuxwasm2go/p112.Fn11468
func Fn11468(*base.Module, int64)
//go:linkname Fn11469 github.com/goccy/linuxwasm2go/p74.Fn11469
func Fn11469(*base.Module, int64)
//go:linkname Fn11475 github.com/goccy/linuxwasm2go/p81.Fn11475
func Fn11475(*base.Module, int64, int64)
//go:linkname Fn11502 github.com/goccy/linuxwasm2go/p70.Fn11502
func Fn11502(*base.Module, int64, int64, int32)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11548 github.com/goccy/linuxwasm2go/p44.Fn11548
func Fn11548(*base.Module, int64, int64, int32)
//go:linkname Fn11558 github.com/goccy/linuxwasm2go/p82.Fn11558
func Fn11558(*base.Module, int64, int64, int32)
//go:linkname Fn11655 github.com/goccy/linuxwasm2go/p108.Fn11655
func Fn11655(*base.Module, int64, int32) int64
//go:linkname Fn11660 github.com/goccy/linuxwasm2go/p82.Fn11660
func Fn11660(*base.Module, int64, int64, int64, int32)
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11667 github.com/goccy/linuxwasm2go/p82.Fn11667
func Fn11667(*base.Module, int64, int64) int32
//go:linkname Fn11723 github.com/goccy/linuxwasm2go/p83.Fn11723
func Fn11723(*base.Module, int64, int64, int64)
//go:linkname Fn11735 github.com/goccy/linuxwasm2go/p86.Fn11735
func Fn11735(*base.Module, int64, int64) int32
//go:linkname Fn11736 github.com/goccy/linuxwasm2go/p101.Fn11736
func Fn11736(*base.Module, int64, int64)
//go:linkname Fn11799 github.com/goccy/linuxwasm2go/p73.Fn11799
func Fn11799(*base.Module, int64)
//go:linkname Fn11837 github.com/goccy/linuxwasm2go/p101.Fn11837
func Fn11837(*base.Module, int64, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p103.Fn11882
func Fn11882(*base.Module, int64)
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p77.Fn11912
func Fn11912(*base.Module, int64)
//go:linkname Fn11970 github.com/goccy/linuxwasm2go/p75.Fn11970
func Fn11970(*base.Module, int64, int32) int32
//go:linkname Fn12039 github.com/goccy/linuxwasm2go/p79.Fn12039
func Fn12039(*base.Module, int64)
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12153 github.com/goccy/linuxwasm2go/p106.Fn12153
func Fn12153(*base.Module, int64, int32, int64, int32, int32, int64, int64) int64
//go:linkname Fn12242 github.com/goccy/linuxwasm2go/p102.Fn12242
func Fn12242(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn12263 github.com/goccy/linuxwasm2go/p91.Fn12263
func Fn12263(*base.Module, int64)
//go:linkname Fn12264 github.com/goccy/linuxwasm2go/p64.Fn12264
func Fn12264(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn12275 github.com/goccy/linuxwasm2go/p80.Fn12275
func Fn12275(*base.Module, int64, int32, int64) int64
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12580 github.com/goccy/linuxwasm2go/p105.Fn12580
func Fn12580(*base.Module, int64, int32) int32
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12623 github.com/goccy/linuxwasm2go/p33.Fn12623
func Fn12623(*base.Module, int64) int32
//go:linkname Fn12660 github.com/goccy/linuxwasm2go/p94.Fn12660
func Fn12660(*base.Module, int64, int64) int32
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12719 github.com/goccy/linuxwasm2go/p109.Fn12719
func Fn12719(*base.Module, int64)
//go:linkname Fn12720 github.com/goccy/linuxwasm2go/p102.Fn12720
func Fn12720(*base.Module, int64)
//go:linkname Fn12769 github.com/goccy/linuxwasm2go/p111.Fn12769
func Fn12769(*base.Module, int64)
//go:linkname Fn12792 github.com/goccy/linuxwasm2go/p92.Fn12792
func Fn12792(*base.Module, int64, int32) int32
//go:linkname Fn12793 github.com/goccy/linuxwasm2go/p94.Fn12793
func Fn12793(*base.Module, int64, int32)
//go:linkname Fn12913 github.com/goccy/linuxwasm2go/p86.Fn12913
func Fn12913(*base.Module, int64, int64)
//go:linkname Fn12919 github.com/goccy/linuxwasm2go/p107.Fn12919
func Fn12919(*base.Module, int64, int64, int64)
//go:linkname Fn12936 github.com/goccy/linuxwasm2go/p114.Fn12936
func Fn12936(*base.Module, int64, int32) int32
//go:linkname Fn12941 github.com/goccy/linuxwasm2go/p104.Fn12941
func Fn12941(*base.Module, int64, int32, int64) int32
//go:linkname Fn13279 github.com/goccy/linuxwasm2go/p105.Fn13279
func Fn13279(*base.Module, int64, int64) int32
//go:linkname Fn13316 github.com/goccy/linuxwasm2go/p72.Fn13316
func Fn13316(*base.Module, int64, int64, int32) int32
//go:linkname Fn13351 github.com/goccy/linuxwasm2go/p114.Fn13351
func Fn13351(*base.Module, int64) int32
//go:linkname Fn13471 github.com/goccy/linuxwasm2go/p27.Fn13471
func Fn13471(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13539 github.com/goccy/linuxwasm2go/p111.Fn13539
func Fn13539(*base.Module, int64)
//go:linkname Fn13552 github.com/goccy/linuxwasm2go/p114.Fn13552
func Fn13552(*base.Module, int64)
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn13610 github.com/goccy/linuxwasm2go/p65.Fn13610
func Fn13610(*base.Module, int64)
//go:linkname Fn13621 github.com/goccy/linuxwasm2go/p97.Fn13621
func Fn13621(*base.Module, int64)
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p93.Fn13957
func Fn13957(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn13991 github.com/goccy/linuxwasm2go/p67.Fn13991
func Fn13991(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13995 github.com/goccy/linuxwasm2go/p100.Fn13995
func Fn13995(*base.Module, int64) int32
//go:linkname Fn14004 github.com/goccy/linuxwasm2go/p57.Fn14004
func Fn14004(*base.Module, int64, int64) int64
//go:linkname Fn14005 github.com/goccy/linuxwasm2go/p76.Fn14005
func Fn14005(*base.Module, int64, int64) int64
//go:linkname Fn14283 github.com/goccy/linuxwasm2go/p62.Fn14283
func Fn14283(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14294 github.com/goccy/linuxwasm2go/p58.Fn14294
func Fn14294(*base.Module, int64, int32)
//go:linkname Fn14355 github.com/goccy/linuxwasm2go/p43.Fn14355
func Fn14355(*base.Module, int64, int64) int64
//go:linkname Fn14356 github.com/goccy/linuxwasm2go/p48.Fn14356
func Fn14356(*base.Module, int64, int64) int64
//go:linkname Fn14380 github.com/goccy/linuxwasm2go/p64.Fn14380
func Fn14380(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p106.Fn14448
func Fn14448(*base.Module, int64, int64, int32)
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p61.Fn14464
func Fn14464(*base.Module, int64)
//go:linkname Fn14525 github.com/goccy/linuxwasm2go/p46.Fn14525
func Fn14525(*base.Module, int64, int64, int64) int32
//go:linkname Fn14678 github.com/goccy/linuxwasm2go/p109.Fn14678
func Fn14678(*base.Module, int64, int32)
//go:linkname Fn14760 github.com/goccy/linuxwasm2go/p45.Fn14760
func Fn14760(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn14981 github.com/goccy/linuxwasm2go/p72.Fn14981
func Fn14981(*base.Module, int64) int32
//go:linkname Fn14999 github.com/goccy/linuxwasm2go/p109.Fn14999
func Fn14999(*base.Module, int64) int32
//go:linkname Fn15011 github.com/goccy/linuxwasm2go/p33.Fn15011
func Fn15011(*base.Module, int64, int64, int32, int32, int64, int32, int32, int64, int32, int64, int32, int64)
//go:linkname Fn15064 github.com/goccy/linuxwasm2go/p60.Fn15064
func Fn15064(*base.Module, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn15201 github.com/goccy/linuxwasm2go/p115.Fn15201
func Fn15201(*base.Module, int64) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15271 github.com/goccy/linuxwasm2go/p65.Fn15271
func Fn15271(*base.Module, int64)
//go:linkname Fn15333 github.com/goccy/linuxwasm2go/p65.Fn15333
func Fn15333(*base.Module, int64)
//go:linkname Fn15336 github.com/goccy/linuxwasm2go/p100.Fn15336
func Fn15336(*base.Module, int64) int64
//go:linkname Fn15337 github.com/goccy/linuxwasm2go/p88.Fn15337
func Fn15337(*base.Module, int64, int32)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15393 github.com/goccy/linuxwasm2go/p77.Fn15393
func Fn15393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15421 github.com/goccy/linuxwasm2go/p62.Fn15421
func Fn15421(*base.Module, int64) int32
//go:linkname Fn15427 github.com/goccy/linuxwasm2go/p87.Fn15427
func Fn15427(*base.Module, int64, int32) int32
//go:linkname Fn15429 github.com/goccy/linuxwasm2go/p99.Fn15429
func Fn15429(*base.Module, int64, int32) int32
//go:linkname Fn15471 github.com/goccy/linuxwasm2go/p56.Fn15471
func Fn15471(*base.Module, int64, int64, int32) int32
//go:linkname Fn15566 github.com/goccy/linuxwasm2go/p94.Fn15566
func Fn15566(*base.Module, int64)
//go:linkname Fn15638 github.com/goccy/linuxwasm2go/p89.Fn15638
func Fn15638(*base.Module, int64)
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15726 github.com/goccy/linuxwasm2go/p101.Fn15726
func Fn15726(*base.Module, int64, int64, int64) int32
//go:linkname Fn15729 github.com/goccy/linuxwasm2go/p86.Fn15729
func Fn15729(*base.Module, int64, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15763 github.com/goccy/linuxwasm2go/p112.Fn15763
func Fn15763(*base.Module, int64)
//go:linkname Fn15769 github.com/goccy/linuxwasm2go/p114.Fn15769
func Fn15769(*base.Module, int64, int32)
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p86.Fn15782
func Fn15782(*base.Module, int64) int64
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p112.Fn15803
func Fn15803(*base.Module, int64, int64) int64
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15841 github.com/goccy/linuxwasm2go/p111.Fn15841
func Fn15841(*base.Module, int64) int64
//go:linkname Fn15842 github.com/goccy/linuxwasm2go/p112.Fn15842
func Fn15842(*base.Module, int64) int64
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15877 github.com/goccy/linuxwasm2go/p114.Fn15877
func Fn15877(*base.Module, int64, int64, int32) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
//go:linkname Fn15923 github.com/goccy/linuxwasm2go/p106.Fn15923
func Fn15923(*base.Module, int64, int64) int64
//go:linkname Fn15927 github.com/goccy/linuxwasm2go/p71.Fn15927
func Fn15927(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p93.Fn15933
func Fn15933(*base.Module, int64)
//go:linkname Fn16963 github.com/goccy/linuxwasm2go/p2.Fn16963
func Fn16963(*base.Module, int64, int64, int32)
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
//go:linkname Fn17058 github.com/goccy/linuxwasm2go/p115.Fn17058
func Fn17058(*base.Module, int64)
