//go:build !(linux || darwin) || !arm64 && !amd64

package p83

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
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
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
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn468 github.com/goccy/linuxwasm2go/p110.Fn468
func Fn468(*base.Module, int32, int64, int32)
//go:linkname Fn471 github.com/goccy/linuxwasm2go/p109.Fn471
func Fn471(*base.Module, int64, int32, int32)
//go:linkname Fn559 github.com/goccy/linuxwasm2go/p94.Fn559
func Fn559(*base.Module, int64, int32) int32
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
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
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
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn901 github.com/goccy/linuxwasm2go/p101.Fn901
func Fn901(*base.Module, int64, int64, int32)
//go:linkname Fn940 github.com/goccy/linuxwasm2go/p102.Fn940
func Fn940(*base.Module, int64) int64
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p84.Fn1120
func Fn1120(*base.Module, int64, int64)
//go:linkname Fn1122 github.com/goccy/linuxwasm2go/p88.Fn1122
func Fn1122(*base.Module, int64, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p114.Fn1228
func Fn1228(*base.Module, int64) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p112.Fn1229
func Fn1229(*base.Module, int64, int64)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1277 github.com/goccy/linuxwasm2go/p57.Fn1277
func Fn1277(*base.Module, int64, int32, int32, int32, int64, int32)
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
//go:linkname Fn1325 github.com/goccy/linuxwasm2go/p112.Fn1325
func Fn1325(*base.Module, int64)
//go:linkname Fn1327 github.com/goccy/linuxwasm2go/p104.Fn1327
func Fn1327(*base.Module, int64, int64, int64)
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p108.Fn1332
func Fn1332(*base.Module, int64, int64) int32
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p33.Fn1333
func Fn1333(*base.Module, int64, int32, int64) int32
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
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p105.Fn1357
func Fn1357(*base.Module, int64) int32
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
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1422 github.com/goccy/linuxwasm2go/p30.Fn1422
func Fn1422(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p114.Fn1445
func Fn1445(*base.Module, int64, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1499 github.com/goccy/linuxwasm2go/p93.Fn1499
func Fn1499(*base.Module, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1684 github.com/goccy/linuxwasm2go/p81.Fn1684
func Fn1684(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1699 github.com/goccy/linuxwasm2go/p110.Fn1699
func Fn1699(*base.Module, int64, int64)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2086 github.com/goccy/linuxwasm2go/p114.Fn2086
func Fn2086(*base.Module, int32) int32
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2094 github.com/goccy/linuxwasm2go/p64.Fn2094
func Fn2094(*base.Module, int64) int32
//go:linkname Fn2096 github.com/goccy/linuxwasm2go/p20.Fn2096
func Fn2096(*base.Module, int64, int32) int32
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p81.Fn2103
func Fn2103(*base.Module, int64) int32
//go:linkname Fn2105 github.com/goccy/linuxwasm2go/p41.Fn2105
func Fn2105(*base.Module, int64) int32
//go:linkname Fn2138 github.com/goccy/linuxwasm2go/p64.Fn2138
func Fn2138(*base.Module, int64)
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p99.Fn2401
func Fn2401(*base.Module, int64, int32)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2511 github.com/goccy/linuxwasm2go/p82.Fn2511
func Fn2511(*base.Module, int64, int64) int64
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p72.Fn2601
func Fn2601(*base.Module, int64)
//go:linkname Fn2610 github.com/goccy/linuxwasm2go/p114.Fn2610
func Fn2610(*base.Module)
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2864 github.com/goccy/linuxwasm2go/p30.Fn2864
func Fn2864(*base.Module, int64) int32
//go:linkname Fn2868 github.com/goccy/linuxwasm2go/p44.Fn2868
func Fn2868(*base.Module, int64) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p37.Fn2948
func Fn2948(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn2982 github.com/goccy/linuxwasm2go/p82.Fn2982
func Fn2982(*base.Module, int64, int64, int64) int32
//go:linkname Fn3019 github.com/goccy/linuxwasm2go/p84.Fn3019
func Fn3019(*base.Module, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p112.Fn3029
func Fn3029(*base.Module, int64, int64, int64) int64
//go:linkname Fn3120 github.com/goccy/linuxwasm2go/p45.Fn3120
func Fn3120(*base.Module, int64) int64
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p67.Fn3266
func Fn3266(*base.Module, int64, int32, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3302 github.com/goccy/linuxwasm2go/p114.Fn3302
func Fn3302(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3307 github.com/goccy/linuxwasm2go/p109.Fn3307
func Fn3307(*base.Module, int64, int64, int64)
//go:linkname Fn3308 github.com/goccy/linuxwasm2go/p114.Fn3308
func Fn3308(*base.Module, int64)
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p67.Fn3311
func Fn3311(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3314 github.com/goccy/linuxwasm2go/p84.Fn3314
func Fn3314(*base.Module, int64, int64)
//go:linkname Fn3317 github.com/goccy/linuxwasm2go/p74.Fn3317
func Fn3317(*base.Module, int64, int64, int64) int32
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p80.Fn3517
func Fn3517(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3520 github.com/goccy/linuxwasm2go/p60.Fn3520
func Fn3520(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3543 github.com/goccy/linuxwasm2go/p102.Fn3543
func Fn3543(*base.Module, int64)
//go:linkname Fn3672 github.com/goccy/linuxwasm2go/p109.Fn3672
func Fn3672(*base.Module, int64, int32, int64) int64
//go:linkname Fn3673 github.com/goccy/linuxwasm2go/p112.Fn3673
func Fn3673(*base.Module, int64, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3736 github.com/goccy/linuxwasm2go/p101.Fn3736
func Fn3736(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3740 github.com/goccy/linuxwasm2go/p32.Fn3740
func Fn3740(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3797 github.com/goccy/linuxwasm2go/p61.Fn3797
func Fn3797(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn3827 github.com/goccy/linuxwasm2go/p105.Fn3827
func Fn3827(*base.Module, int64, int64) int64
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p64.Fn3837
func Fn3837(*base.Module, int32, int64, int32) int64
//go:linkname Fn3838 github.com/goccy/linuxwasm2go/p43.Fn3838
func Fn3838(*base.Module, int64) int32
//go:linkname Fn3839 github.com/goccy/linuxwasm2go/p78.Fn3839
func Fn3839(*base.Module, int64)
//go:linkname Fn3845 github.com/goccy/linuxwasm2go/p77.Fn3845
func Fn3845(*base.Module, int32, int64, int64) int32
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p104.Fn3917
func Fn3917(*base.Module, int64, int64, int32) int64
//go:linkname Fn3918 github.com/goccy/linuxwasm2go/p87.Fn3918
func Fn3918(*base.Module, int64, int64, int64) int32
//go:linkname Fn3996 github.com/goccy/linuxwasm2go/p92.Fn3996
func Fn3996(*base.Module, int64, int64) int32
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p105.Fn4012
func Fn4012(*base.Module, int64)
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
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4102 github.com/goccy/linuxwasm2go/p111.Fn4102
func Fn4102(*base.Module) int32
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p114.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4126 github.com/goccy/linuxwasm2go/p94.Fn4126
func Fn4126(*base.Module, int64, int32) int32
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p68.Fn4129
func Fn4129(*base.Module, int64, int32) int32
//go:linkname Fn4136 github.com/goccy/linuxwasm2go/p110.Fn4136
func Fn4136(*base.Module, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p114.Fn4182
func Fn4182(*base.Module, int32) int64
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4239 github.com/goccy/linuxwasm2go/p90.Fn4239
func Fn4239(*base.Module, int64)
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4504 github.com/goccy/linuxwasm2go/p112.Fn4504
func Fn4504(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4755 github.com/goccy/linuxwasm2go/p88.Fn4755
func Fn4755(*base.Module, int64)
//go:linkname Fn4766 github.com/goccy/linuxwasm2go/p81.Fn4766
func Fn4766(*base.Module, int64, int64)
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p66.Fn4873
func Fn4873(*base.Module, int64)
//go:linkname Fn4893 github.com/goccy/linuxwasm2go/p76.Fn4893
func Fn4893(*base.Module, int64, int64, int32) int32
//go:linkname Fn4935 github.com/goccy/linuxwasm2go/p94.Fn4935
func Fn4935(*base.Module, int64, int64)
//go:linkname Fn4972 github.com/goccy/linuxwasm2go/p104.Fn4972
func Fn4972(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p56.Fn5413
func Fn5413(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5615 github.com/goccy/linuxwasm2go/p100.Fn5615
func Fn5615(*base.Module, int64) int32
//go:linkname Fn5616 github.com/goccy/linuxwasm2go/p96.Fn5616
func Fn5616(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p99.Fn5618
func Fn5618(*base.Module, int64, int32, int64) int32
//go:linkname Fn5666 github.com/goccy/linuxwasm2go/p39.Fn5666
func Fn5666(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn5765 github.com/goccy/linuxwasm2go/p62.Fn5765
func Fn5765(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6108 github.com/goccy/linuxwasm2go/p69.Fn6108
func Fn6108(*base.Module, int64, int64, int32)
//go:linkname Fn6109 github.com/goccy/linuxwasm2go/p81.Fn6109
func Fn6109(*base.Module, int64)
//go:linkname Fn6116 github.com/goccy/linuxwasm2go/p114.Fn6116
func Fn6116(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6634 github.com/goccy/linuxwasm2go/p47.Fn6634
func Fn6634(*base.Module, int64, int32)
//go:linkname Fn6635 github.com/goccy/linuxwasm2go/p67.Fn6635
func Fn6635(*base.Module, int64)
//go:linkname Fn6778 github.com/goccy/linuxwasm2go/p104.Fn6778
func Fn6778(*base.Module, int64)
//go:linkname Fn6889 github.com/goccy/linuxwasm2go/p114.Fn6889
func Fn6889(*base.Module, int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7531 github.com/goccy/linuxwasm2go/p112.Fn7531
func Fn7531(*base.Module, int64)
//go:linkname Fn7546 github.com/goccy/linuxwasm2go/p111.Fn7546
func Fn7546(*base.Module, int64, int64, int64) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7571 github.com/goccy/linuxwasm2go/p112.Fn7571
func Fn7571(*base.Module, int64)
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7586 github.com/goccy/linuxwasm2go/p111.Fn7586
func Fn7586(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7587 github.com/goccy/linuxwasm2go/p111.Fn7587
func Fn7587(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn7594 github.com/goccy/linuxwasm2go/p112.Fn7594
func Fn7594(*base.Module, int64, int64)
//go:linkname Fn7688 github.com/goccy/linuxwasm2go/p112.Fn7688
func Fn7688(*base.Module, int64)
//go:linkname Fn7689 github.com/goccy/linuxwasm2go/p58.Fn7689
func Fn7689(*base.Module, int64, int64)
//go:linkname Fn7805 github.com/goccy/linuxwasm2go/p106.Fn7805
func Fn7805(*base.Module, int64, int64) int64
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7809 github.com/goccy/linuxwasm2go/p95.Fn7809
func Fn7809(*base.Module, int64)
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p109.Fn7821
func Fn7821(*base.Module, int64) int32
//go:linkname Fn7845 github.com/goccy/linuxwasm2go/p39.Fn7845
func Fn7845(*base.Module, int64, int64) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7878 github.com/goccy/linuxwasm2go/p110.Fn7878
func Fn7878(*base.Module, int64)
//go:linkname Fn7879 github.com/goccy/linuxwasm2go/p114.Fn7879
func Fn7879(*base.Module, int64)
//go:linkname Fn8219 github.com/goccy/linuxwasm2go/p114.Fn8219
func Fn8219(*base.Module, int32, int64, int64) int64
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8249 github.com/goccy/linuxwasm2go/p100.Fn8249
func Fn8249(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8265 github.com/goccy/linuxwasm2go/p80.Fn8265
func Fn8265(*base.Module, int32, int64, int64, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p110.Fn8314
func Fn8314(*base.Module, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8398 github.com/goccy/linuxwasm2go/p77.Fn8398
func Fn8398(*base.Module, int64, int64, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8470 github.com/goccy/linuxwasm2go/p98.Fn8470
func Fn8470(*base.Module, int64, int32) int32
//go:linkname Fn8610 github.com/goccy/linuxwasm2go/p106.Fn8610
func Fn8610(*base.Module, int64)
//go:linkname Fn8631 github.com/goccy/linuxwasm2go/p58.Fn8631
func Fn8631(*base.Module, int64) int32
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p68.Fn8653
func Fn8653(*base.Module, int64) int64
//go:linkname Fn8672 github.com/goccy/linuxwasm2go/p114.Fn8672
func Fn8672(*base.Module, int64)
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p111.Fn8737
func Fn8737(*base.Module, int64) int64
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn8991 github.com/goccy/linuxwasm2go/p110.Fn8991
func Fn8991(*base.Module, int64) int64
//go:linkname Fn9016 github.com/goccy/linuxwasm2go/p114.Fn9016
func Fn9016(*base.Module, int64, int64)
//go:linkname Fn9100 github.com/goccy/linuxwasm2go/p37.Fn9100
func Fn9100(*base.Module, int64, int64, int64) int64
//go:linkname Fn9117 github.com/goccy/linuxwasm2go/p95.Fn9117
func Fn9117(*base.Module, int32, int64, int64) int32
//go:linkname Fn9122 github.com/goccy/linuxwasm2go/p96.Fn9122
func Fn9122(*base.Module, int64, int64, int64) int32
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9236 github.com/goccy/linuxwasm2go/p95.Fn9236
func Fn9236(*base.Module, int64, int64, int64) int64
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9601 github.com/goccy/linuxwasm2go/p105.Fn9601
func Fn9601(*base.Module, int64) int32
//go:linkname Fn9603 github.com/goccy/linuxwasm2go/p89.Fn9603
func Fn9603(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9685 github.com/goccy/linuxwasm2go/p45.Fn9685
func Fn9685(*base.Module, int64, int64) int32
//go:linkname Fn9746 github.com/goccy/linuxwasm2go/p77.Fn9746
func Fn9746(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn9967 github.com/goccy/linuxwasm2go/p95.Fn9967
func Fn9967(*base.Module, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10013 github.com/goccy/linuxwasm2go/p75.Fn10013
func Fn10013(*base.Module, int64, int32) int32
//go:linkname Fn10165 github.com/goccy/linuxwasm2go/p33.Fn10165
func Fn10165(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn10169 github.com/goccy/linuxwasm2go/p101.Fn10169
func Fn10169(*base.Module, int64, int64, int64, int32, int32, int32, int32) int32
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
//go:linkname Fn11155 github.com/goccy/linuxwasm2go/p99.Fn11155
func Fn11155(*base.Module, int64, int32)
//go:linkname Fn11196 github.com/goccy/linuxwasm2go/p50.Fn11196
func Fn11196(*base.Module, int64, int64) int32
//go:linkname Fn11385 github.com/goccy/linuxwasm2go/p54.Fn11385
func Fn11385(*base.Module, int64, int64, int64)
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11465 github.com/goccy/linuxwasm2go/p102.Fn11465
func Fn11465(*base.Module, int64, int64)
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
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11621 github.com/goccy/linuxwasm2go/p94.Fn11621
func Fn11621(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn11624 github.com/goccy/linuxwasm2go/p96.Fn11624
func Fn11624(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn11627 github.com/goccy/linuxwasm2go/p79.Fn11627
func Fn11627(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn11714 github.com/goccy/linuxwasm2go/p96.Fn11714
func Fn11714(*base.Module, int64, int64) int64
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn12315 github.com/goccy/linuxwasm2go/p43.Fn12315
func Fn12315(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn12548 github.com/goccy/linuxwasm2go/p52.Fn12548
func Fn12548(*base.Module, int64)
//go:linkname Fn12550 github.com/goccy/linuxwasm2go/p54.Fn12550
func Fn12550(*base.Module, int64, int32)
//go:linkname Fn12719 github.com/goccy/linuxwasm2go/p109.Fn12719
func Fn12719(*base.Module, int64)
//go:linkname Fn12720 github.com/goccy/linuxwasm2go/p102.Fn12720
func Fn12720(*base.Module, int64)
//go:linkname Fn12722 github.com/goccy/linuxwasm2go/p82.Fn12722
func Fn12722(*base.Module, int64) int32
//go:linkname Fn12769 github.com/goccy/linuxwasm2go/p111.Fn12769
func Fn12769(*base.Module, int64)
//go:linkname Fn13027 github.com/goccy/linuxwasm2go/p64.Fn13027
func Fn13027(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13515 github.com/goccy/linuxwasm2go/p63.Fn13515
func Fn13515(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn13521 github.com/goccy/linuxwasm2go/p74.Fn13521
func Fn13521(*base.Module, int64, int64, int32) int32
//go:linkname Fn13955 github.com/goccy/linuxwasm2go/p92.Fn13955
func Fn13955(*base.Module, int64, int32, int32) int32
//go:linkname Fn14043 github.com/goccy/linuxwasm2go/p93.Fn14043
func Fn14043(*base.Module, int64, int64, int32) int32
//go:linkname Fn14046 github.com/goccy/linuxwasm2go/p86.Fn14046
func Fn14046(*base.Module, int64, int64) int32
//go:linkname Fn14100 github.com/goccy/linuxwasm2go/p107.Fn14100
func Fn14100(*base.Module, int64, int64) int32
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14215 github.com/goccy/linuxwasm2go/p78.Fn14215
func Fn14215(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14637 github.com/goccy/linuxwasm2go/p77.Fn14637
func Fn14637(*base.Module, int64, int64) int32
//go:linkname Fn14639 github.com/goccy/linuxwasm2go/p109.Fn14639
func Fn14639(*base.Module, int32, int64, int64, int64, int64, int64, int64)
//go:linkname Fn14682 github.com/goccy/linuxwasm2go/p69.Fn14682
func Fn14682(*base.Module, int64, int64, int32) int32
//go:linkname Fn14695 github.com/goccy/linuxwasm2go/p82.Fn14695
func Fn14695(*base.Module, int64, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn15011 github.com/goccy/linuxwasm2go/p33.Fn15011
func Fn15011(*base.Module, int64, int64, int32, int32, int64, int32, int32, int64, int32, int64, int32, int64)
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15325 github.com/goccy/linuxwasm2go/p107.Fn15325
func Fn15325(*base.Module, int64, int64, int64) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p112.Fn15362
func Fn15362(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15426 github.com/goccy/linuxwasm2go/p89.Fn15426
func Fn15426(*base.Module, int64, int32) int32
//go:linkname Fn15428 github.com/goccy/linuxwasm2go/p54.Fn15428
func Fn15428(*base.Module, int64, int32) int32
//go:linkname Fn15429 github.com/goccy/linuxwasm2go/p99.Fn15429
func Fn15429(*base.Module, int64, int32) int32
//go:linkname Fn15433 github.com/goccy/linuxwasm2go/p90.Fn15433
func Fn15433(*base.Module, int64, int32) int32
//go:linkname Fn15434 github.com/goccy/linuxwasm2go/p87.Fn15434
func Fn15434(*base.Module, int64, int32) int32
//go:linkname Fn15435 github.com/goccy/linuxwasm2go/p95.Fn15435
func Fn15435(*base.Module, int64, int32) int32
//go:linkname Fn15438 github.com/goccy/linuxwasm2go/p68.Fn15438
func Fn15438(*base.Module, int64) int32
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15711 github.com/goccy/linuxwasm2go/p101.Fn15711
func Fn15711(*base.Module, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15729 github.com/goccy/linuxwasm2go/p86.Fn15729
func Fn15729(*base.Module, int64, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p110.Fn15740
func Fn15740(*base.Module, int64)
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15749 github.com/goccy/linuxwasm2go/p46.Fn15749
func Fn15749(*base.Module, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p86.Fn15782
func Fn15782(*base.Module, int64) int64
//go:linkname Fn15783 github.com/goccy/linuxwasm2go/p78.Fn15783
func Fn15783(*base.Module, int64) int64
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p112.Fn15803
func Fn15803(*base.Module, int64, int64) int64
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p89.Fn15804
func Fn15804(*base.Module, int64, int64, int64) int32
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15828 github.com/goccy/linuxwasm2go/p105.Fn15828
func Fn15828(*base.Module, int32)
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15877 github.com/goccy/linuxwasm2go/p114.Fn15877
func Fn15877(*base.Module, int64, int64, int32) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15931 github.com/goccy/linuxwasm2go/p108.Fn15931
func Fn15931(*base.Module, int64, int64, int64) int64
//go:linkname Fn17047 github.com/goccy/linuxwasm2go/p68.Fn17047
func Fn17047(*base.Module, int64, int64, int64) int32
