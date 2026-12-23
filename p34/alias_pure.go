//go:build !(linux || darwin) || !arm64 && !amd64

package p34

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
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p82.Fn167
func Fn167(*base.Module, int64, int64)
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
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p114.Fn422
func Fn422(*base.Module, int64, int32) int32
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn484 github.com/goccy/linuxwasm2go/p101.Fn484
func Fn484(*base.Module, int64, int64)
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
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
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn602 github.com/goccy/linuxwasm2go/p75.Fn602
func Fn602(*base.Module, int64, int64, int64) int64
//go:linkname Fn603 github.com/goccy/linuxwasm2go/p79.Fn603
func Fn603(*base.Module, int64)
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn617 github.com/goccy/linuxwasm2go/p90.Fn617
func Fn617(*base.Module, int64, int32)
//go:linkname Fn618 github.com/goccy/linuxwasm2go/p98.Fn618
func Fn618(*base.Module, int64, int32) int32
//go:linkname Fn622 github.com/goccy/linuxwasm2go/p102.Fn622
func Fn622(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p113.Fn757
func Fn757(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn759 github.com/goccy/linuxwasm2go/p106.Fn759
func Fn759(*base.Module, int64, int64)
//go:linkname Fn776 github.com/goccy/linuxwasm2go/p101.Fn776
func Fn776(*base.Module, int64, int64)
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
//go:linkname Fn912 github.com/goccy/linuxwasm2go/p83.Fn912
func Fn912(*base.Module, int64, int32)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1122 github.com/goccy/linuxwasm2go/p88.Fn1122
func Fn1122(*base.Module, int64, int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p73.Fn1131
func Fn1131(*base.Module, int64, int32)
//go:linkname Fn1133 github.com/goccy/linuxwasm2go/p38.Fn1133
func Fn1133(*base.Module, int64, int32)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p61.Fn1136
func Fn1136(*base.Module, int64)
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p91.Fn1139
func Fn1139(*base.Module, int64, int64)
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p92.Fn1143
func Fn1143(*base.Module, int64, int64)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p81.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1159 github.com/goccy/linuxwasm2go/p93.Fn1159
func Fn1159(*base.Module, int64) int64
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p110.Fn1234
func Fn1234(*base.Module, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1276 github.com/goccy/linuxwasm2go/p90.Fn1276
func Fn1276(*base.Module, int64, int32, int32)
//go:linkname Fn1282 github.com/goccy/linuxwasm2go/p112.Fn1282
func Fn1282(*base.Module, int64) int64
//go:linkname Fn1283 github.com/goccy/linuxwasm2go/p112.Fn1283
func Fn1283(*base.Module, int64, int64)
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
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p114.Fn1356
func Fn1356(*base.Module, int64, int32, int32) int32
//go:linkname Fn1362 github.com/goccy/linuxwasm2go/p111.Fn1362
func Fn1362(*base.Module, int64)
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p113.Fn1363
func Fn1363(*base.Module, int64) int32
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
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1499 github.com/goccy/linuxwasm2go/p93.Fn1499
func Fn1499(*base.Module, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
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
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1776 github.com/goccy/linuxwasm2go/p106.Fn1776
func Fn1776(*base.Module, int64, int64, int32, int32) int32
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
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2476 github.com/goccy/linuxwasm2go/p52.Fn2476
func Fn2476(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2494 github.com/goccy/linuxwasm2go/p106.Fn2494
func Fn2494(*base.Module, int64, int64, int64) int32
//go:linkname Fn2571 github.com/goccy/linuxwasm2go/p108.Fn2571
func Fn2571(*base.Module, int64)
//go:linkname Fn2589 github.com/goccy/linuxwasm2go/p69.Fn2589
func Fn2589(*base.Module, int64)
//go:linkname Fn2591 github.com/goccy/linuxwasm2go/p51.Fn2591
func Fn2591(*base.Module, int64, int64)
//go:linkname Fn2592 github.com/goccy/linuxwasm2go/p63.Fn2592
func Fn2592(*base.Module, int64, int64, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2634 github.com/goccy/linuxwasm2go/p69.Fn2634
func Fn2634(*base.Module, int64) int64
//go:linkname Fn2644 github.com/goccy/linuxwasm2go/p19.Fn2644
func Fn2644(*base.Module, int64, int64)
//go:linkname Fn2645 github.com/goccy/linuxwasm2go/p67.Fn2645
func Fn2645(*base.Module, int64, int64, int64, int32)
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2775 github.com/goccy/linuxwasm2go/p101.Fn2775
func Fn2775(*base.Module, int64, int64)
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2892 github.com/goccy/linuxwasm2go/p84.Fn2892
func Fn2892(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn2898 github.com/goccy/linuxwasm2go/p97.Fn2898
func Fn2898(*base.Module, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn2939 github.com/goccy/linuxwasm2go/p51.Fn2939
func Fn2939(*base.Module, int64, int64)
//go:linkname Fn3134 github.com/goccy/linuxwasm2go/p115.Fn3134
func Fn3134(*base.Module, int64) int64
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p97.Fn3171
func Fn3171(*base.Module, int64, int32, int64, int32, int32, int64) int32
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p113.Fn3185
func Fn3185(*base.Module, int32, int32, int64) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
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
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3468 github.com/goccy/linuxwasm2go/p99.Fn3468
func Fn3468(*base.Module, int64, int64)
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3492 github.com/goccy/linuxwasm2go/p71.Fn3492
func Fn3492(*base.Module, int64, int64, int64) int64
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4212 github.com/goccy/linuxwasm2go/p99.Fn4212
func Fn4212(*base.Module, int64) int32
//go:linkname Fn4324 github.com/goccy/linuxwasm2go/p98.Fn4324
func Fn4324(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4733 github.com/goccy/linuxwasm2go/p94.Fn4733
func Fn4733(*base.Module, int64, int64, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn4815 github.com/goccy/linuxwasm2go/p80.Fn4815
func Fn4815(*base.Module, int64, int64, int32) int32
//go:linkname Fn5471 github.com/goccy/linuxwasm2go/p108.Fn5471
func Fn5471(*base.Module, int64, int64) int32
//go:linkname Fn6281 github.com/goccy/linuxwasm2go/p92.Fn6281
func Fn6281(*base.Module, int64, int64, int64)
//go:linkname Fn6299 github.com/goccy/linuxwasm2go/p47.Fn6299
func Fn6299(*base.Module, int64, int64, int64) int32
//go:linkname Fn6643 github.com/goccy/linuxwasm2go/p66.Fn6643
func Fn6643(*base.Module, int64) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7540 github.com/goccy/linuxwasm2go/p111.Fn7540
func Fn7540(*base.Module, int64, int64, int64) int32
//go:linkname Fn7805 github.com/goccy/linuxwasm2go/p106.Fn7805
func Fn7805(*base.Module, int64, int64) int64
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7809 github.com/goccy/linuxwasm2go/p95.Fn7809
func Fn7809(*base.Module, int64)
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p109.Fn7821
func Fn7821(*base.Module, int64) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7878 github.com/goccy/linuxwasm2go/p110.Fn7878
func Fn7878(*base.Module, int64)
//go:linkname Fn7879 github.com/goccy/linuxwasm2go/p114.Fn7879
func Fn7879(*base.Module, int64)
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p24.Fn8215
func Fn8215(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8353 github.com/goccy/linuxwasm2go/p79.Fn8353
func Fn8353(*base.Module, int64, int64, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8470 github.com/goccy/linuxwasm2go/p98.Fn8470
func Fn8470(*base.Module, int64, int32) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8920 github.com/goccy/linuxwasm2go/p82.Fn8920
func Fn8920(*base.Module) int32
//go:linkname Fn8923 github.com/goccy/linuxwasm2go/p112.Fn8923
func Fn8923(*base.Module, int32) int32
//go:linkname Fn9192 github.com/goccy/linuxwasm2go/p67.Fn9192
func Fn9192(*base.Module, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn11120 github.com/goccy/linuxwasm2go/p89.Fn11120
func Fn11120(*base.Module, int64, int64) int32
//go:linkname Fn11140 github.com/goccy/linuxwasm2go/p107.Fn11140
func Fn11140(*base.Module, int64, int32)
//go:linkname Fn11196 github.com/goccy/linuxwasm2go/p50.Fn11196
func Fn11196(*base.Module, int64, int64) int32
//go:linkname Fn11228 github.com/goccy/linuxwasm2go/p58.Fn11228
func Fn11228(*base.Module, int64, int64) int32
//go:linkname Fn11286 github.com/goccy/linuxwasm2go/p95.Fn11286
func Fn11286(*base.Module, int64, int32) int32
//go:linkname Fn11307 github.com/goccy/linuxwasm2go/p108.Fn11307
func Fn11307(*base.Module, int64)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11475 github.com/goccy/linuxwasm2go/p81.Fn11475
func Fn11475(*base.Module, int64, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11703 github.com/goccy/linuxwasm2go/p114.Fn11703
func Fn11703(*base.Module)
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p102.Fn11784
func Fn11784(*base.Module, int64)
//go:linkname Fn11787 github.com/goccy/linuxwasm2go/p73.Fn11787
func Fn11787(*base.Module, int32, int64, int64, int32, int32)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn12528 github.com/goccy/linuxwasm2go/p51.Fn12528
func Fn12528(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13422 github.com/goccy/linuxwasm2go/p84.Fn13422
func Fn13422(*base.Module, int64, int64, int64)
//go:linkname Fn13568 github.com/goccy/linuxwasm2go/p82.Fn13568
func Fn13568(*base.Module, int64, int64, int64) int64
//go:linkname Fn14006 github.com/goccy/linuxwasm2go/p111.Fn14006
func Fn14006(*base.Module) int32
//go:linkname Fn14109 github.com/goccy/linuxwasm2go/p87.Fn14109
func Fn14109(*base.Module, int64, int64, int64)
//go:linkname Fn14122 github.com/goccy/linuxwasm2go/p110.Fn14122
func Fn14122(*base.Module, int64)
//go:linkname Fn14751 github.com/goccy/linuxwasm2go/p71.Fn14751
func Fn14751(*base.Module, int64, int32) int32
//go:linkname Fn14757 github.com/goccy/linuxwasm2go/p32.Fn14757
func Fn14757(*base.Module, int64)
//go:linkname Fn14760 github.com/goccy/linuxwasm2go/p45.Fn14760
func Fn14760(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15418 github.com/goccy/linuxwasm2go/p105.Fn15418
func Fn15418(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15813 github.com/goccy/linuxwasm2go/p62.Fn15813
func Fn15813(*base.Module, int64, int32)
//go:linkname Fn15816 github.com/goccy/linuxwasm2go/p74.Fn15816
func Fn15816(*base.Module, int64, int32, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15836 github.com/goccy/linuxwasm2go/p109.Fn15836
func Fn15836(*base.Module, int64, int64) int32
//go:linkname Fn15852 github.com/goccy/linuxwasm2go/p79.Fn15852
func Fn15852(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15878 github.com/goccy/linuxwasm2go/p109.Fn15878
func Fn15878(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn15880 github.com/goccy/linuxwasm2go/p90.Fn15880
func Fn15880(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15896 github.com/goccy/linuxwasm2go/p112.Fn15896
func Fn15896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
//go:linkname Fn15935 github.com/goccy/linuxwasm2go/p109.Fn15935
func Fn15935(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn17093 github.com/goccy/linuxwasm2go/p65.Fn17093
func Fn17093(*base.Module, int64, int64, int64)
//go:linkname Fn17103 github.com/goccy/linuxwasm2go/p63.Fn17103
func Fn17103(*base.Module, int64, int64, int64)
//go:linkname Fn17137 github.com/goccy/linuxwasm2go/p66.Fn17137
func Fn17137(*base.Module, int64, int64)
//go:linkname Fn17154 github.com/goccy/linuxwasm2go/p77.Fn17154
func Fn17154(*base.Module, int64, int32, int32)
