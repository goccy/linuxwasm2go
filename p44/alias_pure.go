//go:build !(linux || darwin) || !arm64 && !amd64

package p44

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
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p87.Fn261
func Fn261(*base.Module, int64, int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p112.Fn266
func Fn266(*base.Module, int64, int64, int32)
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p76.Fn272
func Fn272(*base.Module, int64)
//go:linkname Fn289 github.com/goccy/linuxwasm2go/p5.Fn289
func Fn289(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p112.Fn427
func Fn427(*base.Module, int64, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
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
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn697 github.com/goccy/linuxwasm2go/p106.Fn697
func Fn697(*base.Module, int64, int32, int64) int32
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p104.Fn709
func Fn709(*base.Module)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn901 github.com/goccy/linuxwasm2go/p101.Fn901
func Fn901(*base.Module, int64, int64, int32)
//go:linkname Fn920 github.com/goccy/linuxwasm2go/p97.Fn920
func Fn920(*base.Module, int64, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p84.Fn1120
func Fn1120(*base.Module, int64, int64)
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p92.Fn1207
func Fn1207(*base.Module, int64)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p110.Fn1234
func Fn1234(*base.Module, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
//go:linkname Fn1237 github.com/goccy/linuxwasm2go/p110.Fn1237
func Fn1237(*base.Module, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1276 github.com/goccy/linuxwasm2go/p90.Fn1276
func Fn1276(*base.Module, int64, int32, int32)
//go:linkname Fn1282 github.com/goccy/linuxwasm2go/p112.Fn1282
func Fn1282(*base.Module, int64) int64
//go:linkname Fn1283 github.com/goccy/linuxwasm2go/p112.Fn1283
func Fn1283(*base.Module, int64, int64)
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
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1422 github.com/goccy/linuxwasm2go/p30.Fn1422
func Fn1422(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p59.Fn1507
func Fn1507(*base.Module, int32, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p113.Fn1675
func Fn1675(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1722 github.com/goccy/linuxwasm2go/p114.Fn1722
func Fn1722(*base.Module, int64, int64)
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p83.Fn1724
func Fn1724(*base.Module, int64, int32)
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2253 github.com/goccy/linuxwasm2go/p94.Fn2253
func Fn2253(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2329 github.com/goccy/linuxwasm2go/p89.Fn2329
func Fn2329(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2476 github.com/goccy/linuxwasm2go/p52.Fn2476
func Fn2476(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2504 github.com/goccy/linuxwasm2go/p67.Fn2504
func Fn2504(*base.Module, int64, int64, int64) int64
//go:linkname Fn2537 github.com/goccy/linuxwasm2go/p60.Fn2537
func Fn2537(*base.Module, int64) int32
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2604 github.com/goccy/linuxwasm2go/p89.Fn2604
func Fn2604(*base.Module, int64, int64)
//go:linkname Fn2643 github.com/goccy/linuxwasm2go/p54.Fn2643
func Fn2643(*base.Module, int64, int64) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p79.Fn2971
func Fn2971(*base.Module, int64, int64) int32
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p79.Fn2972
func Fn2972(*base.Module, int64, int64) int32
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p102.Fn3098
func Fn3098(*base.Module, int64, int64, int32, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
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
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p94.Fn3275
func Fn3275(*base.Module, int64) int64
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3281 github.com/goccy/linuxwasm2go/p65.Fn3281
func Fn3281(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p92.Fn3451
func Fn3451(*base.Module, int64)
//go:linkname Fn3466 github.com/goccy/linuxwasm2go/p26.Fn3466
func Fn3466(*base.Module, int64, int64, int64, int64, int32, int32, int64, int64, int32) int32
//go:linkname Fn3469 github.com/goccy/linuxwasm2go/p75.Fn3469
func Fn3469(*base.Module, int64, int64, int64) int32
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3501 github.com/goccy/linuxwasm2go/p43.Fn3501
func Fn3501(*base.Module, int64)
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p69.Fn3506
func Fn3506(*base.Module, int32)
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p73.Fn3515
func Fn3515(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3736 github.com/goccy/linuxwasm2go/p101.Fn3736
func Fn3736(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3894 github.com/goccy/linuxwasm2go/p65.Fn3894
func Fn3894(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn3908 github.com/goccy/linuxwasm2go/p100.Fn3908
func Fn3908(*base.Module, int64, int64, int32) int64
//go:linkname Fn3909 github.com/goccy/linuxwasm2go/p114.Fn3909
func Fn3909(*base.Module, int64)
//go:linkname Fn3918 github.com/goccy/linuxwasm2go/p87.Fn3918
func Fn3918(*base.Module, int64, int64, int64) int32
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p113.Fn3920
func Fn3920(*base.Module, int64, int64, int64) int64
//go:linkname Fn3923 github.com/goccy/linuxwasm2go/p109.Fn3923
func Fn3923(*base.Module, int64, int64) int64
//go:linkname Fn3929 github.com/goccy/linuxwasm2go/p103.Fn3929
func Fn3929(*base.Module, int64, int64) int64
//go:linkname Fn3943 github.com/goccy/linuxwasm2go/p73.Fn3943
func Fn3943(*base.Module, int64) int32
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p79.Fn3954
func Fn3954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3957 github.com/goccy/linuxwasm2go/p70.Fn3957
func Fn3957(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3966 github.com/goccy/linuxwasm2go/p49.Fn3966
func Fn3966(*base.Module, int64) int32
//go:linkname Fn3978 github.com/goccy/linuxwasm2go/p45.Fn3978
func Fn3978(*base.Module, int64) int32
//go:linkname Fn3979 github.com/goccy/linuxwasm2go/p78.Fn3979
func Fn3979(*base.Module, int64, int64) int32
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4120 github.com/goccy/linuxwasm2go/p99.Fn4120
func Fn4120(*base.Module, int64, int64)
//go:linkname Fn4123 github.com/goccy/linuxwasm2go/p86.Fn4123
func Fn4123(*base.Module, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p101.Fn4213
func Fn4213(*base.Module, int64) int32
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p104.Fn4216
func Fn4216(*base.Module, int64)
//go:linkname Fn4219 github.com/goccy/linuxwasm2go/p113.Fn4219
func Fn4219(*base.Module)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4421 github.com/goccy/linuxwasm2go/p102.Fn4421
func Fn4421(*base.Module, int64) int64
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4674 github.com/goccy/linuxwasm2go/p105.Fn4674
func Fn4674(*base.Module, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p100.Fn4681
func Fn4681(*base.Module, int64, int64, int32) int64
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5615 github.com/goccy/linuxwasm2go/p100.Fn5615
func Fn5615(*base.Module, int64) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p70.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p107.Fn5962
func Fn5962(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6062 github.com/goccy/linuxwasm2go/p92.Fn6062
func Fn6062(*base.Module, int64, int32, int64)
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6431 github.com/goccy/linuxwasm2go/p62.Fn6431
func Fn6431(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p104.Fn6452
func Fn6452(*base.Module, int64, int64)
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p80.Fn6453
func Fn6453(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6455 github.com/goccy/linuxwasm2go/p72.Fn6455
func Fn6455(*base.Module, int64, int32, int32) int32
//go:linkname Fn6460 github.com/goccy/linuxwasm2go/p62.Fn6460
func Fn6460(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn6466 github.com/goccy/linuxwasm2go/p103.Fn6466
func Fn6466(*base.Module, int64, int32, int64, int64)
//go:linkname Fn6889 github.com/goccy/linuxwasm2go/p114.Fn6889
func Fn6889(*base.Module, int64) int64
//go:linkname Fn6899 github.com/goccy/linuxwasm2go/p114.Fn6899
func Fn6899(*base.Module, int64) int64
//go:linkname Fn6918 github.com/goccy/linuxwasm2go/p114.Fn6918
func Fn6918(*base.Module, int64) int32
//go:linkname Fn6920 github.com/goccy/linuxwasm2go/p114.Fn6920
func Fn6920(*base.Module, int64)
//go:linkname Fn6928 github.com/goccy/linuxwasm2go/p86.Fn6928
func Fn6928(*base.Module, int64)
//go:linkname Fn6931 github.com/goccy/linuxwasm2go/p103.Fn6931
func Fn6931(*base.Module, int64, int64) int32
//go:linkname Fn6936 github.com/goccy/linuxwasm2go/p108.Fn6936
func Fn6936(*base.Module, int64, int64, int32, int64, int64, int32) int32
//go:linkname Fn6943 github.com/goccy/linuxwasm2go/p71.Fn6943
func Fn6943(*base.Module, int64)
//go:linkname Fn6959 github.com/goccy/linuxwasm2go/p114.Fn6959
func Fn6959(*base.Module, int64) int32
//go:linkname Fn7001 github.com/goccy/linuxwasm2go/p70.Fn7001
func Fn7001(*base.Module, int64, int32) int32
//go:linkname Fn7010 github.com/goccy/linuxwasm2go/p69.Fn7010
func Fn7010(*base.Module, int64, int64) int64
//go:linkname Fn7028 github.com/goccy/linuxwasm2go/p69.Fn7028
func Fn7028(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7042 github.com/goccy/linuxwasm2go/p23.Fn7042
func Fn7042(*base.Module, int64, int32) int32
//go:linkname Fn7045 github.com/goccy/linuxwasm2go/p115.Fn7045
func Fn7045(*base.Module, int64) int32
//go:linkname Fn7534 github.com/goccy/linuxwasm2go/p112.Fn7534
func Fn7534(*base.Module, int64, int64, int64) int32
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7857 github.com/goccy/linuxwasm2go/p112.Fn7857
func Fn7857(*base.Module, int32) int32
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7871 github.com/goccy/linuxwasm2go/p87.Fn7871
func Fn7871(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8295 github.com/goccy/linuxwasm2go/p79.Fn8295
func Fn8295(*base.Module, int64)
//go:linkname Fn8296 github.com/goccy/linuxwasm2go/p79.Fn8296
func Fn8296(*base.Module, int64) int64
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8342 github.com/goccy/linuxwasm2go/p52.Fn8342
func Fn8342(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p103.Fn8366
func Fn8366(*base.Module, int64, int64, int64)
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8443 github.com/goccy/linuxwasm2go/p72.Fn8443
func Fn8443(*base.Module, int64, int64) int32
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9576 github.com/goccy/linuxwasm2go/p114.Fn9576
func Fn9576(*base.Module, int64, int64)
//go:linkname Fn9585 github.com/goccy/linuxwasm2go/p113.Fn9585
func Fn9585(*base.Module, int64, int64, int64)
//go:linkname Fn9589 github.com/goccy/linuxwasm2go/p106.Fn9589
func Fn9589(*base.Module, int64, int64) int32
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn10264 github.com/goccy/linuxwasm2go/p62.Fn10264
func Fn10264(*base.Module, int64, int64, int32) int64
//go:linkname Fn10265 github.com/goccy/linuxwasm2go/p114.Fn10265
func Fn10265(*base.Module, int64)
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p114.Fn10268
func Fn10268(*base.Module, int64)
//go:linkname Fn10282 github.com/goccy/linuxwasm2go/p96.Fn10282
func Fn10282(*base.Module, int64)
//go:linkname Fn10310 github.com/goccy/linuxwasm2go/p87.Fn10310
func Fn10310(*base.Module, int64)
//go:linkname Fn10330 github.com/goccy/linuxwasm2go/p73.Fn10330
func Fn10330(*base.Module, int64) int32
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
//go:linkname Fn10989 github.com/goccy/linuxwasm2go/p46.Fn10989
func Fn10989(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn10990 github.com/goccy/linuxwasm2go/p65.Fn10990
func Fn10990(*base.Module, int64)
//go:linkname Fn10996 github.com/goccy/linuxwasm2go/p63.Fn10996
func Fn10996(*base.Module, int64, int64, int64) int32
//go:linkname Fn10998 github.com/goccy/linuxwasm2go/p52.Fn10998
func Fn10998(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn11001 github.com/goccy/linuxwasm2go/p56.Fn11001
func Fn11001(*base.Module, int64, int32) int32
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p102.Fn11202
func Fn11202(*base.Module, int64, int64, int32) int32
//go:linkname Fn11268 github.com/goccy/linuxwasm2go/p73.Fn11268
func Fn11268(*base.Module, int64, int64) int32
//go:linkname Fn11270 github.com/goccy/linuxwasm2go/p55.Fn11270
func Fn11270(*base.Module, int64, int32) int32
//go:linkname Fn11290 github.com/goccy/linuxwasm2go/p93.Fn11290
func Fn11290(*base.Module, int64, int64) int32
//go:linkname Fn11309 github.com/goccy/linuxwasm2go/p109.Fn11309
func Fn11309(*base.Module, int64, int32)
//go:linkname Fn11447 github.com/goccy/linuxwasm2go/p98.Fn11447
func Fn11447(*base.Module, int64, int32)
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p94.Fn11457
func Fn11457(*base.Module, int64)
//go:linkname Fn11465 github.com/goccy/linuxwasm2go/p102.Fn11465
func Fn11465(*base.Module, int64, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11499 github.com/goccy/linuxwasm2go/p112.Fn11499
func Fn11499(*base.Module, int64, int64, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11551 github.com/goccy/linuxwasm2go/p108.Fn11551
func Fn11551(*base.Module, int64, int32)
//go:linkname Fn11552 github.com/goccy/linuxwasm2go/p81.Fn11552
func Fn11552(*base.Module, int64)
//go:linkname Fn11554 github.com/goccy/linuxwasm2go/p53.Fn11554
func Fn11554(*base.Module, int64)
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p68.Fn11780
func Fn11780(*base.Module, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11896 github.com/goccy/linuxwasm2go/p90.Fn11896
func Fn11896(*base.Module, int64, int32) int64
//go:linkname Fn12223 github.com/goccy/linuxwasm2go/p98.Fn12223
func Fn12223(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn12278 github.com/goccy/linuxwasm2go/p91.Fn12278
func Fn12278(*base.Module, int64, int32, int32)
//go:linkname Fn12297 github.com/goccy/linuxwasm2go/p43.Fn12297
func Fn12297(*base.Module, int64, int64) int32
//go:linkname Fn12511 github.com/goccy/linuxwasm2go/p82.Fn12511
func Fn12511(*base.Module, int64, int64) int32
//go:linkname Fn13424 github.com/goccy/linuxwasm2go/p97.Fn13424
func Fn13424(*base.Module, int64)
//go:linkname Fn13433 github.com/goccy/linuxwasm2go/p62.Fn13433
func Fn13433(*base.Module, int64, int32, int64, int64, int64, int32)
//go:linkname Fn13542 github.com/goccy/linuxwasm2go/p69.Fn13542
func Fn13542(*base.Module, int64, int64, int64) int32
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn13571 github.com/goccy/linuxwasm2go/p80.Fn13571
func Fn13571(*base.Module, int64, int64, int32) int32
//go:linkname Fn13574 github.com/goccy/linuxwasm2go/p79.Fn13574
func Fn13574(*base.Module, int64)
//go:linkname Fn13577 github.com/goccy/linuxwasm2go/p53.Fn13577
func Fn13577(*base.Module, int64)
//go:linkname Fn13592 github.com/goccy/linuxwasm2go/p79.Fn13592
func Fn13592(*base.Module, int64, int32)
//go:linkname Fn13721 github.com/goccy/linuxwasm2go/p72.Fn13721
func Fn13721(*base.Module, int64)
//go:linkname Fn13722 github.com/goccy/linuxwasm2go/p82.Fn13722
func Fn13722(*base.Module, int64)
//go:linkname Fn13727 github.com/goccy/linuxwasm2go/p92.Fn13727
func Fn13727(*base.Module, int64, int64) int32
//go:linkname Fn13777 github.com/goccy/linuxwasm2go/p47.Fn13777
func Fn13777(*base.Module, int64, int32, int32)
//go:linkname Fn14069 github.com/goccy/linuxwasm2go/p113.Fn14069
func Fn14069(*base.Module, int64, int32) int64
//go:linkname Fn14102 github.com/goccy/linuxwasm2go/p53.Fn14102
func Fn14102(*base.Module, int64, int64, int64)
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14215 github.com/goccy/linuxwasm2go/p78.Fn14215
func Fn14215(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14720 github.com/goccy/linuxwasm2go/p106.Fn14720
func Fn14720(*base.Module, int64, int64, int64)
//go:linkname Fn14757 github.com/goccy/linuxwasm2go/p32.Fn14757
func Fn14757(*base.Module, int64)
//go:linkname Fn14760 github.com/goccy/linuxwasm2go/p45.Fn14760
func Fn14760(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn14771 github.com/goccy/linuxwasm2go/p77.Fn14771
func Fn14771(*base.Module, int64, int64, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn14772 github.com/goccy/linuxwasm2go/p81.Fn14772
func Fn14772(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn14787 github.com/goccy/linuxwasm2go/p81.Fn14787
func Fn14787(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15240 github.com/goccy/linuxwasm2go/p79.Fn15240
func Fn15240(*base.Module, int64, int64)
//go:linkname Fn15246 github.com/goccy/linuxwasm2go/p96.Fn15246
func Fn15246(*base.Module, int64, int32) int32
//go:linkname Fn15247 github.com/goccy/linuxwasm2go/p103.Fn15247
func Fn15247(*base.Module, int64)
//go:linkname Fn15260 github.com/goccy/linuxwasm2go/p70.Fn15260
func Fn15260(*base.Module, int64) int64
//go:linkname Fn15266 github.com/goccy/linuxwasm2go/p50.Fn15266
func Fn15266(*base.Module, int64)
//go:linkname Fn15267 github.com/goccy/linuxwasm2go/p103.Fn15267
func Fn15267(*base.Module, int64)
//go:linkname Fn15335 github.com/goccy/linuxwasm2go/p66.Fn15335
func Fn15335(*base.Module, int64, int32) int32
//go:linkname Fn15418 github.com/goccy/linuxwasm2go/p105.Fn15418
func Fn15418(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15711 github.com/goccy/linuxwasm2go/p101.Fn15711
func Fn15711(*base.Module, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15784 github.com/goccy/linuxwasm2go/p78.Fn15784
func Fn15784(*base.Module, int64) int32
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15851 github.com/goccy/linuxwasm2go/p87.Fn15851
func Fn15851(*base.Module, int32) int64
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15870 github.com/goccy/linuxwasm2go/p113.Fn15870
func Fn15870(*base.Module, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
