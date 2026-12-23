//go:build !(linux || darwin) || !arm64 && !amd64

package p101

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
//go:linkname Fn211 github.com/goccy/linuxwasm2go/p34.Fn211
func Fn211(*base.Module, int32)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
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
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn292 github.com/goccy/linuxwasm2go/p113.Fn292
func Fn292(*base.Module, int64) int64
//go:linkname Fn295 github.com/goccy/linuxwasm2go/p44.Fn295
func Fn295(*base.Module, int64) int32
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn337 github.com/goccy/linuxwasm2go/p68.Fn337
func Fn337(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn439 github.com/goccy/linuxwasm2go/p92.Fn439
func Fn439(*base.Module, int64)
//go:linkname Fn445 github.com/goccy/linuxwasm2go/p106.Fn445
func Fn445(*base.Module, int64, int64)
//go:linkname Fn451 github.com/goccy/linuxwasm2go/p114.Fn451
func Fn451(*base.Module, int64, int32)
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn453 github.com/goccy/linuxwasm2go/p64.Fn453
func Fn453(*base.Module, int32, int64, int64, int32, int32) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p70.Fn477
func Fn477(*base.Module, int64, int32) int32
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
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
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
//go:linkname Fn622 github.com/goccy/linuxwasm2go/p102.Fn622
func Fn622(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn628 github.com/goccy/linuxwasm2go/p66.Fn628
func Fn628(*base.Module, int64, int32)
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn688 github.com/goccy/linuxwasm2go/p113.Fn688
func Fn688(*base.Module, int64, int32) int64
//go:linkname Fn690 github.com/goccy/linuxwasm2go/p111.Fn690
func Fn690(*base.Module, int32) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p114.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn975 github.com/goccy/linuxwasm2go/p50.Fn975
func Fn975(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1151 github.com/goccy/linuxwasm2go/p65.Fn1151
func Fn1151(*base.Module, int64) int32
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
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
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p110.Fn1234
func Fn1234(*base.Module, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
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
//go:linkname Fn1327 github.com/goccy/linuxwasm2go/p104.Fn1327
func Fn1327(*base.Module, int64, int64, int64)
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p33.Fn1333
func Fn1333(*base.Module, int64, int32, int64) int32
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
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p105.Fn1357
func Fn1357(*base.Module, int64) int32
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p96.Fn1358
func Fn1358(*base.Module, int64, int32, int32)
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
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p114.Fn1371
func Fn1371(*base.Module, int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p114.Fn1374
func Fn1374(*base.Module, int64, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1378 github.com/goccy/linuxwasm2go/p114.Fn1378
func Fn1378(*base.Module, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p114.Fn1445
func Fn1445(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p94.Fn1501
func Fn1501(*base.Module, int64, int64) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p60.Fn1607
func Fn1607(*base.Module)
//go:linkname Fn1622 github.com/goccy/linuxwasm2go/p43.Fn1622
func Fn1622(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1740 github.com/goccy/linuxwasm2go/p113.Fn1740
func Fn1740(*base.Module, int64, int64) int64
//go:linkname Fn1749 github.com/goccy/linuxwasm2go/p78.Fn1749
func Fn1749(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1758 github.com/goccy/linuxwasm2go/p113.Fn1758
func Fn1758(*base.Module, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p99.Fn1759
func Fn1759(*base.Module, int64, int32, int32)
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2015 github.com/goccy/linuxwasm2go/p44.Fn2015
func Fn2015(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn2040 github.com/goccy/linuxwasm2go/p100.Fn2040
func Fn2040(*base.Module, int64) int32
//go:linkname Fn2067 github.com/goccy/linuxwasm2go/p76.Fn2067
func Fn2067(*base.Module, int64, int32, int32, int64, int64, int64) int32
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p104.Fn2092
func Fn2092(*base.Module, int64)
//go:linkname Fn2102 github.com/goccy/linuxwasm2go/p90.Fn2102
func Fn2102(*base.Module, int64, int64, int64)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p81.Fn2103
func Fn2103(*base.Module, int64) int32
//go:linkname Fn2104 github.com/goccy/linuxwasm2go/p88.Fn2104
func Fn2104(*base.Module, int64, int64)
//go:linkname Fn2105 github.com/goccy/linuxwasm2go/p41.Fn2105
func Fn2105(*base.Module, int64) int32
//go:linkname Fn2106 github.com/goccy/linuxwasm2go/p98.Fn2106
func Fn2106(*base.Module, int64)
//go:linkname Fn2216 github.com/goccy/linuxwasm2go/p44.Fn2216
func Fn2216(*base.Module, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p109.Fn2400
func Fn2400(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2476 github.com/goccy/linuxwasm2go/p52.Fn2476
func Fn2476(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p108.Fn2481
func Fn2481(*base.Module, int64, int32)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2508 github.com/goccy/linuxwasm2go/p79.Fn2508
func Fn2508(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2532 github.com/goccy/linuxwasm2go/p100.Fn2532
func Fn2532(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2562 github.com/goccy/linuxwasm2go/p64.Fn2562
func Fn2562(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2589 github.com/goccy/linuxwasm2go/p69.Fn2589
func Fn2589(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p72.Fn2601
func Fn2601(*base.Module, int64)
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p105.Fn2605
func Fn2605(*base.Module, int32)
//go:linkname Fn2609 github.com/goccy/linuxwasm2go/p100.Fn2609
func Fn2609(*base.Module, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2655 github.com/goccy/linuxwasm2go/p58.Fn2655
func Fn2655(*base.Module, int64)
//go:linkname Fn2675 github.com/goccy/linuxwasm2go/p41.Fn2675
func Fn2675(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p112.Fn2741
func Fn2741(*base.Module, int64, int32) int64
//go:linkname Fn2742 github.com/goccy/linuxwasm2go/p113.Fn2742
func Fn2742(*base.Module, int64, int32) int64
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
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
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2984 github.com/goccy/linuxwasm2go/p109.Fn2984
func Fn2984(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p65.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p113.Fn3007
func Fn3007(*base.Module)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p113.Fn3185
func Fn3185(*base.Module, int32, int32, int64) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p67.Fn3266
func Fn3266(*base.Module, int64, int32, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3308 github.com/goccy/linuxwasm2go/p114.Fn3308
func Fn3308(*base.Module, int64)
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p67.Fn3311
func Fn3311(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p112.Fn3312
func Fn3312(*base.Module, int64, int64, int64)
//go:linkname Fn3315 github.com/goccy/linuxwasm2go/p114.Fn3315
func Fn3315(*base.Module, int64, int64, int64)
//go:linkname Fn3484 github.com/goccy/linuxwasm2go/p88.Fn3484
func Fn3484(*base.Module, int64, int32, int32)
//go:linkname Fn3512 github.com/goccy/linuxwasm2go/p44.Fn3512
func Fn3512(*base.Module, int64, int32, int32) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3547 github.com/goccy/linuxwasm2go/p113.Fn3547
func Fn3547(*base.Module, int64, int32, int32) int32
//go:linkname Fn3717 github.com/goccy/linuxwasm2go/p71.Fn3717
func Fn3717(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p62.Fn3720
func Fn3720(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3744 github.com/goccy/linuxwasm2go/p114.Fn3744
func Fn3744(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3763 github.com/goccy/linuxwasm2go/p72.Fn3763
func Fn3763(*base.Module, int64, int64) int64
//go:linkname Fn3772 github.com/goccy/linuxwasm2go/p63.Fn3772
func Fn3772(*base.Module, int64, int32, int64) int32
//go:linkname Fn3775 github.com/goccy/linuxwasm2go/p109.Fn3775
func Fn3775(*base.Module, int64)
//go:linkname Fn3788 github.com/goccy/linuxwasm2go/p87.Fn3788
func Fn3788(*base.Module, int64) int32
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3916 github.com/goccy/linuxwasm2go/p88.Fn3916
func Fn3916(*base.Module, int64, int64) int64
//go:linkname Fn3977 github.com/goccy/linuxwasm2go/p102.Fn3977
func Fn3977(*base.Module, int64)
//go:linkname Fn3988 github.com/goccy/linuxwasm2go/p100.Fn3988
func Fn3988(*base.Module, int32, int64, int64, int64) int64
//go:linkname Fn4010 github.com/goccy/linuxwasm2go/p98.Fn4010
func Fn4010(*base.Module, int64, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p99.Fn4020
func Fn4020(*base.Module, int64, int64) int32
//go:linkname Fn4033 github.com/goccy/linuxwasm2go/p79.Fn4033
func Fn4033(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4060 github.com/goccy/linuxwasm2go/p81.Fn4060
func Fn4060(*base.Module, int64) int64
//go:linkname Fn4061 github.com/goccy/linuxwasm2go/p47.Fn4061
func Fn4061(*base.Module, int64, int64) int64
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4093 github.com/goccy/linuxwasm2go/p97.Fn4093
func Fn4093(*base.Module, int64)
//go:linkname Fn4099 github.com/goccy/linuxwasm2go/p76.Fn4099
func Fn4099(*base.Module, int64)
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4108 github.com/goccy/linuxwasm2go/p78.Fn4108
func Fn4108(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4109 github.com/goccy/linuxwasm2go/p95.Fn4109
func Fn4109(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p114.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4134 github.com/goccy/linuxwasm2go/p110.Fn4134
func Fn4134(*base.Module, int64, int32, int32)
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
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4189 github.com/goccy/linuxwasm2go/p104.Fn4189
func Fn4189(*base.Module, int32) int64
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p115.Fn4190
func Fn4190(*base.Module, int64)
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p104.Fn4216
func Fn4216(*base.Module, int64)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4227 github.com/goccy/linuxwasm2go/p72.Fn4227
func Fn4227(*base.Module, int64) int64
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p82.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p89.Fn4496
func Fn4496(*base.Module, int64) int32
//go:linkname Fn4504 github.com/goccy/linuxwasm2go/p112.Fn4504
func Fn4504(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p74.Fn4555
func Fn4555(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p77.Fn4556
func Fn4556(*base.Module, int64)
//go:linkname Fn4589 github.com/goccy/linuxwasm2go/p112.Fn4589
func Fn4589(*base.Module, int64, int64, int32) int32
//go:linkname Fn4590 github.com/goccy/linuxwasm2go/p112.Fn4590
func Fn4590(*base.Module, int64, int64, int32) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4728 github.com/goccy/linuxwasm2go/p115.Fn4728
func Fn4728(*base.Module, int64)
//go:linkname Fn4903 github.com/goccy/linuxwasm2go/p83.Fn4903
func Fn4903(*base.Module, int64) int64
//go:linkname Fn4905 github.com/goccy/linuxwasm2go/p84.Fn4905
func Fn4905(*base.Module, int64)
//go:linkname Fn4913 github.com/goccy/linuxwasm2go/p107.Fn4913
func Fn4913(*base.Module, int64, int64)
//go:linkname Fn5038 github.com/goccy/linuxwasm2go/p74.Fn5038
func Fn5038(*base.Module, int64, int64) int32
//go:linkname Fn5058 github.com/goccy/linuxwasm2go/p39.Fn5058
func Fn5058(*base.Module, int64, int64) int32
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5406 github.com/goccy/linuxwasm2go/p81.Fn5406
func Fn5406(*base.Module, int64, int64) int64
//go:linkname Fn5412 github.com/goccy/linuxwasm2go/p111.Fn5412
func Fn5412(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p112.Fn5418
func Fn5418(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5421 github.com/goccy/linuxwasm2go/p113.Fn5421
func Fn5421(*base.Module, int64) int64
//go:linkname Fn5422 github.com/goccy/linuxwasm2go/p111.Fn5422
func Fn5422(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5441 github.com/goccy/linuxwasm2go/p114.Fn5441
func Fn5441(*base.Module, int64)
//go:linkname Fn5471 github.com/goccy/linuxwasm2go/p108.Fn5471
func Fn5471(*base.Module, int64, int64) int32
//go:linkname Fn5503 github.com/goccy/linuxwasm2go/p109.Fn5503
func Fn5503(*base.Module, int64, int64) int32
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6062 github.com/goccy/linuxwasm2go/p92.Fn6062
func Fn6062(*base.Module, int64, int32, int64)
//go:linkname Fn6127 github.com/goccy/linuxwasm2go/p70.Fn6127
func Fn6127(*base.Module, int64, int64)
//go:linkname Fn6165 github.com/goccy/linuxwasm2go/p70.Fn6165
func Fn6165(*base.Module, int64)
//go:linkname Fn6174 github.com/goccy/linuxwasm2go/p58.Fn6174
func Fn6174(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6176 github.com/goccy/linuxwasm2go/p108.Fn6176
func Fn6176(*base.Module, int64)
//go:linkname Fn6258 github.com/goccy/linuxwasm2go/p79.Fn6258
func Fn6258(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p97.Fn6551
func Fn6551(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6599 github.com/goccy/linuxwasm2go/p46.Fn6599
func Fn6599(*base.Module, int64, int64, int32) int32
//go:linkname Fn6643 github.com/goccy/linuxwasm2go/p66.Fn6643
func Fn6643(*base.Module, int64) int32
//go:linkname Fn6677 github.com/goccy/linuxwasm2go/p113.Fn6677
func Fn6677(*base.Module, int64)
//go:linkname Fn6678 github.com/goccy/linuxwasm2go/p109.Fn6678
func Fn6678(*base.Module, int64)
//go:linkname Fn6729 github.com/goccy/linuxwasm2go/p71.Fn6729
func Fn6729(*base.Module, int64)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p60.Fn6843
func Fn6843(*base.Module, int64, int64, int32) int32
//go:linkname Fn6848 github.com/goccy/linuxwasm2go/p108.Fn6848
func Fn6848(*base.Module, int64)
//go:linkname Fn6889 github.com/goccy/linuxwasm2go/p114.Fn6889
func Fn6889(*base.Module, int64) int64
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p83.Fn6986
func Fn6986(*base.Module, int64, int64) int64
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p98.Fn7013
func Fn7013(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7016 github.com/goccy/linuxwasm2go/p52.Fn7016
func Fn7016(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn7042 github.com/goccy/linuxwasm2go/p23.Fn7042
func Fn7042(*base.Module, int64, int32) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7531 github.com/goccy/linuxwasm2go/p112.Fn7531
func Fn7531(*base.Module, int64)
//go:linkname Fn7550 github.com/goccy/linuxwasm2go/p111.Fn7550
func Fn7550(*base.Module, int64)
//go:linkname Fn7569 github.com/goccy/linuxwasm2go/p111.Fn7569
func Fn7569(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7588 github.com/goccy/linuxwasm2go/p112.Fn7588
func Fn7588(*base.Module, int64, int64, int32) int32
//go:linkname Fn7652 github.com/goccy/linuxwasm2go/p47.Fn7652
func Fn7652(*base.Module, int64, int64, int32, int64, int64, int32, int64, int64) int32
//go:linkname Fn7668 github.com/goccy/linuxwasm2go/p89.Fn7668
func Fn7668(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn7673 github.com/goccy/linuxwasm2go/p75.Fn7673
func Fn7673(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn7685 github.com/goccy/linuxwasm2go/p103.Fn7685
func Fn7685(*base.Module, int64, int64)
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7759 github.com/goccy/linuxwasm2go/p108.Fn7759
func Fn7759(*base.Module, int64) int32
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p99.Fn8285
func Fn8285(*base.Module, int64, int64)
//go:linkname Fn8291 github.com/goccy/linuxwasm2go/p112.Fn8291
func Fn8291(*base.Module, int64, int32)
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p110.Fn8314
func Fn8314(*base.Module, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8322 github.com/goccy/linuxwasm2go/p114.Fn8322
func Fn8322(*base.Module, int64) int32
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8330 github.com/goccy/linuxwasm2go/p67.Fn8330
func Fn8330(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn8331 github.com/goccy/linuxwasm2go/p113.Fn8331
func Fn8331(*base.Module, int64, int32, int32) int64
//go:linkname Fn8334 github.com/goccy/linuxwasm2go/p110.Fn8334
func Fn8334(*base.Module, int64) int64
//go:linkname Fn8342 github.com/goccy/linuxwasm2go/p52.Fn8342
func Fn8342(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8348 github.com/goccy/linuxwasm2go/p111.Fn8348
func Fn8348(*base.Module, int64, int32, int64) int32
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8479 github.com/goccy/linuxwasm2go/p94.Fn8479
func Fn8479(*base.Module, int64, int64) int64
//go:linkname Fn8608 github.com/goccy/linuxwasm2go/p108.Fn8608
func Fn8608(*base.Module, int64)
//go:linkname Fn8610 github.com/goccy/linuxwasm2go/p106.Fn8610
func Fn8610(*base.Module, int64)
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p68.Fn8653
func Fn8653(*base.Module, int64) int64
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8959 github.com/goccy/linuxwasm2go/p90.Fn8959
func Fn8959(*base.Module, int64) int64
//go:linkname Fn8962 github.com/goccy/linuxwasm2go/p103.Fn8962
func Fn8962(*base.Module, int64)
//go:linkname Fn8963 github.com/goccy/linuxwasm2go/p84.Fn8963
func Fn8963(*base.Module, int64, int64) int64
//go:linkname Fn8964 github.com/goccy/linuxwasm2go/p77.Fn8964
func Fn8964(*base.Module, int64, int64) int64
//go:linkname Fn8970 github.com/goccy/linuxwasm2go/p81.Fn8970
func Fn8970(*base.Module, int64, int64) int32
//go:linkname Fn8972 github.com/goccy/linuxwasm2go/p29.Fn8972
func Fn8972(*base.Module, int64) int32
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn9011 github.com/goccy/linuxwasm2go/p106.Fn9011
func Fn9011(*base.Module, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9179 github.com/goccy/linuxwasm2go/p109.Fn9179
func Fn9179(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9646 github.com/goccy/linuxwasm2go/p97.Fn9646
func Fn9646(*base.Module, int64, int64, int64) int32
//go:linkname Fn9657 github.com/goccy/linuxwasm2go/p92.Fn9657
func Fn9657(*base.Module, int64, int64, int64) int32
//go:linkname Fn9787 github.com/goccy/linuxwasm2go/p113.Fn9787
func Fn9787(*base.Module, int64) int64
//go:linkname Fn9894 github.com/goccy/linuxwasm2go/p81.Fn9894
func Fn9894(*base.Module) int32
//go:linkname Fn9952 github.com/goccy/linuxwasm2go/p94.Fn9952
func Fn9952(*base.Module, int64, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn9996 github.com/goccy/linuxwasm2go/p83.Fn9996
func Fn9996(*base.Module, int64) int64
//go:linkname Fn10167 github.com/goccy/linuxwasm2go/p73.Fn10167
func Fn10167(*base.Module, int64, int64, int32)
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
//go:linkname Fn10671 github.com/goccy/linuxwasm2go/p92.Fn10671
func Fn10671(*base.Module, int64) int32
//go:linkname Fn10961 github.com/goccy/linuxwasm2go/p94.Fn10961
func Fn10961(*base.Module, int64, int32) int64
//go:linkname Fn10987 github.com/goccy/linuxwasm2go/p20.Fn10987
func Fn10987(*base.Module, int32) int64
//go:linkname Fn11149 github.com/goccy/linuxwasm2go/p54.Fn11149
func Fn11149(*base.Module, int64, int64)
//go:linkname Fn11204 github.com/goccy/linuxwasm2go/p75.Fn11204
func Fn11204(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn11307 github.com/goccy/linuxwasm2go/p108.Fn11307
func Fn11307(*base.Module, int64)
//go:linkname Fn11450 github.com/goccy/linuxwasm2go/p59.Fn11450
func Fn11450(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11461 github.com/goccy/linuxwasm2go/p110.Fn11461
func Fn11461(*base.Module, int64)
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
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11613 github.com/goccy/linuxwasm2go/p105.Fn11613
func Fn11613(*base.Module, int64, int32) int32
//go:linkname Fn11655 github.com/goccy/linuxwasm2go/p108.Fn11655
func Fn11655(*base.Module, int64, int32) int64
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11752 github.com/goccy/linuxwasm2go/p113.Fn11752
func Fn11752(*base.Module, int64, int64, int64)
//go:linkname Fn11759 github.com/goccy/linuxwasm2go/p105.Fn11759
func Fn11759(*base.Module, int64, int32)
//go:linkname Fn11787 github.com/goccy/linuxwasm2go/p73.Fn11787
func Fn11787(*base.Module, int32, int64, int64, int32, int32)
//go:linkname Fn11838 github.com/goccy/linuxwasm2go/p29.Fn11838
func Fn11838(*base.Module, int64, int32, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11910 github.com/goccy/linuxwasm2go/p111.Fn11910
func Fn11910(*base.Module, int64)
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p77.Fn11912
func Fn11912(*base.Module, int64)
//go:linkname Fn11917 github.com/goccy/linuxwasm2go/p91.Fn11917
func Fn11917(*base.Module, int64, int64, int64) int64
//go:linkname Fn11929 github.com/goccy/linuxwasm2go/p37.Fn11929
func Fn11929(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12242 github.com/goccy/linuxwasm2go/p102.Fn12242
func Fn12242(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn12543 github.com/goccy/linuxwasm2go/p104.Fn12543
func Fn12543(*base.Module, int64)
//go:linkname Fn12580 github.com/goccy/linuxwasm2go/p105.Fn12580
func Fn12580(*base.Module, int64, int32) int32
//go:linkname Fn12584 github.com/goccy/linuxwasm2go/p98.Fn12584
func Fn12584(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12597 github.com/goccy/linuxwasm2go/p107.Fn12597
func Fn12597(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn12678 github.com/goccy/linuxwasm2go/p111.Fn12678
func Fn12678(*base.Module, int64, int64, int32)
//go:linkname Fn12681 github.com/goccy/linuxwasm2go/p113.Fn12681
func Fn12681(*base.Module, int64)
//go:linkname Fn12702 github.com/goccy/linuxwasm2go/p97.Fn12702
func Fn12702(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12717 github.com/goccy/linuxwasm2go/p100.Fn12717
func Fn12717(*base.Module, int64, int64) int32
//go:linkname Fn12862 github.com/goccy/linuxwasm2go/p71.Fn12862
func Fn12862(*base.Module, int64, int64, int64) int32
//go:linkname Fn12867 github.com/goccy/linuxwasm2go/p66.Fn12867
func Fn12867(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12983 github.com/goccy/linuxwasm2go/p44.Fn12983
func Fn12983(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64, int64) int32
//go:linkname Fn13487 github.com/goccy/linuxwasm2go/p60.Fn13487
func Fn13487(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13542 github.com/goccy/linuxwasm2go/p69.Fn13542
func Fn13542(*base.Module, int64, int64, int64) int32
//go:linkname Fn13552 github.com/goccy/linuxwasm2go/p114.Fn13552
func Fn13552(*base.Module, int64)
//go:linkname Fn13568 github.com/goccy/linuxwasm2go/p82.Fn13568
func Fn13568(*base.Module, int64, int64, int64) int64
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn13574 github.com/goccy/linuxwasm2go/p79.Fn13574
func Fn13574(*base.Module, int64)
//go:linkname Fn14032 github.com/goccy/linuxwasm2go/p78.Fn14032
func Fn14032(*base.Module, int64, int32)
//go:linkname Fn14033 github.com/goccy/linuxwasm2go/p65.Fn14033
func Fn14033(*base.Module, int64)
//go:linkname Fn14243 github.com/goccy/linuxwasm2go/p75.Fn14243
func Fn14243(*base.Module, int64, int64, int64) int32
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p112.Fn14246
func Fn14246(*base.Module, int64)
//go:linkname Fn14333 github.com/goccy/linuxwasm2go/p84.Fn14333
func Fn14333(*base.Module, int64)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p92.Fn14435
func Fn14435(*base.Module, int64, int64, int32) int64
//go:linkname Fn14520 github.com/goccy/linuxwasm2go/p69.Fn14520
func Fn14520(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn14663 github.com/goccy/linuxwasm2go/p62.Fn14663
func Fn14663(*base.Module, int64, int64) int64
//go:linkname Fn14699 github.com/goccy/linuxwasm2go/p104.Fn14699
func Fn14699(*base.Module, int64, int32) int32
//go:linkname Fn14739 github.com/goccy/linuxwasm2go/p109.Fn14739
func Fn14739(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn14757 github.com/goccy/linuxwasm2go/p32.Fn14757
func Fn14757(*base.Module, int64)
//go:linkname Fn14980 github.com/goccy/linuxwasm2go/p113.Fn14980
func Fn14980(*base.Module, int64, int64, int32)
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p112.Fn15362
func Fn15362(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15382 github.com/goccy/linuxwasm2go/p111.Fn15382
func Fn15382(*base.Module, int64, int64) int64
//go:linkname Fn15383 github.com/goccy/linuxwasm2go/p113.Fn15383
func Fn15383(*base.Module, int64, int32) int64
//go:linkname Fn15384 github.com/goccy/linuxwasm2go/p110.Fn15384
func Fn15384(*base.Module, int64)
//go:linkname Fn15393 github.com/goccy/linuxwasm2go/p77.Fn15393
func Fn15393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15394 github.com/goccy/linuxwasm2go/p103.Fn15394
func Fn15394(*base.Module, int64, int32, int64) int32
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15417 github.com/goccy/linuxwasm2go/p114.Fn15417
func Fn15417(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15418 github.com/goccy/linuxwasm2go/p105.Fn15418
func Fn15418(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15419 github.com/goccy/linuxwasm2go/p104.Fn15419
func Fn15419(*base.Module, int64, int64) int32
//go:linkname Fn15420 github.com/goccy/linuxwasm2go/p103.Fn15420
func Fn15420(*base.Module, int64, int64, int64)
//go:linkname Fn15427 github.com/goccy/linuxwasm2go/p87.Fn15427
func Fn15427(*base.Module, int64, int32) int32
//go:linkname Fn15428 github.com/goccy/linuxwasm2go/p54.Fn15428
func Fn15428(*base.Module, int64, int32) int32
//go:linkname Fn15429 github.com/goccy/linuxwasm2go/p99.Fn15429
func Fn15429(*base.Module, int64, int32) int32
//go:linkname Fn15434 github.com/goccy/linuxwasm2go/p87.Fn15434
func Fn15434(*base.Module, int64, int32) int32
//go:linkname Fn15462 github.com/goccy/linuxwasm2go/p94.Fn15462
func Fn15462(*base.Module, int64, int32, int32) int32
//go:linkname Fn15484 github.com/goccy/linuxwasm2go/p72.Fn15484
func Fn15484(*base.Module, int64, int64) int32
//go:linkname Fn15502 github.com/goccy/linuxwasm2go/p90.Fn15502
func Fn15502(*base.Module, int64)
//go:linkname Fn15503 github.com/goccy/linuxwasm2go/p105.Fn15503
func Fn15503(*base.Module, int64)
//go:linkname Fn15515 github.com/goccy/linuxwasm2go/p91.Fn15515
func Fn15515(*base.Module, int64, int32)
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15735 github.com/goccy/linuxwasm2go/p113.Fn15735
func Fn15735(*base.Module, int64, int64, int64)
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15749 github.com/goccy/linuxwasm2go/p46.Fn15749
func Fn15749(*base.Module, int64) int32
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
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p68.Fn15871
func Fn15871(*base.Module, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15896 github.com/goccy/linuxwasm2go/p112.Fn15896
func Fn15896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15919 github.com/goccy/linuxwasm2go/p70.Fn15919
func Fn15919(*base.Module, int64, int64, int32) int64
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p93.Fn15933
func Fn15933(*base.Module, int64)
//go:linkname Fn16986 github.com/goccy/linuxwasm2go/p25.Fn16986
func Fn16986(*base.Module, int32, int32, int32, int32, int32, int64) int32
