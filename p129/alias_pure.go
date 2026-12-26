//go:build !(linux || darwin) || !arm64 && !amd64

package p129

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn200 github.com/goccy/linuxwasm2go/p134.Fn200
func Fn200(*base.Module, int64, int64)
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p132.Fn222
func Fn222(*base.Module, int32)
//go:linkname Fn223 github.com/goccy/linuxwasm2go/p137.Fn223
func Fn223(*base.Module, int64, int64) int64
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn234 github.com/goccy/linuxwasm2go/p31.Fn234
func Fn234(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn271 github.com/goccy/linuxwasm2go/p74.Fn271
func Fn271(*base.Module, int64, int64)
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p85.Fn272
func Fn272(*base.Module, int64, int64)
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p137.Fn423
func Fn423(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p103.Fn505
func Fn505(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn580 github.com/goccy/linuxwasm2go/p124.Fn580
func Fn580(*base.Module, int32, int64, int64) int32
//go:linkname Fn608 github.com/goccy/linuxwasm2go/p134.Fn608
func Fn608(*base.Module, int64)
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p125.Fn610
func Fn610(*base.Module, int64, int64) int32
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
//go:linkname Fn734 github.com/goccy/linuxwasm2go/p100.Fn734
func Fn734(*base.Module, int64, int32, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn754 github.com/goccy/linuxwasm2go/p133.Fn754
func Fn754(*base.Module, int64) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p134.Fn760
func Fn760(*base.Module, int64)
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p104.Fn810
func Fn810(*base.Module, int64, int32, int32) int32
//go:linkname Fn850 github.com/goccy/linuxwasm2go/p135.Fn850
func Fn850(*base.Module, int32) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p109.Fn1046
func Fn1046(*base.Module, int32) int32
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p103.Fn1070
func Fn1070(*base.Module, int64, int32) int64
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
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p79.Fn1242
func Fn1242(*base.Module, int64, int64, int64)
//go:linkname Fn1263 github.com/goccy/linuxwasm2go/p78.Fn1263
func Fn1263(*base.Module, int64)
//go:linkname Fn1286 github.com/goccy/linuxwasm2go/p110.Fn1286
func Fn1286(*base.Module, int64, int64)
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p135.Fn1338
func Fn1338(*base.Module, int32) int32
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p39.Fn1339
func Fn1339(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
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
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p133.Fn1402
func Fn1402(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1444 github.com/goccy/linuxwasm2go/p112.Fn1444
func Fn1444(*base.Module, int64, int32, int32)
//go:linkname Fn1450 github.com/goccy/linuxwasm2go/p135.Fn1450
func Fn1450(*base.Module, int64) int64
//go:linkname Fn1451 github.com/goccy/linuxwasm2go/p135.Fn1451
func Fn1451(*base.Module, int64, int64)
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1487 github.com/goccy/linuxwasm2go/p137.Fn1487
func Fn1487(*base.Module, int64)
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1490 github.com/goccy/linuxwasm2go/p63.Fn1490
func Fn1490(*base.Module, int64, int32) int32
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p135.Fn1493
func Fn1493(*base.Module, int64)
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1498 github.com/goccy/linuxwasm2go/p137.Fn1498
func Fn1498(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1505 github.com/goccy/linuxwasm2go/p136.Fn1505
func Fn1505(*base.Module) int32
//go:linkname Fn1506 github.com/goccy/linuxwasm2go/p125.Fn1506
func Fn1506(*base.Module)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1526 github.com/goccy/linuxwasm2go/p118.Fn1526
func Fn1526(*base.Module, int64, int32, int32)
//go:linkname Fn1528 github.com/goccy/linuxwasm2go/p121.Fn1528
func Fn1528(*base.Module, int64)
//go:linkname Fn1529 github.com/goccy/linuxwasm2go/p137.Fn1529
func Fn1529(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1534 github.com/goccy/linuxwasm2go/p133.Fn1534
func Fn1534(*base.Module, int64)
//go:linkname Fn1535 github.com/goccy/linuxwasm2go/p132.Fn1535
func Fn1535(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1537 github.com/goccy/linuxwasm2go/p137.Fn1537
func Fn1537(*base.Module, int64)
//go:linkname Fn1538 github.com/goccy/linuxwasm2go/p137.Fn1538
func Fn1538(*base.Module, int64)
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1570 github.com/goccy/linuxwasm2go/p136.Fn1570
func Fn1570(*base.Module, int32)
//go:linkname Fn1587 github.com/goccy/linuxwasm2go/p108.Fn1587
func Fn1587(*base.Module, int64)
//go:linkname Fn1589 github.com/goccy/linuxwasm2go/p78.Fn1589
func Fn1589(*base.Module, int32, int64, int64) int32
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p135.Fn1620
func Fn1620(*base.Module)
//go:linkname Fn1621 github.com/goccy/linuxwasm2go/p135.Fn1621
func Fn1621(*base.Module)
//go:linkname Fn1622 github.com/goccy/linuxwasm2go/p134.Fn1622
func Fn1622(*base.Module) int32
//go:linkname Fn1632 github.com/goccy/linuxwasm2go/p137.Fn1632
func Fn1632(*base.Module) int64
//go:linkname Fn1636 github.com/goccy/linuxwasm2go/p112.Fn1636
func Fn1636(*base.Module, int64, int64) int32
//go:linkname Fn1637 github.com/goccy/linuxwasm2go/p114.Fn1637
func Fn1637(*base.Module, int64)
//go:linkname Fn1649 github.com/goccy/linuxwasm2go/p119.Fn1649
func Fn1649(*base.Module, int64) int64
//go:linkname Fn1650 github.com/goccy/linuxwasm2go/p136.Fn1650
func Fn1650(*base.Module, int64, int64, int64) int32
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p78.Fn1675
func Fn1675(*base.Module, int32, int64)
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p137.Fn1727
func Fn1727(*base.Module, int64)
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p114.Fn1728
func Fn1728(*base.Module, int64)
//go:linkname Fn1729 github.com/goccy/linuxwasm2go/p128.Fn1729
func Fn1729(*base.Module, int64)
//go:linkname Fn1730 github.com/goccy/linuxwasm2go/p124.Fn1730
func Fn1730(*base.Module, int64)
//go:linkname Fn1731 github.com/goccy/linuxwasm2go/p137.Fn1731
func Fn1731(*base.Module, int64) int32
//go:linkname Fn1737 github.com/goccy/linuxwasm2go/p75.Fn1737
func Fn1737(*base.Module, int64)
//go:linkname Fn1738 github.com/goccy/linuxwasm2go/p134.Fn1738
func Fn1738(*base.Module, int64) int32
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
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1834 github.com/goccy/linuxwasm2go/p92.Fn1834
func Fn1834(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn1854 github.com/goccy/linuxwasm2go/p102.Fn1854
func Fn1854(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1881 github.com/goccy/linuxwasm2go/p128.Fn1881
func Fn1881(*base.Module, int64, int64, int64)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1920 github.com/goccy/linuxwasm2go/p84.Fn1920
func Fn1920(*base.Module)
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p99.Fn1927
func Fn1927(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p116.Fn1968
func Fn1968(*base.Module, int64)
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p111.Fn1971
func Fn1971(*base.Module)
//go:linkname Fn1972 github.com/goccy/linuxwasm2go/p121.Fn1972
func Fn1972(*base.Module, int64)
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p74.Fn1973
func Fn1973(*base.Module, int32)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p120.Fn1978
func Fn1978(*base.Module, int64)
//go:linkname Fn2036 github.com/goccy/linuxwasm2go/p71.Fn2036
func Fn2036(*base.Module, int64, int32, int64)
//go:linkname Fn2037 github.com/goccy/linuxwasm2go/p97.Fn2037
func Fn2037(*base.Module, int64, int64, int32)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2345 github.com/goccy/linuxwasm2go/p79.Fn2345
func Fn2345(*base.Module, int64) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p127.Fn2628
func Fn2628(*base.Module, int64)
//go:linkname Fn2630 github.com/goccy/linuxwasm2go/p135.Fn2630
func Fn2630(*base.Module, int64)
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2785 github.com/goccy/linuxwasm2go/p50.Fn2785
func Fn2785(*base.Module, int64, int32) int32
//go:linkname Fn2791 github.com/goccy/linuxwasm2go/p84.Fn2791
func Fn2791(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2792 github.com/goccy/linuxwasm2go/p100.Fn2792
func Fn2792(*base.Module, int64) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p103.Fn2857
func Fn2857(*base.Module, int64, int64, int64) int32
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2970 github.com/goccy/linuxwasm2go/p135.Fn2970
func Fn2970(*base.Module, int64, int32) int64
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p137.Fn2971
func Fn2971(*base.Module, int64, int32) int64
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p56.Fn3098
func Fn3098(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p132.Fn3428
func Fn3428(*base.Module, int64, int32)
//go:linkname Fn3434 github.com/goccy/linuxwasm2go/p98.Fn3434
func Fn3434(*base.Module, int64, int32)
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p134.Fn3451
func Fn3451(*base.Module, int64)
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
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3745 github.com/goccy/linuxwasm2go/p90.Fn3745
func Fn3745(*base.Module, int32)
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p113.Fn3753
func Fn3753(*base.Module, int64, int32)
//go:linkname Fn3756 github.com/goccy/linuxwasm2go/p101.Fn3756
func Fn3756(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3779 github.com/goccy/linuxwasm2go/p109.Fn3779
func Fn3779(*base.Module, int64, int64, int32) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3924 github.com/goccy/linuxwasm2go/p101.Fn3924
func Fn3924(*base.Module, int64, int64) int32
//go:linkname Fn3953 github.com/goccy/linuxwasm2go/p84.Fn3953
func Fn3953(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3956 github.com/goccy/linuxwasm2go/p103.Fn3956
func Fn3956(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3957 github.com/goccy/linuxwasm2go/p75.Fn3957
func Fn3957(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3985 github.com/goccy/linuxwasm2go/p17.Fn3985
func Fn3985(*base.Module, int64) int64
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p137.Fn3986
func Fn3986(*base.Module, int64, int64)
//go:linkname Fn3991 github.com/goccy/linuxwasm2go/p102.Fn3991
func Fn3991(*base.Module, int32, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p127.Fn4009
func Fn4009(*base.Module, int64)
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p65.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4043 github.com/goccy/linuxwasm2go/p130.Fn4043
func Fn4043(*base.Module, int64, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p99.Fn4071
func Fn4071(*base.Module, int64, int32, int64, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p101.Fn4073
func Fn4073(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4119 github.com/goccy/linuxwasm2go/p99.Fn4119
func Fn4119(*base.Module, int32, int64, int64, int64, int32) int32
//go:linkname Fn4162 github.com/goccy/linuxwasm2go/p131.Fn4162
func Fn4162(*base.Module, int64, int32) int64
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4166 github.com/goccy/linuxwasm2go/p130.Fn4166
func Fn4166(*base.Module, int64) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p101.Fn4179
func Fn4179(*base.Module, int64, int32, int64) int32
//go:linkname Fn4223 github.com/goccy/linuxwasm2go/p118.Fn4223
func Fn4223(*base.Module, int32, int64, int64) int64
//go:linkname Fn4224 github.com/goccy/linuxwasm2go/p22.Fn4224
func Fn4224(*base.Module, int64, int64, int32) int64
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p99.Fn4240
func Fn4240(*base.Module, int32, int64) int32
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p98.Fn4243
func Fn4243(*base.Module, int32, int64) int32
//go:linkname Fn4290 github.com/goccy/linuxwasm2go/p114.Fn4290
func Fn4290(*base.Module, int64, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4332 github.com/goccy/linuxwasm2go/p134.Fn4332
func Fn4332(*base.Module, int64)
//go:linkname Fn4400 github.com/goccy/linuxwasm2go/p135.Fn4400
func Fn4400(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4490 github.com/goccy/linuxwasm2go/p132.Fn4490
func Fn4490(*base.Module, int32, int64)
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p61.Fn4653
func Fn4653(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4655 github.com/goccy/linuxwasm2go/p116.Fn4655
func Fn4655(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4658 github.com/goccy/linuxwasm2go/p93.Fn4658
func Fn4658(*base.Module, int64, int64, int64) int32
//go:linkname Fn4664 github.com/goccy/linuxwasm2go/p97.Fn4664
func Fn4664(*base.Module, int64, int64, int64) int64
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p135.Fn4692
func Fn4692(*base.Module, int64)
//go:linkname Fn4712 github.com/goccy/linuxwasm2go/p135.Fn4712
func Fn4712(*base.Module, int64, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4798 github.com/goccy/linuxwasm2go/p90.Fn4798
func Fn4798(*base.Module, int64, int64, int64) int64
//go:linkname Fn4838 github.com/goccy/linuxwasm2go/p109.Fn4838
func Fn4838(*base.Module, int64, int64, int32) int64
//go:linkname Fn4850 github.com/goccy/linuxwasm2go/p125.Fn4850
func Fn4850(*base.Module, int64, int64) int32
//go:linkname Fn4883 github.com/goccy/linuxwasm2go/p103.Fn4883
func Fn4883(*base.Module, int64, int64) int32
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5033 github.com/goccy/linuxwasm2go/p66.Fn5033
func Fn5033(*base.Module, int64, int64, int64) int32
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5077 github.com/goccy/linuxwasm2go/p136.Fn5077
func Fn5077(*base.Module, int64)
//go:linkname Fn5161 github.com/goccy/linuxwasm2go/p50.Fn5161
func Fn5161(*base.Module, int32, int64, int32, int64) int32
//go:linkname Fn5371 github.com/goccy/linuxwasm2go/p136.Fn5371
func Fn5371(*base.Module, int64) int64
//go:linkname Fn5381 github.com/goccy/linuxwasm2go/p125.Fn5381
func Fn5381(*base.Module, int64, int64, int64) int64
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p114.Fn5413
func Fn5413(*base.Module, int64, int64, int64)
//go:linkname Fn5429 github.com/goccy/linuxwasm2go/p56.Fn5429
func Fn5429(*base.Module, int64, int64) int32
//go:linkname Fn5494 github.com/goccy/linuxwasm2go/p118.Fn5494
func Fn5494(*base.Module, int64, int64)
//go:linkname Fn5573 github.com/goccy/linuxwasm2go/p91.Fn5573
func Fn5573(*base.Module, int64, int32, int32) int32
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p131.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5795 github.com/goccy/linuxwasm2go/p99.Fn5795
func Fn5795(*base.Module, int64, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5796 github.com/goccy/linuxwasm2go/p104.Fn5796
func Fn5796(*base.Module, int64) int32
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5804 github.com/goccy/linuxwasm2go/p83.Fn5804
func Fn5804(*base.Module, int64)
//go:linkname Fn5805 github.com/goccy/linuxwasm2go/p135.Fn5805
func Fn5805(*base.Module, int64)
//go:linkname Fn5842 github.com/goccy/linuxwasm2go/p124.Fn5842
func Fn5842(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p123.Fn5957
func Fn5957(*base.Module, int64, int32, int64) int64
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p132.Fn5958
func Fn5958(*base.Module, int64, int32) int64
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p71.Fn5962
func Fn5962(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6158 github.com/goccy/linuxwasm2go/p96.Fn6158
func Fn6158(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn6215 github.com/goccy/linuxwasm2go/p19.Fn6215
func Fn6215(*base.Module, int64, int64, int64) int64
//go:linkname Fn6287 github.com/goccy/linuxwasm2go/p87.Fn6287
func Fn6287(*base.Module, int64) int32
//go:linkname Fn6291 github.com/goccy/linuxwasm2go/p80.Fn6291
func Fn6291(*base.Module, int64)
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6473 github.com/goccy/linuxwasm2go/p49.Fn6473
func Fn6473(*base.Module, int64, int64) int32
//go:linkname Fn6476 github.com/goccy/linuxwasm2go/p103.Fn6476
func Fn6476(*base.Module, int64)
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p124.Fn6507
func Fn6507(*base.Module, int64, int32)
//go:linkname Fn6509 github.com/goccy/linuxwasm2go/p122.Fn6509
func Fn6509(*base.Module, int64, int32) int32
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p89.Fn6519
func Fn6519(*base.Module, int64, int32) int32
//go:linkname Fn6524 github.com/goccy/linuxwasm2go/p118.Fn6524
func Fn6524(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn6549 github.com/goccy/linuxwasm2go/p77.Fn6549
func Fn6549(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p130.Fn6551
func Fn6551(*base.Module, int64)
//go:linkname Fn6633 github.com/goccy/linuxwasm2go/p100.Fn6633
func Fn6633(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p70.Fn6760
func Fn6760(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn7015 github.com/goccy/linuxwasm2go/p65.Fn7015
func Fn7015(*base.Module, int64, int32)
//go:linkname Fn7098 github.com/goccy/linuxwasm2go/p95.Fn7098
func Fn7098(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn7102 github.com/goccy/linuxwasm2go/p113.Fn7102
func Fn7102(*base.Module, int64, int32)
//go:linkname Fn7110 github.com/goccy/linuxwasm2go/p91.Fn7110
func Fn7110(*base.Module, int64)
//go:linkname Fn7159 github.com/goccy/linuxwasm2go/p126.Fn7159
func Fn7159(*base.Module, int64)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7266 github.com/goccy/linuxwasm2go/p137.Fn7266
func Fn7266(*base.Module, int64) int32
//go:linkname Fn7268 github.com/goccy/linuxwasm2go/p137.Fn7268
func Fn7268(*base.Module, int64)
//go:linkname Fn7270 github.com/goccy/linuxwasm2go/p137.Fn7270
func Fn7270(*base.Module, int64) int64
//go:linkname Fn7280 github.com/goccy/linuxwasm2go/p137.Fn7280
func Fn7280(*base.Module, int64) int64
//go:linkname Fn7282 github.com/goccy/linuxwasm2go/p134.Fn7282
func Fn7282(*base.Module, int64, int64)
//go:linkname Fn7286 github.com/goccy/linuxwasm2go/p136.Fn7286
func Fn7286(*base.Module, int64) int64
//go:linkname Fn7290 github.com/goccy/linuxwasm2go/p138.Fn7290
func Fn7290(*base.Module, int64) int64
//go:linkname Fn7309 github.com/goccy/linuxwasm2go/p108.Fn7309
func Fn7309(*base.Module, int64)
//go:linkname Fn7426 github.com/goccy/linuxwasm2go/p138.Fn7426
func Fn7426(*base.Module, int64) int32
//go:linkname Fn7692 github.com/goccy/linuxwasm2go/p69.Fn7692
func Fn7692(*base.Module, int32, int64, int64, int64, int32) int64
//go:linkname Fn7780 github.com/goccy/linuxwasm2go/p80.Fn7780
func Fn7780(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn7835 github.com/goccy/linuxwasm2go/p68.Fn7835
func Fn7835(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7837 github.com/goccy/linuxwasm2go/p113.Fn7837
func Fn7837(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7963 github.com/goccy/linuxwasm2go/p135.Fn7963
func Fn7963(*base.Module, int64, int64) int32
//go:linkname Fn7968 github.com/goccy/linuxwasm2go/p135.Fn7968
func Fn7968(*base.Module, int64, int64) int32
//go:linkname Fn7981 github.com/goccy/linuxwasm2go/p134.Fn7981
func Fn7981(*base.Module, int64) int32
//go:linkname Fn8001 github.com/goccy/linuxwasm2go/p134.Fn8001
func Fn8001(*base.Module, int64)
//go:linkname Fn8008 github.com/goccy/linuxwasm2go/p135.Fn8008
func Fn8008(*base.Module, int64) int32
//go:linkname Fn8009 github.com/goccy/linuxwasm2go/p134.Fn8009
func Fn8009(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn8033 github.com/goccy/linuxwasm2go/p130.Fn8033
func Fn8033(*base.Module, int64, int32, int32) int32
//go:linkname Fn8041 github.com/goccy/linuxwasm2go/p134.Fn8041
func Fn8041(*base.Module, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8196 github.com/goccy/linuxwasm2go/p137.Fn8196
func Fn8196(*base.Module, int64) int32
//go:linkname Fn8244 github.com/goccy/linuxwasm2go/p130.Fn8244
func Fn8244(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8401 github.com/goccy/linuxwasm2go/p58.Fn8401
func Fn8401(*base.Module, int64) int32
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8739 github.com/goccy/linuxwasm2go/p135.Fn8739
func Fn8739(*base.Module, int64, int32)
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8753 github.com/goccy/linuxwasm2go/p103.Fn8753
func Fn8753(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8763 github.com/goccy/linuxwasm2go/p126.Fn8763
func Fn8763(*base.Module, int64, int64) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8775 github.com/goccy/linuxwasm2go/p84.Fn8775
func Fn8775(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8779 github.com/goccy/linuxwasm2go/p136.Fn8779
func Fn8779(*base.Module, int64, int32, int32) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8794 github.com/goccy/linuxwasm2go/p126.Fn8794
func Fn8794(*base.Module, int64, int32, int64) int32
//go:linkname Fn8801 github.com/goccy/linuxwasm2go/p103.Fn8801
func Fn8801(*base.Module, int64, int64, int64) int64
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8832 github.com/goccy/linuxwasm2go/p89.Fn8832
func Fn8832(*base.Module, int64, int64)
//go:linkname Fn8843 github.com/goccy/linuxwasm2go/p90.Fn8843
func Fn8843(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8897 github.com/goccy/linuxwasm2go/p126.Fn8897
func Fn8897(*base.Module, int64) int64
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8910 github.com/goccy/linuxwasm2go/p128.Fn8910
func Fn8910(*base.Module, int64, int64, int64) int64
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn9032 github.com/goccy/linuxwasm2go/p87.Fn9032
func Fn9032(*base.Module, int64)
//go:linkname Fn9098 github.com/goccy/linuxwasm2go/p73.Fn9098
func Fn9098(*base.Module, int64, int64)
//go:linkname Fn9139 github.com/goccy/linuxwasm2go/p91.Fn9139
func Fn9139(*base.Module, int64) int64
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p136.Fn9176
func Fn9176(*base.Module, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p135.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9376 github.com/goccy/linuxwasm2go/p104.Fn9376
func Fn9376(*base.Module) int64
//go:linkname Fn9385 github.com/goccy/linuxwasm2go/p120.Fn9385
func Fn9385(*base.Module, int64, int64)
//go:linkname Fn9448 github.com/goccy/linuxwasm2go/p128.Fn9448
func Fn9448(*base.Module, int64)
//go:linkname Fn9629 github.com/goccy/linuxwasm2go/p130.Fn9629
func Fn9629(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9735 github.com/goccy/linuxwasm2go/p122.Fn9735
func Fn9735(*base.Module, int64, int64)
//go:linkname Fn9736 github.com/goccy/linuxwasm2go/p101.Fn9736
func Fn9736(*base.Module, int64, int64)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10050 github.com/goccy/linuxwasm2go/p136.Fn10050
func Fn10050(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10149 github.com/goccy/linuxwasm2go/p132.Fn10149
func Fn10149(*base.Module, int64, int64) int32
//go:linkname Fn10150 github.com/goccy/linuxwasm2go/p63.Fn10150
func Fn10150(*base.Module, int64, int64) int32
//go:linkname Fn10416 github.com/goccy/linuxwasm2go/p112.Fn10416
func Fn10416(*base.Module, int64, int64) int32
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10698 github.com/goccy/linuxwasm2go/p94.Fn10698
func Fn10698(*base.Module, int64)
//go:linkname Fn10719 github.com/goccy/linuxwasm2go/p89.Fn10719
func Fn10719(*base.Module, int64, int64)
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10808 github.com/goccy/linuxwasm2go/p106.Fn10808
func Fn10808(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10830 github.com/goccy/linuxwasm2go/p57.Fn10830
func Fn10830(*base.Module, int64, int32) int32
//go:linkname Fn10965 github.com/goccy/linuxwasm2go/p92.Fn10965
func Fn10965(*base.Module, int64) int32
//go:linkname Fn11163 github.com/goccy/linuxwasm2go/p95.Fn11163
func Fn11163(*base.Module, int64, int64)
//go:linkname Fn11167 github.com/goccy/linuxwasm2go/p127.Fn11167
func Fn11167(*base.Module)
//go:linkname Fn11270 github.com/goccy/linuxwasm2go/p98.Fn11270
func Fn11270(*base.Module, int64, int32) int32
//go:linkname Fn11652 github.com/goccy/linuxwasm2go/p121.Fn11652
func Fn11652(*base.Module, int64, int32, int64)
//go:linkname Fn11693 github.com/goccy/linuxwasm2go/p76.Fn11693
func Fn11693(*base.Module, int64, int64)
//go:linkname Fn11700 github.com/goccy/linuxwasm2go/p89.Fn11700
func Fn11700(*base.Module, int64)
//go:linkname Fn11854 github.com/goccy/linuxwasm2go/p91.Fn11854
func Fn11854(*base.Module, int64) int32
//go:linkname Fn11883 github.com/goccy/linuxwasm2go/p119.Fn11883
func Fn11883(*base.Module, int64, int32, int64) int64
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p131.Fn11884
func Fn11884(*base.Module, int64)
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p104.Fn11892
func Fn11892(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11926 github.com/goccy/linuxwasm2go/p91.Fn11926
func Fn11926(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12002 github.com/goccy/linuxwasm2go/p94.Fn12002
func Fn12002(*base.Module, int64, int64, int64) int32
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12180 github.com/goccy/linuxwasm2go/p104.Fn12180
func Fn12180(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12187 github.com/goccy/linuxwasm2go/p103.Fn12187
func Fn12187(*base.Module, int64, int64) int32
//go:linkname Fn12255 github.com/goccy/linuxwasm2go/p108.Fn12255
func Fn12255(*base.Module, int64, int64) int32
//go:linkname Fn12256 github.com/goccy/linuxwasm2go/p124.Fn12256
func Fn12256(*base.Module, int64, int64)
//go:linkname Fn12264 github.com/goccy/linuxwasm2go/p79.Fn12264
func Fn12264(*base.Module, int64, int64, int64) int32
//go:linkname Fn12265 github.com/goccy/linuxwasm2go/p79.Fn12265
func Fn12265(*base.Module, int64, int32, int64) int32
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12303 github.com/goccy/linuxwasm2go/p122.Fn12303
func Fn12303(*base.Module, int64) int32
//go:linkname Fn12317 github.com/goccy/linuxwasm2go/p114.Fn12317
func Fn12317(*base.Module, int64)
//go:linkname Fn12320 github.com/goccy/linuxwasm2go/p93.Fn12320
func Fn12320(*base.Module, int64)
//go:linkname Fn12339 github.com/goccy/linuxwasm2go/p100.Fn12339
func Fn12339(*base.Module, int64, int32, int64) int32
//go:linkname Fn12354 github.com/goccy/linuxwasm2go/p53.Fn12354
func Fn12354(*base.Module, int64) int32
//go:linkname Fn12358 github.com/goccy/linuxwasm2go/p45.Fn12358
func Fn12358(*base.Module, int64, int32, int64)
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12361 github.com/goccy/linuxwasm2go/p85.Fn12361
func Fn12361(*base.Module, int64)
//go:linkname Fn12365 github.com/goccy/linuxwasm2go/p63.Fn12365
func Fn12365(*base.Module, int32, int64, int32, int64, int32, int32) int64
//go:linkname Fn12401 github.com/goccy/linuxwasm2go/p123.Fn12401
func Fn12401(*base.Module, int64, int64, int64)
//go:linkname Fn12434 github.com/goccy/linuxwasm2go/p101.Fn12434
func Fn12434(*base.Module, int64)
//go:linkname Fn12435 github.com/goccy/linuxwasm2go/p74.Fn12435
func Fn12435(*base.Module, int64, int32)
//go:linkname Fn12439 github.com/goccy/linuxwasm2go/p54.Fn12439
func Fn12439(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn12493 github.com/goccy/linuxwasm2go/p106.Fn12493
func Fn12493(*base.Module, int64)
//go:linkname Fn12823 github.com/goccy/linuxwasm2go/p107.Fn12823
func Fn12823(*base.Module, int64, int64, int64) int32
//go:linkname Fn12978 github.com/goccy/linuxwasm2go/p111.Fn12978
func Fn12978(*base.Module, int64, int64, int32)
//go:linkname Fn12979 github.com/goccy/linuxwasm2go/p112.Fn12979
func Fn12979(*base.Module, int64, int64)
//go:linkname Fn13012 github.com/goccy/linuxwasm2go/p76.Fn13012
func Fn13012(*base.Module, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn13057 github.com/goccy/linuxwasm2go/p136.Fn13057
func Fn13057(*base.Module, int64)
//go:linkname Fn13058 github.com/goccy/linuxwasm2go/p136.Fn13058
func Fn13058(*base.Module, int64)
//go:linkname Fn13107 github.com/goccy/linuxwasm2go/p128.Fn13107
func Fn13107(*base.Module, int64, int32) int32
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13111 github.com/goccy/linuxwasm2go/p120.Fn13111
func Fn13111(*base.Module, int64, int32, int32, int32)
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13124 github.com/goccy/linuxwasm2go/p130.Fn13124
func Fn13124(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13321 github.com/goccy/linuxwasm2go/p114.Fn13321
func Fn13321(*base.Module, int64, int32) int32
//go:linkname Fn13322 github.com/goccy/linuxwasm2go/p116.Fn13322
func Fn13322(*base.Module, int64, int32)
//go:linkname Fn13337 github.com/goccy/linuxwasm2go/p125.Fn13337
func Fn13337(*base.Module, int64, int32) int64
//go:linkname Fn13388 github.com/goccy/linuxwasm2go/p42.Fn13388
func Fn13388(*base.Module, int64, int64, int32) int32
//go:linkname Fn13413 github.com/goccy/linuxwasm2go/p65.Fn13413
func Fn13413(*base.Module, int64, int64) int32
//go:linkname Fn13422 github.com/goccy/linuxwasm2go/p128.Fn13422
func Fn13422(*base.Module, int64, int64, int32) int32
//go:linkname Fn13939 github.com/goccy/linuxwasm2go/p138.Fn13939
func Fn13939(*base.Module, int64)
//go:linkname Fn14028 github.com/goccy/linuxwasm2go/p104.Fn14028
func Fn14028(*base.Module, int64, int64, int64) int32
//go:linkname Fn14054 github.com/goccy/linuxwasm2go/p118.Fn14054
func Fn14054(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn14067 github.com/goccy/linuxwasm2go/p115.Fn14067
func Fn14067(*base.Module, int64, int64, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn14071 github.com/goccy/linuxwasm2go/p107.Fn14071
func Fn14071(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn14145 github.com/goccy/linuxwasm2go/p31.Fn14145
func Fn14145(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn14159 github.com/goccy/linuxwasm2go/p117.Fn14159
func Fn14159(*base.Module, int64, int64)
//go:linkname Fn14180 github.com/goccy/linuxwasm2go/p122.Fn14180
func Fn14180(*base.Module, int64)
//go:linkname Fn14243 github.com/goccy/linuxwasm2go/p49.Fn14243
func Fn14243(*base.Module, int64, int64, int32) int32
//go:linkname Fn14293 github.com/goccy/linuxwasm2go/p120.Fn14293
func Fn14293(*base.Module, int64) int64
//go:linkname Fn14295 github.com/goccy/linuxwasm2go/p118.Fn14295
func Fn14295(*base.Module, int64) int64
//go:linkname Fn14378 github.com/goccy/linuxwasm2go/p83.Fn14378
func Fn14378(*base.Module, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14398 github.com/goccy/linuxwasm2go/p91.Fn14398
func Fn14398(*base.Module, int64, int64) int32
//go:linkname Fn14439 github.com/goccy/linuxwasm2go/p104.Fn14439
func Fn14439(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn14485 github.com/goccy/linuxwasm2go/p114.Fn14485
func Fn14485(*base.Module, int64, int32, int32) int32
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p132.Fn14540
func Fn14540(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn14650 github.com/goccy/linuxwasm2go/p74.Fn14650
func Fn14650(*base.Module, int64, int64, int32) int32
//go:linkname Fn14707 github.com/goccy/linuxwasm2go/p120.Fn14707
func Fn14707(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn14709 github.com/goccy/linuxwasm2go/p60.Fn14709
func Fn14709(*base.Module, int64, int64, int64) int32
//go:linkname Fn14949 github.com/goccy/linuxwasm2go/p134.Fn14949
func Fn14949(*base.Module, int64, int32, int32)
//go:linkname Fn14972 github.com/goccy/linuxwasm2go/p120.Fn14972
func Fn14972(*base.Module, int64, int64, int64)
//go:linkname Fn14973 github.com/goccy/linuxwasm2go/p91.Fn14973
func Fn14973(*base.Module, int64, int64)
//go:linkname Fn14978 github.com/goccy/linuxwasm2go/p120.Fn14978
func Fn14978(*base.Module, int64, int64)
//go:linkname Fn14999 github.com/goccy/linuxwasm2go/p81.Fn14999
func Fn14999(*base.Module, int64)
//go:linkname Fn15018 github.com/goccy/linuxwasm2go/p115.Fn15018
func Fn15018(*base.Module, int64, int32)
//go:linkname Fn15020 github.com/goccy/linuxwasm2go/p125.Fn15020
func Fn15020(*base.Module, int64)
//go:linkname Fn15021 github.com/goccy/linuxwasm2go/p125.Fn15021
func Fn15021(*base.Module, int64)
//go:linkname Fn15026 github.com/goccy/linuxwasm2go/p84.Fn15026
func Fn15026(*base.Module, int64)
//go:linkname Fn15028 github.com/goccy/linuxwasm2go/p118.Fn15028
func Fn15028(*base.Module, int64)
//go:linkname Fn15029 github.com/goccy/linuxwasm2go/p130.Fn15029
func Fn15029(*base.Module, int64)
//go:linkname Fn15057 github.com/goccy/linuxwasm2go/p138.Fn15057
func Fn15057(*base.Module, int32, int64)
//go:linkname Fn15194 github.com/goccy/linuxwasm2go/p133.Fn15194
func Fn15194(*base.Module, int64, int64)
//go:linkname Fn15198 github.com/goccy/linuxwasm2go/p82.Fn15198
func Fn15198(*base.Module, int64, int64) int64
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15770 github.com/goccy/linuxwasm2go/p97.Fn15770
func Fn15770(*base.Module, int64, int32)
//go:linkname Fn15771 github.com/goccy/linuxwasm2go/p128.Fn15771
func Fn15771(*base.Module, int64)
//go:linkname Fn15772 github.com/goccy/linuxwasm2go/p80.Fn15772
func Fn15772(*base.Module, int64, int64)
//go:linkname Fn15785 github.com/goccy/linuxwasm2go/p45.Fn15785
func Fn15785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15833 github.com/goccy/linuxwasm2go/p85.Fn15833
func Fn15833(*base.Module, int64, int32) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16046 github.com/goccy/linuxwasm2go/p112.Fn16046
func Fn16046(*base.Module, int64)
//go:linkname Fn16128 github.com/goccy/linuxwasm2go/p114.Fn16128
func Fn16128(*base.Module, int64)
//go:linkname Fn16205 github.com/goccy/linuxwasm2go/p73.Fn16205
func Fn16205(*base.Module, int64, int64) int32
//go:linkname Fn16253 github.com/goccy/linuxwasm2go/p117.Fn16253
func Fn16253(*base.Module, int64)
//go:linkname Fn16256 github.com/goccy/linuxwasm2go/p138.Fn16256
func Fn16256(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16282 github.com/goccy/linuxwasm2go/p136.Fn16282
func Fn16282(*base.Module, int64, int64, int64)
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16286 github.com/goccy/linuxwasm2go/p131.Fn16286
func Fn16286(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16348 github.com/goccy/linuxwasm2go/p96.Fn16348
func Fn16348(*base.Module, int64)
//go:linkname Fn16364 github.com/goccy/linuxwasm2go/p110.Fn16364
func Fn16364(*base.Module, int64, int64) int64
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16375 github.com/goccy/linuxwasm2go/p100.Fn16375
func Fn16375(*base.Module, int64, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16435 github.com/goccy/linuxwasm2go/p136.Fn16435
func Fn16435(*base.Module, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16480 github.com/goccy/linuxwasm2go/p47.Fn16480
func Fn16480(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn16483 github.com/goccy/linuxwasm2go/p49.Fn16483
func Fn16483(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn16569 github.com/goccy/linuxwasm2go/p93.Fn16569
func Fn16569(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17976 github.com/goccy/linuxwasm2go/p138.Fn17976
func Fn17976(*base.Module, int64, int64, int64)
