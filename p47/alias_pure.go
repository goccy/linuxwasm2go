//go:build !(linux || darwin) || !arm64 && !amd64

package p47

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
//go:linkname Fn211 github.com/goccy/linuxwasm2go/p34.Fn211
func Fn211(*base.Module, int32)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn244 github.com/goccy/linuxwasm2go/p112.Fn244
func Fn244(*base.Module) int64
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
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn382 github.com/goccy/linuxwasm2go/p110.Fn382
func Fn382(*base.Module, int64)
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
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
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p79.Fn574
func Fn574(*base.Module, int64, int32, int64) int32
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p51.Fn584
func Fn584(*base.Module, int64)
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn591 github.com/goccy/linuxwasm2go/p112.Fn591
func Fn591(*base.Module, int64)
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p89.Fn781
func Fn781(*base.Module, int64)
//go:linkname Fn784 github.com/goccy/linuxwasm2go/p21.Fn784
func Fn784(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn798 github.com/goccy/linuxwasm2go/p110.Fn798
func Fn798(*base.Module, int64)
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn897 github.com/goccy/linuxwasm2go/p112.Fn897
func Fn897(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1006 github.com/goccy/linuxwasm2go/p80.Fn1006
func Fn1006(*base.Module, int64) int32
//go:linkname Fn1007 github.com/goccy/linuxwasm2go/p91.Fn1007
func Fn1007(*base.Module, int64, int64) int32
//go:linkname Fn1013 github.com/goccy/linuxwasm2go/p52.Fn1013
func Fn1013(*base.Module, int64, int32) int64
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p56.Fn1014
func Fn1014(*base.Module, int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p13.Fn1015
func Fn1015(*base.Module, int32, int64, int64, int32, int64) int32
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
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
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p112.Fn1229
func Fn1229(*base.Module, int64, int64)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1276 github.com/goccy/linuxwasm2go/p90.Fn1276
func Fn1276(*base.Module, int64, int32, int32)
//go:linkname Fn1282 github.com/goccy/linuxwasm2go/p112.Fn1282
func Fn1282(*base.Module, int64) int64
//go:linkname Fn1283 github.com/goccy/linuxwasm2go/p112.Fn1283
func Fn1283(*base.Module, int64, int64)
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
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p114.Fn1371
func Fn1371(*base.Module, int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p114.Fn1374
func Fn1374(*base.Module, int64, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1559 github.com/goccy/linuxwasm2go/p114.Fn1559
func Fn1559(*base.Module, int64)
//go:linkname Fn1560 github.com/goccy/linuxwasm2go/p90.Fn1560
func Fn1560(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p101.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1569 github.com/goccy/linuxwasm2go/p56.Fn1569
func Fn1569(*base.Module, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1686 github.com/goccy/linuxwasm2go/p81.Fn1686
func Fn1686(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p111.Fn1728
func Fn1728(*base.Module, int64) int32
//go:linkname Fn1747 github.com/goccy/linuxwasm2go/p110.Fn1747
func Fn1747(*base.Module, int32) int64
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1792 github.com/goccy/linuxwasm2go/p89.Fn1792
func Fn1792(*base.Module)
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p58.Fn1794
func Fn1794(*base.Module, int32)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2018 github.com/goccy/linuxwasm2go/p109.Fn2018
func Fn2018(*base.Module, int64)
//go:linkname Fn2094 github.com/goccy/linuxwasm2go/p64.Fn2094
func Fn2094(*base.Module, int64) int32
//go:linkname Fn2096 github.com/goccy/linuxwasm2go/p20.Fn2096
func Fn2096(*base.Module, int64, int32) int32
//go:linkname Fn2216 github.com/goccy/linuxwasm2go/p44.Fn2216
func Fn2216(*base.Module, int64)
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p106.Fn2221
func Fn2221(*base.Module, int64)
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p108.Fn2318
func Fn2318(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p109.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p33.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p72.Fn2601
func Fn2601(*base.Module, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2632 github.com/goccy/linuxwasm2go/p85.Fn2632
func Fn2632(*base.Module, int64, int64, int64)
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2784 github.com/goccy/linuxwasm2go/p82.Fn2784
func Fn2784(*base.Module, int64, int32) int32
//go:linkname Fn2812 github.com/goccy/linuxwasm2go/p111.Fn2812
func Fn2812(*base.Module, int32) int64
//go:linkname Fn2813 github.com/goccy/linuxwasm2go/p92.Fn2813
func Fn2813(*base.Module, int64, int64, int64) int32
//go:linkname Fn2815 github.com/goccy/linuxwasm2go/p104.Fn2815
func Fn2815(*base.Module, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2896 github.com/goccy/linuxwasm2go/p27.Fn2896
func Fn2896(*base.Module, int64, int64) int32
//go:linkname Fn2904 github.com/goccy/linuxwasm2go/p79.Fn2904
func Fn2904(*base.Module, int64, int32) int32
//go:linkname Fn2910 github.com/goccy/linuxwasm2go/p99.Fn2910
func Fn2910(*base.Module, int64, int64)
//go:linkname Fn2912 github.com/goccy/linuxwasm2go/p65.Fn2912
func Fn2912(*base.Module, int64, int64)
//go:linkname Fn2917 github.com/goccy/linuxwasm2go/p64.Fn2917
func Fn2917(*base.Module, int64, int64)
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p110.Fn2989
func Fn2989(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3109 github.com/goccy/linuxwasm2go/p67.Fn3109
func Fn3109(*base.Module, int64, int64, int64)
//go:linkname Fn3164 github.com/goccy/linuxwasm2go/p82.Fn3164
func Fn3164(*base.Module, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p97.Fn3171
func Fn3171(*base.Module, int64, int32, int64, int32, int32, int64) int32
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p71.Fn3178
func Fn3178(*base.Module, int64, int32, int32, int32)
//go:linkname Fn3181 github.com/goccy/linuxwasm2go/p26.Fn3181
func Fn3181(*base.Module, int32, int32, int32, int64) int64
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
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3281 github.com/goccy/linuxwasm2go/p65.Fn3281
func Fn3281(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p94.Fn3733
func Fn3733(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3888 github.com/goccy/linuxwasm2go/p114.Fn3888
func Fn3888(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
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
//go:linkname Fn4047 github.com/goccy/linuxwasm2go/p109.Fn4047
func Fn4047(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p101.Fn4065
func Fn4065(*base.Module, int64, int64, int64) int64
//go:linkname Fn4099 github.com/goccy/linuxwasm2go/p76.Fn4099
func Fn4099(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4120 github.com/goccy/linuxwasm2go/p99.Fn4120
func Fn4120(*base.Module, int64, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4148 github.com/goccy/linuxwasm2go/p72.Fn4148
func Fn4148(*base.Module, int64, int64, int64) int32
//go:linkname Fn4150 github.com/goccy/linuxwasm2go/p75.Fn4150
func Fn4150(*base.Module, int64, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4269 github.com/goccy/linuxwasm2go/p106.Fn4269
func Fn4269(*base.Module, int64)
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4396 github.com/goccy/linuxwasm2go/p112.Fn4396
func Fn4396(*base.Module, int64, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p89.Fn4496
func Fn4496(*base.Module, int64) int32
//go:linkname Fn4534 github.com/goccy/linuxwasm2go/p105.Fn4534
func Fn4534(*base.Module, int64)
//go:linkname Fn4535 github.com/goccy/linuxwasm2go/p105.Fn4535
func Fn4535(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p63.Fn4669
func Fn4669(*base.Module, int64, int64, int32) int64
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p100.Fn4681
func Fn4681(*base.Module, int64, int64, int32) int64
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4748 github.com/goccy/linuxwasm2go/p63.Fn4748
func Fn4748(*base.Module, int64)
//go:linkname Fn4749 github.com/goccy/linuxwasm2go/p88.Fn4749
func Fn4749(*base.Module, int64, int64) int64
//go:linkname Fn4753 github.com/goccy/linuxwasm2go/p103.Fn4753
func Fn4753(*base.Module, int64, int64)
//go:linkname Fn4757 github.com/goccy/linuxwasm2go/p107.Fn4757
func Fn4757(*base.Module, int64) int64
//go:linkname Fn4903 github.com/goccy/linuxwasm2go/p83.Fn4903
func Fn4903(*base.Module, int64) int64
//go:linkname Fn5038 github.com/goccy/linuxwasm2go/p74.Fn5038
func Fn5038(*base.Module, int64, int64) int32
//go:linkname Fn5055 github.com/goccy/linuxwasm2go/p32.Fn5055
func Fn5055(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5056 github.com/goccy/linuxwasm2go/p79.Fn5056
func Fn5056(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5432 github.com/goccy/linuxwasm2go/p64.Fn5432
func Fn5432(*base.Module, int64)
//go:linkname Fn5528 github.com/goccy/linuxwasm2go/p48.Fn5528
func Fn5528(*base.Module, int64, int64, int64) int64
//go:linkname Fn5542 github.com/goccy/linuxwasm2go/p108.Fn5542
func Fn5542(*base.Module, int64)
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p105.Fn5552
func Fn5552(*base.Module, int64)
//go:linkname Fn5574 github.com/goccy/linuxwasm2go/p84.Fn5574
func Fn5574(*base.Module, int64, int64, int64)
//go:linkname Fn5615 github.com/goccy/linuxwasm2go/p100.Fn5615
func Fn5615(*base.Module, int64) int32
//go:linkname Fn5619 github.com/goccy/linuxwasm2go/p104.Fn5619
func Fn5619(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p70.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5633 github.com/goccy/linuxwasm2go/p61.Fn5633
func Fn5633(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn5639 github.com/goccy/linuxwasm2go/p73.Fn5639
func Fn5639(*base.Module, int64, int64, int64) int32
//go:linkname Fn5640 github.com/goccy/linuxwasm2go/p111.Fn5640
func Fn5640(*base.Module, int64, int32) int32
//go:linkname Fn5710 github.com/goccy/linuxwasm2go/p114.Fn5710
func Fn5710(*base.Module, int64, int32) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5838 github.com/goccy/linuxwasm2go/p48.Fn5838
func Fn5838(*base.Module, int64)
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6103 github.com/goccy/linuxwasm2go/p106.Fn6103
func Fn6103(*base.Module, int64, int32, int32) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6303 github.com/goccy/linuxwasm2go/p95.Fn6303
func Fn6303(*base.Module, int64, int64) int32
//go:linkname Fn6304 github.com/goccy/linuxwasm2go/p71.Fn6304
func Fn6304(*base.Module, int64, int64)
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p104.Fn6452
func Fn6452(*base.Module, int64, int64)
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p80.Fn6453
func Fn6453(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6455 github.com/goccy/linuxwasm2go/p72.Fn6455
func Fn6455(*base.Module, int64, int32, int32) int32
//go:linkname Fn6460 github.com/goccy/linuxwasm2go/p62.Fn6460
func Fn6460(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn6462 github.com/goccy/linuxwasm2go/p79.Fn6462
func Fn6462(*base.Module, int64, int64)
//go:linkname Fn6500 github.com/goccy/linuxwasm2go/p73.Fn6500
func Fn6500(*base.Module, int64, int64, int64, int32, int64, int32) int32
//go:linkname Fn6635 github.com/goccy/linuxwasm2go/p67.Fn6635
func Fn6635(*base.Module, int64)
//go:linkname Fn6771 github.com/goccy/linuxwasm2go/p75.Fn6771
func Fn6771(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn6780 github.com/goccy/linuxwasm2go/p112.Fn6780
func Fn6780(*base.Module, int64) int64
//go:linkname Fn6781 github.com/goccy/linuxwasm2go/p40.Fn6781
func Fn6781(*base.Module, int64, int32)
//go:linkname Fn6811 github.com/goccy/linuxwasm2go/p103.Fn6811
func Fn6811(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p60.Fn6843
func Fn6843(*base.Module, int64, int64, int32) int32
//go:linkname Fn7326 github.com/goccy/linuxwasm2go/p45.Fn7326
func Fn7326(*base.Module, int64)
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p105.Fn7392
func Fn7392(*base.Module, int64)
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p49.Fn7411
func Fn7411(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7412 github.com/goccy/linuxwasm2go/p101.Fn7412
func Fn7412(*base.Module, int64, int64) int32
//go:linkname Fn7414 github.com/goccy/linuxwasm2go/p97.Fn7414
func Fn7414(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7427 github.com/goccy/linuxwasm2go/p74.Fn7427
func Fn7427(*base.Module, int64)
//go:linkname Fn7437 github.com/goccy/linuxwasm2go/p24.Fn7437
func Fn7437(*base.Module, int64, int64, int64) int32
//go:linkname Fn7455 github.com/goccy/linuxwasm2go/p86.Fn7455
func Fn7455(*base.Module, int64, int64, int32) int32
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p111.Fn7456
func Fn7456(*base.Module, int64) int32
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p40.Fn7462
func Fn7462(*base.Module, int32, int64, int32) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7597 github.com/goccy/linuxwasm2go/p112.Fn7597
func Fn7597(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn7668 github.com/goccy/linuxwasm2go/p89.Fn7668
func Fn7668(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn7710 github.com/goccy/linuxwasm2go/p75.Fn7710
func Fn7710(*base.Module, int64) int32
//go:linkname Fn7753 github.com/goccy/linuxwasm2go/p81.Fn7753
func Fn7753(*base.Module, int64, int32) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p112.Fn8211
func Fn8211(*base.Module, int64) int32
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8253 github.com/goccy/linuxwasm2go/p105.Fn8253
func Fn8253(*base.Module, int64, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p107.Fn8254
func Fn8254(*base.Module, int64, int64)
//go:linkname Fn8255 github.com/goccy/linuxwasm2go/p103.Fn8255
func Fn8255(*base.Module, int64, int64)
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
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8362 github.com/goccy/linuxwasm2go/p81.Fn8362
func Fn8362(*base.Module, int64, int64, int64) int64
//go:linkname Fn8370 github.com/goccy/linuxwasm2go/p105.Fn8370
func Fn8370(*base.Module, int64, int64, int64)
//go:linkname Fn8371 github.com/goccy/linuxwasm2go/p40.Fn8371
func Fn8371(*base.Module, int64, int64, int64)
//go:linkname Fn8372 github.com/goccy/linuxwasm2go/p81.Fn8372
func Fn8372(*base.Module, int64, int64)
//go:linkname Fn8373 github.com/goccy/linuxwasm2go/p103.Fn8373
func Fn8373(*base.Module, int64, int64, int64)
//go:linkname Fn8374 github.com/goccy/linuxwasm2go/p102.Fn8374
func Fn8374(*base.Module, int64, int64, int64)
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p34.Fn8375
func Fn8375(*base.Module, int64, int64, int64)
//go:linkname Fn8376 github.com/goccy/linuxwasm2go/p57.Fn8376
func Fn8376(*base.Module, int64, int64)
//go:linkname Fn8377 github.com/goccy/linuxwasm2go/p102.Fn8377
func Fn8377(*base.Module, int64, int64, int64)
//go:linkname Fn8382 github.com/goccy/linuxwasm2go/p104.Fn8382
func Fn8382(*base.Module, int64, int64) int64
//go:linkname Fn8385 github.com/goccy/linuxwasm2go/p111.Fn8385
func Fn8385(*base.Module, int64)
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8479 github.com/goccy/linuxwasm2go/p94.Fn8479
func Fn8479(*base.Module, int64, int64) int64
//go:linkname Fn8581 github.com/goccy/linuxwasm2go/p107.Fn8581
func Fn8581(*base.Module, int64, int64, int64) int64
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9598 github.com/goccy/linuxwasm2go/p114.Fn9598
func Fn9598(*base.Module, int64)
//go:linkname Fn9603 github.com/goccy/linuxwasm2go/p89.Fn9603
func Fn9603(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn9724 github.com/goccy/linuxwasm2go/p31.Fn9724
func Fn9724(*base.Module, int64) int64
//go:linkname Fn10994 github.com/goccy/linuxwasm2go/p85.Fn10994
func Fn10994(*base.Module, int64, int32)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11487 github.com/goccy/linuxwasm2go/p109.Fn11487
func Fn11487(*base.Module, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11528 github.com/goccy/linuxwasm2go/p112.Fn11528
func Fn11528(*base.Module, int64, int64) int64
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11536 github.com/goccy/linuxwasm2go/p80.Fn11536
func Fn11536(*base.Module, int64, int64)
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11592 github.com/goccy/linuxwasm2go/p54.Fn11592
func Fn11592(*base.Module, int64, int64, int32)
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p11.Fn11681
func Fn11681(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11682 github.com/goccy/linuxwasm2go/p93.Fn11682
func Fn11682(*base.Module, int64) int32
//go:linkname Fn11724 github.com/goccy/linuxwasm2go/p107.Fn11724
func Fn11724(*base.Module, int64, int64) int32
//go:linkname Fn11727 github.com/goccy/linuxwasm2go/p96.Fn11727
func Fn11727(*base.Module, int64)
//go:linkname Fn11852 github.com/goccy/linuxwasm2go/p68.Fn11852
func Fn11852(*base.Module, int64)
//go:linkname Fn12456 github.com/goccy/linuxwasm2go/p109.Fn12456
func Fn12456(*base.Module, int64) int64
//go:linkname Fn12460 github.com/goccy/linuxwasm2go/p90.Fn12460
func Fn12460(*base.Module, int64, int64)
//go:linkname Fn12461 github.com/goccy/linuxwasm2go/p85.Fn12461
func Fn12461(*base.Module, int64, int64, int32) int64
//go:linkname Fn12885 github.com/goccy/linuxwasm2go/p41.Fn12885
func Fn12885(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn13579 github.com/goccy/linuxwasm2go/p108.Fn13579
func Fn13579(*base.Module, int64)
//go:linkname Fn13588 github.com/goccy/linuxwasm2go/p101.Fn13588
func Fn13588(*base.Module, int64, int32)
//go:linkname Fn13621 github.com/goccy/linuxwasm2go/p97.Fn13621
func Fn13621(*base.Module, int64)
//go:linkname Fn13791 github.com/goccy/linuxwasm2go/p70.Fn13791
func Fn13791(*base.Module, int64)
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p61.Fn14464
func Fn14464(*base.Module, int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p104.Fn14468
func Fn14468(*base.Module, int64)
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p40.Fn14469
func Fn14469(*base.Module, int64, int64, int64) int32
//go:linkname Fn14485 github.com/goccy/linuxwasm2go/p103.Fn14485
func Fn14485(*base.Module, int64)
//go:linkname Fn14491 github.com/goccy/linuxwasm2go/p64.Fn14491
func Fn14491(*base.Module, int64)
//go:linkname Fn14492 github.com/goccy/linuxwasm2go/p112.Fn14492
func Fn14492(*base.Module, int64)
//go:linkname Fn14493 github.com/goccy/linuxwasm2go/p95.Fn14493
func Fn14493(*base.Module, int64)
//go:linkname Fn14505 github.com/goccy/linuxwasm2go/p74.Fn14505
func Fn14505(*base.Module, int64, int64) int32
//go:linkname Fn14507 github.com/goccy/linuxwasm2go/p103.Fn14507
func Fn14507(*base.Module, int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p101.Fn14519
func Fn14519(*base.Module, int32, int64, int64)
//go:linkname Fn14771 github.com/goccy/linuxwasm2go/p77.Fn14771
func Fn14771(*base.Module, int64, int64, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn15011 github.com/goccy/linuxwasm2go/p33.Fn15011
func Fn15011(*base.Module, int64, int64, int32, int32, int64, int32, int32, int64, int32, int64, int32, int64)
//go:linkname Fn15325 github.com/goccy/linuxwasm2go/p107.Fn15325
func Fn15325(*base.Module, int64, int64, int64) int32
//go:linkname Fn15326 github.com/goccy/linuxwasm2go/p72.Fn15326
func Fn15326(*base.Module, int64, int64) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p112.Fn15362
func Fn15362(*base.Module, int64, int64)
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15718 github.com/goccy/linuxwasm2go/p115.Fn15718
func Fn15718(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15799 github.com/goccy/linuxwasm2go/p70.Fn15799
func Fn15799(*base.Module, int64, int64)
//go:linkname Fn15800 github.com/goccy/linuxwasm2go/p29.Fn15800
func Fn15800(*base.Module, int64, int64) int32
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p113.Fn15897
func Fn15897(*base.Module, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15935 github.com/goccy/linuxwasm2go/p109.Fn15935
func Fn15935(*base.Module, int64, int64, int64, int64, int64)
