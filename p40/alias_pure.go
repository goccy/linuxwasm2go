//go:build !(linux || darwin) || !arm64 && !amd64

package p40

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
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn353 github.com/goccy/linuxwasm2go/p21.Fn353
func Fn353(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn439 github.com/goccy/linuxwasm2go/p92.Fn439
func Fn439(*base.Module, int64)
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn458 github.com/goccy/linuxwasm2go/p111.Fn458
func Fn458(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn461 github.com/goccy/linuxwasm2go/p98.Fn461
func Fn461(*base.Module, int64, int64, int32)
//go:linkname Fn479 github.com/goccy/linuxwasm2go/p73.Fn479
func Fn479(*base.Module, int32, int32, int64, int64) int32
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
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p51.Fn584
func Fn584(*base.Module, int64)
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
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn688 github.com/goccy/linuxwasm2go/p113.Fn688
func Fn688(*base.Module, int64, int32) int64
//go:linkname Fn697 github.com/goccy/linuxwasm2go/p106.Fn697
func Fn697(*base.Module, int64, int32, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p104.Fn709
func Fn709(*base.Module)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p105.Fn869
func Fn869(*base.Module, int64, int32, int32) int64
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
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn946 github.com/goccy/linuxwasm2go/p111.Fn946
func Fn946(*base.Module, int64) int64
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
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
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p114.Fn1371
func Fn1371(*base.Module, int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p114.Fn1374
func Fn1374(*base.Module, int64, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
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
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1725 github.com/goccy/linuxwasm2go/p96.Fn1725
func Fn1725(*base.Module, int64) int32
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2329 github.com/goccy/linuxwasm2go/p89.Fn2329
func Fn2329(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2476 github.com/goccy/linuxwasm2go/p52.Fn2476
func Fn2476(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2525 github.com/goccy/linuxwasm2go/p84.Fn2525
func Fn2525(*base.Module, int64, int32) int64
//go:linkname Fn2594 github.com/goccy/linuxwasm2go/p78.Fn2594
func Fn2594(*base.Module, int64, int64, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2602 github.com/goccy/linuxwasm2go/p107.Fn2602
func Fn2602(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2631 github.com/goccy/linuxwasm2go/p111.Fn2631
func Fn2631(*base.Module, int64, int64)
//go:linkname Fn2632 github.com/goccy/linuxwasm2go/p85.Fn2632
func Fn2632(*base.Module, int64, int64, int64)
//go:linkname Fn2639 github.com/goccy/linuxwasm2go/p21.Fn2639
func Fn2639(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2776 github.com/goccy/linuxwasm2go/p101.Fn2776
func Fn2776(*base.Module, int64, int32, int64)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p52.Fn2969
func Fn2969(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p110.Fn2989
func Fn2989(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3025 github.com/goccy/linuxwasm2go/p22.Fn3025
func Fn3025(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3036 github.com/goccy/linuxwasm2go/p114.Fn3036
func Fn3036(*base.Module, int64, int64)
//go:linkname Fn3131 github.com/goccy/linuxwasm2go/p105.Fn3131
func Fn3131(*base.Module, int64, int64, int32) int32
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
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
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p94.Fn3275
func Fn3275(*base.Module, int64) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3495 github.com/goccy/linuxwasm2go/p103.Fn3495
func Fn3495(*base.Module, int64) int64
//go:linkname Fn3497 github.com/goccy/linuxwasm2go/p104.Fn3497
func Fn3497(*base.Module, int64, int32, int32, int64)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3737 github.com/goccy/linuxwasm2go/p91.Fn3737
func Fn3737(*base.Module, int64, int64, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p97.Fn3829
func Fn3829(*base.Module, int32, int64, int32) int64
//go:linkname Fn3884 github.com/goccy/linuxwasm2go/p107.Fn3884
func Fn3884(*base.Module, int64) int64
//go:linkname Fn3885 github.com/goccy/linuxwasm2go/p109.Fn3885
func Fn3885(*base.Module, int64)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4053 github.com/goccy/linuxwasm2go/p113.Fn4053
func Fn4053(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4102 github.com/goccy/linuxwasm2go/p111.Fn4102
func Fn4102(*base.Module) int32
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p114.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4174 github.com/goccy/linuxwasm2go/p65.Fn4174
func Fn4174(*base.Module, int64, int32) int32
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p97.Fn4179
func Fn4179(*base.Module, int32) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4194 github.com/goccy/linuxwasm2go/p72.Fn4194
func Fn4194(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p81.Fn4429
func Fn4429(*base.Module, int64, int64) int64
//go:linkname Fn4512 github.com/goccy/linuxwasm2go/p88.Fn4512
func Fn4512(*base.Module, int64, int64, int32) int64
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4562 github.com/goccy/linuxwasm2go/p85.Fn4562
func Fn4562(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4693 github.com/goccy/linuxwasm2go/p65.Fn4693
func Fn4693(*base.Module, int64, int64) int32
//go:linkname Fn4909 github.com/goccy/linuxwasm2go/p98.Fn4909
func Fn4909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4910 github.com/goccy/linuxwasm2go/p28.Fn4910
func Fn4910(*base.Module, int64) int32
//go:linkname Fn5340 github.com/goccy/linuxwasm2go/p70.Fn5340
func Fn5340(*base.Module, int64)
//go:linkname Fn5345 github.com/goccy/linuxwasm2go/p113.Fn5345
func Fn5345(*base.Module, int64)
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5422 github.com/goccy/linuxwasm2go/p111.Fn5422
func Fn5422(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5470 github.com/goccy/linuxwasm2go/p101.Fn5470
func Fn5470(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn5585 github.com/goccy/linuxwasm2go/p100.Fn5585
func Fn5585(*base.Module, int64, int32, int64) int64
//go:linkname Fn5586 github.com/goccy/linuxwasm2go/p109.Fn5586
func Fn5586(*base.Module, int64, int32) int64
//go:linkname Fn5590 github.com/goccy/linuxwasm2go/p52.Fn5590
func Fn5590(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6172 github.com/goccy/linuxwasm2go/p54.Fn6172
func Fn6172(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6174 github.com/goccy/linuxwasm2go/p58.Fn6174
func Fn6174(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6189 github.com/goccy/linuxwasm2go/p41.Fn6189
func Fn6189(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn7061 github.com/goccy/linuxwasm2go/p57.Fn7061
func Fn7061(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn7198 github.com/goccy/linuxwasm2go/p78.Fn7198
func Fn7198(*base.Module, int64, int64) int32
//go:linkname Fn7246 github.com/goccy/linuxwasm2go/p31.Fn7246
func Fn7246(*base.Module, int64, int64) int32
//go:linkname Fn7264 github.com/goccy/linuxwasm2go/p84.Fn7264
func Fn7264(*base.Module, int64)
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p49.Fn7411
func Fn7411(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7413 github.com/goccy/linuxwasm2go/p91.Fn7413
func Fn7413(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7416 github.com/goccy/linuxwasm2go/p106.Fn7416
func Fn7416(*base.Module, int64)
//go:linkname Fn7455 github.com/goccy/linuxwasm2go/p86.Fn7455
func Fn7455(*base.Module, int64, int64, int32) int32
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p111.Fn7456
func Fn7456(*base.Module, int64) int32
//go:linkname Fn7457 github.com/goccy/linuxwasm2go/p77.Fn7457
func Fn7457(*base.Module, int64, int64) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p77.Fn7459
func Fn7459(*base.Module, int64) int64
//go:linkname Fn7463 github.com/goccy/linuxwasm2go/p69.Fn7463
func Fn7463(*base.Module, int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7557 github.com/goccy/linuxwasm2go/p112.Fn7557
func Fn7557(*base.Module, int64, int64, int32) int32
//go:linkname Fn7558 github.com/goccy/linuxwasm2go/p112.Fn7558
func Fn7558(*base.Module, int64) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p111.Fn7590
func Fn7590(*base.Module, int64, int64, int64) int32
//go:linkname Fn7685 github.com/goccy/linuxwasm2go/p103.Fn7685
func Fn7685(*base.Module, int64, int64)
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7812 github.com/goccy/linuxwasm2go/p89.Fn7812
func Fn7812(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8249 github.com/goccy/linuxwasm2go/p100.Fn8249
func Fn8249(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p99.Fn8285
func Fn8285(*base.Module, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8329 github.com/goccy/linuxwasm2go/p79.Fn8329
func Fn8329(*base.Module, int64, int64, int32) int32
//go:linkname Fn8346 github.com/goccy/linuxwasm2go/p103.Fn8346
func Fn8346(*base.Module, int64, int32, int64) int32
//go:linkname Fn8356 github.com/goccy/linuxwasm2go/p106.Fn8356
func Fn8356(*base.Module, int32, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8438 github.com/goccy/linuxwasm2go/p25.Fn8438
func Fn8438(*base.Module, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn11379 github.com/goccy/linuxwasm2go/p114.Fn11379
func Fn11379(*base.Module, int64) int64
//go:linkname Fn11388 github.com/goccy/linuxwasm2go/p111.Fn11388
func Fn11388(*base.Module, int64, int32, int32)
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11482 github.com/goccy/linuxwasm2go/p78.Fn11482
func Fn11482(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn11496 github.com/goccy/linuxwasm2go/p115.Fn11496
func Fn11496(*base.Module, int64)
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
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11593 github.com/goccy/linuxwasm2go/p45.Fn11593
func Fn11593(*base.Module, int64, int64, int32) int32
//go:linkname Fn11618 github.com/goccy/linuxwasm2go/p65.Fn11618
func Fn11618(*base.Module, int64, int64, int64) int64
//go:linkname Fn11630 github.com/goccy/linuxwasm2go/p83.Fn11630
func Fn11630(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11637 github.com/goccy/linuxwasm2go/p110.Fn11637
func Fn11637(*base.Module, int64)
//go:linkname Fn11638 github.com/goccy/linuxwasm2go/p53.Fn11638
func Fn11638(*base.Module, int64, int64, int64) int32
//go:linkname Fn11723 github.com/goccy/linuxwasm2go/p83.Fn11723
func Fn11723(*base.Module, int64, int64, int64)
//go:linkname Fn11730 github.com/goccy/linuxwasm2go/p99.Fn11730
func Fn11730(*base.Module, int64)
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11803 github.com/goccy/linuxwasm2go/p49.Fn11803
func Fn11803(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn11808 github.com/goccy/linuxwasm2go/p49.Fn11808
func Fn11808(*base.Module, int64, int64)
//go:linkname Fn11812 github.com/goccy/linuxwasm2go/p66.Fn11812
func Fn11812(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11815 github.com/goccy/linuxwasm2go/p94.Fn11815
func Fn11815(*base.Module, int64, int32, int32) int32
//go:linkname Fn11842 github.com/goccy/linuxwasm2go/p42.Fn11842
func Fn11842(*base.Module, int64, int64) int64
//go:linkname Fn11852 github.com/goccy/linuxwasm2go/p68.Fn11852
func Fn11852(*base.Module, int64)
//go:linkname Fn11871 github.com/goccy/linuxwasm2go/p106.Fn11871
func Fn11871(*base.Module, int64, int32) int32
//go:linkname Fn11873 github.com/goccy/linuxwasm2go/p109.Fn11873
func Fn11873(*base.Module, int64, int32) int32
//go:linkname Fn11876 github.com/goccy/linuxwasm2go/p97.Fn11876
func Fn11876(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn11877 github.com/goccy/linuxwasm2go/p87.Fn11877
func Fn11877(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p103.Fn11882
func Fn11882(*base.Module, int64)
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p112.Fn11884
func Fn11884(*base.Module, int64, int64) int32
//go:linkname Fn11893 github.com/goccy/linuxwasm2go/p100.Fn11893
func Fn11893(*base.Module, int64)
//go:linkname Fn11915 github.com/goccy/linuxwasm2go/p55.Fn11915
func Fn11915(*base.Module, int64, int32)
//go:linkname Fn11947 github.com/goccy/linuxwasm2go/p57.Fn11947
func Fn11947(*base.Module, int64, int64) int32
//go:linkname Fn11949 github.com/goccy/linuxwasm2go/p114.Fn11949
func Fn11949(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12467 github.com/goccy/linuxwasm2go/p80.Fn12467
func Fn12467(*base.Module, int64, int64, int64) int32
//go:linkname Fn12530 github.com/goccy/linuxwasm2go/p112.Fn12530
func Fn12530(*base.Module, int64)
//go:linkname Fn12531 github.com/goccy/linuxwasm2go/p113.Fn12531
func Fn12531(*base.Module, int64)
//go:linkname Fn12580 github.com/goccy/linuxwasm2go/p105.Fn12580
func Fn12580(*base.Module, int64, int32) int32
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13687 github.com/goccy/linuxwasm2go/p56.Fn13687
func Fn13687(*base.Module, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn13702 github.com/goccy/linuxwasm2go/p47.Fn13702
func Fn13702(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn13909 github.com/goccy/linuxwasm2go/p83.Fn13909
func Fn13909(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn13940 github.com/goccy/linuxwasm2go/p103.Fn13940
func Fn13940(*base.Module, int64)
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p60.Fn13943
func Fn13943(*base.Module, int64) int64
//go:linkname Fn13948 github.com/goccy/linuxwasm2go/p62.Fn13948
func Fn13948(*base.Module, int64, int64, int32, int64, int32)
//go:linkname Fn13953 github.com/goccy/linuxwasm2go/p67.Fn13953
func Fn13953(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn13960 github.com/goccy/linuxwasm2go/p84.Fn13960
func Fn13960(*base.Module, int64, int32, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn13962 github.com/goccy/linuxwasm2go/p95.Fn13962
func Fn13962(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn13967 github.com/goccy/linuxwasm2go/p69.Fn13967
func Fn13967(*base.Module, int64, int64, int64) int32
//go:linkname Fn14025 github.com/goccy/linuxwasm2go/p71.Fn14025
func Fn14025(*base.Module, int64, int32, int32)
//go:linkname Fn14027 github.com/goccy/linuxwasm2go/p81.Fn14027
func Fn14027(*base.Module, int64, int64)
//go:linkname Fn14028 github.com/goccy/linuxwasm2go/p77.Fn14028
func Fn14028(*base.Module, int64)
//go:linkname Fn14032 github.com/goccy/linuxwasm2go/p78.Fn14032
func Fn14032(*base.Module, int64, int32)
//go:linkname Fn14033 github.com/goccy/linuxwasm2go/p65.Fn14033
func Fn14033(*base.Module, int64)
//go:linkname Fn14235 github.com/goccy/linuxwasm2go/p54.Fn14235
func Fn14235(*base.Module, int64, int64)
//go:linkname Fn14310 github.com/goccy/linuxwasm2go/p74.Fn14310
func Fn14310(*base.Module, int64, int64, int32) int32
//go:linkname Fn14332 github.com/goccy/linuxwasm2go/p73.Fn14332
func Fn14332(*base.Module, int64, int64)
//go:linkname Fn14414 github.com/goccy/linuxwasm2go/p111.Fn14414
func Fn14414(*base.Module, int64, int32, int32)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p92.Fn14435
func Fn14435(*base.Module, int64, int64, int32) int64
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p98.Fn14437
func Fn14437(*base.Module, int64, int64, int64)
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p60.Fn14440
func Fn14440(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p102.Fn14441
func Fn14441(*base.Module, int64, int64)
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p109.Fn14442
func Fn14442(*base.Module, int64, int64, int32)
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p106.Fn14448
func Fn14448(*base.Module, int64, int64, int32)
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p106.Fn14455
func Fn14455(*base.Module, int64, int64)
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p89.Fn14461
func Fn14461(*base.Module, int64) int32
//go:linkname Fn14483 github.com/goccy/linuxwasm2go/p93.Fn14483
func Fn14483(*base.Module, int64, int32)
//go:linkname Fn14485 github.com/goccy/linuxwasm2go/p103.Fn14485
func Fn14485(*base.Module, int64)
//go:linkname Fn14486 github.com/goccy/linuxwasm2go/p102.Fn14486
func Fn14486(*base.Module, int64)
//go:linkname Fn14487 github.com/goccy/linuxwasm2go/p68.Fn14487
func Fn14487(*base.Module, int64)
//go:linkname Fn14488 github.com/goccy/linuxwasm2go/p111.Fn14488
func Fn14488(*base.Module, int64, int32)
//go:linkname Fn14489 github.com/goccy/linuxwasm2go/p109.Fn14489
func Fn14489(*base.Module, int64)
//go:linkname Fn14491 github.com/goccy/linuxwasm2go/p64.Fn14491
func Fn14491(*base.Module, int64)
//go:linkname Fn14492 github.com/goccy/linuxwasm2go/p112.Fn14492
func Fn14492(*base.Module, int64)
//go:linkname Fn14493 github.com/goccy/linuxwasm2go/p95.Fn14493
func Fn14493(*base.Module, int64)
//go:linkname Fn14494 github.com/goccy/linuxwasm2go/p107.Fn14494
func Fn14494(*base.Module, int64)
//go:linkname Fn14499 github.com/goccy/linuxwasm2go/p64.Fn14499
func Fn14499(*base.Module, int64, int64, int32)
//go:linkname Fn14506 github.com/goccy/linuxwasm2go/p96.Fn14506
func Fn14506(*base.Module, int64, int64)
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p101.Fn14519
func Fn14519(*base.Module, int32, int64, int64)
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p115.Fn14522
func Fn14522(*base.Module, int32, int64)
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn14703 github.com/goccy/linuxwasm2go/p95.Fn14703
func Fn14703(*base.Module, int64, int32, int32, int64, int32, int64)
//go:linkname Fn14757 github.com/goccy/linuxwasm2go/p32.Fn14757
func Fn14757(*base.Module, int64)
//go:linkname Fn14981 github.com/goccy/linuxwasm2go/p72.Fn14981
func Fn14981(*base.Module, int64) int32
//go:linkname Fn15207 github.com/goccy/linuxwasm2go/p90.Fn15207
func Fn15207(*base.Module, int64, int32)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15373 github.com/goccy/linuxwasm2go/p103.Fn15373
func Fn15373(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15382 github.com/goccy/linuxwasm2go/p111.Fn15382
func Fn15382(*base.Module, int64, int64) int64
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
//go:linkname Fn15420 github.com/goccy/linuxwasm2go/p103.Fn15420
func Fn15420(*base.Module, int64, int64, int64)
//go:linkname Fn15427 github.com/goccy/linuxwasm2go/p87.Fn15427
func Fn15427(*base.Module, int64, int32) int32
//go:linkname Fn15428 github.com/goccy/linuxwasm2go/p54.Fn15428
func Fn15428(*base.Module, int64, int32) int32
//go:linkname Fn15458 github.com/goccy/linuxwasm2go/p110.Fn15458
func Fn15458(*base.Module, int64)
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15744 github.com/goccy/linuxwasm2go/p113.Fn15744
func Fn15744(*base.Module, int64, int64, int64)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15749 github.com/goccy/linuxwasm2go/p46.Fn15749
func Fn15749(*base.Module, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15912 github.com/goccy/linuxwasm2go/p91.Fn15912
func Fn15912(*base.Module, int64)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15929 github.com/goccy/linuxwasm2go/p84.Fn15929
func Fn15929(*base.Module, int64, int64, int64, int64, int32) int32
