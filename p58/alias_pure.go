//go:build !(linux || darwin) || !arm64 && !amd64

package p58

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
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p112.Fn266
func Fn266(*base.Module, int64, int64, int32)
//go:linkname Fn290 github.com/goccy/linuxwasm2go/p113.Fn290
func Fn290(*base.Module, int64)
//go:linkname Fn316 github.com/goccy/linuxwasm2go/p114.Fn316
func Fn316(*base.Module) int32
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn321 github.com/goccy/linuxwasm2go/p86.Fn321
func Fn321(*base.Module, int32) int64
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p114.Fn422
func Fn422(*base.Module, int64, int32) int32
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
//go:linkname Fn575 github.com/goccy/linuxwasm2go/p57.Fn575
func Fn575(*base.Module, int64, int64)
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn620 github.com/goccy/linuxwasm2go/p89.Fn620
func Fn620(*base.Module, int64, int64)
//go:linkname Fn628 github.com/goccy/linuxwasm2go/p66.Fn628
func Fn628(*base.Module, int64, int32)
//go:linkname Fn631 github.com/goccy/linuxwasm2go/p110.Fn631
func Fn631(*base.Module, int64, int32) int64
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn886 github.com/goccy/linuxwasm2go/p115.Fn886
func Fn886(*base.Module, int64)
//go:linkname Fn887 github.com/goccy/linuxwasm2go/p114.Fn887
func Fn887(*base.Module, int64) int32
//go:linkname Fn888 github.com/goccy/linuxwasm2go/p110.Fn888
func Fn888(*base.Module, int64, int64)
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn902 github.com/goccy/linuxwasm2go/p114.Fn902
func Fn902(*base.Module, int64, int64, int32)
//go:linkname Fn903 github.com/goccy/linuxwasm2go/p107.Fn903
func Fn903(*base.Module, int64, int64, int32)
//go:linkname Fn905 github.com/goccy/linuxwasm2go/p103.Fn905
func Fn905(*base.Module, int64, int64)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn912 github.com/goccy/linuxwasm2go/p83.Fn912
func Fn912(*base.Module, int64, int32)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn939 github.com/goccy/linuxwasm2go/p114.Fn939
func Fn939(*base.Module, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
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
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p45.Fn1322
func Fn1322(*base.Module, int64, int32) int32
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1360 github.com/goccy/linuxwasm2go/p99.Fn1360
func Fn1360(*base.Module, int64)
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p114.Fn1361
func Fn1361(*base.Module, int64)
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
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1405 github.com/goccy/linuxwasm2go/p75.Fn1405
func Fn1405(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p111.Fn1454
func Fn1454(*base.Module) int32
//go:linkname Fn1463 github.com/goccy/linuxwasm2go/p99.Fn1463
func Fn1463(*base.Module, int64, int32) int32
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1560 github.com/goccy/linuxwasm2go/p90.Fn1560
func Fn1560(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p101.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p111.Fn1571
func Fn1571(*base.Module, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1820 github.com/goccy/linuxwasm2go/p57.Fn1820
func Fn1820(*base.Module, int32)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2074 github.com/goccy/linuxwasm2go/p112.Fn2074
func Fn2074(*base.Module, int32, int64)
//go:linkname Fn2086 github.com/goccy/linuxwasm2go/p114.Fn2086
func Fn2086(*base.Module, int32) int32
//go:linkname Fn2094 github.com/goccy/linuxwasm2go/p64.Fn2094
func Fn2094(*base.Module, int64) int32
//go:linkname Fn2111 github.com/goccy/linuxwasm2go/p81.Fn2111
func Fn2111(*base.Module, int64)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p52.Fn2112
func Fn2112(*base.Module, int64, int32) int32
//go:linkname Fn2119 github.com/goccy/linuxwasm2go/p59.Fn2119
func Fn2119(*base.Module, int64) int32
//go:linkname Fn2216 github.com/goccy/linuxwasm2go/p44.Fn2216
func Fn2216(*base.Module, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2367 github.com/goccy/linuxwasm2go/p110.Fn2367
func Fn2367(*base.Module, int64, int64)
//go:linkname Fn2368 github.com/goccy/linuxwasm2go/p106.Fn2368
func Fn2368(*base.Module, int32, int64) int32
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p99.Fn2401
func Fn2401(*base.Module, int64, int32)
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p108.Fn2481
func Fn2481(*base.Module, int64, int32)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2604 github.com/goccy/linuxwasm2go/p89.Fn2604
func Fn2604(*base.Module, int64, int64)
//go:linkname Fn2682 github.com/goccy/linuxwasm2go/p59.Fn2682
func Fn2682(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2933 github.com/goccy/linuxwasm2go/p80.Fn2933
func Fn2933(*base.Module, int64, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p102.Fn3098
func Fn3098(*base.Module, int64, int64, int32, int64)
//go:linkname Fn3107 github.com/goccy/linuxwasm2go/p59.Fn3107
func Fn3107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p39.Fn3175
func Fn3175(*base.Module, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p111.Fn3188
func Fn3188(*base.Module, int64, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3263 github.com/goccy/linuxwasm2go/p88.Fn3263
func Fn3263(*base.Module, int64, int32, int64)
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p67.Fn3266
func Fn3266(*base.Module, int64, int32, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p63.Fn3407
func Fn3407(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3480 github.com/goccy/linuxwasm2go/p88.Fn3480
func Fn3480(*base.Module, int64, int32, int64)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3540 github.com/goccy/linuxwasm2go/p87.Fn3540
func Fn3540(*base.Module, int64, int64, int32) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3710 github.com/goccy/linuxwasm2go/p89.Fn3710
func Fn3710(*base.Module, int64, int64, int64) int64
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3797 github.com/goccy/linuxwasm2go/p61.Fn3797
func Fn3797(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn3814 github.com/goccy/linuxwasm2go/p80.Fn3814
func Fn3814(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3815 github.com/goccy/linuxwasm2go/p114.Fn3815
func Fn3815(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3990 github.com/goccy/linuxwasm2go/p107.Fn3990
func Fn3990(*base.Module, int64, int32, int32)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p94.Fn4071
func Fn4071(*base.Module, int64, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p34.Fn4073
func Fn4073(*base.Module, int64, int64, int32)
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p112.Fn4087
func Fn4087(*base.Module, int64)
//go:linkname Fn4090 github.com/goccy/linuxwasm2go/p111.Fn4090
func Fn4090(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4389 github.com/goccy/linuxwasm2go/p62.Fn4389
func Fn4389(*base.Module, int64, int64) int32
//go:linkname Fn4390 github.com/goccy/linuxwasm2go/p108.Fn4390
func Fn4390(*base.Module, int64, int64)
//go:linkname Fn4401 github.com/goccy/linuxwasm2go/p110.Fn4401
func Fn4401(*base.Module, int64, int64) int32
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p111.Fn4424
func Fn4424(*base.Module, int64, int32) int32
//go:linkname Fn4505 github.com/goccy/linuxwasm2go/p111.Fn4505
func Fn4505(*base.Module, int64, int32) int32
//go:linkname Fn4524 github.com/goccy/linuxwasm2go/p103.Fn4524
func Fn4524(*base.Module, int64, int64) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4562 github.com/goccy/linuxwasm2go/p85.Fn4562
func Fn4562(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5011 github.com/goccy/linuxwasm2go/p89.Fn5011
func Fn5011(*base.Module, int64, int64) int32
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5964 github.com/goccy/linuxwasm2go/p65.Fn5964
func Fn5964(*base.Module, int64, int32, int64, int32, int64, int64, int64, int64)
//go:linkname Fn6172 github.com/goccy/linuxwasm2go/p54.Fn6172
func Fn6172(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6542 github.com/goccy/linuxwasm2go/p80.Fn6542
func Fn6542(*base.Module, int64) int32
//go:linkname Fn7157 github.com/goccy/linuxwasm2go/p54.Fn7157
func Fn7157(*base.Module, int64) int64
//go:linkname Fn7194 github.com/goccy/linuxwasm2go/p87.Fn7194
func Fn7194(*base.Module, int64, int64, int32) int64
//go:linkname Fn7197 github.com/goccy/linuxwasm2go/p50.Fn7197
func Fn7197(*base.Module, int64, int64) int32
//go:linkname Fn7198 github.com/goccy/linuxwasm2go/p78.Fn7198
func Fn7198(*base.Module, int64, int64) int32
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p72.Fn7265
func Fn7265(*base.Module, int64, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7533 github.com/goccy/linuxwasm2go/p95.Fn7533
func Fn7533(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7579 github.com/goccy/linuxwasm2go/p112.Fn7579
func Fn7579(*base.Module, int64)
//go:linkname Fn7594 github.com/goccy/linuxwasm2go/p112.Fn7594
func Fn7594(*base.Module, int64, int64)
//go:linkname Fn7688 github.com/goccy/linuxwasm2go/p112.Fn7688
func Fn7688(*base.Module, int64)
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7762 github.com/goccy/linuxwasm2go/p112.Fn7762
func Fn7762(*base.Module, int64, int64)
//go:linkname Fn7770 github.com/goccy/linuxwasm2go/p114.Fn7770
func Fn7770(*base.Module, int64) int32
//go:linkname Fn7774 github.com/goccy/linuxwasm2go/p108.Fn7774
func Fn7774(*base.Module, int64, int32)
//go:linkname Fn7812 github.com/goccy/linuxwasm2go/p89.Fn7812
func Fn7812(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7959 github.com/goccy/linuxwasm2go/p41.Fn7959
func Fn7959(*base.Module, int64) int32
//go:linkname Fn7995 github.com/goccy/linuxwasm2go/p104.Fn7995
func Fn7995(*base.Module, int64)
//go:linkname Fn8100 github.com/goccy/linuxwasm2go/p114.Fn8100
func Fn8100(*base.Module, int64)
//go:linkname Fn8128 github.com/goccy/linuxwasm2go/p17.Fn8128
func Fn8128(*base.Module, int64, int32) int32
//go:linkname Fn8140 github.com/goccy/linuxwasm2go/p109.Fn8140
func Fn8140(*base.Module, int64, int64)
//go:linkname Fn8142 github.com/goccy/linuxwasm2go/p103.Fn8142
func Fn8142(*base.Module, int64, int64, int64)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8258 github.com/goccy/linuxwasm2go/p112.Fn8258
func Fn8258(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8259 github.com/goccy/linuxwasm2go/p112.Fn8259
func Fn8259(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8277 github.com/goccy/linuxwasm2go/p113.Fn8277
func Fn8277(*base.Module, int64) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8353 github.com/goccy/linuxwasm2go/p79.Fn8353
func Fn8353(*base.Module, int64, int64, int64) int64
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8462 github.com/goccy/linuxwasm2go/p105.Fn8462
func Fn8462(*base.Module, int64, int64, int64) int64
//go:linkname Fn8600 github.com/goccy/linuxwasm2go/p112.Fn8600
func Fn8600(*base.Module, int64)
//go:linkname Fn8629 github.com/goccy/linuxwasm2go/p68.Fn8629
func Fn8629(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p98.Fn8700
func Fn8700(*base.Module, int64, int64, int32) int32
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p92.Fn8760
func Fn8760(*base.Module, int32, int32)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8923 github.com/goccy/linuxwasm2go/p112.Fn8923
func Fn8923(*base.Module, int32) int32
//go:linkname Fn9137 github.com/goccy/linuxwasm2go/p97.Fn9137
func Fn9137(*base.Module, int64, int32, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9252 github.com/goccy/linuxwasm2go/p113.Fn9252
func Fn9252(*base.Module, int64, int64, int64)
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9715 github.com/goccy/linuxwasm2go/p89.Fn9715
func Fn9715(*base.Module, int64, int64, int64) int64
//go:linkname Fn9746 github.com/goccy/linuxwasm2go/p77.Fn9746
func Fn9746(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn9747 github.com/goccy/linuxwasm2go/p104.Fn9747
func Fn9747(*base.Module, int64, int32, int64)
//go:linkname Fn10586 github.com/goccy/linuxwasm2go/p110.Fn10586
func Fn10586(*base.Module, int64, int64, int32)
//go:linkname Fn11289 github.com/goccy/linuxwasm2go/p70.Fn11289
func Fn11289(*base.Module, int64, int32, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11454 github.com/goccy/linuxwasm2go/p110.Fn11454
func Fn11454(*base.Module, int64) int64
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11536 github.com/goccy/linuxwasm2go/p80.Fn11536
func Fn11536(*base.Module, int64, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11704 github.com/goccy/linuxwasm2go/p113.Fn11704
func Fn11704(*base.Module, int64) int32
//go:linkname Fn11709 github.com/goccy/linuxwasm2go/p111.Fn11709
func Fn11709(*base.Module, int64, int32) int64
//go:linkname Fn11841 github.com/goccy/linuxwasm2go/p65.Fn11841
func Fn11841(*base.Module, int64)
//go:linkname Fn11845 github.com/goccy/linuxwasm2go/p45.Fn11845
func Fn11845(*base.Module, int32, int64, int32, int64, int32, int32) int64
//go:linkname Fn11880 github.com/goccy/linuxwasm2go/p99.Fn11880
func Fn11880(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p77.Fn11912
func Fn11912(*base.Module, int64)
//go:linkname Fn11919 github.com/goccy/linuxwasm2go/p37.Fn11919
func Fn11919(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn11983 github.com/goccy/linuxwasm2go/p73.Fn11983
func Fn11983(*base.Module, int64, int64, int64) int32
//go:linkname Fn11987 github.com/goccy/linuxwasm2go/p111.Fn11987
func Fn11987(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12548 github.com/goccy/linuxwasm2go/p52.Fn12548
func Fn12548(*base.Module, int64)
//go:linkname Fn12550 github.com/goccy/linuxwasm2go/p54.Fn12550
func Fn12550(*base.Module, int64, int32)
//go:linkname Fn12574 github.com/goccy/linuxwasm2go/p74.Fn12574
func Fn12574(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12575 github.com/goccy/linuxwasm2go/p108.Fn12575
func Fn12575(*base.Module, int64, int64) int32
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13031 github.com/goccy/linuxwasm2go/p76.Fn13031
func Fn13031(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13416 github.com/goccy/linuxwasm2go/p57.Fn13416
func Fn13416(*base.Module, int64, int32, int32, int32, int32, int64)
//go:linkname Fn13496 github.com/goccy/linuxwasm2go/p113.Fn13496
func Fn13496(*base.Module, int64, int64, int64) int32
//go:linkname Fn13547 github.com/goccy/linuxwasm2go/p51.Fn13547
func Fn13547(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13652 github.com/goccy/linuxwasm2go/p93.Fn13652
func Fn13652(*base.Module, int64)
//go:linkname Fn13792 github.com/goccy/linuxwasm2go/p16.Fn13792
func Fn13792(*base.Module, int64, int64, int32) int64
//go:linkname Fn13940 github.com/goccy/linuxwasm2go/p103.Fn13940
func Fn13940(*base.Module, int64)
//go:linkname Fn14040 github.com/goccy/linuxwasm2go/p51.Fn14040
func Fn14040(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn14102 github.com/goccy/linuxwasm2go/p53.Fn14102
func Fn14102(*base.Module, int64, int64, int64)
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14215 github.com/goccy/linuxwasm2go/p78.Fn14215
func Fn14215(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15249 github.com/goccy/linuxwasm2go/p29.Fn15249
func Fn15249(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15328 github.com/goccy/linuxwasm2go/p42.Fn15328
func Fn15328(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15331 github.com/goccy/linuxwasm2go/p76.Fn15331
func Fn15331(*base.Module, int64)
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15568 github.com/goccy/linuxwasm2go/p105.Fn15568
func Fn15568(*base.Module, int64) int64
//go:linkname Fn15572 github.com/goccy/linuxwasm2go/p102.Fn15572
func Fn15572(*base.Module, int64) int32
//go:linkname Fn15575 github.com/goccy/linuxwasm2go/p75.Fn15575
func Fn15575(*base.Module, int64, int32, int64, int64, int32, int32, int32, int64) int64
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15711 github.com/goccy/linuxwasm2go/p101.Fn15711
func Fn15711(*base.Module, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15776 github.com/goccy/linuxwasm2go/p103.Fn15776
func Fn15776(*base.Module, int64, int32) int32
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p71.Fn15778
func Fn15778(*base.Module, int64, int64)
//go:linkname Fn15779 github.com/goccy/linuxwasm2go/p13.Fn15779
func Fn15779(*base.Module, int64)
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p89.Fn15804
func Fn15804(*base.Module, int64, int64, int64) int32
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15810 github.com/goccy/linuxwasm2go/p75.Fn15810
func Fn15810(*base.Module, int64)
//go:linkname Fn15813 github.com/goccy/linuxwasm2go/p62.Fn15813
func Fn15813(*base.Module, int64, int32)
//go:linkname Fn15824 github.com/goccy/linuxwasm2go/p95.Fn15824
func Fn15824(*base.Module, int64, int64, int64, int64)
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15866 github.com/goccy/linuxwasm2go/p110.Fn15866
func Fn15866(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17036 github.com/goccy/linuxwasm2go/p73.Fn17036
func Fn17036(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17093 github.com/goccy/linuxwasm2go/p65.Fn17093
func Fn17093(*base.Module, int64, int64, int64)
//go:linkname Fn17124 github.com/goccy/linuxwasm2go/p35.Fn17124
func Fn17124(*base.Module, int64, int64, int64, int64, int64)
