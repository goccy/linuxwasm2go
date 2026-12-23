//go:build !(linux || darwin) || !arm64 && !amd64

package p42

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
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p112.Fn427
func Fn427(*base.Module, int64, int64, int32) int32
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
//go:linkname Fn580 github.com/goccy/linuxwasm2go/p81.Fn580
func Fn580(*base.Module, int64, int64, int64) int32
//go:linkname Fn581 github.com/goccy/linuxwasm2go/p58.Fn581
func Fn581(*base.Module, int64)
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn695 github.com/goccy/linuxwasm2go/p112.Fn695
func Fn695(*base.Module, int64, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn761 github.com/goccy/linuxwasm2go/p108.Fn761
func Fn761(*base.Module, int64, int32)
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn900 github.com/goccy/linuxwasm2go/p103.Fn900
func Fn900(*base.Module, int64, int32)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn913 github.com/goccy/linuxwasm2go/p63.Fn913
func Fn913(*base.Module, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p79.Fn916
func Fn916(*base.Module, int64, int32) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p76.Fn917
func Fn917(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn922 github.com/goccy/linuxwasm2go/p108.Fn922
func Fn922(*base.Module, int64, int64) int32
//go:linkname Fn939 github.com/goccy/linuxwasm2go/p114.Fn939
func Fn939(*base.Module, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1173 github.com/goccy/linuxwasm2go/p112.Fn1173
func Fn1173(*base.Module, int32) int32
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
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
//go:linkname Fn1235 github.com/goccy/linuxwasm2go/p111.Fn1235
func Fn1235(*base.Module, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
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
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1344 github.com/goccy/linuxwasm2go/p111.Fn1344
func Fn1344(*base.Module, int64) int32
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
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1378 github.com/goccy/linuxwasm2go/p114.Fn1378
func Fn1378(*base.Module, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1572 github.com/goccy/linuxwasm2go/p114.Fn1572
func Fn1572(*base.Module, int64, int64, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1699 github.com/goccy/linuxwasm2go/p110.Fn1699
func Fn1699(*base.Module, int64, int64)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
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
//go:linkname Fn2270 github.com/goccy/linuxwasm2go/p71.Fn2270
func Fn2270(*base.Module)
//go:linkname Fn2273 github.com/goccy/linuxwasm2go/p81.Fn2273
func Fn2273(*base.Module, int64)
//go:linkname Fn2299 github.com/goccy/linuxwasm2go/p70.Fn2299
func Fn2299(*base.Module, int64, int64)
//go:linkname Fn2300 github.com/goccy/linuxwasm2go/p21.Fn2300
func Fn2300(*base.Module, int64, int64)
//go:linkname Fn2302 github.com/goccy/linuxwasm2go/p21.Fn2302
func Fn2302(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2329 github.com/goccy/linuxwasm2go/p89.Fn2329
func Fn2329(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p89.Fn2332
func Fn2332(*base.Module, int64, int32) int32
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p99.Fn2401
func Fn2401(*base.Module, int64, int32)
//go:linkname Fn2465 github.com/goccy/linuxwasm2go/p109.Fn2465
func Fn2465(*base.Module, int64) int32
//go:linkname Fn2472 github.com/goccy/linuxwasm2go/p90.Fn2472
func Fn2472(*base.Module, int64, int64, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2484 github.com/goccy/linuxwasm2go/p39.Fn2484
func Fn2484(*base.Module, int64)
//go:linkname Fn2485 github.com/goccy/linuxwasm2go/p114.Fn2485
func Fn2485(*base.Module, int64)
//go:linkname Fn2490 github.com/goccy/linuxwasm2go/p114.Fn2490
func Fn2490(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn2496 github.com/goccy/linuxwasm2go/p103.Fn2496
func Fn2496(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2573 github.com/goccy/linuxwasm2go/p78.Fn2573
func Fn2573(*base.Module, int64, int32)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p112.Fn2741
func Fn2741(*base.Module, int64, int32) int64
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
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
//go:linkname Fn2951 github.com/goccy/linuxwasm2go/p72.Fn2951
func Fn2951(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn3044 github.com/goccy/linuxwasm2go/p108.Fn3044
func Fn3044(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p100.Fn3246
func Fn3246(*base.Module, int64, int64)
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p41.Fn3247
func Fn3247(*base.Module, int64, int64, int64, int64, int32)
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
//go:linkname Fn3434 github.com/goccy/linuxwasm2go/p114.Fn3434
func Fn3434(*base.Module, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3521 github.com/goccy/linuxwasm2go/p83.Fn3521
func Fn3521(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn3526 github.com/goccy/linuxwasm2go/p102.Fn3526
func Fn3526(*base.Module, int64)
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3711 github.com/goccy/linuxwasm2go/p79.Fn3711
func Fn3711(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3827 github.com/goccy/linuxwasm2go/p105.Fn3827
func Fn3827(*base.Module, int64, int64) int64
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p97.Fn3829
func Fn3829(*base.Module, int32, int64, int32) int64
//go:linkname Fn3884 github.com/goccy/linuxwasm2go/p107.Fn3884
func Fn3884(*base.Module, int64) int64
//go:linkname Fn3885 github.com/goccy/linuxwasm2go/p109.Fn3885
func Fn3885(*base.Module, int64)
//go:linkname Fn4080 github.com/goccy/linuxwasm2go/p93.Fn4080
func Fn4080(*base.Module) int64
//go:linkname Fn4126 github.com/goccy/linuxwasm2go/p94.Fn4126
func Fn4126(*base.Module, int64, int32) int32
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p68.Fn4129
func Fn4129(*base.Module, int64, int32) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4324 github.com/goccy/linuxwasm2go/p98.Fn4324
func Fn4324(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4438 github.com/goccy/linuxwasm2go/p102.Fn4438
func Fn4438(*base.Module, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4454 github.com/goccy/linuxwasm2go/p97.Fn4454
func Fn4454(*base.Module, int64, int64, int32)
//go:linkname Fn4589 github.com/goccy/linuxwasm2go/p112.Fn4589
func Fn4589(*base.Module, int64, int64, int32) int32
//go:linkname Fn4590 github.com/goccy/linuxwasm2go/p112.Fn4590
func Fn4590(*base.Module, int64, int64, int32) int32
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p63.Fn4669
func Fn4669(*base.Module, int64, int64, int32) int64
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p106.Fn5036
func Fn5036(*base.Module, int64, int64) int32
//go:linkname Fn5038 github.com/goccy/linuxwasm2go/p74.Fn5038
func Fn5038(*base.Module, int64, int64) int32
//go:linkname Fn5060 github.com/goccy/linuxwasm2go/p80.Fn5060
func Fn5060(*base.Module, int64) int64
//go:linkname Fn5064 github.com/goccy/linuxwasm2go/p33.Fn5064
func Fn5064(*base.Module, int64, int64) int32
//go:linkname Fn5117 github.com/goccy/linuxwasm2go/p95.Fn5117
func Fn5117(*base.Module, int64, int64)
//go:linkname Fn5338 github.com/goccy/linuxwasm2go/p53.Fn5338
func Fn5338(*base.Module, int64, int64) int32
//go:linkname Fn5339 github.com/goccy/linuxwasm2go/p112.Fn5339
func Fn5339(*base.Module, int64)
//go:linkname Fn5340 github.com/goccy/linuxwasm2go/p70.Fn5340
func Fn5340(*base.Module, int64)
//go:linkname Fn5343 github.com/goccy/linuxwasm2go/p70.Fn5343
func Fn5343(*base.Module, int64)
//go:linkname Fn5542 github.com/goccy/linuxwasm2go/p108.Fn5542
func Fn5542(*base.Module, int64)
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p105.Fn5552
func Fn5552(*base.Module, int64)
//go:linkname Fn5566 github.com/goccy/linuxwasm2go/p98.Fn5566
func Fn5566(*base.Module, int64, int32) int32
//go:linkname Fn5568 github.com/goccy/linuxwasm2go/p88.Fn5568
func Fn5568(*base.Module, int64, int64, int32) int64
//go:linkname Fn5576 github.com/goccy/linuxwasm2go/p111.Fn5576
func Fn5576(*base.Module, int64)
//go:linkname Fn5577 github.com/goccy/linuxwasm2go/p92.Fn5577
func Fn5577(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5585 github.com/goccy/linuxwasm2go/p100.Fn5585
func Fn5585(*base.Module, int64, int32, int64) int64
//go:linkname Fn5586 github.com/goccy/linuxwasm2go/p109.Fn5586
func Fn5586(*base.Module, int64, int32) int64
//go:linkname Fn5587 github.com/goccy/linuxwasm2go/p40.Fn5587
func Fn5587(*base.Module, int64, int32, int32) int64
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p94.Fn5594
func Fn5594(*base.Module, int64, int64, int32) int32
//go:linkname Fn5616 github.com/goccy/linuxwasm2go/p96.Fn5616
func Fn5616(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p99.Fn5618
func Fn5618(*base.Module, int64, int32, int64) int32
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p91.Fn5620
func Fn5620(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p70.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5729 github.com/goccy/linuxwasm2go/p60.Fn5729
func Fn5729(*base.Module, int64, int64, int64) int32
//go:linkname Fn5750 github.com/goccy/linuxwasm2go/p48.Fn5750
func Fn5750(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn5772 github.com/goccy/linuxwasm2go/p108.Fn5772
func Fn5772(*base.Module, int64, int32) int32
//go:linkname Fn5773 github.com/goccy/linuxwasm2go/p111.Fn5773
func Fn5773(*base.Module, int64, int64) int32
//go:linkname Fn5820 github.com/goccy/linuxwasm2go/p69.Fn5820
func Fn5820(*base.Module, int64, int32, int32) int32
//go:linkname Fn5946 github.com/goccy/linuxwasm2go/p113.Fn5946
func Fn5946(*base.Module, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn5971 github.com/goccy/linuxwasm2go/p97.Fn5971
func Fn5971(*base.Module, int64, int32, int64) int32
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6116 github.com/goccy/linuxwasm2go/p114.Fn6116
func Fn6116(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6133 github.com/goccy/linuxwasm2go/p106.Fn6133
func Fn6133(*base.Module, int64) int32
//go:linkname Fn6634 github.com/goccy/linuxwasm2go/p47.Fn6634
func Fn6634(*base.Module, int64, int32)
//go:linkname Fn6640 github.com/goccy/linuxwasm2go/p75.Fn6640
func Fn6640(*base.Module, int64, int32) int64
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7802 github.com/goccy/linuxwasm2go/p107.Fn7802
func Fn7802(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p109.Fn7821
func Fn7821(*base.Module, int64) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7878 github.com/goccy/linuxwasm2go/p110.Fn7878
func Fn7878(*base.Module, int64)
//go:linkname Fn7879 github.com/goccy/linuxwasm2go/p114.Fn7879
func Fn7879(*base.Module, int64)
//go:linkname Fn7986 github.com/goccy/linuxwasm2go/p64.Fn7986
func Fn7986(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8250 github.com/goccy/linuxwasm2go/p44.Fn8250
func Fn8250(*base.Module, int64, int64) int64
//go:linkname Fn8253 github.com/goccy/linuxwasm2go/p105.Fn8253
func Fn8253(*base.Module, int64, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p107.Fn8254
func Fn8254(*base.Module, int64, int64)
//go:linkname Fn8255 github.com/goccy/linuxwasm2go/p103.Fn8255
func Fn8255(*base.Module, int64, int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p99.Fn8275
func Fn8275(*base.Module, int64, int64, int64) int64
//go:linkname Fn8276 github.com/goccy/linuxwasm2go/p97.Fn8276
func Fn8276(*base.Module, int64, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8470 github.com/goccy/linuxwasm2go/p98.Fn8470
func Fn8470(*base.Module, int64, int32) int32
//go:linkname Fn8473 github.com/goccy/linuxwasm2go/p113.Fn8473
func Fn8473(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8608 github.com/goccy/linuxwasm2go/p108.Fn8608
func Fn8608(*base.Module, int64)
//go:linkname Fn8617 github.com/goccy/linuxwasm2go/p73.Fn8617
func Fn8617(*base.Module, int64, int32)
//go:linkname Fn8695 github.com/goccy/linuxwasm2go/p106.Fn8695
func Fn8695(*base.Module, int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p98.Fn8700
func Fn8700(*base.Module, int64, int64, int32) int32
//go:linkname Fn8716 github.com/goccy/linuxwasm2go/p114.Fn8716
func Fn8716(*base.Module, int64)
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p99.Fn8722
func Fn8722(*base.Module, int64)
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p113.Fn8723
func Fn8723(*base.Module, int64) int32
//go:linkname Fn8724 github.com/goccy/linuxwasm2go/p68.Fn8724
func Fn8724(*base.Module, int64, int64) int32
//go:linkname Fn8725 github.com/goccy/linuxwasm2go/p112.Fn8725
func Fn8725(*base.Module, int64)
//go:linkname Fn8880 github.com/goccy/linuxwasm2go/p77.Fn8880
func Fn8880(*base.Module, int64)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8920 github.com/goccy/linuxwasm2go/p82.Fn8920
func Fn8920(*base.Module) int32
//go:linkname Fn8923 github.com/goccy/linuxwasm2go/p112.Fn8923
func Fn8923(*base.Module, int32) int32
//go:linkname Fn10991 github.com/goccy/linuxwasm2go/p56.Fn10991
func Fn10991(*base.Module, int64, int32, int32)
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11568 github.com/goccy/linuxwasm2go/p112.Fn11568
func Fn11568(*base.Module, int64, int32) int64
//go:linkname Fn11584 github.com/goccy/linuxwasm2go/p105.Fn11584
func Fn11584(*base.Module, int64) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12032 github.com/goccy/linuxwasm2go/p114.Fn12032
func Fn12032(*base.Module) int32
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12680 github.com/goccy/linuxwasm2go/p113.Fn12680
func Fn12680(*base.Module, int64, int64)
//go:linkname Fn12681 github.com/goccy/linuxwasm2go/p113.Fn12681
func Fn12681(*base.Module, int64)
//go:linkname Fn13418 github.com/goccy/linuxwasm2go/p109.Fn13418
func Fn13418(*base.Module, int64, int64) int64
//go:linkname Fn13422 github.com/goccy/linuxwasm2go/p84.Fn13422
func Fn13422(*base.Module, int64, int64, int64)
//go:linkname Fn13462 github.com/goccy/linuxwasm2go/p54.Fn13462
func Fn13462(*base.Module, int64, int64) int64
//go:linkname Fn13474 github.com/goccy/linuxwasm2go/p17.Fn13474
func Fn13474(*base.Module, int64, int64, int32) int32
//go:linkname Fn13493 github.com/goccy/linuxwasm2go/p114.Fn13493
func Fn13493(*base.Module, int64)
//go:linkname Fn13496 github.com/goccy/linuxwasm2go/p113.Fn13496
func Fn13496(*base.Module, int64, int64, int64) int32
//go:linkname Fn13523 github.com/goccy/linuxwasm2go/p104.Fn13523
func Fn13523(*base.Module, int64, int64)
//go:linkname Fn13552 github.com/goccy/linuxwasm2go/p114.Fn13552
func Fn13552(*base.Module, int64)
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p31.Fn13925
func Fn13925(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn13953 github.com/goccy/linuxwasm2go/p67.Fn13953
func Fn13953(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn13967 github.com/goccy/linuxwasm2go/p69.Fn13967
func Fn13967(*base.Module, int64, int64, int64) int32
//go:linkname Fn14006 github.com/goccy/linuxwasm2go/p111.Fn14006
func Fn14006(*base.Module) int32
//go:linkname Fn14042 github.com/goccy/linuxwasm2go/p115.Fn14042
func Fn14042(*base.Module, int64, int64) int32
//go:linkname Fn14068 github.com/goccy/linuxwasm2go/p86.Fn14068
func Fn14068(*base.Module, int64, int32) int64
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p21.Fn14105
func Fn14105(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14113 github.com/goccy/linuxwasm2go/p49.Fn14113
func Fn14113(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p114.Fn14119
func Fn14119(*base.Module, int64)
//go:linkname Fn14243 github.com/goccy/linuxwasm2go/p75.Fn14243
func Fn14243(*base.Module, int64, int64, int64) int32
//go:linkname Fn14250 github.com/goccy/linuxwasm2go/p77.Fn14250
func Fn14250(*base.Module, int64, int32, int32)
//go:linkname Fn14255 github.com/goccy/linuxwasm2go/p46.Fn14255
func Fn14255(*base.Module, int64, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn14256 github.com/goccy/linuxwasm2go/p66.Fn14256
func Fn14256(*base.Module, int64, int64) int32
//go:linkname Fn14270 github.com/goccy/linuxwasm2go/p71.Fn14270
func Fn14270(*base.Module, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn14346 github.com/goccy/linuxwasm2go/p61.Fn14346
func Fn14346(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn15711 github.com/goccy/linuxwasm2go/p101.Fn15711
func Fn15711(*base.Module, int64, int64) int32
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15852 github.com/goccy/linuxwasm2go/p79.Fn15852
func Fn15852(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15919 github.com/goccy/linuxwasm2go/p70.Fn15919
func Fn15919(*base.Module, int64, int64, int32) int64
//go:linkname Fn15924 github.com/goccy/linuxwasm2go/p87.Fn15924
func Fn15924(*base.Module, int64, int32) int32
