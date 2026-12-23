//go:build !(linux || darwin) || !arm64 && !amd64

package p90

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
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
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
//go:linkname Fn337 github.com/goccy/linuxwasm2go/p68.Fn337
func Fn337(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p112.Fn427
func Fn427(*base.Module, int64, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn464 github.com/goccy/linuxwasm2go/p101.Fn464
func Fn464(*base.Module, int32, int64, int64) int32
//go:linkname Fn484 github.com/goccy/linuxwasm2go/p101.Fn484
func Fn484(*base.Module, int64, int64)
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
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn600 github.com/goccy/linuxwasm2go/p111.Fn600
func Fn600(*base.Module, int64)
//go:linkname Fn690 github.com/goccy/linuxwasm2go/p111.Fn690
func Fn690(*base.Module, int32) int64
//go:linkname Fn696 github.com/goccy/linuxwasm2go/p110.Fn696
func Fn696(*base.Module, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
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
//go:linkname Fn1237 github.com/goccy/linuxwasm2go/p110.Fn1237
func Fn1237(*base.Module, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1277 github.com/goccy/linuxwasm2go/p57.Fn1277
func Fn1277(*base.Module, int64, int32, int32, int32, int64, int32)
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
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p114.Fn1356
func Fn1356(*base.Module, int64, int32, int32) int32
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
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1422 github.com/goccy/linuxwasm2go/p30.Fn1422
func Fn1422(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1441 github.com/goccy/linuxwasm2go/p68.Fn1441
func Fn1441(*base.Module, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1458 github.com/goccy/linuxwasm2go/p62.Fn1458
func Fn1458(*base.Module, int64) int32
//go:linkname Fn1460 github.com/goccy/linuxwasm2go/p105.Fn1460
func Fn1460(*base.Module)
//go:linkname Fn1461 github.com/goccy/linuxwasm2go/p95.Fn1461
func Fn1461(*base.Module, int64) int32
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1466 github.com/goccy/linuxwasm2go/p50.Fn1466
func Fn1466(*base.Module, int64, int32) int32
//go:linkname Fn1469 github.com/goccy/linuxwasm2go/p92.Fn1469
func Fn1469(*base.Module, int64)
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1564 github.com/goccy/linuxwasm2go/p66.Fn1564
func Fn1564(*base.Module, int64, int32) int32
//go:linkname Fn1570 github.com/goccy/linuxwasm2go/p111.Fn1570
func Fn1570(*base.Module, int64) int32
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p111.Fn1571
func Fn1571(*base.Module, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p78.Fn1596
func Fn1596(*base.Module)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p105.Fn1597
func Fn1597(*base.Module, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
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
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p64.Fn1742
func Fn1742(*base.Module)
//go:linkname Fn1748 github.com/goccy/linuxwasm2go/p112.Fn1748
func Fn1748(*base.Module, int64)
//go:linkname Fn1752 github.com/goccy/linuxwasm2go/p114.Fn1752
func Fn1752(*base.Module, int64)
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1781 github.com/goccy/linuxwasm2go/p101.Fn1781
func Fn1781(*base.Module, int64, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1792 github.com/goccy/linuxwasm2go/p89.Fn1792
func Fn1792(*base.Module)
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p58.Fn1794
func Fn1794(*base.Module, int32)
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p57.Fn2073
func Fn2073(*base.Module, int32)
//go:linkname Fn2276 github.com/goccy/linuxwasm2go/p74.Fn2276
func Fn2276(*base.Module, int64, int64) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p79.Fn2447
func Fn2447(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2594 github.com/goccy/linuxwasm2go/p78.Fn2594
func Fn2594(*base.Module, int64, int64, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p105.Fn2605
func Fn2605(*base.Module, int32)
//go:linkname Fn2609 github.com/goccy/linuxwasm2go/p100.Fn2609
func Fn2609(*base.Module, int64, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2624 github.com/goccy/linuxwasm2go/p77.Fn2624
func Fn2624(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2629 github.com/goccy/linuxwasm2go/p115.Fn2629
func Fn2629(*base.Module, int64)
//go:linkname Fn2643 github.com/goccy/linuxwasm2go/p54.Fn2643
func Fn2643(*base.Module, int64, int64) int64
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2909 github.com/goccy/linuxwasm2go/p29.Fn2909
func Fn2909(*base.Module, int32, int64, int32)
//go:linkname Fn2917 github.com/goccy/linuxwasm2go/p64.Fn2917
func Fn2917(*base.Module, int64, int64)
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p37.Fn2948
func Fn2948(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p113.Fn3007
func Fn3007(*base.Module)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3254 github.com/goccy/linuxwasm2go/p92.Fn3254
func Fn3254(*base.Module, int64, int64)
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
//go:linkname Fn3501 github.com/goccy/linuxwasm2go/p43.Fn3501
func Fn3501(*base.Module, int64)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p50.Fn3519
func Fn3519(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3763 github.com/goccy/linuxwasm2go/p72.Fn3763
func Fn3763(*base.Module, int64, int64) int64
//go:linkname Fn3772 github.com/goccy/linuxwasm2go/p63.Fn3772
func Fn3772(*base.Module, int64, int32, int64) int32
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
//go:linkname Fn3894 github.com/goccy/linuxwasm2go/p65.Fn3894
func Fn3894(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p80.Fn3897
func Fn3897(*base.Module, int64, int32, int64) int32
//go:linkname Fn3913 github.com/goccy/linuxwasm2go/p96.Fn3913
func Fn3913(*base.Module, int64, int32, int64) int32
//go:linkname Fn3916 github.com/goccy/linuxwasm2go/p88.Fn3916
func Fn3916(*base.Module, int64, int64) int64
//go:linkname Fn3956 github.com/goccy/linuxwasm2go/p78.Fn3956
func Fn3956(*base.Module, int32, int64) int32
//go:linkname Fn3964 github.com/goccy/linuxwasm2go/p69.Fn3964
func Fn3964(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn3990 github.com/goccy/linuxwasm2go/p107.Fn3990
func Fn3990(*base.Module, int64, int32, int32)
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p105.Fn4012
func Fn4012(*base.Module, int64)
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
//go:linkname Fn4022 github.com/goccy/linuxwasm2go/p105.Fn4022
func Fn4022(*base.Module, int64, int64)
//go:linkname Fn4028 github.com/goccy/linuxwasm2go/p95.Fn4028
func Fn4028(*base.Module, int64)
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p91.Fn4064
func Fn4064(*base.Module, int64, int64) int64
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4124 github.com/goccy/linuxwasm2go/p112.Fn4124
func Fn4124(*base.Module, int64, int64) int32
//go:linkname Fn4144 github.com/goccy/linuxwasm2go/p114.Fn4144
func Fn4144(*base.Module, int64, int64, int32) int32
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p52.Fn4151
func Fn4151(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4187 github.com/goccy/linuxwasm2go/p108.Fn4187
func Fn4187(*base.Module, int32) int64
//go:linkname Fn4212 github.com/goccy/linuxwasm2go/p99.Fn4212
func Fn4212(*base.Module, int64) int32
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4321 github.com/goccy/linuxwasm2go/p113.Fn4321
func Fn4321(*base.Module, int64, int32)
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p114.Fn4325
func Fn4325(*base.Module, int64, int64, int64)
//go:linkname Fn4326 github.com/goccy/linuxwasm2go/p88.Fn4326
func Fn4326(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4453 github.com/goccy/linuxwasm2go/p78.Fn4453
func Fn4453(*base.Module, int64, int64, int64) int32
//go:linkname Fn4509 github.com/goccy/linuxwasm2go/p79.Fn4509
func Fn4509(*base.Module, int64, int64) int32
//go:linkname Fn4512 github.com/goccy/linuxwasm2go/p88.Fn4512
func Fn4512(*base.Module, int64, int64, int32) int64
//go:linkname Fn4532 github.com/goccy/linuxwasm2go/p114.Fn4532
func Fn4532(*base.Module, int64) int32
//go:linkname Fn4584 github.com/goccy/linuxwasm2go/p114.Fn4584
func Fn4584(*base.Module, int64)
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p63.Fn4669
func Fn4669(*base.Module, int64, int64, int32) int64
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4883 github.com/goccy/linuxwasm2go/p81.Fn4883
func Fn4883(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4903 github.com/goccy/linuxwasm2go/p83.Fn4903
func Fn4903(*base.Module, int64) int64
//go:linkname Fn4905 github.com/goccy/linuxwasm2go/p84.Fn4905
func Fn4905(*base.Module, int64)
//go:linkname Fn4925 github.com/goccy/linuxwasm2go/p43.Fn4925
func Fn4925(*base.Module, int64, int32) int32
//go:linkname Fn4998 github.com/goccy/linuxwasm2go/p102.Fn4998
func Fn4998(*base.Module, int64, int32, int64)
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5340 github.com/goccy/linuxwasm2go/p70.Fn5340
func Fn5340(*base.Module, int64)
//go:linkname Fn5346 github.com/goccy/linuxwasm2go/p108.Fn5346
func Fn5346(*base.Module, int64, int64, int64)
//go:linkname Fn5347 github.com/goccy/linuxwasm2go/p114.Fn5347
func Fn5347(*base.Module, int64)
//go:linkname Fn5473 github.com/goccy/linuxwasm2go/p113.Fn5473
func Fn5473(*base.Module, int64, int64) int64
//go:linkname Fn5474 github.com/goccy/linuxwasm2go/p114.Fn5474
func Fn5474(*base.Module, int64)
//go:linkname Fn5480 github.com/goccy/linuxwasm2go/p111.Fn5480
func Fn5480(*base.Module, int64, int64, int64) int32
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p94.Fn5594
func Fn5594(*base.Module, int64, int64, int32) int32
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5697 github.com/goccy/linuxwasm2go/p74.Fn5697
func Fn5697(*base.Module, int64, int64, int64) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5936 github.com/goccy/linuxwasm2go/p104.Fn5936
func Fn5936(*base.Module, int64, int32, int64) int32
//go:linkname Fn5938 github.com/goccy/linuxwasm2go/p114.Fn5938
func Fn5938(*base.Module, int64, int64, int32) int64
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6025 github.com/goccy/linuxwasm2go/p65.Fn6025
func Fn6025(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn6033 github.com/goccy/linuxwasm2go/p102.Fn6033
func Fn6033(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn6040 github.com/goccy/linuxwasm2go/p3.Fn6040
func Fn6040(*base.Module, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6133 github.com/goccy/linuxwasm2go/p106.Fn6133
func Fn6133(*base.Module, int64) int32
//go:linkname Fn6141 github.com/goccy/linuxwasm2go/p69.Fn6141
func Fn6141(*base.Module, int64, int32)
//go:linkname Fn6172 github.com/goccy/linuxwasm2go/p54.Fn6172
func Fn6172(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6638 github.com/goccy/linuxwasm2go/p114.Fn6638
func Fn6638(*base.Module, int64, int64, int64, int64)
//go:linkname Fn7086 github.com/goccy/linuxwasm2go/p89.Fn7086
func Fn7086(*base.Module, int64, int64, int64) int32
//go:linkname Fn7087 github.com/goccy/linuxwasm2go/p83.Fn7087
func Fn7087(*base.Module, int64, int64, int64, int32)
//go:linkname Fn7097 github.com/goccy/linuxwasm2go/p71.Fn7097
func Fn7097(*base.Module, int64, int64, int64, int64, int32, int32) int64
//go:linkname Fn7109 github.com/goccy/linuxwasm2go/p64.Fn7109
func Fn7109(*base.Module, int64, int64, int32)
//go:linkname Fn7157 github.com/goccy/linuxwasm2go/p54.Fn7157
func Fn7157(*base.Module, int64) int64
//go:linkname Fn7229 github.com/goccy/linuxwasm2go/p37.Fn7229
func Fn7229(*base.Module, int64, int64, int32) int32
//go:linkname Fn7235 github.com/goccy/linuxwasm2go/p101.Fn7235
func Fn7235(*base.Module, int64, int64) int32
//go:linkname Fn7239 github.com/goccy/linuxwasm2go/p27.Fn7239
func Fn7239(*base.Module, int64, int64, int32) int32
//go:linkname Fn7413 github.com/goccy/linuxwasm2go/p91.Fn7413
func Fn7413(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7416 github.com/goccy/linuxwasm2go/p106.Fn7416
func Fn7416(*base.Module, int64)
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p40.Fn7462
func Fn7462(*base.Module, int32, int64, int32) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7536 github.com/goccy/linuxwasm2go/p112.Fn7536
func Fn7536(*base.Module, int64) int32
//go:linkname Fn7558 github.com/goccy/linuxwasm2go/p112.Fn7558
func Fn7558(*base.Module, int64) int32
//go:linkname Fn7589 github.com/goccy/linuxwasm2go/p111.Fn7589
func Fn7589(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7750 github.com/goccy/linuxwasm2go/p92.Fn7750
func Fn7750(*base.Module, int64, int64, int64) int32
//go:linkname Fn7766 github.com/goccy/linuxwasm2go/p103.Fn7766
func Fn7766(*base.Module, int32) int64
//go:linkname Fn7767 github.com/goccy/linuxwasm2go/p48.Fn7767
func Fn7767(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn7864 github.com/goccy/linuxwasm2go/p108.Fn7864
func Fn7864(*base.Module, int64)
//go:linkname Fn7986 github.com/goccy/linuxwasm2go/p64.Fn7986
func Fn7986(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn7995 github.com/goccy/linuxwasm2go/p104.Fn7995
func Fn7995(*base.Module, int64)
//go:linkname Fn7997 github.com/goccy/linuxwasm2go/p37.Fn7997
func Fn7997(*base.Module, int64, int32, int32) int32
//go:linkname Fn7998 github.com/goccy/linuxwasm2go/p58.Fn7998
func Fn7998(*base.Module, int64, int32)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p91.Fn8004
func Fn8004(*base.Module, int64) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p75.Fn8005
func Fn8005(*base.Module, int64, int64)
//go:linkname Fn8014 github.com/goccy/linuxwasm2go/p95.Fn8014
func Fn8014(*base.Module, int64)
//go:linkname Fn8015 github.com/goccy/linuxwasm2go/p52.Fn8015
func Fn8015(*base.Module, int64, int32)
//go:linkname Fn8040 github.com/goccy/linuxwasm2go/p88.Fn8040
func Fn8040(*base.Module, int64, int32) int32
//go:linkname Fn8053 github.com/goccy/linuxwasm2go/p84.Fn8053
func Fn8053(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn8070 github.com/goccy/linuxwasm2go/p111.Fn8070
func Fn8070(*base.Module, int64)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p112.Fn8211
func Fn8211(*base.Module, int64) int32
//go:linkname Fn8227 github.com/goccy/linuxwasm2go/p114.Fn8227
func Fn8227(*base.Module, int32, int32) int64
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p103.Fn8366
func Fn8366(*base.Module, int64, int64, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8449 github.com/goccy/linuxwasm2go/p92.Fn8449
func Fn8449(*base.Module, int64) int64
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8473 github.com/goccy/linuxwasm2go/p113.Fn8473
func Fn8473(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8482 github.com/goccy/linuxwasm2go/p84.Fn8482
func Fn8482(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn8485 github.com/goccy/linuxwasm2go/p113.Fn8485
func Fn8485(*base.Module, int64, int32)
//go:linkname Fn8575 github.com/goccy/linuxwasm2go/p43.Fn8575
func Fn8575(*base.Module, int64, int64) int64
//go:linkname Fn8577 github.com/goccy/linuxwasm2go/p66.Fn8577
func Fn8577(*base.Module, int64) int32
//go:linkname Fn8610 github.com/goccy/linuxwasm2go/p106.Fn8610
func Fn8610(*base.Module, int64)
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p68.Fn8653
func Fn8653(*base.Module, int64) int64
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p101.Fn8662
func Fn8662(*base.Module, int64, int32, int32) int32
//go:linkname Fn8923 github.com/goccy/linuxwasm2go/p112.Fn8923
func Fn8923(*base.Module, int32) int32
//go:linkname Fn8988 github.com/goccy/linuxwasm2go/p85.Fn8988
func Fn8988(*base.Module, int64, int64) int32
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn9122 github.com/goccy/linuxwasm2go/p96.Fn9122
func Fn9122(*base.Module, int64, int64, int64) int32
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9173 github.com/goccy/linuxwasm2go/p107.Fn9173
func Fn9173(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9206 github.com/goccy/linuxwasm2go/p76.Fn9206
func Fn9206(*base.Module, int64, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9519 github.com/goccy/linuxwasm2go/p33.Fn9519
func Fn9519(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9967 github.com/goccy/linuxwasm2go/p95.Fn9967
func Fn9967(*base.Module, int64)
//go:linkname Fn9970 github.com/goccy/linuxwasm2go/p95.Fn9970
func Fn9970(*base.Module, int64, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10235 github.com/goccy/linuxwasm2go/p79.Fn10235
func Fn10235(*base.Module, int64, int64, int64) int32
//go:linkname Fn10265 github.com/goccy/linuxwasm2go/p114.Fn10265
func Fn10265(*base.Module, int64)
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p114.Fn10268
func Fn10268(*base.Module, int64)
//go:linkname Fn10333 github.com/goccy/linuxwasm2go/p110.Fn10333
func Fn10333(*base.Module, int32, int32) int64
//go:linkname Fn10334 github.com/goccy/linuxwasm2go/p112.Fn10334
func Fn10334(*base.Module, int64)
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p105.Fn10337
func Fn10337(*base.Module, int64)
//go:linkname Fn10635 github.com/goccy/linuxwasm2go/p64.Fn10635
func Fn10635(*base.Module, int64, int64) int32
//go:linkname Fn10971 github.com/goccy/linuxwasm2go/p54.Fn10971
func Fn10971(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10974 github.com/goccy/linuxwasm2go/p36.Fn10974
func Fn10974(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn11198 github.com/goccy/linuxwasm2go/p110.Fn11198
func Fn11198(*base.Module, int64) int32
//go:linkname Fn11209 github.com/goccy/linuxwasm2go/p102.Fn11209
func Fn11209(*base.Module, int64) int32
//go:linkname Fn11220 github.com/goccy/linuxwasm2go/p96.Fn11220
func Fn11220(*base.Module, int64, int32, int64) int32
//go:linkname Fn11222 github.com/goccy/linuxwasm2go/p79.Fn11222
func Fn11222(*base.Module, int64, int64) int64
//go:linkname Fn11224 github.com/goccy/linuxwasm2go/p103.Fn11224
func Fn11224(*base.Module, int64, int64) int32
//go:linkname Fn11225 github.com/goccy/linuxwasm2go/p108.Fn11225
func Fn11225(*base.Module, int64, int64, int32) int32
//go:linkname Fn11226 github.com/goccy/linuxwasm2go/p59.Fn11226
func Fn11226(*base.Module, int64, int64) int32
//go:linkname Fn11227 github.com/goccy/linuxwasm2go/p81.Fn11227
func Fn11227(*base.Module, int64, int64) int32
//go:linkname Fn11291 github.com/goccy/linuxwasm2go/p44.Fn11291
func Fn11291(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11496 github.com/goccy/linuxwasm2go/p115.Fn11496
func Fn11496(*base.Module, int64)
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
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11561 github.com/goccy/linuxwasm2go/p52.Fn11561
func Fn11561(*base.Module, int64, int32) int64
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11565 github.com/goccy/linuxwasm2go/p58.Fn11565
func Fn11565(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn11568 github.com/goccy/linuxwasm2go/p112.Fn11568
func Fn11568(*base.Module, int64, int32) int64
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11584 github.com/goccy/linuxwasm2go/p105.Fn11584
func Fn11584(*base.Module, int64) int32
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11610 github.com/goccy/linuxwasm2go/p52.Fn11610
func Fn11610(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p97.Fn11634
func Fn11634(*base.Module, int64, int64, int64) int32
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11744 github.com/goccy/linuxwasm2go/p60.Fn11744
func Fn11744(*base.Module, int64, int64, int64) int32
//go:linkname Fn11745 github.com/goccy/linuxwasm2go/p60.Fn11745
func Fn11745(*base.Module, int64, int32, int64) int32
//go:linkname Fn11800 github.com/goccy/linuxwasm2go/p72.Fn11800
func Fn11800(*base.Module, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn12467 github.com/goccy/linuxwasm2go/p80.Fn12467
func Fn12467(*base.Module, int64, int64, int64) int32
//go:linkname Fn12580 github.com/goccy/linuxwasm2go/p105.Fn12580
func Fn12580(*base.Module, int64, int32) int32
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12650 github.com/goccy/linuxwasm2go/p55.Fn12650
func Fn12650(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12804 github.com/goccy/linuxwasm2go/p110.Fn12804
func Fn12804(*base.Module, int64, int64) int32
//go:linkname Fn12867 github.com/goccy/linuxwasm2go/p66.Fn12867
func Fn12867(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12896 github.com/goccy/linuxwasm2go/p81.Fn12896
func Fn12896(*base.Module, int64, int64) int32
//go:linkname Fn13351 github.com/goccy/linuxwasm2go/p114.Fn13351
func Fn13351(*base.Module, int64) int32
//go:linkname Fn13527 github.com/goccy/linuxwasm2go/p85.Fn13527
func Fn13527(*base.Module, int64, int32, int32, int64, int64) int32
//go:linkname Fn13592 github.com/goccy/linuxwasm2go/p79.Fn13592
func Fn13592(*base.Module, int64, int32)
//go:linkname Fn13716 github.com/goccy/linuxwasm2go/p25.Fn13716
func Fn13716(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13777 github.com/goccy/linuxwasm2go/p47.Fn13777
func Fn13777(*base.Module, int64, int32, int32)
//go:linkname Fn14383 github.com/goccy/linuxwasm2go/p107.Fn14383
func Fn14383(*base.Module, int64, int64) int32
//go:linkname Fn14659 github.com/goccy/linuxwasm2go/p110.Fn14659
func Fn14659(*base.Module, int64, int64)
//go:linkname Fn14663 github.com/goccy/linuxwasm2go/p62.Fn14663
func Fn14663(*base.Module, int64, int64) int64
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn14981 github.com/goccy/linuxwasm2go/p72.Fn14981
func Fn14981(*base.Module, int64) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15208 github.com/goccy/linuxwasm2go/p78.Fn15208
func Fn15208(*base.Module, int64, int32) int64
//go:linkname Fn15236 github.com/goccy/linuxwasm2go/p71.Fn15236
func Fn15236(*base.Module, int64, int64)
//go:linkname Fn15253 github.com/goccy/linuxwasm2go/p67.Fn15253
func Fn15253(*base.Module, int64)
//go:linkname Fn15340 github.com/goccy/linuxwasm2go/p81.Fn15340
func Fn15340(*base.Module, int64, int64, int32) int32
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
//go:linkname Fn15390 github.com/goccy/linuxwasm2go/p98.Fn15390
func Fn15390(*base.Module, int64, int64, int32) int32
//go:linkname Fn15394 github.com/goccy/linuxwasm2go/p103.Fn15394
func Fn15394(*base.Module, int64, int32, int64) int32
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15419 github.com/goccy/linuxwasm2go/p104.Fn15419
func Fn15419(*base.Module, int64, int64) int32
//go:linkname Fn15458 github.com/goccy/linuxwasm2go/p110.Fn15458
func Fn15458(*base.Module, int64)
//go:linkname Fn15469 github.com/goccy/linuxwasm2go/p40.Fn15469
func Fn15469(*base.Module, int64) int32
//go:linkname Fn15484 github.com/goccy/linuxwasm2go/p72.Fn15484
func Fn15484(*base.Module, int64, int64) int32
//go:linkname Fn15503 github.com/goccy/linuxwasm2go/p105.Fn15503
func Fn15503(*base.Module, int64)
//go:linkname Fn15515 github.com/goccy/linuxwasm2go/p91.Fn15515
func Fn15515(*base.Module, int64, int32)
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15568 github.com/goccy/linuxwasm2go/p105.Fn15568
func Fn15568(*base.Module, int64) int64
//go:linkname Fn15572 github.com/goccy/linuxwasm2go/p102.Fn15572
func Fn15572(*base.Module, int64) int32
//go:linkname Fn15577 github.com/goccy/linuxwasm2go/p105.Fn15577
func Fn15577(*base.Module, int64) int64
//go:linkname Fn15578 github.com/goccy/linuxwasm2go/p106.Fn15578
func Fn15578(*base.Module, int64, int64) int64
//go:linkname Fn15585 github.com/goccy/linuxwasm2go/p110.Fn15585
func Fn15585(*base.Module, int64)
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15618 github.com/goccy/linuxwasm2go/p76.Fn15618
func Fn15618(*base.Module, int64, int64) int32
//go:linkname Fn15619 github.com/goccy/linuxwasm2go/p74.Fn15619
func Fn15619(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn15708 github.com/goccy/linuxwasm2go/p103.Fn15708
func Fn15708(*base.Module, int64, int64) int64
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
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
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15882 github.com/goccy/linuxwasm2go/p107.Fn15882
func Fn15882(*base.Module, int64, int32) int64
//go:linkname Fn15883 github.com/goccy/linuxwasm2go/p101.Fn15883
func Fn15883(*base.Module, int64, int32) int64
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
//go:linkname Fn15931 github.com/goccy/linuxwasm2go/p108.Fn15931
func Fn15931(*base.Module, int64, int64, int64) int64
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p106.Fn15932
func Fn15932(*base.Module, int64, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p93.Fn15933
func Fn15933(*base.Module, int64)
