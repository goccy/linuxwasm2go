//go:build !(linux || darwin) || !arm64 && !amd64

package p33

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
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p87.Fn261
func Fn261(*base.Module, int64, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p112.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p112.Fn266
func Fn266(*base.Module, int64, int64, int32)
//go:linkname Fn267 github.com/goccy/linuxwasm2go/p107.Fn267
func Fn267(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p76.Fn272
func Fn272(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn349 github.com/goccy/linuxwasm2go/p39.Fn349
func Fn349(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn445 github.com/goccy/linuxwasm2go/p106.Fn445
func Fn445(*base.Module, int64, int64)
//go:linkname Fn451 github.com/goccy/linuxwasm2go/p114.Fn451
func Fn451(*base.Module, int64, int32)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p70.Fn477
func Fn477(*base.Module, int64, int32) int32
//go:linkname Fn484 github.com/goccy/linuxwasm2go/p101.Fn484
func Fn484(*base.Module, int64, int64)
//go:linkname Fn488 github.com/goccy/linuxwasm2go/p111.Fn488
func Fn488(*base.Module, int64)
//go:linkname Fn543 github.com/goccy/linuxwasm2go/p52.Fn543
func Fn543(*base.Module, int64, int32, int64)
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p105.Fn765
func Fn765(*base.Module, int64)
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p86.Fn792
func Fn792(*base.Module, int64, int32) int64
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p110.Fn891
func Fn891(*base.Module, int64, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn906 github.com/goccy/linuxwasm2go/p82.Fn906
func Fn906(*base.Module, int64, int32) int64
//go:linkname Fn920 github.com/goccy/linuxwasm2go/p97.Fn920
func Fn920(*base.Module, int64, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1122 github.com/goccy/linuxwasm2go/p88.Fn1122
func Fn1122(*base.Module, int64, int64)
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p114.Fn1228
func Fn1228(*base.Module, int64) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p112.Fn1229
func Fn1229(*base.Module, int64, int64)
//go:linkname Fn1235 github.com/goccy/linuxwasm2go/p111.Fn1235
func Fn1235(*base.Module, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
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
//go:linkname Fn1325 github.com/goccy/linuxwasm2go/p112.Fn1325
func Fn1325(*base.Module, int64)
//go:linkname Fn1334 github.com/goccy/linuxwasm2go/p108.Fn1334
func Fn1334(*base.Module, int64, int64) int32
//go:linkname Fn1335 github.com/goccy/linuxwasm2go/p105.Fn1335
func Fn1335(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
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
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p112.Fn1500
func Fn1500(*base.Module, int32) int32
//go:linkname Fn1506 github.com/goccy/linuxwasm2go/p82.Fn1506
func Fn1506(*base.Module, int64, int64) int32
//go:linkname Fn1525 github.com/goccy/linuxwasm2go/p81.Fn1525
func Fn1525(*base.Module, int64, int32)
//go:linkname Fn1559 github.com/goccy/linuxwasm2go/p114.Fn1559
func Fn1559(*base.Module, int64)
//go:linkname Fn1560 github.com/goccy/linuxwasm2go/p90.Fn1560
func Fn1560(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p101.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1670 github.com/goccy/linuxwasm2go/p93.Fn1670
func Fn1670(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn1682 github.com/goccy/linuxwasm2go/p114.Fn1682
func Fn1682(*base.Module, int64) int64
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1709 github.com/goccy/linuxwasm2go/p113.Fn1709
func Fn1709(*base.Module, int64, int64) int32
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1776 github.com/goccy/linuxwasm2go/p106.Fn1776
func Fn1776(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1789 github.com/goccy/linuxwasm2go/p94.Fn1789
func Fn1789(*base.Module, int64)
//go:linkname Fn1806 github.com/goccy/linuxwasm2go/p104.Fn1806
func Fn1806(*base.Module, int64)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2465 github.com/goccy/linuxwasm2go/p109.Fn2465
func Fn2465(*base.Module, int64) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2485 github.com/goccy/linuxwasm2go/p114.Fn2485
func Fn2485(*base.Module, int64)
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p64.Fn2555
func Fn2555(*base.Module, int64, int32)
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p81.Fn2557
func Fn2557(*base.Module, int64)
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p115.Fn2558
func Fn2558(*base.Module, int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p72.Fn2601
func Fn2601(*base.Module, int64)
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p105.Fn2605
func Fn2605(*base.Module, int32)
//go:linkname Fn2610 github.com/goccy/linuxwasm2go/p114.Fn2610
func Fn2610(*base.Module)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2655 github.com/goccy/linuxwasm2go/p58.Fn2655
func Fn2655(*base.Module, int64)
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p98.Fn2681
func Fn2681(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn2779 github.com/goccy/linuxwasm2go/p105.Fn2779
func Fn2779(*base.Module, int64, int32, int64)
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
//go:linkname Fn2944 github.com/goccy/linuxwasm2go/p110.Fn2944
func Fn2944(*base.Module, int64, int64)
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p37.Fn2948
func Fn2948(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p52.Fn2969
func Fn2969(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p110.Fn2989
func Fn2989(*base.Module, int64, int64, int64, int32)
//go:linkname Fn2994 github.com/goccy/linuxwasm2go/p104.Fn2994
func Fn2994(*base.Module, int64)
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p113.Fn3007
func Fn3007(*base.Module)
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3010 github.com/goccy/linuxwasm2go/p109.Fn3010
func Fn3010(*base.Module, int64)
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p113.Fn3024
func Fn3024(*base.Module, int64, int32, int64) int32
//go:linkname Fn3026 github.com/goccy/linuxwasm2go/p104.Fn3026
func Fn3026(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p112.Fn3029
func Fn3029(*base.Module, int64, int64, int64) int64
//go:linkname Fn3040 github.com/goccy/linuxwasm2go/p98.Fn3040
func Fn3040(*base.Module, int64, int64, int64) int32
//go:linkname Fn3060 github.com/goccy/linuxwasm2go/p78.Fn3060
func Fn3060(*base.Module, int64) int64
//go:linkname Fn3061 github.com/goccy/linuxwasm2go/p31.Fn3061
func Fn3061(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p99.Fn3077
func Fn3077(*base.Module, int64, int64, int64) int64
//go:linkname Fn3078 github.com/goccy/linuxwasm2go/p65.Fn3078
func Fn3078(*base.Module, int64) int32
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3111 github.com/goccy/linuxwasm2go/p87.Fn3111
func Fn3111(*base.Module, int64) int32
//go:linkname Fn3112 github.com/goccy/linuxwasm2go/p84.Fn3112
func Fn3112(*base.Module, int64, int32) int32
//go:linkname Fn3113 github.com/goccy/linuxwasm2go/p80.Fn3113
func Fn3113(*base.Module, int64) int32
//go:linkname Fn3115 github.com/goccy/linuxwasm2go/p72.Fn3115
func Fn3115(*base.Module, int64, int64, int64, int64, int64, int32) int32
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
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p104.Fn3383
func Fn3383(*base.Module, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3539 github.com/goccy/linuxwasm2go/p106.Fn3539
func Fn3539(*base.Module, int64, int64, int32) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p60.Fn3616
func Fn3616(*base.Module, int64, int64)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3757 github.com/goccy/linuxwasm2go/p38.Fn3757
func Fn3757(*base.Module, int64, int64, int64) int64
//go:linkname Fn3789 github.com/goccy/linuxwasm2go/p108.Fn3789
func Fn3789(*base.Module, int64, int64, int64) int32
//go:linkname Fn3888 github.com/goccy/linuxwasm2go/p114.Fn3888
func Fn3888(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4104 github.com/goccy/linuxwasm2go/p111.Fn4104
func Fn4104(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4111 github.com/goccy/linuxwasm2go/p101.Fn4111
func Fn4111(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4128 github.com/goccy/linuxwasm2go/p115.Fn4128
func Fn4128(*base.Module, int64) int32
//go:linkname Fn4140 github.com/goccy/linuxwasm2go/p110.Fn4140
func Fn4140(*base.Module, int64, int32, int32)
//go:linkname Fn4155 github.com/goccy/linuxwasm2go/p109.Fn4155
func Fn4155(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4187 github.com/goccy/linuxwasm2go/p108.Fn4187
func Fn4187(*base.Module, int32) int64
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4275 github.com/goccy/linuxwasm2go/p112.Fn4275
func Fn4275(*base.Module, int64, int64, int64) int32
//go:linkname Fn4287 github.com/goccy/linuxwasm2go/p43.Fn4287
func Fn4287(*base.Module, int64, int64) int32
//go:linkname Fn4313 github.com/goccy/linuxwasm2go/p79.Fn4313
func Fn4313(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4532 github.com/goccy/linuxwasm2go/p114.Fn4532
func Fn4532(*base.Module, int64) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4673 github.com/goccy/linuxwasm2go/p113.Fn4673
func Fn4673(*base.Module, int64)
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn5070 github.com/goccy/linuxwasm2go/p80.Fn5070
func Fn5070(*base.Module, int64, int64, int64, int32)
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5251 github.com/goccy/linuxwasm2go/p110.Fn5251
func Fn5251(*base.Module, int64, int64) int64
//go:linkname Fn5253 github.com/goccy/linuxwasm2go/p105.Fn5253
func Fn5253(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn5256 github.com/goccy/linuxwasm2go/p104.Fn5256
func Fn5256(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p94.Fn5594
func Fn5594(*base.Module, int64, int64, int32) int32
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p91.Fn5620
func Fn5620(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5629 github.com/goccy/linuxwasm2go/p67.Fn5629
func Fn5629(*base.Module, int64, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn5658 github.com/goccy/linuxwasm2go/p73.Fn5658
func Fn5658(*base.Module, int64, int32) int32
//go:linkname Fn5662 github.com/goccy/linuxwasm2go/p101.Fn5662
func Fn5662(*base.Module, int64, int64, int32, int32, int64)
//go:linkname Fn5666 github.com/goccy/linuxwasm2go/p39.Fn5666
func Fn5666(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn5667 github.com/goccy/linuxwasm2go/p42.Fn5667
func Fn5667(*base.Module, int64, int64, int64) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5737 github.com/goccy/linuxwasm2go/p44.Fn5737
func Fn5737(*base.Module, int64, int64, int64) int32
//go:linkname Fn5741 github.com/goccy/linuxwasm2go/p3.Fn5741
func Fn5741(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5857 github.com/goccy/linuxwasm2go/p35.Fn5857
func Fn5857(*base.Module, int64) int32
//go:linkname Fn5885 github.com/goccy/linuxwasm2go/p48.Fn5885
func Fn5885(*base.Module, int64) int32
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p89.Fn5958
func Fn5958(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6066 github.com/goccy/linuxwasm2go/p88.Fn6066
func Fn6066(*base.Module, int64, int64)
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6104 github.com/goccy/linuxwasm2go/p106.Fn6104
func Fn6104(*base.Module, int64)
//go:linkname Fn6124 github.com/goccy/linuxwasm2go/p50.Fn6124
func Fn6124(*base.Module, int64) int32
//go:linkname Fn6141 github.com/goccy/linuxwasm2go/p69.Fn6141
func Fn6141(*base.Module, int64, int32)
//go:linkname Fn6144 github.com/goccy/linuxwasm2go/p69.Fn6144
func Fn6144(*base.Module, int64, int32) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p101.Fn6147
func Fn6147(*base.Module, int64, int64, int64) int32
//go:linkname Fn6148 github.com/goccy/linuxwasm2go/p104.Fn6148
func Fn6148(*base.Module, int64, int32, int64) int32
//go:linkname Fn6160 github.com/goccy/linuxwasm2go/p52.Fn6160
func Fn6160(*base.Module, int64, int32) int32
//go:linkname Fn6392 github.com/goccy/linuxwasm2go/p75.Fn6392
func Fn6392(*base.Module, int64, int32) int32
//go:linkname Fn6410 github.com/goccy/linuxwasm2go/p44.Fn6410
func Fn6410(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6422 github.com/goccy/linuxwasm2go/p103.Fn6422
func Fn6422(*base.Module, int64) int32
//go:linkname Fn6424 github.com/goccy/linuxwasm2go/p57.Fn6424
func Fn6424(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn6428 github.com/goccy/linuxwasm2go/p99.Fn6428
func Fn6428(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn6430 github.com/goccy/linuxwasm2go/p76.Fn6430
func Fn6430(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p80.Fn6453
func Fn6453(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6456 github.com/goccy/linuxwasm2go/p113.Fn6456
func Fn6456(*base.Module, int64, int64) int32
//go:linkname Fn6457 github.com/goccy/linuxwasm2go/p63.Fn6457
func Fn6457(*base.Module, int64, int64) int32
//go:linkname Fn6465 github.com/goccy/linuxwasm2go/p69.Fn6465
func Fn6465(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6473 github.com/goccy/linuxwasm2go/p105.Fn6473
func Fn6473(*base.Module, int64, int32, int32) int32
//go:linkname Fn6474 github.com/goccy/linuxwasm2go/p114.Fn6474
func Fn6474(*base.Module, int64, int32, int32, int32)
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p114.Fn6475
func Fn6475(*base.Module, int64, int64)
//go:linkname Fn7081 github.com/goccy/linuxwasm2go/p88.Fn7081
func Fn7081(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7086 github.com/goccy/linuxwasm2go/p89.Fn7086
func Fn7086(*base.Module, int64, int64, int64) int32
//go:linkname Fn7087 github.com/goccy/linuxwasm2go/p83.Fn7087
func Fn7087(*base.Module, int64, int64, int64, int32)
//go:linkname Fn7109 github.com/goccy/linuxwasm2go/p64.Fn7109
func Fn7109(*base.Module, int64, int64, int32)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7524 github.com/goccy/linuxwasm2go/p87.Fn7524
func Fn7524(*base.Module, int64, int64) int32
//go:linkname Fn7529 github.com/goccy/linuxwasm2go/p112.Fn7529
func Fn7529(*base.Module, int64) int32
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7815 github.com/goccy/linuxwasm2go/p73.Fn7815
func Fn7815(*base.Module, int64, int32)
//go:linkname Fn7816 github.com/goccy/linuxwasm2go/p69.Fn7816
func Fn7816(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7818 github.com/goccy/linuxwasm2go/p76.Fn7818
func Fn7818(*base.Module, int64, int64) int64
//go:linkname Fn7819 github.com/goccy/linuxwasm2go/p75.Fn7819
func Fn7819(*base.Module, int64, int32, int32)
//go:linkname Fn7825 github.com/goccy/linuxwasm2go/p75.Fn7825
func Fn7825(*base.Module, int64)
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7956 github.com/goccy/linuxwasm2go/p113.Fn7956
func Fn7956(*base.Module, int64) int32
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8236 github.com/goccy/linuxwasm2go/p52.Fn8236
func Fn8236(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p40.Fn8251
func Fn8251(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8269 github.com/goccy/linuxwasm2go/p71.Fn8269
func Fn8269(*base.Module, int64, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8320 github.com/goccy/linuxwasm2go/p99.Fn8320
func Fn8320(*base.Module, int64, int64) int32
//go:linkname Fn8353 github.com/goccy/linuxwasm2go/p79.Fn8353
func Fn8353(*base.Module, int64, int64, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8613 github.com/goccy/linuxwasm2go/p96.Fn8613
func Fn8613(*base.Module, int64, int32) int32
//go:linkname Fn8670 github.com/goccy/linuxwasm2go/p114.Fn8670
func Fn8670(*base.Module, int64) int32
//go:linkname Fn8681 github.com/goccy/linuxwasm2go/p66.Fn8681
func Fn8681(*base.Module, int64, int64, int32) int32
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p113.Fn8723
func Fn8723(*base.Module, int64) int32
//go:linkname Fn8725 github.com/goccy/linuxwasm2go/p112.Fn8725
func Fn8725(*base.Module, int64)
//go:linkname Fn8729 github.com/goccy/linuxwasm2go/p93.Fn8729
func Fn8729(*base.Module, int64, int32, int32)
//go:linkname Fn8731 github.com/goccy/linuxwasm2go/p99.Fn8731
func Fn8731(*base.Module, int64, int32) int32
//go:linkname Fn9124 github.com/goccy/linuxwasm2go/p68.Fn9124
func Fn9124(*base.Module, int64) int64
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9138 github.com/goccy/linuxwasm2go/p113.Fn9138
func Fn9138(*base.Module, int64, int32)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9345 github.com/goccy/linuxwasm2go/p113.Fn9345
func Fn9345(*base.Module, int64, int64, int64) int32
//go:linkname Fn9346 github.com/goccy/linuxwasm2go/p113.Fn9346
func Fn9346(*base.Module, int64, int64)
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p71.Fn9353
func Fn9353(*base.Module, int64)
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10012 github.com/goccy/linuxwasm2go/p109.Fn10012
func Fn10012(*base.Module, int64)
//go:linkname Fn10013 github.com/goccy/linuxwasm2go/p75.Fn10013
func Fn10013(*base.Module, int64, int32) int32
//go:linkname Fn10164 github.com/goccy/linuxwasm2go/p77.Fn10164
func Fn10164(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn10167 github.com/goccy/linuxwasm2go/p73.Fn10167
func Fn10167(*base.Module, int64, int64, int32)
//go:linkname Fn10177 github.com/goccy/linuxwasm2go/p63.Fn10177
func Fn10177(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn10195 github.com/goccy/linuxwasm2go/p64.Fn10195
func Fn10195(*base.Module, int64)
//go:linkname Fn10225 github.com/goccy/linuxwasm2go/p76.Fn10225
func Fn10225(*base.Module, int64) int32
//go:linkname Fn10333 github.com/goccy/linuxwasm2go/p110.Fn10333
func Fn10333(*base.Module, int32, int32) int64
//go:linkname Fn10334 github.com/goccy/linuxwasm2go/p112.Fn10334
func Fn10334(*base.Module, int64)
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p105.Fn10337
func Fn10337(*base.Module, int64)
//go:linkname Fn10657 github.com/goccy/linuxwasm2go/p81.Fn10657
func Fn10657(*base.Module, int64, int32, int32, int32)
//go:linkname Fn11381 github.com/goccy/linuxwasm2go/p108.Fn11381
func Fn11381(*base.Module, int64)
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p83.Fn11389
func Fn11389(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11422 github.com/goccy/linuxwasm2go/p112.Fn11422
func Fn11422(*base.Module, int64, int64, int32) int32
//go:linkname Fn11423 github.com/goccy/linuxwasm2go/p111.Fn11423
func Fn11423(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn11424 github.com/goccy/linuxwasm2go/p114.Fn11424
func Fn11424(*base.Module, int64, int32)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11701 github.com/goccy/linuxwasm2go/p98.Fn11701
func Fn11701(*base.Module, int64)
//go:linkname Fn11702 github.com/goccy/linuxwasm2go/p97.Fn11702
func Fn11702(*base.Module, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12624 github.com/goccy/linuxwasm2go/p52.Fn12624
func Fn12624(*base.Module, int64) int32
//go:linkname Fn12625 github.com/goccy/linuxwasm2go/p59.Fn12625
func Fn12625(*base.Module, int32, int64, int64, int32)
//go:linkname Fn12660 github.com/goccy/linuxwasm2go/p94.Fn12660
func Fn12660(*base.Module, int64, int64) int32
//go:linkname Fn13896 github.com/goccy/linuxwasm2go/p71.Fn13896
func Fn13896(*base.Module, int64, int32)
//go:linkname Fn15012 github.com/goccy/linuxwasm2go/p82.Fn15012
func Fn15012(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15566 github.com/goccy/linuxwasm2go/p94.Fn15566
func Fn15566(*base.Module, int64)
//go:linkname Fn15568 github.com/goccy/linuxwasm2go/p105.Fn15568
func Fn15568(*base.Module, int64) int64
//go:linkname Fn15577 github.com/goccy/linuxwasm2go/p105.Fn15577
func Fn15577(*base.Module, int64) int64
//go:linkname Fn15578 github.com/goccy/linuxwasm2go/p106.Fn15578
func Fn15578(*base.Module, int64, int64) int64
//go:linkname Fn15585 github.com/goccy/linuxwasm2go/p110.Fn15585
func Fn15585(*base.Module, int64)
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p86.Fn15782
func Fn15782(*base.Module, int64) int64
//go:linkname Fn15801 github.com/goccy/linuxwasm2go/p44.Fn15801
func Fn15801(*base.Module, int64, int64, int32) int64
//go:linkname Fn15802 github.com/goccy/linuxwasm2go/p89.Fn15802
func Fn15802(*base.Module, int64, int64) int64
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p112.Fn15803
func Fn15803(*base.Module, int64, int64) int64
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p89.Fn15804
func Fn15804(*base.Module, int64, int64, int64) int32
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15827 github.com/goccy/linuxwasm2go/p114.Fn15827
func Fn15827(*base.Module, int64) int32
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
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
//go:linkname Fn16998 github.com/goccy/linuxwasm2go/p14.Fn16998
func Fn16998(*base.Module, int64, int32, int32, int64, int64, int64, int64, int64, int64, int32, int64, int32, int64)
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
