//go:build !(linux || darwin) || !arm64 && !amd64

package p95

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
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn295 github.com/goccy/linuxwasm2go/p44.Fn295
func Fn295(*base.Module, int64) int32
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn337 github.com/goccy/linuxwasm2go/p68.Fn337
func Fn337(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn382 github.com/goccy/linuxwasm2go/p110.Fn382
func Fn382(*base.Module, int64)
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
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p79.Fn574
func Fn574(*base.Module, int64, int32, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn602 github.com/goccy/linuxwasm2go/p75.Fn602
func Fn602(*base.Module, int64, int64, int64) int64
//go:linkname Fn603 github.com/goccy/linuxwasm2go/p79.Fn603
func Fn603(*base.Module, int64)
//go:linkname Fn617 github.com/goccy/linuxwasm2go/p90.Fn617
func Fn617(*base.Module, int64, int32)
//go:linkname Fn618 github.com/goccy/linuxwasm2go/p98.Fn618
func Fn618(*base.Module, int64, int32) int32
//go:linkname Fn678 github.com/goccy/linuxwasm2go/p72.Fn678
func Fn678(*base.Module, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn776 github.com/goccy/linuxwasm2go/p101.Fn776
func Fn776(*base.Module, int64, int64)
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p80.Fn867
func Fn867(*base.Module, int64, int32) int64
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p110.Fn891
func Fn891(*base.Module, int64, int64)
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn906 github.com/goccy/linuxwasm2go/p82.Fn906
func Fn906(*base.Module, int64, int32) int64
//go:linkname Fn920 github.com/goccy/linuxwasm2go/p97.Fn920
func Fn920(*base.Module, int64, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn935 github.com/goccy/linuxwasm2go/p67.Fn935
func Fn935(*base.Module, int64)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1174 github.com/goccy/linuxwasm2go/p24.Fn1174
func Fn1174(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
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
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p110.Fn1234
func Fn1234(*base.Module, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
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
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p108.Fn1332
func Fn1332(*base.Module, int64, int64) int32
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p79.Fn1353
func Fn1353(*base.Module, int64, int32, int64)
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p105.Fn1357
func Fn1357(*base.Module, int64) int32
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
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p114.Fn1371
func Fn1371(*base.Module, int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p114.Fn1374
func Fn1374(*base.Module, int64, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p58.Fn1421
func Fn1421(*base.Module, int32, int64, int64) int32
//go:linkname Fn1422 github.com/goccy/linuxwasm2go/p30.Fn1422
func Fn1422(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p111.Fn1454
func Fn1454(*base.Module) int32
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1570 github.com/goccy/linuxwasm2go/p111.Fn1570
func Fn1570(*base.Module, int64) int32
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p111.Fn1571
func Fn1571(*base.Module, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1612 github.com/goccy/linuxwasm2go/p62.Fn1612
func Fn1612(*base.Module, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1725 github.com/goccy/linuxwasm2go/p96.Fn1725
func Fn1725(*base.Module, int64) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2403 github.com/goccy/linuxwasm2go/p87.Fn2403
func Fn2403(*base.Module, int32, int32) int64
//go:linkname Fn2404 github.com/goccy/linuxwasm2go/p112.Fn2404
func Fn2404(*base.Module, int64)
//go:linkname Fn2463 github.com/goccy/linuxwasm2go/p109.Fn2463
func Fn2463(*base.Module, int64) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2491 github.com/goccy/linuxwasm2go/p56.Fn2491
func Fn2491(*base.Module, int64, int64, int64) int64
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2550 github.com/goccy/linuxwasm2go/p60.Fn2550
func Fn2550(*base.Module, int64, int64, int64) int64
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p112.Fn2741
func Fn2741(*base.Module, int64, int32) int64
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2910 github.com/goccy/linuxwasm2go/p99.Fn2910
func Fn2910(*base.Module, int64, int64)
//go:linkname Fn2987 github.com/goccy/linuxwasm2go/p97.Fn2987
func Fn2987(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p65.Fn3087
func Fn3087(*base.Module, int64, int64, int32)
//go:linkname Fn3088 github.com/goccy/linuxwasm2go/p97.Fn3088
func Fn3088(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3130 github.com/goccy/linuxwasm2go/p57.Fn3130
func Fn3130(*base.Module, int64, int64) int32
//go:linkname Fn3131 github.com/goccy/linuxwasm2go/p105.Fn3131
func Fn3131(*base.Module, int64, int64, int32) int32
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
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p100.Fn3380
func Fn3380(*base.Module, int64)
//go:linkname Fn3388 github.com/goccy/linuxwasm2go/p103.Fn3388
func Fn3388(*base.Module, int64, int64, int32) int64
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3546 github.com/goccy/linuxwasm2go/p98.Fn3546
func Fn3546(*base.Module, int64)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p46.Fn3724
func Fn3724(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3736 github.com/goccy/linuxwasm2go/p101.Fn3736
func Fn3736(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3763 github.com/goccy/linuxwasm2go/p72.Fn3763
func Fn3763(*base.Module, int64, int64) int64
//go:linkname Fn3770 github.com/goccy/linuxwasm2go/p47.Fn3770
func Fn3770(*base.Module, int64, int32, int64) int32
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p80.Fn3897
func Fn3897(*base.Module, int64, int32, int64) int32
//go:linkname Fn3942 github.com/goccy/linuxwasm2go/p27.Fn3942
func Fn3942(*base.Module, int64, int64, int32) int64
//go:linkname Fn3952 github.com/goccy/linuxwasm2go/p81.Fn3952
func Fn3952(*base.Module, int32, int64, int32) int32
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p105.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4025 github.com/goccy/linuxwasm2go/p104.Fn4025
func Fn4025(*base.Module, int64) int64
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p73.Fn4037
func Fn4037(*base.Module, int64, int64, int64)
//go:linkname Fn4040 github.com/goccy/linuxwasm2go/p98.Fn4040
func Fn4040(*base.Module, int64, int32)
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p94.Fn4071
func Fn4071(*base.Module, int64, int64)
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4090 github.com/goccy/linuxwasm2go/p111.Fn4090
func Fn4090(*base.Module, int64)
//go:linkname Fn4096 github.com/goccy/linuxwasm2go/p102.Fn4096
func Fn4096(*base.Module, int64, int64)
//go:linkname Fn4097 github.com/goccy/linuxwasm2go/p108.Fn4097
func Fn4097(*base.Module, int64)
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4104 github.com/goccy/linuxwasm2go/p111.Fn4104
func Fn4104(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4111 github.com/goccy/linuxwasm2go/p101.Fn4111
func Fn4111(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4115 github.com/goccy/linuxwasm2go/p100.Fn4115
func Fn4115(*base.Module, int64) int64
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p114.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4120 github.com/goccy/linuxwasm2go/p99.Fn4120
func Fn4120(*base.Module, int64, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4123 github.com/goccy/linuxwasm2go/p86.Fn4123
func Fn4123(*base.Module, int64)
//go:linkname Fn4126 github.com/goccy/linuxwasm2go/p94.Fn4126
func Fn4126(*base.Module, int64, int32) int32
//go:linkname Fn4134 github.com/goccy/linuxwasm2go/p110.Fn4134
func Fn4134(*base.Module, int64, int32, int32)
//go:linkname Fn4135 github.com/goccy/linuxwasm2go/p107.Fn4135
func Fn4135(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4141 github.com/goccy/linuxwasm2go/p114.Fn4141
func Fn4141(*base.Module, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p114.Fn4175
func Fn4175(*base.Module, int32) int32
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p110.Fn4177
func Fn4177(*base.Module, int32, int64)
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p101.Fn4213
func Fn4213(*base.Module, int64) int32
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p104.Fn4216
func Fn4216(*base.Module, int64)
//go:linkname Fn4239 github.com/goccy/linuxwasm2go/p90.Fn4239
func Fn4239(*base.Module, int64)
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4342 github.com/goccy/linuxwasm2go/p72.Fn4342
func Fn4342(*base.Module, int64, int64, int64) int32
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4389 github.com/goccy/linuxwasm2go/p62.Fn4389
func Fn4389(*base.Module, int64, int64) int32
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p111.Fn4424
func Fn4424(*base.Module, int64, int32) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4462 github.com/goccy/linuxwasm2go/p113.Fn4462
func Fn4462(*base.Module, int64, int32) int32
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4594 github.com/goccy/linuxwasm2go/p74.Fn4594
func Fn4594(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p87.Fn4595
func Fn4595(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4660 github.com/goccy/linuxwasm2go/p63.Fn4660
func Fn4660(*base.Module, int64) int32
//go:linkname Fn4665 github.com/goccy/linuxwasm2go/p100.Fn4665
func Fn4665(*base.Module, int64, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4679 github.com/goccy/linuxwasm2go/p74.Fn4679
func Fn4679(*base.Module, int64) int32
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn4740 github.com/goccy/linuxwasm2go/p79.Fn4740
func Fn4740(*base.Module, int64)
//go:linkname Fn4903 github.com/goccy/linuxwasm2go/p83.Fn4903
func Fn4903(*base.Module, int64) int64
//go:linkname Fn4905 github.com/goccy/linuxwasm2go/p84.Fn4905
func Fn4905(*base.Module, int64)
//go:linkname Fn5161 github.com/goccy/linuxwasm2go/p101.Fn5161
func Fn5161(*base.Module, int64, int64, int64, int32, int64, int64, int64) int32
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p56.Fn5413
func Fn5413(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5423 github.com/goccy/linuxwasm2go/p78.Fn5423
func Fn5423(*base.Module, int64, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn5523 github.com/goccy/linuxwasm2go/p53.Fn5523
func Fn5523(*base.Module, int64, int64) int64
//go:linkname Fn5619 github.com/goccy/linuxwasm2go/p104.Fn5619
func Fn5619(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p91.Fn5620
func Fn5620(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p70.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5715 github.com/goccy/linuxwasm2go/p106.Fn5715
func Fn5715(*base.Module, int64) int32
//go:linkname Fn5717 github.com/goccy/linuxwasm2go/p96.Fn5717
func Fn5717(*base.Module, int64) int32
//go:linkname Fn5722 github.com/goccy/linuxwasm2go/p85.Fn5722
func Fn5722(*base.Module, int64, int64, int32) int32
//go:linkname Fn5723 github.com/goccy/linuxwasm2go/p80.Fn5723
func Fn5723(*base.Module, int64, int64, int32) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5747 github.com/goccy/linuxwasm2go/p110.Fn5747
func Fn5747(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5838 github.com/goccy/linuxwasm2go/p48.Fn5838
func Fn5838(*base.Module, int64)
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p28.Fn5846
func Fn5846(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn5882 github.com/goccy/linuxwasm2go/p75.Fn5882
func Fn5882(*base.Module, int64, int64, int64, int32, int64, int32) int32
//go:linkname Fn5916 github.com/goccy/linuxwasm2go/p61.Fn5916
func Fn5916(*base.Module, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p103.Fn5957
func Fn5957(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p89.Fn5958
func Fn5958(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn5981 github.com/goccy/linuxwasm2go/p60.Fn5981
func Fn5981(*base.Module, int64)
//go:linkname Fn6098 github.com/goccy/linuxwasm2go/p33.Fn6098
func Fn6098(*base.Module, int64, int64) int32
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6103 github.com/goccy/linuxwasm2go/p106.Fn6103
func Fn6103(*base.Module, int64, int32, int32) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p52.Fn6110
func Fn6110(*base.Module, int64, int64) int32
//go:linkname Fn6126 github.com/goccy/linuxwasm2go/p101.Fn6126
func Fn6126(*base.Module, int64) int32
//go:linkname Fn6165 github.com/goccy/linuxwasm2go/p70.Fn6165
func Fn6165(*base.Module, int64)
//go:linkname Fn6258 github.com/goccy/linuxwasm2go/p79.Fn6258
func Fn6258(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6264 github.com/goccy/linuxwasm2go/p55.Fn6264
func Fn6264(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn6272 github.com/goccy/linuxwasm2go/p96.Fn6272
func Fn6272(*base.Module, int64, int64, int32) int32
//go:linkname Fn6298 github.com/goccy/linuxwasm2go/p34.Fn6298
func Fn6298(*base.Module, int64, int32, int64) int64
//go:linkname Fn6310 github.com/goccy/linuxwasm2go/p101.Fn6310
func Fn6310(*base.Module, int64, int64) int64
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p48.Fn6311
func Fn6311(*base.Module, int64, int64) int32
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6344 github.com/goccy/linuxwasm2go/p99.Fn6344
func Fn6344(*base.Module, int64, int64, int32)
//go:linkname Fn6383 github.com/goccy/linuxwasm2go/p51.Fn6383
func Fn6383(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p47.Fn6879
func Fn6879(*base.Module, int64) int32
//go:linkname Fn6883 github.com/goccy/linuxwasm2go/p59.Fn6883
func Fn6883(*base.Module, int64, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6904 github.com/goccy/linuxwasm2go/p87.Fn6904
func Fn6904(*base.Module, int64, int64)
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p83.Fn6986
func Fn6986(*base.Module, int64, int64) int64
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p103.Fn7019
func Fn7019(*base.Module, int64, int32) int64
//go:linkname Fn7042 github.com/goccy/linuxwasm2go/p23.Fn7042
func Fn7042(*base.Module, int64, int32) int32
//go:linkname Fn7109 github.com/goccy/linuxwasm2go/p64.Fn7109
func Fn7109(*base.Module, int64, int64, int32)
//go:linkname Fn7235 github.com/goccy/linuxwasm2go/p101.Fn7235
func Fn7235(*base.Module, int64, int64) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7524 github.com/goccy/linuxwasm2go/p87.Fn7524
func Fn7524(*base.Module, int64, int64) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7558 github.com/goccy/linuxwasm2go/p112.Fn7558
func Fn7558(*base.Module, int64) int32
//go:linkname Fn7567 github.com/goccy/linuxwasm2go/p112.Fn7567
func Fn7567(*base.Module, int64) int32
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7757 github.com/goccy/linuxwasm2go/p114.Fn7757
func Fn7757(*base.Module, int64) int32
//go:linkname Fn7807 github.com/goccy/linuxwasm2go/p108.Fn7807
func Fn7807(*base.Module, int32) int64
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p85.Fn8016
func Fn8016(*base.Module, int64)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p99.Fn8285
func Fn8285(*base.Module, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8371 github.com/goccy/linuxwasm2go/p40.Fn8371
func Fn8371(*base.Module, int64, int64, int64)
//go:linkname Fn8372 github.com/goccy/linuxwasm2go/p81.Fn8372
func Fn8372(*base.Module, int64, int64)
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p34.Fn8375
func Fn8375(*base.Module, int64, int64, int64)
//go:linkname Fn8376 github.com/goccy/linuxwasm2go/p57.Fn8376
func Fn8376(*base.Module, int64, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8482 github.com/goccy/linuxwasm2go/p84.Fn8482
func Fn8482(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn8555 github.com/goccy/linuxwasm2go/p113.Fn8555
func Fn8555(*base.Module, int64)
//go:linkname Fn8571 github.com/goccy/linuxwasm2go/p78.Fn8571
func Fn8571(*base.Module, int64) int32
//go:linkname Fn8572 github.com/goccy/linuxwasm2go/p113.Fn8572
func Fn8572(*base.Module, int64)
//go:linkname Fn8578 github.com/goccy/linuxwasm2go/p71.Fn8578
func Fn8578(*base.Module, int64) int64
//go:linkname Fn8836 github.com/goccy/linuxwasm2go/p102.Fn8836
func Fn8836(*base.Module, int64, int32)
//go:linkname Fn8879 github.com/goccy/linuxwasm2go/p42.Fn8879
func Fn8879(*base.Module, int64, int32)
//go:linkname Fn8914 github.com/goccy/linuxwasm2go/p75.Fn8914
func Fn8914(*base.Module)
//go:linkname Fn8923 github.com/goccy/linuxwasm2go/p112.Fn8923
func Fn8923(*base.Module, int32) int32
//go:linkname Fn8959 github.com/goccy/linuxwasm2go/p90.Fn8959
func Fn8959(*base.Module, int64) int64
//go:linkname Fn8962 github.com/goccy/linuxwasm2go/p103.Fn8962
func Fn8962(*base.Module, int64)
//go:linkname Fn8963 github.com/goccy/linuxwasm2go/p84.Fn8963
func Fn8963(*base.Module, int64, int64) int64
//go:linkname Fn8964 github.com/goccy/linuxwasm2go/p77.Fn8964
func Fn8964(*base.Module, int64, int64) int64
//go:linkname Fn8973 github.com/goccy/linuxwasm2go/p109.Fn8973
func Fn8973(*base.Module, int64) int32
//go:linkname Fn9115 github.com/goccy/linuxwasm2go/p93.Fn9115
func Fn9115(*base.Module, int64)
//go:linkname Fn9130 github.com/goccy/linuxwasm2go/p100.Fn9130
func Fn9130(*base.Module, int64)
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9167 github.com/goccy/linuxwasm2go/p61.Fn9167
func Fn9167(*base.Module, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9179 github.com/goccy/linuxwasm2go/p109.Fn9179
func Fn9179(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9346 github.com/goccy/linuxwasm2go/p113.Fn9346
func Fn9346(*base.Module, int64, int64)
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p71.Fn9353
func Fn9353(*base.Module, int64)
//go:linkname Fn9468 github.com/goccy/linuxwasm2go/p114.Fn9468
func Fn9468(*base.Module, int64) int32
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9515 github.com/goccy/linuxwasm2go/p105.Fn9515
func Fn9515(*base.Module, int64)
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9571 github.com/goccy/linuxwasm2go/p106.Fn9571
func Fn9571(*base.Module, int64, int64, int64) int32
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9649 github.com/goccy/linuxwasm2go/p82.Fn9649
func Fn9649(*base.Module, int64)
//go:linkname Fn9684 github.com/goccy/linuxwasm2go/p109.Fn9684
func Fn9684(*base.Module, int64, int64) int32
//go:linkname Fn9685 github.com/goccy/linuxwasm2go/p45.Fn9685
func Fn9685(*base.Module, int64, int64) int32
//go:linkname Fn9702 github.com/goccy/linuxwasm2go/p53.Fn9702
func Fn9702(*base.Module, int64) int32
//go:linkname Fn9724 github.com/goccy/linuxwasm2go/p31.Fn9724
func Fn9724(*base.Module, int64) int64
//go:linkname Fn9787 github.com/goccy/linuxwasm2go/p113.Fn9787
func Fn9787(*base.Module, int64) int64
//go:linkname Fn9941 github.com/goccy/linuxwasm2go/p101.Fn9941
func Fn9941(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn9943 github.com/goccy/linuxwasm2go/p107.Fn9943
func Fn9943(*base.Module, int64, int64)
//go:linkname Fn9946 github.com/goccy/linuxwasm2go/p93.Fn9946
func Fn9946(*base.Module, int64, int32) int64
//go:linkname Fn9949 github.com/goccy/linuxwasm2go/p106.Fn9949
func Fn9949(*base.Module, int64, int64, int32)
//go:linkname Fn10080 github.com/goccy/linuxwasm2go/p41.Fn10080
func Fn10080(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn10165 github.com/goccy/linuxwasm2go/p33.Fn10165
func Fn10165(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn10174 github.com/goccy/linuxwasm2go/p94.Fn10174
func Fn10174(*base.Module, int64, int32) int64
//go:linkname Fn10210 github.com/goccy/linuxwasm2go/p76.Fn10210
func Fn10210(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn10285 github.com/goccy/linuxwasm2go/p35.Fn10285
func Fn10285(*base.Module, int64) int32
//go:linkname Fn10313 github.com/goccy/linuxwasm2go/p82.Fn10313
func Fn10313(*base.Module, int64)
//go:linkname Fn10333 github.com/goccy/linuxwasm2go/p110.Fn10333
func Fn10333(*base.Module, int32, int32) int64
//go:linkname Fn10334 github.com/goccy/linuxwasm2go/p112.Fn10334
func Fn10334(*base.Module, int64)
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p105.Fn10337
func Fn10337(*base.Module, int64)
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p75.Fn10688
func Fn10688(*base.Module, int64, int64)
//go:linkname Fn11231 github.com/goccy/linuxwasm2go/p82.Fn11231
func Fn11231(*base.Module, int64, int64) int32
//go:linkname Fn11347 github.com/goccy/linuxwasm2go/p27.Fn11347
func Fn11347(*base.Module, int64) int32
//go:linkname Fn11379 github.com/goccy/linuxwasm2go/p114.Fn11379
func Fn11379(*base.Module, int64) int64
//go:linkname Fn11447 github.com/goccy/linuxwasm2go/p98.Fn11447
func Fn11447(*base.Module, int64, int32)
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11466 github.com/goccy/linuxwasm2go/p88.Fn11466
func Fn11466(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn11467 github.com/goccy/linuxwasm2go/p106.Fn11467
func Fn11467(*base.Module, int64, int32, int32) int64
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11502 github.com/goccy/linuxwasm2go/p70.Fn11502
func Fn11502(*base.Module, int64, int64, int32)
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
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11554 github.com/goccy/linuxwasm2go/p53.Fn11554
func Fn11554(*base.Module, int64)
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11568 github.com/goccy/linuxwasm2go/p112.Fn11568
func Fn11568(*base.Module, int64, int32) int64
//go:linkname Fn11704 github.com/goccy/linuxwasm2go/p113.Fn11704
func Fn11704(*base.Module, int64) int32
//go:linkname Fn11709 github.com/goccy/linuxwasm2go/p111.Fn11709
func Fn11709(*base.Module, int64, int32) int64
//go:linkname Fn11740 github.com/goccy/linuxwasm2go/p111.Fn11740
func Fn11740(*base.Module, int64, int64) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn11987 github.com/goccy/linuxwasm2go/p111.Fn11987
func Fn11987(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12039 github.com/goccy/linuxwasm2go/p79.Fn12039
func Fn12039(*base.Module, int64)
//go:linkname Fn12053 github.com/goccy/linuxwasm2go/p49.Fn12053
func Fn12053(*base.Module, int64, int64) int64
//go:linkname Fn12459 github.com/goccy/linuxwasm2go/p89.Fn12459
func Fn12459(*base.Module, int64, int64, int32)
//go:linkname Fn12548 github.com/goccy/linuxwasm2go/p52.Fn12548
func Fn12548(*base.Module, int64)
//go:linkname Fn12550 github.com/goccy/linuxwasm2go/p54.Fn12550
func Fn12550(*base.Module, int64, int32)
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12580 github.com/goccy/linuxwasm2go/p105.Fn12580
func Fn12580(*base.Module, int64, int32) int32
//go:linkname Fn12584 github.com/goccy/linuxwasm2go/p98.Fn12584
func Fn12584(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12884 github.com/goccy/linuxwasm2go/p47.Fn12884
func Fn12884(*base.Module, int64, int64) int32
//go:linkname Fn12942 github.com/goccy/linuxwasm2go/p67.Fn12942
func Fn12942(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12992 github.com/goccy/linuxwasm2go/p59.Fn12992
func Fn12992(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64, int64, int32) int32
//go:linkname Fn13960 github.com/goccy/linuxwasm2go/p84.Fn13960
func Fn13960(*base.Module, int64, int32, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14243 github.com/goccy/linuxwasm2go/p75.Fn14243
func Fn14243(*base.Module, int64, int64, int64) int32
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14445 github.com/goccy/linuxwasm2go/p66.Fn14445
func Fn14445(*base.Module, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn14483 github.com/goccy/linuxwasm2go/p93.Fn14483
func Fn14483(*base.Module, int64, int32)
//go:linkname Fn14486 github.com/goccy/linuxwasm2go/p102.Fn14486
func Fn14486(*base.Module, int64)
//go:linkname Fn14488 github.com/goccy/linuxwasm2go/p111.Fn14488
func Fn14488(*base.Module, int64, int32)
//go:linkname Fn14489 github.com/goccy/linuxwasm2go/p109.Fn14489
func Fn14489(*base.Module, int64)
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p101.Fn14519
func Fn14519(*base.Module, int32, int64, int64)
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p115.Fn14522
func Fn14522(*base.Module, int32, int64)
//go:linkname Fn14682 github.com/goccy/linuxwasm2go/p69.Fn14682
func Fn14682(*base.Module, int64, int64, int32) int32
//go:linkname Fn14802 github.com/goccy/linuxwasm2go/p110.Fn14802
func Fn14802(*base.Module, int64)
//go:linkname Fn14981 github.com/goccy/linuxwasm2go/p72.Fn14981
func Fn14981(*base.Module, int64) int32
//go:linkname Fn14998 github.com/goccy/linuxwasm2go/p97.Fn14998
func Fn14998(*base.Module, int64)
//go:linkname Fn15008 github.com/goccy/linuxwasm2go/p91.Fn15008
func Fn15008(*base.Module, int64, int32)
//go:linkname Fn15011 github.com/goccy/linuxwasm2go/p33.Fn15011
func Fn15011(*base.Module, int64, int64, int32, int32, int64, int32, int32, int64, int32, int64, int32, int64)
//go:linkname Fn15201 github.com/goccy/linuxwasm2go/p115.Fn15201
func Fn15201(*base.Module, int64) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15366 github.com/goccy/linuxwasm2go/p111.Fn15366
func Fn15366(*base.Module, int64, int32, int32) int64
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15520 github.com/goccy/linuxwasm2go/p59.Fn15520
func Fn15520(*base.Module, int64, int64, int64) int32
//go:linkname Fn15550 github.com/goccy/linuxwasm2go/p93.Fn15550
func Fn15550(*base.Module, int64)
//go:linkname Fn15551 github.com/goccy/linuxwasm2go/p78.Fn15551
func Fn15551(*base.Module, int64)
//go:linkname Fn15552 github.com/goccy/linuxwasm2go/p98.Fn15552
func Fn15552(*base.Module, int64, int32)
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15799 github.com/goccy/linuxwasm2go/p70.Fn15799
func Fn15799(*base.Module, int64, int64)
//go:linkname Fn15800 github.com/goccy/linuxwasm2go/p29.Fn15800
func Fn15800(*base.Module, int64, int64) int32
//go:linkname Fn15807 github.com/goccy/linuxwasm2go/p24.Fn15807
func Fn15807(*base.Module, int64)
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
//go:linkname Fn15825 github.com/goccy/linuxwasm2go/p71.Fn15825
func Fn15825(*base.Module, int64, int64)
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15843 github.com/goccy/linuxwasm2go/p107.Fn15843
func Fn15843(*base.Module, int64, int64, int64)
//go:linkname Fn15844 github.com/goccy/linuxwasm2go/p109.Fn15844
func Fn15844(*base.Module, int64, int64)
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15931 github.com/goccy/linuxwasm2go/p108.Fn15931
func Fn15931(*base.Module, int64, int64, int64) int64
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p106.Fn15932
func Fn15932(*base.Module, int64, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p93.Fn15933
func Fn15933(*base.Module, int64)
//go:linkname Fn15935 github.com/goccy/linuxwasm2go/p109.Fn15935
func Fn15935(*base.Module, int64, int64, int64, int64, int64)
