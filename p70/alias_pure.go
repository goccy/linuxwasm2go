//go:build !(linux || darwin) || !arm64 && !amd64

package p70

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
//go:linkname Fn295 github.com/goccy/linuxwasm2go/p44.Fn295
func Fn295(*base.Module, int64) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p85.Fn335
func Fn335(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn336 github.com/goccy/linuxwasm2go/p82.Fn336
func Fn336(*base.Module, int32, int64, int32) int32
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn373 github.com/goccy/linuxwasm2go/p108.Fn373
func Fn373(*base.Module, int32)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn439 github.com/goccy/linuxwasm2go/p92.Fn439
func Fn439(*base.Module, int64)
//go:linkname Fn453 github.com/goccy/linuxwasm2go/p64.Fn453
func Fn453(*base.Module, int32, int64, int64, int32, int32) int32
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
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1003 github.com/goccy/linuxwasm2go/p69.Fn1003
func Fn1003(*base.Module, int64)
//go:linkname Fn1025 github.com/goccy/linuxwasm2go/p29.Fn1025
func Fn1025(*base.Module, int64, int64, int32)
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p111.Fn1215
func Fn1215(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p110.Fn1234
func Fn1234(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p109.Fn1239
func Fn1239(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p114.Fn1319
func Fn1319(*base.Module, int64)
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
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p109.Fn1326
func Fn1326(*base.Module, int64) int32
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p108.Fn1332
func Fn1332(*base.Module, int64, int64) int32
//go:linkname Fn1334 github.com/goccy/linuxwasm2go/p108.Fn1334
func Fn1334(*base.Module, int64, int64) int32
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
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1604 github.com/goccy/linuxwasm2go/p89.Fn1604
func Fn1604(*base.Module, int64, int64, int64) int32
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1633 github.com/goccy/linuxwasm2go/p78.Fn1633
func Fn1633(*base.Module, int64, int64) int32
//go:linkname Fn1657 github.com/goccy/linuxwasm2go/p114.Fn1657
func Fn1657(*base.Module, int64) int32
//go:linkname Fn1662 github.com/goccy/linuxwasm2go/p88.Fn1662
func Fn1662(*base.Module, int64, int64) int32
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1722 github.com/goccy/linuxwasm2go/p114.Fn1722
func Fn1722(*base.Module, int64, int64)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p110.Fn2099
func Fn2099(*base.Module, int64, int64) int64
//go:linkname Fn2303 github.com/goccy/linuxwasm2go/p103.Fn2303
func Fn2303(*base.Module, int64, int64)
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p108.Fn2481
func Fn2481(*base.Module, int64, int32)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2496 github.com/goccy/linuxwasm2go/p103.Fn2496
func Fn2496(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p114.Fn2626
func Fn2626(*base.Module, int64, int64, int64) int64
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p98.Fn2681
func Fn2681(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2850 github.com/goccy/linuxwasm2go/p78.Fn2850
func Fn2850(*base.Module, int64, int32, int32)
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p80.Fn2853
func Fn2853(*base.Module, int64, int32)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2967 github.com/goccy/linuxwasm2go/p86.Fn2967
func Fn2967(*base.Module, int64, int64) int32
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p79.Fn2971
func Fn2971(*base.Module, int64, int64) int32
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p79.Fn2972
func Fn2972(*base.Module, int64, int64) int32
//go:linkname Fn3159 github.com/goccy/linuxwasm2go/p53.Fn3159
func Fn3159(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3212 github.com/goccy/linuxwasm2go/p111.Fn3212
func Fn3212(*base.Module, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3261 github.com/goccy/linuxwasm2go/p84.Fn3261
func Fn3261(*base.Module, int64, int64, int64)
//go:linkname Fn3262 github.com/goccy/linuxwasm2go/p45.Fn3262
func Fn3262(*base.Module, int64, int64, int32, int32, int32) int32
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
//go:linkname Fn3279 github.com/goccy/linuxwasm2go/p42.Fn3279
func Fn3279(*base.Module, int64, int64, int64)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3607 github.com/goccy/linuxwasm2go/p62.Fn3607
func Fn3607(*base.Module, int64) int64
//go:linkname Fn3611 github.com/goccy/linuxwasm2go/p69.Fn3611
func Fn3611(*base.Module, int64)
//go:linkname Fn3632 github.com/goccy/linuxwasm2go/p82.Fn3632
func Fn3632(*base.Module, int64) int32
//go:linkname Fn3640 github.com/goccy/linuxwasm2go/p78.Fn3640
func Fn3640(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3670 github.com/goccy/linuxwasm2go/p114.Fn3670
func Fn3670(*base.Module, int64, int64, int32) int64
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3728 github.com/goccy/linuxwasm2go/p115.Fn3728
func Fn3728(*base.Module, int64) int64
//go:linkname Fn3729 github.com/goccy/linuxwasm2go/p114.Fn3729
func Fn3729(*base.Module, int64, int64)
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p81.Fn3734
func Fn3734(*base.Module, int32, int64, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p112.Fn3753
func Fn3753(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3888 github.com/goccy/linuxwasm2go/p114.Fn3888
func Fn3888(*base.Module, int64)
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p80.Fn3897
func Fn3897(*base.Module, int64, int32, int64) int32
//go:linkname Fn3926 github.com/goccy/linuxwasm2go/p78.Fn3926
func Fn3926(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3990 github.com/goccy/linuxwasm2go/p107.Fn3990
func Fn3990(*base.Module, int64, int32, int32)
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p105.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4013 github.com/goccy/linuxwasm2go/p113.Fn4013
func Fn4013(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4024 github.com/goccy/linuxwasm2go/p113.Fn4024
func Fn4024(*base.Module, int64) int64
//go:linkname Fn4026 github.com/goccy/linuxwasm2go/p98.Fn4026
func Fn4026(*base.Module, int64) int64
//go:linkname Fn4048 github.com/goccy/linuxwasm2go/p97.Fn4048
func Fn4048(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4058 github.com/goccy/linuxwasm2go/p98.Fn4058
func Fn4058(*base.Module, int64, int64)
//go:linkname Fn4069 github.com/goccy/linuxwasm2go/p87.Fn4069
func Fn4069(*base.Module, int64)
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p112.Fn4087
func Fn4087(*base.Module, int64)
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4104 github.com/goccy/linuxwasm2go/p111.Fn4104
func Fn4104(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p114.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4117 github.com/goccy/linuxwasm2go/p107.Fn4117
func Fn4117(*base.Module, int64) int64
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4123 github.com/goccy/linuxwasm2go/p86.Fn4123
func Fn4123(*base.Module, int64)
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p68.Fn4129
func Fn4129(*base.Module, int64, int32) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p58.Fn4169
func Fn4169(*base.Module, int64, int64) int64
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p114.Fn4182
func Fn4182(*base.Module, int32) int64
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4241 github.com/goccy/linuxwasm2go/p97.Fn4241
func Fn4241(*base.Module, int64, int64)
//go:linkname Fn4242 github.com/goccy/linuxwasm2go/p101.Fn4242
func Fn4242(*base.Module, int64)
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4324 github.com/goccy/linuxwasm2go/p98.Fn4324
func Fn4324(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4423 github.com/goccy/linuxwasm2go/p109.Fn4423
func Fn4423(*base.Module, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4476 github.com/goccy/linuxwasm2go/p67.Fn4476
func Fn4476(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn4504 github.com/goccy/linuxwasm2go/p112.Fn4504
func Fn4504(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4854 github.com/goccy/linuxwasm2go/p112.Fn4854
func Fn4854(*base.Module, int64)
//go:linkname Fn4925 github.com/goccy/linuxwasm2go/p43.Fn4925
func Fn4925(*base.Module, int64, int32) int32
//go:linkname Fn5054 github.com/goccy/linuxwasm2go/p62.Fn5054
func Fn5054(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn5117 github.com/goccy/linuxwasm2go/p95.Fn5117
func Fn5117(*base.Module, int64, int64)
//go:linkname Fn5244 github.com/goccy/linuxwasm2go/p108.Fn5244
func Fn5244(*base.Module, int64)
//go:linkname Fn5339 github.com/goccy/linuxwasm2go/p112.Fn5339
func Fn5339(*base.Module, int64)
//go:linkname Fn5341 github.com/goccy/linuxwasm2go/p102.Fn5341
func Fn5341(*base.Module, int64, int64) int64
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p94.Fn5594
func Fn5594(*base.Module, int64, int64, int32) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5704 github.com/goccy/linuxwasm2go/p3.Fn5704
func Fn5704(*base.Module, int64, int64, int64, int32, int64, int32, int64, int32, int32, int32, int32) int64
//go:linkname Fn5720 github.com/goccy/linuxwasm2go/p107.Fn5720
func Fn5720(*base.Module, int64, int64, int64) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5746 github.com/goccy/linuxwasm2go/p3.Fn5746
func Fn5746(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5773 github.com/goccy/linuxwasm2go/p111.Fn5773
func Fn5773(*base.Module, int64, int64) int32
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p28.Fn5846
func Fn5846(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn5882 github.com/goccy/linuxwasm2go/p75.Fn5882
func Fn5882(*base.Module, int64, int64, int64, int32, int64, int32) int32
//go:linkname Fn5884 github.com/goccy/linuxwasm2go/p93.Fn5884
func Fn5884(*base.Module, int64, int64, int64) int64
//go:linkname Fn5890 github.com/goccy/linuxwasm2go/p24.Fn5890
func Fn5890(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5937 github.com/goccy/linuxwasm2go/p112.Fn5937
func Fn5937(*base.Module, int64, int32, int32) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p103.Fn5957
func Fn5957(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5960 github.com/goccy/linuxwasm2go/p107.Fn5960
func Fn5960(*base.Module, int32, int64) int64
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn5981 github.com/goccy/linuxwasm2go/p60.Fn5981
func Fn5981(*base.Module, int64)
//go:linkname Fn6063 github.com/goccy/linuxwasm2go/p84.Fn6063
func Fn6063(*base.Module, int64, int64, int64)
//go:linkname Fn6077 github.com/goccy/linuxwasm2go/p54.Fn6077
func Fn6077(*base.Module, int64, int64) int32
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p52.Fn6110
func Fn6110(*base.Module, int64, int64) int32
//go:linkname Fn6133 github.com/goccy/linuxwasm2go/p106.Fn6133
func Fn6133(*base.Module, int64) int32
//go:linkname Fn6174 github.com/goccy/linuxwasm2go/p58.Fn6174
func Fn6174(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6179 github.com/goccy/linuxwasm2go/p101.Fn6179
func Fn6179(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn6189 github.com/goccy/linuxwasm2go/p41.Fn6189
func Fn6189(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6542 github.com/goccy/linuxwasm2go/p80.Fn6542
func Fn6542(*base.Module, int64) int32
//go:linkname Fn6753 github.com/goccy/linuxwasm2go/p82.Fn6753
func Fn6753(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6764 github.com/goccy/linuxwasm2go/p85.Fn6764
func Fn6764(*base.Module, int64, int32)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p60.Fn6843
func Fn6843(*base.Module, int64, int64, int32) int32
//go:linkname Fn6852 github.com/goccy/linuxwasm2go/p110.Fn6852
func Fn6852(*base.Module, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7524 github.com/goccy/linuxwasm2go/p87.Fn7524
func Fn7524(*base.Module, int64, int64) int32
//go:linkname Fn7534 github.com/goccy/linuxwasm2go/p112.Fn7534
func Fn7534(*base.Module, int64, int64, int64) int32
//go:linkname Fn7543 github.com/goccy/linuxwasm2go/p112.Fn7543
func Fn7543(*base.Module, int64, int64) int32
//go:linkname Fn7567 github.com/goccy/linuxwasm2go/p112.Fn7567
func Fn7567(*base.Module, int64) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7685 github.com/goccy/linuxwasm2go/p103.Fn7685
func Fn7685(*base.Module, int64, int64)
//go:linkname Fn7788 github.com/goccy/linuxwasm2go/p36.Fn7788
func Fn7788(*base.Module, int64, int64) int64
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7871 github.com/goccy/linuxwasm2go/p87.Fn7871
func Fn7871(*base.Module, int64)
//go:linkname Fn8050 github.com/goccy/linuxwasm2go/p82.Fn8050
func Fn8050(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p112.Fn8211
func Fn8211(*base.Module, int64) int32
//go:linkname Fn8223 github.com/goccy/linuxwasm2go/p107.Fn8223
func Fn8223(*base.Module, int64, int32, int32)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8273 github.com/goccy/linuxwasm2go/p101.Fn8273
func Fn8273(*base.Module, int64, int64) int64
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p100.Fn8274
func Fn8274(*base.Module, int64, int64, int64) int64
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p99.Fn8275
func Fn8275(*base.Module, int64, int64, int64) int64
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8367 github.com/goccy/linuxwasm2go/p23.Fn8367
func Fn8367(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8481 github.com/goccy/linuxwasm2go/p87.Fn8481
func Fn8481(*base.Module, int64) int32
//go:linkname Fn8491 github.com/goccy/linuxwasm2go/p111.Fn8491
func Fn8491(*base.Module, int64)
//go:linkname Fn8672 github.com/goccy/linuxwasm2go/p114.Fn8672
func Fn8672(*base.Module, int64)
//go:linkname Fn8674 github.com/goccy/linuxwasm2go/p94.Fn8674
func Fn8674(*base.Module, int64, int64)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p97.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p113.Fn8723
func Fn8723(*base.Module, int64) int32
//go:linkname Fn8725 github.com/goccy/linuxwasm2go/p112.Fn8725
func Fn8725(*base.Module, int64)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p96.Fn8927
func Fn8927(*base.Module, int64)
//go:linkname Fn8929 github.com/goccy/linuxwasm2go/p66.Fn8929
func Fn8929(*base.Module, int64)
//go:linkname Fn8959 github.com/goccy/linuxwasm2go/p90.Fn8959
func Fn8959(*base.Module, int64) int64
//go:linkname Fn8961 github.com/goccy/linuxwasm2go/p113.Fn8961
func Fn8961(*base.Module, int64)
//go:linkname Fn8962 github.com/goccy/linuxwasm2go/p103.Fn8962
func Fn8962(*base.Module, int64)
//go:linkname Fn8964 github.com/goccy/linuxwasm2go/p77.Fn8964
func Fn8964(*base.Module, int64, int64) int64
//go:linkname Fn8972 github.com/goccy/linuxwasm2go/p29.Fn8972
func Fn8972(*base.Module, int64) int32
//go:linkname Fn9162 github.com/goccy/linuxwasm2go/p63.Fn9162
func Fn9162(*base.Module, int64)
//go:linkname Fn9173 github.com/goccy/linuxwasm2go/p107.Fn9173
func Fn9173(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9179 github.com/goccy/linuxwasm2go/p109.Fn9179
func Fn9179(*base.Module, int64)
//go:linkname Fn9278 github.com/goccy/linuxwasm2go/p80.Fn9278
func Fn9278(*base.Module, int64, int64, int64, int64)
//go:linkname Fn9279 github.com/goccy/linuxwasm2go/p100.Fn9279
func Fn9279(*base.Module, int64, int64)
//go:linkname Fn9280 github.com/goccy/linuxwasm2go/p80.Fn9280
func Fn9280(*base.Module, int64, int64)
//go:linkname Fn9282 github.com/goccy/linuxwasm2go/p99.Fn9282
func Fn9282(*base.Module, int64, int64)
//go:linkname Fn9283 github.com/goccy/linuxwasm2go/p66.Fn9283
func Fn9283(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9787 github.com/goccy/linuxwasm2go/p113.Fn9787
func Fn9787(*base.Module, int64) int64
//go:linkname Fn9828 github.com/goccy/linuxwasm2go/p95.Fn9828
func Fn9828(*base.Module, int64, int64) int64
//go:linkname Fn9971 github.com/goccy/linuxwasm2go/p114.Fn9971
func Fn9971(*base.Module, int32) int64
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10011 github.com/goccy/linuxwasm2go/p48.Fn10011
func Fn10011(*base.Module, int64, int64, int64) int64
//go:linkname Fn10016 github.com/goccy/linuxwasm2go/p62.Fn10016
func Fn10016(*base.Module, int64, int32, int64) int32
//go:linkname Fn10100 github.com/goccy/linuxwasm2go/p92.Fn10100
func Fn10100(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11001 github.com/goccy/linuxwasm2go/p56.Fn11001
func Fn11001(*base.Module, int64, int32) int32
//go:linkname Fn11270 github.com/goccy/linuxwasm2go/p55.Fn11270
func Fn11270(*base.Module, int64, int32) int32
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11450 github.com/goccy/linuxwasm2go/p59.Fn11450
func Fn11450(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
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
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11587 github.com/goccy/linuxwasm2go/p96.Fn11587
func Fn11587(*base.Module, int64)
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p86.Fn11603
func Fn11603(*base.Module, int64, int64) int32
//go:linkname Fn11701 github.com/goccy/linuxwasm2go/p98.Fn11701
func Fn11701(*base.Module, int64)
//go:linkname Fn11702 github.com/goccy/linuxwasm2go/p97.Fn11702
func Fn11702(*base.Module, int64)
//go:linkname Fn11761 github.com/goccy/linuxwasm2go/p104.Fn11761
func Fn11761(*base.Module, int64)
//go:linkname Fn11767 github.com/goccy/linuxwasm2go/p56.Fn11767
func Fn11767(*base.Module, int64, int64) int64
//go:linkname Fn11770 github.com/goccy/linuxwasm2go/p60.Fn11770
func Fn11770(*base.Module, int64, int64) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11813 github.com/goccy/linuxwasm2go/p96.Fn11813
func Fn11813(*base.Module, int64, int32, int32) int32
//go:linkname Fn11815 github.com/goccy/linuxwasm2go/p94.Fn11815
func Fn11815(*base.Module, int64, int32, int32) int32
//go:linkname Fn11876 github.com/goccy/linuxwasm2go/p97.Fn11876
func Fn11876(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p103.Fn11882
func Fn11882(*base.Module, int64)
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p113.Fn11892
func Fn11892(*base.Module, int64)
//go:linkname Fn11893 github.com/goccy/linuxwasm2go/p100.Fn11893
func Fn11893(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12108 github.com/goccy/linuxwasm2go/p81.Fn12108
func Fn12108(*base.Module, int64, int64) int32
//go:linkname Fn12260 github.com/goccy/linuxwasm2go/p76.Fn12260
func Fn12260(*base.Module, int64) int64
//go:linkname Fn12332 github.com/goccy/linuxwasm2go/p86.Fn12332
func Fn12332(*base.Module, int64, int64) int64
//go:linkname Fn12459 github.com/goccy/linuxwasm2go/p89.Fn12459
func Fn12459(*base.Module, int64, int64, int32)
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p63.Fn13248
func Fn13248(*base.Module, int64) int64
//go:linkname Fn13465 github.com/goccy/linuxwasm2go/p88.Fn13465
func Fn13465(*base.Module, int64, int64, int32)
//go:linkname Fn13792 github.com/goccy/linuxwasm2go/p16.Fn13792
func Fn13792(*base.Module, int64, int64, int32) int64
//go:linkname Fn13888 github.com/goccy/linuxwasm2go/p38.Fn13888
func Fn13888(*base.Module, int64, int64) int32
//go:linkname Fn14445 github.com/goccy/linuxwasm2go/p66.Fn14445
func Fn14445(*base.Module, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn14699 github.com/goccy/linuxwasm2go/p104.Fn14699
func Fn14699(*base.Module, int64, int32) int32
//go:linkname Fn14744 github.com/goccy/linuxwasm2go/p78.Fn14744
func Fn14744(*base.Module, int64, int32, int32, int64, int64)
//go:linkname Fn14956 github.com/goccy/linuxwasm2go/p47.Fn14956
func Fn14956(*base.Module, int64, int32, int64, int32, int64, int32, int32, int32, int32, int64, int32, int32, int64)
//go:linkname Fn14980 github.com/goccy/linuxwasm2go/p113.Fn14980
func Fn14980(*base.Module, int64, int64, int32)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15464 github.com/goccy/linuxwasm2go/p51.Fn15464
func Fn15464(*base.Module, int64) int32
//go:linkname Fn15467 github.com/goccy/linuxwasm2go/p7.Fn15467
func Fn15467(*base.Module, int64) int32
//go:linkname Fn15469 github.com/goccy/linuxwasm2go/p40.Fn15469
func Fn15469(*base.Module, int64) int32
//go:linkname Fn15470 github.com/goccy/linuxwasm2go/p74.Fn15470
func Fn15470(*base.Module, int64) int32
//go:linkname Fn15471 github.com/goccy/linuxwasm2go/p56.Fn15471
func Fn15471(*base.Module, int64, int64, int32) int32
//go:linkname Fn15584 github.com/goccy/linuxwasm2go/p47.Fn15584
func Fn15584(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15586 github.com/goccy/linuxwasm2go/p40.Fn15586
func Fn15586(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15779 github.com/goccy/linuxwasm2go/p13.Fn15779
func Fn15779(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15837 github.com/goccy/linuxwasm2go/p79.Fn15837
func Fn15837(*base.Module, int64, int64, int64)
//go:linkname Fn15841 github.com/goccy/linuxwasm2go/p111.Fn15841
func Fn15841(*base.Module, int64) int64
//go:linkname Fn15842 github.com/goccy/linuxwasm2go/p112.Fn15842
func Fn15842(*base.Module, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15880 github.com/goccy/linuxwasm2go/p90.Fn15880
func Fn15880(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
