//go:build !(linux || darwin) || !arm64 && !amd64

package p88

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
//go:linkname Fn220 github.com/goccy/linuxwasm2go/p95.Fn220
func Fn220(*base.Module, int64)
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p104.Fn222
func Fn222(*base.Module, int64)
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn338 github.com/goccy/linuxwasm2go/p91.Fn338
func Fn338(*base.Module, int32, int64, int32)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn382 github.com/goccy/linuxwasm2go/p110.Fn382
func Fn382(*base.Module, int64)
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn433 github.com/goccy/linuxwasm2go/p113.Fn433
func Fn433(*base.Module, int64, int32) int32
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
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
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn696 github.com/goccy/linuxwasm2go/p110.Fn696
func Fn696(*base.Module, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn804 github.com/goccy/linuxwasm2go/p115.Fn804
func Fn804(*base.Module, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn901 github.com/goccy/linuxwasm2go/p101.Fn901
func Fn901(*base.Module, int64, int64, int32)
//go:linkname Fn903 github.com/goccy/linuxwasm2go/p107.Fn903
func Fn903(*base.Module, int64, int64, int32)
//go:linkname Fn905 github.com/goccy/linuxwasm2go/p103.Fn905
func Fn905(*base.Module, int64, int64)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn912 github.com/goccy/linuxwasm2go/p83.Fn912
func Fn912(*base.Module, int64, int32)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn940 github.com/goccy/linuxwasm2go/p102.Fn940
func Fn940(*base.Module, int64) int64
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p81.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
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
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p33.Fn1333
func Fn1333(*base.Module, int64, int32, int64) int32
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1343 github.com/goccy/linuxwasm2go/p106.Fn1343
func Fn1343(*base.Module, int64) int32
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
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
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1510 github.com/goccy/linuxwasm2go/p33.Fn1510
func Fn1510(*base.Module, int32, int64, int64) int32
//go:linkname Fn1570 github.com/goccy/linuxwasm2go/p111.Fn1570
func Fn1570(*base.Module, int64) int32
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p111.Fn1571
func Fn1571(*base.Module, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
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
//go:linkname Fn1747 github.com/goccy/linuxwasm2go/p110.Fn1747
func Fn1747(*base.Module, int32) int64
//go:linkname Fn1752 github.com/goccy/linuxwasm2go/p114.Fn1752
func Fn1752(*base.Module, int64)
//go:linkname Fn1758 github.com/goccy/linuxwasm2go/p113.Fn1758
func Fn1758(*base.Module, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p99.Fn1759
func Fn1759(*base.Module, int64, int32, int32)
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1789 github.com/goccy/linuxwasm2go/p94.Fn1789
func Fn1789(*base.Module, int64)
//go:linkname Fn1798 github.com/goccy/linuxwasm2go/p97.Fn1798
func Fn1798(*base.Module, int64)
//go:linkname Fn1806 github.com/goccy/linuxwasm2go/p104.Fn1806
func Fn1806(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p83.Fn1965
func Fn1965(*base.Module, int64, int64, int32) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p95.Fn2077
func Fn2077(*base.Module, int32, int64) int32
//go:linkname Fn2216 github.com/goccy/linuxwasm2go/p44.Fn2216
func Fn2216(*base.Module, int64)
//go:linkname Fn2293 github.com/goccy/linuxwasm2go/p77.Fn2293
func Fn2293(*base.Module, int64, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p112.Fn2348
func Fn2348(*base.Module, int64) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p109.Fn2400
func Fn2400(*base.Module, int64)
//go:linkname Fn2476 github.com/goccy/linuxwasm2go/p52.Fn2476
func Fn2476(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2518 github.com/goccy/linuxwasm2go/p101.Fn2518
func Fn2518(*base.Module, int64)
//go:linkname Fn2525 github.com/goccy/linuxwasm2go/p84.Fn2525
func Fn2525(*base.Module, int64, int32) int64
//go:linkname Fn2550 github.com/goccy/linuxwasm2go/p60.Fn2550
func Fn2550(*base.Module, int64, int64, int64) int64
//go:linkname Fn2589 github.com/goccy/linuxwasm2go/p69.Fn2589
func Fn2589(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2643 github.com/goccy/linuxwasm2go/p54.Fn2643
func Fn2643(*base.Module, int64, int64) int64
//go:linkname Fn2769 github.com/goccy/linuxwasm2go/p114.Fn2769
func Fn2769(*base.Module, int64) int64
//go:linkname Fn2779 github.com/goccy/linuxwasm2go/p105.Fn2779
func Fn2779(*base.Module, int64, int32, int64)
//go:linkname Fn2810 github.com/goccy/linuxwasm2go/p77.Fn2810
func Fn2810(*base.Module, int64) int32
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p65.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3009 github.com/goccy/linuxwasm2go/p100.Fn3009
func Fn3009(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3168 github.com/goccy/linuxwasm2go/p35.Fn3168
func Fn3168(*base.Module, int64)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p100.Fn3246
func Fn3246(*base.Module, int64, int64)
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p41.Fn3247
func Fn3247(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3254 github.com/goccy/linuxwasm2go/p92.Fn3254
func Fn3254(*base.Module, int64, int64)
//go:linkname Fn3262 github.com/goccy/linuxwasm2go/p45.Fn3262
func Fn3262(*base.Module, int64, int64, int32, int32, int32) int32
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
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3279 github.com/goccy/linuxwasm2go/p42.Fn3279
func Fn3279(*base.Module, int64, int64, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p50.Fn3519
func Fn3519(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3542 github.com/goccy/linuxwasm2go/p83.Fn3542
func Fn3542(*base.Module, int64, int64)
//go:linkname Fn3543 github.com/goccy/linuxwasm2go/p102.Fn3543
func Fn3543(*base.Module, int64)
//go:linkname Fn3544 github.com/goccy/linuxwasm2go/p109.Fn3544
func Fn3544(*base.Module, int64)
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3694 github.com/goccy/linuxwasm2go/p113.Fn3694
func Fn3694(*base.Module, int64, int64, int32) int64
//go:linkname Fn3702 github.com/goccy/linuxwasm2go/p75.Fn3702
func Fn3702(*base.Module, int64, int64, int64) int64
//go:linkname Fn3704 github.com/goccy/linuxwasm2go/p82.Fn3704
func Fn3704(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p46.Fn3724
func Fn3724(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3740 github.com/goccy/linuxwasm2go/p32.Fn3740
func Fn3740(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3814 github.com/goccy/linuxwasm2go/p80.Fn3814
func Fn3814(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p56.Fn3898
func Fn3898(*base.Module, int64, int32) int64
//go:linkname Fn3900 github.com/goccy/linuxwasm2go/p51.Fn3900
func Fn3900(*base.Module, int64, int64) int32
//go:linkname Fn3906 github.com/goccy/linuxwasm2go/p93.Fn3906
func Fn3906(*base.Module, int64) int32
//go:linkname Fn3907 github.com/goccy/linuxwasm2go/p101.Fn3907
func Fn3907(*base.Module, int64)
//go:linkname Fn3977 github.com/goccy/linuxwasm2go/p102.Fn3977
func Fn3977(*base.Module, int64)
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn3996 github.com/goccy/linuxwasm2go/p92.Fn3996
func Fn3996(*base.Module, int64, int64) int32
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p99.Fn4020
func Fn4020(*base.Module, int64, int64) int32
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p77.Fn4057
func Fn4057(*base.Module, int64, int64)
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p91.Fn4064
func Fn4064(*base.Module, int64, int64) int64
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p34.Fn4073
func Fn4073(*base.Module, int64, int64, int32)
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4096 github.com/goccy/linuxwasm2go/p102.Fn4096
func Fn4096(*base.Module, int64, int64)
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4115 github.com/goccy/linuxwasm2go/p100.Fn4115
func Fn4115(*base.Module, int64) int64
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4148 github.com/goccy/linuxwasm2go/p72.Fn4148
func Fn4148(*base.Module, int64, int64, int64) int32
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p52.Fn4151
func Fn4151(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p101.Fn4213
func Fn4213(*base.Module, int64) int32
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p104.Fn4216
func Fn4216(*base.Module, int64)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4254 github.com/goccy/linuxwasm2go/p65.Fn4254
func Fn4254(*base.Module, int32, int64, int32) int64
//go:linkname Fn4280 github.com/goccy/linuxwasm2go/p72.Fn4280
func Fn4280(*base.Module, int64, int64, int64) int32
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p39.Fn4281
func Fn4281(*base.Module, int64, int64) int32
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4342 github.com/goccy/linuxwasm2go/p72.Fn4342
func Fn4342(*base.Module, int64, int64, int64) int32
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p81.Fn4429
func Fn4429(*base.Module, int64, int64) int64
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4476 github.com/goccy/linuxwasm2go/p67.Fn4476
func Fn4476(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn4480 github.com/goccy/linuxwasm2go/p51.Fn4480
func Fn4480(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn4509 github.com/goccy/linuxwasm2go/p79.Fn4509
func Fn4509(*base.Module, int64, int64) int32
//go:linkname Fn4511 github.com/goccy/linuxwasm2go/p69.Fn4511
func Fn4511(*base.Module, int64, int64, int64) int32
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4589 github.com/goccy/linuxwasm2go/p112.Fn4589
func Fn4589(*base.Module, int64, int64, int32) int32
//go:linkname Fn4590 github.com/goccy/linuxwasm2go/p112.Fn4590
func Fn4590(*base.Module, int64, int64, int32) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4748 github.com/goccy/linuxwasm2go/p63.Fn4748
func Fn4748(*base.Module, int64)
//go:linkname Fn4750 github.com/goccy/linuxwasm2go/p73.Fn4750
func Fn4750(*base.Module, int64, int64)
//go:linkname Fn4753 github.com/goccy/linuxwasm2go/p103.Fn4753
func Fn4753(*base.Module, int64, int64)
//go:linkname Fn4978 github.com/goccy/linuxwasm2go/p83.Fn4978
func Fn4978(*base.Module, int64, int64, int64, int64, int32, int64) int64
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5471 github.com/goccy/linuxwasm2go/p108.Fn5471
func Fn5471(*base.Module, int64, int64) int32
//go:linkname Fn5629 github.com/goccy/linuxwasm2go/p67.Fn5629
func Fn5629(*base.Module, int64, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn5670 github.com/goccy/linuxwasm2go/p77.Fn5670
func Fn5670(*base.Module, int64, int32, int32, int64, int32)
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p89.Fn5958
func Fn5958(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6174 github.com/goccy/linuxwasm2go/p58.Fn6174
func Fn6174(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6257 github.com/goccy/linuxwasm2go/p67.Fn6257
func Fn6257(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6308 github.com/goccy/linuxwasm2go/p95.Fn6308
func Fn6308(*base.Module, int64, int64)
//go:linkname Fn6310 github.com/goccy/linuxwasm2go/p101.Fn6310
func Fn6310(*base.Module, int64, int64) int64
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p48.Fn6311
func Fn6311(*base.Module, int64, int64) int32
//go:linkname Fn6392 github.com/goccy/linuxwasm2go/p75.Fn6392
func Fn6392(*base.Module, int64, int32) int32
//go:linkname Fn6399 github.com/goccy/linuxwasm2go/p59.Fn6399
func Fn6399(*base.Module, int64, int64, int64) int64
//go:linkname Fn6413 github.com/goccy/linuxwasm2go/p50.Fn6413
func Fn6413(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p47.Fn6879
func Fn6879(*base.Module, int64) int32
//go:linkname Fn6904 github.com/goccy/linuxwasm2go/p87.Fn6904
func Fn6904(*base.Module, int64, int64)
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p83.Fn6986
func Fn6986(*base.Module, int64, int64) int64
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p103.Fn7019
func Fn7019(*base.Module, int64, int32) int64
//go:linkname Fn7042 github.com/goccy/linuxwasm2go/p23.Fn7042
func Fn7042(*base.Module, int64, int32) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7570 github.com/goccy/linuxwasm2go/p113.Fn7570
func Fn7570(*base.Module, int64, int64)
//go:linkname Fn7582 github.com/goccy/linuxwasm2go/p111.Fn7582
func Fn7582(*base.Module, int64, int64)
//go:linkname Fn7591 github.com/goccy/linuxwasm2go/p107.Fn7591
func Fn7591(*base.Module, int64, int32, int32) int32
//go:linkname Fn7594 github.com/goccy/linuxwasm2go/p112.Fn7594
func Fn7594(*base.Module, int64, int64)
//go:linkname Fn7623 github.com/goccy/linuxwasm2go/p111.Fn7623
func Fn7623(*base.Module, int64)
//go:linkname Fn7829 github.com/goccy/linuxwasm2go/p97.Fn7829
func Fn7829(*base.Module, int64)
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p77.Fn7830
func Fn7830(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7977 github.com/goccy/linuxwasm2go/p58.Fn7977
func Fn7977(*base.Module, int64, int64, int32) int32
//go:linkname Fn7979 github.com/goccy/linuxwasm2go/p56.Fn7979
func Fn7979(*base.Module, int64, int64, int32) int32
//go:linkname Fn7980 github.com/goccy/linuxwasm2go/p69.Fn7980
func Fn7980(*base.Module, int64, int64, int64) int32
//go:linkname Fn8002 github.com/goccy/linuxwasm2go/p71.Fn8002
func Fn8002(*base.Module, int64, int32)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p91.Fn8004
func Fn8004(*base.Module, int64) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p75.Fn8005
func Fn8005(*base.Module, int64, int64)
//go:linkname Fn8007 github.com/goccy/linuxwasm2go/p98.Fn8007
func Fn8007(*base.Module, int64)
//go:linkname Fn8046 github.com/goccy/linuxwasm2go/p105.Fn8046
func Fn8046(*base.Module, int64)
//go:linkname Fn8070 github.com/goccy/linuxwasm2go/p111.Fn8070
func Fn8070(*base.Module, int64)
//go:linkname Fn8146 github.com/goccy/linuxwasm2go/p102.Fn8146
func Fn8146(*base.Module, int64, int32)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8223 github.com/goccy/linuxwasm2go/p107.Fn8223
func Fn8223(*base.Module, int64, int32, int32)
//go:linkname Fn8258 github.com/goccy/linuxwasm2go/p112.Fn8258
func Fn8258(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8273 github.com/goccy/linuxwasm2go/p101.Fn8273
func Fn8273(*base.Module, int64, int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p60.Fn8299
func Fn8299(*base.Module, int64, int64) int32
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8342 github.com/goccy/linuxwasm2go/p52.Fn8342
func Fn8342(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8480 github.com/goccy/linuxwasm2go/p85.Fn8480
func Fn8480(*base.Module, int64, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8481 github.com/goccy/linuxwasm2go/p87.Fn8481
func Fn8481(*base.Module, int64) int32
//go:linkname Fn8571 github.com/goccy/linuxwasm2go/p78.Fn8571
func Fn8571(*base.Module, int64) int32
//go:linkname Fn8572 github.com/goccy/linuxwasm2go/p113.Fn8572
func Fn8572(*base.Module, int64)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8963 github.com/goccy/linuxwasm2go/p84.Fn8963
func Fn8963(*base.Module, int64, int64) int64
//go:linkname Fn9131 github.com/goccy/linuxwasm2go/p113.Fn9131
func Fn9131(*base.Module, int64)
//go:linkname Fn9158 github.com/goccy/linuxwasm2go/p97.Fn9158
func Fn9158(*base.Module, int64)
//go:linkname Fn9166 github.com/goccy/linuxwasm2go/p70.Fn9166
func Fn9166(*base.Module, int64, int64, int64) int32
//go:linkname Fn9167 github.com/goccy/linuxwasm2go/p61.Fn9167
func Fn9167(*base.Module, int64)
//go:linkname Fn9173 github.com/goccy/linuxwasm2go/p107.Fn9173
func Fn9173(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9411 github.com/goccy/linuxwasm2go/p70.Fn9411
func Fn9411(*base.Module, int64) int32
//go:linkname Fn9459 github.com/goccy/linuxwasm2go/p114.Fn9459
func Fn9459(*base.Module) int64
//go:linkname Fn9460 github.com/goccy/linuxwasm2go/p107.Fn9460
func Fn9460(*base.Module, int64, int64)
//go:linkname Fn9463 github.com/goccy/linuxwasm2go/p110.Fn9463
func Fn9463(*base.Module, int64)
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9566 github.com/goccy/linuxwasm2go/p100.Fn9566
func Fn9566(*base.Module, int64)
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9724 github.com/goccy/linuxwasm2go/p31.Fn9724
func Fn9724(*base.Module, int64) int64
//go:linkname Fn9944 github.com/goccy/linuxwasm2go/p112.Fn9944
func Fn9944(*base.Module, int64) int32
//go:linkname Fn9945 github.com/goccy/linuxwasm2go/p112.Fn9945
func Fn9945(*base.Module, int64)
//go:linkname Fn9946 github.com/goccy/linuxwasm2go/p93.Fn9946
func Fn9946(*base.Module, int64, int32) int64
//go:linkname Fn9948 github.com/goccy/linuxwasm2go/p109.Fn9948
func Fn9948(*base.Module, int64, int64)
//go:linkname Fn9966 github.com/goccy/linuxwasm2go/p103.Fn9966
func Fn9966(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9974 github.com/goccy/linuxwasm2go/p94.Fn9974
func Fn9974(*base.Module, int64) int32
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn9996 github.com/goccy/linuxwasm2go/p83.Fn9996
func Fn9996(*base.Module, int64) int64
//go:linkname Fn10017 github.com/goccy/linuxwasm2go/p85.Fn10017
func Fn10017(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn10165 github.com/goccy/linuxwasm2go/p33.Fn10165
func Fn10165(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn10177 github.com/goccy/linuxwasm2go/p63.Fn10177
func Fn10177(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn10208 github.com/goccy/linuxwasm2go/p70.Fn10208
func Fn10208(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn10318 github.com/goccy/linuxwasm2go/p92.Fn10318
func Fn10318(*base.Module, int64, int64)
//go:linkname Fn10322 github.com/goccy/linuxwasm2go/p96.Fn10322
func Fn10322(*base.Module, int64, int64, int32) int32
//go:linkname Fn10333 github.com/goccy/linuxwasm2go/p110.Fn10333
func Fn10333(*base.Module, int32, int32) int64
//go:linkname Fn10334 github.com/goccy/linuxwasm2go/p112.Fn10334
func Fn10334(*base.Module, int64)
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p105.Fn10337
func Fn10337(*base.Module, int64)
//go:linkname Fn10359 github.com/goccy/linuxwasm2go/p54.Fn10359
func Fn10359(*base.Module, int64, int32, int32) int32
//go:linkname Fn10535 github.com/goccy/linuxwasm2go/p96.Fn10535
func Fn10535(*base.Module, int64)
//go:linkname Fn11159 github.com/goccy/linuxwasm2go/p101.Fn11159
func Fn11159(*base.Module, int64)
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
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11536 github.com/goccy/linuxwasm2go/p80.Fn11536
func Fn11536(*base.Module, int64, int64)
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
//go:linkname Fn11561 github.com/goccy/linuxwasm2go/p52.Fn11561
func Fn11561(*base.Module, int64, int32) int64
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11565 github.com/goccy/linuxwasm2go/p58.Fn11565
func Fn11565(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11723 github.com/goccy/linuxwasm2go/p83.Fn11723
func Fn11723(*base.Module, int64, int64, int64)
//go:linkname Fn11756 github.com/goccy/linuxwasm2go/p107.Fn11756
func Fn11756(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11910 github.com/goccy/linuxwasm2go/p111.Fn11910
func Fn11910(*base.Module, int64)
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p77.Fn11912
func Fn11912(*base.Module, int64)
//go:linkname Fn11917 github.com/goccy/linuxwasm2go/p91.Fn11917
func Fn11917(*base.Module, int64, int64, int64) int64
//go:linkname Fn11925 github.com/goccy/linuxwasm2go/p103.Fn11925
func Fn11925(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11929 github.com/goccy/linuxwasm2go/p37.Fn11929
func Fn11929(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12529 github.com/goccy/linuxwasm2go/p34.Fn12529
func Fn12529(*base.Module, int64)
//go:linkname Fn12681 github.com/goccy/linuxwasm2go/p113.Fn12681
func Fn12681(*base.Module, int64)
//go:linkname Fn12815 github.com/goccy/linuxwasm2go/p49.Fn12815
func Fn12815(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13420 github.com/goccy/linuxwasm2go/p58.Fn13420
func Fn13420(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13489 github.com/goccy/linuxwasm2go/p45.Fn13489
func Fn13489(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13637 github.com/goccy/linuxwasm2go/p78.Fn13637
func Fn13637(*base.Module, int64)
//go:linkname Fn13651 github.com/goccy/linuxwasm2go/p93.Fn13651
func Fn13651(*base.Module, int64)
//go:linkname Fn13695 github.com/goccy/linuxwasm2go/p53.Fn13695
func Fn13695(*base.Module, int64)
//go:linkname Fn13709 github.com/goccy/linuxwasm2go/p96.Fn13709
func Fn13709(*base.Module, int64, int32, int32) int32
//go:linkname Fn13779 github.com/goccy/linuxwasm2go/p113.Fn13779
func Fn13779(*base.Module, int64, int32)
//go:linkname Fn13824 github.com/goccy/linuxwasm2go/p76.Fn13824
func Fn13824(*base.Module, int64, int32) int32
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p31.Fn13925
func Fn13925(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn14699 github.com/goccy/linuxwasm2go/p104.Fn14699
func Fn14699(*base.Module, int64, int32) int32
//go:linkname Fn14729 github.com/goccy/linuxwasm2go/p66.Fn14729
func Fn14729(*base.Module, int64, int64) int32
//go:linkname Fn14980 github.com/goccy/linuxwasm2go/p113.Fn14980
func Fn14980(*base.Module, int64, int64, int32)
//go:linkname Fn14981 github.com/goccy/linuxwasm2go/p72.Fn14981
func Fn14981(*base.Module, int64) int32
//go:linkname Fn14999 github.com/goccy/linuxwasm2go/p109.Fn14999
func Fn14999(*base.Module, int64) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15249 github.com/goccy/linuxwasm2go/p29.Fn15249
func Fn15249(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15339 github.com/goccy/linuxwasm2go/p80.Fn15339
func Fn15339(*base.Module, int64, int64, int64, int32)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15373 github.com/goccy/linuxwasm2go/p103.Fn15373
func Fn15373(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15393 github.com/goccy/linuxwasm2go/p77.Fn15393
func Fn15393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15394 github.com/goccy/linuxwasm2go/p103.Fn15394
func Fn15394(*base.Module, int64, int32, int64) int32
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15427 github.com/goccy/linuxwasm2go/p87.Fn15427
func Fn15427(*base.Module, int64, int32) int32
//go:linkname Fn15428 github.com/goccy/linuxwasm2go/p54.Fn15428
func Fn15428(*base.Module, int64, int32) int32
//go:linkname Fn15429 github.com/goccy/linuxwasm2go/p99.Fn15429
func Fn15429(*base.Module, int64, int32) int32
//go:linkname Fn15438 github.com/goccy/linuxwasm2go/p68.Fn15438
func Fn15438(*base.Module, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15718 github.com/goccy/linuxwasm2go/p115.Fn15718
func Fn15718(*base.Module, int64)
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15799 github.com/goccy/linuxwasm2go/p70.Fn15799
func Fn15799(*base.Module, int64, int64)
//go:linkname Fn15800 github.com/goccy/linuxwasm2go/p29.Fn15800
func Fn15800(*base.Module, int64, int64) int32
//go:linkname Fn15813 github.com/goccy/linuxwasm2go/p62.Fn15813
func Fn15813(*base.Module, int64, int32)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15837 github.com/goccy/linuxwasm2go/p79.Fn15837
func Fn15837(*base.Module, int64, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15845 github.com/goccy/linuxwasm2go/p70.Fn15845
func Fn15845(*base.Module, int64, int64, int64) int64
//go:linkname Fn15850 github.com/goccy/linuxwasm2go/p64.Fn15850
func Fn15850(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p68.Fn15871
func Fn15871(*base.Module, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15912 github.com/goccy/linuxwasm2go/p91.Fn15912
func Fn15912(*base.Module, int64)
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
//go:linkname Fn15923 github.com/goccy/linuxwasm2go/p106.Fn15923
func Fn15923(*base.Module, int64, int64) int64
//go:linkname Fn15927 github.com/goccy/linuxwasm2go/p71.Fn15927
func Fn15927(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
