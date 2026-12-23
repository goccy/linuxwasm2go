//go:build !(linux || darwin) || !arm64 && !amd64

package p27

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
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn429 github.com/goccy/linuxwasm2go/p102.Fn429
func Fn429(*base.Module, int64, int64, int32) int32
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn882 github.com/goccy/linuxwasm2go/p108.Fn882
func Fn882(*base.Module, int32) int32
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p110.Fn891
func Fn891(*base.Module, int64, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn944 github.com/goccy/linuxwasm2go/p67.Fn944
func Fn944(*base.Module, int64, int64)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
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
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1369 github.com/goccy/linuxwasm2go/p114.Fn1369
func Fn1369(*base.Module, int64)
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p66.Fn1383
func Fn1383(*base.Module, int64, int64, int64) int32
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p65.Fn1388
func Fn1388(*base.Module, int64, int64)
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p79.Fn1389
func Fn1389(*base.Module, int64, int64, int64) int32
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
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
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1722 github.com/goccy/linuxwasm2go/p114.Fn1722
func Fn1722(*base.Module, int64, int64)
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
//go:linkname Fn2027 github.com/goccy/linuxwasm2go/p86.Fn2027
func Fn2027(*base.Module, int64, int64) int32
//go:linkname Fn2029 github.com/goccy/linuxwasm2go/p84.Fn2029
func Fn2029(*base.Module, int64, int64, int64) int64
//go:linkname Fn2031 github.com/goccy/linuxwasm2go/p60.Fn2031
func Fn2031(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn2040 github.com/goccy/linuxwasm2go/p100.Fn2040
func Fn2040(*base.Module, int64) int32
//go:linkname Fn2057 github.com/goccy/linuxwasm2go/p98.Fn2057
func Fn2057(*base.Module, int64)
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p68.Fn2061
func Fn2061(*base.Module, int64, int64, int64) int32
//go:linkname Fn2062 github.com/goccy/linuxwasm2go/p53.Fn2062
func Fn2062(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn2063 github.com/goccy/linuxwasm2go/p30.Fn2063
func Fn2063(*base.Module, int64, int32, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn2066 github.com/goccy/linuxwasm2go/p82.Fn2066
func Fn2066(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn2067 github.com/goccy/linuxwasm2go/p76.Fn2067
func Fn2067(*base.Module, int64, int32, int32, int64, int64, int64) int32
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p108.Fn2481
func Fn2481(*base.Module, int64, int32)
//go:linkname Fn2485 github.com/goccy/linuxwasm2go/p114.Fn2485
func Fn2485(*base.Module, int64)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2490 github.com/goccy/linuxwasm2go/p114.Fn2490
func Fn2490(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn2508 github.com/goccy/linuxwasm2go/p79.Fn2508
func Fn2508(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p105.Fn2605
func Fn2605(*base.Module, int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p112.Fn2741
func Fn2741(*base.Module, int64, int32) int64
//go:linkname Fn2769 github.com/goccy/linuxwasm2go/p114.Fn2769
func Fn2769(*base.Module, int64) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2784 github.com/goccy/linuxwasm2go/p82.Fn2784
func Fn2784(*base.Module, int64, int32) int32
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2892 github.com/goccy/linuxwasm2go/p84.Fn2892
func Fn2892(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn2894 github.com/goccy/linuxwasm2go/p28.Fn2894
func Fn2894(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2946 github.com/goccy/linuxwasm2go/p82.Fn2946
func Fn2946(*base.Module, int64, int64) int32
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p110.Fn2989
func Fn2989(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p113.Fn3007
func Fn3007(*base.Module)
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3163 github.com/goccy/linuxwasm2go/p107.Fn3163
func Fn3163(*base.Module, int32, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p97.Fn3171
func Fn3171(*base.Module, int64, int32, int64, int32, int32, int64) int32
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p87.Fn3382
func Fn3382(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p50.Fn3399
func Fn3399(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3400 github.com/goccy/linuxwasm2go/p82.Fn3400
func Fn3400(*base.Module, int64, int64) int64
//go:linkname Fn3408 github.com/goccy/linuxwasm2go/p77.Fn3408
func Fn3408(*base.Module, int64, int64, int64) int32
//go:linkname Fn3410 github.com/goccy/linuxwasm2go/p101.Fn3410
func Fn3410(*base.Module, int64, int64)
//go:linkname Fn3424 github.com/goccy/linuxwasm2go/p86.Fn3424
func Fn3424(*base.Module, int64, int64)
//go:linkname Fn3454 github.com/goccy/linuxwasm2go/p91.Fn3454
func Fn3454(*base.Module, int64)
//go:linkname Fn3465 github.com/goccy/linuxwasm2go/p44.Fn3465
func Fn3465(*base.Module, int64, int64, int64, int64, int32, int32, int64) int32
//go:linkname Fn3469 github.com/goccy/linuxwasm2go/p75.Fn3469
func Fn3469(*base.Module, int64, int64, int64) int32
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p101.Fn3531
func Fn3531(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3668 github.com/goccy/linuxwasm2go/p50.Fn3668
func Fn3668(*base.Module, int64, int64) int32
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3825 github.com/goccy/linuxwasm2go/p6.Fn3825
func Fn3825(*base.Module, int64) int32
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p80.Fn3897
func Fn3897(*base.Module, int64, int32, int64) int32
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p56.Fn3898
func Fn3898(*base.Module, int64, int32) int64
//go:linkname Fn3900 github.com/goccy/linuxwasm2go/p51.Fn3900
func Fn3900(*base.Module, int64, int64) int32
//go:linkname Fn3901 github.com/goccy/linuxwasm2go/p80.Fn3901
func Fn3901(*base.Module, int64) int64
//go:linkname Fn3904 github.com/goccy/linuxwasm2go/p50.Fn3904
func Fn3904(*base.Module, int64, int32) int64
//go:linkname Fn3905 github.com/goccy/linuxwasm2go/p44.Fn3905
func Fn3905(*base.Module, int64, int32, int64) int64
//go:linkname Fn3906 github.com/goccy/linuxwasm2go/p93.Fn3906
func Fn3906(*base.Module, int64) int32
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p72.Fn3938
func Fn3938(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3943 github.com/goccy/linuxwasm2go/p73.Fn3943
func Fn3943(*base.Module, int64) int32
//go:linkname Fn3977 github.com/goccy/linuxwasm2go/p102.Fn3977
func Fn3977(*base.Module, int64)
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p105.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4022 github.com/goccy/linuxwasm2go/p105.Fn4022
func Fn4022(*base.Module, int64, int64)
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p73.Fn4037
func Fn4037(*base.Module, int64, int64, int64)
//go:linkname Fn4040 github.com/goccy/linuxwasm2go/p98.Fn4040
func Fn4040(*base.Module, int64, int32)
//go:linkname Fn4061 github.com/goccy/linuxwasm2go/p47.Fn4061
func Fn4061(*base.Module, int64, int64) int64
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p91.Fn4064
func Fn4064(*base.Module, int64, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4124 github.com/goccy/linuxwasm2go/p112.Fn4124
func Fn4124(*base.Module, int64, int64) int32
//go:linkname Fn4136 github.com/goccy/linuxwasm2go/p110.Fn4136
func Fn4136(*base.Module, int64, int64) int32
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p52.Fn4151
func Fn4151(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4212 github.com/goccy/linuxwasm2go/p99.Fn4212
func Fn4212(*base.Module, int64) int32
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4224 github.com/goccy/linuxwasm2go/p73.Fn4224
func Fn4224(*base.Module, int64, int64, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4239 github.com/goccy/linuxwasm2go/p90.Fn4239
func Fn4239(*base.Module, int64)
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4248 github.com/goccy/linuxwasm2go/p56.Fn4248
func Fn4248(*base.Module, int64, int64, int32) int64
//go:linkname Fn4257 github.com/goccy/linuxwasm2go/p65.Fn4257
func Fn4257(*base.Module, int64, int64) int32
//go:linkname Fn4268 github.com/goccy/linuxwasm2go/p82.Fn4268
func Fn4268(*base.Module, int64, int64)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4720 github.com/goccy/linuxwasm2go/p81.Fn4720
func Fn4720(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn4721 github.com/goccy/linuxwasm2go/p68.Fn4721
func Fn4721(*base.Module, int64, int64, int64) int32
//go:linkname Fn4722 github.com/goccy/linuxwasm2go/p82.Fn4722
func Fn4722(*base.Module, int64, int64, int32) int64
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4925 github.com/goccy/linuxwasm2go/p43.Fn4925
func Fn4925(*base.Module, int64, int32) int32
//go:linkname Fn5401 github.com/goccy/linuxwasm2go/p88.Fn5401
func Fn5401(*base.Module, int64, int64) int32
//go:linkname Fn5402 github.com/goccy/linuxwasm2go/p113.Fn5402
func Fn5402(*base.Module, int64, int64) int32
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
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn5496 github.com/goccy/linuxwasm2go/p109.Fn5496
func Fn5496(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5505 github.com/goccy/linuxwasm2go/p85.Fn5505
func Fn5505(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn5506 github.com/goccy/linuxwasm2go/p110.Fn5506
func Fn5506(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn5585 github.com/goccy/linuxwasm2go/p100.Fn5585
func Fn5585(*base.Module, int64, int32, int64) int64
//go:linkname Fn5586 github.com/goccy/linuxwasm2go/p109.Fn5586
func Fn5586(*base.Module, int64, int32) int64
//go:linkname Fn5587 github.com/goccy/linuxwasm2go/p40.Fn5587
func Fn5587(*base.Module, int64, int32, int32) int64
//go:linkname Fn5699 github.com/goccy/linuxwasm2go/p24.Fn5699
func Fn5699(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn5820 github.com/goccy/linuxwasm2go/p69.Fn5820
func Fn5820(*base.Module, int64, int32, int32) int32
//go:linkname Fn5825 github.com/goccy/linuxwasm2go/p61.Fn5825
func Fn5825(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn5853 github.com/goccy/linuxwasm2go/p58.Fn5853
func Fn5853(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn5854 github.com/goccy/linuxwasm2go/p38.Fn5854
func Fn5854(*base.Module, int64, int64)
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p60.Fn5874
func Fn5874(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn5946 github.com/goccy/linuxwasm2go/p113.Fn5946
func Fn5946(*base.Module, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5964 github.com/goccy/linuxwasm2go/p65.Fn5964
func Fn5964(*base.Module, int64, int32, int64, int32, int64, int64, int64, int64)
//go:linkname Fn6304 github.com/goccy/linuxwasm2go/p71.Fn6304
func Fn6304(*base.Module, int64, int64)
//go:linkname Fn7229 github.com/goccy/linuxwasm2go/p37.Fn7229
func Fn7229(*base.Module, int64, int64, int32) int32
//go:linkname Fn7535 github.com/goccy/linuxwasm2go/p110.Fn7535
func Fn7535(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7537 github.com/goccy/linuxwasm2go/p111.Fn7537
func Fn7537(*base.Module, int64, int64, int32) int32
//go:linkname Fn7559 github.com/goccy/linuxwasm2go/p112.Fn7559
func Fn7559(*base.Module, int64) int32
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7815 github.com/goccy/linuxwasm2go/p73.Fn7815
func Fn7815(*base.Module, int64, int32)
//go:linkname Fn7825 github.com/goccy/linuxwasm2go/p75.Fn7825
func Fn7825(*base.Module, int64)
//go:linkname Fn7826 github.com/goccy/linuxwasm2go/p72.Fn7826
func Fn7826(*base.Module, int64)
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7878 github.com/goccy/linuxwasm2go/p110.Fn7878
func Fn7878(*base.Module, int64)
//go:linkname Fn7879 github.com/goccy/linuxwasm2go/p114.Fn7879
func Fn7879(*base.Module, int64)
//go:linkname Fn7985 github.com/goccy/linuxwasm2go/p96.Fn7985
func Fn7985(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn8268 github.com/goccy/linuxwasm2go/p30.Fn8268
func Fn8268(*base.Module, int64, int64, int64, int32, int32, int64) int64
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
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p82.Fn8919
func Fn8919(*base.Module) int32
//go:linkname Fn9222 github.com/goccy/linuxwasm2go/p103.Fn9222
func Fn9222(*base.Module, int64, int32, int64) int32
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9350 github.com/goccy/linuxwasm2go/p107.Fn9350
func Fn9350(*base.Module, int64)
//go:linkname Fn9704 github.com/goccy/linuxwasm2go/p107.Fn9704
func Fn9704(*base.Module, int64) int64
//go:linkname Fn10171 github.com/goccy/linuxwasm2go/p16.Fn10171
func Fn10171(*base.Module, int64, int64, int32, int64, int32)
//go:linkname Fn10177 github.com/goccy/linuxwasm2go/p63.Fn10177
func Fn10177(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn10228 github.com/goccy/linuxwasm2go/p81.Fn10228
func Fn10228(*base.Module, int64, int32, int64, int32, int32)
//go:linkname Fn10244 github.com/goccy/linuxwasm2go/p82.Fn10244
func Fn10244(*base.Module, int64, int64) int64
//go:linkname Fn11196 github.com/goccy/linuxwasm2go/p50.Fn11196
func Fn11196(*base.Module, int64, int64) int32
//go:linkname Fn11209 github.com/goccy/linuxwasm2go/p102.Fn11209
func Fn11209(*base.Module, int64) int32
//go:linkname Fn11221 github.com/goccy/linuxwasm2go/p34.Fn11221
func Fn11221(*base.Module, int64, int64) int32
//go:linkname Fn11223 github.com/goccy/linuxwasm2go/p79.Fn11223
func Fn11223(*base.Module, int64, int64) int32
//go:linkname Fn11224 github.com/goccy/linuxwasm2go/p103.Fn11224
func Fn11224(*base.Module, int64, int64) int32
//go:linkname Fn11225 github.com/goccy/linuxwasm2go/p108.Fn11225
func Fn11225(*base.Module, int64, int64, int32) int32
//go:linkname Fn11226 github.com/goccy/linuxwasm2go/p59.Fn11226
func Fn11226(*base.Module, int64, int64) int32
//go:linkname Fn11273 github.com/goccy/linuxwasm2go/p84.Fn11273
func Fn11273(*base.Module, int64, int64) int32
//go:linkname Fn11361 github.com/goccy/linuxwasm2go/p77.Fn11361
func Fn11361(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11600 github.com/goccy/linuxwasm2go/p54.Fn11600
func Fn11600(*base.Module, int64, int64, int32) int64
//go:linkname Fn11601 github.com/goccy/linuxwasm2go/p25.Fn11601
func Fn11601(*base.Module, int64, int64) int64
//go:linkname Fn11652 github.com/goccy/linuxwasm2go/p106.Fn11652
func Fn11652(*base.Module, int64, int32, int32, int32, int64, int32)
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p11.Fn11681
func Fn11681(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11682 github.com/goccy/linuxwasm2go/p93.Fn11682
func Fn11682(*base.Module, int64) int32
//go:linkname Fn11719 github.com/goccy/linuxwasm2go/p69.Fn11719
func Fn11719(*base.Module, int64, int64, int64) int32
//go:linkname Fn11729 github.com/goccy/linuxwasm2go/p78.Fn11729
func Fn11729(*base.Module, int64)
//go:linkname Fn11735 github.com/goccy/linuxwasm2go/p86.Fn11735
func Fn11735(*base.Module, int64, int64) int32
//go:linkname Fn11736 github.com/goccy/linuxwasm2go/p101.Fn11736
func Fn11736(*base.Module, int64, int64)
//go:linkname Fn11743 github.com/goccy/linuxwasm2go/p104.Fn11743
func Fn11743(*base.Module, int64) int32
//go:linkname Fn11836 github.com/goccy/linuxwasm2go/p79.Fn11836
func Fn11836(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p77.Fn11912
func Fn11912(*base.Module, int64)
//go:linkname Fn11917 github.com/goccy/linuxwasm2go/p91.Fn11917
func Fn11917(*base.Module, int64, int64, int64) int64
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn11984 github.com/goccy/linuxwasm2go/p105.Fn11984
func Fn11984(*base.Module, int32, int64, int32, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p64.Fn11985
func Fn11985(*base.Module, int64, int32) int64
//go:linkname Fn11986 github.com/goccy/linuxwasm2go/p15.Fn11986
func Fn11986(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn11987 github.com/goccy/linuxwasm2go/p111.Fn11987
func Fn11987(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12034 github.com/goccy/linuxwasm2go/p104.Fn12034
func Fn12034(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn12543 github.com/goccy/linuxwasm2go/p104.Fn12543
func Fn12543(*base.Module, int64)
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12584 github.com/goccy/linuxwasm2go/p98.Fn12584
func Fn12584(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12597 github.com/goccy/linuxwasm2go/p107.Fn12597
func Fn12597(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn12719 github.com/goccy/linuxwasm2go/p109.Fn12719
func Fn12719(*base.Module, int64)
//go:linkname Fn12720 github.com/goccy/linuxwasm2go/p102.Fn12720
func Fn12720(*base.Module, int64)
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p105.Fn12723
func Fn12723(*base.Module, int64, int64) int32
//go:linkname Fn12726 github.com/goccy/linuxwasm2go/p64.Fn12726
func Fn12726(*base.Module, int64, int64, int32) int64
//go:linkname Fn12731 github.com/goccy/linuxwasm2go/p63.Fn12731
func Fn12731(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn12769 github.com/goccy/linuxwasm2go/p111.Fn12769
func Fn12769(*base.Module, int64)
//go:linkname Fn12778 github.com/goccy/linuxwasm2go/p76.Fn12778
func Fn12778(*base.Module, int64, int32) int32
//go:linkname Fn12808 github.com/goccy/linuxwasm2go/p103.Fn12808
func Fn12808(*base.Module, int64, int32) int64
//go:linkname Fn12812 github.com/goccy/linuxwasm2go/p66.Fn12812
func Fn12812(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn12827 github.com/goccy/linuxwasm2go/p78.Fn12827
func Fn12827(*base.Module, int64, int64) int32
//go:linkname Fn13428 github.com/goccy/linuxwasm2go/p29.Fn13428
func Fn13428(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn13489 github.com/goccy/linuxwasm2go/p45.Fn13489
func Fn13489(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13539 github.com/goccy/linuxwasm2go/p111.Fn13539
func Fn13539(*base.Module, int64)
//go:linkname Fn13909 github.com/goccy/linuxwasm2go/p83.Fn13909
func Fn13909(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p31.Fn13925
func Fn13925(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14075 github.com/goccy/linuxwasm2go/p53.Fn14075
func Fn14075(*base.Module, int64, int32, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn14164 github.com/goccy/linuxwasm2go/p72.Fn14164
func Fn14164(*base.Module, int64, int32) int64
//go:linkname Fn15722 github.com/goccy/linuxwasm2go/p109.Fn15722
func Fn15722(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15726 github.com/goccy/linuxwasm2go/p101.Fn15726
func Fn15726(*base.Module, int64, int64, int64) int32
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15742 github.com/goccy/linuxwasm2go/p111.Fn15742
func Fn15742(*base.Module, int64) int64
//go:linkname Fn15751 github.com/goccy/linuxwasm2go/p86.Fn15751
func Fn15751(*base.Module, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15821 github.com/goccy/linuxwasm2go/p104.Fn15821
func Fn15821(*base.Module, int64, int64)
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15845 github.com/goccy/linuxwasm2go/p70.Fn15845
func Fn15845(*base.Module, int64, int64, int64) int64
//go:linkname Fn15846 github.com/goccy/linuxwasm2go/p70.Fn15846
func Fn15846(*base.Module, int64, int64, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15923 github.com/goccy/linuxwasm2go/p106.Fn15923
func Fn15923(*base.Module, int64, int64) int64
//go:linkname Fn15927 github.com/goccy/linuxwasm2go/p71.Fn15927
func Fn15927(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn15928 github.com/goccy/linuxwasm2go/p113.Fn15928
func Fn15928(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15930 github.com/goccy/linuxwasm2go/p102.Fn15930
func Fn15930(*base.Module, int64, int64, int64, int64, int64) int32
