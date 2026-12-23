//go:build !(linux || darwin) || !arm64 && !amd64

package p103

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
//go:linkname Fn247 github.com/goccy/linuxwasm2go/p101.Fn247
func Fn247(*base.Module, int32) int32
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn301 github.com/goccy/linuxwasm2go/p56.Fn301
func Fn301(*base.Module, int64) int32
//go:linkname Fn310 github.com/goccy/linuxwasm2go/p113.Fn310
func Fn310(*base.Module, int64) int64
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn485 github.com/goccy/linuxwasm2go/p101.Fn485
func Fn485(*base.Module, int64, int64)
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p79.Fn574
func Fn574(*base.Module, int64, int32, int64) int32
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn692 github.com/goccy/linuxwasm2go/p111.Fn692
func Fn692(*base.Module, int64, int32) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p92.Fn805
func Fn805(*base.Module, int64, int64, int32) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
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
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p108.Fn1221
func Fn1221(*base.Module, int64, int64, int32)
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
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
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
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1470 github.com/goccy/linuxwasm2go/p25.Fn1470
func Fn1470(*base.Module)
//go:linkname Fn1471 github.com/goccy/linuxwasm2go/p106.Fn1471
func Fn1471(*base.Module)
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p115.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1602 github.com/goccy/linuxwasm2go/p114.Fn1602
func Fn1602(*base.Module) int64
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p60.Fn1607
func Fn1607(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1705 github.com/goccy/linuxwasm2go/p115.Fn1705
func Fn1705(*base.Module, int64) int64
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1740 github.com/goccy/linuxwasm2go/p113.Fn1740
func Fn1740(*base.Module, int64, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p99.Fn1759
func Fn1759(*base.Module, int64, int32, int32)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1806 github.com/goccy/linuxwasm2go/p104.Fn1806
func Fn1806(*base.Module, int64)
//go:linkname Fn1807 github.com/goccy/linuxwasm2go/p96.Fn1807
func Fn1807(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p83.Fn1965
func Fn1965(*base.Module, int64, int64, int32) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2029 github.com/goccy/linuxwasm2go/p84.Fn2029
func Fn2029(*base.Module, int64, int64, int64) int64
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p109.Fn2400
func Fn2400(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2474 github.com/goccy/linuxwasm2go/p114.Fn2474
func Fn2474(*base.Module, int64, int32)
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2571 github.com/goccy/linuxwasm2go/p108.Fn2571
func Fn2571(*base.Module, int64)
//go:linkname Fn2573 github.com/goccy/linuxwasm2go/p78.Fn2573
func Fn2573(*base.Module, int64, int32)
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn2912 github.com/goccy/linuxwasm2go/p65.Fn2912
func Fn2912(*base.Module, int64, int64)
//go:linkname Fn2918 github.com/goccy/linuxwasm2go/p96.Fn2918
func Fn2918(*base.Module, int64, int64, int64) int32
//go:linkname Fn2919 github.com/goccy/linuxwasm2go/p114.Fn2919
func Fn2919(*base.Module, int64, int64) int32
//go:linkname Fn2941 github.com/goccy/linuxwasm2go/p110.Fn2941
func Fn2941(*base.Module, int64)
//go:linkname Fn2974 github.com/goccy/linuxwasm2go/p25.Fn2974
func Fn2974(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn2979 github.com/goccy/linuxwasm2go/p72.Fn2979
func Fn2979(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3027 github.com/goccy/linuxwasm2go/p71.Fn3027
func Fn3027(*base.Module, int64, int64, int64) int64
//go:linkname Fn3028 github.com/goccy/linuxwasm2go/p91.Fn3028
func Fn3028(*base.Module, int64, int64, int64) int64
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p43.Fn3052
func Fn3052(*base.Module, int64, int64)
//go:linkname Fn3053 github.com/goccy/linuxwasm2go/p108.Fn3053
func Fn3053(*base.Module, int64)
//go:linkname Fn3130 github.com/goccy/linuxwasm2go/p57.Fn3130
func Fn3130(*base.Module, int64, int64) int32
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p76.Fn3255
func Fn3255(*base.Module, int64, int64, int32) int64
//go:linkname Fn3257 github.com/goccy/linuxwasm2go/p77.Fn3257
func Fn3257(*base.Module, int64, int32, int32) int64
//go:linkname Fn3259 github.com/goccy/linuxwasm2go/p97.Fn3259
func Fn3259(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3260 github.com/goccy/linuxwasm2go/p76.Fn3260
func Fn3260(*base.Module, int64, int64, int32) int32
//go:linkname Fn3263 github.com/goccy/linuxwasm2go/p88.Fn3263
func Fn3263(*base.Module, int64, int32, int64)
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
//go:linkname Fn3307 github.com/goccy/linuxwasm2go/p109.Fn3307
func Fn3307(*base.Module, int64, int64, int64)
//go:linkname Fn3308 github.com/goccy/linuxwasm2go/p114.Fn3308
func Fn3308(*base.Module, int64)
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p112.Fn3312
func Fn3312(*base.Module, int64, int64, int64)
//go:linkname Fn3315 github.com/goccy/linuxwasm2go/p114.Fn3315
func Fn3315(*base.Module, int64, int64, int64)
//go:linkname Fn3369 github.com/goccy/linuxwasm2go/p65.Fn3369
func Fn3369(*base.Module, int64, int64, int32)
//go:linkname Fn3370 github.com/goccy/linuxwasm2go/p51.Fn3370
func Fn3370(*base.Module, int64, int64)
//go:linkname Fn3385 github.com/goccy/linuxwasm2go/p58.Fn3385
func Fn3385(*base.Module, int64, int32, int64) int64
//go:linkname Fn3396 github.com/goccy/linuxwasm2go/p83.Fn3396
func Fn3396(*base.Module, int64) int64
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3488 github.com/goccy/linuxwasm2go/p96.Fn3488
func Fn3488(*base.Module, int64) int64
//go:linkname Fn3504 github.com/goccy/linuxwasm2go/p102.Fn3504
func Fn3504(*base.Module, int64, int32)
//go:linkname Fn3526 github.com/goccy/linuxwasm2go/p102.Fn3526
func Fn3526(*base.Module, int64)
//go:linkname Fn3672 github.com/goccy/linuxwasm2go/p109.Fn3672
func Fn3672(*base.Module, int64, int32, int64) int64
//go:linkname Fn3673 github.com/goccy/linuxwasm2go/p112.Fn3673
func Fn3673(*base.Module, int64, int32, int64) int64
//go:linkname Fn3675 github.com/goccy/linuxwasm2go/p80.Fn3675
func Fn3675(*base.Module, int64, int64) int32
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3717 github.com/goccy/linuxwasm2go/p71.Fn3717
func Fn3717(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p62.Fn3720
func Fn3720(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3722 github.com/goccy/linuxwasm2go/p73.Fn3722
func Fn3722(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3744 github.com/goccy/linuxwasm2go/p114.Fn3744
func Fn3744(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3812 github.com/goccy/linuxwasm2go/p78.Fn3812
func Fn3812(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3836 github.com/goccy/linuxwasm2go/p67.Fn3836
func Fn3836(*base.Module, int64, int64, int64) int32
//go:linkname Fn3880 github.com/goccy/linuxwasm2go/p108.Fn3880
func Fn3880(*base.Module, int64, int32) int64
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p109.Fn3881
func Fn3881(*base.Module, int64, int64) int32
//go:linkname Fn3883 github.com/goccy/linuxwasm2go/p95.Fn3883
func Fn3883(*base.Module, int64) int64
//go:linkname Fn3885 github.com/goccy/linuxwasm2go/p109.Fn3885
func Fn3885(*base.Module, int64)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3888 github.com/goccy/linuxwasm2go/p114.Fn3888
func Fn3888(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p80.Fn3897
func Fn3897(*base.Module, int64, int32, int64) int32
//go:linkname Fn3913 github.com/goccy/linuxwasm2go/p96.Fn3913
func Fn3913(*base.Module, int64, int32, int64) int32
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p95.Fn3941
func Fn3941(*base.Module, int32, int64, int64) int64
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4018 github.com/goccy/linuxwasm2go/p66.Fn4018
func Fn4018(*base.Module, int64) int64
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4093 github.com/goccy/linuxwasm2go/p97.Fn4093
func Fn4093(*base.Module, int64)
//go:linkname Fn4096 github.com/goccy/linuxwasm2go/p102.Fn4096
func Fn4096(*base.Module, int64, int64)
//go:linkname Fn4102 github.com/goccy/linuxwasm2go/p111.Fn4102
func Fn4102(*base.Module) int32
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4110 github.com/goccy/linuxwasm2go/p97.Fn4110
func Fn4110(*base.Module, int64, int32, int32)
//go:linkname Fn4114 github.com/goccy/linuxwasm2go/p95.Fn4114
func Fn4114(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn4115 github.com/goccy/linuxwasm2go/p100.Fn4115
func Fn4115(*base.Module, int64) int64
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4136 github.com/goccy/linuxwasm2go/p110.Fn4136
func Fn4136(*base.Module, int64, int64) int32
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
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4187 github.com/goccy/linuxwasm2go/p108.Fn4187
func Fn4187(*base.Module, int32) int64
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4260 github.com/goccy/linuxwasm2go/p30.Fn4260
func Fn4260(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4344 github.com/goccy/linuxwasm2go/p65.Fn4344
func Fn4344(*base.Module, int32, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn4348 github.com/goccy/linuxwasm2go/p76.Fn4348
func Fn4348(*base.Module, int64, int64, int64) int64
//go:linkname Fn4349 github.com/goccy/linuxwasm2go/p107.Fn4349
func Fn4349(*base.Module, int32, int64, int32, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4409 github.com/goccy/linuxwasm2go/p82.Fn4409
func Fn4409(*base.Module, int64, int64, int64) int32
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4512 github.com/goccy/linuxwasm2go/p88.Fn4512
func Fn4512(*base.Module, int64, int64, int32) int64
//go:linkname Fn4519 github.com/goccy/linuxwasm2go/p105.Fn4519
func Fn4519(*base.Module, int64, int64)
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4748 github.com/goccy/linuxwasm2go/p63.Fn4748
func Fn4748(*base.Module, int64)
//go:linkname Fn5073 github.com/goccy/linuxwasm2go/p65.Fn5073
func Fn5073(*base.Module, int64)
//go:linkname Fn5153 github.com/goccy/linuxwasm2go/p107.Fn5153
func Fn5153(*base.Module, int64, int64, int64) int32
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p112.Fn5418
func Fn5418(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5429 github.com/goccy/linuxwasm2go/p85.Fn5429
func Fn5429(*base.Module, int64, int64, int64) int64
//go:linkname Fn5432 github.com/goccy/linuxwasm2go/p64.Fn5432
func Fn5432(*base.Module, int64)
//go:linkname Fn5441 github.com/goccy/linuxwasm2go/p114.Fn5441
func Fn5441(*base.Module, int64)
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5473 github.com/goccy/linuxwasm2go/p113.Fn5473
func Fn5473(*base.Module, int64, int64) int64
//go:linkname Fn5474 github.com/goccy/linuxwasm2go/p114.Fn5474
func Fn5474(*base.Module, int64)
//go:linkname Fn5475 github.com/goccy/linuxwasm2go/p114.Fn5475
func Fn5475(*base.Module, int64, int64)
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn5662 github.com/goccy/linuxwasm2go/p101.Fn5662
func Fn5662(*base.Module, int64, int64, int32, int32, int64)
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6258 github.com/goccy/linuxwasm2go/p79.Fn6258
func Fn6258(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6308 github.com/goccy/linuxwasm2go/p95.Fn6308
func Fn6308(*base.Module, int64, int64)
//go:linkname Fn6310 github.com/goccy/linuxwasm2go/p101.Fn6310
func Fn6310(*base.Module, int64, int64) int64
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p48.Fn6311
func Fn6311(*base.Module, int64, int64) int32
//go:linkname Fn6364 github.com/goccy/linuxwasm2go/p25.Fn6364
func Fn6364(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn6697 github.com/goccy/linuxwasm2go/p79.Fn6697
func Fn6697(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn6732 github.com/goccy/linuxwasm2go/p79.Fn6732
func Fn6732(*base.Module, int64, int32, int64)
//go:linkname Fn6778 github.com/goccy/linuxwasm2go/p104.Fn6778
func Fn6778(*base.Module, int64)
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p60.Fn6843
func Fn6843(*base.Module, int64, int64, int32) int32
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p47.Fn6879
func Fn6879(*base.Module, int64) int32
//go:linkname Fn6889 github.com/goccy/linuxwasm2go/p114.Fn6889
func Fn6889(*base.Module, int64) int64
//go:linkname Fn6898 github.com/goccy/linuxwasm2go/p105.Fn6898
func Fn6898(*base.Module, int64) int32
//go:linkname Fn6900 github.com/goccy/linuxwasm2go/p112.Fn6900
func Fn6900(*base.Module, int64, int64)
//go:linkname Fn6932 github.com/goccy/linuxwasm2go/p97.Fn6932
func Fn6932(*base.Module, int64, int64, int32) int64
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p83.Fn6986
func Fn6986(*base.Module, int64, int64) int64
//go:linkname Fn7434 github.com/goccy/linuxwasm2go/p51.Fn7434
func Fn7434(*base.Module, int64, int64) int32
//go:linkname Fn7455 github.com/goccy/linuxwasm2go/p86.Fn7455
func Fn7455(*base.Module, int64, int64, int32) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7525 github.com/goccy/linuxwasm2go/p112.Fn7525
func Fn7525(*base.Module, int64)
//go:linkname Fn7529 github.com/goccy/linuxwasm2go/p112.Fn7529
func Fn7529(*base.Module, int64) int32
//go:linkname Fn7536 github.com/goccy/linuxwasm2go/p112.Fn7536
func Fn7536(*base.Module, int64) int32
//go:linkname Fn7550 github.com/goccy/linuxwasm2go/p111.Fn7550
func Fn7550(*base.Module, int64)
//go:linkname Fn7563 github.com/goccy/linuxwasm2go/p112.Fn7563
func Fn7563(*base.Module, int64, int64, int32) int32
//go:linkname Fn7564 github.com/goccy/linuxwasm2go/p112.Fn7564
func Fn7564(*base.Module, int64, int64, int32) int32
//go:linkname Fn7568 github.com/goccy/linuxwasm2go/p112.Fn7568
func Fn7568(*base.Module, int64) int32
//go:linkname Fn7570 github.com/goccy/linuxwasm2go/p113.Fn7570
func Fn7570(*base.Module, int64, int64)
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7599 github.com/goccy/linuxwasm2go/p111.Fn7599
func Fn7599(*base.Module, int64)
//go:linkname Fn7673 github.com/goccy/linuxwasm2go/p75.Fn7673
func Fn7673(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7978 github.com/goccy/linuxwasm2go/p88.Fn7978
func Fn7978(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8250 github.com/goccy/linuxwasm2go/p44.Fn8250
func Fn8250(*base.Module, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p108.Fn8321
func Fn8321(*base.Module, int64, int32)
//go:linkname Fn8327 github.com/goccy/linuxwasm2go/p64.Fn8327
func Fn8327(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8335 github.com/goccy/linuxwasm2go/p108.Fn8335
func Fn8335(*base.Module, int64, int64) int32
//go:linkname Fn8342 github.com/goccy/linuxwasm2go/p52.Fn8342
func Fn8342(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8367 github.com/goccy/linuxwasm2go/p23.Fn8367
func Fn8367(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8369 github.com/goccy/linuxwasm2go/p53.Fn8369
func Fn8369(*base.Module, int64, int64)
//go:linkname Fn8372 github.com/goccy/linuxwasm2go/p81.Fn8372
func Fn8372(*base.Module, int64, int64)
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8384 github.com/goccy/linuxwasm2go/p69.Fn8384
func Fn8384(*base.Module, int64, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8464 github.com/goccy/linuxwasm2go/p111.Fn8464
func Fn8464(*base.Module, int64, int64, int32)
//go:linkname Fn8470 github.com/goccy/linuxwasm2go/p98.Fn8470
func Fn8470(*base.Module, int64, int32) int32
//go:linkname Fn8478 github.com/goccy/linuxwasm2go/p91.Fn8478
func Fn8478(*base.Module, int64, int64, int64) int64
//go:linkname Fn8914 github.com/goccy/linuxwasm2go/p75.Fn8914
func Fn8914(*base.Module)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8960 github.com/goccy/linuxwasm2go/p58.Fn8960
func Fn8960(*base.Module, int64)
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn9016 github.com/goccy/linuxwasm2go/p114.Fn9016
func Fn9016(*base.Module, int64, int64)
//go:linkname Fn9038 github.com/goccy/linuxwasm2go/p88.Fn9038
func Fn9038(*base.Module, int32) int64
//go:linkname Fn9040 github.com/goccy/linuxwasm2go/p111.Fn9040
func Fn9040(*base.Module, int64)
//go:linkname Fn9067 github.com/goccy/linuxwasm2go/p75.Fn9067
func Fn9067(*base.Module, int64, int64, int64)
//go:linkname Fn9100 github.com/goccy/linuxwasm2go/p37.Fn9100
func Fn9100(*base.Module, int64, int64, int64) int64
//go:linkname Fn9158 github.com/goccy/linuxwasm2go/p97.Fn9158
func Fn9158(*base.Module, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9649 github.com/goccy/linuxwasm2go/p82.Fn9649
func Fn9649(*base.Module, int64)
//go:linkname Fn9690 github.com/goccy/linuxwasm2go/p30.Fn9690
func Fn9690(*base.Module, int64, int64, int64)
//go:linkname Fn9691 github.com/goccy/linuxwasm2go/p30.Fn9691
func Fn9691(*base.Module, int64)
//go:linkname Fn9753 github.com/goccy/linuxwasm2go/p105.Fn9753
func Fn9753(*base.Module, int64)
//go:linkname Fn9839 github.com/goccy/linuxwasm2go/p57.Fn9839
func Fn9839(*base.Module)
//go:linkname Fn9950 github.com/goccy/linuxwasm2go/p90.Fn9950
func Fn9950(*base.Module, int64, int64) int32
//go:linkname Fn10147 github.com/goccy/linuxwasm2go/p79.Fn10147
func Fn10147(*base.Module, int64, int32, int32) int32
//go:linkname Fn10163 github.com/goccy/linuxwasm2go/p89.Fn10163
func Fn10163(*base.Module, int64, int64, int32) int64
//go:linkname Fn10165 github.com/goccy/linuxwasm2go/p33.Fn10165
func Fn10165(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn10166 github.com/goccy/linuxwasm2go/p108.Fn10166
func Fn10166(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10167 github.com/goccy/linuxwasm2go/p73.Fn10167
func Fn10167(*base.Module, int64, int64, int32)
//go:linkname Fn10233 github.com/goccy/linuxwasm2go/p63.Fn10233
func Fn10233(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10265 github.com/goccy/linuxwasm2go/p114.Fn10265
func Fn10265(*base.Module, int64)
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p114.Fn10268
func Fn10268(*base.Module, int64)
//go:linkname Fn10282 github.com/goccy/linuxwasm2go/p96.Fn10282
func Fn10282(*base.Module, int64)
//go:linkname Fn10316 github.com/goccy/linuxwasm2go/p110.Fn10316
func Fn10316(*base.Module, int64, int32) int32
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10340 github.com/goccy/linuxwasm2go/p85.Fn10340
func Fn10340(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10362 github.com/goccy/linuxwasm2go/p39.Fn10362
func Fn10362(*base.Module, int64, int32) int32
//go:linkname Fn10369 github.com/goccy/linuxwasm2go/p88.Fn10369
func Fn10369(*base.Module, int64) int32
//go:linkname Fn10793 github.com/goccy/linuxwasm2go/p77.Fn10793
func Fn10793(*base.Module, int64, int32) int32
//go:linkname Fn10980 github.com/goccy/linuxwasm2go/p74.Fn10980
func Fn10980(*base.Module, int64, int64) int32
//go:linkname Fn11149 github.com/goccy/linuxwasm2go/p54.Fn11149
func Fn11149(*base.Module, int64, int64)
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p102.Fn11202
func Fn11202(*base.Module, int64, int64, int32) int32
//go:linkname Fn11230 github.com/goccy/linuxwasm2go/p101.Fn11230
func Fn11230(*base.Module, int64, int64, int32) int32
//go:linkname Fn11380 github.com/goccy/linuxwasm2go/p97.Fn11380
func Fn11380(*base.Module, int64, int32, int64) int64
//go:linkname Fn11381 github.com/goccy/linuxwasm2go/p108.Fn11381
func Fn11381(*base.Module, int64)
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p83.Fn11389
func Fn11389(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p86.Fn11453
func Fn11453(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p113.Fn11507
func Fn11507(*base.Module, int64) int32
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
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11613 github.com/goccy/linuxwasm2go/p105.Fn11613
func Fn11613(*base.Module, int64, int32) int32
//go:linkname Fn11709 github.com/goccy/linuxwasm2go/p111.Fn11709
func Fn11709(*base.Module, int64, int32) int64
//go:linkname Fn11723 github.com/goccy/linuxwasm2go/p83.Fn11723
func Fn11723(*base.Module, int64, int64, int64)
//go:linkname Fn11759 github.com/goccy/linuxwasm2go/p105.Fn11759
func Fn11759(*base.Module, int64, int32)
//go:linkname Fn11770 github.com/goccy/linuxwasm2go/p60.Fn11770
func Fn11770(*base.Module, int64, int64) int32
//go:linkname Fn11794 github.com/goccy/linuxwasm2go/p71.Fn11794
func Fn11794(*base.Module, int64, int64, int64)
//go:linkname Fn11800 github.com/goccy/linuxwasm2go/p72.Fn11800
func Fn11800(*base.Module, int64)
//go:linkname Fn11813 github.com/goccy/linuxwasm2go/p96.Fn11813
func Fn11813(*base.Module, int64, int32, int32) int32
//go:linkname Fn11830 github.com/goccy/linuxwasm2go/p89.Fn11830
func Fn11830(*base.Module, int64, int32) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11881 github.com/goccy/linuxwasm2go/p101.Fn11881
func Fn11881(*base.Module, int64, int64, int64)
//go:linkname Fn11897 github.com/goccy/linuxwasm2go/p99.Fn11897
func Fn11897(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11901 github.com/goccy/linuxwasm2go/p111.Fn11901
func Fn11901(*base.Module, int64)
//go:linkname Fn12462 github.com/goccy/linuxwasm2go/p85.Fn12462
func Fn12462(*base.Module, int64)
//go:linkname Fn12529 github.com/goccy/linuxwasm2go/p34.Fn12529
func Fn12529(*base.Module, int64)
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12584 github.com/goccy/linuxwasm2go/p98.Fn12584
func Fn12584(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12591 github.com/goccy/linuxwasm2go/p79.Fn12591
func Fn12591(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12595 github.com/goccy/linuxwasm2go/p74.Fn12595
func Fn12595(*base.Module, int64, int64, int32, int64)
//go:linkname Fn12597 github.com/goccy/linuxwasm2go/p107.Fn12597
func Fn12597(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn12701 github.com/goccy/linuxwasm2go/p38.Fn12701
func Fn12701(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12702 github.com/goccy/linuxwasm2go/p97.Fn12702
func Fn12702(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12717 github.com/goccy/linuxwasm2go/p100.Fn12717
func Fn12717(*base.Module, int64, int64) int32
//go:linkname Fn12859 github.com/goccy/linuxwasm2go/p26.Fn12859
func Fn12859(*base.Module, int64, int64, int32) int32
//go:linkname Fn12862 github.com/goccy/linuxwasm2go/p71.Fn12862
func Fn12862(*base.Module, int64, int64, int64) int32
//go:linkname Fn12867 github.com/goccy/linuxwasm2go/p66.Fn12867
func Fn12867(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12919 github.com/goccy/linuxwasm2go/p107.Fn12919
func Fn12919(*base.Module, int64, int64, int64)
//go:linkname Fn12942 github.com/goccy/linuxwasm2go/p67.Fn12942
func Fn12942(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13510 github.com/goccy/linuxwasm2go/p42.Fn13510
func Fn13510(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14069 github.com/goccy/linuxwasm2go/p113.Fn14069
func Fn14069(*base.Module, int64, int32) int64
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14166 github.com/goccy/linuxwasm2go/p100.Fn14166
func Fn14166(*base.Module, int64, int64, int32) int32
//go:linkname Fn14259 github.com/goccy/linuxwasm2go/p87.Fn14259
func Fn14259(*base.Module, int32, int64, int64, int32, int64) int32
//go:linkname Fn14346 github.com/goccy/linuxwasm2go/p61.Fn14346
func Fn14346(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14443 github.com/goccy/linuxwasm2go/p97.Fn14443
func Fn14443(*base.Module, int64, int64)
//go:linkname Fn14487 github.com/goccy/linuxwasm2go/p68.Fn14487
func Fn14487(*base.Module, int64)
//go:linkname Fn14488 github.com/goccy/linuxwasm2go/p111.Fn14488
func Fn14488(*base.Module, int64, int32)
//go:linkname Fn14489 github.com/goccy/linuxwasm2go/p109.Fn14489
func Fn14489(*base.Module, int64)
//go:linkname Fn14491 github.com/goccy/linuxwasm2go/p64.Fn14491
func Fn14491(*base.Module, int64)
//go:linkname Fn14493 github.com/goccy/linuxwasm2go/p95.Fn14493
func Fn14493(*base.Module, int64)
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn14734 github.com/goccy/linuxwasm2go/p92.Fn14734
func Fn14734(*base.Module, int64, int64) int32
//go:linkname Fn15008 github.com/goccy/linuxwasm2go/p91.Fn15008
func Fn15008(*base.Module, int64, int32)
//go:linkname Fn15201 github.com/goccy/linuxwasm2go/p115.Fn15201
func Fn15201(*base.Module, int64) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15235 github.com/goccy/linuxwasm2go/p105.Fn15235
func Fn15235(*base.Module, int64)
//go:linkname Fn15236 github.com/goccy/linuxwasm2go/p71.Fn15236
func Fn15236(*base.Module, int64, int64)
//go:linkname Fn15238 github.com/goccy/linuxwasm2go/p97.Fn15238
func Fn15238(*base.Module, int64, int32)
//go:linkname Fn15242 github.com/goccy/linuxwasm2go/p80.Fn15242
func Fn15242(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15249 github.com/goccy/linuxwasm2go/p29.Fn15249
func Fn15249(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15333 github.com/goccy/linuxwasm2go/p65.Fn15333
func Fn15333(*base.Module, int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15728 github.com/goccy/linuxwasm2go/p93.Fn15728
func Fn15728(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p110.Fn15740
func Fn15740(*base.Module, int64)
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15783 github.com/goccy/linuxwasm2go/p78.Fn15783
func Fn15783(*base.Module, int64) int64
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p89.Fn15804
func Fn15804(*base.Module, int64, int64, int64) int32
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15820 github.com/goccy/linuxwasm2go/p92.Fn15820
func Fn15820(*base.Module, int64, int64)
//go:linkname Fn15821 github.com/goccy/linuxwasm2go/p104.Fn15821
func Fn15821(*base.Module, int64, int64)
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p68.Fn15871
func Fn15871(*base.Module, int64, int32, int64) int64
//go:linkname Fn15878 github.com/goccy/linuxwasm2go/p109.Fn15878
func Fn15878(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn15880 github.com/goccy/linuxwasm2go/p90.Fn15880
func Fn15880(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15896 github.com/goccy/linuxwasm2go/p112.Fn15896
func Fn15896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
//go:linkname Fn15935 github.com/goccy/linuxwasm2go/p109.Fn15935
func Fn15935(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn16962 github.com/goccy/linuxwasm2go/p55.Fn16962
func Fn16962(*base.Module, int64, int64, int64, int32)
