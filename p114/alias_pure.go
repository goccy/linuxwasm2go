//go:build !(linux || darwin) || !arm64 && !amd64

package p114

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn195 github.com/goccy/linuxwasm2go/p111.Fn195
func Fn195(*base.Module, int64, int64)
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
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p104.Fn222
func Fn222(*base.Module, int64)
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn245 github.com/goccy/linuxwasm2go/p21.Fn245
func Fn245(*base.Module, int32)
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p87.Fn261
func Fn261(*base.Module, int64, int64)
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p76.Fn272
func Fn272(*base.Module, int64)
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn301 github.com/goccy/linuxwasm2go/p56.Fn301
func Fn301(*base.Module, int64) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn321 github.com/goccy/linuxwasm2go/p86.Fn321
func Fn321(*base.Module, int32) int64
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn323 github.com/goccy/linuxwasm2go/p110.Fn323
func Fn323(*base.Module, int32, int32)
//go:linkname Fn337 github.com/goccy/linuxwasm2go/p68.Fn337
func Fn337(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn353 github.com/goccy/linuxwasm2go/p21.Fn353
func Fn353(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn377 github.com/goccy/linuxwasm2go/p88.Fn377
func Fn377(*base.Module, int64, int32)
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p111.Fn398
func Fn398(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn399 github.com/goccy/linuxwasm2go/p111.Fn399
func Fn399(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn400 github.com/goccy/linuxwasm2go/p105.Fn400
func Fn400(*base.Module, int64, int64, int64, int32, int64, int32, int64, int64) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p60.Fn402
func Fn402(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn415 github.com/goccy/linuxwasm2go/p112.Fn415
func Fn415(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn439 github.com/goccy/linuxwasm2go/p92.Fn439
func Fn439(*base.Module, int64)
//go:linkname Fn462 github.com/goccy/linuxwasm2go/p93.Fn462
func Fn462(*base.Module, int64) int32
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
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p79.Fn574
func Fn574(*base.Module, int64, int32, int64) int32
//go:linkname Fn579 github.com/goccy/linuxwasm2go/p79.Fn579
func Fn579(*base.Module, int64)
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p51.Fn584
func Fn584(*base.Module, int64)
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn591 github.com/goccy/linuxwasm2go/p112.Fn591
func Fn591(*base.Module, int64)
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn594 github.com/goccy/linuxwasm2go/p110.Fn594
func Fn594(*base.Module, int64) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn600 github.com/goccy/linuxwasm2go/p111.Fn600
func Fn600(*base.Module, int64)
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn620 github.com/goccy/linuxwasm2go/p89.Fn620
func Fn620(*base.Module, int64, int64)
//go:linkname Fn650 github.com/goccy/linuxwasm2go/p83.Fn650
func Fn650(*base.Module, int64, int32, int32) int32
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn682 github.com/goccy/linuxwasm2go/p113.Fn682
func Fn682(*base.Module, int32) int64
//go:linkname Fn688 github.com/goccy/linuxwasm2go/p113.Fn688
func Fn688(*base.Module, int64, int32) int64
//go:linkname Fn690 github.com/goccy/linuxwasm2go/p111.Fn690
func Fn690(*base.Module, int32) int64
//go:linkname Fn693 github.com/goccy/linuxwasm2go/p111.Fn693
func Fn693(*base.Module, int64) int64
//go:linkname Fn696 github.com/goccy/linuxwasm2go/p110.Fn696
func Fn696(*base.Module, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p59.Fn790
func Fn790(*base.Module, int64, int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn798 github.com/goccy/linuxwasm2go/p110.Fn798
func Fn798(*base.Module, int64)
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p92.Fn805
func Fn805(*base.Module, int64, int64, int32) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn823 github.com/goccy/linuxwasm2go/p107.Fn823
func Fn823(*base.Module, int64) int64
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn882 github.com/goccy/linuxwasm2go/p108.Fn882
func Fn882(*base.Module, int32) int32
//go:linkname Fn893 github.com/goccy/linuxwasm2go/p110.Fn893
func Fn893(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn897 github.com/goccy/linuxwasm2go/p112.Fn897
func Fn897(*base.Module, int64)
//go:linkname Fn901 github.com/goccy/linuxwasm2go/p101.Fn901
func Fn901(*base.Module, int64, int64, int32)
//go:linkname Fn903 github.com/goccy/linuxwasm2go/p107.Fn903
func Fn903(*base.Module, int64, int64, int32)
//go:linkname Fn905 github.com/goccy/linuxwasm2go/p103.Fn905
func Fn905(*base.Module, int64, int64)
//go:linkname Fn912 github.com/goccy/linuxwasm2go/p83.Fn912
func Fn912(*base.Module, int64, int32)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p79.Fn916
func Fn916(*base.Module, int64, int32) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p76.Fn917
func Fn917(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn943 github.com/goccy/linuxwasm2go/p112.Fn943
func Fn943(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1012 github.com/goccy/linuxwasm2go/p47.Fn1012
func Fn1012(*base.Module, int64, int64) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p69.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p86.Fn1031
func Fn1031(*base.Module, int64, int64) int32
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p65.Fn1070
func Fn1070(*base.Module, int64, int32)
//go:linkname Fn1072 github.com/goccy/linuxwasm2go/p18.Fn1072
func Fn1072(*base.Module, int32)
//go:linkname Fn1088 github.com/goccy/linuxwasm2go/p79.Fn1088
func Fn1088(*base.Module, int64, int32) int32
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p95.Fn1123
func Fn1123(*base.Module, int64, int64)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p81.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1159 github.com/goccy/linuxwasm2go/p93.Fn1159
func Fn1159(*base.Module, int64) int64
//go:linkname Fn1169 github.com/goccy/linuxwasm2go/p63.Fn1169
func Fn1169(*base.Module, int32, int32, int64) int32
//go:linkname Fn1174 github.com/goccy/linuxwasm2go/p24.Fn1174
func Fn1174(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1202 github.com/goccy/linuxwasm2go/p109.Fn1202
func Fn1202(*base.Module, int64)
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
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p112.Fn1236
func Fn1236(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p109.Fn1239
func Fn1239(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1272 github.com/goccy/linuxwasm2go/p29.Fn1272
func Fn1272(*base.Module, int32, int64, int64)
//go:linkname Fn1286 github.com/goccy/linuxwasm2go/p81.Fn1286
func Fn1286(*base.Module, int64, int64, int32) int32
//go:linkname Fn1287 github.com/goccy/linuxwasm2go/p107.Fn1287
func Fn1287(*base.Module, int64) int32
//go:linkname Fn1290 github.com/goccy/linuxwasm2go/p71.Fn1290
func Fn1290(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn1291 github.com/goccy/linuxwasm2go/p76.Fn1291
func Fn1291(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p45.Fn1322
func Fn1322(*base.Module, int64, int32) int32
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1337 github.com/goccy/linuxwasm2go/p113.Fn1337
func Fn1337(*base.Module) int32
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p113.Fn1347
func Fn1347(*base.Module, int64) int32
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p79.Fn1353
func Fn1353(*base.Module, int64, int32, int64)
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p105.Fn1357
func Fn1357(*base.Module, int64) int32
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
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p35.Fn1415
func Fn1415(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p86.Fn1419
func Fn1419(*base.Module, int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p95.Fn1420
func Fn1420(*base.Module)
//go:linkname Fn1422 github.com/goccy/linuxwasm2go/p30.Fn1422
func Fn1422(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1423 github.com/goccy/linuxwasm2go/p104.Fn1423
func Fn1423(*base.Module, int32)
//go:linkname Fn1441 github.com/goccy/linuxwasm2go/p68.Fn1441
func Fn1441(*base.Module, int64)
//go:linkname Fn1444 github.com/goccy/linuxwasm2go/p106.Fn1444
func Fn1444(*base.Module)
//go:linkname Fn1447 github.com/goccy/linuxwasm2go/p108.Fn1447
func Fn1447(*base.Module, int32, int64)
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p112.Fn1452
func Fn1452(*base.Module)
//go:linkname Fn1453 github.com/goccy/linuxwasm2go/p112.Fn1453
func Fn1453(*base.Module)
//go:linkname Fn1460 github.com/goccy/linuxwasm2go/p105.Fn1460
func Fn1460(*base.Module)
//go:linkname Fn1461 github.com/goccy/linuxwasm2go/p95.Fn1461
func Fn1461(*base.Module, int64) int32
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1467 github.com/goccy/linuxwasm2go/p97.Fn1467
func Fn1467(*base.Module)
//go:linkname Fn1470 github.com/goccy/linuxwasm2go/p25.Fn1470
func Fn1470(*base.Module)
//go:linkname Fn1478 github.com/goccy/linuxwasm2go/p52.Fn1478
func Fn1478(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1499 github.com/goccy/linuxwasm2go/p93.Fn1499
func Fn1499(*base.Module, int64)
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p59.Fn1507
func Fn1507(*base.Module, int32, int64)
//go:linkname Fn1510 github.com/goccy/linuxwasm2go/p33.Fn1510
func Fn1510(*base.Module, int32, int64, int64) int32
//go:linkname Fn1564 github.com/goccy/linuxwasm2go/p66.Fn1564
func Fn1564(*base.Module, int64, int32) int32
//go:linkname Fn1573 github.com/goccy/linuxwasm2go/p52.Fn1573
func Fn1573(*base.Module, int64, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p78.Fn1596
func Fn1596(*base.Module)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p105.Fn1597
func Fn1597(*base.Module, int64)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p23.Fn1598
func Fn1598(*base.Module, int64)
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p60.Fn1607
func Fn1607(*base.Module)
//go:linkname Fn1666 github.com/goccy/linuxwasm2go/p72.Fn1666
func Fn1666(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn1671 github.com/goccy/linuxwasm2go/p113.Fn1671
func Fn1671(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p113.Fn1675
func Fn1675(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p113.Fn1678
func Fn1678(*base.Module, int64, int64)
//go:linkname Fn1684 github.com/goccy/linuxwasm2go/p81.Fn1684
func Fn1684(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1740 github.com/goccy/linuxwasm2go/p113.Fn1740
func Fn1740(*base.Module, int64, int64) int64
//go:linkname Fn1748 github.com/goccy/linuxwasm2go/p112.Fn1748
func Fn1748(*base.Module, int64)
//go:linkname Fn1758 github.com/goccy/linuxwasm2go/p113.Fn1758
func Fn1758(*base.Module, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p99.Fn1759
func Fn1759(*base.Module, int64, int32, int32)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1821 github.com/goccy/linuxwasm2go/p58.Fn1821
func Fn1821(*base.Module, int64, int32, int32) int32
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1993 github.com/goccy/linuxwasm2go/p97.Fn1993
func Fn1993(*base.Module, int64, int64)
//go:linkname Fn2002 github.com/goccy/linuxwasm2go/p98.Fn2002
func Fn2002(*base.Module, int64)
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p81.Fn2009
func Fn2009(*base.Module, int32) int32
//go:linkname Fn2080 github.com/goccy/linuxwasm2go/p52.Fn2080
func Fn2080(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p104.Fn2092
func Fn2092(*base.Module, int64)
//go:linkname Fn2093 github.com/goccy/linuxwasm2go/p99.Fn2093
func Fn2093(*base.Module, int64, int32) int64
//go:linkname Fn2127 github.com/goccy/linuxwasm2go/p83.Fn2127
func Fn2127(*base.Module, int64, int64, int32) int32
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p87.Fn2128
func Fn2128(*base.Module, int64, int32, int64) int64
//go:linkname Fn2129 github.com/goccy/linuxwasm2go/p110.Fn2129
func Fn2129(*base.Module, int64, int32)
//go:linkname Fn2142 github.com/goccy/linuxwasm2go/p56.Fn2142
func Fn2142(*base.Module, int64) int32
//go:linkname Fn2151 github.com/goccy/linuxwasm2go/p77.Fn2151
func Fn2151(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2282 github.com/goccy/linuxwasm2go/p67.Fn2282
func Fn2282(*base.Module)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2329 github.com/goccy/linuxwasm2go/p89.Fn2329
func Fn2329(*base.Module, int64, int32) int32
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p92.Fn2330
func Fn2330(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p89.Fn2332
func Fn2332(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2367 github.com/goccy/linuxwasm2go/p110.Fn2367
func Fn2367(*base.Module, int64, int64)
//go:linkname Fn2379 github.com/goccy/linuxwasm2go/p29.Fn2379
func Fn2379(*base.Module, int32, int32, int64) int64
//go:linkname Fn2408 github.com/goccy/linuxwasm2go/p111.Fn2408
func Fn2408(*base.Module, int64)
//go:linkname Fn2461 github.com/goccy/linuxwasm2go/p94.Fn2461
func Fn2461(*base.Module, int64)
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2484 github.com/goccy/linuxwasm2go/p39.Fn2484
func Fn2484(*base.Module, int64)
//go:linkname Fn2518 github.com/goccy/linuxwasm2go/p101.Fn2518
func Fn2518(*base.Module, int64)
//go:linkname Fn2522 github.com/goccy/linuxwasm2go/p92.Fn2522
func Fn2522(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p83.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2551 github.com/goccy/linuxwasm2go/p113.Fn2551
func Fn2551(*base.Module, int32, int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2571 github.com/goccy/linuxwasm2go/p108.Fn2571
func Fn2571(*base.Module, int64)
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p72.Fn2601
func Fn2601(*base.Module, int64)
//go:linkname Fn2609 github.com/goccy/linuxwasm2go/p100.Fn2609
func Fn2609(*base.Module, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2617 github.com/goccy/linuxwasm2go/p104.Fn2617
func Fn2617(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2624 github.com/goccy/linuxwasm2go/p77.Fn2624
func Fn2624(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2629 github.com/goccy/linuxwasm2go/p115.Fn2629
func Fn2629(*base.Module, int64)
//go:linkname Fn2630 github.com/goccy/linuxwasm2go/p113.Fn2630
func Fn2630(*base.Module, int64, int64)
//go:linkname Fn2657 github.com/goccy/linuxwasm2go/p109.Fn2657
func Fn2657(*base.Module, int64, int32)
//go:linkname Fn2682 github.com/goccy/linuxwasm2go/p59.Fn2682
func Fn2682(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn2742 github.com/goccy/linuxwasm2go/p113.Fn2742
func Fn2742(*base.Module, int64, int32) int64
//go:linkname Fn2773 github.com/goccy/linuxwasm2go/p97.Fn2773
func Fn2773(*base.Module, int64) int32
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2926 github.com/goccy/linuxwasm2go/p79.Fn2926
func Fn2926(*base.Module, int64, int32, int64, int64, int64, int64, int32) int64
//go:linkname Fn2999 github.com/goccy/linuxwasm2go/p75.Fn2999
func Fn2999(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3027 github.com/goccy/linuxwasm2go/p71.Fn3027
func Fn3027(*base.Module, int64, int64, int64) int64
//go:linkname Fn3028 github.com/goccy/linuxwasm2go/p91.Fn3028
func Fn3028(*base.Module, int64, int64, int64) int64
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p113.Fn3031
func Fn3031(*base.Module, int64, int64, int64) int64
//go:linkname Fn3064 github.com/goccy/linuxwasm2go/p78.Fn3064
func Fn3064(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3068 github.com/goccy/linuxwasm2go/p98.Fn3068
func Fn3068(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3118 github.com/goccy/linuxwasm2go/p107.Fn3118
func Fn3118(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3153 github.com/goccy/linuxwasm2go/p65.Fn3153
func Fn3153(*base.Module, int64, int32, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p109.Fn3189
func Fn3189(*base.Module, int64, int32)
//go:linkname Fn3197 github.com/goccy/linuxwasm2go/p110.Fn3197
func Fn3197(*base.Module, int64)
//go:linkname Fn3200 github.com/goccy/linuxwasm2go/p81.Fn3200
func Fn3200(*base.Module)
//go:linkname Fn3220 github.com/goccy/linuxwasm2go/p39.Fn3220
func Fn3220(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p76.Fn3255
func Fn3255(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn3313 github.com/goccy/linuxwasm2go/p110.Fn3313
func Fn3313(*base.Module, int64)
//go:linkname Fn3400 github.com/goccy/linuxwasm2go/p82.Fn3400
func Fn3400(*base.Module, int64, int64) int64
//go:linkname Fn3408 github.com/goccy/linuxwasm2go/p77.Fn3408
func Fn3408(*base.Module, int64, int64, int64) int32
//go:linkname Fn3424 github.com/goccy/linuxwasm2go/p86.Fn3424
func Fn3424(*base.Module, int64, int64)
//go:linkname Fn3440 github.com/goccy/linuxwasm2go/p71.Fn3440
func Fn3440(*base.Module) int32
//go:linkname Fn3460 github.com/goccy/linuxwasm2go/p80.Fn3460
func Fn3460(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3462 github.com/goccy/linuxwasm2go/p66.Fn3462
func Fn3462(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3522 github.com/goccy/linuxwasm2go/p89.Fn3522
func Fn3522(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3605 github.com/goccy/linuxwasm2go/p31.Fn3605
func Fn3605(*base.Module, int64) int64
//go:linkname Fn3618 github.com/goccy/linuxwasm2go/p104.Fn3618
func Fn3618(*base.Module, int64)
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p70.Fn3653
func Fn3653(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn3659 github.com/goccy/linuxwasm2go/p89.Fn3659
func Fn3659(*base.Module, int64, int32) int32
//go:linkname Fn3672 github.com/goccy/linuxwasm2go/p109.Fn3672
func Fn3672(*base.Module, int64, int32, int64) int64
//go:linkname Fn3678 github.com/goccy/linuxwasm2go/p68.Fn3678
func Fn3678(*base.Module, int64, int64, int32) int64
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3696 github.com/goccy/linuxwasm2go/p109.Fn3696
func Fn3696(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn3717 github.com/goccy/linuxwasm2go/p71.Fn3717
func Fn3717(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p62.Fn3720
func Fn3720(*base.Module, int64, int64, int64, int64, int32) int64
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
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p104.Fn3752
func Fn3752(*base.Module, int64)
//go:linkname Fn3755 github.com/goccy/linuxwasm2go/p47.Fn3755
func Fn3755(*base.Module, int64)
//go:linkname Fn3762 github.com/goccy/linuxwasm2go/p93.Fn3762
func Fn3762(*base.Module, int64, int64, int32)
//go:linkname Fn3775 github.com/goccy/linuxwasm2go/p109.Fn3775
func Fn3775(*base.Module, int64)
//go:linkname Fn3784 github.com/goccy/linuxwasm2go/p107.Fn3784
func Fn3784(*base.Module, int64, int64)
//go:linkname Fn3788 github.com/goccy/linuxwasm2go/p87.Fn3788
func Fn3788(*base.Module, int64) int32
//go:linkname Fn3812 github.com/goccy/linuxwasm2go/p78.Fn3812
func Fn3812(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3814 github.com/goccy/linuxwasm2go/p80.Fn3814
func Fn3814(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p109.Fn3823
func Fn3823(*base.Module, int64, int64)
//go:linkname Fn3880 github.com/goccy/linuxwasm2go/p108.Fn3880
func Fn3880(*base.Module, int64, int32) int64
//go:linkname Fn3882 github.com/goccy/linuxwasm2go/p108.Fn3882
func Fn3882(*base.Module, int64, int32) int64
//go:linkname Fn3885 github.com/goccy/linuxwasm2go/p109.Fn3885
func Fn3885(*base.Module, int64)
//go:linkname Fn3895 github.com/goccy/linuxwasm2go/p102.Fn3895
func Fn3895(*base.Module, int64, int64, int32) int32
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p104.Fn3917
func Fn3917(*base.Module, int64, int64, int32) int64
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p95.Fn3941
func Fn3941(*base.Module, int32, int64, int64) int64
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p74.Fn3948
func Fn3948(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn3958 github.com/goccy/linuxwasm2go/p77.Fn3958
func Fn3958(*base.Module, int32, int64) int32
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn3988 github.com/goccy/linuxwasm2go/p100.Fn3988
func Fn3988(*base.Module, int32, int64, int64, int64) int64
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p97.Fn3989
func Fn3989(*base.Module, int32, int64, int32, int64) int32
//go:linkname Fn3990 github.com/goccy/linuxwasm2go/p107.Fn3990
func Fn3990(*base.Module, int64, int32, int32)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4019 github.com/goccy/linuxwasm2go/p111.Fn4019
func Fn4019(*base.Module, int64)
//go:linkname Fn4060 github.com/goccy/linuxwasm2go/p81.Fn4060
func Fn4060(*base.Module, int64) int64
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p94.Fn4071
func Fn4071(*base.Module, int64, int64)
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p112.Fn4087
func Fn4087(*base.Module, int64)
//go:linkname Fn4088 github.com/goccy/linuxwasm2go/p113.Fn4088
func Fn4088(*base.Module, int64)
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4118 github.com/goccy/linuxwasm2go/p103.Fn4118
func Fn4118(*base.Module, int64, int64) int64
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4125 github.com/goccy/linuxwasm2go/p115.Fn4125
func Fn4125(*base.Module, int64) int32
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p68.Fn4129
func Fn4129(*base.Module, int64, int32) int32
//go:linkname Fn4135 github.com/goccy/linuxwasm2go/p107.Fn4135
func Fn4135(*base.Module, int64, int64, int64, int32)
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
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p110.Fn4177
func Fn4177(*base.Module, int32, int64)
//go:linkname Fn4187 github.com/goccy/linuxwasm2go/p108.Fn4187
func Fn4187(*base.Module, int32) int64
//go:linkname Fn4189 github.com/goccy/linuxwasm2go/p104.Fn4189
func Fn4189(*base.Module, int32) int64
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p115.Fn4190
func Fn4190(*base.Module, int64)
//go:linkname Fn4212 github.com/goccy/linuxwasm2go/p99.Fn4212
func Fn4212(*base.Module, int64) int32
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4226 github.com/goccy/linuxwasm2go/p99.Fn4226
func Fn4226(*base.Module, int64) int64
//go:linkname Fn4228 github.com/goccy/linuxwasm2go/p105.Fn4228
func Fn4228(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4304 github.com/goccy/linuxwasm2go/p110.Fn4304
func Fn4304(*base.Module, int64, int64) int32
//go:linkname Fn4319 github.com/goccy/linuxwasm2go/p107.Fn4319
func Fn4319(*base.Module, int64, int64, int32) int64
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4338 github.com/goccy/linuxwasm2go/p98.Fn4338
func Fn4338(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4341 github.com/goccy/linuxwasm2go/p96.Fn4341
func Fn4341(*base.Module, int64, int64, int64) int32
//go:linkname Fn4342 github.com/goccy/linuxwasm2go/p72.Fn4342
func Fn4342(*base.Module, int64, int64, int64) int32
//go:linkname Fn4360 github.com/goccy/linuxwasm2go/p97.Fn4360
func Fn4360(*base.Module, int64, int64, int64) int64
//go:linkname Fn4362 github.com/goccy/linuxwasm2go/p79.Fn4362
func Fn4362(*base.Module, int32, int64, int32, int64) int32
//go:linkname Fn4372 github.com/goccy/linuxwasm2go/p31.Fn4372
func Fn4372(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4374 github.com/goccy/linuxwasm2go/p83.Fn4374
func Fn4374(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p68.Fn4375
func Fn4375(*base.Module, int64, int64, int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p112.Fn4376
func Fn4376(*base.Module, int64)
//go:linkname Fn4389 github.com/goccy/linuxwasm2go/p62.Fn4389
func Fn4389(*base.Module, int64, int64) int32
//go:linkname Fn4390 github.com/goccy/linuxwasm2go/p108.Fn4390
func Fn4390(*base.Module, int64, int64)
//go:linkname Fn4401 github.com/goccy/linuxwasm2go/p110.Fn4401
func Fn4401(*base.Module, int64, int64) int32
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p113.Fn4417
func Fn4417(*base.Module, int64, int64, int32, int32, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p112.Fn4418
func Fn4418(*base.Module, int64, int64, int32, int32, int64) int64
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p111.Fn4424
func Fn4424(*base.Module, int64, int32) int32
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p82.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4456 github.com/goccy/linuxwasm2go/p70.Fn4456
func Fn4456(*base.Module, int64)
//go:linkname Fn4471 github.com/goccy/linuxwasm2go/p64.Fn4471
func Fn4471(*base.Module, int64, int32) int32
//go:linkname Fn4477 github.com/goccy/linuxwasm2go/p82.Fn4477
func Fn4477(*base.Module, int64, int64, int64) int64
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p89.Fn4496
func Fn4496(*base.Module, int64) int32
//go:linkname Fn4512 github.com/goccy/linuxwasm2go/p88.Fn4512
func Fn4512(*base.Module, int64, int64, int32) int64
//go:linkname Fn4550 github.com/goccy/linuxwasm2go/p106.Fn4550
func Fn4550(*base.Module, int64, int64, int64) int32
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p74.Fn4555
func Fn4555(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p77.Fn4556
func Fn4556(*base.Module, int64)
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
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4663 github.com/goccy/linuxwasm2go/p46.Fn4663
func Fn4663(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p100.Fn4681
func Fn4681(*base.Module, int64, int64, int32) int64
//go:linkname Fn4699 github.com/goccy/linuxwasm2go/p112.Fn4699
func Fn4699(*base.Module, int64, int64, int64) int64
//go:linkname Fn4722 github.com/goccy/linuxwasm2go/p82.Fn4722
func Fn4722(*base.Module, int64, int64, int32) int64
//go:linkname Fn4740 github.com/goccy/linuxwasm2go/p79.Fn4740
func Fn4740(*base.Module, int64)
//go:linkname Fn4770 github.com/goccy/linuxwasm2go/p81.Fn4770
func Fn4770(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn4777 github.com/goccy/linuxwasm2go/p77.Fn4777
func Fn4777(*base.Module, int64, int64)
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p84.Fn4812
func Fn4812(*base.Module, int64, int64)
//go:linkname Fn4831 github.com/goccy/linuxwasm2go/p102.Fn4831
func Fn4831(*base.Module, int64, int32, int64) int64
//go:linkname Fn4903 github.com/goccy/linuxwasm2go/p83.Fn4903
func Fn4903(*base.Module, int64) int64
//go:linkname Fn4905 github.com/goccy/linuxwasm2go/p84.Fn4905
func Fn4905(*base.Module, int64)
//go:linkname Fn4974 github.com/goccy/linuxwasm2go/p98.Fn4974
func Fn4974(*base.Module, int64, int64)
//go:linkname Fn4984 github.com/goccy/linuxwasm2go/p105.Fn4984
func Fn4984(*base.Module, int64, int64)
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p107.Fn4997
func Fn4997(*base.Module, int64, int32) int64
//go:linkname Fn5002 github.com/goccy/linuxwasm2go/p72.Fn5002
func Fn5002(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5011 github.com/goccy/linuxwasm2go/p89.Fn5011
func Fn5011(*base.Module, int64, int64) int32
//go:linkname Fn5038 github.com/goccy/linuxwasm2go/p74.Fn5038
func Fn5038(*base.Module, int64, int64) int32
//go:linkname Fn5060 github.com/goccy/linuxwasm2go/p80.Fn5060
func Fn5060(*base.Module, int64) int64
//go:linkname Fn5077 github.com/goccy/linuxwasm2go/p78.Fn5077
func Fn5077(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5086 github.com/goccy/linuxwasm2go/p55.Fn5086
func Fn5086(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5156 github.com/goccy/linuxwasm2go/p100.Fn5156
func Fn5156(*base.Module, int64, int64, int32) int64
//go:linkname Fn5158 github.com/goccy/linuxwasm2go/p106.Fn5158
func Fn5158(*base.Module, int64, int64)
//go:linkname Fn5164 github.com/goccy/linuxwasm2go/p95.Fn5164
func Fn5164(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5252 github.com/goccy/linuxwasm2go/p108.Fn5252
func Fn5252(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn5258 github.com/goccy/linuxwasm2go/p80.Fn5258
func Fn5258(*base.Module, int64, int64)
//go:linkname Fn5259 github.com/goccy/linuxwasm2go/p76.Fn5259
func Fn5259(*base.Module, int64, int64)
//go:linkname Fn5272 github.com/goccy/linuxwasm2go/p34.Fn5272
func Fn5272(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5340 github.com/goccy/linuxwasm2go/p70.Fn5340
func Fn5340(*base.Module, int64)
//go:linkname Fn5346 github.com/goccy/linuxwasm2go/p108.Fn5346
func Fn5346(*base.Module, int64, int64, int64)
//go:linkname Fn5384 github.com/goccy/linuxwasm2go/p61.Fn5384
func Fn5384(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5406 github.com/goccy/linuxwasm2go/p81.Fn5406
func Fn5406(*base.Module, int64, int64) int64
//go:linkname Fn5415 github.com/goccy/linuxwasm2go/p111.Fn5415
func Fn5415(*base.Module, int64) int64
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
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
//go:linkname Fn5433 github.com/goccy/linuxwasm2go/p112.Fn5433
func Fn5433(*base.Module, int64)
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5470 github.com/goccy/linuxwasm2go/p101.Fn5470
func Fn5470(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5471 github.com/goccy/linuxwasm2go/p108.Fn5471
func Fn5471(*base.Module, int64, int64) int32
//go:linkname Fn5480 github.com/goccy/linuxwasm2go/p111.Fn5480
func Fn5480(*base.Module, int64, int64, int64) int32
//go:linkname Fn5492 github.com/goccy/linuxwasm2go/p109.Fn5492
func Fn5492(*base.Module, int64)
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5503 github.com/goccy/linuxwasm2go/p109.Fn5503
func Fn5503(*base.Module, int64, int64) int32
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn5525 github.com/goccy/linuxwasm2go/p47.Fn5525
func Fn5525(*base.Module, int64) int32
//go:linkname Fn5542 github.com/goccy/linuxwasm2go/p108.Fn5542
func Fn5542(*base.Module, int64)
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p105.Fn5552
func Fn5552(*base.Module, int64)
//go:linkname Fn5595 github.com/goccy/linuxwasm2go/p106.Fn5595
func Fn5595(*base.Module, int64, int64) int32
//go:linkname Fn5616 github.com/goccy/linuxwasm2go/p96.Fn5616
func Fn5616(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p99.Fn5618
func Fn5618(*base.Module, int64, int32, int64) int32
//go:linkname Fn5629 github.com/goccy/linuxwasm2go/p67.Fn5629
func Fn5629(*base.Module, int64, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5785 github.com/goccy/linuxwasm2go/p76.Fn5785
func Fn5785(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn5811 github.com/goccy/linuxwasm2go/p52.Fn5811
func Fn5811(*base.Module, int64, int64, int64) int32
//go:linkname Fn5936 github.com/goccy/linuxwasm2go/p104.Fn5936
func Fn5936(*base.Module, int64, int32, int64) int32
//go:linkname Fn5969 github.com/goccy/linuxwasm2go/p41.Fn5969
func Fn5969(*base.Module, int64, int64, int32)
//go:linkname Fn6030 github.com/goccy/linuxwasm2go/p79.Fn6030
func Fn6030(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6040 github.com/goccy/linuxwasm2go/p3.Fn6040
func Fn6040(*base.Module, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6047 github.com/goccy/linuxwasm2go/p102.Fn6047
func Fn6047(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6062 github.com/goccy/linuxwasm2go/p92.Fn6062
func Fn6062(*base.Module, int64, int32, int64)
//go:linkname Fn6117 github.com/goccy/linuxwasm2go/p79.Fn6117
func Fn6117(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6132 github.com/goccy/linuxwasm2go/p101.Fn6132
func Fn6132(*base.Module, int64, int32)
//go:linkname Fn6134 github.com/goccy/linuxwasm2go/p100.Fn6134
func Fn6134(*base.Module, int64, int32) int32
//go:linkname Fn6174 github.com/goccy/linuxwasm2go/p58.Fn6174
func Fn6174(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6264 github.com/goccy/linuxwasm2go/p55.Fn6264
func Fn6264(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn6310 github.com/goccy/linuxwasm2go/p101.Fn6310
func Fn6310(*base.Module, int64, int64) int64
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p106.Fn6312
func Fn6312(*base.Module, int64, int64, int64) int64
//go:linkname Fn6340 github.com/goccy/linuxwasm2go/p111.Fn6340
func Fn6340(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6606 github.com/goccy/linuxwasm2go/p73.Fn6606
func Fn6606(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6666 github.com/goccy/linuxwasm2go/p113.Fn6666
func Fn6666(*base.Module, int64, int32)
//go:linkname Fn6680 github.com/goccy/linuxwasm2go/p54.Fn6680
func Fn6680(*base.Module, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn6697 github.com/goccy/linuxwasm2go/p79.Fn6697
func Fn6697(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn6720 github.com/goccy/linuxwasm2go/p91.Fn6720
func Fn6720(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn6721 github.com/goccy/linuxwasm2go/p91.Fn6721
func Fn6721(*base.Module, int64, int32)
//go:linkname Fn6767 github.com/goccy/linuxwasm2go/p64.Fn6767
func Fn6767(*base.Module, int64, int64, int64, int64, int32, int64)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn6901 github.com/goccy/linuxwasm2go/p111.Fn6901
func Fn6901(*base.Module, int64, int64)
//go:linkname Fn6905 github.com/goccy/linuxwasm2go/p113.Fn6905
func Fn6905(*base.Module, int64) int64
//go:linkname Fn6909 github.com/goccy/linuxwasm2go/p115.Fn6909
func Fn6909(*base.Module, int64) int64
//go:linkname Fn6910 github.com/goccy/linuxwasm2go/p107.Fn6910
func Fn6910(*base.Module, int64, int64) int64
//go:linkname Fn6928 github.com/goccy/linuxwasm2go/p86.Fn6928
func Fn6928(*base.Module, int64)
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p94.Fn6951
func Fn6951(*base.Module, int64, int64, int32) int64
//go:linkname Fn6962 github.com/goccy/linuxwasm2go/p103.Fn6962
func Fn6962(*base.Module, int64, int32, int32) int64
//go:linkname Fn6975 github.com/goccy/linuxwasm2go/p103.Fn6975
func Fn6975(*base.Module, int64) int64
//go:linkname Fn7002 github.com/goccy/linuxwasm2go/p105.Fn7002
func Fn7002(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn7045 github.com/goccy/linuxwasm2go/p115.Fn7045
func Fn7045(*base.Module, int64) int32
//go:linkname Fn7057 github.com/goccy/linuxwasm2go/p70.Fn7057
func Fn7057(*base.Module, int64)
//go:linkname Fn7113 github.com/goccy/linuxwasm2go/p76.Fn7113
func Fn7113(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn7275 github.com/goccy/linuxwasm2go/p81.Fn7275
func Fn7275(*base.Module, int64, int64)
//go:linkname Fn7323 github.com/goccy/linuxwasm2go/p31.Fn7323
func Fn7323(*base.Module, int32, int64, int32, int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7524 github.com/goccy/linuxwasm2go/p87.Fn7524
func Fn7524(*base.Module, int64, int64) int32
//go:linkname Fn7533 github.com/goccy/linuxwasm2go/p95.Fn7533
func Fn7533(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7541 github.com/goccy/linuxwasm2go/p111.Fn7541
func Fn7541(*base.Module, int64) int32
//go:linkname Fn7544 github.com/goccy/linuxwasm2go/p112.Fn7544
func Fn7544(*base.Module, int64) int32
//go:linkname Fn7551 github.com/goccy/linuxwasm2go/p111.Fn7551
func Fn7551(*base.Module, int64)
//go:linkname Fn7572 github.com/goccy/linuxwasm2go/p112.Fn7572
func Fn7572(*base.Module, int64)
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p112.Fn7576
func Fn7576(*base.Module, int64)
//go:linkname Fn7579 github.com/goccy/linuxwasm2go/p112.Fn7579
func Fn7579(*base.Module, int64)
//go:linkname Fn7583 github.com/goccy/linuxwasm2go/p112.Fn7583
func Fn7583(*base.Module, int32, int64) int32
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p112.Fn7584
func Fn7584(*base.Module, int64)
//go:linkname Fn7623 github.com/goccy/linuxwasm2go/p111.Fn7623
func Fn7623(*base.Module, int64)
//go:linkname Fn7642 github.com/goccy/linuxwasm2go/p55.Fn7642
func Fn7642(*base.Module, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn7684 github.com/goccy/linuxwasm2go/p100.Fn7684
func Fn7684(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn7753 github.com/goccy/linuxwasm2go/p81.Fn7753
func Fn7753(*base.Module, int64, int32) int32
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p77.Fn7830
func Fn7830(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7974 github.com/goccy/linuxwasm2go/p40.Fn7974
func Fn7974(*base.Module, int64, int64, int64) int64
//go:linkname Fn8000 github.com/goccy/linuxwasm2go/p85.Fn8000
func Fn8000(*base.Module, int64)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p91.Fn8004
func Fn8004(*base.Module, int64) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p75.Fn8005
func Fn8005(*base.Module, int64, int64)
//go:linkname Fn8223 github.com/goccy/linuxwasm2go/p107.Fn8223
func Fn8223(*base.Module, int64, int32, int32)
//go:linkname Fn8233 github.com/goccy/linuxwasm2go/p108.Fn8233
func Fn8233(*base.Module, int64)
//go:linkname Fn8236 github.com/goccy/linuxwasm2go/p52.Fn8236
func Fn8236(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn8253 github.com/goccy/linuxwasm2go/p105.Fn8253
func Fn8253(*base.Module, int64, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p107.Fn8254
func Fn8254(*base.Module, int64, int64)
//go:linkname Fn8255 github.com/goccy/linuxwasm2go/p103.Fn8255
func Fn8255(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8273 github.com/goccy/linuxwasm2go/p101.Fn8273
func Fn8273(*base.Module, int64, int64) int64
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p99.Fn8275
func Fn8275(*base.Module, int64, int64, int64) int64
//go:linkname Fn8276 github.com/goccy/linuxwasm2go/p97.Fn8276
func Fn8276(*base.Module, int64, int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8293 github.com/goccy/linuxwasm2go/p108.Fn8293
func Fn8293(*base.Module, int64, int64)
//go:linkname Fn8294 github.com/goccy/linuxwasm2go/p109.Fn8294
func Fn8294(*base.Module, int64)
//go:linkname Fn8295 github.com/goccy/linuxwasm2go/p79.Fn8295
func Fn8295(*base.Module, int64)
//go:linkname Fn8296 github.com/goccy/linuxwasm2go/p79.Fn8296
func Fn8296(*base.Module, int64) int64
//go:linkname Fn8297 github.com/goccy/linuxwasm2go/p104.Fn8297
func Fn8297(*base.Module, int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p60.Fn8299
func Fn8299(*base.Module, int64, int64) int32
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p110.Fn8314
func Fn8314(*base.Module, int64) int32
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p103.Fn8315
func Fn8315(*base.Module, int64, int64) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8343 github.com/goccy/linuxwasm2go/p106.Fn8343
func Fn8343(*base.Module, int64, int64) int64
//go:linkname Fn8344 github.com/goccy/linuxwasm2go/p77.Fn8344
func Fn8344(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8345 github.com/goccy/linuxwasm2go/p108.Fn8345
func Fn8345(*base.Module, int64, int32, int64) int32
//go:linkname Fn8346 github.com/goccy/linuxwasm2go/p103.Fn8346
func Fn8346(*base.Module, int64, int32, int64) int32
//go:linkname Fn8348 github.com/goccy/linuxwasm2go/p111.Fn8348
func Fn8348(*base.Module, int64, int32, int64) int32
//go:linkname Fn8367 github.com/goccy/linuxwasm2go/p23.Fn8367
func Fn8367(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8398 github.com/goccy/linuxwasm2go/p77.Fn8398
func Fn8398(*base.Module, int64, int64, int64)
//go:linkname Fn8406 github.com/goccy/linuxwasm2go/p21.Fn8406
func Fn8406(*base.Module, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8449 github.com/goccy/linuxwasm2go/p92.Fn8449
func Fn8449(*base.Module, int64) int64
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8466 github.com/goccy/linuxwasm2go/p109.Fn8466
func Fn8466(*base.Module, int64, int32, int32) int64
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8469 github.com/goccy/linuxwasm2go/p100.Fn8469
func Fn8469(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn8600 github.com/goccy/linuxwasm2go/p112.Fn8600
func Fn8600(*base.Module, int64)
//go:linkname Fn8603 github.com/goccy/linuxwasm2go/p41.Fn8603
func Fn8603(*base.Module, int64, int32)
//go:linkname Fn8658 github.com/goccy/linuxwasm2go/p49.Fn8658
func Fn8658(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn8713 github.com/goccy/linuxwasm2go/p107.Fn8713
func Fn8713(*base.Module, int64)
//go:linkname Fn8717 github.com/goccy/linuxwasm2go/p70.Fn8717
func Fn8717(*base.Module, int64, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p65.Fn8718
func Fn8718(*base.Module, int64, int64, int64) int32
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p99.Fn8722
func Fn8722(*base.Module, int64)
//go:linkname Fn8761 github.com/goccy/linuxwasm2go/p109.Fn8761
func Fn8761(*base.Module, int32) int32
//go:linkname Fn8880 github.com/goccy/linuxwasm2go/p77.Fn8880
func Fn8880(*base.Module, int64)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8989 github.com/goccy/linuxwasm2go/p79.Fn8989
func Fn8989(*base.Module, int64)
//go:linkname Fn8991 github.com/goccy/linuxwasm2go/p110.Fn8991
func Fn8991(*base.Module, int64) int64
//go:linkname Fn9084 github.com/goccy/linuxwasm2go/p77.Fn9084
func Fn9084(*base.Module, int64)
//go:linkname Fn9096 github.com/goccy/linuxwasm2go/p90.Fn9096
func Fn9096(*base.Module, int64, int64, int64)
//go:linkname Fn9117 github.com/goccy/linuxwasm2go/p95.Fn9117
func Fn9117(*base.Module, int32, int64, int64) int32
//go:linkname Fn9118 github.com/goccy/linuxwasm2go/p102.Fn9118
func Fn9118(*base.Module, int64, int32, int64) int32
//go:linkname Fn9122 github.com/goccy/linuxwasm2go/p96.Fn9122
func Fn9122(*base.Module, int64, int64, int64) int32
//go:linkname Fn9130 github.com/goccy/linuxwasm2go/p100.Fn9130
func Fn9130(*base.Module, int64)
//go:linkname Fn9166 github.com/goccy/linuxwasm2go/p70.Fn9166
func Fn9166(*base.Module, int64, int64, int64) int32
//go:linkname Fn9167 github.com/goccy/linuxwasm2go/p61.Fn9167
func Fn9167(*base.Module, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9194 github.com/goccy/linuxwasm2go/p78.Fn9194
func Fn9194(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9218 github.com/goccy/linuxwasm2go/p94.Fn9218
func Fn9218(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9324 github.com/goccy/linuxwasm2go/p92.Fn9324
func Fn9324(*base.Module, int64, int32)
//go:linkname Fn9333 github.com/goccy/linuxwasm2go/p85.Fn9333
func Fn9333(*base.Module, int64, int32) int32
//go:linkname Fn9346 github.com/goccy/linuxwasm2go/p113.Fn9346
func Fn9346(*base.Module, int64, int64)
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p71.Fn9353
func Fn9353(*base.Module, int64)
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9569 github.com/goccy/linuxwasm2go/p99.Fn9569
func Fn9569(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9643 github.com/goccy/linuxwasm2go/p105.Fn9643
func Fn9643(*base.Module, int64, int64) int32
//go:linkname Fn9644 github.com/goccy/linuxwasm2go/p105.Fn9644
func Fn9644(*base.Module, int64, int64)
//go:linkname Fn9645 github.com/goccy/linuxwasm2go/p97.Fn9645
func Fn9645(*base.Module, int64, int64, int64) int32
//go:linkname Fn9646 github.com/goccy/linuxwasm2go/p97.Fn9646
func Fn9646(*base.Module, int64, int64, int64) int32
//go:linkname Fn9651 github.com/goccy/linuxwasm2go/p85.Fn9651
func Fn9651(*base.Module, int64) int32
//go:linkname Fn9654 github.com/goccy/linuxwasm2go/p99.Fn9654
func Fn9654(*base.Module, int64)
//go:linkname Fn9690 github.com/goccy/linuxwasm2go/p30.Fn9690
func Fn9690(*base.Module, int64, int64, int64)
//go:linkname Fn9702 github.com/goccy/linuxwasm2go/p53.Fn9702
func Fn9702(*base.Module, int64) int32
//go:linkname Fn9714 github.com/goccy/linuxwasm2go/p91.Fn9714
func Fn9714(*base.Module, int64, int64)
//go:linkname Fn9860 github.com/goccy/linuxwasm2go/p91.Fn9860
func Fn9860(*base.Module, int64, int32)
//go:linkname Fn9861 github.com/goccy/linuxwasm2go/p49.Fn9861
func Fn9861(*base.Module, int64, int64, int64)
//go:linkname Fn9941 github.com/goccy/linuxwasm2go/p101.Fn9941
func Fn9941(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn9967 github.com/goccy/linuxwasm2go/p95.Fn9967
func Fn9967(*base.Module, int64)
//go:linkname Fn10283 github.com/goccy/linuxwasm2go/p59.Fn10283
func Fn10283(*base.Module, int64)
//go:linkname Fn10299 github.com/goccy/linuxwasm2go/p44.Fn10299
func Fn10299(*base.Module, int64, int32)
//go:linkname Fn10316 github.com/goccy/linuxwasm2go/p110.Fn10316
func Fn10316(*base.Module, int64, int32) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p105.Fn10337
func Fn10337(*base.Module, int64)
//go:linkname Fn10340 github.com/goccy/linuxwasm2go/p85.Fn10340
func Fn10340(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10342 github.com/goccy/linuxwasm2go/p111.Fn10342
func Fn10342(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn10343 github.com/goccy/linuxwasm2go/p108.Fn10343
func Fn10343(*base.Module, int64, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10362 github.com/goccy/linuxwasm2go/p39.Fn10362
func Fn10362(*base.Module, int64, int32) int32
//go:linkname Fn10540 github.com/goccy/linuxwasm2go/p56.Fn10540
func Fn10540(*base.Module, int64, int64, int64) int32
//go:linkname Fn10737 github.com/goccy/linuxwasm2go/p113.Fn10737
func Fn10737(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn10974 github.com/goccy/linuxwasm2go/p36.Fn10974
func Fn10974(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn11022 github.com/goccy/linuxwasm2go/p101.Fn11022
func Fn11022(*base.Module, int64, int64) int32
//go:linkname Fn11120 github.com/goccy/linuxwasm2go/p89.Fn11120
func Fn11120(*base.Module, int64, int64) int32
//go:linkname Fn11159 github.com/goccy/linuxwasm2go/p101.Fn11159
func Fn11159(*base.Module, int64)
//go:linkname Fn11183 github.com/goccy/linuxwasm2go/p87.Fn11183
func Fn11183(*base.Module, int64)
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p102.Fn11202
func Fn11202(*base.Module, int64, int64, int32) int32
//go:linkname Fn11381 github.com/goccy/linuxwasm2go/p108.Fn11381
func Fn11381(*base.Module, int64)
//go:linkname Fn11383 github.com/goccy/linuxwasm2go/p102.Fn11383
func Fn11383(*base.Module, int64, int64) int32
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p83.Fn11389
func Fn11389(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11396 github.com/goccy/linuxwasm2go/p77.Fn11396
func Fn11396(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn11400 github.com/goccy/linuxwasm2go/p97.Fn11400
func Fn11400(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn11447 github.com/goccy/linuxwasm2go/p98.Fn11447
func Fn11447(*base.Module, int64, int32)
//go:linkname Fn11449 github.com/goccy/linuxwasm2go/p70.Fn11449
func Fn11449(*base.Module, int64, int64) int32
//go:linkname Fn11452 github.com/goccy/linuxwasm2go/p113.Fn11452
func Fn11452(*base.Module, int64, int64) int32
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p112.Fn11455
func Fn11455(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11499 github.com/goccy/linuxwasm2go/p112.Fn11499
func Fn11499(*base.Module, int64, int64, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11512 github.com/goccy/linuxwasm2go/p104.Fn11512
func Fn11512(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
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
//go:linkname Fn11590 github.com/goccy/linuxwasm2go/p111.Fn11590
func Fn11590(*base.Module, int64, int64)
//go:linkname Fn11605 github.com/goccy/linuxwasm2go/p36.Fn11605
func Fn11605(*base.Module, int64, int64, int64, int32)
//go:linkname Fn11619 github.com/goccy/linuxwasm2go/p37.Fn11619
func Fn11619(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11627 github.com/goccy/linuxwasm2go/p79.Fn11627
func Fn11627(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn11639 github.com/goccy/linuxwasm2go/p83.Fn11639
func Fn11639(*base.Module, int64, int32, int32, int32, int64) int32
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
//go:linkname Fn11724 github.com/goccy/linuxwasm2go/p107.Fn11724
func Fn11724(*base.Module, int64, int64) int32
//go:linkname Fn11734 github.com/goccy/linuxwasm2go/p106.Fn11734
func Fn11734(*base.Module, int64) int32
//go:linkname Fn11737 github.com/goccy/linuxwasm2go/p111.Fn11737
func Fn11737(*base.Module, int64)
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p102.Fn11784
func Fn11784(*base.Module, int64)
//go:linkname Fn11785 github.com/goccy/linuxwasm2go/p112.Fn11785
func Fn11785(*base.Module, int64) int32
//go:linkname Fn11789 github.com/goccy/linuxwasm2go/p105.Fn11789
func Fn11789(*base.Module, int32)
//go:linkname Fn11797 github.com/goccy/linuxwasm2go/p92.Fn11797
func Fn11797(*base.Module, int64)
//go:linkname Fn11800 github.com/goccy/linuxwasm2go/p72.Fn11800
func Fn11800(*base.Module, int64)
//go:linkname Fn11834 github.com/goccy/linuxwasm2go/p36.Fn11834
func Fn11834(*base.Module, int64) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11852 github.com/goccy/linuxwasm2go/p68.Fn11852
func Fn11852(*base.Module, int64)
//go:linkname Fn11860 github.com/goccy/linuxwasm2go/p74.Fn11860
func Fn11860(*base.Module, int64, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11919 github.com/goccy/linuxwasm2go/p37.Fn11919
func Fn11919(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn11929 github.com/goccy/linuxwasm2go/p37.Fn11929
func Fn11929(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn11970 github.com/goccy/linuxwasm2go/p75.Fn11970
func Fn11970(*base.Module, int64, int32) int32
//go:linkname Fn12013 github.com/goccy/linuxwasm2go/p57.Fn12013
func Fn12013(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn12038 github.com/goccy/linuxwasm2go/p58.Fn12038
func Fn12038(*base.Module, int32)
//go:linkname Fn12039 github.com/goccy/linuxwasm2go/p79.Fn12039
func Fn12039(*base.Module, int64)
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12096 github.com/goccy/linuxwasm2go/p73.Fn12096
func Fn12096(*base.Module, int64, int32, int64) int32
//go:linkname Fn12099 github.com/goccy/linuxwasm2go/p81.Fn12099
func Fn12099(*base.Module, int64, int32, int64) int32
//go:linkname Fn12130 github.com/goccy/linuxwasm2go/p89.Fn12130
func Fn12130(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12131 github.com/goccy/linuxwasm2go/p97.Fn12131
func Fn12131(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12132 github.com/goccy/linuxwasm2go/p56.Fn12132
func Fn12132(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12153 github.com/goccy/linuxwasm2go/p106.Fn12153
func Fn12153(*base.Module, int64, int32, int64, int32, int32, int64, int64) int64
//go:linkname Fn12242 github.com/goccy/linuxwasm2go/p102.Fn12242
func Fn12242(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn12487 github.com/goccy/linuxwasm2go/p99.Fn12487
func Fn12487(*base.Module, int64)
//go:linkname Fn12577 github.com/goccy/linuxwasm2go/p69.Fn12577
func Fn12577(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p48.Fn12582
func Fn12582(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12596 github.com/goccy/linuxwasm2go/p103.Fn12596
func Fn12596(*base.Module, int64, int64)
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12678 github.com/goccy/linuxwasm2go/p111.Fn12678
func Fn12678(*base.Module, int64, int64, int32)
//go:linkname Fn12726 github.com/goccy/linuxwasm2go/p64.Fn12726
func Fn12726(*base.Module, int64, int64, int32) int64
//go:linkname Fn12739 github.com/goccy/linuxwasm2go/p83.Fn12739
func Fn12739(*base.Module, int64, int64)
//go:linkname Fn12906 github.com/goccy/linuxwasm2go/p72.Fn12906
func Fn12906(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12913 github.com/goccy/linuxwasm2go/p86.Fn12913
func Fn12913(*base.Module, int64, int64)
//go:linkname Fn12919 github.com/goccy/linuxwasm2go/p107.Fn12919
func Fn12919(*base.Module, int64, int64, int64)
//go:linkname Fn13064 github.com/goccy/linuxwasm2go/p64.Fn13064
func Fn13064(*base.Module, int64, int64, int64) int32
//go:linkname Fn13152 github.com/goccy/linuxwasm2go/p69.Fn13152
func Fn13152(*base.Module, int64, int64, int32) int32
//go:linkname Fn13246 github.com/goccy/linuxwasm2go/p61.Fn13246
func Fn13246(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn13289 github.com/goccy/linuxwasm2go/p46.Fn13289
func Fn13289(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13316 github.com/goccy/linuxwasm2go/p72.Fn13316
func Fn13316(*base.Module, int64, int64, int32) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13517 github.com/goccy/linuxwasm2go/p94.Fn13517
func Fn13517(*base.Module, int64, int32) int32
//go:linkname Fn13521 github.com/goccy/linuxwasm2go/p74.Fn13521
func Fn13521(*base.Module, int64, int64, int32) int32
//go:linkname Fn13539 github.com/goccy/linuxwasm2go/p111.Fn13539
func Fn13539(*base.Module, int64)
//go:linkname Fn13547 github.com/goccy/linuxwasm2go/p51.Fn13547
func Fn13547(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13587 github.com/goccy/linuxwasm2go/p72.Fn13587
func Fn13587(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13593 github.com/goccy/linuxwasm2go/p13.Fn13593
func Fn13593(*base.Module, int64, int64, int64) int32
//go:linkname Fn13716 github.com/goccy/linuxwasm2go/p25.Fn13716
func Fn13716(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13819 github.com/goccy/linuxwasm2go/p62.Fn13819
func Fn13819(*base.Module, int64, int64, int32) int32
//go:linkname Fn13862 github.com/goccy/linuxwasm2go/p103.Fn13862
func Fn13862(*base.Module, int64, int32) int32
//go:linkname Fn13906 github.com/goccy/linuxwasm2go/p36.Fn13906
func Fn13906(*base.Module, int64, int64) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p60.Fn13943
func Fn13943(*base.Module, int64) int64
//go:linkname Fn13953 github.com/goccy/linuxwasm2go/p67.Fn13953
func Fn13953(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn13958 github.com/goccy/linuxwasm2go/p115.Fn13958
func Fn13958(*base.Module, int64) int32
//go:linkname Fn14074 github.com/goccy/linuxwasm2go/p74.Fn14074
func Fn14074(*base.Module, int64) int32
//go:linkname Fn14179 github.com/goccy/linuxwasm2go/p63.Fn14179
func Fn14179(*base.Module, int64, int32, int32)
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p112.Fn14246
func Fn14246(*base.Module, int64)
//go:linkname Fn14264 github.com/goccy/linuxwasm2go/p102.Fn14264
func Fn14264(*base.Module, int64, int64, int64) int32
//go:linkname Fn14283 github.com/goccy/linuxwasm2go/p62.Fn14283
func Fn14283(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p98.Fn14437
func Fn14437(*base.Module, int64, int64, int64)
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p70.Fn14438
func Fn14438(*base.Module, int64, int64)
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p61.Fn14464
func Fn14464(*base.Module, int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p104.Fn14468
func Fn14468(*base.Module, int64)
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p40.Fn14469
func Fn14469(*base.Module, int64, int64, int64) int32
//go:linkname Fn14485 github.com/goccy/linuxwasm2go/p103.Fn14485
func Fn14485(*base.Module, int64)
//go:linkname Fn14491 github.com/goccy/linuxwasm2go/p64.Fn14491
func Fn14491(*base.Module, int64)
//go:linkname Fn14492 github.com/goccy/linuxwasm2go/p112.Fn14492
func Fn14492(*base.Module, int64)
//go:linkname Fn14493 github.com/goccy/linuxwasm2go/p95.Fn14493
func Fn14493(*base.Module, int64)
//go:linkname Fn14507 github.com/goccy/linuxwasm2go/p103.Fn14507
func Fn14507(*base.Module, int64) int32
//go:linkname Fn14521 github.com/goccy/linuxwasm2go/p57.Fn14521
func Fn14521(*base.Module, int64, int64) int32
//go:linkname Fn14589 github.com/goccy/linuxwasm2go/p98.Fn14589
func Fn14589(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14660 github.com/goccy/linuxwasm2go/p110.Fn14660
func Fn14660(*base.Module, int64, int64) int32
//go:linkname Fn14689 github.com/goccy/linuxwasm2go/p76.Fn14689
func Fn14689(*base.Module, int64, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn14698 github.com/goccy/linuxwasm2go/p112.Fn14698
func Fn14698(*base.Module, int64, int32) int64
//go:linkname Fn14699 github.com/goccy/linuxwasm2go/p104.Fn14699
func Fn14699(*base.Module, int64, int32) int32
//go:linkname Fn14739 github.com/goccy/linuxwasm2go/p109.Fn14739
func Fn14739(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn14760 github.com/goccy/linuxwasm2go/p45.Fn14760
func Fn14760(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn14941 github.com/goccy/linuxwasm2go/p101.Fn14941
func Fn14941(*base.Module, int64, int32, int32)
//go:linkname Fn14980 github.com/goccy/linuxwasm2go/p113.Fn14980
func Fn14980(*base.Module, int64, int64, int32)
//go:linkname Fn15064 github.com/goccy/linuxwasm2go/p60.Fn15064
func Fn15064(*base.Module, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn15084 github.com/goccy/linuxwasm2go/p81.Fn15084
func Fn15084(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn15202 github.com/goccy/linuxwasm2go/p115.Fn15202
func Fn15202(*base.Module, int64) int32
//go:linkname Fn15235 github.com/goccy/linuxwasm2go/p105.Fn15235
func Fn15235(*base.Module, int64)
//go:linkname Fn15251 github.com/goccy/linuxwasm2go/p50.Fn15251
func Fn15251(*base.Module, int64, int64, int64, int32)
//go:linkname Fn15291 github.com/goccy/linuxwasm2go/p85.Fn15291
func Fn15291(*base.Module, int64, int32)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p104.Fn15370
func Fn15370(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15382 github.com/goccy/linuxwasm2go/p111.Fn15382
func Fn15382(*base.Module, int64, int64) int64
//go:linkname Fn15384 github.com/goccy/linuxwasm2go/p110.Fn15384
func Fn15384(*base.Module, int64)
//go:linkname Fn15393 github.com/goccy/linuxwasm2go/p77.Fn15393
func Fn15393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15394 github.com/goccy/linuxwasm2go/p103.Fn15394
func Fn15394(*base.Module, int64, int32, int64) int32
//go:linkname Fn15396 github.com/goccy/linuxwasm2go/p103.Fn15396
func Fn15396(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15402 github.com/goccy/linuxwasm2go/p97.Fn15402
func Fn15402(*base.Module, int64, int32, int32) int32
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15419 github.com/goccy/linuxwasm2go/p104.Fn15419
func Fn15419(*base.Module, int64, int64) int32
//go:linkname Fn15421 github.com/goccy/linuxwasm2go/p62.Fn15421
func Fn15421(*base.Module, int64) int32
//go:linkname Fn15422 github.com/goccy/linuxwasm2go/p91.Fn15422
func Fn15422(*base.Module, int64) int32
//go:linkname Fn15426 github.com/goccy/linuxwasm2go/p89.Fn15426
func Fn15426(*base.Module, int64, int32) int32
//go:linkname Fn15427 github.com/goccy/linuxwasm2go/p87.Fn15427
func Fn15427(*base.Module, int64, int32) int32
//go:linkname Fn15428 github.com/goccy/linuxwasm2go/p54.Fn15428
func Fn15428(*base.Module, int64, int32) int32
//go:linkname Fn15434 github.com/goccy/linuxwasm2go/p87.Fn15434
func Fn15434(*base.Module, int64, int32) int32
//go:linkname Fn15435 github.com/goccy/linuxwasm2go/p95.Fn15435
func Fn15435(*base.Module, int64, int32) int32
//go:linkname Fn15438 github.com/goccy/linuxwasm2go/p68.Fn15438
func Fn15438(*base.Module, int64) int32
//go:linkname Fn15457 github.com/goccy/linuxwasm2go/p84.Fn15457
func Fn15457(*base.Module, int64) int32
//go:linkname Fn15469 github.com/goccy/linuxwasm2go/p40.Fn15469
func Fn15469(*base.Module, int64) int32
//go:linkname Fn15470 github.com/goccy/linuxwasm2go/p74.Fn15470
func Fn15470(*base.Module, int64) int32
//go:linkname Fn15476 github.com/goccy/linuxwasm2go/p98.Fn15476
func Fn15476(*base.Module, int64, int32, int32) int32
//go:linkname Fn15478 github.com/goccy/linuxwasm2go/p59.Fn15478
func Fn15478(*base.Module, int64, int32) int32
//go:linkname Fn15484 github.com/goccy/linuxwasm2go/p72.Fn15484
func Fn15484(*base.Module, int64, int64) int32
//go:linkname Fn15515 github.com/goccy/linuxwasm2go/p91.Fn15515
func Fn15515(*base.Module, int64, int32)
//go:linkname Fn15527 github.com/goccy/linuxwasm2go/p96.Fn15527
func Fn15527(*base.Module, int64)
//go:linkname Fn15533 github.com/goccy/linuxwasm2go/p101.Fn15533
func Fn15533(*base.Module, int64)
//go:linkname Fn15552 github.com/goccy/linuxwasm2go/p98.Fn15552
func Fn15552(*base.Module, int64, int32)
//go:linkname Fn15572 github.com/goccy/linuxwasm2go/p102.Fn15572
func Fn15572(*base.Module, int64) int32
//go:linkname Fn15617 github.com/goccy/linuxwasm2go/p99.Fn15617
func Fn15617(*base.Module, int64)
//go:linkname Fn15624 github.com/goccy/linuxwasm2go/p113.Fn15624
func Fn15624(*base.Module, int64) int64
//go:linkname Fn15708 github.com/goccy/linuxwasm2go/p103.Fn15708
func Fn15708(*base.Module, int64, int64) int64
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15726 github.com/goccy/linuxwasm2go/p101.Fn15726
func Fn15726(*base.Module, int64, int64, int64) int32
//go:linkname Fn15729 github.com/goccy/linuxwasm2go/p86.Fn15729
func Fn15729(*base.Module, int64, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15735 github.com/goccy/linuxwasm2go/p113.Fn15735
func Fn15735(*base.Module, int64, int64, int64)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p110.Fn15740
func Fn15740(*base.Module, int64)
//go:linkname Fn15744 github.com/goccy/linuxwasm2go/p113.Fn15744
func Fn15744(*base.Module, int64, int64, int64)
//go:linkname Fn15748 github.com/goccy/linuxwasm2go/p108.Fn15748
func Fn15748(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15759 github.com/goccy/linuxwasm2go/p106.Fn15759
func Fn15759(*base.Module, int64) int32
//go:linkname Fn15760 github.com/goccy/linuxwasm2go/p113.Fn15760
func Fn15760(*base.Module, int64)
//go:linkname Fn15762 github.com/goccy/linuxwasm2go/p99.Fn15762
func Fn15762(*base.Module, int64, int64, int64) int64
//go:linkname Fn15763 github.com/goccy/linuxwasm2go/p112.Fn15763
func Fn15763(*base.Module, int64)
//go:linkname Fn15765 github.com/goccy/linuxwasm2go/p56.Fn15765
func Fn15765(*base.Module, int64, int64, int64) int32
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15813 github.com/goccy/linuxwasm2go/p62.Fn15813
func Fn15813(*base.Module, int64, int32)
//go:linkname Fn15824 github.com/goccy/linuxwasm2go/p95.Fn15824
func Fn15824(*base.Module, int64, int64, int64, int64)
//go:linkname Fn15829 github.com/goccy/linuxwasm2go/p101.Fn15829
func Fn15829(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15836 github.com/goccy/linuxwasm2go/p109.Fn15836
func Fn15836(*base.Module, int64, int64) int32
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15845 github.com/goccy/linuxwasm2go/p70.Fn15845
func Fn15845(*base.Module, int64, int64, int64) int64
//go:linkname Fn15846 github.com/goccy/linuxwasm2go/p70.Fn15846
func Fn15846(*base.Module, int64, int64, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15866 github.com/goccy/linuxwasm2go/p110.Fn15866
func Fn15866(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15878 github.com/goccy/linuxwasm2go/p109.Fn15878
func Fn15878(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn15880 github.com/goccy/linuxwasm2go/p90.Fn15880
func Fn15880(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15894 github.com/goccy/linuxwasm2go/p113.Fn15894
func Fn15894(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
//go:linkname Fn15927 github.com/goccy/linuxwasm2go/p71.Fn15927
func Fn15927(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p93.Fn15933
func Fn15933(*base.Module, int64)
//go:linkname Fn15937 github.com/goccy/linuxwasm2go/p82.Fn15937
func Fn15937(*base.Module, int64)
