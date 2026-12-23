//go:build !(linux || darwin) || !arm64 && !amd64

package p105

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
//go:linkname Fn211 github.com/goccy/linuxwasm2go/p34.Fn211
func Fn211(*base.Module, int32)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn214 github.com/goccy/linuxwasm2go/p114.Fn214
func Fn214(*base.Module, int64, int64) int64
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
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p112.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn292 github.com/goccy/linuxwasm2go/p113.Fn292
func Fn292(*base.Module, int64) int64
//go:linkname Fn295 github.com/goccy/linuxwasm2go/p44.Fn295
func Fn295(*base.Module, int64) int32
//go:linkname Fn310 github.com/goccy/linuxwasm2go/p113.Fn310
func Fn310(*base.Module, int64) int64
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn318 github.com/goccy/linuxwasm2go/p114.Fn318
func Fn318(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p80.Fn359
func Fn359(*base.Module, int64) int64
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn396 github.com/goccy/linuxwasm2go/p82.Fn396
func Fn396(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn458 github.com/goccy/linuxwasm2go/p111.Fn458
func Fn458(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn464 github.com/goccy/linuxwasm2go/p101.Fn464
func Fn464(*base.Module, int32, int64, int64) int32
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
//go:linkname Fn635 github.com/goccy/linuxwasm2go/p66.Fn635
func Fn635(*base.Module, int64) int32
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn690 github.com/goccy/linuxwasm2go/p111.Fn690
func Fn690(*base.Module, int32) int64
//go:linkname Fn692 github.com/goccy/linuxwasm2go/p111.Fn692
func Fn692(*base.Module, int64, int32) int64
//go:linkname Fn697 github.com/goccy/linuxwasm2go/p106.Fn697
func Fn697(*base.Module, int64, int32, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p114.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn798 github.com/goccy/linuxwasm2go/p110.Fn798
func Fn798(*base.Module, int64)
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p110.Fn799
func Fn799(*base.Module, int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p80.Fn867
func Fn867(*base.Module, int64, int32) int64
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn870 github.com/goccy/linuxwasm2go/p107.Fn870
func Fn870(*base.Module, int64, int32)
//go:linkname Fn873 github.com/goccy/linuxwasm2go/p110.Fn873
func Fn873(*base.Module, int64)
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn905 github.com/goccy/linuxwasm2go/p103.Fn905
func Fn905(*base.Module, int64, int64)
//go:linkname Fn906 github.com/goccy/linuxwasm2go/p82.Fn906
func Fn906(*base.Module, int64, int32) int64
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn920 github.com/goccy/linuxwasm2go/p97.Fn920
func Fn920(*base.Module, int64, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1025 github.com/goccy/linuxwasm2go/p29.Fn1025
func Fn1025(*base.Module, int64, int64, int32)
//go:linkname Fn1026 github.com/goccy/linuxwasm2go/p86.Fn1026
func Fn1026(*base.Module, int64, int64)
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p70.Fn1027
func Fn1027(*base.Module, int64)
//go:linkname Fn1038 github.com/goccy/linuxwasm2go/p68.Fn1038
func Fn1038(*base.Module, int64)
//go:linkname Fn1174 github.com/goccy/linuxwasm2go/p24.Fn1174
func Fn1174(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1202 github.com/goccy/linuxwasm2go/p109.Fn1202
func Fn1202(*base.Module, int64)
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p111.Fn1215
func Fn1215(*base.Module, int64)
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
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1237 github.com/goccy/linuxwasm2go/p110.Fn1237
func Fn1237(*base.Module, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p66.Fn1289
func Fn1289(*base.Module, int64) int32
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
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
//go:linkname Fn1336 github.com/goccy/linuxwasm2go/p90.Fn1336
func Fn1336(*base.Module)
//go:linkname Fn1337 github.com/goccy/linuxwasm2go/p113.Fn1337
func Fn1337(*base.Module) int32
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p102.Fn1338
func Fn1338(*base.Module)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p113.Fn1347
func Fn1347(*base.Module, int64) int32
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1352 github.com/goccy/linuxwasm2go/p109.Fn1352
func Fn1352(*base.Module, int64)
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
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p86.Fn1419
func Fn1419(*base.Module, int64)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p58.Fn1421
func Fn1421(*base.Module, int32, int64, int64) int32
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p112.Fn1452
func Fn1452(*base.Module)
//go:linkname Fn1453 github.com/goccy/linuxwasm2go/p112.Fn1453
func Fn1453(*base.Module)
//go:linkname Fn1482 github.com/goccy/linuxwasm2go/p113.Fn1482
func Fn1482(*base.Module, int64, int64, int64) int32
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p97.Fn1502
func Fn1502(*base.Module, int32, int64) int32
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p59.Fn1507
func Fn1507(*base.Module, int32, int64)
//go:linkname Fn1510 github.com/goccy/linuxwasm2go/p33.Fn1510
func Fn1510(*base.Module, int32, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p111.Fn1571
func Fn1571(*base.Module, int64, int32)
//go:linkname Fn1574 github.com/goccy/linuxwasm2go/p81.Fn1574
func Fn1574(*base.Module, int64)
//go:linkname Fn1586 github.com/goccy/linuxwasm2go/p96.Fn1586
func Fn1586(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p78.Fn1596
func Fn1596(*base.Module)
//go:linkname Fn1682 github.com/goccy/linuxwasm2go/p114.Fn1682
func Fn1682(*base.Module, int64) int64
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p115.Fn1706
func Fn1706(*base.Module, int64) int64
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p89.Fn1762
func Fn1762(*base.Module, int64, int32) int32
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p83.Fn1965
func Fn1965(*base.Module, int64, int64, int32) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2005 github.com/goccy/linuxwasm2go/p66.Fn2005
func Fn2005(*base.Module, int64) int32
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2138 github.com/goccy/linuxwasm2go/p64.Fn2138
func Fn2138(*base.Module, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2408 github.com/goccy/linuxwasm2go/p111.Fn2408
func Fn2408(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2501 github.com/goccy/linuxwasm2go/p63.Fn2501
func Fn2501(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2609 github.com/goccy/linuxwasm2go/p100.Fn2609
func Fn2609(*base.Module, int64, int64)
//go:linkname Fn2610 github.com/goccy/linuxwasm2go/p114.Fn2610
func Fn2610(*base.Module)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2746 github.com/goccy/linuxwasm2go/p112.Fn2746
func Fn2746(*base.Module, int64, int64) int64
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2868 github.com/goccy/linuxwasm2go/p44.Fn2868
func Fn2868(*base.Module, int64) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p37.Fn2948
func Fn2948(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn2949 github.com/goccy/linuxwasm2go/p90.Fn2949
func Fn2949(*base.Module, int64, int64, int32) int32
//go:linkname Fn2951 github.com/goccy/linuxwasm2go/p72.Fn2951
func Fn2951(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn2974 github.com/goccy/linuxwasm2go/p25.Fn2974
func Fn2974(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p65.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn2987 github.com/goccy/linuxwasm2go/p97.Fn2987
func Fn2987(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p113.Fn3007
func Fn3007(*base.Module)
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3025 github.com/goccy/linuxwasm2go/p22.Fn3025
func Fn3025(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3027 github.com/goccy/linuxwasm2go/p71.Fn3027
func Fn3027(*base.Module, int64, int64, int64) int64
//go:linkname Fn3028 github.com/goccy/linuxwasm2go/p91.Fn3028
func Fn3028(*base.Module, int64, int64, int64) int64
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p112.Fn3029
func Fn3029(*base.Module, int64, int64, int64) int64
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p67.Fn3051
func Fn3051(*base.Module, int64)
//go:linkname Fn3063 github.com/goccy/linuxwasm2go/p49.Fn3063
func Fn3063(*base.Module, int64) int32
//go:linkname Fn3074 github.com/goccy/linuxwasm2go/p114.Fn3074
func Fn3074(*base.Module, int64, int64, int64) int64
//go:linkname Fn3115 github.com/goccy/linuxwasm2go/p72.Fn3115
func Fn3115(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3130 github.com/goccy/linuxwasm2go/p57.Fn3130
func Fn3130(*base.Module, int64, int64) int32
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p109.Fn3189
func Fn3189(*base.Module, int64, int32)
//go:linkname Fn3196 github.com/goccy/linuxwasm2go/p102.Fn3196
func Fn3196(*base.Module)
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
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p60.Fn3616
func Fn3616(*base.Module, int64, int64)
//go:linkname Fn3618 github.com/goccy/linuxwasm2go/p104.Fn3618
func Fn3618(*base.Module, int64)
//go:linkname Fn3672 github.com/goccy/linuxwasm2go/p109.Fn3672
func Fn3672(*base.Module, int64, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3748 github.com/goccy/linuxwasm2go/p96.Fn3748
func Fn3748(*base.Module, int64)
//go:linkname Fn3788 github.com/goccy/linuxwasm2go/p87.Fn3788
func Fn3788(*base.Module, int64) int32
//go:linkname Fn3886 github.com/goccy/linuxwasm2go/p80.Fn3886
func Fn3886(*base.Module, int64, int64, int32) int32
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p79.Fn3954
func Fn3954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3957 github.com/goccy/linuxwasm2go/p70.Fn3957
func Fn3957(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p94.Fn4021
func Fn4021(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4060 github.com/goccy/linuxwasm2go/p81.Fn4060
func Fn4060(*base.Module, int64) int64
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4102 github.com/goccy/linuxwasm2go/p111.Fn4102
func Fn4102(*base.Module) int32
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4147 github.com/goccy/linuxwasm2go/p108.Fn4147
func Fn4147(*base.Module, int64, int64) int32
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p52.Fn4151
func Fn4151(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p101.Fn4213
func Fn4213(*base.Module, int64) int32
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p104.Fn4216
func Fn4216(*base.Module, int64)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4227 github.com/goccy/linuxwasm2go/p72.Fn4227
func Fn4227(*base.Module, int64) int64
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4297 github.com/goccy/linuxwasm2go/p115.Fn4297
func Fn4297(*base.Module, int64) int64
//go:linkname Fn4324 github.com/goccy/linuxwasm2go/p98.Fn4324
func Fn4324(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4396 github.com/goccy/linuxwasm2go/p112.Fn4396
func Fn4396(*base.Module, int64, int64)
//go:linkname Fn4409 github.com/goccy/linuxwasm2go/p82.Fn4409
func Fn4409(*base.Module, int64, int64, int64) int32
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p82.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4512 github.com/goccy/linuxwasm2go/p88.Fn4512
func Fn4512(*base.Module, int64, int64, int32) int64
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4549 github.com/goccy/linuxwasm2go/p83.Fn4549
func Fn4549(*base.Module, int64, int64) int32
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p74.Fn4555
func Fn4555(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p77.Fn4556
func Fn4556(*base.Module, int64)
//go:linkname Fn4559 github.com/goccy/linuxwasm2go/p114.Fn4559
func Fn4559(*base.Module, int64, int64) int32
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p112.Fn4588
func Fn4588(*base.Module, int64, int64, int32) int32
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p115.Fn4701
func Fn4701(*base.Module, int64) int32
//go:linkname Fn4975 github.com/goccy/linuxwasm2go/p42.Fn4975
func Fn4975(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p113.Fn5016
func Fn5016(*base.Module, int64, int64, int64) int32
//go:linkname Fn5026 github.com/goccy/linuxwasm2go/p101.Fn5026
func Fn5026(*base.Module, int64, int64, int64) int32
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p106.Fn5036
func Fn5036(*base.Module, int64, int64) int32
//go:linkname Fn5038 github.com/goccy/linuxwasm2go/p74.Fn5038
func Fn5038(*base.Module, int64, int64) int32
//go:linkname Fn5073 github.com/goccy/linuxwasm2go/p65.Fn5073
func Fn5073(*base.Module, int64)
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5340 github.com/goccy/linuxwasm2go/p70.Fn5340
func Fn5340(*base.Module, int64)
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5422 github.com/goccy/linuxwasm2go/p111.Fn5422
func Fn5422(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5443 github.com/goccy/linuxwasm2go/p66.Fn5443
func Fn5443(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5470 github.com/goccy/linuxwasm2go/p101.Fn5470
func Fn5470(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn5494 github.com/goccy/linuxwasm2go/p94.Fn5494
func Fn5494(*base.Module, int64, int64, int64) int32
//go:linkname Fn5495 github.com/goccy/linuxwasm2go/p114.Fn5495
func Fn5495(*base.Module, int64, int64)
//go:linkname Fn5502 github.com/goccy/linuxwasm2go/p103.Fn5502
func Fn5502(*base.Module, int64, int64)
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5838 github.com/goccy/linuxwasm2go/p48.Fn5838
func Fn5838(*base.Module, int64)
//go:linkname Fn6098 github.com/goccy/linuxwasm2go/p33.Fn6098
func Fn6098(*base.Module, int64, int64) int32
//go:linkname Fn6101 github.com/goccy/linuxwasm2go/p82.Fn6101
func Fn6101(*base.Module, int64)
//go:linkname Fn6102 github.com/goccy/linuxwasm2go/p101.Fn6102
func Fn6102(*base.Module, int64, int32, int32) int32
//go:linkname Fn6132 github.com/goccy/linuxwasm2go/p101.Fn6132
func Fn6132(*base.Module, int64, int32)
//go:linkname Fn6144 github.com/goccy/linuxwasm2go/p69.Fn6144
func Fn6144(*base.Module, int64, int32) int32
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p97.Fn6551
func Fn6551(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6665 github.com/goccy/linuxwasm2go/p90.Fn6665
func Fn6665(*base.Module, int64, int64)
//go:linkname Fn6675 github.com/goccy/linuxwasm2go/p78.Fn6675
func Fn6675(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6704 github.com/goccy/linuxwasm2go/p81.Fn6704
func Fn6704(*base.Module, int64, int64, int64, int64, int64, int32, int32, int64) int32
//go:linkname Fn6729 github.com/goccy/linuxwasm2go/p71.Fn6729
func Fn6729(*base.Module, int64)
//go:linkname Fn6811 github.com/goccy/linuxwasm2go/p103.Fn6811
func Fn6811(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn6862 github.com/goccy/linuxwasm2go/p98.Fn6862
func Fn6862(*base.Module, int64, int32, int32) int32
//go:linkname Fn6874 github.com/goccy/linuxwasm2go/p86.Fn6874
func Fn6874(*base.Module, int64, int64, int32) int64
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p47.Fn6879
func Fn6879(*base.Module, int64) int32
//go:linkname Fn6889 github.com/goccy/linuxwasm2go/p114.Fn6889
func Fn6889(*base.Module, int64) int64
//go:linkname Fn6899 github.com/goccy/linuxwasm2go/p114.Fn6899
func Fn6899(*base.Module, int64) int64
//go:linkname Fn6904 github.com/goccy/linuxwasm2go/p87.Fn6904
func Fn6904(*base.Module, int64, int64)
//go:linkname Fn6937 github.com/goccy/linuxwasm2go/p104.Fn6937
func Fn6937(*base.Module, int64, int64) int32
//go:linkname Fn6943 github.com/goccy/linuxwasm2go/p71.Fn6943
func Fn6943(*base.Module, int64)
//go:linkname Fn6959 github.com/goccy/linuxwasm2go/p114.Fn6959
func Fn6959(*base.Module, int64) int32
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p83.Fn6986
func Fn6986(*base.Module, int64, int64) int64
//go:linkname Fn7001 github.com/goccy/linuxwasm2go/p70.Fn7001
func Fn7001(*base.Module, int64, int32) int32
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p98.Fn7013
func Fn7013(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7016 github.com/goccy/linuxwasm2go/p52.Fn7016
func Fn7016(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p103.Fn7019
func Fn7019(*base.Module, int64, int32) int64
//go:linkname Fn7042 github.com/goccy/linuxwasm2go/p23.Fn7042
func Fn7042(*base.Module, int64, int32) int32
//go:linkname Fn7045 github.com/goccy/linuxwasm2go/p115.Fn7045
func Fn7045(*base.Module, int64) int32
//go:linkname Fn7057 github.com/goccy/linuxwasm2go/p70.Fn7057
func Fn7057(*base.Module, int64)
//go:linkname Fn7259 github.com/goccy/linuxwasm2go/p99.Fn7259
func Fn7259(*base.Module, int32) int64
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p77.Fn7459
func Fn7459(*base.Module, int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7544 github.com/goccy/linuxwasm2go/p112.Fn7544
func Fn7544(*base.Module, int64) int32
//go:linkname Fn7553 github.com/goccy/linuxwasm2go/p110.Fn7553
func Fn7553(*base.Module, int64, int64, int64) int32
//go:linkname Fn7557 github.com/goccy/linuxwasm2go/p112.Fn7557
func Fn7557(*base.Module, int64, int64, int32) int32
//go:linkname Fn7570 github.com/goccy/linuxwasm2go/p113.Fn7570
func Fn7570(*base.Module, int64, int64)
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p115.Fn7746
func Fn7746(*base.Module, int64) int64
//go:linkname Fn7771 github.com/goccy/linuxwasm2go/p80.Fn7771
func Fn7771(*base.Module, int32, int32, int64, int64) int64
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
//go:linkname Fn8000 github.com/goccy/linuxwasm2go/p85.Fn8000
func Fn8000(*base.Module, int64)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p91.Fn8004
func Fn8004(*base.Module, int64) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p75.Fn8005
func Fn8005(*base.Module, int64, int64)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p24.Fn8215
func Fn8215(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8236 github.com/goccy/linuxwasm2go/p52.Fn8236
func Fn8236(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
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
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p110.Fn8314
func Fn8314(*base.Module, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8327 github.com/goccy/linuxwasm2go/p64.Fn8327
func Fn8327(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8328 github.com/goccy/linuxwasm2go/p60.Fn8328
func Fn8328(*base.Module, int64, int64, int32) int32
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8445 github.com/goccy/linuxwasm2go/p114.Fn8445
func Fn8445(*base.Module, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8471 github.com/goccy/linuxwasm2go/p98.Fn8471
func Fn8471(*base.Module, int64, int32, int32) int32
//go:linkname Fn8503 github.com/goccy/linuxwasm2go/p49.Fn8503
func Fn8503(*base.Module, int64, int64) int32
//go:linkname Fn8600 github.com/goccy/linuxwasm2go/p112.Fn8600
func Fn8600(*base.Module, int64)
//go:linkname Fn8673 github.com/goccy/linuxwasm2go/p110.Fn8673
func Fn8673(*base.Module, int64) int32
//go:linkname Fn8705 github.com/goccy/linuxwasm2go/p114.Fn8705
func Fn8705(*base.Module, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p92.Fn8760
func Fn8760(*base.Module, int32, int32)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8963 github.com/goccy/linuxwasm2go/p84.Fn8963
func Fn8963(*base.Module, int64, int64) int64
//go:linkname Fn9016 github.com/goccy/linuxwasm2go/p114.Fn9016
func Fn9016(*base.Module, int64, int64)
//go:linkname Fn9061 github.com/goccy/linuxwasm2go/p22.Fn9061
func Fn9061(*base.Module, int64, int64) int32
//go:linkname Fn9135 github.com/goccy/linuxwasm2go/p81.Fn9135
func Fn9135(*base.Module, int64, int64, int64) int64
//go:linkname Fn9167 github.com/goccy/linuxwasm2go/p61.Fn9167
func Fn9167(*base.Module, int64)
//go:linkname Fn9188 github.com/goccy/linuxwasm2go/p101.Fn9188
func Fn9188(*base.Module, int64) int32
//go:linkname Fn9191 github.com/goccy/linuxwasm2go/p111.Fn9191
func Fn9191(*base.Module, int64, int64)
//go:linkname Fn9192 github.com/goccy/linuxwasm2go/p67.Fn9192
func Fn9192(*base.Module, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9200 github.com/goccy/linuxwasm2go/p110.Fn9200
func Fn9200(*base.Module, int64) int64
//go:linkname Fn9231 github.com/goccy/linuxwasm2go/p86.Fn9231
func Fn9231(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9346 github.com/goccy/linuxwasm2go/p113.Fn9346
func Fn9346(*base.Module, int64, int64)
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p71.Fn9353
func Fn9353(*base.Module, int64)
//go:linkname Fn9368 github.com/goccy/linuxwasm2go/p40.Fn9368
func Fn9368(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn9411 github.com/goccy/linuxwasm2go/p70.Fn9411
func Fn9411(*base.Module, int64) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9604 github.com/goccy/linuxwasm2go/p113.Fn9604
func Fn9604(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9655 github.com/goccy/linuxwasm2go/p104.Fn9655
func Fn9655(*base.Module, int64, int32)
//go:linkname Fn9677 github.com/goccy/linuxwasm2go/p15.Fn9677
func Fn9677(*base.Module, int64) int32
//go:linkname Fn9678 github.com/goccy/linuxwasm2go/p15.Fn9678
func Fn9678(*base.Module, int64)
//go:linkname Fn9754 github.com/goccy/linuxwasm2go/p79.Fn9754
func Fn9754(*base.Module, int64, int64, int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10012 github.com/goccy/linuxwasm2go/p109.Fn10012
func Fn10012(*base.Module, int64)
//go:linkname Fn10109 github.com/goccy/linuxwasm2go/p92.Fn10109
func Fn10109(*base.Module, int64, int64) int32
//go:linkname Fn10265 github.com/goccy/linuxwasm2go/p114.Fn10265
func Fn10265(*base.Module, int64)
//go:linkname Fn10266 github.com/goccy/linuxwasm2go/p114.Fn10266
func Fn10266(*base.Module, int64) int64
//go:linkname Fn10317 github.com/goccy/linuxwasm2go/p95.Fn10317
func Fn10317(*base.Module, int64, int64, int32) int32
//go:linkname Fn10320 github.com/goccy/linuxwasm2go/p113.Fn10320
func Fn10320(*base.Module, int64, int64)
//go:linkname Fn10334 github.com/goccy/linuxwasm2go/p112.Fn10334
func Fn10334(*base.Module, int64)
//go:linkname Fn10665 github.com/goccy/linuxwasm2go/p52.Fn10665
func Fn10665(*base.Module, int64, int32, int32, int32)
//go:linkname Fn11209 github.com/goccy/linuxwasm2go/p102.Fn11209
func Fn11209(*base.Module, int64) int32
//go:linkname Fn11224 github.com/goccy/linuxwasm2go/p103.Fn11224
func Fn11224(*base.Module, int64, int64) int32
//go:linkname Fn11225 github.com/goccy/linuxwasm2go/p108.Fn11225
func Fn11225(*base.Module, int64, int64, int32) int32
//go:linkname Fn11226 github.com/goccy/linuxwasm2go/p59.Fn11226
func Fn11226(*base.Module, int64, int64) int32
//go:linkname Fn11267 github.com/goccy/linuxwasm2go/p63.Fn11267
func Fn11267(*base.Module, int64, int64)
//go:linkname Fn11291 github.com/goccy/linuxwasm2go/p44.Fn11291
func Fn11291(*base.Module, int64, int64, int32, int64, int32) int64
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
//go:linkname Fn11515 github.com/goccy/linuxwasm2go/p58.Fn11515
func Fn11515(*base.Module, int64, int32) int32
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11548 github.com/goccy/linuxwasm2go/p44.Fn11548
func Fn11548(*base.Module, int64, int64, int32)
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11571 github.com/goccy/linuxwasm2go/p111.Fn11571
func Fn11571(*base.Module, int64, int32)
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11655 github.com/goccy/linuxwasm2go/p108.Fn11655
func Fn11655(*base.Module, int64, int32) int64
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11667 github.com/goccy/linuxwasm2go/p82.Fn11667
func Fn11667(*base.Module, int64, int64) int32
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p11.Fn11681
func Fn11681(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11682 github.com/goccy/linuxwasm2go/p93.Fn11682
func Fn11682(*base.Module, int64) int32
//go:linkname Fn11722 github.com/goccy/linuxwasm2go/p113.Fn11722
func Fn11722(*base.Module, int64, int64, int64)
//go:linkname Fn11813 github.com/goccy/linuxwasm2go/p96.Fn11813
func Fn11813(*base.Module, int64, int32, int32) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p112.Fn11884
func Fn11884(*base.Module, int64, int64) int32
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p113.Fn11892
func Fn11892(*base.Module, int64)
//go:linkname Fn11893 github.com/goccy/linuxwasm2go/p100.Fn11893
func Fn11893(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p64.Fn11985
func Fn11985(*base.Module, int64, int32) int64
//go:linkname Fn11986 github.com/goccy/linuxwasm2go/p15.Fn11986
func Fn11986(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn12147 github.com/goccy/linuxwasm2go/p48.Fn12147
func Fn12147(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12242 github.com/goccy/linuxwasm2go/p102.Fn12242
func Fn12242(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p75.Fn12335
func Fn12335(*base.Module, int64, int32, int32) int32
//go:linkname Fn12584 github.com/goccy/linuxwasm2go/p98.Fn12584
func Fn12584(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12588 github.com/goccy/linuxwasm2go/p58.Fn12588
func Fn12588(*base.Module, int64, int32) int32
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p110.Fn12590
func Fn12590(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn12591 github.com/goccy/linuxwasm2go/p79.Fn12591
func Fn12591(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12597 github.com/goccy/linuxwasm2go/p107.Fn12597
func Fn12597(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12675 github.com/goccy/linuxwasm2go/p109.Fn12675
func Fn12675(*base.Module, int64, int64) int32
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12719 github.com/goccy/linuxwasm2go/p109.Fn12719
func Fn12719(*base.Module, int64)
//go:linkname Fn12720 github.com/goccy/linuxwasm2go/p102.Fn12720
func Fn12720(*base.Module, int64)
//go:linkname Fn12722 github.com/goccy/linuxwasm2go/p82.Fn12722
func Fn12722(*base.Module, int64) int32
//go:linkname Fn12769 github.com/goccy/linuxwasm2go/p111.Fn12769
func Fn12769(*base.Module, int64)
//go:linkname Fn12919 github.com/goccy/linuxwasm2go/p107.Fn12919
func Fn12919(*base.Module, int64, int64, int64)
//go:linkname Fn13465 github.com/goccy/linuxwasm2go/p88.Fn13465
func Fn13465(*base.Module, int64, int64, int32)
//go:linkname Fn13474 github.com/goccy/linuxwasm2go/p17.Fn13474
func Fn13474(*base.Module, int64, int64, int32) int32
//go:linkname Fn13552 github.com/goccy/linuxwasm2go/p114.Fn13552
func Fn13552(*base.Module, int64)
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn13697 github.com/goccy/linuxwasm2go/p18.Fn13697
func Fn13697(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn13781 github.com/goccy/linuxwasm2go/p81.Fn13781
func Fn13781(*base.Module, int64) int32
//go:linkname Fn13945 github.com/goccy/linuxwasm2go/p114.Fn13945
func Fn13945(*base.Module, int64, int32) int64
//go:linkname Fn13960 github.com/goccy/linuxwasm2go/p84.Fn13960
func Fn13960(*base.Module, int64, int32, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14032 github.com/goccy/linuxwasm2go/p78.Fn14032
func Fn14032(*base.Module, int64, int32)
//go:linkname Fn14043 github.com/goccy/linuxwasm2go/p93.Fn14043
func Fn14043(*base.Module, int64, int64, int32) int32
//go:linkname Fn14044 github.com/goccy/linuxwasm2go/p103.Fn14044
func Fn14044(*base.Module, int64, int64) int64
//go:linkname Fn14047 github.com/goccy/linuxwasm2go/p66.Fn14047
func Fn14047(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn14264 github.com/goccy/linuxwasm2go/p102.Fn14264
func Fn14264(*base.Module, int64, int64, int64) int32
//go:linkname Fn14756 github.com/goccy/linuxwasm2go/p96.Fn14756
func Fn14756(*base.Module, int64, int32)
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15204 github.com/goccy/linuxwasm2go/p114.Fn15204
func Fn15204(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15326 github.com/goccy/linuxwasm2go/p72.Fn15326
func Fn15326(*base.Module, int64, int64) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15382 github.com/goccy/linuxwasm2go/p111.Fn15382
func Fn15382(*base.Module, int64, int64) int64
//go:linkname Fn15384 github.com/goccy/linuxwasm2go/p110.Fn15384
func Fn15384(*base.Module, int64)
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15417 github.com/goccy/linuxwasm2go/p114.Fn15417
func Fn15417(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15419 github.com/goccy/linuxwasm2go/p104.Fn15419
func Fn15419(*base.Module, int64, int64) int32
//go:linkname Fn15467 github.com/goccy/linuxwasm2go/p7.Fn15467
func Fn15467(*base.Module, int64) int32
//go:linkname Fn15469 github.com/goccy/linuxwasm2go/p40.Fn15469
func Fn15469(*base.Module, int64) int32
//go:linkname Fn15484 github.com/goccy/linuxwasm2go/p72.Fn15484
func Fn15484(*base.Module, int64, int64) int32
//go:linkname Fn15565 github.com/goccy/linuxwasm2go/p22.Fn15565
func Fn15565(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn15588 github.com/goccy/linuxwasm2go/p35.Fn15588
func Fn15588(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p109.Fn15737
func Fn15737(*base.Module, int64)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p110.Fn15740
func Fn15740(*base.Module, int64)
//go:linkname Fn15741 github.com/goccy/linuxwasm2go/p100.Fn15741
func Fn15741(*base.Module, int64) int64
//go:linkname Fn15742 github.com/goccy/linuxwasm2go/p111.Fn15742
func Fn15742(*base.Module, int64) int64
//go:linkname Fn15744 github.com/goccy/linuxwasm2go/p113.Fn15744
func Fn15744(*base.Module, int64, int64, int64)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15751 github.com/goccy/linuxwasm2go/p86.Fn15751
func Fn15751(*base.Module, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15754 github.com/goccy/linuxwasm2go/p87.Fn15754
func Fn15754(*base.Module, int64)
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15821 github.com/goccy/linuxwasm2go/p104.Fn15821
func Fn15821(*base.Module, int64, int64)
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15845 github.com/goccy/linuxwasm2go/p70.Fn15845
func Fn15845(*base.Module, int64, int64, int64) int64
//go:linkname Fn15846 github.com/goccy/linuxwasm2go/p70.Fn15846
func Fn15846(*base.Module, int64, int64, int64) int64
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15878 github.com/goccy/linuxwasm2go/p109.Fn15878
func Fn15878(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p113.Fn15897
func Fn15897(*base.Module, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15919 github.com/goccy/linuxwasm2go/p70.Fn15919
func Fn15919(*base.Module, int64, int64, int32) int64
//go:linkname Fn15927 github.com/goccy/linuxwasm2go/p71.Fn15927
func Fn15927(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn17034 github.com/goccy/linuxwasm2go/p56.Fn17034
func Fn17034(*base.Module, int64, int64, int64, int32, int64) int64
