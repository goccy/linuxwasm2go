//go:build !(linux || darwin) || !arm64 && !amd64

package p20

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
//go:linkname Fn195 github.com/goccy/linuxwasm2go/p111.Fn195
func Fn195(*base.Module, int64, int64)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn269 github.com/goccy/linuxwasm2go/p111.Fn269
func Fn269(*base.Module, int64)
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn620 github.com/goccy/linuxwasm2go/p89.Fn620
func Fn620(*base.Module, int64, int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn940 github.com/goccy/linuxwasm2go/p102.Fn940
func Fn940(*base.Module, int64) int64
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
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
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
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
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2097 github.com/goccy/linuxwasm2go/p72.Fn2097
func Fn2097(*base.Module, int64) int32
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p51.Fn2098
func Fn2098(*base.Module, int64, int32)
//go:linkname Fn2367 github.com/goccy/linuxwasm2go/p110.Fn2367
func Fn2367(*base.Module, int64, int64)
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2675 github.com/goccy/linuxwasm2go/p41.Fn2675
func Fn2675(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p37.Fn2948
func Fn2948(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn3009 github.com/goccy/linuxwasm2go/p100.Fn3009
func Fn3009(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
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
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p87.Fn3382
func Fn3382(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3391 github.com/goccy/linuxwasm2go/p61.Fn3391
func Fn3391(*base.Module, int64, int64) int64
//go:linkname Fn3406 github.com/goccy/linuxwasm2go/p80.Fn3406
func Fn3406(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3675 github.com/goccy/linuxwasm2go/p80.Fn3675
func Fn3675(*base.Module, int64, int64) int32
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3694 github.com/goccy/linuxwasm2go/p113.Fn3694
func Fn3694(*base.Module, int64, int64, int32) int64
//go:linkname Fn3702 github.com/goccy/linuxwasm2go/p75.Fn3702
func Fn3702(*base.Module, int64, int64, int64) int64
//go:linkname Fn3703 github.com/goccy/linuxwasm2go/p109.Fn3703
func Fn3703(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p95.Fn3941
func Fn3941(*base.Module, int32, int64, int64) int64
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn4512 github.com/goccy/linuxwasm2go/p88.Fn4512
func Fn4512(*base.Module, int64, int64, int32) int64
//go:linkname Fn5021 github.com/goccy/linuxwasm2go/p104.Fn5021
func Fn5021(*base.Module, int64, int64, int32) int32
//go:linkname Fn5022 github.com/goccy/linuxwasm2go/p88.Fn5022
func Fn5022(*base.Module, int64, int64) int32
//go:linkname Fn5023 github.com/goccy/linuxwasm2go/p113.Fn5023
func Fn5023(*base.Module, int64) int32
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p56.Fn5413
func Fn5413(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5427 github.com/goccy/linuxwasm2go/p41.Fn5427
func Fn5427(*base.Module, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7524 github.com/goccy/linuxwasm2go/p87.Fn7524
func Fn7524(*base.Module, int64, int64) int32
//go:linkname Fn7732 github.com/goccy/linuxwasm2go/p10.Fn7732
func Fn7732(*base.Module, int64, int64, int64)
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8249 github.com/goccy/linuxwasm2go/p100.Fn8249
func Fn8249(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8253 github.com/goccy/linuxwasm2go/p105.Fn8253
func Fn8253(*base.Module, int64, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p107.Fn8254
func Fn8254(*base.Module, int64, int64)
//go:linkname Fn8255 github.com/goccy/linuxwasm2go/p103.Fn8255
func Fn8255(*base.Module, int64, int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p99.Fn8285
func Fn8285(*base.Module, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8610 github.com/goccy/linuxwasm2go/p106.Fn8610
func Fn8610(*base.Module, int64)
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p68.Fn8653
func Fn8653(*base.Module, int64) int64
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p101.Fn8662
func Fn8662(*base.Module, int64, int32, int32) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p81.Fn8663
func Fn8663(*base.Module, int64, int32, int32)
//go:linkname Fn8666 github.com/goccy/linuxwasm2go/p68.Fn8666
func Fn8666(*base.Module, int64, int32)
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p83.Fn8667
func Fn8667(*base.Module, int64, int32, int32)
//go:linkname Fn8668 github.com/goccy/linuxwasm2go/p107.Fn8668
func Fn8668(*base.Module, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11482 github.com/goccy/linuxwasm2go/p78.Fn11482
func Fn11482(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn11483 github.com/goccy/linuxwasm2go/p73.Fn11483
func Fn11483(*base.Module, int64, int64, int64) int32
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11581 github.com/goccy/linuxwasm2go/p78.Fn11581
func Fn11581(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11630 github.com/goccy/linuxwasm2go/p83.Fn11630
func Fn11630(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11720 github.com/goccy/linuxwasm2go/p50.Fn11720
func Fn11720(*base.Module, int64, int64) int32
//go:linkname Fn11814 github.com/goccy/linuxwasm2go/p76.Fn11814
func Fn11814(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn11817 github.com/goccy/linuxwasm2go/p59.Fn11817
func Fn11817(*base.Module, int64, int32, int64) int32
//go:linkname Fn11819 github.com/goccy/linuxwasm2go/p79.Fn11819
func Fn11819(*base.Module, int64, int32, int64) int32
//go:linkname Fn11821 github.com/goccy/linuxwasm2go/p83.Fn11821
func Fn11821(*base.Module, int64, int64) int32
//go:linkname Fn11824 github.com/goccy/linuxwasm2go/p84.Fn11824
func Fn11824(*base.Module, int64, int64, int64) int32
//go:linkname Fn11826 github.com/goccy/linuxwasm2go/p113.Fn11826
func Fn11826(*base.Module, int64, int32) int32
//go:linkname Fn11830 github.com/goccy/linuxwasm2go/p89.Fn11830
func Fn11830(*base.Module, int64, int32) int32
//go:linkname Fn11833 github.com/goccy/linuxwasm2go/p89.Fn11833
func Fn11833(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn11850 github.com/goccy/linuxwasm2go/p27.Fn11850
func Fn11850(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn11890 github.com/goccy/linuxwasm2go/p55.Fn11890
func Fn11890(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11983 github.com/goccy/linuxwasm2go/p73.Fn11983
func Fn11983(*base.Module, int64, int64, int64) int32
//go:linkname Fn11987 github.com/goccy/linuxwasm2go/p111.Fn11987
func Fn11987(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12028 github.com/goccy/linuxwasm2go/p95.Fn12028
func Fn12028(*base.Module, int64, int32, int64) int32
//go:linkname Fn13542 github.com/goccy/linuxwasm2go/p69.Fn13542
func Fn13542(*base.Module, int64, int64, int64) int32
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn13575 github.com/goccy/linuxwasm2go/p92.Fn13575
func Fn13575(*base.Module, int64, int64, int64)
//go:linkname Fn13639 github.com/goccy/linuxwasm2go/p58.Fn13639
func Fn13639(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn13675 github.com/goccy/linuxwasm2go/p58.Fn13675
func Fn13675(*base.Module, int64)
//go:linkname Fn13805 github.com/goccy/linuxwasm2go/p71.Fn13805
func Fn13805(*base.Module, int64, int64)
//go:linkname Fn14389 github.com/goccy/linuxwasm2go/p57.Fn14389
func Fn14389(*base.Module, int64, int64) int32
//go:linkname Fn14390 github.com/goccy/linuxwasm2go/p91.Fn14390
func Fn14390(*base.Module, int64, int64)
//go:linkname Fn14392 github.com/goccy/linuxwasm2go/p70.Fn14392
func Fn14392(*base.Module, int64, int64) int32
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15820 github.com/goccy/linuxwasm2go/p92.Fn15820
func Fn15820(*base.Module, int64, int64)
//go:linkname Fn15821 github.com/goccy/linuxwasm2go/p104.Fn15821
func Fn15821(*base.Module, int64, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15935 github.com/goccy/linuxwasm2go/p109.Fn15935
func Fn15935(*base.Module, int64, int64, int64, int64, int64)
