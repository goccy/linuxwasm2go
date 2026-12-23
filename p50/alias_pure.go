//go:build !(linux || darwin) || !arm64 && !amd64

package p50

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
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p112.Fn427
func Fn427(*base.Module, int64, int64, int32) int32
//go:linkname Fn449 github.com/goccy/linuxwasm2go/p65.Fn449
func Fn449(*base.Module, int64, int64, int64) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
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
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn650 github.com/goccy/linuxwasm2go/p83.Fn650
func Fn650(*base.Module, int64, int32, int32) int32
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn682 github.com/goccy/linuxwasm2go/p113.Fn682
func Fn682(*base.Module, int32) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn873 github.com/goccy/linuxwasm2go/p110.Fn873
func Fn873(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn922 github.com/goccy/linuxwasm2go/p108.Fn922
func Fn922(*base.Module, int64, int64) int32
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1003 github.com/goccy/linuxwasm2go/p69.Fn1003
func Fn1003(*base.Module, int64)
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1269 github.com/goccy/linuxwasm2go/p112.Fn1269
func Fn1269(*base.Module, int32) int64
//go:linkname Fn1296 github.com/goccy/linuxwasm2go/p114.Fn1296
func Fn1296(*base.Module, int32) int32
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
//go:linkname Fn1405 github.com/goccy/linuxwasm2go/p75.Fn1405
func Fn1405(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1564 github.com/goccy/linuxwasm2go/p66.Fn1564
func Fn1564(*base.Module, int64, int32) int32
//go:linkname Fn1569 github.com/goccy/linuxwasm2go/p56.Fn1569
func Fn1569(*base.Module, int64)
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
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1722 github.com/goccy/linuxwasm2go/p114.Fn1722
func Fn1722(*base.Module, int64, int64)
//go:linkname Fn1725 github.com/goccy/linuxwasm2go/p96.Fn1725
func Fn1725(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1747 github.com/goccy/linuxwasm2go/p110.Fn1747
func Fn1747(*base.Module, int32) int64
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
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p85.Fn1862
func Fn1862(*base.Module, int64, int32, int64)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p110.Fn2099
func Fn2099(*base.Module, int64, int64) int64
//go:linkname Fn2137 github.com/goccy/linuxwasm2go/p108.Fn2137
func Fn2137(*base.Module, int64, int32, int64)
//go:linkname Fn2139 github.com/goccy/linuxwasm2go/p98.Fn2139
func Fn2139(*base.Module, int64) int64
//go:linkname Fn2140 github.com/goccy/linuxwasm2go/p102.Fn2140
func Fn2140(*base.Module, int64)
//go:linkname Fn2270 github.com/goccy/linuxwasm2go/p71.Fn2270
func Fn2270(*base.Module)
//go:linkname Fn2276 github.com/goccy/linuxwasm2go/p74.Fn2276
func Fn2276(*base.Module, int64, int64) int32
//go:linkname Fn2281 github.com/goccy/linuxwasm2go/p21.Fn2281
func Fn2281(*base.Module, int64, int64, int32)
//go:linkname Fn2300 github.com/goccy/linuxwasm2go/p21.Fn2300
func Fn2300(*base.Module, int64, int64)
//go:linkname Fn2302 github.com/goccy/linuxwasm2go/p21.Fn2302
func Fn2302(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p21.Fn2314
func Fn2314(*base.Module, int64, int64, int64)
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2508 github.com/goccy/linuxwasm2go/p79.Fn2508
func Fn2508(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2559 github.com/goccy/linuxwasm2go/p74.Fn2559
func Fn2559(*base.Module, int64) int32
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p105.Fn2605
func Fn2605(*base.Module, int32)
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p112.Fn2741
func Fn2741(*base.Module, int64, int32) int64
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2870 github.com/goccy/linuxwasm2go/p97.Fn2870
func Fn2870(*base.Module, int64) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p52.Fn2969
func Fn2969(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p113.Fn3007
func Fn3007(*base.Module)
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3161 github.com/goccy/linuxwasm2go/p93.Fn3161
func Fn3161(*base.Module, int64, int32, int64, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3195 github.com/goccy/linuxwasm2go/p77.Fn3195
func Fn3195(*base.Module, int64, int32)
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p45.Fn3242
func Fn3242(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3243 github.com/goccy/linuxwasm2go/p81.Fn3243
func Fn3243(*base.Module, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3261 github.com/goccy/linuxwasm2go/p84.Fn3261
func Fn3261(*base.Module, int64, int64, int64)
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3284 github.com/goccy/linuxwasm2go/p76.Fn3284
func Fn3284(*base.Module, int64)
//go:linkname Fn3304 github.com/goccy/linuxwasm2go/p97.Fn3304
func Fn3304(*base.Module, int64, int64, int32)
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p67.Fn3311
func Fn3311(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3314 github.com/goccy/linuxwasm2go/p84.Fn3314
func Fn3314(*base.Module, int64, int64)
//go:linkname Fn3396 github.com/goccy/linuxwasm2go/p83.Fn3396
func Fn3396(*base.Module, int64) int64
//go:linkname Fn3408 github.com/goccy/linuxwasm2go/p77.Fn3408
func Fn3408(*base.Module, int64, int64, int64) int32
//go:linkname Fn3409 github.com/goccy/linuxwasm2go/p102.Fn3409
func Fn3409(*base.Module, int64, int64)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p76.Fn3508
func Fn3508(*base.Module) int64
//go:linkname Fn3511 github.com/goccy/linuxwasm2go/p91.Fn3511
func Fn3511(*base.Module, int64, int32, int32) int32
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p80.Fn3517
func Fn3517(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3520 github.com/goccy/linuxwasm2go/p60.Fn3520
func Fn3520(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3754 github.com/goccy/linuxwasm2go/p111.Fn3754
func Fn3754(*base.Module, int64) int32
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3905 github.com/goccy/linuxwasm2go/p44.Fn3905
func Fn3905(*base.Module, int64, int32, int64) int64
//go:linkname Fn3982 github.com/goccy/linuxwasm2go/p95.Fn3982
func Fn3982(*base.Module, int64, int64, int32, int32)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4066 github.com/goccy/linuxwasm2go/p115.Fn4066
func Fn4066(*base.Module, int64, int64) int64
//go:linkname Fn4104 github.com/goccy/linuxwasm2go/p111.Fn4104
func Fn4104(*base.Module, int64)
//go:linkname Fn4111 github.com/goccy/linuxwasm2go/p101.Fn4111
func Fn4111(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4155 github.com/goccy/linuxwasm2go/p109.Fn4155
func Fn4155(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4219 github.com/goccy/linuxwasm2go/p113.Fn4219
func Fn4219(*base.Module)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4447 github.com/goccy/linuxwasm2go/p91.Fn4447
func Fn4447(*base.Module, int64, int64, int64)
//go:linkname Fn4448 github.com/goccy/linuxwasm2go/p104.Fn4448
func Fn4448(*base.Module, int64, int64) int64
//go:linkname Fn4461 github.com/goccy/linuxwasm2go/p90.Fn4461
func Fn4461(*base.Module, int64, int64)
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p53.Fn4463
func Fn4463(*base.Module, int64, int64, int64) int64
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p101.Fn4464
func Fn4464(*base.Module, int64)
//go:linkname Fn4465 github.com/goccy/linuxwasm2go/p85.Fn4465
func Fn4465(*base.Module, int64, int64, int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p114.Fn4531
func Fn4531(*base.Module, int64) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4673 github.com/goccy/linuxwasm2go/p113.Fn4673
func Fn4673(*base.Module, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4925 github.com/goccy/linuxwasm2go/p43.Fn4925
func Fn4925(*base.Module, int64, int32) int32
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5340 github.com/goccy/linuxwasm2go/p70.Fn5340
func Fn5340(*base.Module, int64)
//go:linkname Fn5412 github.com/goccy/linuxwasm2go/p111.Fn5412
func Fn5412(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5422 github.com/goccy/linuxwasm2go/p111.Fn5422
func Fn5422(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5423 github.com/goccy/linuxwasm2go/p78.Fn5423
func Fn5423(*base.Module, int64, int64, int64, int32, int32, int32, int32) int64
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
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5459 github.com/goccy/linuxwasm2go/p104.Fn5459
func Fn5459(*base.Module, int64, int64, int32, int32, int32, int64, int64, int64) int64
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn5496 github.com/goccy/linuxwasm2go/p109.Fn5496
func Fn5496(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5825 github.com/goccy/linuxwasm2go/p61.Fn5825
func Fn5825(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn5835 github.com/goccy/linuxwasm2go/p37.Fn5835
func Fn5835(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6096 github.com/goccy/linuxwasm2go/p114.Fn6096
func Fn6096(*base.Module, int64)
//go:linkname Fn6127 github.com/goccy/linuxwasm2go/p70.Fn6127
func Fn6127(*base.Module, int64, int64)
//go:linkname Fn6141 github.com/goccy/linuxwasm2go/p69.Fn6141
func Fn6141(*base.Module, int64, int32)
//go:linkname Fn6144 github.com/goccy/linuxwasm2go/p69.Fn6144
func Fn6144(*base.Module, int64, int32) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p101.Fn6147
func Fn6147(*base.Module, int64, int64, int64) int32
//go:linkname Fn6148 github.com/goccy/linuxwasm2go/p104.Fn6148
func Fn6148(*base.Module, int64, int32, int64) int32
//go:linkname Fn6165 github.com/goccy/linuxwasm2go/p70.Fn6165
func Fn6165(*base.Module, int64)
//go:linkname Fn6410 github.com/goccy/linuxwasm2go/p44.Fn6410
func Fn6410(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6424 github.com/goccy/linuxwasm2go/p57.Fn6424
func Fn6424(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn6430 github.com/goccy/linuxwasm2go/p76.Fn6430
func Fn6430(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn6457 github.com/goccy/linuxwasm2go/p63.Fn6457
func Fn6457(*base.Module, int64, int64) int32
//go:linkname Fn6460 github.com/goccy/linuxwasm2go/p62.Fn6460
func Fn6460(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn6465 github.com/goccy/linuxwasm2go/p69.Fn6465
func Fn6465(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6466 github.com/goccy/linuxwasm2go/p103.Fn6466
func Fn6466(*base.Module, int64, int32, int64, int64)
//go:linkname Fn6473 github.com/goccy/linuxwasm2go/p105.Fn6473
func Fn6473(*base.Module, int64, int32, int32) int32
//go:linkname Fn7081 github.com/goccy/linuxwasm2go/p88.Fn7081
func Fn7081(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7083 github.com/goccy/linuxwasm2go/p95.Fn7083
func Fn7083(*base.Module, int64, int64, int32) int64
//go:linkname Fn7086 github.com/goccy/linuxwasm2go/p89.Fn7086
func Fn7086(*base.Module, int64, int64, int64) int32
//go:linkname Fn7087 github.com/goccy/linuxwasm2go/p83.Fn7087
func Fn7087(*base.Module, int64, int64, int64, int32)
//go:linkname Fn7106 github.com/goccy/linuxwasm2go/p94.Fn7106
func Fn7106(*base.Module, int64, int64, int32) int64
//go:linkname Fn7109 github.com/goccy/linuxwasm2go/p64.Fn7109
func Fn7109(*base.Module, int64, int64, int32)
//go:linkname Fn7154 github.com/goccy/linuxwasm2go/p110.Fn7154
func Fn7154(*base.Module, int64, int64)
//go:linkname Fn7157 github.com/goccy/linuxwasm2go/p54.Fn7157
func Fn7157(*base.Module, int64) int64
//go:linkname Fn7275 github.com/goccy/linuxwasm2go/p81.Fn7275
func Fn7275(*base.Module, int64, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7598 github.com/goccy/linuxwasm2go/p112.Fn7598
func Fn7598(*base.Module, int32) int32
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7878 github.com/goccy/linuxwasm2go/p110.Fn7878
func Fn7878(*base.Module, int64)
//go:linkname Fn7879 github.com/goccy/linuxwasm2go/p114.Fn7879
func Fn7879(*base.Module, int64)
//go:linkname Fn7956 github.com/goccy/linuxwasm2go/p113.Fn7956
func Fn7956(*base.Module, int64) int32
//go:linkname Fn8019 github.com/goccy/linuxwasm2go/p86.Fn8019
func Fn8019(*base.Module, int64, int64, int32)
//go:linkname Fn8055 github.com/goccy/linuxwasm2go/p104.Fn8055
func Fn8055(*base.Module, int64)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p112.Fn8211
func Fn8211(*base.Module, int64) int32
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8291 github.com/goccy/linuxwasm2go/p112.Fn8291
func Fn8291(*base.Module, int64, int32)
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8316 github.com/goccy/linuxwasm2go/p110.Fn8316
func Fn8316(*base.Module, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8460 github.com/goccy/linuxwasm2go/p114.Fn8460
func Fn8460(*base.Module, int64, int32, int64, int32, int64, int32, int64) int32
//go:linkname Fn8462 github.com/goccy/linuxwasm2go/p105.Fn8462
func Fn8462(*base.Module, int64, int64, int64) int64
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8471 github.com/goccy/linuxwasm2go/p98.Fn8471
func Fn8471(*base.Module, int64, int32, int32) int32
//go:linkname Fn8819 github.com/goccy/linuxwasm2go/p92.Fn8819
func Fn8819(*base.Module, int64, int64, int64)
//go:linkname Fn8820 github.com/goccy/linuxwasm2go/p99.Fn8820
func Fn8820(*base.Module, int64, int64)
//go:linkname Fn8833 github.com/goccy/linuxwasm2go/p76.Fn8833
func Fn8833(*base.Module, int64, int64, int32) int32
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9604 github.com/goccy/linuxwasm2go/p113.Fn9604
func Fn9604(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn9605 github.com/goccy/linuxwasm2go/p112.Fn9605
func Fn9605(*base.Module, int64, int32)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9610 github.com/goccy/linuxwasm2go/p95.Fn9610
func Fn9610(*base.Module, int32, int64, int64, int64)
//go:linkname Fn9704 github.com/goccy/linuxwasm2go/p107.Fn9704
func Fn9704(*base.Module, int64) int64
//go:linkname Fn9750 github.com/goccy/linuxwasm2go/p110.Fn9750
func Fn9750(*base.Module, int64)
//go:linkname Fn9755 github.com/goccy/linuxwasm2go/p98.Fn9755
func Fn9755(*base.Module, int64, int64)
//go:linkname Fn10239 github.com/goccy/linuxwasm2go/p59.Fn10239
func Fn10239(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10244 github.com/goccy/linuxwasm2go/p82.Fn10244
func Fn10244(*base.Module, int64, int64) int64
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p75.Fn10688
func Fn10688(*base.Module, int64, int64)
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
//go:linkname Fn11571 github.com/goccy/linuxwasm2go/p111.Fn11571
func Fn11571(*base.Module, int64, int32)
//go:linkname Fn11591 github.com/goccy/linuxwasm2go/p111.Fn11591
func Fn11591(*base.Module, int64, int64)
//go:linkname Fn11719 github.com/goccy/linuxwasm2go/p69.Fn11719
func Fn11719(*base.Module, int64, int64, int64) int32
//go:linkname Fn11723 github.com/goccy/linuxwasm2go/p83.Fn11723
func Fn11723(*base.Module, int64, int64, int64)
//go:linkname Fn11724 github.com/goccy/linuxwasm2go/p107.Fn11724
func Fn11724(*base.Module, int64, int64) int32
//go:linkname Fn11733 github.com/goccy/linuxwasm2go/p31.Fn11733
func Fn11733(*base.Module, int64) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11852 github.com/goccy/linuxwasm2go/p68.Fn11852
func Fn11852(*base.Module, int64)
//go:linkname Fn11871 github.com/goccy/linuxwasm2go/p106.Fn11871
func Fn11871(*base.Module, int64, int32) int32
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11986 github.com/goccy/linuxwasm2go/p15.Fn11986
func Fn11986(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn12256 github.com/goccy/linuxwasm2go/p7.Fn12256
func Fn12256(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12985 github.com/goccy/linuxwasm2go/p85.Fn12985
func Fn12985(*base.Module, int64, int64) int32
//go:linkname Fn13428 github.com/goccy/linuxwasm2go/p29.Fn13428
func Fn13428(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn14414 github.com/goccy/linuxwasm2go/p111.Fn14414
func Fn14414(*base.Module, int64, int32, int32)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p92.Fn14435
func Fn14435(*base.Module, int64, int64, int32) int64
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14439 github.com/goccy/linuxwasm2go/p102.Fn14439
func Fn14439(*base.Module, int64, int64, int64) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p60.Fn14440
func Fn14440(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p102.Fn14441
func Fn14441(*base.Module, int64, int64)
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p109.Fn14442
func Fn14442(*base.Module, int64, int64, int32)
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p106.Fn14448
func Fn14448(*base.Module, int64, int64, int32)
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p89.Fn14461
func Fn14461(*base.Module, int64) int32
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p61.Fn14464
func Fn14464(*base.Module, int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p104.Fn14468
func Fn14468(*base.Module, int64)
//go:linkname Fn14476 github.com/goccy/linuxwasm2go/p72.Fn14476
func Fn14476(*base.Module, int64, int64, int64) int32
//go:linkname Fn14483 github.com/goccy/linuxwasm2go/p93.Fn14483
func Fn14483(*base.Module, int64, int32)
//go:linkname Fn14485 github.com/goccy/linuxwasm2go/p103.Fn14485
func Fn14485(*base.Module, int64)
//go:linkname Fn14491 github.com/goccy/linuxwasm2go/p64.Fn14491
func Fn14491(*base.Module, int64)
//go:linkname Fn14492 github.com/goccy/linuxwasm2go/p112.Fn14492
func Fn14492(*base.Module, int64)
//go:linkname Fn14493 github.com/goccy/linuxwasm2go/p95.Fn14493
func Fn14493(*base.Module, int64)
//go:linkname Fn14506 github.com/goccy/linuxwasm2go/p96.Fn14506
func Fn14506(*base.Module, int64, int64)
//go:linkname Fn14507 github.com/goccy/linuxwasm2go/p103.Fn14507
func Fn14507(*base.Module, int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p101.Fn14519
func Fn14519(*base.Module, int32, int64, int64)
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p115.Fn14522
func Fn14522(*base.Module, int32, int64)
//go:linkname Fn14635 github.com/goccy/linuxwasm2go/p72.Fn14635
func Fn14635(*base.Module, int64, int64, int64) int32
//go:linkname Fn14637 github.com/goccy/linuxwasm2go/p77.Fn14637
func Fn14637(*base.Module, int64, int64) int32
//go:linkname Fn14639 github.com/goccy/linuxwasm2go/p109.Fn14639
func Fn14639(*base.Module, int32, int64, int64, int64, int64, int64, int64)
//go:linkname Fn15235 github.com/goccy/linuxwasm2go/p105.Fn15235
func Fn15235(*base.Module, int64)
//go:linkname Fn15236 github.com/goccy/linuxwasm2go/p71.Fn15236
func Fn15236(*base.Module, int64, int64)
//go:linkname Fn15238 github.com/goccy/linuxwasm2go/p97.Fn15238
func Fn15238(*base.Module, int64, int32)
//go:linkname Fn15242 github.com/goccy/linuxwasm2go/p80.Fn15242
func Fn15242(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15253 github.com/goccy/linuxwasm2go/p67.Fn15253
func Fn15253(*base.Module, int64)
//go:linkname Fn15335 github.com/goccy/linuxwasm2go/p66.Fn15335
func Fn15335(*base.Module, int64, int32) int32
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15568 github.com/goccy/linuxwasm2go/p105.Fn15568
func Fn15568(*base.Module, int64) int64
//go:linkname Fn15571 github.com/goccy/linuxwasm2go/p83.Fn15571
func Fn15571(*base.Module, int64, int32, int64, int32) int64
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
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15728 github.com/goccy/linuxwasm2go/p93.Fn15728
func Fn15728(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15742 github.com/goccy/linuxwasm2go/p111.Fn15742
func Fn15742(*base.Module, int64) int64
//go:linkname Fn15744 github.com/goccy/linuxwasm2go/p113.Fn15744
func Fn15744(*base.Module, int64, int64, int64)
//go:linkname Fn15748 github.com/goccy/linuxwasm2go/p108.Fn15748
func Fn15748(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15751 github.com/goccy/linuxwasm2go/p86.Fn15751
func Fn15751(*base.Module, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15821 github.com/goccy/linuxwasm2go/p104.Fn15821
func Fn15821(*base.Module, int64, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15854 github.com/goccy/linuxwasm2go/p114.Fn15854
func Fn15854(*base.Module, int64, int64)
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
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15910 github.com/goccy/linuxwasm2go/p106.Fn15910
func Fn15910(*base.Module, int64, int32) int32
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15916 github.com/goccy/linuxwasm2go/p107.Fn15916
func Fn15916(*base.Module, int64)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
