//go:build !(linux || darwin) || !arm64 && !amd64

package p63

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
//go:linkname Fn318 github.com/goccy/linuxwasm2go/p114.Fn318
func Fn318(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p112.Fn427
func Fn427(*base.Module, int64, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn464 github.com/goccy/linuxwasm2go/p101.Fn464
func Fn464(*base.Module, int32, int64, int64) int32
//go:linkname Fn468 github.com/goccy/linuxwasm2go/p110.Fn468
func Fn468(*base.Module, int32, int64, int32)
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
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p80.Fn867
func Fn867(*base.Module, int64, int32) int64
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn914 github.com/goccy/linuxwasm2go/p114.Fn914
func Fn914(*base.Module, int64, int64)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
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
//go:linkname Fn1336 github.com/goccy/linuxwasm2go/p90.Fn1336
func Fn1336(*base.Module)
//go:linkname Fn1337 github.com/goccy/linuxwasm2go/p113.Fn1337
func Fn1337(*base.Module) int32
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p102.Fn1338
func Fn1338(*base.Module)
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
//go:linkname Fn1666 github.com/goccy/linuxwasm2go/p72.Fn1666
func Fn1666(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1757 github.com/goccy/linuxwasm2go/p74.Fn1757
func Fn1757(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1807 github.com/goccy/linuxwasm2go/p96.Fn1807
func Fn1807(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p83.Fn1965
func Fn1965(*base.Module, int64, int64, int32) int32
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2138 github.com/goccy/linuxwasm2go/p64.Fn2138
func Fn2138(*base.Module, int64)
//go:linkname Fn2216 github.com/goccy/linuxwasm2go/p44.Fn2216
func Fn2216(*base.Module, int64)
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p112.Fn2348
func Fn2348(*base.Module, int64) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2368 github.com/goccy/linuxwasm2go/p106.Fn2368
func Fn2368(*base.Module, int32, int64) int32
//go:linkname Fn2460 github.com/goccy/linuxwasm2go/p86.Fn2460
func Fn2460(*base.Module, int64, int64)
//go:linkname Fn2476 github.com/goccy/linuxwasm2go/p52.Fn2476
func Fn2476(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2589 github.com/goccy/linuxwasm2go/p69.Fn2589
func Fn2589(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p72.Fn2601
func Fn2601(*base.Module, int64)
//go:linkname Fn2666 github.com/goccy/linuxwasm2go/p114.Fn2666
func Fn2666(*base.Module, int64) int32
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn2932 github.com/goccy/linuxwasm2go/p75.Fn2932
func Fn2932(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p65.Fn3087
func Fn3087(*base.Module, int64, int64, int32)
//go:linkname Fn3088 github.com/goccy/linuxwasm2go/p97.Fn3088
func Fn3088(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p113.Fn3185
func Fn3185(*base.Module, int32, int32, int64) int64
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
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3410 github.com/goccy/linuxwasm2go/p101.Fn3410
func Fn3410(*base.Module, int64, int64)
//go:linkname Fn3436 github.com/goccy/linuxwasm2go/p74.Fn3436
func Fn3436(*base.Module, int64)
//go:linkname Fn3470 github.com/goccy/linuxwasm2go/p97.Fn3470
func Fn3470(*base.Module, int64, int64)
//go:linkname Fn3484 github.com/goccy/linuxwasm2go/p88.Fn3484
func Fn3484(*base.Module, int64, int32, int32)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p101.Fn3531
func Fn3531(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3895 github.com/goccy/linuxwasm2go/p102.Fn3895
func Fn3895(*base.Module, int64, int64, int32) int32
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p73.Fn4037
func Fn4037(*base.Module, int64, int64, int64)
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p91.Fn4064
func Fn4064(*base.Module, int64, int64) int64
//go:linkname Fn4095 github.com/goccy/linuxwasm2go/p103.Fn4095
func Fn4095(*base.Module, int64, int32)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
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
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p100.Fn4681
func Fn4681(*base.Module, int64, int64, int32) int64
//go:linkname Fn4741 github.com/goccy/linuxwasm2go/p101.Fn4741
func Fn4741(*base.Module, int64)
//go:linkname Fn4742 github.com/goccy/linuxwasm2go/p113.Fn4742
func Fn4742(*base.Module, int64)
//go:linkname Fn4746 github.com/goccy/linuxwasm2go/p78.Fn4746
func Fn4746(*base.Module, int64)
//go:linkname Fn4750 github.com/goccy/linuxwasm2go/p73.Fn4750
func Fn4750(*base.Module, int64, int64)
//go:linkname Fn4756 github.com/goccy/linuxwasm2go/p46.Fn4756
func Fn4756(*base.Module, int64, int64, int32) int32
//go:linkname Fn4757 github.com/goccy/linuxwasm2go/p107.Fn4757
func Fn4757(*base.Module, int64) int64
//go:linkname Fn4777 github.com/goccy/linuxwasm2go/p77.Fn4777
func Fn4777(*base.Module, int64, int64)
//go:linkname Fn4936 github.com/goccy/linuxwasm2go/p68.Fn4936
func Fn4936(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn5866 github.com/goccy/linuxwasm2go/p108.Fn5866
func Fn5866(*base.Module, int64, int64) int32
//go:linkname Fn5936 github.com/goccy/linuxwasm2go/p104.Fn5936
func Fn5936(*base.Module, int64, int32, int64) int32
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p107.Fn5962
func Fn5962(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6174 github.com/goccy/linuxwasm2go/p58.Fn6174
func Fn6174(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6176 github.com/goccy/linuxwasm2go/p108.Fn6176
func Fn6176(*base.Module, int64)
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p104.Fn6452
func Fn6452(*base.Module, int64, int64)
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p80.Fn6453
func Fn6453(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6455 github.com/goccy/linuxwasm2go/p72.Fn6455
func Fn6455(*base.Module, int64, int32, int32) int32
//go:linkname Fn6460 github.com/goccy/linuxwasm2go/p62.Fn6460
func Fn6460(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn6466 github.com/goccy/linuxwasm2go/p103.Fn6466
func Fn6466(*base.Module, int64, int32, int64, int64)
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p113.Fn6472
func Fn6472(*base.Module, int64, int32) int32
//go:linkname Fn6594 github.com/goccy/linuxwasm2go/p77.Fn6594
func Fn6594(*base.Module, int64, int32) int32
//go:linkname Fn6599 github.com/goccy/linuxwasm2go/p46.Fn6599
func Fn6599(*base.Module, int64, int64, int32) int32
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p75.Fn6717
func Fn6717(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6720 github.com/goccy/linuxwasm2go/p91.Fn6720
func Fn6720(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn6721 github.com/goccy/linuxwasm2go/p91.Fn6721
func Fn6721(*base.Module, int64, int32)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7530 github.com/goccy/linuxwasm2go/p112.Fn7530
func Fn7530(*base.Module, int64, int64, int32) int32
//go:linkname Fn7583 github.com/goccy/linuxwasm2go/p112.Fn7583
func Fn7583(*base.Module, int32, int64) int32
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p112.Fn7584
func Fn7584(*base.Module, int64)
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p111.Fn7590
func Fn7590(*base.Module, int64, int64, int64) int32
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7805 github.com/goccy/linuxwasm2go/p106.Fn7805
func Fn7805(*base.Module, int64, int64) int64
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7809 github.com/goccy/linuxwasm2go/p95.Fn7809
func Fn7809(*base.Module, int64)
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p109.Fn7821
func Fn7821(*base.Module, int64) int32
//go:linkname Fn7843 github.com/goccy/linuxwasm2go/p99.Fn7843
func Fn7843(*base.Module, int64, int64, int32)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7878 github.com/goccy/linuxwasm2go/p110.Fn7878
func Fn7878(*base.Module, int64)
//go:linkname Fn7879 github.com/goccy/linuxwasm2go/p114.Fn7879
func Fn7879(*base.Module, int64)
//go:linkname Fn7974 github.com/goccy/linuxwasm2go/p40.Fn7974
func Fn7974(*base.Module, int64, int64, int64) int64
//go:linkname Fn7977 github.com/goccy/linuxwasm2go/p58.Fn7977
func Fn7977(*base.Module, int64, int64, int32) int32
//go:linkname Fn7979 github.com/goccy/linuxwasm2go/p56.Fn7979
func Fn7979(*base.Module, int64, int64, int32) int32
//go:linkname Fn7980 github.com/goccy/linuxwasm2go/p69.Fn7980
func Fn7980(*base.Module, int64, int64, int64) int32
//go:linkname Fn7995 github.com/goccy/linuxwasm2go/p104.Fn7995
func Fn7995(*base.Module, int64)
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8272 github.com/goccy/linuxwasm2go/p100.Fn8272
func Fn8272(*base.Module, int64, int64, int64) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p110.Fn8314
func Fn8314(*base.Module, int64) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8330 github.com/goccy/linuxwasm2go/p67.Fn8330
func Fn8330(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8395 github.com/goccy/linuxwasm2go/p70.Fn8395
func Fn8395(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8469 github.com/goccy/linuxwasm2go/p100.Fn8469
func Fn8469(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8503 github.com/goccy/linuxwasm2go/p49.Fn8503
func Fn8503(*base.Module, int64, int64) int32
//go:linkname Fn8672 github.com/goccy/linuxwasm2go/p114.Fn8672
func Fn8672(*base.Module, int64)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p97.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p113.Fn8723
func Fn8723(*base.Module, int64) int32
//go:linkname Fn8725 github.com/goccy/linuxwasm2go/p112.Fn8725
func Fn8725(*base.Module, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn8991 github.com/goccy/linuxwasm2go/p110.Fn8991
func Fn8991(*base.Module, int64) int64
//go:linkname Fn9067 github.com/goccy/linuxwasm2go/p75.Fn9067
func Fn9067(*base.Module, int64, int64, int64)
//go:linkname Fn9080 github.com/goccy/linuxwasm2go/p21.Fn9080
func Fn9080(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn9119 github.com/goccy/linuxwasm2go/p97.Fn9119
func Fn9119(*base.Module, int64, int64, int64)
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9192 github.com/goccy/linuxwasm2go/p67.Fn9192
func Fn9192(*base.Module, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9194 github.com/goccy/linuxwasm2go/p78.Fn9194
func Fn9194(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9938 github.com/goccy/linuxwasm2go/p74.Fn9938
func Fn9938(*base.Module, int64) int64
//go:linkname Fn10147 github.com/goccy/linuxwasm2go/p79.Fn10147
func Fn10147(*base.Module, int64, int32, int32) int32
//go:linkname Fn10152 github.com/goccy/linuxwasm2go/p96.Fn10152
func Fn10152(*base.Module, int64)
//go:linkname Fn10995 github.com/goccy/linuxwasm2go/p25.Fn10995
func Fn10995(*base.Module, int64) int32
//go:linkname Fn10997 github.com/goccy/linuxwasm2go/p89.Fn10997
func Fn10997(*base.Module, int64) int32
//go:linkname Fn11309 github.com/goccy/linuxwasm2go/p109.Fn11309
func Fn11309(*base.Module, int64, int32)
//go:linkname Fn11382 github.com/goccy/linuxwasm2go/p114.Fn11382
func Fn11382(*base.Module, int32, int64)
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11482 github.com/goccy/linuxwasm2go/p78.Fn11482
func Fn11482(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn11483 github.com/goccy/linuxwasm2go/p73.Fn11483
func Fn11483(*base.Module, int64, int64, int64) int32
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
//go:linkname Fn11548 github.com/goccy/linuxwasm2go/p44.Fn11548
func Fn11548(*base.Module, int64, int64, int32)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11571 github.com/goccy/linuxwasm2go/p111.Fn11571
func Fn11571(*base.Module, int64, int32)
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11620 github.com/goccy/linuxwasm2go/p95.Fn11620
func Fn11620(*base.Module, int64, int64, int32)
//go:linkname Fn11703 github.com/goccy/linuxwasm2go/p114.Fn11703
func Fn11703(*base.Module)
//go:linkname Fn11724 github.com/goccy/linuxwasm2go/p107.Fn11724
func Fn11724(*base.Module, int64, int64) int32
//go:linkname Fn11751 github.com/goccy/linuxwasm2go/p69.Fn11751
func Fn11751(*base.Module, int64, int32) int32
//go:linkname Fn11766 github.com/goccy/linuxwasm2go/p80.Fn11766
func Fn11766(*base.Module, int64) int32
//go:linkname Fn11794 github.com/goccy/linuxwasm2go/p71.Fn11794
func Fn11794(*base.Module, int64, int64, int64)
//go:linkname Fn11797 github.com/goccy/linuxwasm2go/p92.Fn11797
func Fn11797(*base.Module, int64)
//go:linkname Fn11800 github.com/goccy/linuxwasm2go/p72.Fn11800
func Fn11800(*base.Module, int64)
//go:linkname Fn11838 github.com/goccy/linuxwasm2go/p29.Fn11838
func Fn11838(*base.Module, int64, int32, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p77.Fn11912
func Fn11912(*base.Module, int64)
//go:linkname Fn11930 github.com/goccy/linuxwasm2go/p88.Fn11930
func Fn11930(*base.Module, int64)
//go:linkname Fn11951 github.com/goccy/linuxwasm2go/p73.Fn11951
func Fn11951(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12032 github.com/goccy/linuxwasm2go/p114.Fn12032
func Fn12032(*base.Module) int32
//go:linkname Fn12039 github.com/goccy/linuxwasm2go/p79.Fn12039
func Fn12039(*base.Module, int64)
//go:linkname Fn12271 github.com/goccy/linuxwasm2go/p100.Fn12271
func Fn12271(*base.Module, int64)
//go:linkname Fn12272 github.com/goccy/linuxwasm2go/p112.Fn12272
func Fn12272(*base.Module, int64)
//go:linkname Fn12273 github.com/goccy/linuxwasm2go/p103.Fn12273
func Fn12273(*base.Module, int64, int64, int32) int32
//go:linkname Fn12277 github.com/goccy/linuxwasm2go/p113.Fn12277
func Fn12277(*base.Module, int64) int32
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p75.Fn12335
func Fn12335(*base.Module, int64, int32, int32) int32
//go:linkname Fn12462 github.com/goccy/linuxwasm2go/p85.Fn12462
func Fn12462(*base.Module, int64)
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12584 github.com/goccy/linuxwasm2go/p98.Fn12584
func Fn12584(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p110.Fn12590
func Fn12590(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn12597 github.com/goccy/linuxwasm2go/p107.Fn12597
func Fn12597(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn12627 github.com/goccy/linuxwasm2go/p108.Fn12627
func Fn12627(*base.Module, int64, int32, int32, int64, int32, int32) int64
//go:linkname Fn12719 github.com/goccy/linuxwasm2go/p109.Fn12719
func Fn12719(*base.Module, int64)
//go:linkname Fn12720 github.com/goccy/linuxwasm2go/p102.Fn12720
func Fn12720(*base.Module, int64)
//go:linkname Fn12722 github.com/goccy/linuxwasm2go/p82.Fn12722
func Fn12722(*base.Module, int64) int32
//go:linkname Fn12769 github.com/goccy/linuxwasm2go/p111.Fn12769
func Fn12769(*base.Module, int64)
//go:linkname Fn12907 github.com/goccy/linuxwasm2go/p98.Fn12907
func Fn12907(*base.Module, int64, int64)
//go:linkname Fn12996 github.com/goccy/linuxwasm2go/p72.Fn12996
func Fn12996(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn13487 github.com/goccy/linuxwasm2go/p60.Fn13487
func Fn13487(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13848 github.com/goccy/linuxwasm2go/p64.Fn13848
func Fn13848(*base.Module, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14180 github.com/goccy/linuxwasm2go/p75.Fn14180
func Fn14180(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn14739 github.com/goccy/linuxwasm2go/p109.Fn14739
func Fn14739(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn14760 github.com/goccy/linuxwasm2go/p45.Fn14760
func Fn14760(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn14981 github.com/goccy/linuxwasm2go/p72.Fn14981
func Fn14981(*base.Module, int64) int32
//go:linkname Fn14983 github.com/goccy/linuxwasm2go/p96.Fn14983
func Fn14983(*base.Module, int64) int32
//go:linkname Fn15201 github.com/goccy/linuxwasm2go/p115.Fn15201
func Fn15201(*base.Module, int64) int32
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
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15726 github.com/goccy/linuxwasm2go/p101.Fn15726
func Fn15726(*base.Module, int64, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15833 github.com/goccy/linuxwasm2go/p61.Fn15833
func Fn15833(*base.Module, int64, int64, int64)
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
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
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15912 github.com/goccy/linuxwasm2go/p91.Fn15912
func Fn15912(*base.Module, int64)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
