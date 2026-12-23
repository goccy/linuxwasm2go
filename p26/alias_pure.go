//go:build !(linux || darwin) || !arm64 && !amd64

package p26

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
//go:linkname Fn323 github.com/goccy/linuxwasm2go/p110.Fn323
func Fn323(*base.Module, int32, int32)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn554 github.com/goccy/linuxwasm2go/p81.Fn554
func Fn554(*base.Module, int64, int32) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p114.Fn1319
func Fn1319(*base.Module, int64)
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
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p79.Fn1353
func Fn1353(*base.Module, int64, int32, int64)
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
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p111.Fn1728
func Fn1728(*base.Module, int64) int32
//go:linkname Fn1744 github.com/goccy/linuxwasm2go/p105.Fn1744
func Fn1744(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2044 github.com/goccy/linuxwasm2go/p51.Fn2044
func Fn2044(*base.Module, int32, int32) int32
//go:linkname Fn2307 github.com/goccy/linuxwasm2go/p111.Fn2307
func Fn2307(*base.Module, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2379 github.com/goccy/linuxwasm2go/p29.Fn2379
func Fn2379(*base.Module, int32, int32, int64) int64
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2513 github.com/goccy/linuxwasm2go/p104.Fn2513
func Fn2513(*base.Module, int64, int32) int32
//go:linkname Fn2561 github.com/goccy/linuxwasm2go/p80.Fn2561
func Fn2561(*base.Module, int64, int64, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p105.Fn2605
func Fn2605(*base.Module, int32)
//go:linkname Fn2609 github.com/goccy/linuxwasm2go/p100.Fn2609
func Fn2609(*base.Module, int64, int64)
//go:linkname Fn2650 github.com/goccy/linuxwasm2go/p92.Fn2650
func Fn2650(*base.Module, int64, int32, int32) int32
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2776 github.com/goccy/linuxwasm2go/p101.Fn2776
func Fn2776(*base.Module, int64, int32, int64)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2897 github.com/goccy/linuxwasm2go/p104.Fn2897
func Fn2897(*base.Module, int64, int32, int32)
//go:linkname Fn2939 github.com/goccy/linuxwasm2go/p51.Fn2939
func Fn2939(*base.Module, int64, int64)
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p113.Fn3007
func Fn3007(*base.Module)
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p65.Fn3087
func Fn3087(*base.Module, int64, int64, int32)
//go:linkname Fn3088 github.com/goccy/linuxwasm2go/p97.Fn3088
func Fn3088(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p39.Fn3175
func Fn3175(*base.Module, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p43.Fn3177
func Fn3177(*base.Module, int64, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p71.Fn3178
func Fn3178(*base.Module, int64, int32, int32, int32)
//go:linkname Fn3212 github.com/goccy/linuxwasm2go/p111.Fn3212
func Fn3212(*base.Module, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p67.Fn3266
func Fn3266(*base.Module, int64, int32, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3460 github.com/goccy/linuxwasm2go/p80.Fn3460
func Fn3460(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn4022 github.com/goccy/linuxwasm2go/p105.Fn4022
func Fn4022(*base.Module, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p114.Fn4175
func Fn4175(*base.Module, int32) int32
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4224 github.com/goccy/linuxwasm2go/p73.Fn4224
func Fn4224(*base.Module, int64, int64, int64)
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4602 github.com/goccy/linuxwasm2go/p104.Fn4602
func Fn4602(*base.Module, int64, int32) int64
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4679 github.com/goccy/linuxwasm2go/p74.Fn4679
func Fn4679(*base.Module, int64) int32
//go:linkname Fn5585 github.com/goccy/linuxwasm2go/p100.Fn5585
func Fn5585(*base.Module, int64, int32, int64) int64
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5724 github.com/goccy/linuxwasm2go/p75.Fn5724
func Fn5724(*base.Module, int64, int64) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5755 github.com/goccy/linuxwasm2go/p51.Fn5755
func Fn5755(*base.Module, int64) int32
//go:linkname Fn5756 github.com/goccy/linuxwasm2go/p72.Fn5756
func Fn5756(*base.Module, int64, int32)
//go:linkname Fn5757 github.com/goccy/linuxwasm2go/p48.Fn5757
func Fn5757(*base.Module, int64, int64)
//go:linkname Fn5758 github.com/goccy/linuxwasm2go/p77.Fn5758
func Fn5758(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5912 github.com/goccy/linuxwasm2go/p67.Fn5912
func Fn5912(*base.Module, int64) int32
//go:linkname Fn5915 github.com/goccy/linuxwasm2go/p95.Fn5915
func Fn5915(*base.Module, int64)
//go:linkname Fn5946 github.com/goccy/linuxwasm2go/p113.Fn5946
func Fn5946(*base.Module, int64, int64) int32
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6068 github.com/goccy/linuxwasm2go/p22.Fn6068
func Fn6068(*base.Module, int64, int32) int32
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6102 github.com/goccy/linuxwasm2go/p101.Fn6102
func Fn6102(*base.Module, int64, int32, int32) int32
//go:linkname Fn6132 github.com/goccy/linuxwasm2go/p101.Fn6132
func Fn6132(*base.Module, int64, int32)
//go:linkname Fn6134 github.com/goccy/linuxwasm2go/p100.Fn6134
func Fn6134(*base.Module, int64, int32) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7594 github.com/goccy/linuxwasm2go/p112.Fn7594
func Fn7594(*base.Module, int64, int64)
//go:linkname Fn7871 github.com/goccy/linuxwasm2go/p87.Fn7871
func Fn7871(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8369 github.com/goccy/linuxwasm2go/p53.Fn8369
func Fn8369(*base.Module, int64, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p82.Fn8919
func Fn8919(*base.Module) int32
//go:linkname Fn8920 github.com/goccy/linuxwasm2go/p82.Fn8920
func Fn8920(*base.Module) int32
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p110.Fn9176
func Fn9176(*base.Module, int64, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9255 github.com/goccy/linuxwasm2go/p89.Fn9255
func Fn9255(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn9257 github.com/goccy/linuxwasm2go/p91.Fn9257
func Fn9257(*base.Module, int64, int64, int64) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9691 github.com/goccy/linuxwasm2go/p30.Fn9691
func Fn9691(*base.Module, int64)
//go:linkname Fn10109 github.com/goccy/linuxwasm2go/p92.Fn10109
func Fn10109(*base.Module, int64, int64) int32
//go:linkname Fn10144 github.com/goccy/linuxwasm2go/p84.Fn10144
func Fn10144(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn10150 github.com/goccy/linuxwasm2go/p44.Fn10150
func Fn10150(*base.Module, int64, int64, int32, int64)
//go:linkname Fn10163 github.com/goccy/linuxwasm2go/p89.Fn10163
func Fn10163(*base.Module, int64, int64, int32) int64
//go:linkname Fn10166 github.com/goccy/linuxwasm2go/p108.Fn10166
func Fn10166(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10167 github.com/goccy/linuxwasm2go/p73.Fn10167
func Fn10167(*base.Module, int64, int64, int32)
//go:linkname Fn10174 github.com/goccy/linuxwasm2go/p94.Fn10174
func Fn10174(*base.Module, int64, int32) int64
//go:linkname Fn10223 github.com/goccy/linuxwasm2go/p109.Fn10223
func Fn10223(*base.Module, int64, int64) int32
//go:linkname Fn10224 github.com/goccy/linuxwasm2go/p90.Fn10224
func Fn10224(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10229 github.com/goccy/linuxwasm2go/p103.Fn10229
func Fn10229(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn10233 github.com/goccy/linuxwasm2go/p63.Fn10233
func Fn10233(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10369 github.com/goccy/linuxwasm2go/p88.Fn10369
func Fn10369(*base.Module, int64) int32
//go:linkname Fn10372 github.com/goccy/linuxwasm2go/p91.Fn10372
func Fn10372(*base.Module, int64, int64) int32
//go:linkname Fn10535 github.com/goccy/linuxwasm2go/p96.Fn10535
func Fn10535(*base.Module, int64)
//go:linkname Fn11120 github.com/goccy/linuxwasm2go/p89.Fn11120
func Fn11120(*base.Module, int64, int64) int32
//go:linkname Fn11128 github.com/goccy/linuxwasm2go/p34.Fn11128
func Fn11128(*base.Module, int64, int64, int32) int32
//go:linkname Fn11129 github.com/goccy/linuxwasm2go/p66.Fn11129
func Fn11129(*base.Module, int64, int64, int32) int32
//go:linkname Fn11140 github.com/goccy/linuxwasm2go/p107.Fn11140
func Fn11140(*base.Module, int64, int32)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11535 github.com/goccy/linuxwasm2go/p47.Fn11535
func Fn11535(*base.Module, int64, int64) int32
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11551 github.com/goccy/linuxwasm2go/p108.Fn11551
func Fn11551(*base.Module, int64, int32)
//go:linkname Fn11552 github.com/goccy/linuxwasm2go/p81.Fn11552
func Fn11552(*base.Module, int64)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11620 github.com/goccy/linuxwasm2go/p95.Fn11620
func Fn11620(*base.Module, int64, int64, int32)
//go:linkname Fn11684 github.com/goccy/linuxwasm2go/p105.Fn11684
func Fn11684(*base.Module, int64, int64)
//go:linkname Fn11744 github.com/goccy/linuxwasm2go/p60.Fn11744
func Fn11744(*base.Module, int64, int64, int64) int32
//go:linkname Fn11745 github.com/goccy/linuxwasm2go/p60.Fn11745
func Fn11745(*base.Module, int64, int32, int64) int32
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p68.Fn11780
func Fn11780(*base.Module, int64)
//go:linkname Fn11783 github.com/goccy/linuxwasm2go/p99.Fn11783
func Fn11783(*base.Module, int64) int32
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p102.Fn11784
func Fn11784(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12107 github.com/goccy/linuxwasm2go/p104.Fn12107
func Fn12107(*base.Module, int64) int32
//go:linkname Fn12108 github.com/goccy/linuxwasm2go/p81.Fn12108
func Fn12108(*base.Module, int64, int64) int32
//go:linkname Fn12278 github.com/goccy/linuxwasm2go/p91.Fn12278
func Fn12278(*base.Module, int64, int32, int32)
//go:linkname Fn12279 github.com/goccy/linuxwasm2go/p106.Fn12279
func Fn12279(*base.Module, int64)
//go:linkname Fn12280 github.com/goccy/linuxwasm2go/p103.Fn12280
func Fn12280(*base.Module, int64) int64
//go:linkname Fn12281 github.com/goccy/linuxwasm2go/p113.Fn12281
func Fn12281(*base.Module, int64, int64)
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p94.Fn12292
func Fn12292(*base.Module, int64, int32)
//go:linkname Fn12297 github.com/goccy/linuxwasm2go/p43.Fn12297
func Fn12297(*base.Module, int64, int64) int32
//go:linkname Fn12459 github.com/goccy/linuxwasm2go/p89.Fn12459
func Fn12459(*base.Module, int64, int64, int32)
//go:linkname Fn12511 github.com/goccy/linuxwasm2go/p82.Fn12511
func Fn12511(*base.Module, int64, int64) int32
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p110.Fn12590
func Fn12590(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn12719 github.com/goccy/linuxwasm2go/p109.Fn12719
func Fn12719(*base.Module, int64)
//go:linkname Fn12720 github.com/goccy/linuxwasm2go/p102.Fn12720
func Fn12720(*base.Module, int64)
//go:linkname Fn12722 github.com/goccy/linuxwasm2go/p82.Fn12722
func Fn12722(*base.Module, int64) int32
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p105.Fn12723
func Fn12723(*base.Module, int64, int64) int32
//go:linkname Fn12726 github.com/goccy/linuxwasm2go/p64.Fn12726
func Fn12726(*base.Module, int64, int64, int32) int64
//go:linkname Fn12730 github.com/goccy/linuxwasm2go/p64.Fn12730
func Fn12730(*base.Module, int64, int64) int32
//go:linkname Fn12769 github.com/goccy/linuxwasm2go/p111.Fn12769
func Fn12769(*base.Module, int64)
//go:linkname Fn12804 github.com/goccy/linuxwasm2go/p110.Fn12804
func Fn12804(*base.Module, int64, int64) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13530 github.com/goccy/linuxwasm2go/p104.Fn13530
func Fn13530(*base.Module, int64)
//go:linkname Fn13532 github.com/goccy/linuxwasm2go/p101.Fn13532
func Fn13532(*base.Module, int64, int64)
//go:linkname Fn13542 github.com/goccy/linuxwasm2go/p69.Fn13542
func Fn13542(*base.Module, int64, int64, int64) int32
//go:linkname Fn13547 github.com/goccy/linuxwasm2go/p51.Fn13547
func Fn13547(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13556 github.com/goccy/linuxwasm2go/p76.Fn13556
func Fn13556(*base.Module, int64)
//go:linkname Fn13574 github.com/goccy/linuxwasm2go/p79.Fn13574
func Fn13574(*base.Module, int64)
//go:linkname Fn13592 github.com/goccy/linuxwasm2go/p79.Fn13592
func Fn13592(*base.Module, int64, int32)
//go:linkname Fn13724 github.com/goccy/linuxwasm2go/p24.Fn13724
func Fn13724(*base.Module, int64) int32
//go:linkname Fn13792 github.com/goccy/linuxwasm2go/p16.Fn13792
func Fn13792(*base.Module, int64, int64, int32) int64
//go:linkname Fn14003 github.com/goccy/linuxwasm2go/p114.Fn14003
func Fn14003(*base.Module, int64, int32)
//go:linkname Fn14042 github.com/goccy/linuxwasm2go/p115.Fn14042
func Fn14042(*base.Module, int64, int64) int32
//go:linkname Fn14046 github.com/goccy/linuxwasm2go/p86.Fn14046
func Fn14046(*base.Module, int64, int64) int32
//go:linkname Fn14383 github.com/goccy/linuxwasm2go/p107.Fn14383
func Fn14383(*base.Module, int64, int64) int32
//go:linkname Fn14395 github.com/goccy/linuxwasm2go/p105.Fn14395
func Fn14395(*base.Module, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15722 github.com/goccy/linuxwasm2go/p109.Fn15722
func Fn15722(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15839 github.com/goccy/linuxwasm2go/p111.Fn15839
func Fn15839(*base.Module, int64) int64
//go:linkname Fn15850 github.com/goccy/linuxwasm2go/p64.Fn15850
func Fn15850(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn15852 github.com/goccy/linuxwasm2go/p79.Fn15852
func Fn15852(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15877 github.com/goccy/linuxwasm2go/p114.Fn15877
func Fn15877(*base.Module, int64, int64, int32) int64
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
