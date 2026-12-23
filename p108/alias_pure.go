//go:build !(linux || darwin) || !arm64 && !amd64

package p108

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn159 github.com/goccy/linuxwasm2go/p52.Fn159
func Fn159(*base.Module, int64)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn168 github.com/goccy/linuxwasm2go/p114.Fn168
func Fn168(*base.Module)
//go:linkname Fn189 github.com/goccy/linuxwasm2go/p109.Fn189
func Fn189(*base.Module)
//go:linkname Fn190 github.com/goccy/linuxwasm2go/p75.Fn190
func Fn190(*base.Module)
//go:linkname Fn194 github.com/goccy/linuxwasm2go/p58.Fn194
func Fn194(*base.Module, int64)
//go:linkname Fn195 github.com/goccy/linuxwasm2go/p111.Fn195
func Fn195(*base.Module, int64, int64)
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p114.Fn207
func Fn207(*base.Module, int64)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn225 github.com/goccy/linuxwasm2go/p41.Fn225
func Fn225(*base.Module, int64)
//go:linkname Fn245 github.com/goccy/linuxwasm2go/p21.Fn245
func Fn245(*base.Module, int32)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn269 github.com/goccy/linuxwasm2go/p111.Fn269
func Fn269(*base.Module, int64)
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
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn362 github.com/goccy/linuxwasm2go/p105.Fn362
func Fn362(*base.Module, int64) int64
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn415 github.com/goccy/linuxwasm2go/p112.Fn415
func Fn415(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn429 github.com/goccy/linuxwasm2go/p102.Fn429
func Fn429(*base.Module, int64, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn463 github.com/goccy/linuxwasm2go/p109.Fn463
func Fn463(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p100.Fn555
func Fn555(*base.Module)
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
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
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
//go:linkname Fn620 github.com/goccy/linuxwasm2go/p89.Fn620
func Fn620(*base.Module, int64, int64)
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn692 github.com/goccy/linuxwasm2go/p111.Fn692
func Fn692(*base.Module, int64, int32) int64
//go:linkname Fn694 github.com/goccy/linuxwasm2go/p110.Fn694
func Fn694(*base.Module, int32) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p104.Fn709
func Fn709(*base.Module)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn801 github.com/goccy/linuxwasm2go/p106.Fn801
func Fn801(*base.Module, int64, int64) int32
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p110.Fn802
func Fn802(*base.Module, int64, int64) int32
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn804 github.com/goccy/linuxwasm2go/p115.Fn804
func Fn804(*base.Module, int64, int64) int32
//go:linkname Fn806 github.com/goccy/linuxwasm2go/p105.Fn806
func Fn806(*base.Module, int64, int64) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn830 github.com/goccy/linuxwasm2go/p103.Fn830
func Fn830(*base.Module)
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p88.Fn856
func Fn856(*base.Module, int64, int64)
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn890 github.com/goccy/linuxwasm2go/p85.Fn890
func Fn890(*base.Module, int64)
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p110.Fn891
func Fn891(*base.Module, int64, int64)
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn900 github.com/goccy/linuxwasm2go/p103.Fn900
func Fn900(*base.Module, int64, int32)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p79.Fn916
func Fn916(*base.Module, int64, int32) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p76.Fn917
func Fn917(*base.Module, int64)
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
//go:linkname Fn1004 github.com/goccy/linuxwasm2go/p96.Fn1004
func Fn1004(*base.Module, int64)
//go:linkname Fn1007 github.com/goccy/linuxwasm2go/p91.Fn1007
func Fn1007(*base.Module, int64, int64) int32
//go:linkname Fn1011 github.com/goccy/linuxwasm2go/p69.Fn1011
func Fn1011(*base.Module, int64) int32
//go:linkname Fn1201 github.com/goccy/linuxwasm2go/p70.Fn1201
func Fn1201(*base.Module)
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1224 github.com/goccy/linuxwasm2go/p110.Fn1224
func Fn1224(*base.Module, int64, int64, int32)
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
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
//go:linkname Fn1278 github.com/goccy/linuxwasm2go/p58.Fn1278
func Fn1278(*base.Module, int64, int32, int64)
//go:linkname Fn1279 github.com/goccy/linuxwasm2go/p85.Fn1279
func Fn1279(*base.Module, int64, int64, int32)
//go:linkname Fn1286 github.com/goccy/linuxwasm2go/p81.Fn1286
func Fn1286(*base.Module, int64, int64, int32) int32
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
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p33.Fn1333
func Fn1333(*base.Module, int64, int32, int64) int32
//go:linkname Fn1335 github.com/goccy/linuxwasm2go/p105.Fn1335
func Fn1335(*base.Module, int64, int64, int64, int64) int32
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
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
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
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p86.Fn1419
func Fn1419(*base.Module, int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p95.Fn1420
func Fn1420(*base.Module)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p58.Fn1421
func Fn1421(*base.Module, int32, int64, int64) int32
//go:linkname Fn1423 github.com/goccy/linuxwasm2go/p104.Fn1423
func Fn1423(*base.Module, int32)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1430 github.com/goccy/linuxwasm2go/p76.Fn1430
func Fn1430(*base.Module, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p112.Fn1452
func Fn1452(*base.Module)
//go:linkname Fn1453 github.com/goccy/linuxwasm2go/p112.Fn1453
func Fn1453(*base.Module)
//go:linkname Fn1460 github.com/goccy/linuxwasm2go/p105.Fn1460
func Fn1460(*base.Module)
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1467 github.com/goccy/linuxwasm2go/p97.Fn1467
func Fn1467(*base.Module)
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1482 github.com/goccy/linuxwasm2go/p113.Fn1482
func Fn1482(*base.Module, int64, int64, int64) int32
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1499 github.com/goccy/linuxwasm2go/p93.Fn1499
func Fn1499(*base.Module, int64)
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1559 github.com/goccy/linuxwasm2go/p114.Fn1559
func Fn1559(*base.Module, int64)
//go:linkname Fn1572 github.com/goccy/linuxwasm2go/p114.Fn1572
func Fn1572(*base.Module, int64, int64, int64)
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
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1722 github.com/goccy/linuxwasm2go/p114.Fn1722
func Fn1722(*base.Module, int64, int64)
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p111.Fn1728
func Fn1728(*base.Module, int64) int32
//go:linkname Fn1733 github.com/goccy/linuxwasm2go/p13.Fn1733
func Fn1733(*base.Module, int32)
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1747 github.com/goccy/linuxwasm2go/p110.Fn1747
func Fn1747(*base.Module, int32) int64
//go:linkname Fn1749 github.com/goccy/linuxwasm2go/p78.Fn1749
func Fn1749(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1782 github.com/goccy/linuxwasm2go/p104.Fn1782
func Fn1782(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1802 github.com/goccy/linuxwasm2go/p113.Fn1802
func Fn1802(*base.Module)
//go:linkname Fn1866 github.com/goccy/linuxwasm2go/p104.Fn1866
func Fn1866(*base.Module, int64, int64, int32) int32
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p83.Fn1965
func Fn1965(*base.Module, int64, int64, int32) int32
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2084 github.com/goccy/linuxwasm2go/p114.Fn2084
func Fn2084(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2118 github.com/goccy/linuxwasm2go/p107.Fn2118
func Fn2118(*base.Module, int64)
//go:linkname Fn2138 github.com/goccy/linuxwasm2go/p64.Fn2138
func Fn2138(*base.Module, int64)
//go:linkname Fn2216 github.com/goccy/linuxwasm2go/p44.Fn2216
func Fn2216(*base.Module, int64)
//go:linkname Fn2242 github.com/goccy/linuxwasm2go/p102.Fn2242
func Fn2242(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2367 github.com/goccy/linuxwasm2go/p110.Fn2367
func Fn2367(*base.Module, int64, int64)
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p114.Fn2456
func Fn2456(*base.Module, int32)
//go:linkname Fn2461 github.com/goccy/linuxwasm2go/p94.Fn2461
func Fn2461(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2491 github.com/goccy/linuxwasm2go/p56.Fn2491
func Fn2491(*base.Module, int64, int64, int64) int64
//go:linkname Fn2498 github.com/goccy/linuxwasm2go/p95.Fn2498
func Fn2498(*base.Module, int64, int64) int64
//go:linkname Fn2501 github.com/goccy/linuxwasm2go/p63.Fn2501
func Fn2501(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn2508 github.com/goccy/linuxwasm2go/p79.Fn2508
func Fn2508(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2518 github.com/goccy/linuxwasm2go/p101.Fn2518
func Fn2518(*base.Module, int64)
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p72.Fn2601
func Fn2601(*base.Module, int64)
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p105.Fn2605
func Fn2605(*base.Module, int32)
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2624 github.com/goccy/linuxwasm2go/p77.Fn2624
func Fn2624(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2655 github.com/goccy/linuxwasm2go/p58.Fn2655
func Fn2655(*base.Module, int64)
//go:linkname Fn2664 github.com/goccy/linuxwasm2go/p70.Fn2664
func Fn2664(*base.Module, int64) int32
//go:linkname Fn2669 github.com/goccy/linuxwasm2go/p71.Fn2669
func Fn2669(*base.Module, int64, int64, int64, int64, int32) int32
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
//go:linkname Fn2810 github.com/goccy/linuxwasm2go/p77.Fn2810
func Fn2810(*base.Module, int64) int32
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2867 github.com/goccy/linuxwasm2go/p114.Fn2867
func Fn2867(*base.Module) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2912 github.com/goccy/linuxwasm2go/p65.Fn2912
func Fn2912(*base.Module, int64, int64)
//go:linkname Fn2913 github.com/goccy/linuxwasm2go/p107.Fn2913
func Fn2913(*base.Module, int64, int64, int64) int64
//go:linkname Fn2914 github.com/goccy/linuxwasm2go/p101.Fn2914
func Fn2914(*base.Module, int64, int64, int64) int64
//go:linkname Fn2926 github.com/goccy/linuxwasm2go/p79.Fn2926
func Fn2926(*base.Module, int64, int32, int64, int64, int64, int64, int32) int64
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p37.Fn2948
func Fn2948(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p79.Fn2971
func Fn2971(*base.Module, int64, int64) int32
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p79.Fn2972
func Fn2972(*base.Module, int64, int64) int32
//go:linkname Fn2974 github.com/goccy/linuxwasm2go/p25.Fn2974
func Fn2974(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p65.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p113.Fn3007
func Fn3007(*base.Module)
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p67.Fn3051
func Fn3051(*base.Module, int64)
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p43.Fn3052
func Fn3052(*base.Module, int64, int64)
//go:linkname Fn3063 github.com/goccy/linuxwasm2go/p49.Fn3063
func Fn3063(*base.Module, int64) int32
//go:linkname Fn3074 github.com/goccy/linuxwasm2go/p114.Fn3074
func Fn3074(*base.Module, int64, int64, int64) int64
//go:linkname Fn3130 github.com/goccy/linuxwasm2go/p57.Fn3130
func Fn3130(*base.Module, int64, int64) int32
//go:linkname Fn3153 github.com/goccy/linuxwasm2go/p65.Fn3153
func Fn3153(*base.Module, int64, int32, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p109.Fn3189
func Fn3189(*base.Module, int64, int32)
//go:linkname Fn3222 github.com/goccy/linuxwasm2go/p39.Fn3222
func Fn3222(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3227 github.com/goccy/linuxwasm2go/p85.Fn3227
func Fn3227(*base.Module, int64, int64, int64, int64, int32) int64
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
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3279 github.com/goccy/linuxwasm2go/p42.Fn3279
func Fn3279(*base.Module, int64, int64, int64)
//go:linkname Fn3480 github.com/goccy/linuxwasm2go/p88.Fn3480
func Fn3480(*base.Module, int64, int32, int64)
//go:linkname Fn3489 github.com/goccy/linuxwasm2go/p102.Fn3489
func Fn3489(*base.Module, int64, int32, int64)
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p69.Fn3506
func Fn3506(*base.Module, int32)
//go:linkname Fn3522 github.com/goccy/linuxwasm2go/p89.Fn3522
func Fn3522(*base.Module, int64, int32)
//go:linkname Fn3601 github.com/goccy/linuxwasm2go/p59.Fn3601
func Fn3601(*base.Module, int64, int64)
//go:linkname Fn3668 github.com/goccy/linuxwasm2go/p50.Fn3668
func Fn3668(*base.Module, int64, int64) int32
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3689 github.com/goccy/linuxwasm2go/p90.Fn3689
func Fn3689(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn3697 github.com/goccy/linuxwasm2go/p71.Fn3697
func Fn3697(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3703 github.com/goccy/linuxwasm2go/p109.Fn3703
func Fn3703(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3757 github.com/goccy/linuxwasm2go/p38.Fn3757
func Fn3757(*base.Module, int64, int64, int64) int64
//go:linkname Fn3812 github.com/goccy/linuxwasm2go/p78.Fn3812
func Fn3812(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p109.Fn3823
func Fn3823(*base.Module, int64, int64)
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn3982 github.com/goccy/linuxwasm2go/p95.Fn3982
func Fn3982(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn3988 github.com/goccy/linuxwasm2go/p100.Fn3988
func Fn3988(*base.Module, int32, int64, int64, int64) int64
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4019 github.com/goccy/linuxwasm2go/p111.Fn4019
func Fn4019(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4060 github.com/goccy/linuxwasm2go/p81.Fn4060
func Fn4060(*base.Module, int64) int64
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4069 github.com/goccy/linuxwasm2go/p87.Fn4069
func Fn4069(*base.Module, int64)
//go:linkname Fn4074 github.com/goccy/linuxwasm2go/p80.Fn4074
func Fn4074(*base.Module, int64, int64) int32
//go:linkname Fn4075 github.com/goccy/linuxwasm2go/p100.Fn4075
func Fn4075(*base.Module, int64, int64)
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p112.Fn4087
func Fn4087(*base.Module, int64)
//go:linkname Fn4090 github.com/goccy/linuxwasm2go/p111.Fn4090
func Fn4090(*base.Module, int64)
//go:linkname Fn4102 github.com/goccy/linuxwasm2go/p111.Fn4102
func Fn4102(*base.Module) int32
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4123 github.com/goccy/linuxwasm2go/p86.Fn4123
func Fn4123(*base.Module, int64)
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p68.Fn4129
func Fn4129(*base.Module, int64, int32) int32
//go:linkname Fn4134 github.com/goccy/linuxwasm2go/p110.Fn4134
func Fn4134(*base.Module, int64, int32, int32)
//go:linkname Fn4135 github.com/goccy/linuxwasm2go/p107.Fn4135
func Fn4135(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4141 github.com/goccy/linuxwasm2go/p114.Fn4141
func Fn4141(*base.Module, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4174 github.com/goccy/linuxwasm2go/p65.Fn4174
func Fn4174(*base.Module, int64, int32) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4194 github.com/goccy/linuxwasm2go/p72.Fn4194
func Fn4194(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4228 github.com/goccy/linuxwasm2go/p105.Fn4228
func Fn4228(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4276 github.com/goccy/linuxwasm2go/p49.Fn4276
func Fn4276(*base.Module, int64, int64) int32
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4660 github.com/goccy/linuxwasm2go/p63.Fn4660
func Fn4660(*base.Module, int64) int32
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4662 github.com/goccy/linuxwasm2go/p110.Fn4662
func Fn4662(*base.Module, int64, int32)
//go:linkname Fn4663 github.com/goccy/linuxwasm2go/p46.Fn4663
func Fn4663(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4665 github.com/goccy/linuxwasm2go/p100.Fn4665
func Fn4665(*base.Module, int64, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4903 github.com/goccy/linuxwasm2go/p83.Fn4903
func Fn4903(*base.Module, int64) int64
//go:linkname Fn4905 github.com/goccy/linuxwasm2go/p84.Fn4905
func Fn4905(*base.Module, int64)
//go:linkname Fn4907 github.com/goccy/linuxwasm2go/p104.Fn4907
func Fn4907(*base.Module, int64, int64, int64)
//go:linkname Fn5022 github.com/goccy/linuxwasm2go/p88.Fn5022
func Fn5022(*base.Module, int64, int64) int32
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p106.Fn5036
func Fn5036(*base.Module, int64, int64) int32
//go:linkname Fn5038 github.com/goccy/linuxwasm2go/p74.Fn5038
func Fn5038(*base.Module, int64, int64) int32
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p42.Fn5065
func Fn5065(*base.Module, int64, int64, int64, int64, int32, int64) int64
//go:linkname Fn5123 github.com/goccy/linuxwasm2go/p96.Fn5123
func Fn5123(*base.Module, int64, int64)
//go:linkname Fn5201 github.com/goccy/linuxwasm2go/p71.Fn5201
func Fn5201(*base.Module, int64, int32, int32) int32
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
//go:linkname Fn5401 github.com/goccy/linuxwasm2go/p88.Fn5401
func Fn5401(*base.Module, int64, int64) int32
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5448 github.com/goccy/linuxwasm2go/p112.Fn5448
func Fn5448(*base.Module, int64, int64) int32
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
//go:linkname Fn5502 github.com/goccy/linuxwasm2go/p103.Fn5502
func Fn5502(*base.Module, int64, int64)
//go:linkname Fn5505 github.com/goccy/linuxwasm2go/p85.Fn5505
func Fn5505(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn5779 github.com/goccy/linuxwasm2go/p14.Fn5779
func Fn5779(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn5889 github.com/goccy/linuxwasm2go/p75.Fn5889
func Fn5889(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5921 github.com/goccy/linuxwasm2go/p40.Fn5921
func Fn5921(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p103.Fn5957
func Fn5957(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5981 github.com/goccy/linuxwasm2go/p60.Fn5981
func Fn5981(*base.Module, int64)
//go:linkname Fn6104 github.com/goccy/linuxwasm2go/p106.Fn6104
func Fn6104(*base.Module, int64)
//go:linkname Fn6144 github.com/goccy/linuxwasm2go/p69.Fn6144
func Fn6144(*base.Module, int64, int32) int32
//go:linkname Fn6160 github.com/goccy/linuxwasm2go/p52.Fn6160
func Fn6160(*base.Module, int64, int32) int32
//go:linkname Fn6174 github.com/goccy/linuxwasm2go/p58.Fn6174
func Fn6174(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6509 github.com/goccy/linuxwasm2go/p25.Fn6509
func Fn6509(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6697 github.com/goccy/linuxwasm2go/p79.Fn6697
func Fn6697(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn6729 github.com/goccy/linuxwasm2go/p71.Fn6729
func Fn6729(*base.Module, int64)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn7097 github.com/goccy/linuxwasm2go/p71.Fn7097
func Fn7097(*base.Module, int64, int64, int64, int64, int32, int32) int64
//go:linkname Fn7283 github.com/goccy/linuxwasm2go/p78.Fn7283
func Fn7283(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7529 github.com/goccy/linuxwasm2go/p112.Fn7529
func Fn7529(*base.Module, int64) int32
//go:linkname Fn7533 github.com/goccy/linuxwasm2go/p95.Fn7533
func Fn7533(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7550 github.com/goccy/linuxwasm2go/p111.Fn7550
func Fn7550(*base.Module, int64)
//go:linkname Fn7565 github.com/goccy/linuxwasm2go/p112.Fn7565
func Fn7565(*base.Module, int64, int32) int32
//go:linkname Fn7570 github.com/goccy/linuxwasm2go/p113.Fn7570
func Fn7570(*base.Module, int64, int64)
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7619 github.com/goccy/linuxwasm2go/p113.Fn7619
func Fn7619(*base.Module, int64)
//go:linkname Fn7652 github.com/goccy/linuxwasm2go/p47.Fn7652
func Fn7652(*base.Module, int64, int64, int32, int64, int64, int32, int64, int64) int32
//go:linkname Fn7668 github.com/goccy/linuxwasm2go/p89.Fn7668
func Fn7668(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn7673 github.com/goccy/linuxwasm2go/p75.Fn7673
func Fn7673(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn7809 github.com/goccy/linuxwasm2go/p95.Fn7809
func Fn7809(*base.Module, int64)
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7815 github.com/goccy/linuxwasm2go/p73.Fn7815
func Fn7815(*base.Module, int64, int32)
//go:linkname Fn7823 github.com/goccy/linuxwasm2go/p81.Fn7823
func Fn7823(*base.Module, int64)
//go:linkname Fn7826 github.com/goccy/linuxwasm2go/p72.Fn7826
func Fn7826(*base.Module, int64)
//go:linkname Fn7857 github.com/goccy/linuxwasm2go/p112.Fn7857
func Fn7857(*base.Module, int32) int32
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8223 github.com/goccy/linuxwasm2go/p107.Fn8223
func Fn8223(*base.Module, int64, int32, int32)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8291 github.com/goccy/linuxwasm2go/p112.Fn8291
func Fn8291(*base.Module, int64, int32)
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8295 github.com/goccy/linuxwasm2go/p79.Fn8295
func Fn8295(*base.Module, int64)
//go:linkname Fn8296 github.com/goccy/linuxwasm2go/p79.Fn8296
func Fn8296(*base.Module, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8331 github.com/goccy/linuxwasm2go/p113.Fn8331
func Fn8331(*base.Module, int64, int32, int32) int64
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8346 github.com/goccy/linuxwasm2go/p103.Fn8346
func Fn8346(*base.Module, int64, int32, int64) int32
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8501 github.com/goccy/linuxwasm2go/p112.Fn8501
func Fn8501(*base.Module, int64)
//go:linkname Fn8546 github.com/goccy/linuxwasm2go/p74.Fn8546
func Fn8546(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn8603 github.com/goccy/linuxwasm2go/p41.Fn8603
func Fn8603(*base.Module, int64, int32)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p97.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8717 github.com/goccy/linuxwasm2go/p70.Fn8717
func Fn8717(*base.Module, int64, int64, int64)
//go:linkname Fn8727 github.com/goccy/linuxwasm2go/p112.Fn8727
func Fn8727(*base.Module, int64) int32
//go:linkname Fn8728 github.com/goccy/linuxwasm2go/p107.Fn8728
func Fn8728(*base.Module, int64) int32
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn9016 github.com/goccy/linuxwasm2go/p114.Fn9016
func Fn9016(*base.Module, int64, int64)
//go:linkname Fn9117 github.com/goccy/linuxwasm2go/p95.Fn9117
func Fn9117(*base.Module, int32, int64, int64) int32
//go:linkname Fn9179 github.com/goccy/linuxwasm2go/p109.Fn9179
func Fn9179(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9324 github.com/goccy/linuxwasm2go/p92.Fn9324
func Fn9324(*base.Module, int64, int32)
//go:linkname Fn9328 github.com/goccy/linuxwasm2go/p81.Fn9328
func Fn9328(*base.Module, int64, int64)
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9602 github.com/goccy/linuxwasm2go/p113.Fn9602
func Fn9602(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn9604 github.com/goccy/linuxwasm2go/p113.Fn9604
func Fn9604(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn9605 github.com/goccy/linuxwasm2go/p112.Fn9605
func Fn9605(*base.Module, int64, int32)
//go:linkname Fn9608 github.com/goccy/linuxwasm2go/p81.Fn9608
func Fn9608(*base.Module)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9699 github.com/goccy/linuxwasm2go/p107.Fn9699
func Fn9699(*base.Module)
//go:linkname Fn9702 github.com/goccy/linuxwasm2go/p53.Fn9702
func Fn9702(*base.Module, int64) int32
//go:linkname Fn9970 github.com/goccy/linuxwasm2go/p95.Fn9970
func Fn9970(*base.Module, int64, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10167 github.com/goccy/linuxwasm2go/p73.Fn10167
func Fn10167(*base.Module, int64, int64, int32)
//go:linkname Fn10177 github.com/goccy/linuxwasm2go/p63.Fn10177
func Fn10177(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn10187 github.com/goccy/linuxwasm2go/p77.Fn10187
func Fn10187(*base.Module, int64, int64)
//go:linkname Fn10316 github.com/goccy/linuxwasm2go/p110.Fn10316
func Fn10316(*base.Module, int64, int32) int32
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
//go:linkname Fn10999 github.com/goccy/linuxwasm2go/p84.Fn10999
func Fn10999(*base.Module, int64, int32) int32
//go:linkname Fn11095 github.com/goccy/linuxwasm2go/p102.Fn11095
func Fn11095(*base.Module, int32)
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p102.Fn11202
func Fn11202(*base.Module, int64, int64, int32) int32
//go:linkname Fn11258 github.com/goccy/linuxwasm2go/p98.Fn11258
func Fn11258(*base.Module, int64, int32) int32
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p94.Fn11457
func Fn11457(*base.Module, int64)
//go:linkname Fn11459 github.com/goccy/linuxwasm2go/p16.Fn11459
func Fn11459(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11466 github.com/goccy/linuxwasm2go/p88.Fn11466
func Fn11466(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11505 github.com/goccy/linuxwasm2go/p113.Fn11505
func Fn11505(*base.Module, int64, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11561 github.com/goccy/linuxwasm2go/p52.Fn11561
func Fn11561(*base.Module, int64, int32) int64
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11571 github.com/goccy/linuxwasm2go/p111.Fn11571
func Fn11571(*base.Module, int64, int32)
//go:linkname Fn11623 github.com/goccy/linuxwasm2go/p82.Fn11623
func Fn11623(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p97.Fn11634
func Fn11634(*base.Module, int64, int64, int64) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11787 github.com/goccy/linuxwasm2go/p73.Fn11787
func Fn11787(*base.Module, int32, int64, int64, int32, int32)
//go:linkname Fn11808 github.com/goccy/linuxwasm2go/p49.Fn11808
func Fn11808(*base.Module, int64, int64)
//go:linkname Fn11821 github.com/goccy/linuxwasm2go/p83.Fn11821
func Fn11821(*base.Module, int64, int64) int32
//go:linkname Fn11829 github.com/goccy/linuxwasm2go/p97.Fn11829
func Fn11829(*base.Module, int64, int64, int32) int32
//go:linkname Fn11837 github.com/goccy/linuxwasm2go/p101.Fn11837
func Fn11837(*base.Module, int64, int64)
//go:linkname Fn11838 github.com/goccy/linuxwasm2go/p29.Fn11838
func Fn11838(*base.Module, int64, int32, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11908 github.com/goccy/linuxwasm2go/p114.Fn11908
func Fn11908(*base.Module, int64, int64)
//go:linkname Fn11926 github.com/goccy/linuxwasm2go/p58.Fn11926
func Fn11926(*base.Module, int64, int64, int32) int32
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12130 github.com/goccy/linuxwasm2go/p89.Fn12130
func Fn12130(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12131 github.com/goccy/linuxwasm2go/p97.Fn12131
func Fn12131(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12132 github.com/goccy/linuxwasm2go/p56.Fn12132
func Fn12132(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12548 github.com/goccy/linuxwasm2go/p52.Fn12548
func Fn12548(*base.Module, int64)
//go:linkname Fn12550 github.com/goccy/linuxwasm2go/p54.Fn12550
func Fn12550(*base.Module, int64, int32)
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12584 github.com/goccy/linuxwasm2go/p98.Fn12584
func Fn12584(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12585 github.com/goccy/linuxwasm2go/p61.Fn12585
func Fn12585(*base.Module, int64, int32, int64) int64
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p110.Fn12590
func Fn12590(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn12597 github.com/goccy/linuxwasm2go/p107.Fn12597
func Fn12597(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn12678 github.com/goccy/linuxwasm2go/p111.Fn12678
func Fn12678(*base.Module, int64, int64, int32)
//go:linkname Fn12719 github.com/goccy/linuxwasm2go/p109.Fn12719
func Fn12719(*base.Module, int64)
//go:linkname Fn12720 github.com/goccy/linuxwasm2go/p102.Fn12720
func Fn12720(*base.Module, int64)
//go:linkname Fn12732 github.com/goccy/linuxwasm2go/p12.Fn12732
func Fn12732(*base.Module, int64, int64) int32
//go:linkname Fn12739 github.com/goccy/linuxwasm2go/p83.Fn12739
func Fn12739(*base.Module, int64, int64)
//go:linkname Fn12769 github.com/goccy/linuxwasm2go/p111.Fn12769
func Fn12769(*base.Module, int64)
//go:linkname Fn12792 github.com/goccy/linuxwasm2go/p92.Fn12792
func Fn12792(*base.Module, int64, int32) int32
//go:linkname Fn12793 github.com/goccy/linuxwasm2go/p94.Fn12793
func Fn12793(*base.Module, int64, int32)
//go:linkname Fn12808 github.com/goccy/linuxwasm2go/p103.Fn12808
func Fn12808(*base.Module, int64, int32) int64
//go:linkname Fn12859 github.com/goccy/linuxwasm2go/p26.Fn12859
func Fn12859(*base.Module, int64, int64, int32) int32
//go:linkname Fn12942 github.com/goccy/linuxwasm2go/p67.Fn12942
func Fn12942(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13038 github.com/goccy/linuxwasm2go/p49.Fn13038
func Fn13038(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13043 github.com/goccy/linuxwasm2go/p76.Fn13043
func Fn13043(*base.Module, int64, int64, int32) int32
//go:linkname Fn13246 github.com/goccy/linuxwasm2go/p61.Fn13246
func Fn13246(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p63.Fn13248
func Fn13248(*base.Module, int64) int64
//go:linkname Fn13510 github.com/goccy/linuxwasm2go/p42.Fn13510
func Fn13510(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn13522 github.com/goccy/linuxwasm2go/p23.Fn13522
func Fn13522(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn13614 github.com/goccy/linuxwasm2go/p40.Fn13614
func Fn13614(*base.Module, int64, int64)
//go:linkname Fn13692 github.com/goccy/linuxwasm2go/p98.Fn13692
func Fn13692(*base.Module, int64)
//go:linkname Fn13763 github.com/goccy/linuxwasm2go/p98.Fn13763
func Fn13763(*base.Module, int64) int64
//go:linkname Fn13764 github.com/goccy/linuxwasm2go/p100.Fn13764
func Fn13764(*base.Module, int64, int64) int64
//go:linkname Fn13765 github.com/goccy/linuxwasm2go/p96.Fn13765
func Fn13765(*base.Module, int64) int64
//go:linkname Fn13766 github.com/goccy/linuxwasm2go/p101.Fn13766
func Fn13766(*base.Module, int64, int64) int64
//go:linkname Fn13852 github.com/goccy/linuxwasm2go/p53.Fn13852
func Fn13852(*base.Module, int64, int64, int64) int32
//go:linkname Fn13856 github.com/goccy/linuxwasm2go/p96.Fn13856
func Fn13856(*base.Module, int64, int32)
//go:linkname Fn13859 github.com/goccy/linuxwasm2go/p91.Fn13859
func Fn13859(*base.Module, int64, int64, int64) int64
//go:linkname Fn13955 github.com/goccy/linuxwasm2go/p92.Fn13955
func Fn13955(*base.Module, int64, int32, int32) int32
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14167 github.com/goccy/linuxwasm2go/p72.Fn14167
func Fn14167(*base.Module, int64, int64) int32
//go:linkname Fn14176 github.com/goccy/linuxwasm2go/p43.Fn14176
func Fn14176(*base.Module, int64, int64, int64) int32
//go:linkname Fn14177 github.com/goccy/linuxwasm2go/p35.Fn14177
func Fn14177(*base.Module, int64, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p112.Fn14246
func Fn14246(*base.Module, int64)
//go:linkname Fn14289 github.com/goccy/linuxwasm2go/p74.Fn14289
func Fn14289(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p106.Fn14448
func Fn14448(*base.Module, int64, int64, int32)
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p61.Fn14464
func Fn14464(*base.Module, int64)
//go:linkname Fn14538 github.com/goccy/linuxwasm2go/p113.Fn14538
func Fn14538(*base.Module, int64)
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15393 github.com/goccy/linuxwasm2go/p77.Fn15393
func Fn15393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15394 github.com/goccy/linuxwasm2go/p103.Fn15394
func Fn15394(*base.Module, int64, int32, int64) int32
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15420 github.com/goccy/linuxwasm2go/p103.Fn15420
func Fn15420(*base.Module, int64, int64, int64)
//go:linkname Fn15427 github.com/goccy/linuxwasm2go/p87.Fn15427
func Fn15427(*base.Module, int64, int32) int32
//go:linkname Fn15428 github.com/goccy/linuxwasm2go/p54.Fn15428
func Fn15428(*base.Module, int64, int32) int32
//go:linkname Fn15434 github.com/goccy/linuxwasm2go/p87.Fn15434
func Fn15434(*base.Module, int64, int32) int32
//go:linkname Fn15438 github.com/goccy/linuxwasm2go/p68.Fn15438
func Fn15438(*base.Module, int64) int32
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15592 github.com/goccy/linuxwasm2go/p92.Fn15592
func Fn15592(*base.Module, int64)
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15718 github.com/goccy/linuxwasm2go/p115.Fn15718
func Fn15718(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15744 github.com/goccy/linuxwasm2go/p113.Fn15744
func Fn15744(*base.Module, int64, int64, int64)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15749 github.com/goccy/linuxwasm2go/p46.Fn15749
func Fn15749(*base.Module, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15810 github.com/goccy/linuxwasm2go/p75.Fn15810
func Fn15810(*base.Module, int64)
//go:linkname Fn15824 github.com/goccy/linuxwasm2go/p95.Fn15824
func Fn15824(*base.Module, int64, int64, int64, int64)
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15841 github.com/goccy/linuxwasm2go/p111.Fn15841
func Fn15841(*base.Module, int64) int64
//go:linkname Fn15842 github.com/goccy/linuxwasm2go/p112.Fn15842
func Fn15842(*base.Module, int64) int64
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
//go:linkname Fn15878 github.com/goccy/linuxwasm2go/p109.Fn15878
func Fn15878(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15902 github.com/goccy/linuxwasm2go/p78.Fn15902
func Fn15902(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p93.Fn15933
func Fn15933(*base.Module, int64)
//go:linkname Fn15935 github.com/goccy/linuxwasm2go/p109.Fn15935
func Fn15935(*base.Module, int64, int64, int64, int64, int64)
