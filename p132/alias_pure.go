//go:build !(linux || darwin) || !arm64 && !amd64

package p132

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn160 github.com/goccy/linuxwasm2go/p136.Fn160
func Fn160(*base.Module) int64
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p68.Fn161
func Fn161(*base.Module, int64)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn172 github.com/goccy/linuxwasm2go/p137.Fn172
func Fn172(*base.Module)
//go:linkname Fn194 github.com/goccy/linuxwasm2go/p112.Fn194
func Fn194(*base.Module)
//go:linkname Fn223 github.com/goccy/linuxwasm2go/p137.Fn223
func Fn223(*base.Module, int64, int64) int64
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn234 github.com/goccy/linuxwasm2go/p31.Fn234
func Fn234(*base.Module, int64)
//go:linkname Fn256 github.com/goccy/linuxwasm2go/p135.Fn256
func Fn256(*base.Module) int64
//go:linkname Fn260 github.com/goccy/linuxwasm2go/p124.Fn260
func Fn260(*base.Module, int32) int32
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p136.Fn265
func Fn265(*base.Module, int64)
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p137.Fn380
func Fn380(*base.Module, int64)
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn386 github.com/goccy/linuxwasm2go/p123.Fn386
func Fn386(*base.Module, int64, int32) int64
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn468 github.com/goccy/linuxwasm2go/p128.Fn468
func Fn468(*base.Module, int64) int64
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn531 github.com/goccy/linuxwasm2go/p137.Fn531
func Fn531(*base.Module, int64, int32) int32
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn542 github.com/goccy/linuxwasm2go/p136.Fn542
func Fn542(*base.Module, int64, int32) int32
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p114.Fn555
func Fn555(*base.Module, int64)
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn577 github.com/goccy/linuxwasm2go/p120.Fn577
func Fn577(*base.Module, int64, int64, int32)
//go:linkname Fn580 github.com/goccy/linuxwasm2go/p124.Fn580
func Fn580(*base.Module, int32, int64, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p94.Fn597
func Fn597(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn637 github.com/goccy/linuxwasm2go/p77.Fn637
func Fn637(*base.Module, int32, int64, int64) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn848 github.com/goccy/linuxwasm2go/p136.Fn848
func Fn848(*base.Module, int64, int32) int64
//go:linkname Fn852 github.com/goccy/linuxwasm2go/p134.Fn852
func Fn852(*base.Module, int64, int32) int64
//go:linkname Fn853 github.com/goccy/linuxwasm2go/p134.Fn853
func Fn853(*base.Module, int64) int64
//go:linkname Fn854 github.com/goccy/linuxwasm2go/p133.Fn854
func Fn854(*base.Module, int32) int64
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn918 github.com/goccy/linuxwasm2go/p70.Fn918
func Fn918(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p127.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn950 github.com/goccy/linuxwasm2go/p85.Fn950
func Fn950(*base.Module, int64, int64)
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn957 github.com/goccy/linuxwasm2go/p137.Fn957
func Fn957(*base.Module, int64)
//go:linkname Fn958 github.com/goccy/linuxwasm2go/p133.Fn958
func Fn958(*base.Module, int64)
//go:linkname Fn959 github.com/goccy/linuxwasm2go/p133.Fn959
func Fn959(*base.Module, int64)
//go:linkname Fn963 github.com/goccy/linuxwasm2go/p134.Fn963
func Fn963(*base.Module, int64, int64, int64) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p130.Fn1030
func Fn1030(*base.Module, int64, int32)
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p103.Fn1070
func Fn1070(*base.Module, int64, int32) int64
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1077 github.com/goccy/linuxwasm2go/p83.Fn1077
func Fn1077(*base.Module, int32) int32
//go:linkname Fn1084 github.com/goccy/linuxwasm2go/p120.Fn1084
func Fn1084(*base.Module, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1110 github.com/goccy/linuxwasm2go/p134.Fn1110
func Fn1110(*base.Module, int64) int64
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p67.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1178 github.com/goccy/linuxwasm2go/p75.Fn1178
func Fn1178(*base.Module, int64)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p79.Fn1242
func Fn1242(*base.Module, int64, int64, int64)
//go:linkname Fn1280 github.com/goccy/linuxwasm2go/p97.Fn1280
func Fn1280(*base.Module, int64, int32)
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p95.Fn1349
func Fn1349(*base.Module, int32, int64) int64
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1487 github.com/goccy/linuxwasm2go/p137.Fn1487
func Fn1487(*base.Module, int64)
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p137.Fn1507
func Fn1507(*base.Module, int64)
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1511 github.com/goccy/linuxwasm2go/p129.Fn1511
func Fn1511(*base.Module, int64) int32
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1521 github.com/goccy/linuxwasm2go/p100.Fn1521
func Fn1521(*base.Module, int64, int32, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1534 github.com/goccy/linuxwasm2go/p133.Fn1534
func Fn1534(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1537 github.com/goccy/linuxwasm2go/p137.Fn1537
func Fn1537(*base.Module, int64)
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1590 github.com/goccy/linuxwasm2go/p46.Fn1590
func Fn1590(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p71.Fn1646
func Fn1646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p49.Fn1678
func Fn1678(*base.Module, int32, int64, int64) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p137.Fn1727
func Fn1727(*base.Module, int64)
//go:linkname Fn1732 github.com/goccy/linuxwasm2go/p86.Fn1732
func Fn1732(*base.Module, int64, int32) int32
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p73.Fn1763
func Fn1763(*base.Module)
//go:linkname Fn1764 github.com/goccy/linuxwasm2go/p99.Fn1764
func Fn1764(*base.Module)
//go:linkname Fn1765 github.com/goccy/linuxwasm2go/p128.Fn1765
func Fn1765(*base.Module, int64)
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1838 github.com/goccy/linuxwasm2go/p115.Fn1838
func Fn1838(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p136.Fn1926
func Fn1926(*base.Module, int64)
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p99.Fn1927
func Fn1927(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p116.Fn1968
func Fn1968(*base.Module, int64)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p120.Fn1978
func Fn1978(*base.Module, int64)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2260 github.com/goccy/linuxwasm2go/p88.Fn2260
func Fn2260(*base.Module, int64, int64, int64) int32
//go:linkname Fn2272 github.com/goccy/linuxwasm2go/p76.Fn2272
func Fn2272(*base.Module, int32)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p84.Fn2364
func Fn2364(*base.Module, int64)
//go:linkname Fn2365 github.com/goccy/linuxwasm2go/p120.Fn2365
func Fn2365(*base.Module, int64) int64
//go:linkname Fn2366 github.com/goccy/linuxwasm2go/p125.Fn2366
func Fn2366(*base.Module, int64)
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p129.Fn2447
func Fn2447(*base.Module, int64)
//go:linkname Fn2508 github.com/goccy/linuxwasm2go/p87.Fn2508
func Fn2508(*base.Module)
//go:linkname Fn2515 github.com/goccy/linuxwasm2go/p68.Fn2515
func Fn2515(*base.Module, int64, int32)
//go:linkname Fn2544 github.com/goccy/linuxwasm2go/p131.Fn2544
func Fn2544(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2642 github.com/goccy/linuxwasm2go/p23.Fn2642
func Fn2642(*base.Module, int64, int64) int64
//go:linkname Fn2684 github.com/goccy/linuxwasm2go/p89.Fn2684
func Fn2684(*base.Module, int32)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p121.Fn2697
func Fn2697(*base.Module, int64, int64, int64) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2729 github.com/goccy/linuxwasm2go/p82.Fn2729
func Fn2729(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p98.Fn2853
func Fn2853(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2911 github.com/goccy/linuxwasm2go/p79.Fn2911
func Fn2911(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p128.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p130.Fn3008
func Fn3008(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3106 github.com/goccy/linuxwasm2go/p137.Fn3106
func Fn3106(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3206 github.com/goccy/linuxwasm2go/p40.Fn3206
func Fn3206(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3217 github.com/goccy/linuxwasm2go/p85.Fn3217
func Fn3217(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p96.Fn3231
func Fn3231(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p84.Fn3287
func Fn3287(*base.Module, int64)
//go:linkname Fn3386 github.com/goccy/linuxwasm2go/p87.Fn3386
func Fn3386(*base.Module, int64, int32) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3462 github.com/goccy/linuxwasm2go/p106.Fn3462
func Fn3462(*base.Module, int64, int32, int64, int64, int64, int64)
//go:linkname Fn3463 github.com/goccy/linuxwasm2go/p104.Fn3463
func Fn3463(*base.Module, int64, int32, int64, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p97.Fn3494
func Fn3494(*base.Module, int64, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p87.Fn3507
func Fn3507(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3643 github.com/goccy/linuxwasm2go/p87.Fn3643
func Fn3643(*base.Module, int64, int64, int32) int32
//go:linkname Fn3679 github.com/goccy/linuxwasm2go/p92.Fn3679
func Fn3679(*base.Module) int32
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p125.Fn3735
func Fn3735(*base.Module, int64, int64) int64
//go:linkname Fn3736 github.com/goccy/linuxwasm2go/p126.Fn3736
func Fn3736(*base.Module, int64, int32, int32, int64)
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p68.Fn3738
func Fn3738(*base.Module, int64, int64)
//go:linkname Fn3743 github.com/goccy/linuxwasm2go/p125.Fn3743
func Fn3743(*base.Module, int64, int32)
//go:linkname Fn3744 github.com/goccy/linuxwasm2go/p75.Fn3744
func Fn3744(*base.Module, int64, int32)
//go:linkname Fn3745 github.com/goccy/linuxwasm2go/p90.Fn3745
func Fn3745(*base.Module, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3781 github.com/goccy/linuxwasm2go/p105.Fn3781
func Fn3781(*base.Module, int64, int64)
//go:linkname Fn3782 github.com/goccy/linuxwasm2go/p124.Fn3782
func Fn3782(*base.Module, int64)
//go:linkname Fn3893 github.com/goccy/linuxwasm2go/p95.Fn3893
func Fn3893(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p68.Fn3917
func Fn3917(*base.Module, int64, int64) int32
//go:linkname Fn3932 github.com/goccy/linuxwasm2go/p130.Fn3932
func Fn3932(*base.Module, int64, int64) int32
//go:linkname Fn3939 github.com/goccy/linuxwasm2go/p112.Fn3939
func Fn3939(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p95.Fn3954
func Fn3954(*base.Module, int64, int64, int64) int64
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3994 github.com/goccy/linuxwasm2go/p113.Fn3994
func Fn3994(*base.Module, int64, int64, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p118.Fn4005
func Fn4005(*base.Module, int64)
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p127.Fn4009
func Fn4009(*base.Module, int64)
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p65.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4043 github.com/goccy/linuxwasm2go/p130.Fn4043
func Fn4043(*base.Module, int64, int64)
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p80.Fn4056
func Fn4056(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p99.Fn4071
func Fn4071(*base.Module, int64, int32, int64, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4199 github.com/goccy/linuxwasm2go/p127.Fn4199
func Fn4199(*base.Module, int64, int64, int32) int64
//go:linkname Fn4200 github.com/goccy/linuxwasm2go/p108.Fn4200
func Fn4200(*base.Module, int64, int64, int64) int32
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4331 github.com/goccy/linuxwasm2go/p86.Fn4331
func Fn4331(*base.Module, int64) int64
//go:linkname Fn4340 github.com/goccy/linuxwasm2go/p116.Fn4340
func Fn4340(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4353 github.com/goccy/linuxwasm2go/p120.Fn4353
func Fn4353(*base.Module, int64, int32)
//go:linkname Fn4357 github.com/goccy/linuxwasm2go/p136.Fn4357
func Fn4357(*base.Module, int64, int64) int32
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p136.Fn4366
func Fn4366(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p98.Fn4370
func Fn4370(*base.Module, int64, int64)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4377 github.com/goccy/linuxwasm2go/p113.Fn4377
func Fn4377(*base.Module, int64, int64) int64
//go:linkname Fn4388 github.com/goccy/linuxwasm2go/p122.Fn4388
func Fn4388(*base.Module, int64, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4400 github.com/goccy/linuxwasm2go/p135.Fn4400
func Fn4400(*base.Module, int64)
//go:linkname Fn4401 github.com/goccy/linuxwasm2go/p136.Fn4401
func Fn4401(*base.Module, int64)
//go:linkname Fn4402 github.com/goccy/linuxwasm2go/p134.Fn4402
func Fn4402(*base.Module, int64, int32)
//go:linkname Fn4403 github.com/goccy/linuxwasm2go/p134.Fn4403
func Fn4403(*base.Module, int64)
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p134.Fn4415
func Fn4415(*base.Module) int32
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4439 github.com/goccy/linuxwasm2go/p116.Fn4439
func Fn4439(*base.Module, int64, int32) int32
//go:linkname Fn4447 github.com/goccy/linuxwasm2go/p133.Fn4447
func Fn4447(*base.Module, int64, int32, int32)
//go:linkname Fn4448 github.com/goccy/linuxwasm2go/p130.Fn4448
func Fn4448(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4454 github.com/goccy/linuxwasm2go/p137.Fn4454
func Fn4454(*base.Module, int64)
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4457 github.com/goccy/linuxwasm2go/p137.Fn4457
func Fn4457(*base.Module, int64, int64, int32) int32
//go:linkname Fn4461 github.com/goccy/linuxwasm2go/p93.Fn4461
func Fn4461(*base.Module, int64, int64, int64) int32
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p96.Fn4463
func Fn4463(*base.Module, int64, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4482 github.com/goccy/linuxwasm2go/p78.Fn4482
func Fn4482(*base.Module, int64, int64) int64
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4495 github.com/goccy/linuxwasm2go/p137.Fn4495
func Fn4495(*base.Module, int32) int64
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p128.Fn4543
func Fn4543(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4554 github.com/goccy/linuxwasm2go/p111.Fn4554
func Fn4554(*base.Module, int64)
//go:linkname Fn4585 github.com/goccy/linuxwasm2go/p129.Fn4585
func Fn4585(*base.Module, int64)
//go:linkname Fn4655 github.com/goccy/linuxwasm2go/p116.Fn4655
func Fn4655(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4688 github.com/goccy/linuxwasm2go/p48.Fn4688
func Fn4688(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4690 github.com/goccy/linuxwasm2go/p104.Fn4690
func Fn4690(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p135.Fn4692
func Fn4692(*base.Module, int64)
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4758 github.com/goccy/linuxwasm2go/p129.Fn4758
func Fn4758(*base.Module, int64) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4793 github.com/goccy/linuxwasm2go/p103.Fn4793
func Fn4793(*base.Module, int64, int64, int64) int64
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p111.Fn4812
func Fn4812(*base.Module, int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4896 github.com/goccy/linuxwasm2go/p107.Fn4896
func Fn4896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p138.Fn5036
func Fn5036(*base.Module, int64) int32
//go:linkname Fn5041 github.com/goccy/linuxwasm2go/p62.Fn5041
func Fn5041(*base.Module, int64)
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p135.Fn5207
func Fn5207(*base.Module, int64)
//go:linkname Fn5341 github.com/goccy/linuxwasm2go/p67.Fn5341
func Fn5341(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn5374 github.com/goccy/linuxwasm2go/p100.Fn5374
func Fn5374(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p73.Fn5380
func Fn5380(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5407 github.com/goccy/linuxwasm2go/p129.Fn5407
func Fn5407(*base.Module, int64, int64) int32
//go:linkname Fn5409 github.com/goccy/linuxwasm2go/p95.Fn5409
func Fn5409(*base.Module, int64, int64) int32
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5625 github.com/goccy/linuxwasm2go/p128.Fn5625
func Fn5625(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p91.Fn5712
func Fn5712(*base.Module, int64)
//go:linkname Fn5717 github.com/goccy/linuxwasm2go/p136.Fn5717
func Fn5717(*base.Module, int64)
//go:linkname Fn5773 github.com/goccy/linuxwasm2go/p110.Fn5773
func Fn5773(*base.Module, int64, int64) int32
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5794 github.com/goccy/linuxwasm2go/p134.Fn5794
func Fn5794(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5796 github.com/goccy/linuxwasm2go/p104.Fn5796
func Fn5796(*base.Module, int64) int32
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5801 github.com/goccy/linuxwasm2go/p107.Fn5801
func Fn5801(*base.Module, int64, int64, int64) int64
//go:linkname Fn5804 github.com/goccy/linuxwasm2go/p83.Fn5804
func Fn5804(*base.Module, int64)
//go:linkname Fn5805 github.com/goccy/linuxwasm2go/p135.Fn5805
func Fn5805(*base.Module, int64)
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5815 github.com/goccy/linuxwasm2go/p86.Fn5815
func Fn5815(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5843 github.com/goccy/linuxwasm2go/p131.Fn5843
func Fn5843(*base.Module, int64, int64) int32
//go:linkname Fn5845 github.com/goccy/linuxwasm2go/p136.Fn5845
func Fn5845(*base.Module, int64, int64) int64
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p137.Fn5846
func Fn5846(*base.Module, int64)
//go:linkname Fn5847 github.com/goccy/linuxwasm2go/p137.Fn5847
func Fn5847(*base.Module, int64, int64)
//go:linkname Fn5863 github.com/goccy/linuxwasm2go/p134.Fn5863
func Fn5863(*base.Module, int64, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5876 github.com/goccy/linuxwasm2go/p135.Fn5876
func Fn5876(*base.Module, int64, int64)
//go:linkname Fn6185 github.com/goccy/linuxwasm2go/p71.Fn6185
func Fn6185(*base.Module, int64, int64, int64) int32
//go:linkname Fn6195 github.com/goccy/linuxwasm2go/p89.Fn6195
func Fn6195(*base.Module, int64, int32, int32) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6487 github.com/goccy/linuxwasm2go/p75.Fn6487
func Fn6487(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p134.Fn6717
func Fn6717(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6857 github.com/goccy/linuxwasm2go/p82.Fn6857
func Fn6857(*base.Module, int64, int64) int32
//go:linkname Fn6886 github.com/goccy/linuxwasm2go/p94.Fn6886
func Fn6886(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7032 github.com/goccy/linuxwasm2go/p33.Fn7032
func Fn7032(*base.Module, int64, int64, int64) int64
//go:linkname Fn7260 github.com/goccy/linuxwasm2go/p65.Fn7260
func Fn7260(*base.Module, int64) int32
//go:linkname Fn7285 github.com/goccy/linuxwasm2go/p109.Fn7285
func Fn7285(*base.Module, int64, int64)
//go:linkname Fn7367 github.com/goccy/linuxwasm2go/p105.Fn7367
func Fn7367(*base.Module, int64, int64) int64
//go:linkname Fn7400 github.com/goccy/linuxwasm2go/p126.Fn7400
func Fn7400(*base.Module, int64, int32) int64
//go:linkname Fn7569 github.com/goccy/linuxwasm2go/p53.Fn7569
func Fn7569(*base.Module, int64, int64) int64
//go:linkname Fn7591 github.com/goccy/linuxwasm2go/p81.Fn7591
func Fn7591(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7657 github.com/goccy/linuxwasm2go/p133.Fn7657
func Fn7657(*base.Module, int64)
//go:linkname Fn7726 github.com/goccy/linuxwasm2go/p50.Fn7726
func Fn7726(*base.Module, int32, int64, int32, int64) int64
//go:linkname Fn7816 github.com/goccy/linuxwasm2go/p128.Fn7816
func Fn7816(*base.Module, int64)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p108.Fn7964
func Fn7964(*base.Module, int64, int64) int32
//go:linkname Fn7973 github.com/goccy/linuxwasm2go/p117.Fn7973
func Fn7973(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7982 github.com/goccy/linuxwasm2go/p134.Fn7982
func Fn7982(*base.Module, int64) int32
//go:linkname Fn7986 github.com/goccy/linuxwasm2go/p134.Fn7986
func Fn7986(*base.Module, int64, int64, int64) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8009 github.com/goccy/linuxwasm2go/p134.Fn8009
func Fn8009(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p134.Fn8022
func Fn8022(*base.Module, int64, int64)
//go:linkname Fn8031 github.com/goccy/linuxwasm2go/p135.Fn8031
func Fn8031(*base.Module, int64, int32) int32
//go:linkname Fn8120 github.com/goccy/linuxwasm2go/p98.Fn8120
func Fn8120(*base.Module, int64, int32, int32) int64
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8196 github.com/goccy/linuxwasm2go/p137.Fn8196
func Fn8196(*base.Module, int64) int32
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8306 github.com/goccy/linuxwasm2go/p131.Fn8306
func Fn8306(*base.Module, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8431 github.com/goccy/linuxwasm2go/p119.Fn8431
func Fn8431(*base.Module, int64, int32)
//go:linkname Fn8437 github.com/goccy/linuxwasm2go/p126.Fn8437
func Fn8437(*base.Module, int64)
//go:linkname Fn8511 github.com/goccy/linuxwasm2go/p137.Fn8511
func Fn8511(*base.Module, int64)
//go:linkname Fn8513 github.com/goccy/linuxwasm2go/p52.Fn8513
func Fn8513(*base.Module, int64) int32
//go:linkname Fn8534 github.com/goccy/linuxwasm2go/p75.Fn8534
func Fn8534(*base.Module, int64)
//go:linkname Fn8574 github.com/goccy/linuxwasm2go/p30.Fn8574
func Fn8574(*base.Module, int64, int32) int32
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p71.Fn8682
func Fn8682(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8731 github.com/goccy/linuxwasm2go/p92.Fn8731
func Fn8731(*base.Module, int64, int64)
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p79.Fn8747
func Fn8747(*base.Module, int64, int64) int32
//go:linkname Fn8753 github.com/goccy/linuxwasm2go/p103.Fn8753
func Fn8753(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8762 github.com/goccy/linuxwasm2go/p133.Fn8762
func Fn8762(*base.Module, int64) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8794 github.com/goccy/linuxwasm2go/p126.Fn8794
func Fn8794(*base.Module, int64, int32, int64) int32
//go:linkname Fn8799 github.com/goccy/linuxwasm2go/p128.Fn8799
func Fn8799(*base.Module, int64, int64) int32
//go:linkname Fn8829 github.com/goccy/linuxwasm2go/p114.Fn8829
func Fn8829(*base.Module, int64, int64, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8898 github.com/goccy/linuxwasm2go/p117.Fn8898
func Fn8898(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p123.Fn8917
func Fn8917(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn8936 github.com/goccy/linuxwasm2go/p92.Fn8936
func Fn8936(*base.Module, int64)
//go:linkname Fn9023 github.com/goccy/linuxwasm2go/p99.Fn9023
func Fn9023(*base.Module, int64) int32
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p137.Fn9024
func Fn9024(*base.Module, int64)
//go:linkname Fn9052 github.com/goccy/linuxwasm2go/p135.Fn9052
func Fn9052(*base.Module, int64)
//go:linkname Fn9115 github.com/goccy/linuxwasm2go/p123.Fn9115
func Fn9115(*base.Module, int64, int32, int32) int32
//go:linkname Fn9425 github.com/goccy/linuxwasm2go/p43.Fn9425
func Fn9425(*base.Module, int64) int32
//go:linkname Fn9585 github.com/goccy/linuxwasm2go/p123.Fn9585
func Fn9585(*base.Module, int64)
//go:linkname Fn9599 github.com/goccy/linuxwasm2go/p113.Fn9599
func Fn9599(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn9623 github.com/goccy/linuxwasm2go/p81.Fn9623
func Fn9623(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p122.Fn9738
func Fn9738(*base.Module, int64, int64)
//go:linkname Fn9802 github.com/goccy/linuxwasm2go/p136.Fn9802
func Fn9802(*base.Module, int64, int64)
//go:linkname Fn9806 github.com/goccy/linuxwasm2go/p130.Fn9806
func Fn9806(*base.Module, int64)
//go:linkname Fn9818 github.com/goccy/linuxwasm2go/p91.Fn9818
func Fn9818(*base.Module, int64)
//go:linkname Fn9933 github.com/goccy/linuxwasm2go/p138.Fn9933
func Fn9933(*base.Module, int64) int32
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn9980 github.com/goccy/linuxwasm2go/p128.Fn9980
func Fn9980(*base.Module, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10069 github.com/goccy/linuxwasm2go/p136.Fn10069
func Fn10069(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10146 github.com/goccy/linuxwasm2go/p28.Fn10146
func Fn10146(*base.Module, int64, int32) int32
//go:linkname Fn10150 github.com/goccy/linuxwasm2go/p63.Fn10150
func Fn10150(*base.Module, int64, int64) int32
//go:linkname Fn10155 github.com/goccy/linuxwasm2go/p46.Fn10155
func Fn10155(*base.Module, int64, int64, int64)
//go:linkname Fn10167 github.com/goccy/linuxwasm2go/p48.Fn10167
func Fn10167(*base.Module, int64) int32
//go:linkname Fn10180 github.com/goccy/linuxwasm2go/p111.Fn10180
func Fn10180(*base.Module, int64, int64, int64) int64
//go:linkname Fn10211 github.com/goccy/linuxwasm2go/p98.Fn10211
func Fn10211(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10249 github.com/goccy/linuxwasm2go/p136.Fn10249
func Fn10249(*base.Module, int64) int64
//go:linkname Fn10250 github.com/goccy/linuxwasm2go/p136.Fn10250
func Fn10250(*base.Module, int64) int64
//go:linkname Fn10251 github.com/goccy/linuxwasm2go/p133.Fn10251
func Fn10251(*base.Module, int64) int64
//go:linkname Fn10254 github.com/goccy/linuxwasm2go/p133.Fn10254
func Fn10254(*base.Module, int64, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10449 github.com/goccy/linuxwasm2go/p133.Fn10449
func Fn10449(*base.Module, int64, int64)
//go:linkname Fn10462 github.com/goccy/linuxwasm2go/p104.Fn10462
func Fn10462(*base.Module, int64) int64
//go:linkname Fn10556 github.com/goccy/linuxwasm2go/p65.Fn10556
func Fn10556(*base.Module, int64, int32)
//go:linkname Fn10789 github.com/goccy/linuxwasm2go/p131.Fn10789
func Fn10789(*base.Module, int64, int64)
//go:linkname Fn10814 github.com/goccy/linuxwasm2go/p114.Fn10814
func Fn10814(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p110.Fn10837
func Fn10837(*base.Module, int64) int32
//go:linkname Fn11140 github.com/goccy/linuxwasm2go/p71.Fn11140
func Fn11140(*base.Module, int64, int32, int32, int32)
//go:linkname Fn11438 github.com/goccy/linuxwasm2go/p116.Fn11438
func Fn11438(*base.Module, int64, int32) int64
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p131.Fn11884
func Fn11884(*base.Module, int64)
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p104.Fn11892
func Fn11892(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11968 github.com/goccy/linuxwasm2go/p91.Fn11968
func Fn11968(*base.Module, int64, int64) int32
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn11991 github.com/goccy/linuxwasm2go/p113.Fn11991
func Fn11991(*base.Module, int64)
//go:linkname Fn12047 github.com/goccy/linuxwasm2go/p135.Fn12047
func Fn12047(*base.Module, int64, int64) int64
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12101 github.com/goccy/linuxwasm2go/p88.Fn12101
func Fn12101(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12182 github.com/goccy/linuxwasm2go/p135.Fn12182
func Fn12182(*base.Module, int64)
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p123.Fn12226
func Fn12226(*base.Module, int64, int64) int64
//go:linkname Fn12229 github.com/goccy/linuxwasm2go/p134.Fn12229
func Fn12229(*base.Module, int64, int32) int64
//go:linkname Fn12247 github.com/goccy/linuxwasm2go/p119.Fn12247
func Fn12247(*base.Module, int64)
//go:linkname Fn12338 github.com/goccy/linuxwasm2go/p135.Fn12338
func Fn12338(*base.Module, int64, int32, int64) int32
//go:linkname Fn12339 github.com/goccy/linuxwasm2go/p100.Fn12339
func Fn12339(*base.Module, int64, int32, int64) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12413 github.com/goccy/linuxwasm2go/p122.Fn12413
func Fn12413(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12437 github.com/goccy/linuxwasm2go/p113.Fn12437
func Fn12437(*base.Module, int64, int64, int64) int64
//go:linkname Fn12439 github.com/goccy/linuxwasm2go/p54.Fn12439
func Fn12439(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn12449 github.com/goccy/linuxwasm2go/p54.Fn12449
func Fn12449(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn12467 github.com/goccy/linuxwasm2go/p76.Fn12467
func Fn12467(*base.Module, int64, int64) int32
//go:linkname Fn12471 github.com/goccy/linuxwasm2go/p94.Fn12471
func Fn12471(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12505 github.com/goccy/linuxwasm2go/p84.Fn12505
func Fn12505(*base.Module, int64, int32) int64
//go:linkname Fn12506 github.com/goccy/linuxwasm2go/p29.Fn12506
func Fn12506(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn12977 github.com/goccy/linuxwasm2go/p87.Fn12977
func Fn12977(*base.Module, int64) int64
//go:linkname Fn13070 github.com/goccy/linuxwasm2go/p127.Fn13070
func Fn13070(*base.Module, int64)
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13111 github.com/goccy/linuxwasm2go/p120.Fn13111
func Fn13111(*base.Module, int64, int32, int32, int32)
//go:linkname Fn13112 github.com/goccy/linuxwasm2go/p80.Fn13112
func Fn13112(*base.Module, int64, int32, int64) int64
//go:linkname Fn13124 github.com/goccy/linuxwasm2go/p130.Fn13124
func Fn13124(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn13154 github.com/goccy/linuxwasm2go/p131.Fn13154
func Fn13154(*base.Module, int64, int32, int32, int64, int32, int32) int64
//go:linkname Fn13198 github.com/goccy/linuxwasm2go/p101.Fn13198
func Fn13198(*base.Module, int64, int64) int64
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13201 github.com/goccy/linuxwasm2go/p119.Fn13201
func Fn13201(*base.Module, int64, int32, int32) int64
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13209 github.com/goccy/linuxwasm2go/p136.Fn13209
func Fn13209(*base.Module, int64, int64)
//go:linkname Fn13210 github.com/goccy/linuxwasm2go/p136.Fn13210
func Fn13210(*base.Module, int64)
//go:linkname Fn13220 github.com/goccy/linuxwasm2go/p131.Fn13220
func Fn13220(*base.Module, int64, int64, int64)
//go:linkname Fn13307 github.com/goccy/linuxwasm2go/p97.Fn13307
func Fn13307(*base.Module, int64, int32) int32
//go:linkname Fn13377 github.com/goccy/linuxwasm2go/p100.Fn13377
func Fn13377(*base.Module, int64, int64, int64)
//go:linkname Fn13378 github.com/goccy/linuxwasm2go/p55.Fn13378
func Fn13378(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn13384 github.com/goccy/linuxwasm2go/p55.Fn13384
func Fn13384(*base.Module, int64, int64, int64, int64, int32, int32)
//go:linkname Fn13593 github.com/goccy/linuxwasm2go/p84.Fn13593
func Fn13593(*base.Module, int64, int64, int64) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p38.Fn14142
func Fn14142(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn14225 github.com/goccy/linuxwasm2go/p72.Fn14225
func Fn14225(*base.Module, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14227 github.com/goccy/linuxwasm2go/p31.Fn14227
func Fn14227(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p137.Fn14475
func Fn14475(*base.Module, int64, int32) int64
//go:linkname Fn14487 github.com/goccy/linuxwasm2go/p115.Fn14487
func Fn14487(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn14489 github.com/goccy/linuxwasm2go/p121.Fn14489
func Fn14489(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p99.Fn14563
func Fn14563(*base.Module, int64, int32)
//go:linkname Fn14575 github.com/goccy/linuxwasm2go/p126.Fn14575
func Fn14575(*base.Module, int64, int64) int64
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p85.Fn14578
func Fn14578(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn14606 github.com/goccy/linuxwasm2go/p95.Fn14606
func Fn14606(*base.Module, int64) int32
//go:linkname Fn14818 github.com/goccy/linuxwasm2go/p47.Fn14818
func Fn14818(*base.Module, int64, int32) int32
//go:linkname Fn14867 github.com/goccy/linuxwasm2go/p106.Fn14867
func Fn14867(*base.Module, int64)
//go:linkname Fn14980 github.com/goccy/linuxwasm2go/p86.Fn14980
func Fn14980(*base.Module, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn15034 github.com/goccy/linuxwasm2go/p83.Fn15034
func Fn15034(*base.Module, int64, int64, int32)
//go:linkname Fn15222 github.com/goccy/linuxwasm2go/p122.Fn15222
func Fn15222(*base.Module, int64, int64) int64
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15248 github.com/goccy/linuxwasm2go/p135.Fn15248
func Fn15248(*base.Module, int64, int64, int32) int64
//go:linkname Fn15249 github.com/goccy/linuxwasm2go/p135.Fn15249
func Fn15249(*base.Module, int64)
//go:linkname Fn15250 github.com/goccy/linuxwasm2go/p136.Fn15250
func Fn15250(*base.Module, int64, int64)
//go:linkname Fn15253 github.com/goccy/linuxwasm2go/p134.Fn15253
func Fn15253(*base.Module, int64, int64, int32)
//go:linkname Fn15291 github.com/goccy/linuxwasm2go/p118.Fn15291
func Fn15291(*base.Module, int64, int32)
//go:linkname Fn15303 github.com/goccy/linuxwasm2go/p49.Fn15303
func Fn15303(*base.Module, int64, int32)
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15939 github.com/goccy/linuxwasm2go/p135.Fn15939
func Fn15939(*base.Module, int64, int32) int32
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15994 github.com/goccy/linuxwasm2go/p133.Fn15994
func Fn15994(*base.Module, int64)
//go:linkname Fn15995 github.com/goccy/linuxwasm2go/p120.Fn15995
func Fn15995(*base.Module, int64, int32) int32
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16144 github.com/goccy/linuxwasm2go/p125.Fn16144
func Fn16144(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16257 github.com/goccy/linuxwasm2go/p98.Fn16257
func Fn16257(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16264 github.com/goccy/linuxwasm2go/p124.Fn16264
func Fn16264(*base.Module, int64, int64, int64) int32
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16286 github.com/goccy/linuxwasm2go/p131.Fn16286
func Fn16286(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16298 github.com/goccy/linuxwasm2go/p136.Fn16298
func Fn16298(*base.Module, int64)
//go:linkname Fn16353 github.com/goccy/linuxwasm2go/p82.Fn16353
func Fn16353(*base.Module, int64, int64, int64) int64
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16415 github.com/goccy/linuxwasm2go/p23.Fn16415
func Fn16415(*base.Module, int64, int64, int32) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16436 github.com/goccy/linuxwasm2go/p59.Fn16436
func Fn16436(*base.Module, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16450 github.com/goccy/linuxwasm2go/p112.Fn16450
func Fn16450(*base.Module, int64)
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16454 github.com/goccy/linuxwasm2go/p130.Fn16454
func Fn16454(*base.Module, int64)
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16469 github.com/goccy/linuxwasm2go/p130.Fn16469
func Fn16469(*base.Module, int64, int64, int64) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16512 github.com/goccy/linuxwasm2go/p32.Fn16512
func Fn16512(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn16514 github.com/goccy/linuxwasm2go/p9.Fn16514
func Fn16514(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17705 github.com/goccy/linuxwasm2go/p8.Fn17705
func Fn17705(*base.Module, int64, int64, int32)
//go:linkname Fn17976 github.com/goccy/linuxwasm2go/p138.Fn17976
func Fn17976(*base.Module, int64, int64, int64)
