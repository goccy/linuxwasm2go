//go:build !(linux || darwin) || !arm64 && !amd64

package p38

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
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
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
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p108.Fn424
func Fn424(*base.Module, int64, int32) int32
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn600 github.com/goccy/linuxwasm2go/p111.Fn600
func Fn600(*base.Module, int64)
//go:linkname Fn683 github.com/goccy/linuxwasm2go/p114.Fn683
func Fn683(*base.Module, int64) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p105.Fn765
func Fn765(*base.Module, int64)
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1116 github.com/goccy/linuxwasm2go/p76.Fn1116
func Fn1116(*base.Module, int64, int32)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p61.Fn1136
func Fn1136(*base.Module, int64)
//go:linkname Fn1202 github.com/goccy/linuxwasm2go/p109.Fn1202
func Fn1202(*base.Module, int64)
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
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
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1330 github.com/goccy/linuxwasm2go/p114.Fn1330
func Fn1330(*base.Module, int64) int32
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1355 github.com/goccy/linuxwasm2go/p99.Fn1355
func Fn1355(*base.Module, int64)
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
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
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1703 github.com/goccy/linuxwasm2go/p112.Fn1703
func Fn1703(*base.Module, int64) int64
//go:linkname Fn1744 github.com/goccy/linuxwasm2go/p105.Fn1744
func Fn1744(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1748 github.com/goccy/linuxwasm2go/p112.Fn1748
func Fn1748(*base.Module, int64)
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1806 github.com/goccy/linuxwasm2go/p104.Fn1806
func Fn1806(*base.Module, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2485 github.com/goccy/linuxwasm2go/p114.Fn2485
func Fn2485(*base.Module, int64)
//go:linkname Fn2490 github.com/goccy/linuxwasm2go/p114.Fn2490
func Fn2490(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn2562 github.com/goccy/linuxwasm2go/p64.Fn2562
func Fn2562(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2573 github.com/goccy/linuxwasm2go/p78.Fn2573
func Fn2573(*base.Module, int64, int32)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p72.Fn2660
func Fn2660(*base.Module, int32) int64
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p110.Fn2989
func Fn2989(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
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
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3814 github.com/goccy/linuxwasm2go/p80.Fn3814
func Fn3814(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3815 github.com/goccy/linuxwasm2go/p114.Fn3815
func Fn3815(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3888 github.com/goccy/linuxwasm2go/p114.Fn3888
func Fn3888(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4117 github.com/goccy/linuxwasm2go/p107.Fn4117
func Fn4117(*base.Module, int64) int64
//go:linkname Fn4120 github.com/goccy/linuxwasm2go/p99.Fn4120
func Fn4120(*base.Module, int64, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4148 github.com/goccy/linuxwasm2go/p72.Fn4148
func Fn4148(*base.Module, int64, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p111.Fn4424
func Fn4424(*base.Module, int64, int32) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4462 github.com/goccy/linuxwasm2go/p113.Fn4462
func Fn4462(*base.Module, int64, int32) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p89.Fn4496
func Fn4496(*base.Module, int64) int32
//go:linkname Fn4505 github.com/goccy/linuxwasm2go/p111.Fn4505
func Fn4505(*base.Module, int64, int32) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4663 github.com/goccy/linuxwasm2go/p46.Fn4663
func Fn4663(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4665 github.com/goccy/linuxwasm2go/p100.Fn4665
func Fn4665(*base.Module, int64, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4674 github.com/goccy/linuxwasm2go/p105.Fn4674
func Fn4674(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4679 github.com/goccy/linuxwasm2go/p74.Fn4679
func Fn4679(*base.Module, int64) int32
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p100.Fn4681
func Fn4681(*base.Module, int64, int64, int32) int64
//go:linkname Fn4698 github.com/goccy/linuxwasm2go/p48.Fn4698
func Fn4698(*base.Module, int64, int64, int64) int32
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn5582 github.com/goccy/linuxwasm2go/p111.Fn5582
func Fn5582(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5602 github.com/goccy/linuxwasm2go/p59.Fn5602
func Fn5602(*base.Module, int64) int32
//go:linkname Fn5851 github.com/goccy/linuxwasm2go/p46.Fn5851
func Fn5851(*base.Module, int64, int64) int32
//go:linkname Fn5864 github.com/goccy/linuxwasm2go/p65.Fn5864
func Fn5864(*base.Module, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5956 github.com/goccy/linuxwasm2go/p98.Fn5956
func Fn5956(*base.Module, int64) int32
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p103.Fn5957
func Fn5957(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5975 github.com/goccy/linuxwasm2go/p66.Fn5975
func Fn5975(*base.Module, int64, int32) int32
//go:linkname Fn5981 github.com/goccy/linuxwasm2go/p60.Fn5981
func Fn5981(*base.Module, int64)
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p76.Fn5990
func Fn5990(*base.Module, int64, int64) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p77.Fn5993
func Fn5993(*base.Module, int64, int64) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p70.Fn5994
func Fn5994(*base.Module, int64, int64, int32) int32
//go:linkname Fn6080 github.com/goccy/linuxwasm2go/p108.Fn6080
func Fn6080(*base.Module, int64) int32
//go:linkname Fn6105 github.com/goccy/linuxwasm2go/p103.Fn6105
func Fn6105(*base.Module, int64)
//go:linkname Fn6106 github.com/goccy/linuxwasm2go/p108.Fn6106
func Fn6106(*base.Module, int64)
//go:linkname Fn6160 github.com/goccy/linuxwasm2go/p52.Fn6160
func Fn6160(*base.Module, int64, int32) int32
//go:linkname Fn6257 github.com/goccy/linuxwasm2go/p67.Fn6257
func Fn6257(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6258 github.com/goccy/linuxwasm2go/p79.Fn6258
func Fn6258(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6272 github.com/goccy/linuxwasm2go/p96.Fn6272
func Fn6272(*base.Module, int64, int64, int32) int32
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6344 github.com/goccy/linuxwasm2go/p99.Fn6344
func Fn6344(*base.Module, int64, int64, int32)
//go:linkname Fn6364 github.com/goccy/linuxwasm2go/p25.Fn6364
func Fn6364(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn6429 github.com/goccy/linuxwasm2go/p91.Fn6429
func Fn6429(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6430 github.com/goccy/linuxwasm2go/p76.Fn6430
func Fn6430(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p80.Fn6453
func Fn6453(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6454 github.com/goccy/linuxwasm2go/p97.Fn6454
func Fn6454(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn6464 github.com/goccy/linuxwasm2go/p80.Fn6464
func Fn6464(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6729 github.com/goccy/linuxwasm2go/p71.Fn6729
func Fn6729(*base.Module, int64)
//go:linkname Fn6767 github.com/goccy/linuxwasm2go/p64.Fn6767
func Fn6767(*base.Module, int64, int64, int64, int64, int32, int64)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7525 github.com/goccy/linuxwasm2go/p112.Fn7525
func Fn7525(*base.Module, int64)
//go:linkname Fn7593 github.com/goccy/linuxwasm2go/p113.Fn7593
func Fn7593(*base.Module, int64, int64)
//go:linkname Fn7748 github.com/goccy/linuxwasm2go/p113.Fn7748
func Fn7748(*base.Module, int64)
//go:linkname Fn7750 github.com/goccy/linuxwasm2go/p92.Fn7750
func Fn7750(*base.Module, int64, int64, int64) int32
//go:linkname Fn7752 github.com/goccy/linuxwasm2go/p109.Fn7752
func Fn7752(*base.Module, int64, int64)
//go:linkname Fn7754 github.com/goccy/linuxwasm2go/p114.Fn7754
func Fn7754(*base.Module, int64) int32
//go:linkname Fn7762 github.com/goccy/linuxwasm2go/p112.Fn7762
func Fn7762(*base.Module, int64, int64)
//go:linkname Fn7770 github.com/goccy/linuxwasm2go/p114.Fn7770
func Fn7770(*base.Module, int64) int32
//go:linkname Fn7774 github.com/goccy/linuxwasm2go/p108.Fn7774
func Fn7774(*base.Module, int64, int32)
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7812 github.com/goccy/linuxwasm2go/p89.Fn7812
func Fn7812(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7959 github.com/goccy/linuxwasm2go/p41.Fn7959
func Fn7959(*base.Module, int64) int32
//go:linkname Fn7960 github.com/goccy/linuxwasm2go/p106.Fn7960
func Fn7960(*base.Module, int64, int64) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p91.Fn7964
func Fn7964(*base.Module, int64, int32) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p100.Fn7988
func Fn7988(*base.Module, int64, int32)
//go:linkname Fn7990 github.com/goccy/linuxwasm2go/p108.Fn7990
func Fn7990(*base.Module, int64)
//go:linkname Fn7991 github.com/goccy/linuxwasm2go/p111.Fn7991
func Fn7991(*base.Module, int64)
//go:linkname Fn7992 github.com/goccy/linuxwasm2go/p109.Fn7992
func Fn7992(*base.Module, int64)
//go:linkname Fn8100 github.com/goccy/linuxwasm2go/p114.Fn8100
func Fn8100(*base.Module, int64)
//go:linkname Fn8128 github.com/goccy/linuxwasm2go/p17.Fn8128
func Fn8128(*base.Module, int64, int32) int32
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p99.Fn8285
func Fn8285(*base.Module, int64, int64)
//go:linkname Fn8287 github.com/goccy/linuxwasm2go/p100.Fn8287
func Fn8287(*base.Module, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
//go:linkname Fn8356 github.com/goccy/linuxwasm2go/p106.Fn8356
func Fn8356(*base.Module, int32, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8471 github.com/goccy/linuxwasm2go/p98.Fn8471
func Fn8471(*base.Module, int64, int32, int32) int32
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9871 github.com/goccy/linuxwasm2go/p58.Fn9871
func Fn9871(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn9876 github.com/goccy/linuxwasm2go/p67.Fn9876
func Fn9876(*base.Module, int64, int64) int32
//go:linkname Fn9887 github.com/goccy/linuxwasm2go/p84.Fn9887
func Fn9887(*base.Module, int64, int64, int32)
//go:linkname Fn10333 github.com/goccy/linuxwasm2go/p110.Fn10333
func Fn10333(*base.Module, int32, int32) int64
//go:linkname Fn10334 github.com/goccy/linuxwasm2go/p112.Fn10334
func Fn10334(*base.Module, int64)
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p105.Fn10337
func Fn10337(*base.Module, int64)
//go:linkname Fn10343 github.com/goccy/linuxwasm2go/p108.Fn10343
func Fn10343(*base.Module, int64, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn11447 github.com/goccy/linuxwasm2go/p98.Fn11447
func Fn11447(*base.Module, int64, int32)
//go:linkname Fn11450 github.com/goccy/linuxwasm2go/p59.Fn11450
func Fn11450(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11466 github.com/goccy/linuxwasm2go/p88.Fn11466
func Fn11466(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11505 github.com/goccy/linuxwasm2go/p113.Fn11505
func Fn11505(*base.Module, int64, int64)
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
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11584 github.com/goccy/linuxwasm2go/p105.Fn11584
func Fn11584(*base.Module, int64) int32
//go:linkname Fn11764 github.com/goccy/linuxwasm2go/p113.Fn11764
func Fn11764(*base.Module, int64, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12681 github.com/goccy/linuxwasm2go/p113.Fn12681
func Fn12681(*base.Module, int64)
//go:linkname Fn12691 github.com/goccy/linuxwasm2go/p108.Fn12691
func Fn12691(*base.Module, int64, int64, int64)
//go:linkname Fn12850 github.com/goccy/linuxwasm2go/p61.Fn12850
func Fn12850(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13020 github.com/goccy/linuxwasm2go/p76.Fn13020
func Fn13020(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn13022 github.com/goccy/linuxwasm2go/p81.Fn13022
func Fn13022(*base.Module, int64, int32, int64) int64
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13428 github.com/goccy/linuxwasm2go/p29.Fn13428
func Fn13428(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn13435 github.com/goccy/linuxwasm2go/p56.Fn13435
func Fn13435(*base.Module, int32, int32, int64, int32, int32, int64, int64, int32, int32, int32) int32
//go:linkname Fn13552 github.com/goccy/linuxwasm2go/p114.Fn13552
func Fn13552(*base.Module, int64)
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn14074 github.com/goccy/linuxwasm2go/p74.Fn14074
func Fn14074(*base.Module, int64) int32
//go:linkname Fn14096 github.com/goccy/linuxwasm2go/p50.Fn14096
func Fn14096(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn14660 github.com/goccy/linuxwasm2go/p110.Fn14660
func Fn14660(*base.Module, int64, int64) int32
//go:linkname Fn14661 github.com/goccy/linuxwasm2go/p87.Fn14661
func Fn14661(*base.Module, int64, int64, int32)
//go:linkname Fn14708 github.com/goccy/linuxwasm2go/p114.Fn14708
func Fn14708(*base.Module, int64) int32
//go:linkname Fn14999 github.com/goccy/linuxwasm2go/p109.Fn14999
func Fn14999(*base.Module, int64) int32
//go:linkname Fn15126 github.com/goccy/linuxwasm2go/p111.Fn15126
func Fn15126(*base.Module, int64)
//go:linkname Fn15201 github.com/goccy/linuxwasm2go/p115.Fn15201
func Fn15201(*base.Module, int64) int32
//go:linkname Fn15207 github.com/goccy/linuxwasm2go/p90.Fn15207
func Fn15207(*base.Module, int64, int32)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15402 github.com/goccy/linuxwasm2go/p97.Fn15402
func Fn15402(*base.Module, int64, int32, int32) int32
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15415 github.com/goccy/linuxwasm2go/p36.Fn15415
func Fn15415(*base.Module, int64) int32
//go:linkname Fn15417 github.com/goccy/linuxwasm2go/p114.Fn15417
func Fn15417(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15435 github.com/goccy/linuxwasm2go/p95.Fn15435
func Fn15435(*base.Module, int64, int32) int32
//go:linkname Fn15442 github.com/goccy/linuxwasm2go/p103.Fn15442
func Fn15442(*base.Module, int64, int32, int64) int32
//go:linkname Fn15448 github.com/goccy/linuxwasm2go/p109.Fn15448
func Fn15448(*base.Module, int64) int32
//go:linkname Fn15458 github.com/goccy/linuxwasm2go/p110.Fn15458
func Fn15458(*base.Module, int64)
//go:linkname Fn15468 github.com/goccy/linuxwasm2go/p75.Fn15468
func Fn15468(*base.Module, int64) int32
//go:linkname Fn15470 github.com/goccy/linuxwasm2go/p74.Fn15470
func Fn15470(*base.Module, int64) int32
//go:linkname Fn15471 github.com/goccy/linuxwasm2go/p56.Fn15471
func Fn15471(*base.Module, int64, int64, int32) int32
//go:linkname Fn15476 github.com/goccy/linuxwasm2go/p98.Fn15476
func Fn15476(*base.Module, int64, int32, int32) int32
//go:linkname Fn15478 github.com/goccy/linuxwasm2go/p59.Fn15478
func Fn15478(*base.Module, int64, int32) int32
//go:linkname Fn15522 github.com/goccy/linuxwasm2go/p83.Fn15522
func Fn15522(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn15527 github.com/goccy/linuxwasm2go/p96.Fn15527
func Fn15527(*base.Module, int64)
//go:linkname Fn15533 github.com/goccy/linuxwasm2go/p101.Fn15533
func Fn15533(*base.Module, int64)
//go:linkname Fn15552 github.com/goccy/linuxwasm2go/p98.Fn15552
func Fn15552(*base.Module, int64, int32)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15836 github.com/goccy/linuxwasm2go/p109.Fn15836
func Fn15836(*base.Module, int64, int64) int32
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn16986 github.com/goccy/linuxwasm2go/p25.Fn16986
func Fn16986(*base.Module, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn16995 github.com/goccy/linuxwasm2go/p21.Fn16995
func Fn16995(*base.Module, int32, int64, int64, int64, int32, int64) int64
//go:linkname Fn16998 github.com/goccy/linuxwasm2go/p14.Fn16998
func Fn16998(*base.Module, int64, int32, int32, int64, int64, int64, int64, int64, int64, int32, int64, int32, int64)
