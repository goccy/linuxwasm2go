//go:build !(linux || darwin) || !arm64 && !amd64

package p134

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
//go:linkname Fn204 github.com/goccy/linuxwasm2go/p87.Fn204
func Fn204(*base.Module, int32, int64, int64, int32)
//go:linkname Fn220 github.com/goccy/linuxwasm2go/p138.Fn220
func Fn220(*base.Module, int32)
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p132.Fn222
func Fn222(*base.Module, int32)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn258 github.com/goccy/linuxwasm2go/p138.Fn258
func Fn258(*base.Module, int32)
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p136.Fn265
func Fn265(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p101.Fn319
func Fn319(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn320 github.com/goccy/linuxwasm2go/p96.Fn320
func Fn320(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn344 github.com/goccy/linuxwasm2go/p56.Fn344
func Fn344(*base.Module, int64, int64) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn428 github.com/goccy/linuxwasm2go/p133.Fn428
func Fn428(*base.Module, int32, int32)
//go:linkname Fn442 github.com/goccy/linuxwasm2go/p89.Fn442
func Fn442(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn479 github.com/goccy/linuxwasm2go/p93.Fn479
func Fn479(*base.Module, int32)
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn580 github.com/goccy/linuxwasm2go/p124.Fn580
func Fn580(*base.Module, int32, int64, int64) int32
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p133.Fn584
func Fn584(*base.Module, int32, int64, int32)
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p132.Fn589
func Fn589(*base.Module, int64, int32, int32)
//go:linkname Fn603 github.com/goccy/linuxwasm2go/p6.Fn603
func Fn603(*base.Module, int64, int64)
//go:linkname Fn604 github.com/goccy/linuxwasm2go/p123.Fn604
func Fn604(*base.Module, int64, int64)
//go:linkname Fn696 github.com/goccy/linuxwasm2go/p104.Fn696
func Fn696(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn701 github.com/goccy/linuxwasm2go/p70.Fn701
func Fn701(*base.Module, int64, int32, int64)
//go:linkname Fn715 github.com/goccy/linuxwasm2go/p122.Fn715
func Fn715(*base.Module)
//go:linkname Fn719 github.com/goccy/linuxwasm2go/p116.Fn719
func Fn719(*base.Module, int64, int32) int32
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
//go:linkname Fn739 github.com/goccy/linuxwasm2go/p100.Fn739
func Fn739(*base.Module, int64)
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn784 github.com/goccy/linuxwasm2go/p96.Fn784
func Fn784(*base.Module, int64) int64
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p104.Fn810
func Fn810(*base.Module, int64, int32, int32) int32
//go:linkname Fn838 github.com/goccy/linuxwasm2go/p92.Fn838
func Fn838(*base.Module, int64)
//go:linkname Fn848 github.com/goccy/linuxwasm2go/p136.Fn848
func Fn848(*base.Module, int64, int32) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p127.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn926 github.com/goccy/linuxwasm2go/p136.Fn926
func Fn926(*base.Module, int64)
//go:linkname Fn950 github.com/goccy/linuxwasm2go/p85.Fn950
func Fn950(*base.Module, int64, int64)
//go:linkname Fn961 github.com/goccy/linuxwasm2go/p129.Fn961
func Fn961(*base.Module, int64, int64) int32
//go:linkname Fn962 github.com/goccy/linuxwasm2go/p133.Fn962
func Fn962(*base.Module, int64, int64) int32
//go:linkname Fn964 github.com/goccy/linuxwasm2go/p138.Fn964
func Fn964(*base.Module, int64, int64) int32
//go:linkname Fn966 github.com/goccy/linuxwasm2go/p128.Fn966
func Fn966(*base.Module, int64, int64) int32
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn969 github.com/goccy/linuxwasm2go/p130.Fn969
func Fn969(*base.Module, int64, int64) int32
//go:linkname Fn970 github.com/goccy/linuxwasm2go/p135.Fn970
func Fn970(*base.Module, int64, int64) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn990 github.com/goccy/linuxwasm2go/p126.Fn990
func Fn990(*base.Module)
//go:linkname Fn1020 github.com/goccy/linuxwasm2go/p115.Fn1020
func Fn1020(*base.Module, int64, int32) int32
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p138.Fn1050
func Fn1050(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1069 github.com/goccy/linuxwasm2go/p125.Fn1069
func Fn1069(*base.Module, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1104 github.com/goccy/linuxwasm2go/p125.Fn1104
func Fn1104(*base.Module, int64) int64
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p132.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p76.Fn1445
func Fn1445(*base.Module, int64, int32, int32, int32, int64, int32)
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
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p50.Fn1501
func Fn1501(*base.Module, int64, int32, int64) int32
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p137.Fn1507
func Fn1507(*base.Module, int64)
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1524 github.com/goccy/linuxwasm2go/p137.Fn1524
func Fn1524(*base.Module, int64, int32, int32) int32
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
//go:linkname Fn1546 github.com/goccy/linuxwasm2go/p137.Fn1546
func Fn1546(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1570 github.com/goccy/linuxwasm2go/p136.Fn1570
func Fn1570(*base.Module, int32)
//go:linkname Fn1589 github.com/goccy/linuxwasm2go/p78.Fn1589
func Fn1589(*base.Module, int32, int64, int64) int32
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p97.Fn1598
func Fn1598(*base.Module, int64)
//go:linkname Fn1613 github.com/goccy/linuxwasm2go/p132.Fn1613
func Fn1613(*base.Module, int64, int64)
//go:linkname Fn1615 github.com/goccy/linuxwasm2go/p131.Fn1615
func Fn1615(*base.Module, int32, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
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
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1731 github.com/goccy/linuxwasm2go/p137.Fn1731
func Fn1731(*base.Module, int64) int32
//go:linkname Fn1737 github.com/goccy/linuxwasm2go/p75.Fn1737
func Fn1737(*base.Module, int64)
//go:linkname Fn1754 github.com/goccy/linuxwasm2go/p118.Fn1754
func Fn1754(*base.Module, int64, int64, int64, int32)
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
//go:linkname Fn1839 github.com/goccy/linuxwasm2go/p136.Fn1839
func Fn1839(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn1840 github.com/goccy/linuxwasm2go/p135.Fn1840
func Fn1840(*base.Module, int32)
//go:linkname Fn1843 github.com/goccy/linuxwasm2go/p137.Fn1843
func Fn1843(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1920 github.com/goccy/linuxwasm2go/p84.Fn1920
func Fn1920(*base.Module)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p111.Fn1971
func Fn1971(*base.Module)
//go:linkname Fn1972 github.com/goccy/linuxwasm2go/p121.Fn1972
func Fn1972(*base.Module, int64)
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p74.Fn1973
func Fn1973(*base.Module, int32)
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p136.Fn1988
func Fn1988(*base.Module) int64
//go:linkname Fn1989 github.com/goccy/linuxwasm2go/p53.Fn1989
func Fn1989(*base.Module, int64) int32
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2442 github.com/goccy/linuxwasm2go/p61.Fn2442
func Fn2442(*base.Module, int64)
//go:linkname Fn2569 github.com/goccy/linuxwasm2go/p51.Fn2569
func Fn2569(*base.Module, int64, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn2642 github.com/goccy/linuxwasm2go/p23.Fn2642
func Fn2642(*base.Module, int64, int64) int64
//go:linkname Fn2690 github.com/goccy/linuxwasm2go/p132.Fn2690
func Fn2690(*base.Module, int64, int64, int64) int32
//go:linkname Fn2691 github.com/goccy/linuxwasm2go/p132.Fn2691
func Fn2691(*base.Module, int64) int32
//go:linkname Fn2692 github.com/goccy/linuxwasm2go/p132.Fn2692
func Fn2692(*base.Module, int64, int64, int64) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p121.Fn2697
func Fn2697(*base.Module, int64, int64, int64) int32
//go:linkname Fn2698 github.com/goccy/linuxwasm2go/p133.Fn2698
func Fn2698(*base.Module, int64) int32
//go:linkname Fn2703 github.com/goccy/linuxwasm2go/p111.Fn2703
func Fn2703(*base.Module, int64, int64, int64) int32
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2739 github.com/goccy/linuxwasm2go/p102.Fn2739
func Fn2739(*base.Module, int64, int64) int64
//go:linkname Fn2775 github.com/goccy/linuxwasm2go/p94.Fn2775
func Fn2775(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p64.Fn2905
func Fn2905(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p135.Fn2972
func Fn2972(*base.Module, int64, int64) int64
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p98.Fn3042
func Fn3042(*base.Module, int64) int32
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p56.Fn3098
func Fn3098(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3145 github.com/goccy/linuxwasm2go/p130.Fn3145
func Fn3145(*base.Module, int64, int64, int64) int64
//go:linkname Fn3146 github.com/goccy/linuxwasm2go/p123.Fn3146
func Fn3146(*base.Module, int64, int64, int64) int64
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p69.Fn3171
func Fn3171(*base.Module, int64, int64)
//go:linkname Fn3206 github.com/goccy/linuxwasm2go/p40.Fn3206
func Fn3206(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p119.Fn3219
func Fn3219(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3288 github.com/goccy/linuxwasm2go/p128.Fn3288
func Fn3288(*base.Module, int64, int64)
//go:linkname Fn3289 github.com/goccy/linuxwasm2go/p131.Fn3289
func Fn3289(*base.Module, int64)
//go:linkname Fn3323 github.com/goccy/linuxwasm2go/p85.Fn3323
func Fn3323(*base.Module, int64, int64, int32)
//go:linkname Fn3324 github.com/goccy/linuxwasm2go/p120.Fn3324
func Fn3324(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3326 github.com/goccy/linuxwasm2go/p117.Fn3326
func Fn3326(*base.Module, int64) int32
//go:linkname Fn3351 github.com/goccy/linuxwasm2go/p93.Fn3351
func Fn3351(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p132.Fn3428
func Fn3428(*base.Module, int64, int32)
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
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p116.Fn3514
func Fn3514(*base.Module, int64) int64
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3609 github.com/goccy/linuxwasm2go/p70.Fn3609
func Fn3609(*base.Module, int64, int64)
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p102.Fn3619
func Fn3619(*base.Module, int64)
//go:linkname Fn3624 github.com/goccy/linuxwasm2go/p77.Fn3624
func Fn3624(*base.Module, int64, int32, int64) int64
//go:linkname Fn3699 github.com/goccy/linuxwasm2go/p101.Fn3699
func Fn3699(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3778 github.com/goccy/linuxwasm2go/p129.Fn3778
func Fn3778(*base.Module, int64, int64, int32) int32
//go:linkname Fn3781 github.com/goccy/linuxwasm2go/p105.Fn3781
func Fn3781(*base.Module, int64, int64)
//go:linkname Fn3782 github.com/goccy/linuxwasm2go/p124.Fn3782
func Fn3782(*base.Module, int64)
//go:linkname Fn3890 github.com/goccy/linuxwasm2go/p103.Fn3890
func Fn3890(*base.Module, int64, int64, int32) int32
//go:linkname Fn3893 github.com/goccy/linuxwasm2go/p95.Fn3893
func Fn3893(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3910 github.com/goccy/linuxwasm2go/p96.Fn3910
func Fn3910(*base.Module, int64, int32, int32) int32
//go:linkname Fn3924 github.com/goccy/linuxwasm2go/p101.Fn3924
func Fn3924(*base.Module, int64, int64) int32
//go:linkname Fn3939 github.com/goccy/linuxwasm2go/p112.Fn3939
func Fn3939(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p132.Fn3948
func Fn3948(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn3981 github.com/goccy/linuxwasm2go/p63.Fn3981
func Fn3981(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p127.Fn4009
func Fn4009(*base.Module, int64)
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p65.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p115.Fn4020
func Fn4020(*base.Module, int64, int64, int32)
//go:linkname Fn4038 github.com/goccy/linuxwasm2go/p130.Fn4038
func Fn4038(*base.Module, int64, int64, int64) int32
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p80.Fn4056
func Fn4056(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4077 github.com/goccy/linuxwasm2go/p110.Fn4077
func Fn4077(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn4162 github.com/goccy/linuxwasm2go/p131.Fn4162
func Fn4162(*base.Module, int64, int32) int64
//go:linkname Fn4164 github.com/goccy/linuxwasm2go/p131.Fn4164
func Fn4164(*base.Module, int64, int32) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p102.Fn4168
func Fn4168(*base.Module, int64, int64, int32) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4223 github.com/goccy/linuxwasm2go/p118.Fn4223
func Fn4223(*base.Module, int32, int64, int64) int64
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4279 github.com/goccy/linuxwasm2go/p123.Fn4279
func Fn4279(*base.Module, int32, int64, int64, int64) int64
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p130.Fn4281
func Fn4281(*base.Module, int64, int32, int32)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4334 github.com/goccy/linuxwasm2go/p116.Fn4334
func Fn4334(*base.Module, int64)
//go:linkname Fn4346 github.com/goccy/linuxwasm2go/p100.Fn4346
func Fn4346(*base.Module, int64)
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4373 github.com/goccy/linuxwasm2go/p102.Fn4373
func Fn4373(*base.Module, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4386 github.com/goccy/linuxwasm2go/p51.Fn4386
func Fn4386(*base.Module, int64, int64, int32)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4425 github.com/goccy/linuxwasm2go/p124.Fn4425
func Fn4425(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4438 github.com/goccy/linuxwasm2go/p138.Fn4438
func Fn4438(*base.Module, int64) int32
//go:linkname Fn4439 github.com/goccy/linuxwasm2go/p116.Fn4439
func Fn4439(*base.Module, int64, int32) int32
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p89.Fn4442
func Fn4442(*base.Module, int64, int32) int32
//go:linkname Fn4461 github.com/goccy/linuxwasm2go/p93.Fn4461
func Fn4461(*base.Module, int64, int64, int64) int32
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p96.Fn4463
func Fn4463(*base.Module, int64, int64, int64)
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
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4528 github.com/goccy/linuxwasm2go/p123.Fn4528
func Fn4528(*base.Module, int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p127.Fn4531
func Fn4531(*base.Module, int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p128.Fn4543
func Fn4543(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4637 github.com/goccy/linuxwasm2go/p136.Fn4637
func Fn4637(*base.Module, int64, int32)
//go:linkname Fn4655 github.com/goccy/linuxwasm2go/p116.Fn4655
func Fn4655(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4676 github.com/goccy/linuxwasm2go/p120.Fn4676
func Fn4676(*base.Module, int64, int64, int64) int64
//go:linkname Fn4758 github.com/goccy/linuxwasm2go/p129.Fn4758
func Fn4758(*base.Module, int64) int32
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4778 github.com/goccy/linuxwasm2go/p136.Fn4778
func Fn4778(*base.Module, int64, int32) int32
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p111.Fn4812
func Fn4812(*base.Module, int64) int32
//go:linkname Fn4820 github.com/goccy/linuxwasm2go/p135.Fn4820
func Fn4820(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4928 github.com/goccy/linuxwasm2go/p94.Fn4928
func Fn4928(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4929 github.com/goccy/linuxwasm2go/p109.Fn4929
func Fn4929(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4995 github.com/goccy/linuxwasm2go/p82.Fn4995
func Fn4995(*base.Module, int64) int32
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p138.Fn5036
func Fn5036(*base.Module, int64) int32
//go:linkname Fn5278 github.com/goccy/linuxwasm2go/p109.Fn5278
func Fn5278(*base.Module, int64)
//go:linkname Fn5280 github.com/goccy/linuxwasm2go/p47.Fn5280
func Fn5280(*base.Module, int64, int64) int32
//go:linkname Fn5295 github.com/goccy/linuxwasm2go/p70.Fn5295
func Fn5295(*base.Module, int64, int64) int32
//go:linkname Fn5376 github.com/goccy/linuxwasm2go/p114.Fn5376
func Fn5376(*base.Module, int64, int64, int64) int64
//go:linkname Fn5405 github.com/goccy/linuxwasm2go/p75.Fn5405
func Fn5405(*base.Module, int32, int64, int32) int64
//go:linkname Fn5497 github.com/goccy/linuxwasm2go/p104.Fn5497
func Fn5497(*base.Module, int64, int64) int64
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p91.Fn5712
func Fn5712(*base.Module, int64)
//go:linkname Fn5778 github.com/goccy/linuxwasm2go/p102.Fn5778
func Fn5778(*base.Module, int64, int64) int64
//go:linkname Fn5785 github.com/goccy/linuxwasm2go/p75.Fn5785
func Fn5785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5795 github.com/goccy/linuxwasm2go/p99.Fn5795
func Fn5795(*base.Module, int64, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p126.Fn5874
func Fn5874(*base.Module, int64, int64)
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5914 github.com/goccy/linuxwasm2go/p130.Fn5914
func Fn5914(*base.Module, int64)
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p128.Fn5924
func Fn5924(*base.Module, int64)
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn6035 github.com/goccy/linuxwasm2go/p123.Fn6035
func Fn6035(*base.Module, int64, int64, int32, int32, int64)
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6133 github.com/goccy/linuxwasm2go/p64.Fn6133
func Fn6133(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6149 github.com/goccy/linuxwasm2go/p109.Fn6149
func Fn6149(*base.Module, int64, int64) int32
//go:linkname Fn6300 github.com/goccy/linuxwasm2go/p96.Fn6300
func Fn6300(*base.Module, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6415 github.com/goccy/linuxwasm2go/p9.Fn6415
func Fn6415(*base.Module, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6443 github.com/goccy/linuxwasm2go/p36.Fn6443
func Fn6443(*base.Module, int64, int32) int32
//go:linkname Fn6471 github.com/goccy/linuxwasm2go/p137.Fn6471
func Fn6471(*base.Module, int64)
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6483 github.com/goccy/linuxwasm2go/p89.Fn6483
func Fn6483(*base.Module, int64, int64, int32)
//go:linkname Fn6484 github.com/goccy/linuxwasm2go/p102.Fn6484
func Fn6484(*base.Module, int64)
//go:linkname Fn6502 github.com/goccy/linuxwasm2go/p90.Fn6502
func Fn6502(*base.Module, int64, int64)
//go:linkname Fn6540 github.com/goccy/linuxwasm2go/p90.Fn6540
func Fn6540(*base.Module, int64)
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p70.Fn6760
func Fn6760(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6769 github.com/goccy/linuxwasm2go/p96.Fn6769
func Fn6769(*base.Module, int64, int32) int32
//go:linkname Fn6878 github.com/goccy/linuxwasm2go/p93.Fn6878
func Fn6878(*base.Module, int64, int64, int64, int32, int64, int32) int32
//go:linkname Fn6886 github.com/goccy/linuxwasm2go/p94.Fn6886
func Fn6886(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6937 github.com/goccy/linuxwasm2go/p104.Fn6937
func Fn6937(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn6978 github.com/goccy/linuxwasm2go/p127.Fn6978
func Fn6978(*base.Module, int64)
//go:linkname Fn7015 github.com/goccy/linuxwasm2go/p65.Fn7015
func Fn7015(*base.Module, int64, int32)
//go:linkname Fn7050 github.com/goccy/linuxwasm2go/p138.Fn7050
func Fn7050(*base.Module, int64)
//go:linkname Fn7056 github.com/goccy/linuxwasm2go/p99.Fn7056
func Fn7056(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7126 github.com/goccy/linuxwasm2go/p103.Fn7126
func Fn7126(*base.Module, int64, int64, int32) int32
//go:linkname Fn7159 github.com/goccy/linuxwasm2go/p126.Fn7159
func Fn7159(*base.Module, int64)
//go:linkname Fn7205 github.com/goccy/linuxwasm2go/p118.Fn7205
func Fn7205(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn7270 github.com/goccy/linuxwasm2go/p137.Fn7270
func Fn7270(*base.Module, int64) int64
//go:linkname Fn7279 github.com/goccy/linuxwasm2go/p128.Fn7279
func Fn7279(*base.Module, int64) int32
//go:linkname Fn7281 github.com/goccy/linuxwasm2go/p135.Fn7281
func Fn7281(*base.Module, int64, int64)
//go:linkname Fn7295 github.com/goccy/linuxwasm2go/p137.Fn7295
func Fn7295(*base.Module, int64) int64
//go:linkname Fn7296 github.com/goccy/linuxwasm2go/p138.Fn7296
func Fn7296(*base.Module, int64, int64)
//go:linkname Fn7309 github.com/goccy/linuxwasm2go/p108.Fn7309
func Fn7309(*base.Module, int64)
//go:linkname Fn7313 github.com/goccy/linuxwasm2go/p119.Fn7313
func Fn7313(*base.Module, int64, int64, int32) int64
//go:linkname Fn7356 github.com/goccy/linuxwasm2go/p126.Fn7356
func Fn7356(*base.Module, int64) int64
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7540 github.com/goccy/linuxwasm2go/p101.Fn7540
func Fn7540(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn7569 github.com/goccy/linuxwasm2go/p53.Fn7569
func Fn7569(*base.Module, int64, int64) int64
//go:linkname Fn7591 github.com/goccy/linuxwasm2go/p81.Fn7591
func Fn7591(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7667 github.com/goccy/linuxwasm2go/p137.Fn7667
func Fn7667(*base.Module, int64, int32) int64
//go:linkname Fn7749 github.com/goccy/linuxwasm2go/p78.Fn7749
func Fn7749(*base.Module, int32, int64, int32, int64) int64
//go:linkname Fn7963 github.com/goccy/linuxwasm2go/p135.Fn7963
func Fn7963(*base.Module, int64, int64) int32
//go:linkname Fn8008 github.com/goccy/linuxwasm2go/p135.Fn8008
func Fn8008(*base.Module, int64) int32
//go:linkname Fn8061 github.com/goccy/linuxwasm2go/p136.Fn8061
func Fn8061(*base.Module, int64)
//go:linkname Fn8062 github.com/goccy/linuxwasm2go/p86.Fn8062
func Fn8062(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn8130 github.com/goccy/linuxwasm2go/p135.Fn8130
func Fn8130(*base.Module, int64)
//go:linkname Fn8131 github.com/goccy/linuxwasm2go/p77.Fn8131
func Fn8131(*base.Module, int64, int64)
//go:linkname Fn8132 github.com/goccy/linuxwasm2go/p79.Fn8132
func Fn8132(*base.Module, int64) int32
//go:linkname Fn8244 github.com/goccy/linuxwasm2go/p130.Fn8244
func Fn8244(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8431 github.com/goccy/linuxwasm2go/p119.Fn8431
func Fn8431(*base.Module, int64, int32)
//go:linkname Fn8439 github.com/goccy/linuxwasm2go/p54.Fn8439
func Fn8439(*base.Module, int64, int32, int32) int32
//go:linkname Fn8440 github.com/goccy/linuxwasm2go/p77.Fn8440
func Fn8440(*base.Module, int64, int32)
//go:linkname Fn8446 github.com/goccy/linuxwasm2go/p113.Fn8446
func Fn8446(*base.Module, int64) int32
//go:linkname Fn8447 github.com/goccy/linuxwasm2go/p95.Fn8447
func Fn8447(*base.Module, int64, int64)
//go:linkname Fn8513 github.com/goccy/linuxwasm2go/p52.Fn8513
func Fn8513(*base.Module, int64) int32
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8679 github.com/goccy/linuxwasm2go/p131.Fn8679
func Fn8679(*base.Module, int64)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p71.Fn8682
func Fn8682(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8734 github.com/goccy/linuxwasm2go/p135.Fn8734
func Fn8734(*base.Module, int64) int32
//go:linkname Fn8739 github.com/goccy/linuxwasm2go/p135.Fn8739
func Fn8739(*base.Module, int64, int32)
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8753 github.com/goccy/linuxwasm2go/p103.Fn8753
func Fn8753(*base.Module, int64, int64, int64)
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8794 github.com/goccy/linuxwasm2go/p126.Fn8794
func Fn8794(*base.Module, int64, int32, int64) int32
//go:linkname Fn8795 github.com/goccy/linuxwasm2go/p135.Fn8795
func Fn8795(*base.Module, int64, int32, int64) int32
//go:linkname Fn8814 github.com/goccy/linuxwasm2go/p126.Fn8814
func Fn8814(*base.Module, int64, int64, int64)
//go:linkname Fn8817 github.com/goccy/linuxwasm2go/p72.Fn8817
func Fn8817(*base.Module, int64, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn9180 github.com/goccy/linuxwasm2go/p135.Fn9180
func Fn9180(*base.Module, int64) int32
//go:linkname Fn9181 github.com/goccy/linuxwasm2go/p130.Fn9181
func Fn9181(*base.Module, int64) int32
//go:linkname Fn9368 github.com/goccy/linuxwasm2go/p96.Fn9368
func Fn9368(*base.Module)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9381 github.com/goccy/linuxwasm2go/p118.Fn9381
func Fn9381(*base.Module, int64)
//go:linkname Fn9383 github.com/goccy/linuxwasm2go/p86.Fn9383
func Fn9383(*base.Module, int64)
//go:linkname Fn9385 github.com/goccy/linuxwasm2go/p120.Fn9385
func Fn9385(*base.Module, int64, int64)
//go:linkname Fn9614 github.com/goccy/linuxwasm2go/p119.Fn9614
func Fn9614(*base.Module, int64)
//go:linkname Fn9683 github.com/goccy/linuxwasm2go/p72.Fn9683
func Fn9683(*base.Module, int64, int64, int64) int32
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10041 github.com/goccy/linuxwasm2go/p138.Fn10041
func Fn10041(*base.Module, int64, int64)
//go:linkname Fn10050 github.com/goccy/linuxwasm2go/p136.Fn10050
func Fn10050(*base.Module, int64, int64, int64)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10069 github.com/goccy/linuxwasm2go/p136.Fn10069
func Fn10069(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn10070 github.com/goccy/linuxwasm2go/p136.Fn10070
func Fn10070(*base.Module, int64, int32)
//go:linkname Fn10073 github.com/goccy/linuxwasm2go/p102.Fn10073
func Fn10073(*base.Module)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10164 github.com/goccy/linuxwasm2go/p130.Fn10164
func Fn10164(*base.Module)
//go:linkname Fn10211 github.com/goccy/linuxwasm2go/p98.Fn10211
func Fn10211(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10212 github.com/goccy/linuxwasm2go/p127.Fn10212
func Fn10212(*base.Module, int64, int32, int64)
//go:linkname Fn10412 github.com/goccy/linuxwasm2go/p115.Fn10412
func Fn10412(*base.Module, int64, int32) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10655 github.com/goccy/linuxwasm2go/p98.Fn10655
func Fn10655(*base.Module, int64, int64)
//go:linkname Fn10663 github.com/goccy/linuxwasm2go/p84.Fn10663
func Fn10663(*base.Module, int64)
//go:linkname Fn10692 github.com/goccy/linuxwasm2go/p112.Fn10692
func Fn10692(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10807 github.com/goccy/linuxwasm2go/p137.Fn10807
func Fn10807(*base.Module, int64)
//go:linkname Fn10815 github.com/goccy/linuxwasm2go/p119.Fn10815
func Fn10815(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn11049 github.com/goccy/linuxwasm2go/p108.Fn11049
func Fn11049(*base.Module, int64, int32) int32
//go:linkname Fn11106 github.com/goccy/linuxwasm2go/p81.Fn11106
func Fn11106(*base.Module, int64, int64, int64)
//go:linkname Fn11270 github.com/goccy/linuxwasm2go/p98.Fn11270
func Fn11270(*base.Module, int64, int32) int32
//go:linkname Fn11476 github.com/goccy/linuxwasm2go/p83.Fn11476
func Fn11476(*base.Module, int64, int64, int64) int32
//go:linkname Fn11600 github.com/goccy/linuxwasm2go/p111.Fn11600
func Fn11600(*base.Module, int64, int64) int32
//go:linkname Fn11700 github.com/goccy/linuxwasm2go/p89.Fn11700
func Fn11700(*base.Module, int64)
//go:linkname Fn11724 github.com/goccy/linuxwasm2go/p103.Fn11724
func Fn11724(*base.Module, int64, int64) int32
//go:linkname Fn11887 github.com/goccy/linuxwasm2go/p124.Fn11887
func Fn11887(*base.Module, int64, int64, int64, int64) int32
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
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p110.Fn11985
func Fn11985(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn11987 github.com/goccy/linuxwasm2go/p135.Fn11987
func Fn11987(*base.Module, int64)
//go:linkname Fn11988 github.com/goccy/linuxwasm2go/p95.Fn11988
func Fn11988(*base.Module, int64)
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p135.Fn12018
func Fn12018(*base.Module, int64, int64, int64)
//go:linkname Fn12024 github.com/goccy/linuxwasm2go/p136.Fn12024
func Fn12024(*base.Module, int64, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12034 github.com/goccy/linuxwasm2go/p77.Fn12034
func Fn12034(*base.Module, int64, int32) int32
//go:linkname Fn12047 github.com/goccy/linuxwasm2go/p135.Fn12047
func Fn12047(*base.Module, int64, int64) int64
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12140 github.com/goccy/linuxwasm2go/p116.Fn12140
func Fn12140(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn12143 github.com/goccy/linuxwasm2go/p118.Fn12143
func Fn12143(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn12156 github.com/goccy/linuxwasm2go/p133.Fn12156
func Fn12156(*base.Module, int64)
//go:linkname Fn12180 github.com/goccy/linuxwasm2go/p104.Fn12180
func Fn12180(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12182 github.com/goccy/linuxwasm2go/p135.Fn12182
func Fn12182(*base.Module, int64)
//go:linkname Fn12187 github.com/goccy/linuxwasm2go/p103.Fn12187
func Fn12187(*base.Module, int64, int64) int32
//go:linkname Fn12244 github.com/goccy/linuxwasm2go/p130.Fn12244
func Fn12244(*base.Module, int64, int64) int32
//go:linkname Fn12255 github.com/goccy/linuxwasm2go/p108.Fn12255
func Fn12255(*base.Module, int64, int64) int32
//go:linkname Fn12256 github.com/goccy/linuxwasm2go/p124.Fn12256
func Fn12256(*base.Module, int64, int64)
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12334 github.com/goccy/linuxwasm2go/p97.Fn12334
func Fn12334(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p116.Fn12335
func Fn12335(*base.Module, int64, int32, int32) int32
//go:linkname Fn12337 github.com/goccy/linuxwasm2go/p78.Fn12337
func Fn12337(*base.Module, int64, int32, int64) int32
//go:linkname Fn12341 github.com/goccy/linuxwasm2go/p105.Fn12341
func Fn12341(*base.Module, int64, int64) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12362 github.com/goccy/linuxwasm2go/p60.Fn12362
func Fn12362(*base.Module, int64, int64) int64
//go:linkname Fn12393 github.com/goccy/linuxwasm2go/p131.Fn12393
func Fn12393(*base.Module, int64, int32) int32
//go:linkname Fn12410 github.com/goccy/linuxwasm2go/p74.Fn12410
func Fn12410(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12420 github.com/goccy/linuxwasm2go/p125.Fn12420
func Fn12420(*base.Module, int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12434 github.com/goccy/linuxwasm2go/p101.Fn12434
func Fn12434(*base.Module, int64)
//go:linkname Fn12471 github.com/goccy/linuxwasm2go/p94.Fn12471
func Fn12471(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12490 github.com/goccy/linuxwasm2go/p96.Fn12490
func Fn12490(*base.Module, int64, int32) int32
//go:linkname Fn12493 github.com/goccy/linuxwasm2go/p106.Fn12493
func Fn12493(*base.Module, int64)
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12505 github.com/goccy/linuxwasm2go/p84.Fn12505
func Fn12505(*base.Module, int64, int32) int64
//go:linkname Fn12506 github.com/goccy/linuxwasm2go/p29.Fn12506
func Fn12506(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn12667 github.com/goccy/linuxwasm2go/p67.Fn12667
func Fn12667(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12782 github.com/goccy/linuxwasm2go/p106.Fn12782
func Fn12782(*base.Module, int64)
//go:linkname Fn13077 github.com/goccy/linuxwasm2go/p72.Fn13077
func Fn13077(*base.Module, int64, int32)
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13107 github.com/goccy/linuxwasm2go/p128.Fn13107
func Fn13107(*base.Module, int64, int32) int32
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13111 github.com/goccy/linuxwasm2go/p120.Fn13111
func Fn13111(*base.Module, int64, int32, int32, int32)
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13206 github.com/goccy/linuxwasm2go/p130.Fn13206
func Fn13206(*base.Module, int64, int64, int32) int32
//go:linkname Fn13251 github.com/goccy/linuxwasm2go/p104.Fn13251
func Fn13251(*base.Module, int64) int32
//go:linkname Fn13267 github.com/goccy/linuxwasm2go/p137.Fn13267
func Fn13267(*base.Module, int64, int64)
//go:linkname Fn13321 github.com/goccy/linuxwasm2go/p114.Fn13321
func Fn13321(*base.Module, int64, int32) int32
//go:linkname Fn13322 github.com/goccy/linuxwasm2go/p116.Fn13322
func Fn13322(*base.Module, int64, int32)
//go:linkname Fn13388 github.com/goccy/linuxwasm2go/p42.Fn13388
func Fn13388(*base.Module, int64, int64, int32) int32
//go:linkname Fn13423 github.com/goccy/linuxwasm2go/p137.Fn13423
func Fn13423(*base.Module, int64, int64)
//go:linkname Fn13425 github.com/goccy/linuxwasm2go/p102.Fn13425
func Fn13425(*base.Module, int64, int64) int32
//go:linkname Fn13442 github.com/goccy/linuxwasm2go/p108.Fn13442
func Fn13442(*base.Module, int64, int64)
//go:linkname Fn13455 github.com/goccy/linuxwasm2go/p91.Fn13455
func Fn13455(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn13775 github.com/goccy/linuxwasm2go/p80.Fn13775
func Fn13775(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn13818 github.com/goccy/linuxwasm2go/p64.Fn13818
func Fn13818(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14025 github.com/goccy/linuxwasm2go/p136.Fn14025
func Fn14025(*base.Module, int64, int64, int64) int32
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p85.Fn14140
func Fn14140(*base.Module, int64)
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p119.Fn14151
func Fn14151(*base.Module, int64)
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p115.Fn14181
func Fn14181(*base.Module, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14227 github.com/goccy/linuxwasm2go/p31.Fn14227
func Fn14227(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn14487 github.com/goccy/linuxwasm2go/p115.Fn14487
func Fn14487(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn14577 github.com/goccy/linuxwasm2go/p108.Fn14577
func Fn14577(*base.Module, int64, int64) int32
//go:linkname Fn14650 github.com/goccy/linuxwasm2go/p74.Fn14650
func Fn14650(*base.Module, int64, int64, int32) int32
//go:linkname Fn14778 github.com/goccy/linuxwasm2go/p133.Fn14778
func Fn14778(*base.Module, int64) int32
//go:linkname Fn14779 github.com/goccy/linuxwasm2go/p135.Fn14779
func Fn14779(*base.Module, int64)
//go:linkname Fn14867 github.com/goccy/linuxwasm2go/p106.Fn14867
func Fn14867(*base.Module, int64)
//go:linkname Fn14868 github.com/goccy/linuxwasm2go/p132.Fn14868
func Fn14868(*base.Module, int64)
//go:linkname Fn14914 github.com/goccy/linuxwasm2go/p84.Fn14914
func Fn14914(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn14990 github.com/goccy/linuxwasm2go/p128.Fn14990
func Fn14990(*base.Module, int64, int64)
//go:linkname Fn15073 github.com/goccy/linuxwasm2go/p136.Fn15073
func Fn15073(*base.Module, int64)
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p19.Fn15805
func Fn15805(*base.Module, int64, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15929 github.com/goccy/linuxwasm2go/p98.Fn15929
func Fn15929(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15930 github.com/goccy/linuxwasm2go/p126.Fn15930
func Fn15930(*base.Module, int64, int32, int64) int32
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15939 github.com/goccy/linuxwasm2go/p135.Fn15939
func Fn15939(*base.Module, int64, int32) int32
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15956 github.com/goccy/linuxwasm2go/p125.Fn15956
func Fn15956(*base.Module, int64, int64, int64)
//go:linkname Fn15963 github.com/goccy/linuxwasm2go/p108.Fn15963
func Fn15963(*base.Module, int64, int32) int32
//go:linkname Fn15970 github.com/goccy/linuxwasm2go/p109.Fn15970
func Fn15970(*base.Module, int64, int32) int32
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16178 github.com/goccy/linuxwasm2go/p92.Fn16178
func Fn16178(*base.Module, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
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
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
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
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16307 github.com/goccy/linuxwasm2go/p138.Fn16307
func Fn16307(*base.Module, int64, int32)
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16388 github.com/goccy/linuxwasm2go/p84.Fn16388
func Fn16388(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16415 github.com/goccy/linuxwasm2go/p23.Fn16415
func Fn16415(*base.Module, int64, int64, int32) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16427 github.com/goccy/linuxwasm2go/p67.Fn16427
func Fn16427(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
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
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16486 github.com/goccy/linuxwasm2go/p88.Fn16486
func Fn16486(*base.Module, int64, int64, int64) int32
//go:linkname Fn16487 github.com/goccy/linuxwasm2go/p95.Fn16487
func Fn16487(*base.Module, int64, int64, int32) int32
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
