//go:build !(linux || darwin) || !arm64 && !amd64

package p21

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
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn285 github.com/goccy/linuxwasm2go/p41.Fn285
func Fn285(*base.Module, int64, int64)
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn349 github.com/goccy/linuxwasm2go/p39.Fn349
func Fn349(*base.Module, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn352 github.com/goccy/linuxwasm2go/p70.Fn352
func Fn352(*base.Module, int64)
//go:linkname Fn358 github.com/goccy/linuxwasm2go/p114.Fn358
func Fn358(*base.Module, int64, int64)
//go:linkname Fn362 github.com/goccy/linuxwasm2go/p105.Fn362
func Fn362(*base.Module, int64) int64
//go:linkname Fn432 github.com/goccy/linuxwasm2go/p85.Fn432
func Fn432(*base.Module, int64)
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn464 github.com/goccy/linuxwasm2go/p101.Fn464
func Fn464(*base.Module, int32, int64, int64) int32
//go:linkname Fn465 github.com/goccy/linuxwasm2go/p111.Fn465
func Fn465(*base.Module, int32, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p70.Fn477
func Fn477(*base.Module, int64, int32) int32
//go:linkname Fn479 github.com/goccy/linuxwasm2go/p73.Fn479
func Fn479(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn683 github.com/goccy/linuxwasm2go/p114.Fn683
func Fn683(*base.Module, int64) int64
//go:linkname Fn697 github.com/goccy/linuxwasm2go/p106.Fn697
func Fn697(*base.Module, int64, int32, int64) int32
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p104.Fn709
func Fn709(*base.Module)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p89.Fn781
func Fn781(*base.Module, int64)
//go:linkname Fn789 github.com/goccy/linuxwasm2go/p114.Fn789
func Fn789(*base.Module, int64)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p59.Fn790
func Fn790(*base.Module, int64, int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn794 github.com/goccy/linuxwasm2go/p114.Fn794
func Fn794(*base.Module, int64, int64) int64
//go:linkname Fn796 github.com/goccy/linuxwasm2go/p105.Fn796
func Fn796(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p114.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p80.Fn867
func Fn867(*base.Module, int64, int32) int64
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p105.Fn869
func Fn869(*base.Module, int64, int32, int32) int64
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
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
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p108.Fn1221
func Fn1221(*base.Module, int64, int64, int32)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1269 github.com/goccy/linuxwasm2go/p112.Fn1269
func Fn1269(*base.Module, int32) int64
//go:linkname Fn1276 github.com/goccy/linuxwasm2go/p90.Fn1276
func Fn1276(*base.Module, int64, int32, int32)
//go:linkname Fn1282 github.com/goccy/linuxwasm2go/p112.Fn1282
func Fn1282(*base.Module, int64) int64
//go:linkname Fn1283 github.com/goccy/linuxwasm2go/p112.Fn1283
func Fn1283(*base.Module, int64, int64)
//go:linkname Fn1296 github.com/goccy/linuxwasm2go/p114.Fn1296
func Fn1296(*base.Module, int32) int32
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p114.Fn1339
func Fn1339(*base.Module, int64)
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
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p60.Fn1607
func Fn1607(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1705 github.com/goccy/linuxwasm2go/p115.Fn1705
func Fn1705(*base.Module, int64) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1722 github.com/goccy/linuxwasm2go/p114.Fn1722
func Fn1722(*base.Module, int64, int64)
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1884 github.com/goccy/linuxwasm2go/p113.Fn1884
func Fn1884(*base.Module, int64)
//go:linkname Fn1897 github.com/goccy/linuxwasm2go/p76.Fn1897
func Fn1897(*base.Module, int64)
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p110.Fn2099
func Fn2099(*base.Module, int64, int64) int64
//go:linkname Fn2135 github.com/goccy/linuxwasm2go/p105.Fn2135
func Fn2135(*base.Module, int64, int64) int64
//go:linkname Fn2136 github.com/goccy/linuxwasm2go/p108.Fn2136
func Fn2136(*base.Module, int64) int64
//go:linkname Fn2137 github.com/goccy/linuxwasm2go/p108.Fn2137
func Fn2137(*base.Module, int64, int32, int64)
//go:linkname Fn2139 github.com/goccy/linuxwasm2go/p98.Fn2139
func Fn2139(*base.Module, int64) int64
//go:linkname Fn2140 github.com/goccy/linuxwasm2go/p102.Fn2140
func Fn2140(*base.Module, int64)
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p106.Fn2221
func Fn2221(*base.Module, int64)
//go:linkname Fn2276 github.com/goccy/linuxwasm2go/p74.Fn2276
func Fn2276(*base.Module, int64, int64) int32
//go:linkname Fn2299 github.com/goccy/linuxwasm2go/p70.Fn2299
func Fn2299(*base.Module, int64, int64)
//go:linkname Fn2306 github.com/goccy/linuxwasm2go/p109.Fn2306
func Fn2306(*base.Module, int64) int32
//go:linkname Fn2307 github.com/goccy/linuxwasm2go/p111.Fn2307
func Fn2307(*base.Module, int32) int32
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2329 github.com/goccy/linuxwasm2go/p89.Fn2329
func Fn2329(*base.Module, int64, int32) int32
//go:linkname Fn2393 github.com/goccy/linuxwasm2go/p52.Fn2393
func Fn2393(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2482 github.com/goccy/linuxwasm2go/p107.Fn2482
func Fn2482(*base.Module, int64)
//go:linkname Fn2513 github.com/goccy/linuxwasm2go/p104.Fn2513
func Fn2513(*base.Module, int64, int32) int32
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2537 github.com/goccy/linuxwasm2go/p60.Fn2537
func Fn2537(*base.Module, int64) int32
//go:linkname Fn2563 github.com/goccy/linuxwasm2go/p78.Fn2563
func Fn2563(*base.Module, int64) int32
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2634 github.com/goccy/linuxwasm2go/p69.Fn2634
func Fn2634(*base.Module, int64) int64
//go:linkname Fn2637 github.com/goccy/linuxwasm2go/p63.Fn2637
func Fn2637(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn2643 github.com/goccy/linuxwasm2go/p54.Fn2643
func Fn2643(*base.Module, int64, int64) int64
//go:linkname Fn2650 github.com/goccy/linuxwasm2go/p92.Fn2650
func Fn2650(*base.Module, int64, int32, int32) int32
//go:linkname Fn2669 github.com/goccy/linuxwasm2go/p71.Fn2669
func Fn2669(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2897 github.com/goccy/linuxwasm2go/p104.Fn2897
func Fn2897(*base.Module, int64, int32, int32)
//go:linkname Fn2909 github.com/goccy/linuxwasm2go/p29.Fn2909
func Fn2909(*base.Module, int32, int64, int32)
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p65.Fn3087
func Fn3087(*base.Module, int64, int64, int32)
//go:linkname Fn3088 github.com/goccy/linuxwasm2go/p97.Fn3088
func Fn3088(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3164 github.com/goccy/linuxwasm2go/p82.Fn3164
func Fn3164(*base.Module, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3168 github.com/goccy/linuxwasm2go/p35.Fn3168
func Fn3168(*base.Module, int64)
//go:linkname Fn3181 github.com/goccy/linuxwasm2go/p26.Fn3181
func Fn3181(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn3182 github.com/goccy/linuxwasm2go/p47.Fn3182
func Fn3182(*base.Module, int32, int32, int32, int64, int32, int64) int64
//go:linkname Fn3205 github.com/goccy/linuxwasm2go/p56.Fn3205
func Fn3205(*base.Module, int64, int32) int32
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
//go:linkname Fn3367 github.com/goccy/linuxwasm2go/p22.Fn3367
func Fn3367(*base.Module, int64, int64) int32
//go:linkname Fn3379 github.com/goccy/linuxwasm2go/p108.Fn3379
func Fn3379(*base.Module, int64)
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p87.Fn3382
func Fn3382(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p104.Fn3383
func Fn3383(*base.Module, int64)
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p27.Fn3398
func Fn3398(*base.Module, int64) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p67.Fn3404
func Fn3404(*base.Module, int64, int64, int32) int32
//go:linkname Fn3406 github.com/goccy/linuxwasm2go/p80.Fn3406
func Fn3406(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3488 github.com/goccy/linuxwasm2go/p96.Fn3488
func Fn3488(*base.Module, int64) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p76.Fn3508
func Fn3508(*base.Module) int64
//go:linkname Fn3511 github.com/goccy/linuxwasm2go/p91.Fn3511
func Fn3511(*base.Module, int64, int32, int32) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3542 github.com/goccy/linuxwasm2go/p83.Fn3542
func Fn3542(*base.Module, int64, int64)
//go:linkname Fn3543 github.com/goccy/linuxwasm2go/p102.Fn3543
func Fn3543(*base.Module, int64)
//go:linkname Fn3547 github.com/goccy/linuxwasm2go/p113.Fn3547
func Fn3547(*base.Module, int64, int32, int32) int32
//go:linkname Fn3557 github.com/goccy/linuxwasm2go/p73.Fn3557
func Fn3557(*base.Module, int64)
//go:linkname Fn3788 github.com/goccy/linuxwasm2go/p87.Fn3788
func Fn3788(*base.Module, int64) int32
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p109.Fn3823
func Fn3823(*base.Module, int64, int64)
//go:linkname Fn3854 github.com/goccy/linuxwasm2go/p102.Fn3854
func Fn3854(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p103.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4226 github.com/goccy/linuxwasm2go/p99.Fn4226
func Fn4226(*base.Module, int64) int64
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4232 github.com/goccy/linuxwasm2go/p69.Fn4232
func Fn4232(*base.Module, int64, int64, int32) int64
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4248 github.com/goccy/linuxwasm2go/p56.Fn4248
func Fn4248(*base.Module, int64, int64, int32) int64
//go:linkname Fn4268 github.com/goccy/linuxwasm2go/p82.Fn4268
func Fn4268(*base.Module, int64, int64)
//go:linkname Fn4535 github.com/goccy/linuxwasm2go/p105.Fn4535
func Fn4535(*base.Module, int64)
//go:linkname Fn4554 github.com/goccy/linuxwasm2go/p114.Fn4554
func Fn4554(*base.Module, int64, int32) int64
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p77.Fn4556
func Fn4556(*base.Module, int64)
//go:linkname Fn5240 github.com/goccy/linuxwasm2go/p113.Fn5240
func Fn5240(*base.Module, int64) int32
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5345 github.com/goccy/linuxwasm2go/p113.Fn5345
func Fn5345(*base.Module, int64)
//go:linkname Fn5346 github.com/goccy/linuxwasm2go/p108.Fn5346
func Fn5346(*base.Module, int64, int64, int64)
//go:linkname Fn5347 github.com/goccy/linuxwasm2go/p114.Fn5347
func Fn5347(*base.Module, int64)
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5528 github.com/goccy/linuxwasm2go/p48.Fn5528
func Fn5528(*base.Module, int64, int64, int64) int64
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p105.Fn5552
func Fn5552(*base.Module, int64)
//go:linkname Fn5557 github.com/goccy/linuxwasm2go/p98.Fn5557
func Fn5557(*base.Module, int64) int64
//go:linkname Fn5568 github.com/goccy/linuxwasm2go/p88.Fn5568
func Fn5568(*base.Module, int64, int64, int32) int64
//go:linkname Fn5576 github.com/goccy/linuxwasm2go/p111.Fn5576
func Fn5576(*base.Module, int64)
//go:linkname Fn5577 github.com/goccy/linuxwasm2go/p92.Fn5577
func Fn5577(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn7271 github.com/goccy/linuxwasm2go/p110.Fn7271
func Fn7271(*base.Module, int64)
//go:linkname Fn7326 github.com/goccy/linuxwasm2go/p45.Fn7326
func Fn7326(*base.Module, int64)
//go:linkname Fn7333 github.com/goccy/linuxwasm2go/p80.Fn7333
func Fn7333(*base.Module, int64)
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p105.Fn7392
func Fn7392(*base.Module, int64)
//go:linkname Fn7399 github.com/goccy/linuxwasm2go/p79.Fn7399
func Fn7399(*base.Module, int64) int32
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p114.Fn7407
func Fn7407(*base.Module)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8250 github.com/goccy/linuxwasm2go/p44.Fn8250
func Fn8250(*base.Module, int64, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p108.Fn8252
func Fn8252(*base.Module, int64, int64)
//go:linkname Fn8253 github.com/goccy/linuxwasm2go/p105.Fn8253
func Fn8253(*base.Module, int64, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p107.Fn8254
func Fn8254(*base.Module, int64, int64)
//go:linkname Fn8255 github.com/goccy/linuxwasm2go/p103.Fn8255
func Fn8255(*base.Module, int64, int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p60.Fn8299
func Fn8299(*base.Module, int64, int64) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p103.Fn8315
func Fn8315(*base.Module, int64, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8450 github.com/goccy/linuxwasm2go/p94.Fn8450
func Fn8450(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8467 github.com/goccy/linuxwasm2go/p103.Fn8467
func Fn8467(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p65.Fn8736
func Fn8736(*base.Module, int32)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn9194 github.com/goccy/linuxwasm2go/p78.Fn9194
func Fn9194(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn10244 github.com/goccy/linuxwasm2go/p82.Fn10244
func Fn10244(*base.Module, int64, int64) int64
//go:linkname Fn10246 github.com/goccy/linuxwasm2go/p75.Fn10246
func Fn10246(*base.Module, int64, int64) int32
//go:linkname Fn10247 github.com/goccy/linuxwasm2go/p74.Fn10247
func Fn10247(*base.Module, int64, int64, int64, int32)
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p76.Fn10248
func Fn10248(*base.Module, int64, int64)
//go:linkname Fn11461 github.com/goccy/linuxwasm2go/p110.Fn11461
func Fn11461(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11571 github.com/goccy/linuxwasm2go/p111.Fn11571
func Fn11571(*base.Module, int64, int32)
//go:linkname Fn11610 github.com/goccy/linuxwasm2go/p52.Fn11610
func Fn11610(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11659 github.com/goccy/linuxwasm2go/p92.Fn11659
func Fn11659(*base.Module, int64, int64) int32
//go:linkname Fn11660 github.com/goccy/linuxwasm2go/p82.Fn11660
func Fn11660(*base.Module, int64, int64, int64, int32)
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p113.Fn12056
func Fn12056(*base.Module, int64)
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12627 github.com/goccy/linuxwasm2go/p108.Fn12627
func Fn12627(*base.Module, int64, int32, int32, int64, int32, int32) int64
//go:linkname Fn13642 github.com/goccy/linuxwasm2go/p90.Fn13642
func Fn13642(*base.Module, int64)
//go:linkname Fn13645 github.com/goccy/linuxwasm2go/p49.Fn13645
func Fn13645(*base.Module, int64, int64, int32) int32
//go:linkname Fn13646 github.com/goccy/linuxwasm2go/p87.Fn13646
func Fn13646(*base.Module, int64, int64, int64) int32
//go:linkname Fn13650 github.com/goccy/linuxwasm2go/p100.Fn13650
func Fn13650(*base.Module, int64)
//go:linkname Fn13655 github.com/goccy/linuxwasm2go/p81.Fn13655
func Fn13655(*base.Module, int64, int64)
//go:linkname Fn13670 github.com/goccy/linuxwasm2go/p81.Fn13670
func Fn13670(*base.Module, int64, int64)
//go:linkname Fn13671 github.com/goccy/linuxwasm2go/p87.Fn13671
func Fn13671(*base.Module, int64, int64)
//go:linkname Fn13672 github.com/goccy/linuxwasm2go/p79.Fn13672
func Fn13672(*base.Module, int64, int64, int32)
//go:linkname Fn13698 github.com/goccy/linuxwasm2go/p114.Fn13698
func Fn13698(*base.Module, int64)
//go:linkname Fn13955 github.com/goccy/linuxwasm2go/p92.Fn13955
func Fn13955(*base.Module, int64, int32, int32) int32
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p104.Fn14091
func Fn14091(*base.Module, int64)
//go:linkname Fn14094 github.com/goccy/linuxwasm2go/p82.Fn14094
func Fn14094(*base.Module, int64)
//go:linkname Fn14095 github.com/goccy/linuxwasm2go/p61.Fn14095
func Fn14095(*base.Module, int32, int32, int64, int32, int32, int64, int32)
//go:linkname Fn14098 github.com/goccy/linuxwasm2go/p54.Fn14098
func Fn14098(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn14107 github.com/goccy/linuxwasm2go/p60.Fn14107
func Fn14107(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn14108 github.com/goccy/linuxwasm2go/p64.Fn14108
func Fn14108(*base.Module, int64, int64, int64)
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14129 github.com/goccy/linuxwasm2go/p109.Fn14129
func Fn14129(*base.Module, int64, int32, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn17027 github.com/goccy/linuxwasm2go/p61.Fn17027
func Fn17027(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17028 github.com/goccy/linuxwasm2go/p60.Fn17028
func Fn17028(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17029 github.com/goccy/linuxwasm2go/p58.Fn17029
func Fn17029(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17030 github.com/goccy/linuxwasm2go/p59.Fn17030
func Fn17030(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17033 github.com/goccy/linuxwasm2go/p60.Fn17033
func Fn17033(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn17034 github.com/goccy/linuxwasm2go/p56.Fn17034
func Fn17034(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn17036 github.com/goccy/linuxwasm2go/p73.Fn17036
func Fn17036(*base.Module, int64, int64, int32, int64) int64
