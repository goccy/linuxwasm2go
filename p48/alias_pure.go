//go:build !(linux || darwin) || !arm64 && !amd64

package p48

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn157 github.com/goccy/linuxwasm2go/p113.Fn157
func Fn157(*base.Module, int32, int32)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn246 github.com/goccy/linuxwasm2go/p97.Fn246
func Fn246(*base.Module, int32, int64, int64) int64
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn318 github.com/goccy/linuxwasm2go/p114.Fn318
func Fn318(*base.Module) int32
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p108.Fn424
func Fn424(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn433 github.com/goccy/linuxwasm2go/p113.Fn433
func Fn433(*base.Module, int64, int32) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p46.Fn567
func Fn567(*base.Module, int32, int64, int64)
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn683 github.com/goccy/linuxwasm2go/p114.Fn683
func Fn683(*base.Module, int64) int64
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p114.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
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
//go:linkname Fn949 github.com/goccy/linuxwasm2go/p20.Fn949
func Fn949(*base.Module, int32)
//go:linkname Fn1006 github.com/goccy/linuxwasm2go/p80.Fn1006
func Fn1006(*base.Module, int64) int32
//go:linkname Fn1025 github.com/goccy/linuxwasm2go/p29.Fn1025
func Fn1025(*base.Module, int64, int64, int32)
//go:linkname Fn1045 github.com/goccy/linuxwasm2go/p66.Fn1045
func Fn1045(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p108.Fn1187
func Fn1187(*base.Module)
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p108.Fn1221
func Fn1221(*base.Module, int64, int64, int32)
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
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1325 github.com/goccy/linuxwasm2go/p112.Fn1325
func Fn1325(*base.Module, int64)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p109.Fn1326
func Fn1326(*base.Module, int64) int32
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p108.Fn1332
func Fn1332(*base.Module, int64, int64) int32
//go:linkname Fn1334 github.com/goccy/linuxwasm2go/p108.Fn1334
func Fn1334(*base.Module, int64, int64) int32
//go:linkname Fn1337 github.com/goccy/linuxwasm2go/p113.Fn1337
func Fn1337(*base.Module) int32
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p102.Fn1338
func Fn1338(*base.Module)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1343 github.com/goccy/linuxwasm2go/p106.Fn1343
func Fn1343(*base.Module, int64) int32
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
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
//go:linkname Fn1430 github.com/goccy/linuxwasm2go/p76.Fn1430
func Fn1430(*base.Module, int64)
//go:linkname Fn1435 github.com/goccy/linuxwasm2go/p106.Fn1435
func Fn1435(*base.Module)
//go:linkname Fn1447 github.com/goccy/linuxwasm2go/p108.Fn1447
func Fn1447(*base.Module, int32, int64)
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p112.Fn1452
func Fn1452(*base.Module)
//go:linkname Fn1453 github.com/goccy/linuxwasm2go/p112.Fn1453
func Fn1453(*base.Module)
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p111.Fn1454
func Fn1454(*base.Module) int32
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1467 github.com/goccy/linuxwasm2go/p97.Fn1467
func Fn1467(*base.Module)
//go:linkname Fn1482 github.com/goccy/linuxwasm2go/p113.Fn1482
func Fn1482(*base.Module, int64, int64, int64) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1789 github.com/goccy/linuxwasm2go/p94.Fn1789
func Fn1789(*base.Module, int64)
//go:linkname Fn1855 github.com/goccy/linuxwasm2go/p78.Fn1855
func Fn1855(*base.Module, int64, int64, int64)
//go:linkname Fn1856 github.com/goccy/linuxwasm2go/p53.Fn1856
func Fn1856(*base.Module, int64, int32, int64)
//go:linkname Fn1857 github.com/goccy/linuxwasm2go/p76.Fn1857
func Fn1857(*base.Module, int64, int64, int32)
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p114.Fn1971
func Fn1971(*base.Module, int32) int64
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p112.Fn2348
func Fn2348(*base.Module, int64) int32
//go:linkname Fn2349 github.com/goccy/linuxwasm2go/p107.Fn2349
func Fn2349(*base.Module, int64) int64
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p109.Fn2400
func Fn2400(*base.Module, int64)
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2484 github.com/goccy/linuxwasm2go/p39.Fn2484
func Fn2484(*base.Module, int64)
//go:linkname Fn2485 github.com/goccy/linuxwasm2go/p114.Fn2485
func Fn2485(*base.Module, int64)
//go:linkname Fn2490 github.com/goccy/linuxwasm2go/p114.Fn2490
func Fn2490(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn2563 github.com/goccy/linuxwasm2go/p78.Fn2563
func Fn2563(*base.Module, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2573 github.com/goccy/linuxwasm2go/p78.Fn2573
func Fn2573(*base.Module, int64, int32)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2622 github.com/goccy/linuxwasm2go/p115.Fn2622
func Fn2622(*base.Module, int64, int64)
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2776 github.com/goccy/linuxwasm2go/p101.Fn2776
func Fn2776(*base.Module, int64, int32, int64)
//go:linkname Fn2781 github.com/goccy/linuxwasm2go/p103.Fn2781
func Fn2781(*base.Module, int64)
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2847 github.com/goccy/linuxwasm2go/p16.Fn2847
func Fn2847(*base.Module, int32, int32) int64
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p80.Fn2853
func Fn2853(*base.Module, int64, int32)
//go:linkname Fn2861 github.com/goccy/linuxwasm2go/p51.Fn2861
func Fn2861(*base.Module, int32)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2909 github.com/goccy/linuxwasm2go/p29.Fn2909
func Fn2909(*base.Module, int32, int64, int32)
//go:linkname Fn2954 github.com/goccy/linuxwasm2go/p49.Fn2954
func Fn2954(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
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
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3279 github.com/goccy/linuxwasm2go/p42.Fn3279
func Fn3279(*base.Module, int64, int64, int64)
//go:linkname Fn3454 github.com/goccy/linuxwasm2go/p91.Fn3454
func Fn3454(*base.Module, int64)
//go:linkname Fn3465 github.com/goccy/linuxwasm2go/p44.Fn3465
func Fn3465(*base.Module, int64, int64, int64, int64, int32, int32, int64) int32
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3495 github.com/goccy/linuxwasm2go/p103.Fn3495
func Fn3495(*base.Module, int64) int64
//go:linkname Fn3497 github.com/goccy/linuxwasm2go/p104.Fn3497
func Fn3497(*base.Module, int64, int32, int32, int64)
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p91.Fn3514
func Fn3514(*base.Module, int64, int32)
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p80.Fn3517
func Fn3517(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3672 github.com/goccy/linuxwasm2go/p109.Fn3672
func Fn3672(*base.Module, int64, int32, int64) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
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
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4338 github.com/goccy/linuxwasm2go/p98.Fn4338
func Fn4338(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p82.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4457 github.com/goccy/linuxwasm2go/p109.Fn4457
func Fn4457(*base.Module, int64) int32
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4662 github.com/goccy/linuxwasm2go/p110.Fn4662
func Fn4662(*base.Module, int64, int32)
//go:linkname Fn4665 github.com/goccy/linuxwasm2go/p100.Fn4665
func Fn4665(*base.Module, int64, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p63.Fn4669
func Fn4669(*base.Module, int64, int64, int32) int64
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p114.Fn4683
func Fn4683(*base.Module)
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn5161 github.com/goccy/linuxwasm2go/p101.Fn5161
func Fn5161(*base.Module, int64, int64, int64, int32, int64, int64, int64) int32
//go:linkname Fn5520 github.com/goccy/linuxwasm2go/p82.Fn5520
func Fn5520(*base.Module, int64)
//go:linkname Fn5542 github.com/goccy/linuxwasm2go/p108.Fn5542
func Fn5542(*base.Module, int64)
//go:linkname Fn5546 github.com/goccy/linuxwasm2go/p92.Fn5546
func Fn5546(*base.Module, int64, int64) int32
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p105.Fn5552
func Fn5552(*base.Module, int64)
//go:linkname Fn5557 github.com/goccy/linuxwasm2go/p98.Fn5557
func Fn5557(*base.Module, int64) int64
//go:linkname Fn5562 github.com/goccy/linuxwasm2go/p100.Fn5562
func Fn5562(*base.Module, int64)
//go:linkname Fn5585 github.com/goccy/linuxwasm2go/p100.Fn5585
func Fn5585(*base.Module, int64, int32, int64) int64
//go:linkname Fn5586 github.com/goccy/linuxwasm2go/p109.Fn5586
func Fn5586(*base.Module, int64, int32) int64
//go:linkname Fn5587 github.com/goccy/linuxwasm2go/p40.Fn5587
func Fn5587(*base.Module, int64, int32, int32) int64
//go:linkname Fn5591 github.com/goccy/linuxwasm2go/p106.Fn5591
func Fn5591(*base.Module, int64, int32, int64) int32
//go:linkname Fn5609 github.com/goccy/linuxwasm2go/p73.Fn5609
func Fn5609(*base.Module, int64, int32, int64, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p70.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5825 github.com/goccy/linuxwasm2go/p61.Fn5825
func Fn5825(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn5839 github.com/goccy/linuxwasm2go/p77.Fn5839
func Fn5839(*base.Module, int64, int64, int64)
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p60.Fn5874
func Fn5874(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn5935 github.com/goccy/linuxwasm2go/p106.Fn5935
func Fn5935(*base.Module, int64, int32, int64)
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p89.Fn5958
func Fn5958(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6028 github.com/goccy/linuxwasm2go/p73.Fn6028
func Fn6028(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6038 github.com/goccy/linuxwasm2go/p80.Fn6038
func Fn6038(*base.Module, int64, int64, int32) int32
//go:linkname Fn6098 github.com/goccy/linuxwasm2go/p33.Fn6098
func Fn6098(*base.Module, int64, int64) int32
//go:linkname Fn6101 github.com/goccy/linuxwasm2go/p82.Fn6101
func Fn6101(*base.Module, int64)
//go:linkname Fn6102 github.com/goccy/linuxwasm2go/p101.Fn6102
func Fn6102(*base.Module, int64, int32, int32) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6132 github.com/goccy/linuxwasm2go/p101.Fn6132
func Fn6132(*base.Module, int64, int32)
//go:linkname Fn6254 github.com/goccy/linuxwasm2go/p55.Fn6254
func Fn6254(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6258 github.com/goccy/linuxwasm2go/p79.Fn6258
func Fn6258(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6280 github.com/goccy/linuxwasm2go/p60.Fn6280
func Fn6280(*base.Module, int64, int32)
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7768 github.com/goccy/linuxwasm2go/p87.Fn7768
func Fn7768(*base.Module, int64, int32) int32
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7812 github.com/goccy/linuxwasm2go/p89.Fn7812
func Fn7812(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn8146 github.com/goccy/linuxwasm2go/p102.Fn8146
func Fn8146(*base.Module, int64, int32)
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p24.Fn8215
func Fn8215(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8250 github.com/goccy/linuxwasm2go/p44.Fn8250
func Fn8250(*base.Module, int64, int64) int64
//go:linkname Fn8253 github.com/goccy/linuxwasm2go/p105.Fn8253
func Fn8253(*base.Module, int64, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p107.Fn8254
func Fn8254(*base.Module, int64, int64)
//go:linkname Fn8255 github.com/goccy/linuxwasm2go/p103.Fn8255
func Fn8255(*base.Module, int64, int64)
//go:linkname Fn8265 github.com/goccy/linuxwasm2go/p80.Fn8265
func Fn8265(*base.Module, int32, int64, int64, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8325 github.com/goccy/linuxwasm2go/p113.Fn8325
func Fn8325(*base.Module, int64, int32)
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8383 github.com/goccy/linuxwasm2go/p85.Fn8383
func Fn8383(*base.Module, int64, int64, int64) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8959 github.com/goccy/linuxwasm2go/p90.Fn8959
func Fn8959(*base.Module, int64) int64
//go:linkname Fn8961 github.com/goccy/linuxwasm2go/p113.Fn8961
func Fn8961(*base.Module, int64)
//go:linkname Fn8962 github.com/goccy/linuxwasm2go/p103.Fn8962
func Fn8962(*base.Module, int64)
//go:linkname Fn8963 github.com/goccy/linuxwasm2go/p84.Fn8963
func Fn8963(*base.Module, int64, int64) int64
//go:linkname Fn8967 github.com/goccy/linuxwasm2go/p72.Fn8967
func Fn8967(*base.Module, int64, int64) int64
//go:linkname Fn8972 github.com/goccy/linuxwasm2go/p29.Fn8972
func Fn8972(*base.Module, int64) int32
//go:linkname Fn8982 github.com/goccy/linuxwasm2go/p22.Fn8982
func Fn8982(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn8991 github.com/goccy/linuxwasm2go/p110.Fn8991
func Fn8991(*base.Module, int64) int64
//go:linkname Fn9015 github.com/goccy/linuxwasm2go/p96.Fn9015
func Fn9015(*base.Module, int64) int64
//go:linkname Fn9016 github.com/goccy/linuxwasm2go/p114.Fn9016
func Fn9016(*base.Module, int64, int64)
//go:linkname Fn9017 github.com/goccy/linuxwasm2go/p105.Fn9017
func Fn9017(*base.Module, int64)
//go:linkname Fn9080 github.com/goccy/linuxwasm2go/p21.Fn9080
func Fn9080(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn9081 github.com/goccy/linuxwasm2go/p81.Fn9081
func Fn9081(*base.Module, int64, int64, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9192 github.com/goccy/linuxwasm2go/p67.Fn9192
func Fn9192(*base.Module, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9194 github.com/goccy/linuxwasm2go/p78.Fn9194
func Fn9194(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9209 github.com/goccy/linuxwasm2go/p101.Fn9209
func Fn9209(*base.Module, int64, int64) int32
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9274 github.com/goccy/linuxwasm2go/p79.Fn9274
func Fn9274(*base.Module, int64, int64, int64) int32
//go:linkname Fn9966 github.com/goccy/linuxwasm2go/p103.Fn9966
func Fn9966(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9967 github.com/goccy/linuxwasm2go/p95.Fn9967
func Fn9967(*base.Module, int64)
//go:linkname Fn9970 github.com/goccy/linuxwasm2go/p95.Fn9970
func Fn9970(*base.Module, int64, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn9996 github.com/goccy/linuxwasm2go/p83.Fn9996
func Fn9996(*base.Module, int64) int64
//go:linkname Fn10109 github.com/goccy/linuxwasm2go/p92.Fn10109
func Fn10109(*base.Module, int64, int64) int32
//go:linkname Fn10313 github.com/goccy/linuxwasm2go/p82.Fn10313
func Fn10313(*base.Module, int64)
//go:linkname Fn10525 github.com/goccy/linuxwasm2go/p98.Fn10525
func Fn10525(*base.Module, int64)
//go:linkname Fn11385 github.com/goccy/linuxwasm2go/p54.Fn11385
func Fn11385(*base.Module, int64, int64, int64)
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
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
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11559 github.com/goccy/linuxwasm2go/p54.Fn11559
func Fn11559(*base.Module, int64, int32) int32
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11561 github.com/goccy/linuxwasm2go/p52.Fn11561
func Fn11561(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11569 github.com/goccy/linuxwasm2go/p107.Fn11569
func Fn11569(*base.Module, int64, int32) int64
//go:linkname Fn11604 github.com/goccy/linuxwasm2go/p100.Fn11604
func Fn11604(*base.Module, int64) int64
//go:linkname Fn11605 github.com/goccy/linuxwasm2go/p36.Fn11605
func Fn11605(*base.Module, int64, int64, int64, int32)
//go:linkname Fn11620 github.com/goccy/linuxwasm2go/p95.Fn11620
func Fn11620(*base.Module, int64, int64, int32)
//go:linkname Fn11621 github.com/goccy/linuxwasm2go/p94.Fn11621
func Fn11621(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn11624 github.com/goccy/linuxwasm2go/p96.Fn11624
func Fn11624(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn11627 github.com/goccy/linuxwasm2go/p79.Fn11627
func Fn11627(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn11628 github.com/goccy/linuxwasm2go/p114.Fn11628
func Fn11628(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11639 github.com/goccy/linuxwasm2go/p83.Fn11639
func Fn11639(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p11.Fn11681
func Fn11681(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11682 github.com/goccy/linuxwasm2go/p93.Fn11682
func Fn11682(*base.Module, int64) int32
//go:linkname Fn11723 github.com/goccy/linuxwasm2go/p83.Fn11723
func Fn11723(*base.Module, int64, int64, int64)
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12290 github.com/goccy/linuxwasm2go/p44.Fn12290
func Fn12290(*base.Module, int64, int64) int32
//go:linkname Fn12460 github.com/goccy/linuxwasm2go/p90.Fn12460
func Fn12460(*base.Module, int64, int64)
//go:linkname Fn12681 github.com/goccy/linuxwasm2go/p113.Fn12681
func Fn12681(*base.Module, int64)
//go:linkname Fn13424 github.com/goccy/linuxwasm2go/p97.Fn13424
func Fn13424(*base.Module, int64)
//go:linkname Fn13955 github.com/goccy/linuxwasm2go/p92.Fn13955
func Fn13955(*base.Module, int64, int32, int32) int32
//go:linkname Fn14102 github.com/goccy/linuxwasm2go/p53.Fn14102
func Fn14102(*base.Module, int64, int64, int64)
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14215 github.com/goccy/linuxwasm2go/p78.Fn14215
func Fn14215(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14383 github.com/goccy/linuxwasm2go/p107.Fn14383
func Fn14383(*base.Module, int64, int64) int32
//go:linkname Fn15201 github.com/goccy/linuxwasm2go/p115.Fn15201
func Fn15201(*base.Module, int64) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15328 github.com/goccy/linuxwasm2go/p42.Fn15328
func Fn15328(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15364 github.com/goccy/linuxwasm2go/p80.Fn15364
func Fn15364(*base.Module, int64) int32
//go:linkname Fn15365 github.com/goccy/linuxwasm2go/p54.Fn15365
func Fn15365(*base.Module, int64, int64) int32
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15726 github.com/goccy/linuxwasm2go/p101.Fn15726
func Fn15726(*base.Module, int64, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15833 github.com/goccy/linuxwasm2go/p61.Fn15833
func Fn15833(*base.Module, int64, int64, int64)
//go:linkname Fn15851 github.com/goccy/linuxwasm2go/p87.Fn15851
func Fn15851(*base.Module, int32) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15934 github.com/goccy/linuxwasm2go/p114.Fn15934
func Fn15934(*base.Module, int64)
