//go:build !(linux || darwin) || !arm64 && !amd64

package p109

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn158 github.com/goccy/linuxwasm2go/p113.Fn158
func Fn158(*base.Module) int64
//go:linkname Fn159 github.com/goccy/linuxwasm2go/p52.Fn159
func Fn159(*base.Module, int64)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn168 github.com/goccy/linuxwasm2go/p114.Fn168
func Fn168(*base.Module)
//go:linkname Fn190 github.com/goccy/linuxwasm2go/p75.Fn190
func Fn190(*base.Module)
//go:linkname Fn214 github.com/goccy/linuxwasm2go/p114.Fn214
func Fn214(*base.Module, int64, int64) int64
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn225 github.com/goccy/linuxwasm2go/p41.Fn225
func Fn225(*base.Module, int64)
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn247 github.com/goccy/linuxwasm2go/p101.Fn247
func Fn247(*base.Module, int32) int32
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p114.Fn278
func Fn278(*base.Module, int64)
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn284 github.com/goccy/linuxwasm2go/p101.Fn284
func Fn284(*base.Module, int64, int32) int64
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
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p114.Fn422
func Fn422(*base.Module, int64, int32) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn433 github.com/goccy/linuxwasm2go/p113.Fn433
func Fn433(*base.Module, int64, int32) int32
//go:linkname Fn439 github.com/goccy/linuxwasm2go/p92.Fn439
func Fn439(*base.Module, int64)
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn464 github.com/goccy/linuxwasm2go/p101.Fn464
func Fn464(*base.Module, int32, int64, int64) int32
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
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn688 github.com/goccy/linuxwasm2go/p113.Fn688
func Fn688(*base.Module, int64, int32) int64
//go:linkname Fn693 github.com/goccy/linuxwasm2go/p111.Fn693
func Fn693(*base.Module, int64) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p104.Fn709
func Fn709(*base.Module)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p104.Fn763
func Fn763(*base.Module, int64)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p59.Fn790
func Fn790(*base.Module, int64, int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p114.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn798 github.com/goccy/linuxwasm2go/p110.Fn798
func Fn798(*base.Module, int64)
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p110.Fn799
func Fn799(*base.Module, int64)
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn913 github.com/goccy/linuxwasm2go/p63.Fn913
func Fn913(*base.Module, int32) int32
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn946 github.com/goccy/linuxwasm2go/p111.Fn946
func Fn946(*base.Module, int64) int64
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p56.Fn1014
func Fn1014(*base.Module, int64)
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1116 github.com/goccy/linuxwasm2go/p76.Fn1116
func Fn1116(*base.Module, int64, int32)
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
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
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p114.Fn1339
func Fn1339(*base.Module, int64)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1343 github.com/goccy/linuxwasm2go/p106.Fn1343
func Fn1343(*base.Module, int64) int32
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
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p79.Fn1353
func Fn1353(*base.Module, int64, int32, int64)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p110.Fn1366
func Fn1366(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1369 github.com/goccy/linuxwasm2go/p114.Fn1369
func Fn1369(*base.Module, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1559 github.com/goccy/linuxwasm2go/p114.Fn1559
func Fn1559(*base.Module, int64)
//go:linkname Fn1564 github.com/goccy/linuxwasm2go/p66.Fn1564
func Fn1564(*base.Module, int64, int32) int32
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
//go:linkname Fn1670 github.com/goccy/linuxwasm2go/p93.Fn1670
func Fn1670(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1747 github.com/goccy/linuxwasm2go/p110.Fn1747
func Fn1747(*base.Module, int32) int64
//go:linkname Fn1749 github.com/goccy/linuxwasm2go/p78.Fn1749
func Fn1749(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1789 github.com/goccy/linuxwasm2go/p94.Fn1789
func Fn1789(*base.Module, int64)
//go:linkname Fn1798 github.com/goccy/linuxwasm2go/p97.Fn1798
func Fn1798(*base.Module, int64)
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p68.Fn2061
func Fn2061(*base.Module, int64, int64, int64) int32
//go:linkname Fn2066 github.com/goccy/linuxwasm2go/p82.Fn2066
func Fn2066(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p57.Fn2073
func Fn2073(*base.Module, int32)
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2138 github.com/goccy/linuxwasm2go/p64.Fn2138
func Fn2138(*base.Module, int64)
//go:linkname Fn2139 github.com/goccy/linuxwasm2go/p98.Fn2139
func Fn2139(*base.Module, int64) int64
//go:linkname Fn2140 github.com/goccy/linuxwasm2go/p102.Fn2140
func Fn2140(*base.Module, int64)
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p106.Fn2221
func Fn2221(*base.Module, int64)
//go:linkname Fn2282 github.com/goccy/linuxwasm2go/p67.Fn2282
func Fn2282(*base.Module)
//go:linkname Fn2289 github.com/goccy/linuxwasm2go/p50.Fn2289
func Fn2289(*base.Module, int64, int32)
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p108.Fn2318
func Fn2318(*base.Module, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2414 github.com/goccy/linuxwasm2go/p11.Fn2414
func Fn2414(*base.Module, int64, int64) int64
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p114.Fn2456
func Fn2456(*base.Module, int32)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2501 github.com/goccy/linuxwasm2go/p63.Fn2501
func Fn2501(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p73.Fn2547
func Fn2547(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2624 github.com/goccy/linuxwasm2go/p77.Fn2624
func Fn2624(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2682 github.com/goccy/linuxwasm2go/p59.Fn2682
func Fn2682(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2776 github.com/goccy/linuxwasm2go/p101.Fn2776
func Fn2776(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2874 github.com/goccy/linuxwasm2go/p114.Fn2874
func Fn2874(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2974 github.com/goccy/linuxwasm2go/p25.Fn2974
func Fn2974(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p65.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn2999 github.com/goccy/linuxwasm2go/p75.Fn2999
func Fn2999(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p67.Fn3051
func Fn3051(*base.Module, int64)
//go:linkname Fn3147 github.com/goccy/linuxwasm2go/p67.Fn3147
func Fn3147(*base.Module, int64, int32) int32
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3223 github.com/goccy/linuxwasm2go/p74.Fn3223
func Fn3223(*base.Module, int64, int32, int64, int64, int64, int64)
//go:linkname Fn3224 github.com/goccy/linuxwasm2go/p83.Fn3224
func Fn3224(*base.Module, int64, int32, int64, int64)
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
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p67.Fn3404
func Fn3404(*base.Module, int64, int64, int32) int32
//go:linkname Fn3440 github.com/goccy/linuxwasm2go/p71.Fn3440
func Fn3440(*base.Module) int32
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3496 github.com/goccy/linuxwasm2go/p102.Fn3496
func Fn3496(*base.Module, int64, int64) int64
//go:linkname Fn3497 github.com/goccy/linuxwasm2go/p104.Fn3497
func Fn3497(*base.Module, int64, int32, int32, int64)
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p49.Fn3499
func Fn3499(*base.Module, int64, int64)
//go:linkname Fn3504 github.com/goccy/linuxwasm2go/p102.Fn3504
func Fn3504(*base.Module, int64, int32)
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p56.Fn3505
func Fn3505(*base.Module, int64, int32)
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p69.Fn3506
func Fn3506(*base.Module, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3542 github.com/goccy/linuxwasm2go/p83.Fn3542
func Fn3542(*base.Module, int64, int64)
//go:linkname Fn3543 github.com/goccy/linuxwasm2go/p102.Fn3543
func Fn3543(*base.Module, int64)
//go:linkname Fn3649 github.com/goccy/linuxwasm2go/p74.Fn3649
func Fn3649(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3668 github.com/goccy/linuxwasm2go/p50.Fn3668
func Fn3668(*base.Module, int64, int64) int32
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3689 github.com/goccy/linuxwasm2go/p90.Fn3689
func Fn3689(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn3702 github.com/goccy/linuxwasm2go/p75.Fn3702
func Fn3702(*base.Module, int64, int64, int64) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3736 github.com/goccy/linuxwasm2go/p101.Fn3736
func Fn3736(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3737 github.com/goccy/linuxwasm2go/p91.Fn3737
func Fn3737(*base.Module, int64, int64, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3748 github.com/goccy/linuxwasm2go/p96.Fn3748
func Fn3748(*base.Module, int64)
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p104.Fn3752
func Fn3752(*base.Module, int64)
//go:linkname Fn3755 github.com/goccy/linuxwasm2go/p47.Fn3755
func Fn3755(*base.Module, int64)
//go:linkname Fn3784 github.com/goccy/linuxwasm2go/p107.Fn3784
func Fn3784(*base.Module, int64, int64)
//go:linkname Fn3797 github.com/goccy/linuxwasm2go/p61.Fn3797
func Fn3797(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3812 github.com/goccy/linuxwasm2go/p78.Fn3812
func Fn3812(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3886 github.com/goccy/linuxwasm2go/p80.Fn3886
func Fn3886(*base.Module, int64, int64, int32) int32
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p104.Fn3917
func Fn3917(*base.Module, int64, int64, int32) int64
//go:linkname Fn3918 github.com/goccy/linuxwasm2go/p87.Fn3918
func Fn3918(*base.Module, int64, int64, int64) int32
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p105.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p73.Fn4037
func Fn4037(*base.Module, int64, int64, int64)
//go:linkname Fn4040 github.com/goccy/linuxwasm2go/p98.Fn4040
func Fn4040(*base.Module, int64, int32)
//go:linkname Fn4053 github.com/goccy/linuxwasm2go/p113.Fn4053
func Fn4053(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p91.Fn4064
func Fn4064(*base.Module, int64, int64) int64
//go:linkname Fn4075 github.com/goccy/linuxwasm2go/p100.Fn4075
func Fn4075(*base.Module, int64, int64)
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p112.Fn4087
func Fn4087(*base.Module, int64)
//go:linkname Fn4088 github.com/goccy/linuxwasm2go/p113.Fn4088
func Fn4088(*base.Module, int64)
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4090 github.com/goccy/linuxwasm2go/p111.Fn4090
func Fn4090(*base.Module, int64)
//go:linkname Fn4102 github.com/goccy/linuxwasm2go/p111.Fn4102
func Fn4102(*base.Module) int32
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p114.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4126 github.com/goccy/linuxwasm2go/p94.Fn4126
func Fn4126(*base.Module, int64, int32) int32
//go:linkname Fn4134 github.com/goccy/linuxwasm2go/p110.Fn4134
func Fn4134(*base.Module, int64, int32, int32)
//go:linkname Fn4135 github.com/goccy/linuxwasm2go/p107.Fn4135
func Fn4135(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4141 github.com/goccy/linuxwasm2go/p114.Fn4141
func Fn4141(*base.Module, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4144 github.com/goccy/linuxwasm2go/p114.Fn4144
func Fn4144(*base.Module, int64, int64, int32) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p58.Fn4169
func Fn4169(*base.Module, int64, int64) int64
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4228 github.com/goccy/linuxwasm2go/p105.Fn4228
func Fn4228(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4239 github.com/goccy/linuxwasm2go/p90.Fn4239
func Fn4239(*base.Module, int64)
//go:linkname Fn4269 github.com/goccy/linuxwasm2go/p106.Fn4269
func Fn4269(*base.Module, int64)
//go:linkname Fn4374 github.com/goccy/linuxwasm2go/p83.Fn4374
func Fn4374(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p106.Fn4442
func Fn4442(*base.Module, int64) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4477 github.com/goccy/linuxwasm2go/p82.Fn4477
func Fn4477(*base.Module, int64, int64, int64) int64
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p89.Fn4496
func Fn4496(*base.Module, int64) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4562 github.com/goccy/linuxwasm2go/p85.Fn4562
func Fn4562(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p100.Fn4681
func Fn4681(*base.Module, int64, int64, int32) int64
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn4706 github.com/goccy/linuxwasm2go/p45.Fn4706
func Fn4706(*base.Module, int64)
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4854 github.com/goccy/linuxwasm2go/p112.Fn4854
func Fn4854(*base.Module, int64)
//go:linkname Fn4925 github.com/goccy/linuxwasm2go/p43.Fn4925
func Fn4925(*base.Module, int64, int32) int32
//go:linkname Fn4973 github.com/goccy/linuxwasm2go/p18.Fn4973
func Fn4973(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn5006 github.com/goccy/linuxwasm2go/p79.Fn5006
func Fn5006(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p54.Fn5012
func Fn5012(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p106.Fn5036
func Fn5036(*base.Module, int64, int64) int32
//go:linkname Fn5038 github.com/goccy/linuxwasm2go/p74.Fn5038
func Fn5038(*base.Module, int64, int64) int32
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5253 github.com/goccy/linuxwasm2go/p105.Fn5253
func Fn5253(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn5258 github.com/goccy/linuxwasm2go/p80.Fn5258
func Fn5258(*base.Module, int64, int64)
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5340 github.com/goccy/linuxwasm2go/p70.Fn5340
func Fn5340(*base.Module, int64)
//go:linkname Fn5345 github.com/goccy/linuxwasm2go/p113.Fn5345
func Fn5345(*base.Module, int64)
//go:linkname Fn5401 github.com/goccy/linuxwasm2go/p88.Fn5401
func Fn5401(*base.Module, int64, int64) int32
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5422 github.com/goccy/linuxwasm2go/p111.Fn5422
func Fn5422(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5429 github.com/goccy/linuxwasm2go/p85.Fn5429
func Fn5429(*base.Module, int64, int64, int64) int64
//go:linkname Fn5432 github.com/goccy/linuxwasm2go/p64.Fn5432
func Fn5432(*base.Module, int64)
//go:linkname Fn5433 github.com/goccy/linuxwasm2go/p112.Fn5433
func Fn5433(*base.Module, int64)
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5443 github.com/goccy/linuxwasm2go/p66.Fn5443
func Fn5443(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5448 github.com/goccy/linuxwasm2go/p112.Fn5448
func Fn5448(*base.Module, int64, int64) int32
//go:linkname Fn5471 github.com/goccy/linuxwasm2go/p108.Fn5471
func Fn5471(*base.Module, int64, int64) int32
//go:linkname Fn5473 github.com/goccy/linuxwasm2go/p113.Fn5473
func Fn5473(*base.Module, int64, int64) int64
//go:linkname Fn5474 github.com/goccy/linuxwasm2go/p114.Fn5474
func Fn5474(*base.Module, int64)
//go:linkname Fn5475 github.com/goccy/linuxwasm2go/p114.Fn5475
func Fn5475(*base.Module, int64, int64)
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn5811 github.com/goccy/linuxwasm2go/p52.Fn5811
func Fn5811(*base.Module, int64, int64, int64) int32
//go:linkname Fn5820 github.com/goccy/linuxwasm2go/p69.Fn5820
func Fn5820(*base.Module, int64, int32, int32) int32
//go:linkname Fn5889 github.com/goccy/linuxwasm2go/p75.Fn5889
func Fn5889(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6112 github.com/goccy/linuxwasm2go/p56.Fn6112
func Fn6112(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6480 github.com/goccy/linuxwasm2go/p63.Fn6480
func Fn6480(*base.Module, int64, int64) int32
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p74.Fn6508
func Fn6508(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6651 github.com/goccy/linuxwasm2go/p19.Fn6651
func Fn6651(*base.Module, int64, int64, int64) int64
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p47.Fn6879
func Fn6879(*base.Module, int64) int32
//go:linkname Fn6904 github.com/goccy/linuxwasm2go/p87.Fn6904
func Fn6904(*base.Module, int64, int64)
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p83.Fn6986
func Fn6986(*base.Module, int64, int64) int64
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p103.Fn7019
func Fn7019(*base.Module, int64, int32) int64
//go:linkname Fn7188 github.com/goccy/linuxwasm2go/p35.Fn7188
func Fn7188(*base.Module, int64, int64) int64
//go:linkname Fn7209 github.com/goccy/linuxwasm2go/p62.Fn7209
func Fn7209(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7271 github.com/goccy/linuxwasm2go/p110.Fn7271
func Fn7271(*base.Module, int64)
//go:linkname Fn7323 github.com/goccy/linuxwasm2go/p31.Fn7323
func Fn7323(*base.Module, int32, int64, int32, int64) int64
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p105.Fn7392
func Fn7392(*base.Module, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7524 github.com/goccy/linuxwasm2go/p87.Fn7524
func Fn7524(*base.Module, int64, int64) int32
//go:linkname Fn7533 github.com/goccy/linuxwasm2go/p95.Fn7533
func Fn7533(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7542 github.com/goccy/linuxwasm2go/p111.Fn7542
func Fn7542(*base.Module, int64) int32
//go:linkname Fn7546 github.com/goccy/linuxwasm2go/p111.Fn7546
func Fn7546(*base.Module, int64, int64, int64) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7569 github.com/goccy/linuxwasm2go/p111.Fn7569
func Fn7569(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p77.Fn7678
func Fn7678(*base.Module, int64, int32, int32) int64
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7754 github.com/goccy/linuxwasm2go/p114.Fn7754
func Fn7754(*base.Module, int64) int32
//go:linkname Fn7809 github.com/goccy/linuxwasm2go/p95.Fn7809
func Fn7809(*base.Module, int64)
//go:linkname Fn7864 github.com/goccy/linuxwasm2go/p108.Fn7864
func Fn7864(*base.Module, int64)
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7989 github.com/goccy/linuxwasm2go/p97.Fn7989
func Fn7989(*base.Module, int64, int32)
//go:linkname Fn7995 github.com/goccy/linuxwasm2go/p104.Fn7995
func Fn7995(*base.Module, int64)
//go:linkname Fn8069 github.com/goccy/linuxwasm2go/p114.Fn8069
func Fn8069(*base.Module, int64)
//go:linkname Fn8071 github.com/goccy/linuxwasm2go/p35.Fn8071
func Fn8071(*base.Module, int64) int32
//go:linkname Fn8088 github.com/goccy/linuxwasm2go/p56.Fn8088
func Fn8088(*base.Module, int64)
//go:linkname Fn8128 github.com/goccy/linuxwasm2go/p17.Fn8128
func Fn8128(*base.Module, int64, int32) int32
//go:linkname Fn8223 github.com/goccy/linuxwasm2go/p107.Fn8223
func Fn8223(*base.Module, int64, int32, int32)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8283 github.com/goccy/linuxwasm2go/p71.Fn8283
func Fn8283(*base.Module, int64, int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p60.Fn8299
func Fn8299(*base.Module, int64, int64) int32
//go:linkname Fn8305 github.com/goccy/linuxwasm2go/p82.Fn8305
func Fn8305(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p110.Fn8314
func Fn8314(*base.Module, int64) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8346 github.com/goccy/linuxwasm2go/p103.Fn8346
func Fn8346(*base.Module, int64, int32, int64) int32
//go:linkname Fn8351 github.com/goccy/linuxwasm2go/p105.Fn8351
func Fn8351(*base.Module, int64, int64) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8450 github.com/goccy/linuxwasm2go/p94.Fn8450
func Fn8450(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8469 github.com/goccy/linuxwasm2go/p100.Fn8469
func Fn8469(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn8488 github.com/goccy/linuxwasm2go/p72.Fn8488
func Fn8488(*base.Module, int64)
//go:linkname Fn8571 github.com/goccy/linuxwasm2go/p78.Fn8571
func Fn8571(*base.Module, int64) int32
//go:linkname Fn8572 github.com/goccy/linuxwasm2go/p113.Fn8572
func Fn8572(*base.Module, int64)
//go:linkname Fn8600 github.com/goccy/linuxwasm2go/p112.Fn8600
func Fn8600(*base.Module, int64)
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p101.Fn8662
func Fn8662(*base.Module, int64, int32, int32) int32
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8971 github.com/goccy/linuxwasm2go/p27.Fn8971
func Fn8971(*base.Module, int64) int32
//go:linkname Fn9130 github.com/goccy/linuxwasm2go/p100.Fn9130
func Fn9130(*base.Module, int64)
//go:linkname Fn9167 github.com/goccy/linuxwasm2go/p61.Fn9167
func Fn9167(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9282 github.com/goccy/linuxwasm2go/p99.Fn9282
func Fn9282(*base.Module, int64, int64)
//go:linkname Fn9346 github.com/goccy/linuxwasm2go/p113.Fn9346
func Fn9346(*base.Module, int64, int64)
//go:linkname Fn9350 github.com/goccy/linuxwasm2go/p107.Fn9350
func Fn9350(*base.Module, int64)
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p71.Fn9353
func Fn9353(*base.Module, int64)
//go:linkname Fn9468 github.com/goccy/linuxwasm2go/p114.Fn9468
func Fn9468(*base.Module, int64) int32
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9515 github.com/goccy/linuxwasm2go/p105.Fn9515
func Fn9515(*base.Module, int64)
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9681 github.com/goccy/linuxwasm2go/p15.Fn9681
func Fn9681(*base.Module, int64, int32) int32
//go:linkname Fn9685 github.com/goccy/linuxwasm2go/p45.Fn9685
func Fn9685(*base.Module, int64, int64) int32
//go:linkname Fn9690 github.com/goccy/linuxwasm2go/p30.Fn9690
func Fn9690(*base.Module, int64, int64, int64)
//go:linkname Fn9702 github.com/goccy/linuxwasm2go/p53.Fn9702
func Fn9702(*base.Module, int64) int32
//go:linkname Fn9715 github.com/goccy/linuxwasm2go/p89.Fn9715
func Fn9715(*base.Module, int64, int64, int64) int64
//go:linkname Fn9746 github.com/goccy/linuxwasm2go/p77.Fn9746
func Fn9746(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn9784 github.com/goccy/linuxwasm2go/p113.Fn9784
func Fn9784(*base.Module, int64) int64
//go:linkname Fn9785 github.com/goccy/linuxwasm2go/p113.Fn9785
func Fn9785(*base.Module, int64) int64
//go:linkname Fn9786 github.com/goccy/linuxwasm2go/p110.Fn9786
func Fn9786(*base.Module, int64) int64
//go:linkname Fn9789 github.com/goccy/linuxwasm2go/p110.Fn9789
func Fn9789(*base.Module, int64, int64) int64
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn9983 github.com/goccy/linuxwasm2go/p110.Fn9983
func Fn9983(*base.Module, int64, int64)
//go:linkname Fn9996 github.com/goccy/linuxwasm2go/p83.Fn9996
func Fn9996(*base.Module, int64) int64
//go:linkname Fn10085 github.com/goccy/linuxwasm2go/p46.Fn10085
func Fn10085(*base.Module, int64, int32)
//go:linkname Fn10321 github.com/goccy/linuxwasm2go/p108.Fn10321
func Fn10321(*base.Module, int64, int64)
//go:linkname Fn10346 github.com/goccy/linuxwasm2go/p92.Fn10346
func Fn10346(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10369 github.com/goccy/linuxwasm2go/p88.Fn10369
func Fn10369(*base.Module, int64) int32
//go:linkname Fn10665 github.com/goccy/linuxwasm2go/p52.Fn10665
func Fn10665(*base.Module, int64, int32, int32, int32)
//go:linkname Fn10961 github.com/goccy/linuxwasm2go/p94.Fn10961
func Fn10961(*base.Module, int64, int32) int64
//go:linkname Fn11381 github.com/goccy/linuxwasm2go/p108.Fn11381
func Fn11381(*base.Module, int64)
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p83.Fn11389
func Fn11389(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11449 github.com/goccy/linuxwasm2go/p70.Fn11449
func Fn11449(*base.Module, int64, int64) int32
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11472 github.com/goccy/linuxwasm2go/p91.Fn11472
func Fn11472(*base.Module, int64)
//go:linkname Fn11528 github.com/goccy/linuxwasm2go/p112.Fn11528
func Fn11528(*base.Module, int64, int64) int64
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
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11571 github.com/goccy/linuxwasm2go/p111.Fn11571
func Fn11571(*base.Module, int64, int32)
//go:linkname Fn11582 github.com/goccy/linuxwasm2go/p68.Fn11582
func Fn11582(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11706 github.com/goccy/linuxwasm2go/p100.Fn11706
func Fn11706(*base.Module, int64, int64) int64
//go:linkname Fn11709 github.com/goccy/linuxwasm2go/p111.Fn11709
func Fn11709(*base.Module, int64, int32) int64
//go:linkname Fn11727 github.com/goccy/linuxwasm2go/p96.Fn11727
func Fn11727(*base.Module, int64)
//go:linkname Fn11813 github.com/goccy/linuxwasm2go/p96.Fn11813
func Fn11813(*base.Module, int64, int32, int32) int32
//go:linkname Fn11818 github.com/goccy/linuxwasm2go/p112.Fn11818
func Fn11818(*base.Module, int64, int32, int64) int32
//go:linkname Fn11819 github.com/goccy/linuxwasm2go/p79.Fn11819
func Fn11819(*base.Module, int64, int32, int64) int32
//go:linkname Fn11827 github.com/goccy/linuxwasm2go/p114.Fn11827
func Fn11827(*base.Module, int64, int64) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p103.Fn11882
func Fn11882(*base.Module, int64)
//go:linkname Fn11890 github.com/goccy/linuxwasm2go/p55.Fn11890
func Fn11890(*base.Module, int64)
//go:linkname Fn11893 github.com/goccy/linuxwasm2go/p100.Fn11893
func Fn11893(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11917 github.com/goccy/linuxwasm2go/p91.Fn11917
func Fn11917(*base.Module, int64, int64, int64) int64
//go:linkname Fn11919 github.com/goccy/linuxwasm2go/p37.Fn11919
func Fn11919(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn11929 github.com/goccy/linuxwasm2go/p37.Fn11929
func Fn11929(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn11947 github.com/goccy/linuxwasm2go/p57.Fn11947
func Fn11947(*base.Module, int64, int64) int32
//go:linkname Fn11951 github.com/goccy/linuxwasm2go/p73.Fn11951
func Fn11951(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p64.Fn11985
func Fn11985(*base.Module, int64, int32) int64
//go:linkname Fn11986 github.com/goccy/linuxwasm2go/p15.Fn11986
func Fn11986(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn12032 github.com/goccy/linuxwasm2go/p114.Fn12032
func Fn12032(*base.Module) int32
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12458 github.com/goccy/linuxwasm2go/p67.Fn12458
func Fn12458(*base.Module, int64) int64
//go:linkname Fn12543 github.com/goccy/linuxwasm2go/p104.Fn12543
func Fn12543(*base.Module, int64)
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12584 github.com/goccy/linuxwasm2go/p98.Fn12584
func Fn12584(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12585 github.com/goccy/linuxwasm2go/p61.Fn12585
func Fn12585(*base.Module, int64, int32, int64) int64
//go:linkname Fn12597 github.com/goccy/linuxwasm2go/p107.Fn12597
func Fn12597(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn12627 github.com/goccy/linuxwasm2go/p108.Fn12627
func Fn12627(*base.Module, int64, int32, int32, int64, int32, int32) int64
//go:linkname Fn12669 github.com/goccy/linuxwasm2go/p80.Fn12669
func Fn12669(*base.Module, int64, int64) int64
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12672 github.com/goccy/linuxwasm2go/p97.Fn12672
func Fn12672(*base.Module, int64, int32, int32) int64
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12680 github.com/goccy/linuxwasm2go/p113.Fn12680
func Fn12680(*base.Module, int64, int64)
//go:linkname Fn12681 github.com/goccy/linuxwasm2go/p113.Fn12681
func Fn12681(*base.Module, int64)
//go:linkname Fn12691 github.com/goccy/linuxwasm2go/p108.Fn12691
func Fn12691(*base.Module, int64, int64, int64)
//go:linkname Fn12720 github.com/goccy/linuxwasm2go/p102.Fn12720
func Fn12720(*base.Module, int64)
//go:linkname Fn12763 github.com/goccy/linuxwasm2go/p95.Fn12763
func Fn12763(*base.Module, int64)
//go:linkname Fn12769 github.com/goccy/linuxwasm2go/p111.Fn12769
func Fn12769(*base.Module, int64)
//go:linkname Fn12778 github.com/goccy/linuxwasm2go/p76.Fn12778
func Fn12778(*base.Module, int64, int32) int32
//go:linkname Fn12848 github.com/goccy/linuxwasm2go/p79.Fn12848
func Fn12848(*base.Module, int64, int64, int64)
//go:linkname Fn12849 github.com/goccy/linuxwasm2go/p38.Fn12849
func Fn12849(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn12855 github.com/goccy/linuxwasm2go/p38.Fn12855
func Fn12855(*base.Module, int64, int64, int64, int64, int32, int32)
//go:linkname Fn13064 github.com/goccy/linuxwasm2go/p64.Fn13064
func Fn13064(*base.Module, int64, int64, int64) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13612 github.com/goccy/linuxwasm2go/p23.Fn13612
func Fn13612(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn13695 github.com/goccy/linuxwasm2go/p53.Fn13695
func Fn13695(*base.Module, int64)
//go:linkname Fn13696 github.com/goccy/linuxwasm2go/p88.Fn13696
func Fn13696(*base.Module, int64) int32
//go:linkname Fn13697 github.com/goccy/linuxwasm2go/p18.Fn13697
func Fn13697(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn13945 github.com/goccy/linuxwasm2go/p114.Fn13945
func Fn13945(*base.Module, int64, int32) int64
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p93.Fn13957
func Fn13957(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn13959 github.com/goccy/linuxwasm2go/p98.Fn13959
func Fn13959(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14032 github.com/goccy/linuxwasm2go/p78.Fn14032
func Fn14032(*base.Module, int64, int32)
//go:linkname Fn14044 github.com/goccy/linuxwasm2go/p103.Fn14044
func Fn14044(*base.Module, int64, int64) int64
//go:linkname Fn14047 github.com/goccy/linuxwasm2go/p66.Fn14047
func Fn14047(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn14074 github.com/goccy/linuxwasm2go/p74.Fn14074
func Fn14074(*base.Module, int64) int32
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p31.Fn14285
func Fn14285(*base.Module, int64, int32) int32
//go:linkname Fn14333 github.com/goccy/linuxwasm2go/p84.Fn14333
func Fn14333(*base.Module, int64)
//go:linkname Fn14445 github.com/goccy/linuxwasm2go/p66.Fn14445
func Fn14445(*base.Module, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn14499 github.com/goccy/linuxwasm2go/p64.Fn14499
func Fn14499(*base.Module, int64, int64, int32)
//go:linkname Fn14687 github.com/goccy/linuxwasm2go/p100.Fn14687
func Fn14687(*base.Module, int64, int64) int64
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn14713 github.com/goccy/linuxwasm2go/p112.Fn14713
func Fn14713(*base.Module, int64, int64, int32) int64
//go:linkname Fn14714 github.com/goccy/linuxwasm2go/p112.Fn14714
func Fn14714(*base.Module, int64)
//go:linkname Fn14715 github.com/goccy/linuxwasm2go/p113.Fn14715
func Fn14715(*base.Module, int64, int64)
//go:linkname Fn14718 github.com/goccy/linuxwasm2go/p111.Fn14718
func Fn14718(*base.Module, int64, int64, int32)
//go:linkname Fn14756 github.com/goccy/linuxwasm2go/p96.Fn14756
func Fn14756(*base.Module, int64, int32)
//go:linkname Fn14768 github.com/goccy/linuxwasm2go/p32.Fn14768
func Fn14768(*base.Module, int64, int32)
//go:linkname Fn14981 github.com/goccy/linuxwasm2go/p72.Fn14981
func Fn14981(*base.Module, int64) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15418 github.com/goccy/linuxwasm2go/p105.Fn15418
func Fn15418(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15458 github.com/goccy/linuxwasm2go/p110.Fn15458
func Fn15458(*base.Module, int64)
//go:linkname Fn15459 github.com/goccy/linuxwasm2go/p97.Fn15459
func Fn15459(*base.Module, int64, int32) int32
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15608 github.com/goccy/linuxwasm2go/p103.Fn15608
func Fn15608(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15719 github.com/goccy/linuxwasm2go/p61.Fn15719
func Fn15719(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15726 github.com/goccy/linuxwasm2go/p101.Fn15726
func Fn15726(*base.Module, int64, int64, int64) int32
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15735 github.com/goccy/linuxwasm2go/p113.Fn15735
func Fn15735(*base.Module, int64, int64, int64)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p110.Fn15740
func Fn15740(*base.Module, int64)
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15748 github.com/goccy/linuxwasm2go/p108.Fn15748
func Fn15748(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15755 github.com/goccy/linuxwasm2go/p114.Fn15755
func Fn15755(*base.Module, int64)
//go:linkname Fn15759 github.com/goccy/linuxwasm2go/p106.Fn15759
func Fn15759(*base.Module, int64) int32
//go:linkname Fn15760 github.com/goccy/linuxwasm2go/p113.Fn15760
func Fn15760(*base.Module, int64)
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
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15843 github.com/goccy/linuxwasm2go/p107.Fn15843
func Fn15843(*base.Module, int64, int64, int64)
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15877 github.com/goccy/linuxwasm2go/p114.Fn15877
func Fn15877(*base.Module, int64, int64, int32) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15912 github.com/goccy/linuxwasm2go/p91.Fn15912
func Fn15912(*base.Module, int64)
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15916 github.com/goccy/linuxwasm2go/p107.Fn15916
func Fn15916(*base.Module, int64)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15931 github.com/goccy/linuxwasm2go/p108.Fn15931
func Fn15931(*base.Module, int64, int64, int64) int64
//go:linkname Fn16962 github.com/goccy/linuxwasm2go/p55.Fn16962
func Fn16962(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16963 github.com/goccy/linuxwasm2go/p2.Fn16963
func Fn16963(*base.Module, int64, int64, int32)
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
