//go:build !(linux || darwin) || !arm64 && !amd64

package p55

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
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p76.Fn272
func Fn272(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn468 github.com/goccy/linuxwasm2go/p110.Fn468
func Fn468(*base.Module, int32, int64, int32)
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
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn616 github.com/goccy/linuxwasm2go/p80.Fn616
func Fn616(*base.Module, int32, int64, int64)
//go:linkname Fn624 github.com/goccy/linuxwasm2go/p75.Fn624
func Fn624(*base.Module, int64) int64
//go:linkname Fn651 github.com/goccy/linuxwasm2go/p68.Fn651
func Fn651(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p104.Fn763
func Fn763(*base.Module, int64)
//go:linkname Fn776 github.com/goccy/linuxwasm2go/p101.Fn776
func Fn776(*base.Module, int64, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn897 github.com/goccy/linuxwasm2go/p112.Fn897
func Fn897(*base.Module, int64)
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
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p39.Fn1008
func Fn1008(*base.Module, int64, int64, int32)
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p92.Fn1207
func Fn1207(*base.Module, int64)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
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
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p106.Fn1342
func Fn1342(*base.Module, int64) int32
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p113.Fn1347
func Fn1347(*base.Module, int64) int32
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1352 github.com/goccy/linuxwasm2go/p109.Fn1352
func Fn1352(*base.Module, int64)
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
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p41.Fn1439
func Fn1439(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1510 github.com/goccy/linuxwasm2go/p33.Fn1510
func Fn1510(*base.Module, int32, int64, int64) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1699 github.com/goccy/linuxwasm2go/p110.Fn1699
func Fn1699(*base.Module, int64, int64)
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1747 github.com/goccy/linuxwasm2go/p110.Fn1747
func Fn1747(*base.Module, int32) int64
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1789 github.com/goccy/linuxwasm2go/p94.Fn1789
func Fn1789(*base.Module, int64)
//go:linkname Fn1798 github.com/goccy/linuxwasm2go/p97.Fn1798
func Fn1798(*base.Module, int64)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2095 github.com/goccy/linuxwasm2go/p105.Fn2095
func Fn2095(*base.Module, int64)
//go:linkname Fn2117 github.com/goccy/linuxwasm2go/p60.Fn2117
func Fn2117(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2408 github.com/goccy/linuxwasm2go/p111.Fn2408
func Fn2408(*base.Module, int64)
//go:linkname Fn2466 github.com/goccy/linuxwasm2go/p101.Fn2466
func Fn2466(*base.Module, int64, int64, int64) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2472 github.com/goccy/linuxwasm2go/p90.Fn2472
func Fn2472(*base.Module, int64, int64, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2498 github.com/goccy/linuxwasm2go/p95.Fn2498
func Fn2498(*base.Module, int64, int64) int64
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2643 github.com/goccy/linuxwasm2go/p54.Fn2643
func Fn2643(*base.Module, int64, int64) int64
//go:linkname Fn2769 github.com/goccy/linuxwasm2go/p114.Fn2769
func Fn2769(*base.Module, int64) int64
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p111.Fn2988
func Fn2988(*base.Module, int64, int64, int64)
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p110.Fn2989
func Fn2989(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3153 github.com/goccy/linuxwasm2go/p65.Fn3153
func Fn3153(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3229 github.com/goccy/linuxwasm2go/p112.Fn3229
func Fn3229(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p45.Fn3242
func Fn3242(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3243 github.com/goccy/linuxwasm2go/p81.Fn3243
func Fn3243(*base.Module, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p71.Fn3256
func Fn3256(*base.Module, int64, int32, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3522 github.com/goccy/linuxwasm2go/p89.Fn3522
func Fn3522(*base.Module, int64, int32)
//go:linkname Fn3678 github.com/goccy/linuxwasm2go/p68.Fn3678
func Fn3678(*base.Module, int64, int64, int32) int64
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3805 github.com/goccy/linuxwasm2go/p114.Fn3805
func Fn3805(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4023 github.com/goccy/linuxwasm2go/p98.Fn4023
func Fn4023(*base.Module, int64) int64
//go:linkname Fn4074 github.com/goccy/linuxwasm2go/p80.Fn4074
func Fn4074(*base.Module, int64, int64) int32
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4117 github.com/goccy/linuxwasm2go/p107.Fn4117
func Fn4117(*base.Module, int64) int64
//go:linkname Fn4123 github.com/goccy/linuxwasm2go/p86.Fn4123
func Fn4123(*base.Module, int64)
//go:linkname Fn4126 github.com/goccy/linuxwasm2go/p94.Fn4126
func Fn4126(*base.Module, int64, int32) int32
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p68.Fn4129
func Fn4129(*base.Module, int64, int32) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4257 github.com/goccy/linuxwasm2go/p65.Fn4257
func Fn4257(*base.Module, int64, int64) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4471 github.com/goccy/linuxwasm2go/p64.Fn4471
func Fn4471(*base.Module, int64, int32) int32
//go:linkname Fn4505 github.com/goccy/linuxwasm2go/p111.Fn4505
func Fn4505(*base.Module, int64, int32) int32
//go:linkname Fn4512 github.com/goccy/linuxwasm2go/p88.Fn4512
func Fn4512(*base.Module, int64, int64, int32) int64
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn5038 github.com/goccy/linuxwasm2go/p74.Fn5038
func Fn5038(*base.Module, int64, int64) int32
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p42.Fn5065
func Fn5065(*base.Module, int64, int64, int64, int64, int32, int64) int64
//go:linkname Fn5258 github.com/goccy/linuxwasm2go/p80.Fn5258
func Fn5258(*base.Module, int64, int64)
//go:linkname Fn5350 github.com/goccy/linuxwasm2go/p92.Fn5350
func Fn5350(*base.Module, int64, int64) int32
//go:linkname Fn5364 github.com/goccy/linuxwasm2go/p99.Fn5364
func Fn5364(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5525 github.com/goccy/linuxwasm2go/p47.Fn5525
func Fn5525(*base.Module, int64) int32
//go:linkname Fn5527 github.com/goccy/linuxwasm2go/p65.Fn5527
func Fn5527(*base.Module, int64, int64, int64) int64
//go:linkname Fn5549 github.com/goccy/linuxwasm2go/p78.Fn5549
func Fn5549(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5550 github.com/goccy/linuxwasm2go/p69.Fn5550
func Fn5550(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5551 github.com/goccy/linuxwasm2go/p81.Fn5551
func Fn5551(*base.Module, int64)
//go:linkname Fn5565 github.com/goccy/linuxwasm2go/p104.Fn5565
func Fn5565(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn5583 github.com/goccy/linuxwasm2go/p70.Fn5583
func Fn5583(*base.Module, int64, int32, int64) int32
//go:linkname Fn5587 github.com/goccy/linuxwasm2go/p40.Fn5587
func Fn5587(*base.Module, int64, int32, int32) int64
//go:linkname Fn5591 github.com/goccy/linuxwasm2go/p106.Fn5591
func Fn5591(*base.Module, int64, int32, int64) int32
//go:linkname Fn5615 github.com/goccy/linuxwasm2go/p100.Fn5615
func Fn5615(*base.Module, int64) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p70.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5760 github.com/goccy/linuxwasm2go/p46.Fn5760
func Fn5760(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn5835 github.com/goccy/linuxwasm2go/p37.Fn5835
func Fn5835(*base.Module, int64, int64, int32, int32)
//go:linkname Fn5851 github.com/goccy/linuxwasm2go/p46.Fn5851
func Fn5851(*base.Module, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5971 github.com/goccy/linuxwasm2go/p97.Fn5971
func Fn5971(*base.Module, int64, int32, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6255 github.com/goccy/linuxwasm2go/p69.Fn6255
func Fn6255(*base.Module, int64, int64)
//go:linkname Fn6258 github.com/goccy/linuxwasm2go/p79.Fn6258
func Fn6258(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6259 github.com/goccy/linuxwasm2go/p71.Fn6259
func Fn6259(*base.Module, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn6260 github.com/goccy/linuxwasm2go/p65.Fn6260
func Fn6260(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6261 github.com/goccy/linuxwasm2go/p94.Fn6261
func Fn6261(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6276 github.com/goccy/linuxwasm2go/p73.Fn6276
func Fn6276(*base.Module, int64, int64, int32) int32
//go:linkname Fn6281 github.com/goccy/linuxwasm2go/p92.Fn6281
func Fn6281(*base.Module, int64, int64, int64)
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6552 github.com/goccy/linuxwasm2go/p82.Fn6552
func Fn6552(*base.Module, int64, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn6598 github.com/goccy/linuxwasm2go/p104.Fn6598
func Fn6598(*base.Module, int64)
//go:linkname Fn6603 github.com/goccy/linuxwasm2go/p82.Fn6603
func Fn6603(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6606 github.com/goccy/linuxwasm2go/p73.Fn6606
func Fn6606(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6687 github.com/goccy/linuxwasm2go/p38.Fn6687
func Fn6687(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6727 github.com/goccy/linuxwasm2go/p35.Fn6727
func Fn6727(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6732 github.com/goccy/linuxwasm2go/p79.Fn6732
func Fn6732(*base.Module, int64, int32, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p112.Fn7585
func Fn7585(*base.Module, int64, int64) int32
//go:linkname Fn7652 github.com/goccy/linuxwasm2go/p47.Fn7652
func Fn7652(*base.Module, int64, int64, int32, int64, int64, int32, int64, int64) int32
//go:linkname Fn7667 github.com/goccy/linuxwasm2go/p83.Fn7667
func Fn7667(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7668 github.com/goccy/linuxwasm2go/p89.Fn7668
func Fn7668(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn7805 github.com/goccy/linuxwasm2go/p106.Fn7805
func Fn7805(*base.Module, int64, int64) int64
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7809 github.com/goccy/linuxwasm2go/p95.Fn7809
func Fn7809(*base.Module, int64)
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7815 github.com/goccy/linuxwasm2go/p73.Fn7815
func Fn7815(*base.Module, int64, int32)
//go:linkname Fn7816 github.com/goccy/linuxwasm2go/p69.Fn7816
func Fn7816(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p109.Fn7821
func Fn7821(*base.Module, int64) int32
//go:linkname Fn7825 github.com/goccy/linuxwasm2go/p75.Fn7825
func Fn7825(*base.Module, int64)
//go:linkname Fn7826 github.com/goccy/linuxwasm2go/p72.Fn7826
func Fn7826(*base.Module, int64)
//go:linkname Fn7857 github.com/goccy/linuxwasm2go/p112.Fn7857
func Fn7857(*base.Module, int32) int32
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7871 github.com/goccy/linuxwasm2go/p87.Fn7871
func Fn7871(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7878 github.com/goccy/linuxwasm2go/p110.Fn7878
func Fn7878(*base.Module, int64)
//go:linkname Fn7879 github.com/goccy/linuxwasm2go/p114.Fn7879
func Fn7879(*base.Module, int64)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p112.Fn8211
func Fn8211(*base.Module, int64) int32
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8571 github.com/goccy/linuxwasm2go/p78.Fn8571
func Fn8571(*base.Module, int64) int32
//go:linkname Fn8572 github.com/goccy/linuxwasm2go/p113.Fn8572
func Fn8572(*base.Module, int64)
//go:linkname Fn8631 github.com/goccy/linuxwasm2go/p58.Fn8631
func Fn8631(*base.Module, int64) int32
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p68.Fn8653
func Fn8653(*base.Module, int64) int64
//go:linkname Fn8654 github.com/goccy/linuxwasm2go/p82.Fn8654
func Fn8654(*base.Module, int32, int64, int32) int32
//go:linkname Fn8671 github.com/goccy/linuxwasm2go/p114.Fn8671
func Fn8671(*base.Module, int64) int32
//go:linkname Fn8731 github.com/goccy/linuxwasm2go/p99.Fn8731
func Fn8731(*base.Module, int64, int32) int32
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn9096 github.com/goccy/linuxwasm2go/p90.Fn9096
func Fn9096(*base.Module, int64, int64, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9324 github.com/goccy/linuxwasm2go/p92.Fn9324
func Fn9324(*base.Module, int64, int32)
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9566 github.com/goccy/linuxwasm2go/p100.Fn9566
func Fn9566(*base.Module, int64)
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9598 github.com/goccy/linuxwasm2go/p114.Fn9598
func Fn9598(*base.Module, int64)
//go:linkname Fn9605 github.com/goccy/linuxwasm2go/p112.Fn9605
func Fn9605(*base.Module, int64, int32)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9790 github.com/goccy/linuxwasm2go/p110.Fn9790
func Fn9790(*base.Module, int32) int64
//go:linkname Fn10099 github.com/goccy/linuxwasm2go/p57.Fn10099
func Fn10099(*base.Module, int64, int64, int32) int32
//go:linkname Fn11156 github.com/goccy/linuxwasm2go/p52.Fn11156
func Fn11156(*base.Module, int64, int64)
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p102.Fn11202
func Fn11202(*base.Module, int64, int64, int32) int32
//go:linkname Fn11267 github.com/goccy/linuxwasm2go/p63.Fn11267
func Fn11267(*base.Module, int64, int64)
//go:linkname Fn11268 github.com/goccy/linuxwasm2go/p73.Fn11268
func Fn11268(*base.Module, int64, int64) int32
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11465 github.com/goccy/linuxwasm2go/p102.Fn11465
func Fn11465(*base.Module, int64, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11702 github.com/goccy/linuxwasm2go/p97.Fn11702
func Fn11702(*base.Module, int64)
//go:linkname Fn11721 github.com/goccy/linuxwasm2go/p113.Fn11721
func Fn11721(*base.Module, int64, int64, int64)
//go:linkname Fn11722 github.com/goccy/linuxwasm2go/p113.Fn11722
func Fn11722(*base.Module, int64, int64, int64)
//go:linkname Fn11813 github.com/goccy/linuxwasm2go/p96.Fn11813
func Fn11813(*base.Module, int64, int32, int32) int32
//go:linkname Fn11815 github.com/goccy/linuxwasm2go/p94.Fn11815
func Fn11815(*base.Module, int64, int32, int32) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11876 github.com/goccy/linuxwasm2go/p97.Fn11876
func Fn11876(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn11878 github.com/goccy/linuxwasm2go/p73.Fn11878
func Fn11878(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn11879 github.com/goccy/linuxwasm2go/p61.Fn11879
func Fn11879(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p103.Fn11882
func Fn11882(*base.Module, int64)
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p113.Fn11892
func Fn11892(*base.Module, int64)
//go:linkname Fn11893 github.com/goccy/linuxwasm2go/p100.Fn11893
func Fn11893(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11914 github.com/goccy/linuxwasm2go/p80.Fn11914
func Fn11914(*base.Module, int64)
//go:linkname Fn12267 github.com/goccy/linuxwasm2go/p113.Fn12267
func Fn12267(*base.Module, int64, int32, int64) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13415 github.com/goccy/linuxwasm2go/p81.Fn13415
func Fn13415(*base.Module, int64, int64, int32)
//go:linkname Fn13417 github.com/goccy/linuxwasm2go/p51.Fn13417
func Fn13417(*base.Module, int64, int64, int32)
//go:linkname Fn13420 github.com/goccy/linuxwasm2go/p58.Fn13420
func Fn13420(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13425 github.com/goccy/linuxwasm2go/p81.Fn13425
func Fn13425(*base.Module, int64)
//go:linkname Fn13519 github.com/goccy/linuxwasm2go/p70.Fn13519
func Fn13519(*base.Module, int64, int64, int32, int32, int32, int64)
//go:linkname Fn13848 github.com/goccy/linuxwasm2go/p64.Fn13848
func Fn13848(*base.Module, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14076 github.com/goccy/linuxwasm2go/p62.Fn14076
func Fn14076(*base.Module, int64)
//go:linkname Fn14094 github.com/goccy/linuxwasm2go/p82.Fn14094
func Fn14094(*base.Module, int64)
//go:linkname Fn14095 github.com/goccy/linuxwasm2go/p61.Fn14095
func Fn14095(*base.Module, int32, int32, int64, int32, int32, int64, int32)
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p80.Fn14101
func Fn14101(*base.Module, int64, int64, int32) int32
//go:linkname Fn14110 github.com/goccy/linuxwasm2go/p34.Fn14110
func Fn14110(*base.Module, int64) int64
//go:linkname Fn14296 github.com/goccy/linuxwasm2go/p63.Fn14296
func Fn14296(*base.Module, int64) int32
//go:linkname Fn14298 github.com/goccy/linuxwasm2go/p62.Fn14298
func Fn14298(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn14346 github.com/goccy/linuxwasm2go/p61.Fn14346
func Fn14346(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn14378 github.com/goccy/linuxwasm2go/p33.Fn14378
func Fn14378(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14485 github.com/goccy/linuxwasm2go/p103.Fn14485
func Fn14485(*base.Module, int64)
//go:linkname Fn14491 github.com/goccy/linuxwasm2go/p64.Fn14491
func Fn14491(*base.Module, int64)
//go:linkname Fn14493 github.com/goccy/linuxwasm2go/p95.Fn14493
func Fn14493(*base.Module, int64)
//go:linkname Fn14505 github.com/goccy/linuxwasm2go/p74.Fn14505
func Fn14505(*base.Module, int64, int64) int32
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15824 github.com/goccy/linuxwasm2go/p95.Fn15824
func Fn15824(*base.Module, int64, int64, int64, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15877 github.com/goccy/linuxwasm2go/p114.Fn15877
func Fn15877(*base.Module, int64, int64, int32) int64
//go:linkname Fn15878 github.com/goccy/linuxwasm2go/p109.Fn15878
func Fn15878(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn15880 github.com/goccy/linuxwasm2go/p90.Fn15880
func Fn15880(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
