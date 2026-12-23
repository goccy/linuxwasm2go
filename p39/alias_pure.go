//go:build !(linux || darwin) || !arm64 && !amd64

package p39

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
//go:linkname Fn178 github.com/goccy/linuxwasm2go/p86.Fn178
func Fn178(*base.Module)
//go:linkname Fn195 github.com/goccy/linuxwasm2go/p111.Fn195
func Fn195(*base.Module, int64, int64)
//go:linkname Fn211 github.com/goccy/linuxwasm2go/p34.Fn211
func Fn211(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn244 github.com/goccy/linuxwasm2go/p112.Fn244
func Fn244(*base.Module) int64
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p100.Fn286
func Fn286(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn323 github.com/goccy/linuxwasm2go/p110.Fn323
func Fn323(*base.Module, int32, int32)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn439 github.com/goccy/linuxwasm2go/p92.Fn439
func Fn439(*base.Module, int64)
//go:linkname Fn445 github.com/goccy/linuxwasm2go/p106.Fn445
func Fn445(*base.Module, int64, int64)
//go:linkname Fn451 github.com/goccy/linuxwasm2go/p114.Fn451
func Fn451(*base.Module, int64, int32)
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn468 github.com/goccy/linuxwasm2go/p110.Fn468
func Fn468(*base.Module, int32, int64, int32)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p70.Fn477
func Fn477(*base.Module, int64, int32) int32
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
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn678 github.com/goccy/linuxwasm2go/p72.Fn678
func Fn678(*base.Module, int64)
//go:linkname Fn696 github.com/goccy/linuxwasm2go/p110.Fn696
func Fn696(*base.Module, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn798 github.com/goccy/linuxwasm2go/p110.Fn798
func Fn798(*base.Module, int64)
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn873 github.com/goccy/linuxwasm2go/p110.Fn873
func Fn873(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn897 github.com/goccy/linuxwasm2go/p112.Fn897
func Fn897(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn929 github.com/goccy/linuxwasm2go/p94.Fn929
func Fn929(*base.Module, int64) int32
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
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
//go:linkname Fn1025 github.com/goccy/linuxwasm2go/p29.Fn1025
func Fn1025(*base.Module, int64, int64, int32)
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p68.Fn1034
func Fn1034(*base.Module, int64, int64)
//go:linkname Fn1035 github.com/goccy/linuxwasm2go/p69.Fn1035
func Fn1035(*base.Module, int64, int64, int32)
//go:linkname Fn1036 github.com/goccy/linuxwasm2go/p52.Fn1036
func Fn1036(*base.Module, int64, int64)
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1133 github.com/goccy/linuxwasm2go/p38.Fn1133
func Fn1133(*base.Module, int64, int32)
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1224 github.com/goccy/linuxwasm2go/p110.Fn1224
func Fn1224(*base.Module, int64, int64, int32)
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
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
//go:linkname Fn1325 github.com/goccy/linuxwasm2go/p112.Fn1325
func Fn1325(*base.Module, int64)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p109.Fn1326
func Fn1326(*base.Module, int64) int32
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p108.Fn1332
func Fn1332(*base.Module, int64, int64) int32
//go:linkname Fn1334 github.com/goccy/linuxwasm2go/p108.Fn1334
func Fn1334(*base.Module, int64, int64) int32
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p114.Fn1371
func Fn1371(*base.Module, int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p114.Fn1374
func Fn1374(*base.Module, int64, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1574 github.com/goccy/linuxwasm2go/p81.Fn1574
func Fn1574(*base.Module, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p60.Fn1607
func Fn1607(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1705 github.com/goccy/linuxwasm2go/p115.Fn1705
func Fn1705(*base.Module, int64) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p64.Fn1742
func Fn1742(*base.Module)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p114.Fn1775
func Fn1775(*base.Module, int64)
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1790 github.com/goccy/linuxwasm2go/p114.Fn1790
func Fn1790(*base.Module) int64
//go:linkname Fn1792 github.com/goccy/linuxwasm2go/p89.Fn1792
func Fn1792(*base.Module)
//go:linkname Fn1793 github.com/goccy/linuxwasm2go/p99.Fn1793
func Fn1793(*base.Module, int64)
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p58.Fn1794
func Fn1794(*base.Module, int32)
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn1884 github.com/goccy/linuxwasm2go/p113.Fn1884
func Fn1884(*base.Module, int64)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2002 github.com/goccy/linuxwasm2go/p98.Fn2002
func Fn2002(*base.Module, int64)
//go:linkname Fn2003 github.com/goccy/linuxwasm2go/p73.Fn2003
func Fn2003(*base.Module, int64, int64, int64) int32
//go:linkname Fn2004 github.com/goccy/linuxwasm2go/p77.Fn2004
func Fn2004(*base.Module, int64, int64) int64
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2402 github.com/goccy/linuxwasm2go/p112.Fn2402
func Fn2402(*base.Module, int64)
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2550 github.com/goccy/linuxwasm2go/p60.Fn2550
func Fn2550(*base.Module, int64, int64, int64) int64
//go:linkname Fn2573 github.com/goccy/linuxwasm2go/p78.Fn2573
func Fn2573(*base.Module, int64, int32)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2627 github.com/goccy/linuxwasm2go/p72.Fn2627
func Fn2627(*base.Module, int64, int64, int32) int32
//go:linkname Fn2658 github.com/goccy/linuxwasm2go/p59.Fn2658
func Fn2658(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2867 github.com/goccy/linuxwasm2go/p114.Fn2867
func Fn2867(*base.Module) int32
//go:linkname Fn2878 github.com/goccy/linuxwasm2go/p82.Fn2878
func Fn2878(*base.Module, int64) int32
//go:linkname Fn2939 github.com/goccy/linuxwasm2go/p51.Fn2939
func Fn2939(*base.Module, int64, int64)
//go:linkname Fn2974 github.com/goccy/linuxwasm2go/p25.Fn2974
func Fn2974(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p43.Fn3052
func Fn3052(*base.Module, int64, int64)
//go:linkname Fn3053 github.com/goccy/linuxwasm2go/p108.Fn3053
func Fn3053(*base.Module, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p43.Fn3177
func Fn3177(*base.Module, int64, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn3196 github.com/goccy/linuxwasm2go/p102.Fn3196
func Fn3196(*base.Module)
//go:linkname Fn3197 github.com/goccy/linuxwasm2go/p110.Fn3197
func Fn3197(*base.Module, int64)
//go:linkname Fn3216 github.com/goccy/linuxwasm2go/p105.Fn3216
func Fn3216(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn3227 github.com/goccy/linuxwasm2go/p85.Fn3227
func Fn3227(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3261 github.com/goccy/linuxwasm2go/p84.Fn3261
func Fn3261(*base.Module, int64, int64, int64)
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3284 github.com/goccy/linuxwasm2go/p76.Fn3284
func Fn3284(*base.Module, int64)
//go:linkname Fn3304 github.com/goccy/linuxwasm2go/p97.Fn3304
func Fn3304(*base.Module, int64, int64, int32)
//go:linkname Fn3307 github.com/goccy/linuxwasm2go/p109.Fn3307
func Fn3307(*base.Module, int64, int64, int64)
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p67.Fn3311
func Fn3311(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3313 github.com/goccy/linuxwasm2go/p110.Fn3313
func Fn3313(*base.Module, int64)
//go:linkname Fn3314 github.com/goccy/linuxwasm2go/p84.Fn3314
func Fn3314(*base.Module, int64, int64)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3492 github.com/goccy/linuxwasm2go/p71.Fn3492
func Fn3492(*base.Module, int64, int64, int64) int64
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p112.Fn3753
func Fn3753(*base.Module, int64)
//go:linkname Fn3761 github.com/goccy/linuxwasm2go/p115.Fn3761
func Fn3761(*base.Module, int64, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3847 github.com/goccy/linuxwasm2go/p114.Fn3847
func Fn3847(*base.Module, int64)
//go:linkname Fn3848 github.com/goccy/linuxwasm2go/p114.Fn3848
func Fn3848(*base.Module, int64)
//go:linkname Fn3857 github.com/goccy/linuxwasm2go/p100.Fn3857
func Fn3857(*base.Module, int64)
//go:linkname Fn3858 github.com/goccy/linuxwasm2go/p99.Fn3858
func Fn3858(*base.Module, int64)
//go:linkname Fn3895 github.com/goccy/linuxwasm2go/p102.Fn3895
func Fn3895(*base.Module, int64, int64, int32) int32
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4024 github.com/goccy/linuxwasm2go/p113.Fn4024
func Fn4024(*base.Module, int64) int64
//go:linkname Fn4026 github.com/goccy/linuxwasm2go/p98.Fn4026
func Fn4026(*base.Module, int64) int64
//go:linkname Fn4048 github.com/goccy/linuxwasm2go/p97.Fn4048
func Fn4048(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4117 github.com/goccy/linuxwasm2go/p107.Fn4117
func Fn4117(*base.Module, int64) int64
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4451 github.com/goccy/linuxwasm2go/p112.Fn4451
func Fn4451(*base.Module, int32)
//go:linkname Fn4469 github.com/goccy/linuxwasm2go/p76.Fn4469
func Fn4469(*base.Module, int64, int32)
//go:linkname Fn4487 github.com/goccy/linuxwasm2go/p88.Fn4487
func Fn4487(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4662 github.com/goccy/linuxwasm2go/p110.Fn4662
func Fn4662(*base.Module, int64, int32)
//go:linkname Fn4665 github.com/goccy/linuxwasm2go/p100.Fn4665
func Fn4665(*base.Module, int64, int64)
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
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5470 github.com/goccy/linuxwasm2go/p101.Fn5470
func Fn5470(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5609 github.com/goccy/linuxwasm2go/p73.Fn5609
func Fn5609(*base.Module, int64, int32, int64, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn5667 github.com/goccy/linuxwasm2go/p42.Fn5667
func Fn5667(*base.Module, int64, int64, int64) int32
//go:linkname Fn5668 github.com/goccy/linuxwasm2go/p82.Fn5668
func Fn5668(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn5746 github.com/goccy/linuxwasm2go/p3.Fn5746
func Fn5746(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p27.Fn5873
func Fn5873(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p60.Fn5874
func Fn5874(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn5937 github.com/goccy/linuxwasm2go/p112.Fn5937
func Fn5937(*base.Module, int64, int32, int32) int32
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p89.Fn5958
func Fn5958(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn5963 github.com/goccy/linuxwasm2go/p104.Fn5963
func Fn5963(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6258 github.com/goccy/linuxwasm2go/p79.Fn6258
func Fn6258(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6274 github.com/goccy/linuxwasm2go/p72.Fn6274
func Fn6274(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6279 github.com/goccy/linuxwasm2go/p48.Fn6279
func Fn6279(*base.Module, int64, int64, int32) int32
//go:linkname Fn6280 github.com/goccy/linuxwasm2go/p60.Fn6280
func Fn6280(*base.Module, int64, int32)
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6341 github.com/goccy/linuxwasm2go/p80.Fn6341
func Fn6341(*base.Module, int64, int32, int32) int32
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p74.Fn6508
func Fn6508(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6559 github.com/goccy/linuxwasm2go/p83.Fn6559
func Fn6559(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p112.Fn7585
func Fn7585(*base.Module, int64, int64) int32
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p111.Fn7590
func Fn7590(*base.Module, int64, int64, int64) int32
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7775 github.com/goccy/linuxwasm2go/p89.Fn7775
func Fn7775(*base.Module, int32)
//go:linkname Fn7854 github.com/goccy/linuxwasm2go/p114.Fn7854
func Fn7854(*base.Module, int32, int64)
//go:linkname Fn7855 github.com/goccy/linuxwasm2go/p114.Fn7855
func Fn7855(*base.Module, int32, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p100.Fn7988
func Fn7988(*base.Module, int64, int32)
//go:linkname Fn7990 github.com/goccy/linuxwasm2go/p108.Fn7990
func Fn7990(*base.Module, int64)
//go:linkname Fn8019 github.com/goccy/linuxwasm2go/p86.Fn8019
func Fn8019(*base.Module, int64, int64, int32)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p60.Fn8020
func Fn8020(*base.Module, int64, int32, int32) int64
//go:linkname Fn8021 github.com/goccy/linuxwasm2go/p112.Fn8021
func Fn8021(*base.Module, int64, int64, int32)
//go:linkname Fn8054 github.com/goccy/linuxwasm2go/p113.Fn8054
func Fn8054(*base.Module, int64)
//go:linkname Fn8073 github.com/goccy/linuxwasm2go/p106.Fn8073
func Fn8073(*base.Module, int64, int64, int64)
//go:linkname Fn8075 github.com/goccy/linuxwasm2go/p93.Fn8075
func Fn8075(*base.Module, int64, int64)
//go:linkname Fn8223 github.com/goccy/linuxwasm2go/p107.Fn8223
func Fn8223(*base.Module, int64, int32, int32)
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8249 github.com/goccy/linuxwasm2go/p100.Fn8249
func Fn8249(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p100.Fn8274
func Fn8274(*base.Module, int64, int64, int64) int64
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p99.Fn8285
func Fn8285(*base.Module, int64, int64)
//go:linkname Fn8287 github.com/goccy/linuxwasm2go/p100.Fn8287
func Fn8287(*base.Module, int64)
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
//go:linkname Fn8339 github.com/goccy/linuxwasm2go/p113.Fn8339
func Fn8339(*base.Module, int32) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p103.Fn8366
func Fn8366(*base.Module, int64, int64, int64)
//go:linkname Fn8402 github.com/goccy/linuxwasm2go/p12.Fn8402
func Fn8402(*base.Module, int64, int32) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8464 github.com/goccy/linuxwasm2go/p111.Fn8464
func Fn8464(*base.Module, int64, int64, int32)
//go:linkname Fn8465 github.com/goccy/linuxwasm2go/p110.Fn8465
func Fn8465(*base.Module, int64, int64) int32
//go:linkname Fn8486 github.com/goccy/linuxwasm2go/p103.Fn8486
func Fn8486(*base.Module, int64, int32)
//go:linkname Fn8729 github.com/goccy/linuxwasm2go/p93.Fn8729
func Fn8729(*base.Module, int64, int32, int32)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8929 github.com/goccy/linuxwasm2go/p66.Fn8929
func Fn8929(*base.Module, int64)
//go:linkname Fn8931 github.com/goccy/linuxwasm2go/p112.Fn8931
func Fn8931(*base.Module, int64, int64)
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn8991 github.com/goccy/linuxwasm2go/p110.Fn8991
func Fn8991(*base.Module, int64) int64
//go:linkname Fn9023 github.com/goccy/linuxwasm2go/p93.Fn9023
func Fn9023(*base.Module, int64, int64) int32
//go:linkname Fn9098 github.com/goccy/linuxwasm2go/p97.Fn9098
func Fn9098(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn9177 github.com/goccy/linuxwasm2go/p90.Fn9177
func Fn9177(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9196 github.com/goccy/linuxwasm2go/p112.Fn9196
func Fn9196(*base.Module, int64, int64, int64)
//go:linkname Fn9207 github.com/goccy/linuxwasm2go/p77.Fn9207
func Fn9207(*base.Module, int64, int64, int64) int32
//go:linkname Fn9209 github.com/goccy/linuxwasm2go/p101.Fn9209
func Fn9209(*base.Module, int64, int64) int32
//go:linkname Fn9222 github.com/goccy/linuxwasm2go/p103.Fn9222
func Fn9222(*base.Module, int64, int32, int64) int32
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9569 github.com/goccy/linuxwasm2go/p99.Fn9569
func Fn9569(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9585 github.com/goccy/linuxwasm2go/p113.Fn9585
func Fn9585(*base.Module, int64, int64, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn10082 github.com/goccy/linuxwasm2go/p18.Fn10082
func Fn10082(*base.Module, int64, int64, int64, int64, int32, int32) int64
//go:linkname Fn10096 github.com/goccy/linuxwasm2go/p70.Fn10096
func Fn10096(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10097 github.com/goccy/linuxwasm2go/p55.Fn10097
func Fn10097(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10098 github.com/goccy/linuxwasm2go/p79.Fn10098
func Fn10098(*base.Module, int64, int32, int64)
//go:linkname Fn10281 github.com/goccy/linuxwasm2go/p91.Fn10281
func Fn10281(*base.Module, int64, int32)
//go:linkname Fn10318 github.com/goccy/linuxwasm2go/p92.Fn10318
func Fn10318(*base.Module, int64, int64)
//go:linkname Fn10319 github.com/goccy/linuxwasm2go/p68.Fn10319
func Fn10319(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10320 github.com/goccy/linuxwasm2go/p113.Fn10320
func Fn10320(*base.Module, int64, int64)
//go:linkname Fn10321 github.com/goccy/linuxwasm2go/p108.Fn10321
func Fn10321(*base.Module, int64, int64)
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
//go:linkname Fn10347 github.com/goccy/linuxwasm2go/p97.Fn10347
func Fn10347(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn10356 github.com/goccy/linuxwasm2go/p80.Fn10356
func Fn10356(*base.Module, int64, int32)
//go:linkname Fn10458 github.com/goccy/linuxwasm2go/p114.Fn10458
func Fn10458(*base.Module, int64)
//go:linkname Fn11380 github.com/goccy/linuxwasm2go/p97.Fn11380
func Fn11380(*base.Module, int64, int32, int64) int64
//go:linkname Fn11381 github.com/goccy/linuxwasm2go/p108.Fn11381
func Fn11381(*base.Module, int64)
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p83.Fn11389
func Fn11389(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11422 github.com/goccy/linuxwasm2go/p112.Fn11422
func Fn11422(*base.Module, int64, int64, int32) int32
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11482 github.com/goccy/linuxwasm2go/p78.Fn11482
func Fn11482(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11529 github.com/goccy/linuxwasm2go/p93.Fn11529
func Fn11529(*base.Module, int64, int32) int64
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
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11561 github.com/goccy/linuxwasm2go/p52.Fn11561
func Fn11561(*base.Module, int64, int32) int64
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11581 github.com/goccy/linuxwasm2go/p78.Fn11581
func Fn11581(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11583 github.com/goccy/linuxwasm2go/p76.Fn11583
func Fn11583(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11630 github.com/goccy/linuxwasm2go/p83.Fn11630
func Fn11630(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11637 github.com/goccy/linuxwasm2go/p110.Fn11637
func Fn11637(*base.Module, int64)
//go:linkname Fn11638 github.com/goccy/linuxwasm2go/p53.Fn11638
func Fn11638(*base.Module, int64, int64, int64) int32
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p11.Fn11681
func Fn11681(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11682 github.com/goccy/linuxwasm2go/p93.Fn11682
func Fn11682(*base.Module, int64) int32
//go:linkname Fn11727 github.com/goccy/linuxwasm2go/p96.Fn11727
func Fn11727(*base.Module, int64)
//go:linkname Fn11744 github.com/goccy/linuxwasm2go/p60.Fn11744
func Fn11744(*base.Module, int64, int64, int64) int32
//go:linkname Fn11745 github.com/goccy/linuxwasm2go/p60.Fn11745
func Fn11745(*base.Module, int64, int32, int64) int32
//go:linkname Fn11777 github.com/goccy/linuxwasm2go/p35.Fn11777
func Fn11777(*base.Module, int64, int64) int32
//go:linkname Fn11783 github.com/goccy/linuxwasm2go/p99.Fn11783
func Fn11783(*base.Module, int64) int32
//go:linkname Fn11841 github.com/goccy/linuxwasm2go/p65.Fn11841
func Fn11841(*base.Module, int64)
//go:linkname Fn12036 github.com/goccy/linuxwasm2go/p97.Fn12036
func Fn12036(*base.Module, int64)
//go:linkname Fn12038 github.com/goccy/linuxwasm2go/p58.Fn12038
func Fn12038(*base.Module, int32)
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12107 github.com/goccy/linuxwasm2go/p104.Fn12107
func Fn12107(*base.Module, int64) int32
//go:linkname Fn12511 github.com/goccy/linuxwasm2go/p82.Fn12511
func Fn12511(*base.Module, int64, int64) int32
//go:linkname Fn12548 github.com/goccy/linuxwasm2go/p52.Fn12548
func Fn12548(*base.Module, int64)
//go:linkname Fn12551 github.com/goccy/linuxwasm2go/p111.Fn12551
func Fn12551(*base.Module, int64, int32)
//go:linkname Fn12894 github.com/goccy/linuxwasm2go/p114.Fn12894
func Fn12894(*base.Module, int64, int64)
//go:linkname Fn12901 github.com/goccy/linuxwasm2go/p71.Fn12901
func Fn12901(*base.Module, int64, int64, int64) int32
//go:linkname Fn12914 github.com/goccy/linuxwasm2go/p93.Fn12914
func Fn12914(*base.Module, int64, int64, int64) int64
//go:linkname Fn13425 github.com/goccy/linuxwasm2go/p81.Fn13425
func Fn13425(*base.Module, int64)
//go:linkname Fn14296 github.com/goccy/linuxwasm2go/p63.Fn14296
func Fn14296(*base.Module, int64) int32
//go:linkname Fn14298 github.com/goccy/linuxwasm2go/p62.Fn14298
func Fn14298(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn14310 github.com/goccy/linuxwasm2go/p74.Fn14310
func Fn14310(*base.Module, int64, int64, int32) int32
//go:linkname Fn14332 github.com/goccy/linuxwasm2go/p73.Fn14332
func Fn14332(*base.Module, int64, int64)
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15205 github.com/goccy/linuxwasm2go/p94.Fn15205
func Fn15205(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15601 github.com/goccy/linuxwasm2go/p86.Fn15601
func Fn15601(*base.Module, int64)
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15719 github.com/goccy/linuxwasm2go/p61.Fn15719
func Fn15719(*base.Module, int64)
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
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
//go:linkname Fn15754 github.com/goccy/linuxwasm2go/p87.Fn15754
func Fn15754(*base.Module, int64)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15875 github.com/goccy/linuxwasm2go/p111.Fn15875
func Fn15875(*base.Module, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15935 github.com/goccy/linuxwasm2go/p109.Fn15935
func Fn15935(*base.Module, int64, int64, int64, int64, int64)
