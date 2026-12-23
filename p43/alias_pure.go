//go:build !(linux || darwin) || !arm64 && !amd64

package p43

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
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p87.Fn261
func Fn261(*base.Module, int64, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn351 github.com/goccy/linuxwasm2go/p101.Fn351
func Fn351(*base.Module) int32
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn373 github.com/goccy/linuxwasm2go/p108.Fn373
func Fn373(*base.Module, int32)
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn468 github.com/goccy/linuxwasm2go/p110.Fn468
func Fn468(*base.Module, int32, int64, int32)
//go:linkname Fn471 github.com/goccy/linuxwasm2go/p109.Fn471
func Fn471(*base.Module, int64, int32, int32)
//go:linkname Fn479 github.com/goccy/linuxwasm2go/p73.Fn479
func Fn479(*base.Module, int32, int32, int64, int64) int32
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
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn697 github.com/goccy/linuxwasm2go/p106.Fn697
func Fn697(*base.Module, int64, int32, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p104.Fn709
func Fn709(*base.Module)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p79.Fn916
func Fn916(*base.Module, int64, int32) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p76.Fn917
func Fn917(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1202 github.com/goccy/linuxwasm2go/p109.Fn1202
func Fn1202(*base.Module, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p111.Fn1215
func Fn1215(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p114.Fn1228
func Fn1228(*base.Module, int64) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p112.Fn1229
func Fn1229(*base.Module, int64, int64)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1604 github.com/goccy/linuxwasm2go/p89.Fn1604
func Fn1604(*base.Module, int64, int64, int64) int32
//go:linkname Fn1606 github.com/goccy/linuxwasm2go/p111.Fn1606
func Fn1606(*base.Module, int64) int32
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p88.Fn1616
func Fn1616(*base.Module, int64, int64, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1633 github.com/goccy/linuxwasm2go/p78.Fn1633
func Fn1633(*base.Module, int64, int64) int32
//go:linkname Fn1657 github.com/goccy/linuxwasm2go/p114.Fn1657
func Fn1657(*base.Module, int64) int32
//go:linkname Fn1662 github.com/goccy/linuxwasm2go/p88.Fn1662
func Fn1662(*base.Module, int64, int64) int32
//go:linkname Fn1699 github.com/goccy/linuxwasm2go/p110.Fn1699
func Fn1699(*base.Module, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1731 github.com/goccy/linuxwasm2go/p61.Fn1731
func Fn1731(*base.Module, int64)
//go:linkname Fn1740 github.com/goccy/linuxwasm2go/p113.Fn1740
func Fn1740(*base.Module, int64, int64) int64
//go:linkname Fn1752 github.com/goccy/linuxwasm2go/p114.Fn1752
func Fn1752(*base.Module, int64)
//go:linkname Fn1758 github.com/goccy/linuxwasm2go/p113.Fn1758
func Fn1758(*base.Module, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p99.Fn1759
func Fn1759(*base.Module, int64, int32, int32)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2003 github.com/goccy/linuxwasm2go/p73.Fn2003
func Fn2003(*base.Module, int64, int64, int64) int32
//go:linkname Fn2216 github.com/goccy/linuxwasm2go/p44.Fn2216
func Fn2216(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2329 github.com/goccy/linuxwasm2go/p89.Fn2329
func Fn2329(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2511 github.com/goccy/linuxwasm2go/p82.Fn2511
func Fn2511(*base.Module, int64, int64) int64
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2624 github.com/goccy/linuxwasm2go/p77.Fn2624
func Fn2624(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2657 github.com/goccy/linuxwasm2go/p109.Fn2657
func Fn2657(*base.Module, int64, int32)
//go:linkname Fn2776 github.com/goccy/linuxwasm2go/p101.Fn2776
func Fn2776(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2868 github.com/goccy/linuxwasm2go/p44.Fn2868
func Fn2868(*base.Module, int64) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p52.Fn2969
func Fn2969(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2991 github.com/goccy/linuxwasm2go/p111.Fn2991
func Fn2991(*base.Module, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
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
//go:linkname Fn3480 github.com/goccy/linuxwasm2go/p88.Fn3480
func Fn3480(*base.Module, int64, int32, int64)
//go:linkname Fn3492 github.com/goccy/linuxwasm2go/p71.Fn3492
func Fn3492(*base.Module, int64, int64, int64) int64
//go:linkname Fn3504 github.com/goccy/linuxwasm2go/p102.Fn3504
func Fn3504(*base.Module, int64, int32)
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p56.Fn3505
func Fn3505(*base.Module, int64, int32)
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p101.Fn3531
func Fn3531(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3697 github.com/goccy/linuxwasm2go/p71.Fn3697
func Fn3697(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3726 github.com/goccy/linuxwasm2go/p91.Fn3726
func Fn3726(*base.Module, int64, int64) int64
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p34.Fn4073
func Fn4073(*base.Module, int64, int64, int32)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4126 github.com/goccy/linuxwasm2go/p94.Fn4126
func Fn4126(*base.Module, int64, int32) int32
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p68.Fn4129
func Fn4129(*base.Module, int64, int32) int32
//go:linkname Fn4131 github.com/goccy/linuxwasm2go/p114.Fn4131
func Fn4131(*base.Module, int64) int32
//go:linkname Fn4136 github.com/goccy/linuxwasm2go/p110.Fn4136
func Fn4136(*base.Module, int64, int64) int32
//go:linkname Fn4138 github.com/goccy/linuxwasm2go/p107.Fn4138
func Fn4138(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4313 github.com/goccy/linuxwasm2go/p79.Fn4313
func Fn4313(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4314 github.com/goccy/linuxwasm2go/p80.Fn4314
func Fn4314(*base.Module, int64, int64, int64)
//go:linkname Fn4450 github.com/goccy/linuxwasm2go/p106.Fn4450
func Fn4450(*base.Module, int64)
//go:linkname Fn4477 github.com/goccy/linuxwasm2go/p82.Fn4477
func Fn4477(*base.Module, int64, int64, int64) int64
//go:linkname Fn4504 github.com/goccy/linuxwasm2go/p112.Fn4504
func Fn4504(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4593 github.com/goccy/linuxwasm2go/p70.Fn4593
func Fn4593(*base.Module, int64, int64, int32) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4914 github.com/goccy/linuxwasm2go/p84.Fn4914
func Fn4914(*base.Module, int64)
//go:linkname Fn4916 github.com/goccy/linuxwasm2go/p87.Fn4916
func Fn4916(*base.Module, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p98.Fn4921
func Fn4921(*base.Module, int64)
//go:linkname Fn4923 github.com/goccy/linuxwasm2go/p82.Fn4923
func Fn4923(*base.Module, int64, int64, int64)
//go:linkname Fn4926 github.com/goccy/linuxwasm2go/p89.Fn4926
func Fn4926(*base.Module, int64, int64)
//go:linkname Fn4927 github.com/goccy/linuxwasm2go/p97.Fn4927
func Fn4927(*base.Module, int64, int64, int32) int64
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p42.Fn5065
func Fn5065(*base.Module, int64, int64, int64, int64, int32, int64) int64
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5615 github.com/goccy/linuxwasm2go/p100.Fn5615
func Fn5615(*base.Module, int64) int32
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5735 github.com/goccy/linuxwasm2go/p31.Fn5735
func Fn5735(*base.Module, int64) int32
//go:linkname Fn5739 github.com/goccy/linuxwasm2go/p93.Fn5739
func Fn5739(*base.Module, int64, int64, int64) int32
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6077 github.com/goccy/linuxwasm2go/p54.Fn6077
func Fn6077(*base.Module, int64, int64) int32
//go:linkname Fn6078 github.com/goccy/linuxwasm2go/p66.Fn6078
func Fn6078(*base.Module, int64, int64) int32
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn7279 github.com/goccy/linuxwasm2go/p101.Fn7279
func Fn7279(*base.Module, int64, int64, int32) int32
//go:linkname Fn7294 github.com/goccy/linuxwasm2go/p83.Fn7294
func Fn7294(*base.Module, int64, int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7528 github.com/goccy/linuxwasm2go/p112.Fn7528
func Fn7528(*base.Module, int64, int64) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7571 github.com/goccy/linuxwasm2go/p112.Fn7571
func Fn7571(*base.Module, int64)
//go:linkname Fn7575 github.com/goccy/linuxwasm2go/p111.Fn7575
func Fn7575(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7997 github.com/goccy/linuxwasm2go/p37.Fn7997
func Fn7997(*base.Module, int64, int32, int32) int32
//go:linkname Fn7998 github.com/goccy/linuxwasm2go/p58.Fn7998
func Fn7998(*base.Module, int64, int32)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p91.Fn8004
func Fn8004(*base.Module, int64) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p75.Fn8005
func Fn8005(*base.Module, int64, int64)
//go:linkname Fn8007 github.com/goccy/linuxwasm2go/p98.Fn8007
func Fn8007(*base.Module, int64)
//go:linkname Fn8046 github.com/goccy/linuxwasm2go/p105.Fn8046
func Fn8046(*base.Module, int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8262 github.com/goccy/linuxwasm2go/p37.Fn8262
func Fn8262(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn8265 github.com/goccy/linuxwasm2go/p80.Fn8265
func Fn8265(*base.Module, int32, int64, int64, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p100.Fn8274
func Fn8274(*base.Module, int64, int64, int64) int64
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p99.Fn8285
func Fn8285(*base.Module, int64, int64)
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8329 github.com/goccy/linuxwasm2go/p79.Fn8329
func Fn8329(*base.Module, int64, int64, int32) int32
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8481 github.com/goccy/linuxwasm2go/p87.Fn8481
func Fn8481(*base.Module, int64) int32
//go:linkname Fn8489 github.com/goccy/linuxwasm2go/p109.Fn8489
func Fn8489(*base.Module, int64, int32, int32)
//go:linkname Fn8573 github.com/goccy/linuxwasm2go/p63.Fn8573
func Fn8573(*base.Module, int64, int32) int32
//go:linkname Fn8574 github.com/goccy/linuxwasm2go/p74.Fn8574
func Fn8574(*base.Module, int64, int32)
//go:linkname Fn8598 github.com/goccy/linuxwasm2go/p114.Fn8598
func Fn8598(*base.Module, int64) int64
//go:linkname Fn8599 github.com/goccy/linuxwasm2go/p113.Fn8599
func Fn8599(*base.Module, int64) int64
//go:linkname Fn8600 github.com/goccy/linuxwasm2go/p112.Fn8600
func Fn8600(*base.Module, int64)
//go:linkname Fn8648 github.com/goccy/linuxwasm2go/p107.Fn8648
func Fn8648(*base.Module, int64)
//go:linkname Fn8650 github.com/goccy/linuxwasm2go/p78.Fn8650
func Fn8650(*base.Module, int64, int64, int64) int32
//go:linkname Fn8673 github.com/goccy/linuxwasm2go/p110.Fn8673
func Fn8673(*base.Module, int64) int32
//go:linkname Fn8705 github.com/goccy/linuxwasm2go/p114.Fn8705
func Fn8705(*base.Module, int64)
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn8991 github.com/goccy/linuxwasm2go/p110.Fn8991
func Fn8991(*base.Module, int64) int64
//go:linkname Fn9096 github.com/goccy/linuxwasm2go/p90.Fn9096
func Fn9096(*base.Module, int64, int64, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9324 github.com/goccy/linuxwasm2go/p92.Fn9324
func Fn9324(*base.Module, int64, int32)
//go:linkname Fn9330 github.com/goccy/linuxwasm2go/p100.Fn9330
func Fn9330(*base.Module, int64, int32, int64) int64
//go:linkname Fn9333 github.com/goccy/linuxwasm2go/p85.Fn9333
func Fn9333(*base.Module, int64, int32) int32
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn10282 github.com/goccy/linuxwasm2go/p96.Fn10282
func Fn10282(*base.Module, int64)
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
//go:linkname Fn10500 github.com/goccy/linuxwasm2go/p113.Fn10500
func Fn10500(*base.Module, int64) int32
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11541 github.com/goccy/linuxwasm2go/p107.Fn11541
func Fn11541(*base.Module, int64) int32
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11764 github.com/goccy/linuxwasm2go/p113.Fn11764
func Fn11764(*base.Module, int64, int64)
//go:linkname Fn11876 github.com/goccy/linuxwasm2go/p97.Fn11876
func Fn11876(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p103.Fn11882
func Fn11882(*base.Module, int64)
//go:linkname Fn11883 github.com/goccy/linuxwasm2go/p112.Fn11883
func Fn11883(*base.Module, int64, int64) int32
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p112.Fn11884
func Fn11884(*base.Module, int64, int64) int32
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12032 github.com/goccy/linuxwasm2go/p114.Fn12032
func Fn12032(*base.Module) int32
//go:linkname Fn12293 github.com/goccy/linuxwasm2go/p94.Fn12293
func Fn12293(*base.Module, int64, int64)
//go:linkname Fn12316 github.com/goccy/linuxwasm2go/p80.Fn12316
func Fn12316(*base.Module, int64, int64) int32
//go:linkname Fn12317 github.com/goccy/linuxwasm2go/p82.Fn12317
func Fn12317(*base.Module, int64, int64) int32
//go:linkname Fn12318 github.com/goccy/linuxwasm2go/p84.Fn12318
func Fn12318(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn12460 github.com/goccy/linuxwasm2go/p90.Fn12460
func Fn12460(*base.Module, int64, int64)
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p110.Fn12590
func Fn12590(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn12918 github.com/goccy/linuxwasm2go/p90.Fn12918
func Fn12918(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13814 github.com/goccy/linuxwasm2go/p48.Fn13814
func Fn13814(*base.Module, int64, int64, int64) int64
//go:linkname Fn14167 github.com/goccy/linuxwasm2go/p72.Fn14167
func Fn14167(*base.Module, int64, int64) int32
//go:linkname Fn14177 github.com/goccy/linuxwasm2go/p35.Fn14177
func Fn14177(*base.Module, int64, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14178 github.com/goccy/linuxwasm2go/p71.Fn14178
func Fn14178(*base.Module, int64, int64)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p92.Fn14435
func Fn14435(*base.Module, int64, int64, int32) int64
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p60.Fn14440
func Fn14440(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p109.Fn14442
func Fn14442(*base.Module, int64, int64, int32)
//go:linkname Fn14445 github.com/goccy/linuxwasm2go/p66.Fn14445
func Fn14445(*base.Module, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15784 github.com/goccy/linuxwasm2go/p78.Fn15784
func Fn15784(*base.Module, int64) int32
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15880 github.com/goccy/linuxwasm2go/p90.Fn15880
func Fn15880(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
//go:linkname Fn15922 github.com/goccy/linuxwasm2go/p108.Fn15922
func Fn15922(*base.Module, int64, int64) int64
//go:linkname Fn17093 github.com/goccy/linuxwasm2go/p65.Fn17093
func Fn17093(*base.Module, int64, int64, int64)
//go:linkname Fn17099 github.com/goccy/linuxwasm2go/p73.Fn17099
func Fn17099(*base.Module, int64)
//go:linkname Fn17100 github.com/goccy/linuxwasm2go/p36.Fn17100
func Fn17100(*base.Module, int64)
//go:linkname Fn17130 github.com/goccy/linuxwasm2go/p18.Fn17130
func Fn17130(*base.Module, int64, int64, int64)
//go:linkname Fn17164 github.com/goccy/linuxwasm2go/p45.Fn17164
func Fn17164(*base.Module, int64, int32)
//go:linkname Fn17217 github.com/goccy/linuxwasm2go/p80.Fn17217
func Fn17217(*base.Module, int64, int32, int32, int32, int32)
