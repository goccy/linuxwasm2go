//go:build !(linux || darwin) || !arm64 && !amd64

package p15

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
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
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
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
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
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
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p110.Fn1366
func Fn1366(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1499 github.com/goccy/linuxwasm2go/p93.Fn1499
func Fn1499(*base.Module, int64)
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p78.Fn1596
func Fn1596(*base.Module)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p105.Fn1597
func Fn1597(*base.Module, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1705 github.com/goccy/linuxwasm2go/p115.Fn1705
func Fn1705(*base.Module, int64) int64
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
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
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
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
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4297 github.com/goccy/linuxwasm2go/p115.Fn4297
func Fn4297(*base.Module, int64) int64
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5422 github.com/goccy/linuxwasm2go/p111.Fn5422
func Fn5422(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5470 github.com/goccy/linuxwasm2go/p101.Fn5470
func Fn5470(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5471 github.com/goccy/linuxwasm2go/p108.Fn5471
func Fn5471(*base.Module, int64, int64) int32
//go:linkname Fn5475 github.com/goccy/linuxwasm2go/p114.Fn5475
func Fn5475(*base.Module, int64, int64)
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn5494 github.com/goccy/linuxwasm2go/p94.Fn5494
func Fn5494(*base.Module, int64, int64, int64) int32
//go:linkname Fn5495 github.com/goccy/linuxwasm2go/p114.Fn5495
func Fn5495(*base.Module, int64, int64)
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5502 github.com/goccy/linuxwasm2go/p103.Fn5502
func Fn5502(*base.Module, int64, int64)
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn8305 github.com/goccy/linuxwasm2go/p82.Fn8305
func Fn8305(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p103.Fn8366
func Fn8366(*base.Module, int64, int64, int64)
//go:linkname Fn8406 github.com/goccy/linuxwasm2go/p21.Fn8406
func Fn8406(*base.Module, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8923 github.com/goccy/linuxwasm2go/p112.Fn8923
func Fn8923(*base.Module, int32) int32
//go:linkname Fn9016 github.com/goccy/linuxwasm2go/p114.Fn9016
func Fn9016(*base.Module, int64, int64)
//go:linkname Fn9559 github.com/goccy/linuxwasm2go/p84.Fn9559
func Fn9559(*base.Module, int64, int64)
//go:linkname Fn9561 github.com/goccy/linuxwasm2go/p94.Fn9561
func Fn9561(*base.Module, int64)
//go:linkname Fn9563 github.com/goccy/linuxwasm2go/p99.Fn9563
func Fn9563(*base.Module, int64, int64) int32
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9569 github.com/goccy/linuxwasm2go/p99.Fn9569
func Fn9569(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9574 github.com/goccy/linuxwasm2go/p101.Fn9574
func Fn9574(*base.Module, int64, int64)
//go:linkname Fn9592 github.com/goccy/linuxwasm2go/p75.Fn9592
func Fn9592(*base.Module, int64, int64) int64
//go:linkname Fn9596 github.com/goccy/linuxwasm2go/p109.Fn9596
func Fn9596(*base.Module, int64)
//go:linkname Fn9599 github.com/goccy/linuxwasm2go/p98.Fn9599
func Fn9599(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9613 github.com/goccy/linuxwasm2go/p112.Fn9613
func Fn9613(*base.Module, int64, int64)
//go:linkname Fn9615 github.com/goccy/linuxwasm2go/p114.Fn9615
func Fn9615(*base.Module, int64, int64) int32
//go:linkname Fn9617 github.com/goccy/linuxwasm2go/p73.Fn9617
func Fn9617(*base.Module, int64, int64) int32
//go:linkname Fn9646 github.com/goccy/linuxwasm2go/p97.Fn9646
func Fn9646(*base.Module, int64, int64, int64) int32
//go:linkname Fn9648 github.com/goccy/linuxwasm2go/p30.Fn9648
func Fn9648(*base.Module, int64)
//go:linkname Fn9655 github.com/goccy/linuxwasm2go/p104.Fn9655
func Fn9655(*base.Module, int64, int32)
//go:linkname Fn9704 github.com/goccy/linuxwasm2go/p107.Fn9704
func Fn9704(*base.Module, int64) int64
//go:linkname Fn9785 github.com/goccy/linuxwasm2go/p113.Fn9785
func Fn9785(*base.Module, int64) int64
//go:linkname Fn9786 github.com/goccy/linuxwasm2go/p110.Fn9786
func Fn9786(*base.Module, int64) int64
//go:linkname Fn9789 github.com/goccy/linuxwasm2go/p110.Fn9789
func Fn9789(*base.Module, int64, int64) int64
//go:linkname Fn10282 github.com/goccy/linuxwasm2go/p96.Fn10282
func Fn10282(*base.Module, int64)
//go:linkname Fn10340 github.com/goccy/linuxwasm2go/p85.Fn10340
func Fn10340(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10346 github.com/goccy/linuxwasm2go/p92.Fn10346
func Fn10346(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10370 github.com/goccy/linuxwasm2go/p100.Fn10370
func Fn10370(*base.Module, int64, int64) int32
//go:linkname Fn10371 github.com/goccy/linuxwasm2go/p105.Fn10371
func Fn10371(*base.Module, int64, int64, int64) int32
//go:linkname Fn10793 github.com/goccy/linuxwasm2go/p77.Fn10793
func Fn10793(*base.Module, int64, int32) int32
//go:linkname Fn11196 github.com/goccy/linuxwasm2go/p50.Fn11196
func Fn11196(*base.Module, int64, int64) int32
//go:linkname Fn11200 github.com/goccy/linuxwasm2go/p57.Fn11200
func Fn11200(*base.Module, int64, int64)
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p102.Fn11202
func Fn11202(*base.Module, int64, int64, int32) int32
//go:linkname Fn11208 github.com/goccy/linuxwasm2go/p68.Fn11208
func Fn11208(*base.Module, int64) int32
//go:linkname Fn11221 github.com/goccy/linuxwasm2go/p34.Fn11221
func Fn11221(*base.Module, int64, int64) int32
//go:linkname Fn11222 github.com/goccy/linuxwasm2go/p79.Fn11222
func Fn11222(*base.Module, int64, int64) int64
//go:linkname Fn11223 github.com/goccy/linuxwasm2go/p79.Fn11223
func Fn11223(*base.Module, int64, int64) int32
//go:linkname Fn11226 github.com/goccy/linuxwasm2go/p59.Fn11226
func Fn11226(*base.Module, int64, int64) int32
//go:linkname Fn11227 github.com/goccy/linuxwasm2go/p81.Fn11227
func Fn11227(*base.Module, int64, int64) int32
//go:linkname Fn11228 github.com/goccy/linuxwasm2go/p58.Fn11228
func Fn11228(*base.Module, int64, int64) int32
//go:linkname Fn11230 github.com/goccy/linuxwasm2go/p101.Fn11230
func Fn11230(*base.Module, int64, int64, int32) int32
//go:linkname Fn11270 github.com/goccy/linuxwasm2go/p55.Fn11270
func Fn11270(*base.Module, int64, int32) int32
//go:linkname Fn11289 github.com/goccy/linuxwasm2go/p70.Fn11289
func Fn11289(*base.Module, int64, int32, int64) int32
//go:linkname Fn11290 github.com/goccy/linuxwasm2go/p93.Fn11290
func Fn11290(*base.Module, int64, int64) int32
//go:linkname Fn11291 github.com/goccy/linuxwasm2go/p44.Fn11291
func Fn11291(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn11307 github.com/goccy/linuxwasm2go/p108.Fn11307
func Fn11307(*base.Module, int64)
//go:linkname Fn11309 github.com/goccy/linuxwasm2go/p109.Fn11309
func Fn11309(*base.Module, int64, int32)
//go:linkname Fn11388 github.com/goccy/linuxwasm2go/p111.Fn11388
func Fn11388(*base.Module, int64, int32, int32)
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11491 github.com/goccy/linuxwasm2go/p114.Fn11491
func Fn11491(*base.Module, int64, int32)
//go:linkname Fn11499 github.com/goccy/linuxwasm2go/p112.Fn11499
func Fn11499(*base.Module, int64, int64, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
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
//go:linkname Fn11564 github.com/goccy/linuxwasm2go/p79.Fn11564
func Fn11564(*base.Module, int64, int32) int64
//go:linkname Fn11652 github.com/goccy/linuxwasm2go/p106.Fn11652
func Fn11652(*base.Module, int64, int32, int32, int32, int64, int32)
//go:linkname Fn11704 github.com/goccy/linuxwasm2go/p113.Fn11704
func Fn11704(*base.Module, int64) int32
//go:linkname Fn11827 github.com/goccy/linuxwasm2go/p114.Fn11827
func Fn11827(*base.Module, int64, int64) int32
//go:linkname Fn11828 github.com/goccy/linuxwasm2go/p113.Fn11828
func Fn11828(*base.Module, int64, int64) int32
//go:linkname Fn11829 github.com/goccy/linuxwasm2go/p97.Fn11829
func Fn11829(*base.Module, int64, int64, int32) int32
//go:linkname Fn11842 github.com/goccy/linuxwasm2go/p42.Fn11842
func Fn11842(*base.Module, int64, int64) int64
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12896 github.com/goccy/linuxwasm2go/p81.Fn12896
func Fn12896(*base.Module, int64, int64) int32
//go:linkname Fn12903 github.com/goccy/linuxwasm2go/p98.Fn12903
func Fn12903(*base.Module, int64, int64)
//go:linkname Fn12913 github.com/goccy/linuxwasm2go/p86.Fn12913
func Fn12913(*base.Module, int64, int64)
//go:linkname Fn12918 github.com/goccy/linuxwasm2go/p90.Fn12918
func Fn12918(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12928 github.com/goccy/linuxwasm2go/p73.Fn12928
func Fn12928(*base.Module, int64)
//go:linkname Fn12960 github.com/goccy/linuxwasm2go/p98.Fn12960
func Fn12960(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p74.Fn12963
func Fn12963(*base.Module, int64, int64)
//go:linkname Fn13592 github.com/goccy/linuxwasm2go/p79.Fn13592
func Fn13592(*base.Module, int64, int32)
//go:linkname Fn13610 github.com/goccy/linuxwasm2go/p65.Fn13610
func Fn13610(*base.Module, int64)
//go:linkname Fn13621 github.com/goccy/linuxwasm2go/p97.Fn13621
func Fn13621(*base.Module, int64)
//go:linkname Fn13636 github.com/goccy/linuxwasm2go/p54.Fn13636
func Fn13636(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn13637 github.com/goccy/linuxwasm2go/p78.Fn13637
func Fn13637(*base.Module, int64)
//go:linkname Fn13639 github.com/goccy/linuxwasm2go/p58.Fn13639
func Fn13639(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn13651 github.com/goccy/linuxwasm2go/p93.Fn13651
func Fn13651(*base.Module, int64)
//go:linkname Fn13653 github.com/goccy/linuxwasm2go/p16.Fn13653
func Fn13653(*base.Module, int64, int64, int32) int32
//go:linkname Fn13657 github.com/goccy/linuxwasm2go/p64.Fn13657
func Fn13657(*base.Module, int64, int32)
//go:linkname Fn13658 github.com/goccy/linuxwasm2go/p36.Fn13658
func Fn13658(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13659 github.com/goccy/linuxwasm2go/p76.Fn13659
func Fn13659(*base.Module, int64, int64, int64)
//go:linkname Fn13660 github.com/goccy/linuxwasm2go/p21.Fn13660
func Fn13660(*base.Module, int64, int64)
//go:linkname Fn13675 github.com/goccy/linuxwasm2go/p58.Fn13675
func Fn13675(*base.Module, int64)
//go:linkname Fn13676 github.com/goccy/linuxwasm2go/p89.Fn13676
func Fn13676(*base.Module, int64, int64)
//go:linkname Fn13679 github.com/goccy/linuxwasm2go/p75.Fn13679
func Fn13679(*base.Module, int64) int32
//go:linkname Fn13694 github.com/goccy/linuxwasm2go/p90.Fn13694
func Fn13694(*base.Module, int64, int32, int32)
//go:linkname Fn13695 github.com/goccy/linuxwasm2go/p53.Fn13695
func Fn13695(*base.Module, int64)
//go:linkname Fn13696 github.com/goccy/linuxwasm2go/p88.Fn13696
func Fn13696(*base.Module, int64) int32
//go:linkname Fn13697 github.com/goccy/linuxwasm2go/p18.Fn13697
func Fn13697(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn13716 github.com/goccy/linuxwasm2go/p25.Fn13716
func Fn13716(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13718 github.com/goccy/linuxwasm2go/p105.Fn13718
func Fn13718(*base.Module, int64, int32, int32)
//go:linkname Fn13721 github.com/goccy/linuxwasm2go/p72.Fn13721
func Fn13721(*base.Module, int64)
//go:linkname Fn13777 github.com/goccy/linuxwasm2go/p47.Fn13777
func Fn13777(*base.Module, int64, int32, int32)
//go:linkname Fn13778 github.com/goccy/linuxwasm2go/p28.Fn13778
func Fn13778(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn13779 github.com/goccy/linuxwasm2go/p113.Fn13779
func Fn13779(*base.Module, int64, int32)
//go:linkname Fn13791 github.com/goccy/linuxwasm2go/p70.Fn13791
func Fn13791(*base.Module, int64)
//go:linkname Fn13792 github.com/goccy/linuxwasm2go/p16.Fn13792
func Fn13792(*base.Module, int64, int64, int32) int64
//go:linkname Fn13800 github.com/goccy/linuxwasm2go/p99.Fn13800
func Fn13800(*base.Module, int64, int64, int32)
//go:linkname Fn13805 github.com/goccy/linuxwasm2go/p71.Fn13805
func Fn13805(*base.Module, int64, int64)
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15722 github.com/goccy/linuxwasm2go/p109.Fn15722
func Fn15722(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn15726 github.com/goccy/linuxwasm2go/p101.Fn15726
func Fn15726(*base.Module, int64, int64, int64) int32
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p106.Fn15736
func Fn15736(*base.Module, int64, int64)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p110.Fn15740
func Fn15740(*base.Module, int64)
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15744 github.com/goccy/linuxwasm2go/p113.Fn15744
func Fn15744(*base.Module, int64, int64, int64)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15749 github.com/goccy/linuxwasm2go/p46.Fn15749
func Fn15749(*base.Module, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15754 github.com/goccy/linuxwasm2go/p87.Fn15754
func Fn15754(*base.Module, int64)
//go:linkname Fn15755 github.com/goccy/linuxwasm2go/p114.Fn15755
func Fn15755(*base.Module, int64)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
