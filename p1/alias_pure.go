//go:build !(linux || darwin) || !arm64 && !amd64

package p1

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
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn233 github.com/goccy/linuxwasm2go/p61.Fn233
func Fn233(*base.Module)
//go:linkname Fn244 github.com/goccy/linuxwasm2go/p112.Fn244
func Fn244(*base.Module) int64
//go:linkname Fn295 github.com/goccy/linuxwasm2go/p44.Fn295
func Fn295(*base.Module, int64) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn337 github.com/goccy/linuxwasm2go/p68.Fn337
func Fn337(*base.Module, int32, int64, int32, int64, int64, int32) int32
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
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn642 github.com/goccy/linuxwasm2go/p83.Fn642
func Fn642(*base.Module, int64) int32
//go:linkname Fn711 github.com/goccy/linuxwasm2go/p73.Fn711
func Fn711(*base.Module, int64, int64, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn761 github.com/goccy/linuxwasm2go/p108.Fn761
func Fn761(*base.Module, int64, int32)
//go:linkname Fn789 github.com/goccy/linuxwasm2go/p114.Fn789
func Fn789(*base.Module, int64)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p59.Fn790
func Fn790(*base.Module, int64, int64)
//go:linkname Fn794 github.com/goccy/linuxwasm2go/p114.Fn794
func Fn794(*base.Module, int64, int64) int64
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn919 github.com/goccy/linuxwasm2go/p109.Fn919
func Fn919(*base.Module, int64, int64)
//go:linkname Fn933 github.com/goccy/linuxwasm2go/p114.Fn933
func Fn933(*base.Module, int64, int64) int64
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn944 github.com/goccy/linuxwasm2go/p67.Fn944
func Fn944(*base.Module, int64, int64)
//go:linkname Fn1000 github.com/goccy/linuxwasm2go/p112.Fn1000
func Fn1000(*base.Module, int64, int64, int64)
//go:linkname Fn1072 github.com/goccy/linuxwasm2go/p18.Fn1072
func Fn1072(*base.Module, int32)
//go:linkname Fn1166 github.com/goccy/linuxwasm2go/p108.Fn1166
func Fn1166(*base.Module, int64)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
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
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p114.Fn1339
func Fn1339(*base.Module, int64)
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
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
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
//go:linkname Fn1387 github.com/goccy/linuxwasm2go/p36.Fn1387
func Fn1387(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p112.Fn1452
func Fn1452(*base.Module)
//go:linkname Fn1453 github.com/goccy/linuxwasm2go/p112.Fn1453
func Fn1453(*base.Module)
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1479 github.com/goccy/linuxwasm2go/p52.Fn1479
func Fn1479(*base.Module, int64, int64, int64) int32
//go:linkname Fn1480 github.com/goccy/linuxwasm2go/p98.Fn1480
func Fn1480(*base.Module, int64)
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p115.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p108.Fn1493
func Fn1493(*base.Module, int32, int64, int32, int32) int64
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p113.Fn1494
func Fn1494(*base.Module, int64, int64, int32)
//go:linkname Fn1510 github.com/goccy/linuxwasm2go/p33.Fn1510
func Fn1510(*base.Module, int32, int64, int64) int32
//go:linkname Fn1529 github.com/goccy/linuxwasm2go/p68.Fn1529
func Fn1529(*base.Module, int32, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p60.Fn1607
func Fn1607(*base.Module)
//go:linkname Fn1612 github.com/goccy/linuxwasm2go/p62.Fn1612
func Fn1612(*base.Module, int64)
//go:linkname Fn1615 github.com/goccy/linuxwasm2go/p74.Fn1615
func Fn1615(*base.Module, int32)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1655 github.com/goccy/linuxwasm2go/p109.Fn1655
func Fn1655(*base.Module, int64)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1755 github.com/goccy/linuxwasm2go/p96.Fn1755
func Fn1755(*base.Module, int64, int64, int32, int32)
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1790 github.com/goccy/linuxwasm2go/p114.Fn1790
func Fn1790(*base.Module) int64
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p58.Fn1794
func Fn1794(*base.Module, int32)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p83.Fn1797
func Fn1797(*base.Module, int64)
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn1821 github.com/goccy/linuxwasm2go/p58.Fn1821
func Fn1821(*base.Module, int64, int32, int32) int32
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p85.Fn1862
func Fn1862(*base.Module, int64, int32, int64)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1979 github.com/goccy/linuxwasm2go/p78.Fn1979
func Fn1979(*base.Module, int64, int64)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2111 github.com/goccy/linuxwasm2go/p81.Fn2111
func Fn2111(*base.Module, int64)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p52.Fn2112
func Fn2112(*base.Module, int64, int32) int32
//go:linkname Fn2117 github.com/goccy/linuxwasm2go/p60.Fn2117
func Fn2117(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2130 github.com/goccy/linuxwasm2go/p93.Fn2130
func Fn2130(*base.Module, int64, int32) int32
//go:linkname Fn2131 github.com/goccy/linuxwasm2go/p96.Fn2131
func Fn2131(*base.Module, int64, int64) int32
//go:linkname Fn2132 github.com/goccy/linuxwasm2go/p94.Fn2132
func Fn2132(*base.Module, int64, int64) int32
//go:linkname Fn2146 github.com/goccy/linuxwasm2go/p65.Fn2146
func Fn2146(*base.Module, int64, int32)
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p72.Fn2660
func Fn2660(*base.Module, int32) int64
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2840 github.com/goccy/linuxwasm2go/p55.Fn2840
func Fn2840(*base.Module, int64, int64, int64, int32, int32, int64, int64, int64, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2854 github.com/goccy/linuxwasm2go/p51.Fn2854
func Fn2854(*base.Module, int64, int64)
//go:linkname Fn2855 github.com/goccy/linuxwasm2go/p73.Fn2855
func Fn2855(*base.Module, int64, int32) int64
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2867 github.com/goccy/linuxwasm2go/p114.Fn2867
func Fn2867(*base.Module) int32
//go:linkname Fn2869 github.com/goccy/linuxwasm2go/p97.Fn2869
func Fn2869(*base.Module, int64, int64, int32, int32)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn3153 github.com/goccy/linuxwasm2go/p65.Fn3153
func Fn3153(*base.Module, int64, int32, int32)
//go:linkname Fn3195 github.com/goccy/linuxwasm2go/p77.Fn3195
func Fn3195(*base.Module, int64, int32)
//go:linkname Fn3197 github.com/goccy/linuxwasm2go/p110.Fn3197
func Fn3197(*base.Module, int64)
//go:linkname Fn3213 github.com/goccy/linuxwasm2go/p39.Fn3213
func Fn3213(*base.Module, int64, int64)
//go:linkname Fn3215 github.com/goccy/linuxwasm2go/p39.Fn3215
func Fn3215(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3216 github.com/goccy/linuxwasm2go/p105.Fn3216
func Fn3216(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn3217 github.com/goccy/linuxwasm2go/p39.Fn3217
func Fn3217(*base.Module, int64, int64, int64) int32
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p106.Fn3219
func Fn3219(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3220 github.com/goccy/linuxwasm2go/p39.Fn3220
func Fn3220(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3226 github.com/goccy/linuxwasm2go/p98.Fn3226
func Fn3226(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3229 github.com/goccy/linuxwasm2go/p112.Fn3229
func Fn3229(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p106.Fn3231
func Fn3231(*base.Module, int64, int64, int32) int64
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p45.Fn3242
func Fn3242(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3291 github.com/goccy/linuxwasm2go/p36.Fn3291
func Fn3291(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn3434 github.com/goccy/linuxwasm2go/p114.Fn3434
func Fn3434(*base.Module, int64)
//go:linkname Fn3788 github.com/goccy/linuxwasm2go/p87.Fn3788
func Fn3788(*base.Module, int64) int32
//go:linkname Fn3888 github.com/goccy/linuxwasm2go/p114.Fn3888
func Fn3888(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3990 github.com/goccy/linuxwasm2go/p107.Fn3990
func Fn3990(*base.Module, int64, int32, int32)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4022 github.com/goccy/linuxwasm2go/p105.Fn4022
func Fn4022(*base.Module, int64, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4226 github.com/goccy/linuxwasm2go/p99.Fn4226
func Fn4226(*base.Module, int64) int64
//go:linkname Fn4228 github.com/goccy/linuxwasm2go/p105.Fn4228
func Fn4228(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4232 github.com/goccy/linuxwasm2go/p69.Fn4232
func Fn4232(*base.Module, int64, int64, int32) int64
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4255 github.com/goccy/linuxwasm2go/p71.Fn4255
func Fn4255(*base.Module, int64, int64, int32, int32)
//go:linkname Fn4268 github.com/goccy/linuxwasm2go/p82.Fn4268
func Fn4268(*base.Module, int64, int64)
//go:linkname Fn4550 github.com/goccy/linuxwasm2go/p106.Fn4550
func Fn4550(*base.Module, int64, int64, int64) int32
//go:linkname Fn4554 github.com/goccy/linuxwasm2go/p114.Fn4554
func Fn4554(*base.Module, int64, int32) int64
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p77.Fn4556
func Fn4556(*base.Module, int64)
//go:linkname Fn4559 github.com/goccy/linuxwasm2go/p114.Fn4559
func Fn4559(*base.Module, int64, int64) int32
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5412 github.com/goccy/linuxwasm2go/p111.Fn5412
func Fn5412(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5423 github.com/goccy/linuxwasm2go/p78.Fn5423
func Fn5423(*base.Module, int64, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5426 github.com/goccy/linuxwasm2go/p98.Fn5426
func Fn5426(*base.Module, int64)
//go:linkname Fn5432 github.com/goccy/linuxwasm2go/p64.Fn5432
func Fn5432(*base.Module, int64)
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7605 github.com/goccy/linuxwasm2go/p75.Fn7605
func Fn7605(*base.Module, int64, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p60.Fn8299
func Fn8299(*base.Module, int64, int64) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8330 github.com/goccy/linuxwasm2go/p67.Fn8330
func Fn8330(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p103.Fn8366
func Fn8366(*base.Module, int64, int64, int64)
//go:linkname Fn8367 github.com/goccy/linuxwasm2go/p23.Fn8367
func Fn8367(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p96.Fn8927
func Fn8927(*base.Module, int64)
//go:linkname Fn8929 github.com/goccy/linuxwasm2go/p66.Fn8929
func Fn8929(*base.Module, int64)
//go:linkname Fn9783 github.com/goccy/linuxwasm2go/p113.Fn9783
func Fn9783(*base.Module, int64) int64
//go:linkname Fn9784 github.com/goccy/linuxwasm2go/p113.Fn9784
func Fn9784(*base.Module, int64) int64
//go:linkname Fn11659 github.com/goccy/linuxwasm2go/p92.Fn11659
func Fn11659(*base.Module, int64, int64) int32
//go:linkname Fn11660 github.com/goccy/linuxwasm2go/p82.Fn11660
func Fn11660(*base.Module, int64, int64, int64, int32)
//go:linkname Fn11667 github.com/goccy/linuxwasm2go/p82.Fn11667
func Fn11667(*base.Module, int64, int64) int32
//go:linkname Fn11970 github.com/goccy/linuxwasm2go/p75.Fn11970
func Fn11970(*base.Module, int64, int32) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15722 github.com/goccy/linuxwasm2go/p109.Fn15722
func Fn15722(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15748 github.com/goccy/linuxwasm2go/p108.Fn15748
func Fn15748(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15828 github.com/goccy/linuxwasm2go/p105.Fn15828
func Fn15828(*base.Module, int32)
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15889 github.com/goccy/linuxwasm2go/p49.Fn15889
func Fn15889(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn15891 github.com/goccy/linuxwasm2go/p95.Fn15891
func Fn15891(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15892 github.com/goccy/linuxwasm2go/p80.Fn15892
func Fn15892(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn15893 github.com/goccy/linuxwasm2go/p56.Fn15893
func Fn15893(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p113.Fn15897
func Fn15897(*base.Module, int64, int64, int64) int32
//go:linkname Fn15902 github.com/goccy/linuxwasm2go/p78.Fn15902
func Fn15902(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p62.Fn15906
func Fn15906(*base.Module, int64, int64) int64
//go:linkname Fn15908 github.com/goccy/linuxwasm2go/p52.Fn15908
func Fn15908(*base.Module, int64, int64, int64) int64
