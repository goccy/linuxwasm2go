//go:build !(linux || darwin) || !arm64 && !amd64

package p80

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
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn292 github.com/goccy/linuxwasm2go/p113.Fn292
func Fn292(*base.Module, int64) int64
//go:linkname Fn318 github.com/goccy/linuxwasm2go/p114.Fn318
func Fn318(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn360 github.com/goccy/linuxwasm2go/p33.Fn360
func Fn360(*base.Module, int64, int32, int64) int32
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn440 github.com/goccy/linuxwasm2go/p76.Fn440
func Fn440(*base.Module, int32) int64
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
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn650 github.com/goccy/linuxwasm2go/p83.Fn650
func Fn650(*base.Module, int64, int32, int32) int32
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn696 github.com/goccy/linuxwasm2go/p110.Fn696
func Fn696(*base.Module, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p113.Fn757
func Fn757(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p105.Fn765
func Fn765(*base.Module, int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn882 github.com/goccy/linuxwasm2go/p108.Fn882
func Fn882(*base.Module, int32) int32
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn898 github.com/goccy/linuxwasm2go/p109.Fn898
func Fn898(*base.Module, int64, int64, int64, int64)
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
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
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
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1277 github.com/goccy/linuxwasm2go/p57.Fn1277
func Fn1277(*base.Module, int64, int32, int32, int32, int64, int32)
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
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p114.Fn1356
func Fn1356(*base.Module, int64, int32, int32) int32
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p105.Fn1357
func Fn1357(*base.Module, int64) int32
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p96.Fn1358
func Fn1358(*base.Module, int64, int32, int32)
//go:linkname Fn1362 github.com/goccy/linuxwasm2go/p111.Fn1362
func Fn1362(*base.Module, int64)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p110.Fn1366
func Fn1366(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p113.Fn1373
func Fn1373(*base.Module, int64)
//go:linkname Fn1375 github.com/goccy/linuxwasm2go/p114.Fn1375
func Fn1375(*base.Module, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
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
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p112.Fn1452
func Fn1452(*base.Module)
//go:linkname Fn1453 github.com/goccy/linuxwasm2go/p112.Fn1453
func Fn1453(*base.Module)
//go:linkname Fn1482 github.com/goccy/linuxwasm2go/p113.Fn1482
func Fn1482(*base.Module, int64, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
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
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1747 github.com/goccy/linuxwasm2go/p110.Fn1747
func Fn1747(*base.Module, int32) int64
//go:linkname Fn1748 github.com/goccy/linuxwasm2go/p112.Fn1748
func Fn1748(*base.Module, int64)
//go:linkname Fn1755 github.com/goccy/linuxwasm2go/p96.Fn1755
func Fn1755(*base.Module, int64, int64, int32, int32)
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p104.Fn2092
func Fn2092(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p109.Fn2400
func Fn2400(*base.Module, int64)
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p79.Fn2447
func Fn2447(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2550 github.com/goccy/linuxwasm2go/p60.Fn2550
func Fn2550(*base.Module, int64, int64, int64) int64
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2566 github.com/goccy/linuxwasm2go/p89.Fn2566
func Fn2566(*base.Module, int64, int64)
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2622 github.com/goccy/linuxwasm2go/p115.Fn2622
func Fn2622(*base.Module, int64, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2678 github.com/goccy/linuxwasm2go/p57.Fn2678
func Fn2678(*base.Module, int64, int32, int64) int32
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2868 github.com/goccy/linuxwasm2go/p44.Fn2868
func Fn2868(*base.Module, int64) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2915 github.com/goccy/linuxwasm2go/p97.Fn2915
func Fn2915(*base.Module, int64, int64)
//go:linkname Fn2917 github.com/goccy/linuxwasm2go/p64.Fn2917
func Fn2917(*base.Module, int64, int64)
//go:linkname Fn2932 github.com/goccy/linuxwasm2go/p75.Fn2932
func Fn2932(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn3079 github.com/goccy/linuxwasm2go/p109.Fn3079
func Fn3079(*base.Module, int64)
//go:linkname Fn3114 github.com/goccy/linuxwasm2go/p47.Fn3114
func Fn3114(*base.Module, int64) int32
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p76.Fn3255
func Fn3255(*base.Module, int64, int64, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p94.Fn3275
func Fn3275(*base.Module, int64) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p63.Fn3407
func Fn3407(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3408 github.com/goccy/linuxwasm2go/p77.Fn3408
func Fn3408(*base.Module, int64, int64, int64) int32
//go:linkname Fn3457 github.com/goccy/linuxwasm2go/p51.Fn3457
func Fn3457(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3458 github.com/goccy/linuxwasm2go/p76.Fn3458
func Fn3458(*base.Module, int64, int64)
//go:linkname Fn3480 github.com/goccy/linuxwasm2go/p88.Fn3480
func Fn3480(*base.Module, int64, int32, int64)
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p56.Fn3505
func Fn3505(*base.Module, int64, int32)
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p91.Fn3514
func Fn3514(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3670 github.com/goccy/linuxwasm2go/p114.Fn3670
func Fn3670(*base.Module, int64, int64, int32) int64
//go:linkname Fn3697 github.com/goccy/linuxwasm2go/p71.Fn3697
func Fn3697(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3812 github.com/goccy/linuxwasm2go/p78.Fn3812
func Fn3812(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p56.Fn3898
func Fn3898(*base.Module, int64, int32) int64
//go:linkname Fn3900 github.com/goccy/linuxwasm2go/p51.Fn3900
func Fn3900(*base.Module, int64, int64) int32
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p110.Fn3903
func Fn3903(*base.Module, int64)
//go:linkname Fn3904 github.com/goccy/linuxwasm2go/p50.Fn3904
func Fn3904(*base.Module, int64, int32) int64
//go:linkname Fn3905 github.com/goccy/linuxwasm2go/p44.Fn3905
func Fn3905(*base.Module, int64, int32, int64) int64
//go:linkname Fn3906 github.com/goccy/linuxwasm2go/p93.Fn3906
func Fn3906(*base.Module, int64) int32
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p104.Fn3917
func Fn3917(*base.Module, int64, int64, int32) int64
//go:linkname Fn3943 github.com/goccy/linuxwasm2go/p73.Fn3943
func Fn3943(*base.Module, int64) int32
//go:linkname Fn3977 github.com/goccy/linuxwasm2go/p102.Fn3977
func Fn3977(*base.Module, int64)
//go:linkname Fn3979 github.com/goccy/linuxwasm2go/p78.Fn3979
func Fn3979(*base.Module, int64, int64) int32
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p105.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p73.Fn4037
func Fn4037(*base.Module, int64, int64, int64)
//go:linkname Fn4040 github.com/goccy/linuxwasm2go/p98.Fn4040
func Fn4040(*base.Module, int64, int32)
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p91.Fn4064
func Fn4064(*base.Module, int64, int64) int64
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p101.Fn4065
func Fn4065(*base.Module, int64, int64, int64) int64
//go:linkname Fn4093 github.com/goccy/linuxwasm2go/p97.Fn4093
func Fn4093(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4114 github.com/goccy/linuxwasm2go/p95.Fn4114
func Fn4114(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4212 github.com/goccy/linuxwasm2go/p99.Fn4212
func Fn4212(*base.Module, int64) int32
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4239 github.com/goccy/linuxwasm2go/p90.Fn4239
func Fn4239(*base.Module, int64)
//go:linkname Fn4274 github.com/goccy/linuxwasm2go/p72.Fn4274
func Fn4274(*base.Module, int64, int64, int32) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4457 github.com/goccy/linuxwasm2go/p109.Fn4457
func Fn4457(*base.Module, int64) int32
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4504 github.com/goccy/linuxwasm2go/p112.Fn4504
func Fn4504(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4625 github.com/goccy/linuxwasm2go/p70.Fn4625
func Fn4625(*base.Module, int64, int64, int64) int32
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4663 github.com/goccy/linuxwasm2go/p46.Fn4663
func Fn4663(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4664 github.com/goccy/linuxwasm2go/p114.Fn4664
func Fn4664(*base.Module, int64, int64, int32) int64
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p63.Fn4669
func Fn4669(*base.Module, int64, int64, int32) int64
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4679 github.com/goccy/linuxwasm2go/p74.Fn4679
func Fn4679(*base.Module, int64) int32
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p114.Fn4683
func Fn4683(*base.Module)
//go:linkname Fn4854 github.com/goccy/linuxwasm2go/p112.Fn4854
func Fn4854(*base.Module, int64)
//go:linkname Fn4907 github.com/goccy/linuxwasm2go/p104.Fn4907
func Fn4907(*base.Module, int64, int64, int64)
//go:linkname Fn4926 github.com/goccy/linuxwasm2go/p89.Fn4926
func Fn4926(*base.Module, int64, int64)
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p107.Fn4997
func Fn4997(*base.Module, int64, int32) int64
//go:linkname Fn5002 github.com/goccy/linuxwasm2go/p72.Fn5002
func Fn5002(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5123 github.com/goccy/linuxwasm2go/p96.Fn5123
func Fn5123(*base.Module, int64, int64)
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p112.Fn5418
func Fn5418(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5427 github.com/goccy/linuxwasm2go/p41.Fn5427
func Fn5427(*base.Module, int64)
//go:linkname Fn5440 github.com/goccy/linuxwasm2go/p76.Fn5440
func Fn5440(*base.Module, int64, int32)
//go:linkname Fn5542 github.com/goccy/linuxwasm2go/p108.Fn5542
func Fn5542(*base.Module, int64)
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p105.Fn5552
func Fn5552(*base.Module, int64)
//go:linkname Fn5583 github.com/goccy/linuxwasm2go/p70.Fn5583
func Fn5583(*base.Module, int64, int32, int64) int32
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p91.Fn5620
func Fn5620(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5718 github.com/goccy/linuxwasm2go/p71.Fn5718
func Fn5718(*base.Module, int64, int64) int32
//go:linkname Fn5737 github.com/goccy/linuxwasm2go/p44.Fn5737
func Fn5737(*base.Module, int64, int64, int64) int32
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5921 github.com/goccy/linuxwasm2go/p40.Fn5921
func Fn5921(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p89.Fn5958
func Fn5958(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn5960 github.com/goccy/linuxwasm2go/p107.Fn5960
func Fn5960(*base.Module, int32, int64) int64
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6035 github.com/goccy/linuxwasm2go/p3.Fn6035
func Fn6035(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6066 github.com/goccy/linuxwasm2go/p88.Fn6066
func Fn6066(*base.Module, int64, int64)
//go:linkname Fn6077 github.com/goccy/linuxwasm2go/p54.Fn6077
func Fn6077(*base.Module, int64, int64) int32
//go:linkname Fn6078 github.com/goccy/linuxwasm2go/p66.Fn6078
func Fn6078(*base.Module, int64, int64) int32
//go:linkname Fn6096 github.com/goccy/linuxwasm2go/p114.Fn6096
func Fn6096(*base.Module, int64)
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6108 github.com/goccy/linuxwasm2go/p69.Fn6108
func Fn6108(*base.Module, int64, int64, int32)
//go:linkname Fn6127 github.com/goccy/linuxwasm2go/p70.Fn6127
func Fn6127(*base.Module, int64, int64)
//go:linkname Fn6144 github.com/goccy/linuxwasm2go/p69.Fn6144
func Fn6144(*base.Module, int64, int32) int32
//go:linkname Fn6165 github.com/goccy/linuxwasm2go/p70.Fn6165
func Fn6165(*base.Module, int64)
//go:linkname Fn6174 github.com/goccy/linuxwasm2go/p58.Fn6174
func Fn6174(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6176 github.com/goccy/linuxwasm2go/p108.Fn6176
func Fn6176(*base.Module, int64)
//go:linkname Fn6254 github.com/goccy/linuxwasm2go/p55.Fn6254
func Fn6254(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6276 github.com/goccy/linuxwasm2go/p73.Fn6276
func Fn6276(*base.Module, int64, int64, int32) int32
//go:linkname Fn6277 github.com/goccy/linuxwasm2go/p108.Fn6277
func Fn6277(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn7274 github.com/goccy/linuxwasm2go/p93.Fn7274
func Fn7274(*base.Module, int64, int64)
//go:linkname Fn7278 github.com/goccy/linuxwasm2go/p113.Fn7278
func Fn7278(*base.Module, int64, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7549 github.com/goccy/linuxwasm2go/p108.Fn7549
func Fn7549(*base.Module, int64) int32
//go:linkname Fn7563 github.com/goccy/linuxwasm2go/p112.Fn7563
func Fn7563(*base.Module, int64, int64, int32) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7766 github.com/goccy/linuxwasm2go/p103.Fn7766
func Fn7766(*base.Module, int32) int64
//go:linkname Fn7767 github.com/goccy/linuxwasm2go/p48.Fn7767
func Fn7767(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7815 github.com/goccy/linuxwasm2go/p73.Fn7815
func Fn7815(*base.Module, int64, int32)
//go:linkname Fn7826 github.com/goccy/linuxwasm2go/p72.Fn7826
func Fn7826(*base.Module, int64)
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p91.Fn8004
func Fn8004(*base.Module, int64) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p75.Fn8005
func Fn8005(*base.Module, int64, int64)
//go:linkname Fn8145 github.com/goccy/linuxwasm2go/p114.Fn8145
func Fn8145(*base.Module, int64)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p60.Fn8299
func Fn8299(*base.Module, int64, int64) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p103.Fn8315
func Fn8315(*base.Module, int64, int64) int32
//go:linkname Fn8316 github.com/goccy/linuxwasm2go/p110.Fn8316
func Fn8316(*base.Module, int64) int32
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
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
//go:linkname Fn8346 github.com/goccy/linuxwasm2go/p103.Fn8346
func Fn8346(*base.Module, int64, int32, int64) int32
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p103.Fn8366
func Fn8366(*base.Module, int64, int64, int64)
//go:linkname Fn8426 github.com/goccy/linuxwasm2go/p19.Fn8426
func Fn8426(*base.Module, int64, int64, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8462 github.com/goccy/linuxwasm2go/p105.Fn8462
func Fn8462(*base.Module, int64, int64, int64) int64
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8485 github.com/goccy/linuxwasm2go/p113.Fn8485
func Fn8485(*base.Module, int64, int32)
//go:linkname Fn8490 github.com/goccy/linuxwasm2go/p88.Fn8490
func Fn8490(*base.Module, int64)
//go:linkname Fn9122 github.com/goccy/linuxwasm2go/p96.Fn9122
func Fn9122(*base.Module, int64, int64, int64) int32
//go:linkname Fn9124 github.com/goccy/linuxwasm2go/p68.Fn9124
func Fn9124(*base.Module, int64) int64
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9279 github.com/goccy/linuxwasm2go/p100.Fn9279
func Fn9279(*base.Module, int64, int64)
//go:linkname Fn9282 github.com/goccy/linuxwasm2go/p99.Fn9282
func Fn9282(*base.Module, int64, int64)
//go:linkname Fn9502 github.com/goccy/linuxwasm2go/p102.Fn9502
func Fn9502(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn9519 github.com/goccy/linuxwasm2go/p33.Fn9519
func Fn9519(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9966 github.com/goccy/linuxwasm2go/p103.Fn9966
func Fn9966(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9968 github.com/goccy/linuxwasm2go/p112.Fn9968
func Fn9968(*base.Module) int64
//go:linkname Fn9970 github.com/goccy/linuxwasm2go/p95.Fn9970
func Fn9970(*base.Module, int64, int64)
//go:linkname Fn9971 github.com/goccy/linuxwasm2go/p114.Fn9971
func Fn9971(*base.Module, int32) int64
//go:linkname Fn9974 github.com/goccy/linuxwasm2go/p94.Fn9974
func Fn9974(*base.Module, int64) int32
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn9996 github.com/goccy/linuxwasm2go/p83.Fn9996
func Fn9996(*base.Module, int64) int64
//go:linkname Fn9998 github.com/goccy/linuxwasm2go/p101.Fn9998
func Fn9998(*base.Module, int64, int64) int32
//go:linkname Fn10316 github.com/goccy/linuxwasm2go/p110.Fn10316
func Fn10316(*base.Module, int64, int32) int32
//go:linkname Fn10317 github.com/goccy/linuxwasm2go/p95.Fn10317
func Fn10317(*base.Module, int64, int64, int32) int32
//go:linkname Fn10319 github.com/goccy/linuxwasm2go/p68.Fn10319
func Fn10319(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10320 github.com/goccy/linuxwasm2go/p113.Fn10320
func Fn10320(*base.Module, int64, int64)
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
//go:linkname Fn10359 github.com/goccy/linuxwasm2go/p54.Fn10359
func Fn10359(*base.Module, int64, int32, int32) int32
//go:linkname Fn10671 github.com/goccy/linuxwasm2go/p92.Fn10671
func Fn10671(*base.Module, int64) int32
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p114.Fn11500
func Fn11500(*base.Module, int64, int64)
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
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11908 github.com/goccy/linuxwasm2go/p114.Fn11908
func Fn11908(*base.Module, int64, int64)
//go:linkname Fn11911 github.com/goccy/linuxwasm2go/p109.Fn11911
func Fn11911(*base.Module, int64, int32, int32, int32)
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p77.Fn11912
func Fn11912(*base.Module, int64)
//go:linkname Fn11951 github.com/goccy/linuxwasm2go/p73.Fn11951
func Fn11951(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12267 github.com/goccy/linuxwasm2go/p113.Fn12267
func Fn12267(*base.Module, int64, int32, int64) int32
//go:linkname Fn12459 github.com/goccy/linuxwasm2go/p89.Fn12459
func Fn12459(*base.Module, int64, int64, int32)
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p110.Fn12590
func Fn12590(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn12591 github.com/goccy/linuxwasm2go/p79.Fn12591
func Fn12591(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12676 github.com/goccy/linuxwasm2go/p96.Fn12676
func Fn12676(*base.Module, int64, int32, int64) int32
//go:linkname Fn12792 github.com/goccy/linuxwasm2go/p92.Fn12792
func Fn12792(*base.Module, int64, int32) int32
//go:linkname Fn12793 github.com/goccy/linuxwasm2go/p94.Fn12793
func Fn12793(*base.Module, int64, int32)
//go:linkname Fn12983 github.com/goccy/linuxwasm2go/p44.Fn12983
func Fn12983(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64, int64) int32
//go:linkname Fn13533 github.com/goccy/linuxwasm2go/p67.Fn13533
func Fn13533(*base.Module, int64)
//go:linkname Fn13610 github.com/goccy/linuxwasm2go/p65.Fn13610
func Fn13610(*base.Module, int64)
//go:linkname Fn13909 github.com/goccy/linuxwasm2go/p83.Fn13909
func Fn13909(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn13948 github.com/goccy/linuxwasm2go/p62.Fn13948
func Fn13948(*base.Module, int64, int64, int32, int64, int32)
//go:linkname Fn13967 github.com/goccy/linuxwasm2go/p69.Fn13967
func Fn13967(*base.Module, int64, int64, int64) int32
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14743 github.com/goccy/linuxwasm2go/p81.Fn14743
func Fn14743(*base.Module, int64, int64, int32)
//go:linkname Fn14757 github.com/goccy/linuxwasm2go/p32.Fn14757
func Fn14757(*base.Module, int64)
//go:linkname Fn14981 github.com/goccy/linuxwasm2go/p72.Fn14981
func Fn14981(*base.Module, int64) int32
//go:linkname Fn15002 github.com/goccy/linuxwasm2go/p107.Fn15002
func Fn15002(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn15201 github.com/goccy/linuxwasm2go/p115.Fn15201
func Fn15201(*base.Module, int64) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15205 github.com/goccy/linuxwasm2go/p94.Fn15205
func Fn15205(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p112.Fn15362
func Fn15362(*base.Module, int64, int64)
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15418 github.com/goccy/linuxwasm2go/p105.Fn15418
func Fn15418(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15574 github.com/goccy/linuxwasm2go/p74.Fn15574
func Fn15574(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15828 github.com/goccy/linuxwasm2go/p105.Fn15828
func Fn15828(*base.Module, int32)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15836 github.com/goccy/linuxwasm2go/p109.Fn15836
func Fn15836(*base.Module, int64, int64) int32
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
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
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15912 github.com/goccy/linuxwasm2go/p91.Fn15912
func Fn15912(*base.Module, int64)
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15919 github.com/goccy/linuxwasm2go/p70.Fn15919
func Fn15919(*base.Module, int64, int64, int32) int64
//go:linkname Fn15924 github.com/goccy/linuxwasm2go/p87.Fn15924
func Fn15924(*base.Module, int64, int32) int32
//go:linkname Fn17058 github.com/goccy/linuxwasm2go/p115.Fn17058
func Fn17058(*base.Module, int64)
//go:linkname Fn17059 github.com/goccy/linuxwasm2go/p114.Fn17059
func Fn17059(*base.Module, int64, int64)
