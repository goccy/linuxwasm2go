//go:build !(linux || darwin) || !arm64 && !amd64

package p130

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
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p132.Fn222
func Fn222(*base.Module, int32)
//go:linkname Fn223 github.com/goccy/linuxwasm2go/p137.Fn223
func Fn223(*base.Module, int64, int64) int64
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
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
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn479 github.com/goccy/linuxwasm2go/p93.Fn479
func Fn479(*base.Module, int32)
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p136.Fn524
func Fn524(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn543 github.com/goccy/linuxwasm2go/p112.Fn543
func Fn543(*base.Module, int64, int32) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p132.Fn589
func Fn589(*base.Module, int64, int32, int32)
//go:linkname Fn603 github.com/goccy/linuxwasm2go/p6.Fn603
func Fn603(*base.Module, int64, int64)
//go:linkname Fn719 github.com/goccy/linuxwasm2go/p116.Fn719
func Fn719(*base.Module, int64, int32) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn734 github.com/goccy/linuxwasm2go/p100.Fn734
func Fn734(*base.Module, int64, int32, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn751 github.com/goccy/linuxwasm2go/p135.Fn751
func Fn751(*base.Module, int64)
//go:linkname Fn754 github.com/goccy/linuxwasm2go/p133.Fn754
func Fn754(*base.Module, int64) int32
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn848 github.com/goccy/linuxwasm2go/p136.Fn848
func Fn848(*base.Module, int64, int32) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p136.Fn917
func Fn917(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn918 github.com/goccy/linuxwasm2go/p70.Fn918
func Fn918(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p127.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn964 github.com/goccy/linuxwasm2go/p138.Fn964
func Fn964(*base.Module, int64, int64) int32
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn970 github.com/goccy/linuxwasm2go/p135.Fn970
func Fn970(*base.Module, int64, int64) int32
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p110.Fn1016
func Fn1016(*base.Module, int64, int64)
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p133.Fn1033
func Fn1033(*base.Module, int64)
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1057 github.com/goccy/linuxwasm2go/p133.Fn1057
func Fn1057(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1064 github.com/goccy/linuxwasm2go/p126.Fn1064
func Fn1064(*base.Module, int64, int32)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p100.Fn1080
func Fn1080(*base.Module, int64, int32) int64
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p97.Fn1081
func Fn1081(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1175 github.com/goccy/linuxwasm2go/p90.Fn1175
func Fn1175(*base.Module, int64) int32
//go:linkname Fn1254 github.com/goccy/linuxwasm2go/p86.Fn1254
func Fn1254(*base.Module, int64) int32
//go:linkname Fn1280 github.com/goccy/linuxwasm2go/p97.Fn1280
func Fn1280(*base.Module, int64, int32)
//go:linkname Fn1309 github.com/goccy/linuxwasm2go/p93.Fn1309
func Fn1309(*base.Module, int64)
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p39.Fn1339
func Fn1339(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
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
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p137.Fn1396
func Fn1396(*base.Module, int64) int64
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p135.Fn1397
func Fn1397(*base.Module, int64, int64)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p76.Fn1445
func Fn1445(*base.Module, int64, int32, int32, int32, int64, int32)
//go:linkname Fn1446 github.com/goccy/linuxwasm2go/p77.Fn1446
func Fn1446(*base.Module, int64, int32, int64)
//go:linkname Fn1447 github.com/goccy/linuxwasm2go/p107.Fn1447
func Fn1447(*base.Module, int64, int64, int32)
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p137.Fn1464
func Fn1464(*base.Module, int32) int32
//go:linkname Fn1465 github.com/goccy/linuxwasm2go/p126.Fn1465
func Fn1465(*base.Module) int32
//go:linkname Fn1466 github.com/goccy/linuxwasm2go/p131.Fn1466
func Fn1466(*base.Module, int32, int32) int32
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p50.Fn1501
func Fn1501(*base.Module, int64, int32, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
//go:linkname Fn1504 github.com/goccy/linuxwasm2go/p112.Fn1504
func Fn1504(*base.Module)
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
//go:linkname Fn1515 github.com/goccy/linuxwasm2go/p136.Fn1515
func Fn1515(*base.Module, int64) int32
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1521 github.com/goccy/linuxwasm2go/p100.Fn1521
func Fn1521(*base.Module, int64, int32, int64)
//go:linkname Fn1524 github.com/goccy/linuxwasm2go/p137.Fn1524
func Fn1524(*base.Module, int64, int32, int32) int32
//go:linkname Fn1530 github.com/goccy/linuxwasm2go/p134.Fn1530
func Fn1530(*base.Module, int64)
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
//go:linkname Fn1539 github.com/goccy/linuxwasm2go/p137.Fn1539
func Fn1539(*base.Module, int64) int64
//go:linkname Fn1542 github.com/goccy/linuxwasm2go/p137.Fn1542
func Fn1542(*base.Module, int64, int64)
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
//go:linkname Fn1609 github.com/goccy/linuxwasm2go/p88.Fn1609
func Fn1609(*base.Module, int64)
//go:linkname Fn1613 github.com/goccy/linuxwasm2go/p132.Fn1613
func Fn1613(*base.Module, int64, int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p135.Fn1620
func Fn1620(*base.Module)
//go:linkname Fn1621 github.com/goccy/linuxwasm2go/p135.Fn1621
func Fn1621(*base.Module)
//go:linkname Fn1622 github.com/goccy/linuxwasm2go/p134.Fn1622
func Fn1622(*base.Module) int32
//go:linkname Fn1624 github.com/goccy/linuxwasm2go/p137.Fn1624
func Fn1624(*base.Module, int64, int64)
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
//go:linkname Fn1652 github.com/goccy/linuxwasm2go/p136.Fn1652
func Fn1652(*base.Module, int64) int64
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1667 github.com/goccy/linuxwasm2go/p115.Fn1667
func Fn1667(*base.Module, int64)
//go:linkname Fn1670 github.com/goccy/linuxwasm2go/p119.Fn1670
func Fn1670(*base.Module, int32, int64) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p137.Fn1727
func Fn1727(*base.Module, int64)
//go:linkname Fn1731 github.com/goccy/linuxwasm2go/p137.Fn1731
func Fn1731(*base.Module, int64) int32
//go:linkname Fn1737 github.com/goccy/linuxwasm2go/p75.Fn1737
func Fn1737(*base.Module, int64)
//go:linkname Fn1738 github.com/goccy/linuxwasm2go/p134.Fn1738
func Fn1738(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p134.Fn1739
func Fn1739(*base.Module, int64, int32)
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
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1854 github.com/goccy/linuxwasm2go/p102.Fn1854
func Fn1854(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p133.Fn1873
func Fn1873(*base.Module, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1902 github.com/goccy/linuxwasm2go/p105.Fn1902
func Fn1902(*base.Module, int64, int32)
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1922 github.com/goccy/linuxwasm2go/p128.Fn1922
func Fn1922(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p99.Fn1927
func Fn1927(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1929 github.com/goccy/linuxwasm2go/p132.Fn1929
func Fn1929(*base.Module, int64) int32
//go:linkname Fn1931 github.com/goccy/linuxwasm2go/p133.Fn1931
func Fn1931(*base.Module, int64) int64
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
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p120.Fn1978
func Fn1978(*base.Module, int64)
//go:linkname Fn2046 github.com/goccy/linuxwasm2go/p127.Fn2046
func Fn2046(*base.Module, int64, int64, int32) int32
//go:linkname Fn2066 github.com/goccy/linuxwasm2go/p69.Fn2066
func Fn2066(*base.Module, int32, int64, int64) int32
//go:linkname Fn2079 github.com/goccy/linuxwasm2go/p110.Fn2079
func Fn2079(*base.Module, int64)
//go:linkname Fn2156 github.com/goccy/linuxwasm2go/p114.Fn2156
func Fn2156(*base.Module, int64, int32, int64)
//go:linkname Fn2158 github.com/goccy/linuxwasm2go/p116.Fn2158
func Fn2158(*base.Module, int64, int32)
//go:linkname Fn2159 github.com/goccy/linuxwasm2go/p104.Fn2159
func Fn2159(*base.Module, int64, int64, int32) int32
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2184 github.com/goccy/linuxwasm2go/p138.Fn2184
func Fn2184(*base.Module) int32
//go:linkname Fn2265 github.com/goccy/linuxwasm2go/p102.Fn2265
func Fn2265(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p126.Fn2318
func Fn2318(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p127.Fn2628
func Fn2628(*base.Module, int64)
//go:linkname Fn2642 github.com/goccy/linuxwasm2go/p23.Fn2642
func Fn2642(*base.Module, int64, int64) int64
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p126.Fn2741
func Fn2741(*base.Module, int64, int32) int32
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p132.Fn2782
func Fn2782(*base.Module, int64, int32) int32
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2840 github.com/goccy/linuxwasm2go/p98.Fn2840
func Fn2840(*base.Module, int32)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p98.Fn2853
func Fn2853(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p83.Fn2866
func Fn2866(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn2884 github.com/goccy/linuxwasm2go/p78.Fn2884
func Fn2884(*base.Module, int64)
//go:linkname Fn2887 github.com/goccy/linuxwasm2go/p46.Fn2887
func Fn2887(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2980 github.com/goccy/linuxwasm2go/p133.Fn2980
func Fn2980(*base.Module, int64, int64) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn2994 github.com/goccy/linuxwasm2go/p105.Fn2994
func Fn2994(*base.Module, int64, int64) int32
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3100 github.com/goccy/linuxwasm2go/p61.Fn3100
func Fn3100(*base.Module, int64) int32
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3181 github.com/goccy/linuxwasm2go/p112.Fn3181
func Fn3181(*base.Module, int64, int64, int32) int32
//go:linkname Fn3201 github.com/goccy/linuxwasm2go/p70.Fn3201
func Fn3201(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p100.Fn3203
func Fn3203(*base.Module, int64, int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p100.Fn3204
func Fn3204(*base.Module, int64, int64) int32
//go:linkname Fn3206 github.com/goccy/linuxwasm2go/p40.Fn3206
func Fn3206(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3213 github.com/goccy/linuxwasm2go/p102.Fn3213
func Fn3213(*base.Module, int64, int64, int64) int32
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3252 github.com/goccy/linuxwasm2go/p105.Fn3252
func Fn3252(*base.Module, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn3259 github.com/goccy/linuxwasm2go/p36.Fn3259
func Fn3259(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3367 github.com/goccy/linuxwasm2go/p76.Fn3367
func Fn3367(*base.Module, int64, int64) int32
//go:linkname Fn3386 github.com/goccy/linuxwasm2go/p87.Fn3386
func Fn3386(*base.Module, int64, int32) int32
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p72.Fn3398
func Fn3398(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3465 github.com/goccy/linuxwasm2go/p121.Fn3465
func Fn3465(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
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
//go:linkname Fn3609 github.com/goccy/linuxwasm2go/p70.Fn3609
func Fn3609(*base.Module, int64, int64)
//go:linkname Fn3624 github.com/goccy/linuxwasm2go/p77.Fn3624
func Fn3624(*base.Module, int64, int32, int64) int64
//go:linkname Fn3731 github.com/goccy/linuxwasm2go/p92.Fn3731
func Fn3731(*base.Module, int64, int64, int64) int64
//go:linkname Fn3778 github.com/goccy/linuxwasm2go/p129.Fn3778
func Fn3778(*base.Module, int64, int64, int32) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3857 github.com/goccy/linuxwasm2go/p127.Fn3857
func Fn3857(*base.Module, int64)
//go:linkname Fn3904 github.com/goccy/linuxwasm2go/p111.Fn3904
func Fn3904(*base.Module, int64, int32) int32
//go:linkname Fn3910 github.com/goccy/linuxwasm2go/p96.Fn3910
func Fn3910(*base.Module, int64, int32, int32) int32
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3944 github.com/goccy/linuxwasm2go/p136.Fn3944
func Fn3944(*base.Module, int64, int64, int32) int64
//go:linkname Fn3953 github.com/goccy/linuxwasm2go/p84.Fn3953
func Fn3953(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3957 github.com/goccy/linuxwasm2go/p75.Fn3957
func Fn3957(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3994 github.com/goccy/linuxwasm2go/p113.Fn3994
func Fn3994(*base.Module, int64, int64, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p118.Fn4005
func Fn4005(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p55.Fn4014
func Fn4014(*base.Module, int64, int64, int64) int64
//go:linkname Fn4019 github.com/goccy/linuxwasm2go/p138.Fn4019
func Fn4019(*base.Module, int64, int64)
//go:linkname Fn4022 github.com/goccy/linuxwasm2go/p93.Fn4022
func Fn4022(*base.Module, int64, int64) int64
//go:linkname Fn4047 github.com/goccy/linuxwasm2go/p108.Fn4047
func Fn4047(*base.Module, int64) int32
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p101.Fn4179
func Fn4179(*base.Module, int64, int32, int64) int32
//go:linkname Fn4224 github.com/goccy/linuxwasm2go/p22.Fn4224
func Fn4224(*base.Module, int64, int64, int32) int64
//go:linkname Fn4271 github.com/goccy/linuxwasm2go/p117.Fn4271
func Fn4271(*base.Module, int64, int64, int32, int32)
//go:linkname Fn4275 github.com/goccy/linuxwasm2go/p137.Fn4275
func Fn4275(*base.Module, int32) int32
//go:linkname Fn4276 github.com/goccy/linuxwasm2go/p39.Fn4276
func Fn4276(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4278 github.com/goccy/linuxwasm2go/p15.Fn4278
func Fn4278(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn4286 github.com/goccy/linuxwasm2go/p38.Fn4286
func Fn4286(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4334 github.com/goccy/linuxwasm2go/p116.Fn4334
func Fn4334(*base.Module, int64)
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p136.Fn4366
func Fn4366(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4373 github.com/goccy/linuxwasm2go/p102.Fn4373
func Fn4373(*base.Module, int64) int64
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4406 github.com/goccy/linuxwasm2go/p120.Fn4406
func Fn4406(*base.Module, int64)
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p131.Fn4410
func Fn4410(*base.Module, int64)
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p134.Fn4415
func Fn4415(*base.Module) int32
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4422 github.com/goccy/linuxwasm2go/p117.Fn4422
func Fn4422(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4501 github.com/goccy/linuxwasm2go/p133.Fn4501
func Fn4501(*base.Module, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p128.Fn4543
func Fn4543(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p61.Fn4653
func Fn4653(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p135.Fn4692
func Fn4692(*base.Module, int64)
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4743 github.com/goccy/linuxwasm2go/p103.Fn4743
func Fn4743(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p111.Fn4812
func Fn4812(*base.Module, int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p133.Fn4997
func Fn4997(*base.Module, int64, int32)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5009 github.com/goccy/linuxwasm2go/p128.Fn5009
func Fn5009(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p138.Fn5036
func Fn5036(*base.Module, int64) int32
//go:linkname Fn5080 github.com/goccy/linuxwasm2go/p133.Fn5080
func Fn5080(*base.Module, int64)
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p83.Fn5083
func Fn5083(*base.Module, int64)
//go:linkname Fn5088 github.com/goccy/linuxwasm2go/p125.Fn5088
func Fn5088(*base.Module, int64, int64)
//go:linkname Fn5101 github.com/goccy/linuxwasm2go/p102.Fn5101
func Fn5101(*base.Module, int64, int64)
//go:linkname Fn5161 github.com/goccy/linuxwasm2go/p50.Fn5161
func Fn5161(*base.Module, int32, int64, int32, int64) int32
//go:linkname Fn5299 github.com/goccy/linuxwasm2go/p116.Fn5299
func Fn5299(*base.Module, int64, int64)
//go:linkname Fn5409 github.com/goccy/linuxwasm2go/p95.Fn5409
func Fn5409(*base.Module, int64, int64) int32
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p89.Fn5419
func Fn5419(*base.Module, int64, int64, int64)
//go:linkname Fn5452 github.com/goccy/linuxwasm2go/p98.Fn5452
func Fn5452(*base.Module, int64, int32)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5790 github.com/goccy/linuxwasm2go/p135.Fn5790
func Fn5790(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5845 github.com/goccy/linuxwasm2go/p136.Fn5845
func Fn5845(*base.Module, int64, int64) int64
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p137.Fn5846
func Fn5846(*base.Module, int64)
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p113.Fn5993
func Fn5993(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6089 github.com/goccy/linuxwasm2go/p113.Fn6089
func Fn6089(*base.Module, int64, int64) int32
//go:linkname Fn6096 github.com/goccy/linuxwasm2go/p101.Fn6096
func Fn6096(*base.Module, int64, int64, int32) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p62.Fn6110
func Fn6110(*base.Module, int64, int64, int64) int32
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p134.Fn6146
func Fn6146(*base.Module, int64, int64) int32
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p38.Fn6152
func Fn6152(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6401 github.com/goccy/linuxwasm2go/p108.Fn6401
func Fn6401(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6409 github.com/goccy/linuxwasm2go/p114.Fn6409
func Fn6409(*base.Module, int64, int64, int64) int32
//go:linkname Fn6410 github.com/goccy/linuxwasm2go/p9.Fn6410
func Fn6410(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p41.Fn6887
func Fn6887(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7015 github.com/goccy/linuxwasm2go/p65.Fn7015
func Fn7015(*base.Module, int64, int32)
//go:linkname Fn7260 github.com/goccy/linuxwasm2go/p65.Fn7260
func Fn7260(*base.Module, int64) int32
//go:linkname Fn7285 github.com/goccy/linuxwasm2go/p109.Fn7285
func Fn7285(*base.Module, int64, int64)
//go:linkname Fn7367 github.com/goccy/linuxwasm2go/p105.Fn7367
func Fn7367(*base.Module, int64, int64) int64
//go:linkname Fn7400 github.com/goccy/linuxwasm2go/p126.Fn7400
func Fn7400(*base.Module, int64, int32) int64
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p97.Fn7514
func Fn7514(*base.Module, int64, int32, int64) int32
//go:linkname Fn7602 github.com/goccy/linuxwasm2go/p80.Fn7602
func Fn7602(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn7667 github.com/goccy/linuxwasm2go/p137.Fn7667
func Fn7667(*base.Module, int64, int32) int64
//go:linkname Fn7692 github.com/goccy/linuxwasm2go/p69.Fn7692
func Fn7692(*base.Module, int32, int64, int64, int64, int32) int64
//go:linkname Fn7733 github.com/goccy/linuxwasm2go/p119.Fn7733
func Fn7733(*base.Module, int64, int64)
//go:linkname Fn7783 github.com/goccy/linuxwasm2go/p74.Fn7783
func Fn7783(*base.Module, int32, int64, int64, int32, int64) int32
//go:linkname Fn7785 github.com/goccy/linuxwasm2go/p86.Fn7785
func Fn7785(*base.Module, int32, int64, int64, int64, int64) int32
//go:linkname Fn7787 github.com/goccy/linuxwasm2go/p81.Fn7787
func Fn7787(*base.Module, int32, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7899 github.com/goccy/linuxwasm2go/p128.Fn7899
func Fn7899(*base.Module, int64) int64
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7966 github.com/goccy/linuxwasm2go/p135.Fn7966
func Fn7966(*base.Module, int64)
//go:linkname Fn7967 github.com/goccy/linuxwasm2go/p135.Fn7967
func Fn7967(*base.Module, int64) int32
//go:linkname Fn7992 github.com/goccy/linuxwasm2go/p135.Fn7992
func Fn7992(*base.Module, int64, int32, int64) int32
//go:linkname Fn7993 github.com/goccy/linuxwasm2go/p133.Fn7993
func Fn7993(*base.Module, int64, int64, int64) int32
//go:linkname Fn7996 github.com/goccy/linuxwasm2go/p135.Fn7996
func Fn7996(*base.Module, int64, int32, int64) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p135.Fn8005
func Fn8005(*base.Module, int64, int32) int32
//go:linkname Fn8028 github.com/goccy/linuxwasm2go/p135.Fn8028
func Fn8028(*base.Module, int64, int32) int32
//go:linkname Fn8034 github.com/goccy/linuxwasm2go/p135.Fn8034
func Fn8034(*base.Module, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8196 github.com/goccy/linuxwasm2go/p137.Fn8196
func Fn8196(*base.Module, int64) int32
//go:linkname Fn8214 github.com/goccy/linuxwasm2go/p110.Fn8214
func Fn8214(*base.Module, int64)
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8257 github.com/goccy/linuxwasm2go/p94.Fn8257
func Fn8257(*base.Module, int64, int32)
//go:linkname Fn8268 github.com/goccy/linuxwasm2go/p92.Fn8268
func Fn8268(*base.Module, int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p135.Fn8299
func Fn8299(*base.Module, int32) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8533 github.com/goccy/linuxwasm2go/p132.Fn8533
func Fn8533(*base.Module, int64)
//go:linkname Fn8547 github.com/goccy/linuxwasm2go/p137.Fn8547
func Fn8547(*base.Module, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8743 github.com/goccy/linuxwasm2go/p100.Fn8743
func Fn8743(*base.Module, int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p100.Fn8744
func Fn8744(*base.Module, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8775 github.com/goccy/linuxwasm2go/p84.Fn8775
func Fn8775(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8783 github.com/goccy/linuxwasm2go/p131.Fn8783
func Fn8783(*base.Module, int64, int64) int32
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8794 github.com/goccy/linuxwasm2go/p126.Fn8794
func Fn8794(*base.Module, int64, int32, int64) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn8950 github.com/goccy/linuxwasm2go/p117.Fn8950
func Fn8950(*base.Module, int64, int64) int32
//go:linkname Fn9064 github.com/goccy/linuxwasm2go/p86.Fn9064
func Fn9064(*base.Module, int64, int64) int64
//go:linkname Fn9106 github.com/goccy/linuxwasm2go/p88.Fn9106
func Fn9106(*base.Module, int64) int64
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p136.Fn9176
func Fn9176(*base.Module, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p135.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9190 github.com/goccy/linuxwasm2go/p134.Fn9190
func Fn9190(*base.Module, int64) int64
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p137.Fn9471
func Fn9471(*base.Module, int64, int64)
//go:linkname Fn9516 github.com/goccy/linuxwasm2go/p36.Fn9516
func Fn9516(*base.Module, int64, int64) int32
//go:linkname Fn9574 github.com/goccy/linuxwasm2go/p119.Fn9574
func Fn9574(*base.Module, int64, int64, int64)
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9588 github.com/goccy/linuxwasm2go/p134.Fn9588
func Fn9588(*base.Module, int64)
//go:linkname Fn9599 github.com/goccy/linuxwasm2go/p113.Fn9599
func Fn9599(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9635 github.com/goccy/linuxwasm2go/p132.Fn9635
func Fn9635(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9833 github.com/goccy/linuxwasm2go/p57.Fn9833
func Fn9833(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn10023 github.com/goccy/linuxwasm2go/p115.Fn10023
func Fn10023(*base.Module, int64, int64)
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p137.Fn10063
func Fn10063(*base.Module, int64)
//go:linkname Fn10069 github.com/goccy/linuxwasm2go/p136.Fn10069
func Fn10069(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn10070 github.com/goccy/linuxwasm2go/p136.Fn10070
func Fn10070(*base.Module, int64, int32)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10146 github.com/goccy/linuxwasm2go/p28.Fn10146
func Fn10146(*base.Module, int64, int32) int32
//go:linkname Fn10371 github.com/goccy/linuxwasm2go/p109.Fn10371
func Fn10371(*base.Module, int64)
//go:linkname Fn10407 github.com/goccy/linuxwasm2go/p124.Fn10407
func Fn10407(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn10411 github.com/goccy/linuxwasm2go/p135.Fn10411
func Fn10411(*base.Module, int64)
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10615 github.com/goccy/linuxwasm2go/p100.Fn10615
func Fn10615(*base.Module, int64, int32, int32) int32
//go:linkname Fn10620 github.com/goccy/linuxwasm2go/p119.Fn10620
func Fn10620(*base.Module, int64)
//go:linkname Fn10645 github.com/goccy/linuxwasm2go/p83.Fn10645
func Fn10645(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10830 github.com/goccy/linuxwasm2go/p57.Fn10830
func Fn10830(*base.Module, int64, int32) int32
//go:linkname Fn10965 github.com/goccy/linuxwasm2go/p92.Fn10965
func Fn10965(*base.Module, int64) int32
//go:linkname Fn11148 github.com/goccy/linuxwasm2go/p134.Fn11148
func Fn11148(*base.Module, int64, int64)
//go:linkname Fn11149 github.com/goccy/linuxwasm2go/p116.Fn11149
func Fn11149(*base.Module, int64)
//go:linkname Fn11249 github.com/goccy/linuxwasm2go/p137.Fn11249
func Fn11249(*base.Module, int64) int64
//go:linkname Fn11273 github.com/goccy/linuxwasm2go/p75.Fn11273
func Fn11273(*base.Module, int64, int32)
//go:linkname Fn11443 github.com/goccy/linuxwasm2go/p135.Fn11443
func Fn11443(*base.Module, int64, int32)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p136.Fn11456
func Fn11456(*base.Module, int64, int32)
//go:linkname Fn11474 github.com/goccy/linuxwasm2go/p106.Fn11474
func Fn11474(*base.Module, int64, int32)
//go:linkname Fn11652 github.com/goccy/linuxwasm2go/p121.Fn11652
func Fn11652(*base.Module, int64, int32, int64)
//go:linkname Fn11699 github.com/goccy/linuxwasm2go/p129.Fn11699
func Fn11699(*base.Module, int64)
//go:linkname Fn11756 github.com/goccy/linuxwasm2go/p121.Fn11756
func Fn11756(*base.Module, int64, int32) int32
//go:linkname Fn11769 github.com/goccy/linuxwasm2go/p83.Fn11769
func Fn11769(*base.Module, int64, int64)
//go:linkname Fn11885 github.com/goccy/linuxwasm2go/p137.Fn11885
func Fn11885(*base.Module, int32, int64)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11978 github.com/goccy/linuxwasm2go/p29.Fn11978
func Fn11978(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12067 github.com/goccy/linuxwasm2go/p62.Fn12067
func Fn12067(*base.Module, int64, int64, int32)
//go:linkname Fn12070 github.com/goccy/linuxwasm2go/p131.Fn12070
func Fn12070(*base.Module, int64, int32)
//go:linkname Fn12071 github.com/goccy/linuxwasm2go/p102.Fn12071
func Fn12071(*base.Module, int64)
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12087 github.com/goccy/linuxwasm2go/p135.Fn12087
func Fn12087(*base.Module, int64, int32) int64
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12139 github.com/goccy/linuxwasm2go/p117.Fn12139
func Fn12139(*base.Module, int64, int64, int32)
//go:linkname Fn12201 github.com/goccy/linuxwasm2go/p29.Fn12201
func Fn12201(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12223 github.com/goccy/linuxwasm2go/p137.Fn12223
func Fn12223(*base.Module)
//go:linkname Fn12242 github.com/goccy/linuxwasm2go/p136.Fn12242
func Fn12242(*base.Module, int64, int64, int64)
//go:linkname Fn12250 github.com/goccy/linuxwasm2go/p121.Fn12250
func Fn12250(*base.Module, int64)
//go:linkname Fn12252 github.com/goccy/linuxwasm2go/p132.Fn12252
func Fn12252(*base.Module, int64) int64
//go:linkname Fn12253 github.com/goccy/linuxwasm2go/p47.Fn12253
func Fn12253(*base.Module, int64) int32
//go:linkname Fn12255 github.com/goccy/linuxwasm2go/p108.Fn12255
func Fn12255(*base.Module, int64, int64) int32
//go:linkname Fn12256 github.com/goccy/linuxwasm2go/p124.Fn12256
func Fn12256(*base.Module, int64, int64)
//go:linkname Fn12260 github.com/goccy/linuxwasm2go/p134.Fn12260
func Fn12260(*base.Module, int64, int64) int32
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p88.Fn12300
func Fn12300(*base.Module, int64)
//go:linkname Fn12304 github.com/goccy/linuxwasm2go/p125.Fn12304
func Fn12304(*base.Module, int64)
//go:linkname Fn12314 github.com/goccy/linuxwasm2go/p92.Fn12314
func Fn12314(*base.Module, int64, int64, int64)
//go:linkname Fn12317 github.com/goccy/linuxwasm2go/p114.Fn12317
func Fn12317(*base.Module, int64)
//go:linkname Fn12320 github.com/goccy/linuxwasm2go/p93.Fn12320
func Fn12320(*base.Module, int64)
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12417 github.com/goccy/linuxwasm2go/p122.Fn12417
func Fn12417(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p134.Fn12421
func Fn12421(*base.Module, int64)
//go:linkname Fn12428 github.com/goccy/linuxwasm2go/p138.Fn12428
func Fn12428(*base.Module, int64, int64)
//go:linkname Fn12493 github.com/goccy/linuxwasm2go/p106.Fn12493
func Fn12493(*base.Module, int64)
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12652 github.com/goccy/linuxwasm2go/p76.Fn12652
func Fn12652(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12811 github.com/goccy/linuxwasm2go/p116.Fn12811
func Fn12811(*base.Module, int64, int32)
//go:linkname Fn12816 github.com/goccy/linuxwasm2go/p61.Fn12816
func Fn12816(*base.Module, int64, int64) int32
//go:linkname Fn12981 github.com/goccy/linuxwasm2go/p107.Fn12981
func Fn12981(*base.Module, int64)
//go:linkname Fn13057 github.com/goccy/linuxwasm2go/p136.Fn13057
func Fn13057(*base.Module, int64)
//go:linkname Fn13058 github.com/goccy/linuxwasm2go/p136.Fn13058
func Fn13058(*base.Module, int64)
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p100.Fn13118
func Fn13118(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13187 github.com/goccy/linuxwasm2go/p116.Fn13187
func Fn13187(*base.Module, int64, int64) int32
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13205 github.com/goccy/linuxwasm2go/p118.Fn13205
func Fn13205(*base.Module, int64, int32, int64) int32
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13268 github.com/goccy/linuxwasm2go/p104.Fn13268
func Fn13268(*base.Module, int64, int64)
//go:linkname Fn13321 github.com/goccy/linuxwasm2go/p114.Fn13321
func Fn13321(*base.Module, int64, int32) int32
//go:linkname Fn13322 github.com/goccy/linuxwasm2go/p116.Fn13322
func Fn13322(*base.Module, int64, int32)
//go:linkname Fn13363 github.com/goccy/linuxwasm2go/p100.Fn13363
func Fn13363(*base.Module, int64, int32) int64
//go:linkname Fn13388 github.com/goccy/linuxwasm2go/p42.Fn13388
func Fn13388(*base.Module, int64, int64, int32) int32
//go:linkname Fn13413 github.com/goccy/linuxwasm2go/p65.Fn13413
func Fn13413(*base.Module, int64, int64) int32
//go:linkname Fn13425 github.com/goccy/linuxwasm2go/p102.Fn13425
func Fn13425(*base.Module, int64, int64) int32
//go:linkname Fn13432 github.com/goccy/linuxwasm2go/p120.Fn13432
func Fn13432(*base.Module, int64, int64)
//go:linkname Fn13436 github.com/goccy/linuxwasm2go/p120.Fn13436
func Fn13436(*base.Module, int64, int64)
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p92.Fn13525
func Fn13525(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn13775 github.com/goccy/linuxwasm2go/p80.Fn13775
func Fn13775(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn13777 github.com/goccy/linuxwasm2go/p83.Fn13777
func Fn13777(*base.Module, int64) int64
//go:linkname Fn14039 github.com/goccy/linuxwasm2go/p60.Fn14039
func Fn14039(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p34.Fn14051
func Fn14051(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn14086 github.com/goccy/linuxwasm2go/p97.Fn14086
func Fn14086(*base.Module, int64)
//go:linkname Fn14382 github.com/goccy/linuxwasm2go/p72.Fn14382
func Fn14382(*base.Module, int64, int64, int64) int32
//go:linkname Fn14490 github.com/goccy/linuxwasm2go/p105.Fn14490
func Fn14490(*base.Module, int64, int32, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14600 github.com/goccy/linuxwasm2go/p107.Fn14600
func Fn14600(*base.Module, int64, int32) int64
//go:linkname Fn14620 github.com/goccy/linuxwasm2go/p73.Fn14620
func Fn14620(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p127.Fn14624
func Fn14624(*base.Module, int64)
//go:linkname Fn14638 github.com/goccy/linuxwasm2go/p35.Fn14638
func Fn14638(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14652 github.com/goccy/linuxwasm2go/p138.Fn14652
func Fn14652(*base.Module, int64)
//go:linkname Fn14822 github.com/goccy/linuxwasm2go/p95.Fn14822
func Fn14822(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn14972 github.com/goccy/linuxwasm2go/p120.Fn14972
func Fn14972(*base.Module, int64, int64, int64)
//go:linkname Fn14973 github.com/goccy/linuxwasm2go/p91.Fn14973
func Fn14973(*base.Module, int64, int64)
//go:linkname Fn15018 github.com/goccy/linuxwasm2go/p115.Fn15018
func Fn15018(*base.Module, int64, int32)
//go:linkname Fn15021 github.com/goccy/linuxwasm2go/p125.Fn15021
func Fn15021(*base.Module, int64)
//go:linkname Fn15022 github.com/goccy/linuxwasm2go/p88.Fn15022
func Fn15022(*base.Module, int64)
//go:linkname Fn15023 github.com/goccy/linuxwasm2go/p134.Fn15023
func Fn15023(*base.Module, int64, int32)
//go:linkname Fn15024 github.com/goccy/linuxwasm2go/p132.Fn15024
func Fn15024(*base.Module, int64)
//go:linkname Fn15026 github.com/goccy/linuxwasm2go/p84.Fn15026
func Fn15026(*base.Module, int64)
//go:linkname Fn15054 github.com/goccy/linuxwasm2go/p123.Fn15054
func Fn15054(*base.Module, int32, int64, int64)
//go:linkname Fn15055 github.com/goccy/linuxwasm2go/p89.Fn15055
func Fn15055(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn15057 github.com/goccy/linuxwasm2go/p138.Fn15057
func Fn15057(*base.Module, int32, int64)
//go:linkname Fn15061 github.com/goccy/linuxwasm2go/p75.Fn15061
func Fn15061(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15862 github.com/goccy/linuxwasm2go/p92.Fn15862
func Fn15862(*base.Module, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p125.Fn15909
func Fn15909(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15929 github.com/goccy/linuxwasm2go/p98.Fn15929
func Fn15929(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15930 github.com/goccy/linuxwasm2go/p126.Fn15930
func Fn15930(*base.Module, int64, int32, int64) int32
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15939 github.com/goccy/linuxwasm2go/p135.Fn15939
func Fn15939(*base.Module, int64, int32) int32
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15963 github.com/goccy/linuxwasm2go/p108.Fn15963
func Fn15963(*base.Module, int64, int32) int32
//go:linkname Fn15964 github.com/goccy/linuxwasm2go/p73.Fn15964
func Fn15964(*base.Module, int64, int32) int32
//go:linkname Fn15970 github.com/goccy/linuxwasm2go/p109.Fn15970
func Fn15970(*base.Module, int64, int32) int32
//go:linkname Fn15974 github.com/goccy/linuxwasm2go/p88.Fn15974
func Fn15974(*base.Module, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16102 github.com/goccy/linuxwasm2go/p117.Fn16102
func Fn16102(*base.Module, int64)
//go:linkname Fn16205 github.com/goccy/linuxwasm2go/p73.Fn16205
func Fn16205(*base.Module, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16264 github.com/goccy/linuxwasm2go/p124.Fn16264
func Fn16264(*base.Module, int64, int64, int64) int32
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16278 github.com/goccy/linuxwasm2go/p133.Fn16278
func Fn16278(*base.Module, int64)
//go:linkname Fn16279 github.com/goccy/linuxwasm2go/p122.Fn16279
func Fn16279(*base.Module, int64) int64
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16320 github.com/goccy/linuxwasm2go/p108.Fn16320
func Fn16320(*base.Module, int64) int64
//go:linkname Fn16341 github.com/goccy/linuxwasm2go/p135.Fn16341
func Fn16341(*base.Module, int64, int64) int64
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16364 github.com/goccy/linuxwasm2go/p110.Fn16364
func Fn16364(*base.Module, int64, int64) int64
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16384 github.com/goccy/linuxwasm2go/p90.Fn16384
func Fn16384(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16416 github.com/goccy/linuxwasm2go/p132.Fn16416
func Fn16416(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16435 github.com/goccy/linuxwasm2go/p136.Fn16435
func Fn16435(*base.Module, int64, int64, int64) int32
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16522 github.com/goccy/linuxwasm2go/p42.Fn16522
func Fn16522(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
