//go:build !(linux || darwin) || !arm64 && !amd64

package p35

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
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
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn323 github.com/goccy/linuxwasm2go/p110.Fn323
func Fn323(*base.Module, int32, int32)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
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
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn650 github.com/goccy/linuxwasm2go/p83.Fn650
func Fn650(*base.Module, int64, int32, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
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
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1261 github.com/goccy/linuxwasm2go/p63.Fn1261
func Fn1261(*base.Module, int64, int64)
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
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p96.Fn1358
func Fn1358(*base.Module, int64, int32, int32)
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1559 github.com/goccy/linuxwasm2go/p114.Fn1559
func Fn1559(*base.Module, int64)
//go:linkname Fn1560 github.com/goccy/linuxwasm2go/p90.Fn1560
func Fn1560(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p101.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p58.Fn1794
func Fn1794(*base.Module, int32)
//go:linkname Fn1816 github.com/goccy/linuxwasm2go/p59.Fn1816
func Fn1816(*base.Module, int32, int64) int32
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2571 github.com/goccy/linuxwasm2go/p108.Fn2571
func Fn2571(*base.Module, int64)
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2939 github.com/goccy/linuxwasm2go/p51.Fn2939
func Fn2939(*base.Module, int64, int64)
//go:linkname Fn3154 github.com/goccy/linuxwasm2go/p70.Fn3154
func Fn3154(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3167 github.com/goccy/linuxwasm2go/p61.Fn3167
func Fn3167(*base.Module, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn3243 github.com/goccy/linuxwasm2go/p81.Fn3243
func Fn3243(*base.Module, int64)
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
//go:linkname Fn3279 github.com/goccy/linuxwasm2go/p42.Fn3279
func Fn3279(*base.Module, int64, int64, int64)
//go:linkname Fn3293 github.com/goccy/linuxwasm2go/p55.Fn3293
func Fn3293(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3294 github.com/goccy/linuxwasm2go/p63.Fn3294
func Fn3294(*base.Module, int64, int64, int64)
//go:linkname Fn3303 github.com/goccy/linuxwasm2go/p72.Fn3303
func Fn3303(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3305 github.com/goccy/linuxwasm2go/p68.Fn3305
func Fn3305(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3307 github.com/goccy/linuxwasm2go/p109.Fn3307
func Fn3307(*base.Module, int64, int64, int64)
//go:linkname Fn3308 github.com/goccy/linuxwasm2go/p114.Fn3308
func Fn3308(*base.Module, int64)
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p104.Fn3513
func Fn3513(*base.Module, int64, int32)
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3814 github.com/goccy/linuxwasm2go/p80.Fn3814
func Fn3814(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p80.Fn3897
func Fn3897(*base.Module, int64, int32, int64) int32
//go:linkname Fn3996 github.com/goccy/linuxwasm2go/p92.Fn3996
func Fn3996(*base.Module, int64, int64) int32
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4097 github.com/goccy/linuxwasm2go/p108.Fn4097
func Fn4097(*base.Module, int64)
//go:linkname Fn4104 github.com/goccy/linuxwasm2go/p111.Fn4104
func Fn4104(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4111 github.com/goccy/linuxwasm2go/p101.Fn4111
func Fn4111(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p101.Fn4213
func Fn4213(*base.Module, int64) int32
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p104.Fn4216
func Fn4216(*base.Module, int64)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4342 github.com/goccy/linuxwasm2go/p72.Fn4342
func Fn4342(*base.Module, int64, int64, int64) int32
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4562 github.com/goccy/linuxwasm2go/p85.Fn4562
func Fn4562(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5619 github.com/goccy/linuxwasm2go/p104.Fn5619
func Fn5619(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn5625 github.com/goccy/linuxwasm2go/p111.Fn5625
func Fn5625(*base.Module, int64)
//go:linkname Fn5626 github.com/goccy/linuxwasm2go/p105.Fn5626
func Fn5626(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5633 github.com/goccy/linuxwasm2go/p61.Fn5633
func Fn5633(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn5634 github.com/goccy/linuxwasm2go/p3.Fn5634
func Fn5634(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5704 github.com/goccy/linuxwasm2go/p3.Fn5704
func Fn5704(*base.Module, int64, int64, int64, int32, int64, int32, int64, int32, int32, int32, int32) int64
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5787 github.com/goccy/linuxwasm2go/p109.Fn5787
func Fn5787(*base.Module, int64, int32) int32
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p28.Fn5846
func Fn5846(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn5858 github.com/goccy/linuxwasm2go/p99.Fn5858
func Fn5858(*base.Module, int64, int64, int64) int32
//go:linkname Fn5860 github.com/goccy/linuxwasm2go/p98.Fn5860
func Fn5860(*base.Module, int64, int64, int64) int32
//go:linkname Fn5938 github.com/goccy/linuxwasm2go/p114.Fn5938
func Fn5938(*base.Module, int64, int64, int32) int64
//go:linkname Fn5939 github.com/goccy/linuxwasm2go/p107.Fn5939
func Fn5939(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6098 github.com/goccy/linuxwasm2go/p33.Fn6098
func Fn6098(*base.Module, int64, int64) int32
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6101 github.com/goccy/linuxwasm2go/p82.Fn6101
func Fn6101(*base.Module, int64)
//go:linkname Fn6102 github.com/goccy/linuxwasm2go/p101.Fn6102
func Fn6102(*base.Module, int64, int32, int32) int32
//go:linkname Fn6103 github.com/goccy/linuxwasm2go/p106.Fn6103
func Fn6103(*base.Module, int64, int32, int32) int32
//go:linkname Fn6132 github.com/goccy/linuxwasm2go/p101.Fn6132
func Fn6132(*base.Module, int64, int32)
//go:linkname Fn6729 github.com/goccy/linuxwasm2go/p71.Fn6729
func Fn6729(*base.Module, int64)
//go:linkname Fn6731 github.com/goccy/linuxwasm2go/p99.Fn6731
func Fn6731(*base.Module, int64, int32)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p60.Fn6843
func Fn6843(*base.Module, int64, int64, int32) int32
//go:linkname Fn6914 github.com/goccy/linuxwasm2go/p114.Fn6914
func Fn6914(*base.Module, int64) int64
//go:linkname Fn6915 github.com/goccy/linuxwasm2go/p115.Fn6915
func Fn6915(*base.Module, int64, int64)
//go:linkname Fn7028 github.com/goccy/linuxwasm2go/p69.Fn7028
func Fn7028(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7030 github.com/goccy/linuxwasm2go/p83.Fn7030
func Fn7030(*base.Module, int64, int64) int32
//go:linkname Fn7036 github.com/goccy/linuxwasm2go/p65.Fn7036
func Fn7036(*base.Module, int64, int64, int32) int32
//go:linkname Fn7194 github.com/goccy/linuxwasm2go/p87.Fn7194
func Fn7194(*base.Module, int64, int64, int32) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7522 github.com/goccy/linuxwasm2go/p112.Fn7522
func Fn7522(*base.Module, int32) int32
//go:linkname Fn7541 github.com/goccy/linuxwasm2go/p111.Fn7541
func Fn7541(*base.Module, int64) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p75.Fn8005
func Fn8005(*base.Module, int64, int64)
//go:linkname Fn8012 github.com/goccy/linuxwasm2go/p43.Fn8012
func Fn8012(*base.Module, int64, int64, int32) int32
//go:linkname Fn8046 github.com/goccy/linuxwasm2go/p105.Fn8046
func Fn8046(*base.Module, int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p112.Fn8211
func Fn8211(*base.Module, int64) int32
//go:linkname Fn8240 github.com/goccy/linuxwasm2go/p74.Fn8240
func Fn8240(*base.Module, int64, int64)
//go:linkname Fn8253 github.com/goccy/linuxwasm2go/p105.Fn8253
func Fn8253(*base.Module, int64, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p107.Fn8254
func Fn8254(*base.Module, int64, int64)
//go:linkname Fn8255 github.com/goccy/linuxwasm2go/p103.Fn8255
func Fn8255(*base.Module, int64, int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8268 github.com/goccy/linuxwasm2go/p30.Fn8268
func Fn8268(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8438 github.com/goccy/linuxwasm2go/p25.Fn8438
func Fn8438(*base.Module, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8462 github.com/goccy/linuxwasm2go/p105.Fn8462
func Fn8462(*base.Module, int64, int64, int64) int64
//go:linkname Fn8481 github.com/goccy/linuxwasm2go/p87.Fn8481
func Fn8481(*base.Module, int64) int32
//go:linkname Fn8959 github.com/goccy/linuxwasm2go/p90.Fn8959
func Fn8959(*base.Module, int64) int64
//go:linkname Fn8961 github.com/goccy/linuxwasm2go/p113.Fn8961
func Fn8961(*base.Module, int64)
//go:linkname Fn8962 github.com/goccy/linuxwasm2go/p103.Fn8962
func Fn8962(*base.Module, int64)
//go:linkname Fn8963 github.com/goccy/linuxwasm2go/p84.Fn8963
func Fn8963(*base.Module, int64, int64) int64
//go:linkname Fn8964 github.com/goccy/linuxwasm2go/p77.Fn8964
func Fn8964(*base.Module, int64, int64) int64
//go:linkname Fn8967 github.com/goccy/linuxwasm2go/p72.Fn8967
func Fn8967(*base.Module, int64, int64) int64
//go:linkname Fn8972 github.com/goccy/linuxwasm2go/p29.Fn8972
func Fn8972(*base.Module, int64) int32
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
//go:linkname Fn9023 github.com/goccy/linuxwasm2go/p93.Fn9023
func Fn9023(*base.Module, int64, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9209 github.com/goccy/linuxwasm2go/p101.Fn9209
func Fn9209(*base.Module, int64, int64) int32
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9266 github.com/goccy/linuxwasm2go/p114.Fn9266
func Fn9266(*base.Module, int64)
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9681 github.com/goccy/linuxwasm2go/p15.Fn9681
func Fn9681(*base.Module, int64, int32) int32
//go:linkname Fn9690 github.com/goccy/linuxwasm2go/p30.Fn9690
func Fn9690(*base.Module, int64, int64, int64)
//go:linkname Fn9691 github.com/goccy/linuxwasm2go/p30.Fn9691
func Fn9691(*base.Module, int64)
//go:linkname Fn10265 github.com/goccy/linuxwasm2go/p114.Fn10265
func Fn10265(*base.Module, int64)
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p114.Fn10268
func Fn10268(*base.Module, int64)
//go:linkname Fn10282 github.com/goccy/linuxwasm2go/p96.Fn10282
func Fn10282(*base.Module, int64)
//go:linkname Fn10286 github.com/goccy/linuxwasm2go/p105.Fn10286
func Fn10286(*base.Module, int64)
//go:linkname Fn10287 github.com/goccy/linuxwasm2go/p29.Fn10287
func Fn10287(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn10288 github.com/goccy/linuxwasm2go/p79.Fn10288
func Fn10288(*base.Module, int64, int64, int64) int32
//go:linkname Fn10318 github.com/goccy/linuxwasm2go/p92.Fn10318
func Fn10318(*base.Module, int64, int64)
//go:linkname Fn10319 github.com/goccy/linuxwasm2go/p68.Fn10319
func Fn10319(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10320 github.com/goccy/linuxwasm2go/p113.Fn10320
func Fn10320(*base.Module, int64, int64)
//go:linkname Fn10321 github.com/goccy/linuxwasm2go/p108.Fn10321
func Fn10321(*base.Module, int64, int64)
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
//go:linkname Fn10359 github.com/goccy/linuxwasm2go/p54.Fn10359
func Fn10359(*base.Module, int64, int32, int32) int32
//go:linkname Fn10369 github.com/goccy/linuxwasm2go/p88.Fn10369
func Fn10369(*base.Module, int64) int32
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11535 github.com/goccy/linuxwasm2go/p47.Fn11535
func Fn11535(*base.Module, int64, int64) int32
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
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11605 github.com/goccy/linuxwasm2go/p36.Fn11605
func Fn11605(*base.Module, int64, int64, int64, int32)
//go:linkname Fn11612 github.com/goccy/linuxwasm2go/p75.Fn11612
func Fn11612(*base.Module, int64) int64
//go:linkname Fn11746 github.com/goccy/linuxwasm2go/p78.Fn11746
func Fn11746(*base.Module, int64, int64)
//go:linkname Fn11747 github.com/goccy/linuxwasm2go/p107.Fn11747
func Fn11747(*base.Module, int64, int64, int64) int32
//go:linkname Fn11756 github.com/goccy/linuxwasm2go/p107.Fn11756
func Fn11756(*base.Module, int64)
//go:linkname Fn11767 github.com/goccy/linuxwasm2go/p56.Fn11767
func Fn11767(*base.Module, int64, int64) int64
//go:linkname Fn11771 github.com/goccy/linuxwasm2go/p103.Fn11771
func Fn11771(*base.Module, int64, int64) int64
//go:linkname Fn11776 github.com/goccy/linuxwasm2go/p100.Fn11776
func Fn11776(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn12107 github.com/goccy/linuxwasm2go/p104.Fn12107
func Fn12107(*base.Module, int64) int32
//go:linkname Fn12511 github.com/goccy/linuxwasm2go/p82.Fn12511
func Fn12511(*base.Module, int64, int64) int32
//go:linkname Fn12528 github.com/goccy/linuxwasm2go/p51.Fn12528
func Fn12528(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn12529 github.com/goccy/linuxwasm2go/p34.Fn12529
func Fn12529(*base.Module, int64)
//go:linkname Fn12977 github.com/goccy/linuxwasm2go/p58.Fn12977
func Fn12977(*base.Module, int64, int64, int64, int64, int32, int32, int64) int32
//go:linkname Fn12980 github.com/goccy/linuxwasm2go/p77.Fn12980
func Fn12980(*base.Module, int64, int32) int64
//go:linkname Fn12985 github.com/goccy/linuxwasm2go/p85.Fn12985
func Fn12985(*base.Module, int64, int64) int32
//go:linkname Fn14720 github.com/goccy/linuxwasm2go/p106.Fn14720
func Fn14720(*base.Module, int64, int64, int64)
//go:linkname Fn14771 github.com/goccy/linuxwasm2go/p77.Fn14771
func Fn14771(*base.Module, int64, int64, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn14772 github.com/goccy/linuxwasm2go/p81.Fn14772
func Fn14772(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn14775 github.com/goccy/linuxwasm2go/p51.Fn14775
func Fn14775(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15870 github.com/goccy/linuxwasm2go/p113.Fn15870
func Fn15870(*base.Module, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p113.Fn15897
func Fn15897(*base.Module, int64, int64, int64) int32
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn17093 github.com/goccy/linuxwasm2go/p65.Fn17093
func Fn17093(*base.Module, int64, int64, int64)
