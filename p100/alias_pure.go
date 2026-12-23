//go:build !(linux || darwin) || !arm64 && !amd64

package p100

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn158 github.com/goccy/linuxwasm2go/p113.Fn158
func Fn158(*base.Module) int64
//go:linkname Fn159 github.com/goccy/linuxwasm2go/p52.Fn159
func Fn159(*base.Module, int64)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn212 github.com/goccy/linuxwasm2go/p114.Fn212
func Fn212(*base.Module, int32)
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
//go:linkname Fn249 github.com/goccy/linuxwasm2go/p103.Fn249
func Fn249(*base.Module)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn323 github.com/goccy/linuxwasm2go/p110.Fn323
func Fn323(*base.Module, int32, int32)
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p66.Fn333
func Fn333(*base.Module, int32) int32
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn353 github.com/goccy/linuxwasm2go/p21.Fn353
func Fn353(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn396 github.com/goccy/linuxwasm2go/p82.Fn396
func Fn396(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn439 github.com/goccy/linuxwasm2go/p92.Fn439
func Fn439(*base.Module, int64)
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
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p51.Fn584
func Fn584(*base.Module, int64)
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p114.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn804 github.com/goccy/linuxwasm2go/p115.Fn804
func Fn804(*base.Module, int64, int64) int32
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p92.Fn805
func Fn805(*base.Module, int64, int64, int32) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn897 github.com/goccy/linuxwasm2go/p112.Fn897
func Fn897(*base.Module, int64)
//go:linkname Fn908 github.com/goccy/linuxwasm2go/p112.Fn908
func Fn908(*base.Module)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn922 github.com/goccy/linuxwasm2go/p108.Fn922
func Fn922(*base.Module, int64, int64) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn946 github.com/goccy/linuxwasm2go/p111.Fn946
func Fn946(*base.Module, int64) int64
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1002 github.com/goccy/linuxwasm2go/p31.Fn1002
func Fn1002(*base.Module, int64, int64, int32) int32
//go:linkname Fn1003 github.com/goccy/linuxwasm2go/p69.Fn1003
func Fn1003(*base.Module, int64)
//go:linkname Fn1006 github.com/goccy/linuxwasm2go/p80.Fn1006
func Fn1006(*base.Module, int64) int32
//go:linkname Fn1007 github.com/goccy/linuxwasm2go/p91.Fn1007
func Fn1007(*base.Module, int64, int64) int32
//go:linkname Fn1038 github.com/goccy/linuxwasm2go/p68.Fn1038
func Fn1038(*base.Module, int64)
//go:linkname Fn1045 github.com/goccy/linuxwasm2go/p66.Fn1045
func Fn1045(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p111.Fn1215
func Fn1215(*base.Module, int64)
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
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1235 github.com/goccy/linuxwasm2go/p111.Fn1235
func Fn1235(*base.Module, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1269 github.com/goccy/linuxwasm2go/p112.Fn1269
func Fn1269(*base.Module, int32) int64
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
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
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
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p114.Fn1356
func Fn1356(*base.Module, int64, int32, int32) int32
//go:linkname Fn1362 github.com/goccy/linuxwasm2go/p111.Fn1362
func Fn1362(*base.Module, int64)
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
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p114.Fn1371
func Fn1371(*base.Module, int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p114.Fn1374
func Fn1374(*base.Module, int64, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1378 github.com/goccy/linuxwasm2go/p114.Fn1378
func Fn1378(*base.Module, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1510 github.com/goccy/linuxwasm2go/p33.Fn1510
func Fn1510(*base.Module, int32, int64, int64) int32
//go:linkname Fn1564 github.com/goccy/linuxwasm2go/p66.Fn1564
func Fn1564(*base.Module, int64, int32) int32
//go:linkname Fn1569 github.com/goccy/linuxwasm2go/p56.Fn1569
func Fn1569(*base.Module, int64)
//go:linkname Fn1570 github.com/goccy/linuxwasm2go/p111.Fn1570
func Fn1570(*base.Module, int64) int32
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p111.Fn1571
func Fn1571(*base.Module, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1684 github.com/goccy/linuxwasm2go/p81.Fn1684
func Fn1684(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1689 github.com/goccy/linuxwasm2go/p101.Fn1689
func Fn1689(*base.Module, int64, int64)
//go:linkname Fn1690 github.com/goccy/linuxwasm2go/p86.Fn1690
func Fn1690(*base.Module, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1708 github.com/goccy/linuxwasm2go/p111.Fn1708
func Fn1708(*base.Module, int64, int64) int32
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1744 github.com/goccy/linuxwasm2go/p105.Fn1744
func Fn1744(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1758 github.com/goccy/linuxwasm2go/p113.Fn1758
func Fn1758(*base.Module, int64, int32)
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2017 github.com/goccy/linuxwasm2go/p108.Fn2017
func Fn2017(*base.Module, int32, int64, int64) int64
//go:linkname Fn2030 github.com/goccy/linuxwasm2go/p113.Fn2030
func Fn2030(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn2067 github.com/goccy/linuxwasm2go/p76.Fn2067
func Fn2067(*base.Module, int64, int32, int32, int64, int64, int64) int32
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2118 github.com/goccy/linuxwasm2go/p107.Fn2118
func Fn2118(*base.Module, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2484 github.com/goccy/linuxwasm2go/p39.Fn2484
func Fn2484(*base.Module, int64)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p105.Fn2605
func Fn2605(*base.Module, int32)
//go:linkname Fn2610 github.com/goccy/linuxwasm2go/p114.Fn2610
func Fn2610(*base.Module)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2632 github.com/goccy/linuxwasm2go/p85.Fn2632
func Fn2632(*base.Module, int64, int64, int64)
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2776 github.com/goccy/linuxwasm2go/p101.Fn2776
func Fn2776(*base.Module, int64, int32, int64)
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2918 github.com/goccy/linuxwasm2go/p96.Fn2918
func Fn2918(*base.Module, int64, int64, int64) int32
//go:linkname Fn2920 github.com/goccy/linuxwasm2go/p98.Fn2920
func Fn2920(*base.Module, int64, int64, int64) int32
//go:linkname Fn2939 github.com/goccy/linuxwasm2go/p51.Fn2939
func Fn2939(*base.Module, int64, int64)
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p37.Fn2948
func Fn2948(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn2954 github.com/goccy/linuxwasm2go/p49.Fn2954
func Fn2954(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p52.Fn2969
func Fn2969(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2982 github.com/goccy/linuxwasm2go/p82.Fn2982
func Fn2982(*base.Module, int64, int64, int64) int32
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p110.Fn2989
func Fn2989(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p113.Fn3007
func Fn3007(*base.Module)
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3019 github.com/goccy/linuxwasm2go/p84.Fn3019
func Fn3019(*base.Module, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p112.Fn3029
func Fn3029(*base.Module, int64, int64, int64) int64
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p65.Fn3087
func Fn3087(*base.Module, int64, int64, int32)
//go:linkname Fn3088 github.com/goccy/linuxwasm2go/p97.Fn3088
func Fn3088(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3090 github.com/goccy/linuxwasm2go/p95.Fn3090
func Fn3090(*base.Module, int64) int32
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3168 github.com/goccy/linuxwasm2go/p35.Fn3168
func Fn3168(*base.Module, int64)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3211 github.com/goccy/linuxwasm2go/p89.Fn3211
func Fn3211(*base.Module, int64, int32, int32) int64
//go:linkname Fn3212 github.com/goccy/linuxwasm2go/p111.Fn3212
func Fn3212(*base.Module, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p41.Fn3247
func Fn3247(*base.Module, int64, int64, int64, int64, int32)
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
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p94.Fn3275
func Fn3275(*base.Module, int64) int64
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3320 github.com/goccy/linuxwasm2go/p76.Fn3320
func Fn3320(*base.Module, int64) int32
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3488 github.com/goccy/linuxwasm2go/p96.Fn3488
func Fn3488(*base.Module, int64) int64
//go:linkname Fn3496 github.com/goccy/linuxwasm2go/p102.Fn3496
func Fn3496(*base.Module, int64, int64) int64
//go:linkname Fn3497 github.com/goccy/linuxwasm2go/p104.Fn3497
func Fn3497(*base.Module, int64, int32, int32, int64)
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p91.Fn3514
func Fn3514(*base.Module, int64, int32)
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p80.Fn3517
func Fn3517(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3542 github.com/goccy/linuxwasm2go/p83.Fn3542
func Fn3542(*base.Module, int64, int64)
//go:linkname Fn3543 github.com/goccy/linuxwasm2go/p102.Fn3543
func Fn3543(*base.Module, int64)
//go:linkname Fn3664 github.com/goccy/linuxwasm2go/p75.Fn3664
func Fn3664(*base.Module, int64, int32, int32) int32
//go:linkname Fn3668 github.com/goccy/linuxwasm2go/p50.Fn3668
func Fn3668(*base.Module, int64, int64) int32
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p105.Fn3751
func Fn3751(*base.Module, int64)
//go:linkname Fn3770 github.com/goccy/linuxwasm2go/p47.Fn3770
func Fn3770(*base.Module, int64, int32, int64) int32
//go:linkname Fn3777 github.com/goccy/linuxwasm2go/p108.Fn3777
func Fn3777(*base.Module, int64, int64) int32
//go:linkname Fn3797 github.com/goccy/linuxwasm2go/p61.Fn3797
func Fn3797(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn3812 github.com/goccy/linuxwasm2go/p78.Fn3812
func Fn3812(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p109.Fn3823
func Fn3823(*base.Module, int64, int64)
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p80.Fn3897
func Fn3897(*base.Module, int64, int32, int64) int32
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p56.Fn3898
func Fn3898(*base.Module, int64, int32) int64
//go:linkname Fn3900 github.com/goccy/linuxwasm2go/p51.Fn3900
func Fn3900(*base.Module, int64, int64) int32
//go:linkname Fn3906 github.com/goccy/linuxwasm2go/p93.Fn3906
func Fn3906(*base.Module, int64) int32
//go:linkname Fn3907 github.com/goccy/linuxwasm2go/p101.Fn3907
func Fn3907(*base.Module, int64)
//go:linkname Fn3914 github.com/goccy/linuxwasm2go/p112.Fn3914
func Fn3914(*base.Module, int64, int32, int64) int32
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p105.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p73.Fn4037
func Fn4037(*base.Module, int64, int64, int64)
//go:linkname Fn4040 github.com/goccy/linuxwasm2go/p98.Fn4040
func Fn4040(*base.Module, int64, int32)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p91.Fn4064
func Fn4064(*base.Module, int64, int64) int64
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p112.Fn4087
func Fn4087(*base.Module, int64)
//go:linkname Fn4088 github.com/goccy/linuxwasm2go/p113.Fn4088
func Fn4088(*base.Module, int64)
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4120 github.com/goccy/linuxwasm2go/p99.Fn4120
func Fn4120(*base.Module, int64, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4174 github.com/goccy/linuxwasm2go/p65.Fn4174
func Fn4174(*base.Module, int64, int32) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4194 github.com/goccy/linuxwasm2go/p72.Fn4194
func Fn4194(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4212 github.com/goccy/linuxwasm2go/p99.Fn4212
func Fn4212(*base.Module, int64) int32
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4239 github.com/goccy/linuxwasm2go/p90.Fn4239
func Fn4239(*base.Module, int64)
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p111.Fn4424
func Fn4424(*base.Module, int64, int32) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4462 github.com/goccy/linuxwasm2go/p113.Fn4462
func Fn4462(*base.Module, int64, int32) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4562 github.com/goccy/linuxwasm2go/p85.Fn4562
func Fn4562(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4589 github.com/goccy/linuxwasm2go/p112.Fn4589
func Fn4589(*base.Module, int64, int64, int32) int32
//go:linkname Fn4590 github.com/goccy/linuxwasm2go/p112.Fn4590
func Fn4590(*base.Module, int64, int64, int32) int32
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4660 github.com/goccy/linuxwasm2go/p63.Fn4660
func Fn4660(*base.Module, int64) int32
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4664 github.com/goccy/linuxwasm2go/p114.Fn4664
func Fn4664(*base.Module, int64, int64, int32) int64
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4688 github.com/goccy/linuxwasm2go/p86.Fn4688
func Fn4688(*base.Module, int64, int64, int64)
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn4748 github.com/goccy/linuxwasm2go/p63.Fn4748
func Fn4748(*base.Module, int64)
//go:linkname Fn4914 github.com/goccy/linuxwasm2go/p84.Fn4914
func Fn4914(*base.Module, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p98.Fn4921
func Fn4921(*base.Module, int64)
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5258 github.com/goccy/linuxwasm2go/p80.Fn5258
func Fn5258(*base.Module, int64, int64)
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5412 github.com/goccy/linuxwasm2go/p111.Fn5412
func Fn5412(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p112.Fn5418
func Fn5418(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5422 github.com/goccy/linuxwasm2go/p111.Fn5422
func Fn5422(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5433 github.com/goccy/linuxwasm2go/p112.Fn5433
func Fn5433(*base.Module, int64)
//go:linkname Fn5441 github.com/goccy/linuxwasm2go/p114.Fn5441
func Fn5441(*base.Module, int64)
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5473 github.com/goccy/linuxwasm2go/p113.Fn5473
func Fn5473(*base.Module, int64, int64) int64
//go:linkname Fn5474 github.com/goccy/linuxwasm2go/p114.Fn5474
func Fn5474(*base.Module, int64)
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5503 github.com/goccy/linuxwasm2go/p109.Fn5503
func Fn5503(*base.Module, int64, int64) int32
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn5542 github.com/goccy/linuxwasm2go/p108.Fn5542
func Fn5542(*base.Module, int64)
//go:linkname Fn5546 github.com/goccy/linuxwasm2go/p92.Fn5546
func Fn5546(*base.Module, int64, int64) int32
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p105.Fn5552
func Fn5552(*base.Module, int64)
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p94.Fn5594
func Fn5594(*base.Module, int64, int64, int32) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5704 github.com/goccy/linuxwasm2go/p3.Fn5704
func Fn5704(*base.Module, int64, int64, int64, int32, int64, int32, int64, int32, int32, int32, int32) int64
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5836 github.com/goccy/linuxwasm2go/p55.Fn5836
func Fn5836(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn5945 github.com/goccy/linuxwasm2go/p113.Fn5945
func Fn5945(*base.Module, int64, int64) int64
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6062 github.com/goccy/linuxwasm2go/p92.Fn6062
func Fn6062(*base.Module, int64, int32, int64)
//go:linkname Fn6077 github.com/goccy/linuxwasm2go/p54.Fn6077
func Fn6077(*base.Module, int64, int64) int32
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6133 github.com/goccy/linuxwasm2go/p106.Fn6133
func Fn6133(*base.Module, int64) int32
//go:linkname Fn6257 github.com/goccy/linuxwasm2go/p67.Fn6257
func Fn6257(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6272 github.com/goccy/linuxwasm2go/p96.Fn6272
func Fn6272(*base.Module, int64, int64, int32) int32
//go:linkname Fn6304 github.com/goccy/linuxwasm2go/p71.Fn6304
func Fn6304(*base.Module, int64, int64)
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6344 github.com/goccy/linuxwasm2go/p99.Fn6344
func Fn6344(*base.Module, int64, int64, int32)
//go:linkname Fn6665 github.com/goccy/linuxwasm2go/p90.Fn6665
func Fn6665(*base.Module, int64, int64)
//go:linkname Fn6678 github.com/goccy/linuxwasm2go/p109.Fn6678
func Fn6678(*base.Module, int64)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn7157 github.com/goccy/linuxwasm2go/p54.Fn7157
func Fn7157(*base.Module, int64) int64
//go:linkname Fn7320 github.com/goccy/linuxwasm2go/p63.Fn7320
func Fn7320(*base.Module, int64, int64) int32
//go:linkname Fn7416 github.com/goccy/linuxwasm2go/p106.Fn7416
func Fn7416(*base.Module, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7561 github.com/goccy/linuxwasm2go/p111.Fn7561
func Fn7561(*base.Module, int64)
//go:linkname Fn7570 github.com/goccy/linuxwasm2go/p113.Fn7570
func Fn7570(*base.Module, int64, int64)
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p77.Fn7678
func Fn7678(*base.Module, int64, int32, int32) int64
//go:linkname Fn7683 github.com/goccy/linuxwasm2go/p101.Fn7683
func Fn7683(*base.Module, int64, int64, int32) int64
//go:linkname Fn7823 github.com/goccy/linuxwasm2go/p81.Fn7823
func Fn7823(*base.Module, int64)
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p91.Fn8004
func Fn8004(*base.Module, int64) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p75.Fn8005
func Fn8005(*base.Module, int64, int64)
//go:linkname Fn8070 github.com/goccy/linuxwasm2go/p111.Fn8070
func Fn8070(*base.Module, int64)
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8265 github.com/goccy/linuxwasm2go/p80.Fn8265
func Fn8265(*base.Module, int32, int64, int64, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8283 github.com/goccy/linuxwasm2go/p71.Fn8283
func Fn8283(*base.Module, int64, int64)
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p110.Fn8314
func Fn8314(*base.Module, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8327 github.com/goccy/linuxwasm2go/p64.Fn8327
func Fn8327(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8330 github.com/goccy/linuxwasm2go/p67.Fn8330
func Fn8330(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8362 github.com/goccy/linuxwasm2go/p81.Fn8362
func Fn8362(*base.Module, int64, int64, int64) int64
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p103.Fn8366
func Fn8366(*base.Module, int64, int64, int64)
//go:linkname Fn8398 github.com/goccy/linuxwasm2go/p77.Fn8398
func Fn8398(*base.Module, int64, int64, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8473 github.com/goccy/linuxwasm2go/p113.Fn8473
func Fn8473(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8608 github.com/goccy/linuxwasm2go/p108.Fn8608
func Fn8608(*base.Module, int64)
//go:linkname Fn8820 github.com/goccy/linuxwasm2go/p99.Fn8820
func Fn8820(*base.Module, int64, int64)
//go:linkname Fn8840 github.com/goccy/linuxwasm2go/p104.Fn8840
func Fn8840(*base.Module, int64)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn8991 github.com/goccy/linuxwasm2go/p110.Fn8991
func Fn8991(*base.Module, int64) int64
//go:linkname Fn9119 github.com/goccy/linuxwasm2go/p97.Fn9119
func Fn9119(*base.Module, int64, int64, int64)
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9167 github.com/goccy/linuxwasm2go/p61.Fn9167
func Fn9167(*base.Module, int64)
//go:linkname Fn9173 github.com/goccy/linuxwasm2go/p107.Fn9173
func Fn9173(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9333 github.com/goccy/linuxwasm2go/p85.Fn9333
func Fn9333(*base.Module, int64, int32) int32
//go:linkname Fn9346 github.com/goccy/linuxwasm2go/p113.Fn9346
func Fn9346(*base.Module, int64, int64)
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p71.Fn9353
func Fn9353(*base.Module, int64)
//go:linkname Fn9468 github.com/goccy/linuxwasm2go/p114.Fn9468
func Fn9468(*base.Module, int64) int32
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9576 github.com/goccy/linuxwasm2go/p114.Fn9576
func Fn9576(*base.Module, int64, int64)
//go:linkname Fn9589 github.com/goccy/linuxwasm2go/p106.Fn9589
func Fn9589(*base.Module, int64, int64) int32
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn9996 github.com/goccy/linuxwasm2go/p83.Fn9996
func Fn9996(*base.Module, int64) int64
//go:linkname Fn10265 github.com/goccy/linuxwasm2go/p114.Fn10265
func Fn10265(*base.Module, int64)
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p114.Fn10268
func Fn10268(*base.Module, int64)
//go:linkname Fn10313 github.com/goccy/linuxwasm2go/p82.Fn10313
func Fn10313(*base.Module, int64)
//go:linkname Fn10328 github.com/goccy/linuxwasm2go/p44.Fn10328
func Fn10328(*base.Module, int64) int32
//go:linkname Fn10332 github.com/goccy/linuxwasm2go/p85.Fn10332
func Fn10332(*base.Module, int64)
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
//go:linkname Fn10343 github.com/goccy/linuxwasm2go/p108.Fn10343
func Fn10343(*base.Module, int64, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10349 github.com/goccy/linuxwasm2go/p111.Fn10349
func Fn10349(*base.Module, int64, int32) int64
//go:linkname Fn10498 github.com/goccy/linuxwasm2go/p38.Fn10498
func Fn10498(*base.Module, int64, int64, int64, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn10500 github.com/goccy/linuxwasm2go/p113.Fn10500
func Fn10500(*base.Module, int64) int32
//go:linkname Fn10601 github.com/goccy/linuxwasm2go/p87.Fn10601
func Fn10601(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn10665 github.com/goccy/linuxwasm2go/p52.Fn10665
func Fn10665(*base.Module, int64, int32, int32, int32)
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p75.Fn10688
func Fn10688(*base.Module, int64, int64)
//go:linkname Fn10692 github.com/goccy/linuxwasm2go/p104.Fn10692
func Fn10692(*base.Module)
//go:linkname Fn11155 github.com/goccy/linuxwasm2go/p99.Fn11155
func Fn11155(*base.Module, int64, int32)
//go:linkname Fn11412 github.com/goccy/linuxwasm2go/p90.Fn11412
func Fn11412(*base.Module, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11449 github.com/goccy/linuxwasm2go/p70.Fn11449
func Fn11449(*base.Module, int64, int64) int32
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11459 github.com/goccy/linuxwasm2go/p16.Fn11459
func Fn11459(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11531 github.com/goccy/linuxwasm2go/p84.Fn11531
func Fn11531(*base.Module, int64, int32) int64
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11551 github.com/goccy/linuxwasm2go/p108.Fn11551
func Fn11551(*base.Module, int64, int32)
//go:linkname Fn11552 github.com/goccy/linuxwasm2go/p81.Fn11552
func Fn11552(*base.Module, int64)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11568 github.com/goccy/linuxwasm2go/p112.Fn11568
func Fn11568(*base.Module, int64, int32) int64
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11584 github.com/goccy/linuxwasm2go/p105.Fn11584
func Fn11584(*base.Module, int64) int32
//go:linkname Fn11608 github.com/goccy/linuxwasm2go/p113.Fn11608
func Fn11608(*base.Module, int64)
//go:linkname Fn11614 github.com/goccy/linuxwasm2go/p62.Fn11614
func Fn11614(*base.Module, int64, int64) int32
//go:linkname Fn11749 github.com/goccy/linuxwasm2go/p35.Fn11749
func Fn11749(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn11764 github.com/goccy/linuxwasm2go/p113.Fn11764
func Fn11764(*base.Module, int64, int64)
//go:linkname Fn11771 github.com/goccy/linuxwasm2go/p103.Fn11771
func Fn11771(*base.Module, int64, int64) int64
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p68.Fn11780
func Fn11780(*base.Module, int64)
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p102.Fn11784
func Fn11784(*base.Module, int64)
//go:linkname Fn11814 github.com/goccy/linuxwasm2go/p76.Fn11814
func Fn11814(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn11817 github.com/goccy/linuxwasm2go/p59.Fn11817
func Fn11817(*base.Module, int64, int32, int64) int32
//go:linkname Fn11826 github.com/goccy/linuxwasm2go/p113.Fn11826
func Fn11826(*base.Module, int64, int32) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11860 github.com/goccy/linuxwasm2go/p74.Fn11860
func Fn11860(*base.Module, int64, int64)
//go:linkname Fn11880 github.com/goccy/linuxwasm2go/p99.Fn11880
func Fn11880(*base.Module, int64)
//go:linkname Fn11890 github.com/goccy/linuxwasm2go/p55.Fn11890
func Fn11890(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11915 github.com/goccy/linuxwasm2go/p55.Fn11915
func Fn11915(*base.Module, int64, int32)
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12132 github.com/goccy/linuxwasm2go/p56.Fn12132
func Fn12132(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p94.Fn12292
func Fn12292(*base.Module, int64, int32)
//go:linkname Fn12297 github.com/goccy/linuxwasm2go/p43.Fn12297
func Fn12297(*base.Module, int64, int64) int32
//go:linkname Fn12460 github.com/goccy/linuxwasm2go/p90.Fn12460
func Fn12460(*base.Module, int64, int64)
//go:linkname Fn12463 github.com/goccy/linuxwasm2go/p60.Fn12463
func Fn12463(*base.Module, int64) int32
//go:linkname Fn12469 github.com/goccy/linuxwasm2go/p96.Fn12469
func Fn12469(*base.Module, int64, int32)
//go:linkname Fn12511 github.com/goccy/linuxwasm2go/p82.Fn12511
func Fn12511(*base.Module, int64, int64) int32
//go:linkname Fn12585 github.com/goccy/linuxwasm2go/p61.Fn12585
func Fn12585(*base.Module, int64, int32, int64) int64
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12739 github.com/goccy/linuxwasm2go/p83.Fn12739
func Fn12739(*base.Module, int64, int64)
//go:linkname Fn12808 github.com/goccy/linuxwasm2go/p103.Fn12808
func Fn12808(*base.Module, int64, int32) int64
//go:linkname Fn12960 github.com/goccy/linuxwasm2go/p98.Fn12960
func Fn12960(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13420 github.com/goccy/linuxwasm2go/p58.Fn13420
func Fn13420(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13469 github.com/goccy/linuxwasm2go/p57.Fn13469
func Fn13469(*base.Module, int64, int64) int64
//go:linkname Fn13473 github.com/goccy/linuxwasm2go/p71.Fn13473
func Fn13473(*base.Module, int64, int64, int64)
//go:linkname Fn13522 github.com/goccy/linuxwasm2go/p23.Fn13522
func Fn13522(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn13896 github.com/goccy/linuxwasm2go/p71.Fn13896
func Fn13896(*base.Module, int64, int32)
//go:linkname Fn14076 github.com/goccy/linuxwasm2go/p62.Fn14076
func Fn14076(*base.Module, int64)
//go:linkname Fn14077 github.com/goccy/linuxwasm2go/p37.Fn14077
func Fn14077(*base.Module, int64, int64)
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p80.Fn14101
func Fn14101(*base.Module, int64, int64, int32) int32
//go:linkname Fn14117 github.com/goccy/linuxwasm2go/p55.Fn14117
func Fn14117(*base.Module, int64, int64, int32) int32
//go:linkname Fn14167 github.com/goccy/linuxwasm2go/p72.Fn14167
func Fn14167(*base.Module, int64, int64) int32
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14456 github.com/goccy/linuxwasm2go/p98.Fn14456
func Fn14456(*base.Module, int64, int64, int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p101.Fn14519
func Fn14519(*base.Module, int32, int64, int64)
//go:linkname Fn14709 github.com/goccy/linuxwasm2go/p112.Fn14709
func Fn14709(*base.Module, int64, int64, int32) int64
//go:linkname Fn14757 github.com/goccy/linuxwasm2go/p32.Fn14757
func Fn14757(*base.Module, int64)
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15205 github.com/goccy/linuxwasm2go/p94.Fn15205
func Fn15205(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15242 github.com/goccy/linuxwasm2go/p80.Fn15242
func Fn15242(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15326 github.com/goccy/linuxwasm2go/p72.Fn15326
func Fn15326(*base.Module, int64, int64) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15373 github.com/goccy/linuxwasm2go/p103.Fn15373
func Fn15373(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15382 github.com/goccy/linuxwasm2go/p111.Fn15382
func Fn15382(*base.Module, int64, int64) int64
//go:linkname Fn15384 github.com/goccy/linuxwasm2go/p110.Fn15384
func Fn15384(*base.Module, int64)
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15415 github.com/goccy/linuxwasm2go/p36.Fn15415
func Fn15415(*base.Module, int64) int32
//go:linkname Fn15418 github.com/goccy/linuxwasm2go/p105.Fn15418
func Fn15418(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15420 github.com/goccy/linuxwasm2go/p103.Fn15420
func Fn15420(*base.Module, int64, int64, int64)
//go:linkname Fn15467 github.com/goccy/linuxwasm2go/p7.Fn15467
func Fn15467(*base.Module, int64) int32
//go:linkname Fn15563 github.com/goccy/linuxwasm2go/p104.Fn15563
func Fn15563(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15576 github.com/goccy/linuxwasm2go/p82.Fn15576
func Fn15576(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15735 github.com/goccy/linuxwasm2go/p113.Fn15735
func Fn15735(*base.Module, int64, int64, int64)
//go:linkname Fn15744 github.com/goccy/linuxwasm2go/p113.Fn15744
func Fn15744(*base.Module, int64, int64, int64)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15754 github.com/goccy/linuxwasm2go/p87.Fn15754
func Fn15754(*base.Module, int64)
//go:linkname Fn15755 github.com/goccy/linuxwasm2go/p114.Fn15755
func Fn15755(*base.Module, int64)
//go:linkname Fn15759 github.com/goccy/linuxwasm2go/p106.Fn15759
func Fn15759(*base.Module, int64) int32
//go:linkname Fn15760 github.com/goccy/linuxwasm2go/p113.Fn15760
func Fn15760(*base.Module, int64)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15849 github.com/goccy/linuxwasm2go/p68.Fn15849
func Fn15849(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15878 github.com/goccy/linuxwasm2go/p109.Fn15878
func Fn15878(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15927 github.com/goccy/linuxwasm2go/p71.Fn15927
func Fn15927(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
//go:linkname Fn17058 github.com/goccy/linuxwasm2go/p115.Fn17058
func Fn17058(*base.Module, int64)
