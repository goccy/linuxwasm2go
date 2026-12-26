//go:build !(linux || darwin) || !arm64 && !amd64

package p135

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn159 github.com/goccy/linuxwasm2go/p137.Fn159
func Fn159(*base.Module, int32, int32)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p68.Fn163
func Fn163(*base.Module) int64
//go:linkname Fn165 github.com/goccy/linuxwasm2go/p131.Fn165
func Fn165(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn171 github.com/goccy/linuxwasm2go/p104.Fn171
func Fn171(*base.Module, int64, int64)
//go:linkname Fn199 github.com/goccy/linuxwasm2go/p66.Fn199
func Fn199(*base.Module, int64)
//go:linkname Fn216 github.com/goccy/linuxwasm2go/p137.Fn216
func Fn216(*base.Module, int64)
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
//go:linkname Fn344 github.com/goccy/linuxwasm2go/p56.Fn344
func Fn344(*base.Module, int64, int64) int32
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p137.Fn350
func Fn350(*base.Module, int64) int64
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn363 github.com/goccy/linuxwasm2go/p109.Fn363
func Fn363(*base.Module, int64, int64)
//go:linkname Fn374 github.com/goccy/linuxwasm2go/p96.Fn374
func Fn374(*base.Module, int64)
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p137.Fn380
func Fn380(*base.Module, int64)
//go:linkname Fn386 github.com/goccy/linuxwasm2go/p123.Fn386
func Fn386(*base.Module, int64, int32) int64
//go:linkname Fn415 github.com/goccy/linuxwasm2go/p136.Fn415
func Fn415(*base.Module, int64) int64
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p137.Fn423
func Fn423(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn442 github.com/goccy/linuxwasm2go/p89.Fn442
func Fn442(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p136.Fn524
func Fn524(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn534 github.com/goccy/linuxwasm2go/p131.Fn534
func Fn534(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn579 github.com/goccy/linuxwasm2go/p132.Fn579
func Fn579(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn591 github.com/goccy/linuxwasm2go/p77.Fn591
func Fn591(*base.Module, int64)
//go:linkname Fn663 github.com/goccy/linuxwasm2go/p102.Fn663
func Fn663(*base.Module, int32, int32) int64
//go:linkname Fn701 github.com/goccy/linuxwasm2go/p70.Fn701
func Fn701(*base.Module, int64, int32, int64)
//go:linkname Fn715 github.com/goccy/linuxwasm2go/p122.Fn715
func Fn715(*base.Module)
//go:linkname Fn719 github.com/goccy/linuxwasm2go/p116.Fn719
func Fn719(*base.Module, int64, int32) int32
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
//go:linkname Fn733 github.com/goccy/linuxwasm2go/p130.Fn733
func Fn733(*base.Module, int32, int64, int64, int64) int32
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
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p138.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn852 github.com/goccy/linuxwasm2go/p134.Fn852
func Fn852(*base.Module, int64, int32) int64
//go:linkname Fn853 github.com/goccy/linuxwasm2go/p134.Fn853
func Fn853(*base.Module, int64) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn957 github.com/goccy/linuxwasm2go/p137.Fn957
func Fn957(*base.Module, int64)
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn969 github.com/goccy/linuxwasm2go/p130.Fn969
func Fn969(*base.Module, int64, int64) int32
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p133.Fn984
func Fn984(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn990 github.com/goccy/linuxwasm2go/p126.Fn990
func Fn990(*base.Module)
//go:linkname Fn1013 github.com/goccy/linuxwasm2go/p111.Fn1013
func Fn1013(*base.Module, int64, int64, int64) int64
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p110.Fn1016
func Fn1016(*base.Module, int64, int64)
//go:linkname Fn1020 github.com/goccy/linuxwasm2go/p115.Fn1020
func Fn1020(*base.Module, int64, int32) int32
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p130.Fn1030
func Fn1030(*base.Module, int64, int32)
//go:linkname Fn1057 github.com/goccy/linuxwasm2go/p133.Fn1057
func Fn1057(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p67.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1195 github.com/goccy/linuxwasm2go/p108.Fn1195
func Fn1195(*base.Module, int64, int64) int32
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p79.Fn1242
func Fn1242(*base.Module, int64, int64, int64)
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p120.Fn1357
func Fn1357(*base.Module, int32, int64) int32
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p131.Fn1389
func Fn1389(*base.Module, int64, int64, int32)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1392 github.com/goccy/linuxwasm2go/p133.Fn1392
func Fn1392(*base.Module, int64, int64, int32)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1407 github.com/goccy/linuxwasm2go/p132.Fn1407
func Fn1407(*base.Module, int64, int64)
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p76.Fn1445
func Fn1445(*base.Module, int64, int32, int32, int32, int64, int32)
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
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p50.Fn1501
func Fn1501(*base.Module, int64, int32, int64) int32
//go:linkname Fn1504 github.com/goccy/linuxwasm2go/p112.Fn1504
func Fn1504(*base.Module)
//go:linkname Fn1505 github.com/goccy/linuxwasm2go/p136.Fn1505
func Fn1505(*base.Module) int32
//go:linkname Fn1506 github.com/goccy/linuxwasm2go/p125.Fn1506
func Fn1506(*base.Module)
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
//go:linkname Fn1515 github.com/goccy/linuxwasm2go/p136.Fn1515
func Fn1515(*base.Module, int64) int32
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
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
//go:linkname Fn1546 github.com/goccy/linuxwasm2go/p137.Fn1546
func Fn1546(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1587 github.com/goccy/linuxwasm2go/p108.Fn1587
func Fn1587(*base.Module, int64)
//go:linkname Fn1589 github.com/goccy/linuxwasm2go/p78.Fn1589
func Fn1589(*base.Module, int32, int64, int64) int32
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1613 github.com/goccy/linuxwasm2go/p132.Fn1613
func Fn1613(*base.Module, int64, int64)
//go:linkname Fn1615 github.com/goccy/linuxwasm2go/p131.Fn1615
func Fn1615(*base.Module, int32, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p71.Fn1646
func Fn1646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1650 github.com/goccy/linuxwasm2go/p136.Fn1650
func Fn1650(*base.Module, int64, int64, int64) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1740 github.com/goccy/linuxwasm2go/p137.Fn1740
func Fn1740(*base.Module, int64, int64, int64)
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p102.Fn1742
func Fn1742(*base.Module, int64)
//go:linkname Fn1753 github.com/goccy/linuxwasm2go/p126.Fn1753
func Fn1753(*base.Module)
//go:linkname Fn1755 github.com/goccy/linuxwasm2go/p128.Fn1755
func Fn1755(*base.Module)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p73.Fn1763
func Fn1763(*base.Module)
//go:linkname Fn1764 github.com/goccy/linuxwasm2go/p99.Fn1764
func Fn1764(*base.Module)
//go:linkname Fn1765 github.com/goccy/linuxwasm2go/p128.Fn1765
func Fn1765(*base.Module, int64)
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1851 github.com/goccy/linuxwasm2go/p88.Fn1851
func Fn1851(*base.Module, int64, int64, int32) int64
//go:linkname Fn1852 github.com/goccy/linuxwasm2go/p102.Fn1852
func Fn1852(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1854 github.com/goccy/linuxwasm2go/p102.Fn1854
func Fn1854(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p133.Fn1873
func Fn1873(*base.Module, int64, int64)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1911 github.com/goccy/linuxwasm2go/p26.Fn1911
func Fn1911(*base.Module, int32)
//go:linkname Fn1921 github.com/goccy/linuxwasm2go/p122.Fn1921
func Fn1921(*base.Module, int64, int64, int64) int64
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p136.Fn1926
func Fn1926(*base.Module, int64)
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p99.Fn1927
func Fn1927(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p137.Fn1930
func Fn1930(*base.Module, int64)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1960 github.com/goccy/linuxwasm2go/p123.Fn1960
func Fn1960(*base.Module, int64, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2046 github.com/goccy/linuxwasm2go/p127.Fn2046
func Fn2046(*base.Module, int64, int64, int32) int32
//go:linkname Fn2126 github.com/goccy/linuxwasm2go/p90.Fn2126
func Fn2126(*base.Module, int32, int32, int64) int32
//go:linkname Fn2158 github.com/goccy/linuxwasm2go/p116.Fn2158
func Fn2158(*base.Module, int64, int32)
//go:linkname Fn2159 github.com/goccy/linuxwasm2go/p104.Fn2159
func Fn2159(*base.Module, int64, int64, int32) int32
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2188 github.com/goccy/linuxwasm2go/p122.Fn2188
func Fn2188(*base.Module, int64)
//go:linkname Fn2196 github.com/goccy/linuxwasm2go/p120.Fn2196
func Fn2196(*base.Module, int64)
//go:linkname Fn2278 github.com/goccy/linuxwasm2go/p138.Fn2278
func Fn2278(*base.Module, int64, int64, int64)
//go:linkname Fn2356 github.com/goccy/linuxwasm2go/p115.Fn2356
func Fn2356(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p118.Fn2357
func Fn2357(*base.Module, int64, int64) int32
//go:linkname Fn2358 github.com/goccy/linuxwasm2go/p116.Fn2358
func Fn2358(*base.Module, int64, int64) int32
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2642 github.com/goccy/linuxwasm2go/p23.Fn2642
func Fn2642(*base.Module, int64, int64) int64
//go:linkname Fn2691 github.com/goccy/linuxwasm2go/p132.Fn2691
func Fn2691(*base.Module, int64) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2699 github.com/goccy/linuxwasm2go/p128.Fn2699
func Fn2699(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2776 github.com/goccy/linuxwasm2go/p136.Fn2776
func Fn2776(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2784 github.com/goccy/linuxwasm2go/p84.Fn2784
func Fn2784(*base.Module, int64, int32)
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2800 github.com/goccy/linuxwasm2go/p131.Fn2800
func Fn2800(*base.Module, int64)
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2840 github.com/goccy/linuxwasm2go/p98.Fn2840
func Fn2840(*base.Module, int32)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p98.Fn2853
func Fn2853(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2860 github.com/goccy/linuxwasm2go/p134.Fn2860
func Fn2860(*base.Module, int64, int64)
//go:linkname Fn2861 github.com/goccy/linuxwasm2go/p105.Fn2861
func Fn2861(*base.Module, int64, int64, int64)
//go:linkname Fn2882 github.com/goccy/linuxwasm2go/p51.Fn2882
func Fn2882(*base.Module, int64) int32
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p64.Fn2905
func Fn2905(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p128.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3011 github.com/goccy/linuxwasm2go/p128.Fn3011
func Fn3011(*base.Module, int64, int32, int64)
//go:linkname Fn3037 github.com/goccy/linuxwasm2go/p68.Fn3037
func Fn3037(*base.Module, int64, int64, int64)
//go:linkname Fn3044 github.com/goccy/linuxwasm2go/p134.Fn3044
func Fn3044(*base.Module, int32) int64
//go:linkname Fn3045 github.com/goccy/linuxwasm2go/p114.Fn3045
func Fn3045(*base.Module, int64, int64, int64) int32
//go:linkname Fn3047 github.com/goccy/linuxwasm2go/p127.Fn3047
func Fn3047(*base.Module, int64)
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3099 github.com/goccy/linuxwasm2go/p138.Fn3099
func Fn3099(*base.Module) int32
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3136 github.com/goccy/linuxwasm2go/p100.Fn3136
func Fn3136(*base.Module, int64, int32) int32
//go:linkname Fn3140 github.com/goccy/linuxwasm2go/p124.Fn3140
func Fn3140(*base.Module, int64)
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p122.Fn3177
func Fn3177(*base.Module, int64, int64)
//go:linkname Fn3181 github.com/goccy/linuxwasm2go/p112.Fn3181
func Fn3181(*base.Module, int64, int64, int32) int32
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p67.Fn3186
func Fn3186(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p119.Fn3219
func Fn3219(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3248 github.com/goccy/linuxwasm2go/p118.Fn3248
func Fn3248(*base.Module, int64, int64, int64) int32
//go:linkname Fn3252 github.com/goccy/linuxwasm2go/p105.Fn3252
func Fn3252(*base.Module, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn3400 github.com/goccy/linuxwasm2go/p115.Fn3400
func Fn3400(*base.Module, int64, int32, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3427 github.com/goccy/linuxwasm2go/p134.Fn3427
func Fn3427(*base.Module, int64, int32)
//go:linkname Fn3434 github.com/goccy/linuxwasm2go/p98.Fn3434
func Fn3434(*base.Module, int64, int32)
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p57.Fn3461
func Fn3461(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3466 github.com/goccy/linuxwasm2go/p106.Fn3466
func Fn3466(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p87.Fn3505
func Fn3505(*base.Module, int64, int32, int32) int64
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
//go:linkname Fn3661 github.com/goccy/linuxwasm2go/p118.Fn3661
func Fn3661(*base.Module, int64)
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3770 github.com/goccy/linuxwasm2go/p123.Fn3770
func Fn3770(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3844 github.com/goccy/linuxwasm2go/p47.Fn3844
func Fn3844(*base.Module, int64) int64
//go:linkname Fn3890 github.com/goccy/linuxwasm2go/p103.Fn3890
func Fn3890(*base.Module, int64, int64, int32) int32
//go:linkname Fn3904 github.com/goccy/linuxwasm2go/p111.Fn3904
func Fn3904(*base.Module, int64, int32) int32
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p68.Fn3917
func Fn3917(*base.Module, int64, int64) int32
//go:linkname Fn3928 github.com/goccy/linuxwasm2go/p130.Fn3928
func Fn3928(*base.Module, int32, int64, int64) int32
//go:linkname Fn3932 github.com/goccy/linuxwasm2go/p130.Fn3932
func Fn3932(*base.Module, int64, int64) int32
//go:linkname Fn3962 github.com/goccy/linuxwasm2go/p111.Fn3962
func Fn3962(*base.Module, int64, int64, int64) int64
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3997 github.com/goccy/linuxwasm2go/p49.Fn3997
func Fn3997(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p127.Fn4009
func Fn4009(*base.Module, int64)
//go:linkname Fn4012 github.com/goccy/linuxwasm2go/p65.Fn4012
func Fn4012(*base.Module, int64)
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p115.Fn4020
func Fn4020(*base.Module, int64, int64, int32)
//go:linkname Fn4023 github.com/goccy/linuxwasm2go/p76.Fn4023
func Fn4023(*base.Module, int64) int32
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p99.Fn4071
func Fn4071(*base.Module, int64, int32, int64, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p101.Fn4073
func Fn4073(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4113 github.com/goccy/linuxwasm2go/p87.Fn4113
func Fn4113(*base.Module, int64, int64, int64) int32
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p102.Fn4168
func Fn4168(*base.Module, int64, int64, int32) int32
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p125.Fn4177
func Fn4177(*base.Module, int64, int64, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4180 github.com/goccy/linuxwasm2go/p74.Fn4180
func Fn4180(*base.Module, int64, int32) int64
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p70.Fn4182
func Fn4182(*base.Module, int64, int64) int32
//go:linkname Fn4188 github.com/goccy/linuxwasm2go/p116.Fn4188
func Fn4188(*base.Module, int64) int32
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4194 github.com/goccy/linuxwasm2go/p103.Fn4194
func Fn4194(*base.Module, int64, int64) int64
//go:linkname Fn4200 github.com/goccy/linuxwasm2go/p108.Fn4200
func Fn4200(*base.Module, int64, int64, int64) int32
//go:linkname Fn4266 github.com/goccy/linuxwasm2go/p100.Fn4266
func Fn4266(*base.Module, int64)
//go:linkname Fn4271 github.com/goccy/linuxwasm2go/p117.Fn4271
func Fn4271(*base.Module, int64, int64, int32, int32)
//go:linkname Fn4280 github.com/goccy/linuxwasm2go/p119.Fn4280
func Fn4280(*base.Module, int32, int64, int32, int64) int32
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p130.Fn4281
func Fn4281(*base.Module, int64, int32, int32)
//go:linkname Fn4310 github.com/goccy/linuxwasm2go/p68.Fn4310
func Fn4310(*base.Module, int64, int32, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4338 github.com/goccy/linuxwasm2go/p127.Fn4338
func Fn4338(*base.Module, int64) int64
//go:linkname Fn4373 github.com/goccy/linuxwasm2go/p102.Fn4373
func Fn4373(*base.Module, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4377 github.com/goccy/linuxwasm2go/p113.Fn4377
func Fn4377(*base.Module, int64, int64) int64
//go:linkname Fn4406 github.com/goccy/linuxwasm2go/p120.Fn4406
func Fn4406(*base.Module, int64)
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p134.Fn4415
func Fn4415(*base.Module) int32
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4422 github.com/goccy/linuxwasm2go/p117.Fn4422
func Fn4422(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4433 github.com/goccy/linuxwasm2go/p121.Fn4433
func Fn4433(*base.Module, int64, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4457 github.com/goccy/linuxwasm2go/p137.Fn4457
func Fn4457(*base.Module, int64, int64, int32) int32
//go:linkname Fn4461 github.com/goccy/linuxwasm2go/p93.Fn4461
func Fn4461(*base.Module, int64, int64, int64) int32
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p96.Fn4463
func Fn4463(*base.Module, int64, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4487 github.com/goccy/linuxwasm2go/p85.Fn4487
func Fn4487(*base.Module, int64, int32) int32
//go:linkname Fn4495 github.com/goccy/linuxwasm2go/p137.Fn4495
func Fn4495(*base.Module, int32) int64
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4501 github.com/goccy/linuxwasm2go/p133.Fn4501
func Fn4501(*base.Module, int32) int64
//go:linkname Fn4507 github.com/goccy/linuxwasm2go/p73.Fn4507
func Fn4507(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4533 github.com/goccy/linuxwasm2go/p122.Fn4533
func Fn4533(*base.Module, int64, int32) int32
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4561 github.com/goccy/linuxwasm2go/p69.Fn4561
func Fn4561(*base.Module, int64, int32) int32
//go:linkname Fn4576 github.com/goccy/linuxwasm2go/p46.Fn4576
func Fn4576(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4640 github.com/goccy/linuxwasm2go/p120.Fn4640
func Fn4640(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4711 github.com/goccy/linuxwasm2go/p109.Fn4711
func Fn4711(*base.Module, int64, int64, int32)
//go:linkname Fn4758 github.com/goccy/linuxwasm2go/p129.Fn4758
func Fn4758(*base.Module, int64) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4765 github.com/goccy/linuxwasm2go/p126.Fn4765
func Fn4765(*base.Module, int64, int32)
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4778 github.com/goccy/linuxwasm2go/p136.Fn4778
func Fn4778(*base.Module, int64, int32) int32
//go:linkname Fn4889 github.com/goccy/linuxwasm2go/p95.Fn4889
func Fn4889(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p98.Fn4890
func Fn4890(*base.Module, int64)
//go:linkname Fn4893 github.com/goccy/linuxwasm2go/p137.Fn4893
func Fn4893(*base.Module, int64, int64) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5405 github.com/goccy/linuxwasm2go/p75.Fn5405
func Fn5405(*base.Module, int32, int64, int32) int64
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p114.Fn5413
func Fn5413(*base.Module, int64, int64, int64)
//go:linkname Fn5425 github.com/goccy/linuxwasm2go/p81.Fn5425
func Fn5425(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn5525 github.com/goccy/linuxwasm2go/p130.Fn5525
func Fn5525(*base.Module, int64, int64, int64) int32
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
//go:linkname Fn5718 github.com/goccy/linuxwasm2go/p131.Fn5718
func Fn5718(*base.Module, int64, int64, int64)
//go:linkname Fn5719 github.com/goccy/linuxwasm2go/p137.Fn5719
func Fn5719(*base.Module, int64)
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5801 github.com/goccy/linuxwasm2go/p107.Fn5801
func Fn5801(*base.Module, int64, int64, int64) int64
//go:linkname Fn5804 github.com/goccy/linuxwasm2go/p83.Fn5804
func Fn5804(*base.Module, int64)
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p126.Fn5874
func Fn5874(*base.Module, int64, int64)
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p9.Fn6119
func Fn6119(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6261 github.com/goccy/linuxwasm2go/p60.Fn6261
func Fn6261(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p136.Fn6312
func Fn6312(*base.Module, int64, int32, int32) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6494 github.com/goccy/linuxwasm2go/p25.Fn6494
func Fn6494(*base.Module, int64)
//go:linkname Fn6687 github.com/goccy/linuxwasm2go/p124.Fn6687
func Fn6687(*base.Module, int64, int64) int64
//go:linkname Fn6689 github.com/goccy/linuxwasm2go/p128.Fn6689
func Fn6689(*base.Module, int64, int64, int64) int64
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p134.Fn6717
func Fn6717(*base.Module, int64, int64, int64, int64)
//go:linkname Fn7101 github.com/goccy/linuxwasm2go/p113.Fn7101
func Fn7101(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn7102 github.com/goccy/linuxwasm2go/p113.Fn7102
func Fn7102(*base.Module, int64, int32)
//go:linkname Fn7215 github.com/goccy/linuxwasm2go/p52.Fn7215
func Fn7215(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn7260 github.com/goccy/linuxwasm2go/p65.Fn7260
func Fn7260(*base.Module, int64) int32
//go:linkname Fn7285 github.com/goccy/linuxwasm2go/p109.Fn7285
func Fn7285(*base.Module, int64, int64)
//go:linkname Fn7367 github.com/goccy/linuxwasm2go/p105.Fn7367
func Fn7367(*base.Module, int64, int64) int64
//go:linkname Fn7400 github.com/goccy/linuxwasm2go/p126.Fn7400
func Fn7400(*base.Module, int64, int32) int64
//go:linkname Fn7602 github.com/goccy/linuxwasm2go/p80.Fn7602
func Fn7602(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn7647 github.com/goccy/linuxwasm2go/p92.Fn7647
func Fn7647(*base.Module, int64, int64)
//go:linkname Fn7649 github.com/goccy/linuxwasm2go/p77.Fn7649
func Fn7649(*base.Module, int64, int64, int64) int32
//go:linkname Fn7835 github.com/goccy/linuxwasm2go/p68.Fn7835
func Fn7835(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7837 github.com/goccy/linuxwasm2go/p113.Fn7837
func Fn7837(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7978 github.com/goccy/linuxwasm2go/p134.Fn7978
func Fn7978(*base.Module, int64) int32
//go:linkname Fn7981 github.com/goccy/linuxwasm2go/p134.Fn7981
func Fn7981(*base.Module, int64) int32
//go:linkname Fn8010 github.com/goccy/linuxwasm2go/p136.Fn8010
func Fn8010(*base.Module, int64, int64)
//go:linkname Fn8127 github.com/goccy/linuxwasm2go/p126.Fn8127
func Fn8127(*base.Module, int64, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8189 github.com/goccy/linuxwasm2go/p138.Fn8189
func Fn8189(*base.Module, int64) int64
//go:linkname Fn8199 github.com/goccy/linuxwasm2go/p137.Fn8199
func Fn8199(*base.Module, int64) int32
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p125.Fn8215
func Fn8215(*base.Module, int64)
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8420 github.com/goccy/linuxwasm2go/p110.Fn8420
func Fn8420(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8461 github.com/goccy/linuxwasm2go/p107.Fn8461
func Fn8461(*base.Module, int64, int64, int32)
//go:linkname Fn8497 github.com/goccy/linuxwasm2go/p127.Fn8497
func Fn8497(*base.Module, int64)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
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
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8770 github.com/goccy/linuxwasm2go/p137.Fn8770
func Fn8770(*base.Module, int64) int32
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8817 github.com/goccy/linuxwasm2go/p72.Fn8817
func Fn8817(*base.Module, int64, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8920 github.com/goccy/linuxwasm2go/p122.Fn8920
func Fn8920(*base.Module, int64, int32) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn8952 github.com/goccy/linuxwasm2go/p134.Fn8952
func Fn8952(*base.Module, int64, int32) int32
//go:linkname Fn8965 github.com/goccy/linuxwasm2go/p90.Fn8965
func Fn8965(*base.Module, int64, int32, int64) int64
//go:linkname Fn8998 github.com/goccy/linuxwasm2go/p95.Fn8998
func Fn8998(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn9152 github.com/goccy/linuxwasm2go/p119.Fn9152
func Fn9152(*base.Module, int64, int64)
//go:linkname Fn9175 github.com/goccy/linuxwasm2go/p93.Fn9175
func Fn9175(*base.Module, int64)
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p136.Fn9176
func Fn9176(*base.Module, int64) int32
//go:linkname Fn9177 github.com/goccy/linuxwasm2go/p89.Fn9177
func Fn9177(*base.Module, int64, int64) int32
//go:linkname Fn9287 github.com/goccy/linuxwasm2go/p96.Fn9287
func Fn9287(*base.Module, int64, int64, int32) int32
//go:linkname Fn9333 github.com/goccy/linuxwasm2go/p59.Fn9333
func Fn9333(*base.Module, int64, int32)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9495 github.com/goccy/linuxwasm2go/p134.Fn9495
func Fn9495(*base.Module, int64)
//go:linkname Fn9499 github.com/goccy/linuxwasm2go/p105.Fn9499
func Fn9499(*base.Module, int64)
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9643 github.com/goccy/linuxwasm2go/p67.Fn9643
func Fn9643(*base.Module, int64, int64, int64) int32
//go:linkname Fn9722 github.com/goccy/linuxwasm2go/p138.Fn9722
func Fn9722(*base.Module, int64)
//go:linkname Fn9806 github.com/goccy/linuxwasm2go/p130.Fn9806
func Fn9806(*base.Module, int64)
//go:linkname Fn9952 github.com/goccy/linuxwasm2go/p133.Fn9952
func Fn9952(*base.Module, int64)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn9974 github.com/goccy/linuxwasm2go/p133.Fn9974
func Fn9974(*base.Module, int64, int64, int32) int64
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10034 github.com/goccy/linuxwasm2go/p122.Fn10034
func Fn10034(*base.Module, int64) int32
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10039 github.com/goccy/linuxwasm2go/p124.Fn10039
func Fn10039(*base.Module, int64, int64)
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p137.Fn10063
func Fn10063(*base.Module, int64)
//go:linkname Fn10073 github.com/goccy/linuxwasm2go/p102.Fn10073
func Fn10073(*base.Module)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10076 github.com/goccy/linuxwasm2go/p136.Fn10076
func Fn10076(*base.Module, int64, int64, int64, int64)
//go:linkname Fn10108 github.com/goccy/linuxwasm2go/p127.Fn10108
func Fn10108(*base.Module, int64, int64) int32
//go:linkname Fn10109 github.com/goccy/linuxwasm2go/p128.Fn10109
func Fn10109(*base.Module, int64, int64)
//go:linkname Fn10114 github.com/goccy/linuxwasm2go/p104.Fn10114
func Fn10114(*base.Module, int64)
//go:linkname Fn10116 github.com/goccy/linuxwasm2go/p106.Fn10116
func Fn10116(*base.Module, int64) int32
//go:linkname Fn10119 github.com/goccy/linuxwasm2go/p121.Fn10119
func Fn10119(*base.Module, int64)
//go:linkname Fn10151 github.com/goccy/linuxwasm2go/p137.Fn10151
func Fn10151(*base.Module, int64) int32
//go:linkname Fn10164 github.com/goccy/linuxwasm2go/p130.Fn10164
func Fn10164(*base.Module)
//go:linkname Fn10167 github.com/goccy/linuxwasm2go/p48.Fn10167
func Fn10167(*base.Module, int64) int32
//go:linkname Fn10179 github.com/goccy/linuxwasm2go/p113.Fn10179
func Fn10179(*base.Module, int64, int64)
//go:linkname Fn10217 github.com/goccy/linuxwasm2go/p119.Fn10217
func Fn10217(*base.Module, int64, int64, int64) int32
//go:linkname Fn10252 github.com/goccy/linuxwasm2go/p136.Fn10252
func Fn10252(*base.Module, int64) int64
//go:linkname Fn10318 github.com/goccy/linuxwasm2go/p91.Fn10318
func Fn10318(*base.Module, int32) int32
//go:linkname Fn10360 github.com/goccy/linuxwasm2go/p102.Fn10360
func Fn10360(*base.Module) int32
//go:linkname Fn10414 github.com/goccy/linuxwasm2go/p132.Fn10414
func Fn10414(*base.Module, int64, int64)
//go:linkname Fn10416 github.com/goccy/linuxwasm2go/p112.Fn10416
func Fn10416(*base.Module, int64, int64) int32
//go:linkname Fn10433 github.com/goccy/linuxwasm2go/p117.Fn10433
func Fn10433(*base.Module, int64)
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p93.Fn10439
func Fn10439(*base.Module, int64, int32, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10446 github.com/goccy/linuxwasm2go/p125.Fn10446
func Fn10446(*base.Module, int64, int64, int64) int32
//go:linkname Fn10462 github.com/goccy/linuxwasm2go/p104.Fn10462
func Fn10462(*base.Module, int64) int64
//go:linkname Fn10808 github.com/goccy/linuxwasm2go/p106.Fn10808
func Fn10808(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10830 github.com/goccy/linuxwasm2go/p57.Fn10830
func Fn10830(*base.Module, int64, int32) int32
//go:linkname Fn11049 github.com/goccy/linuxwasm2go/p108.Fn11049
func Fn11049(*base.Module, int64, int32) int32
//go:linkname Fn11164 github.com/goccy/linuxwasm2go/p107.Fn11164
func Fn11164(*base.Module, int64)
//go:linkname Fn11182 github.com/goccy/linuxwasm2go/p88.Fn11182
func Fn11182(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn11221 github.com/goccy/linuxwasm2go/p122.Fn11221
func Fn11221(*base.Module, int64, int32, int64) int32
//go:linkname Fn11400 github.com/goccy/linuxwasm2go/p84.Fn11400
func Fn11400(*base.Module, int64, int64)
//go:linkname Fn11464 github.com/goccy/linuxwasm2go/p34.Fn11464
func Fn11464(*base.Module, int32) int64
//go:linkname Fn11475 github.com/goccy/linuxwasm2go/p41.Fn11475
func Fn11475(*base.Module, int64) int32
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p128.Fn11634
func Fn11634(*base.Module, int64)
//go:linkname Fn11645 github.com/goccy/linuxwasm2go/p70.Fn11645
func Fn11645(*base.Module, int64, int64)
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p131.Fn11884
func Fn11884(*base.Module, int64)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11968 github.com/goccy/linuxwasm2go/p91.Fn11968
func Fn11968(*base.Module, int64, int64) int32
//go:linkname Fn11969 github.com/goccy/linuxwasm2go/p79.Fn11969
func Fn11969(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11978 github.com/goccy/linuxwasm2go/p29.Fn11978
func Fn11978(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11988 github.com/goccy/linuxwasm2go/p95.Fn11988
func Fn11988(*base.Module, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12094 github.com/goccy/linuxwasm2go/p96.Fn12094
func Fn12094(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn12175 github.com/goccy/linuxwasm2go/p131.Fn12175
func Fn12175(*base.Module, int64, int32) int64
//go:linkname Fn12180 github.com/goccy/linuxwasm2go/p104.Fn12180
func Fn12180(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12187 github.com/goccy/linuxwasm2go/p103.Fn12187
func Fn12187(*base.Module, int64, int64) int32
//go:linkname Fn12201 github.com/goccy/linuxwasm2go/p29.Fn12201
func Fn12201(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12202 github.com/goccy/linuxwasm2go/p115.Fn12202
func Fn12202(*base.Module, int64) int32
//go:linkname Fn12250 github.com/goccy/linuxwasm2go/p121.Fn12250
func Fn12250(*base.Module, int64)
//go:linkname Fn12251 github.com/goccy/linuxwasm2go/p130.Fn12251
func Fn12251(*base.Module, int64)
//go:linkname Fn12252 github.com/goccy/linuxwasm2go/p132.Fn12252
func Fn12252(*base.Module, int64) int64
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
//go:linkname Fn12334 github.com/goccy/linuxwasm2go/p97.Fn12334
func Fn12334(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12337 github.com/goccy/linuxwasm2go/p78.Fn12337
func Fn12337(*base.Module, int64, int32, int64) int32
//go:linkname Fn12354 github.com/goccy/linuxwasm2go/p53.Fn12354
func Fn12354(*base.Module, int64) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12361 github.com/goccy/linuxwasm2go/p85.Fn12361
func Fn12361(*base.Module, int64)
//go:linkname Fn12365 github.com/goccy/linuxwasm2go/p63.Fn12365
func Fn12365(*base.Module, int32, int64, int32, int64, int32, int32) int64
//go:linkname Fn12393 github.com/goccy/linuxwasm2go/p131.Fn12393
func Fn12393(*base.Module, int64, int32) int32
//go:linkname Fn12402 github.com/goccy/linuxwasm2go/p125.Fn12402
func Fn12402(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12490 github.com/goccy/linuxwasm2go/p96.Fn12490
func Fn12490(*base.Module, int64, int32) int32
//go:linkname Fn12507 github.com/goccy/linuxwasm2go/p134.Fn12507
func Fn12507(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12559 github.com/goccy/linuxwasm2go/p100.Fn12559
func Fn12559(*base.Module, int64)
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn12761 github.com/goccy/linuxwasm2go/p125.Fn12761
func Fn12761(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn12981 github.com/goccy/linuxwasm2go/p107.Fn12981
func Fn12981(*base.Module, int64)
//go:linkname Fn13021 github.com/goccy/linuxwasm2go/p128.Fn13021
func Fn13021(*base.Module, int64)
//go:linkname Fn13057 github.com/goccy/linuxwasm2go/p136.Fn13057
func Fn13057(*base.Module, int64)
//go:linkname Fn13058 github.com/goccy/linuxwasm2go/p136.Fn13058
func Fn13058(*base.Module, int64)
//go:linkname Fn13070 github.com/goccy/linuxwasm2go/p127.Fn13070
func Fn13070(*base.Module, int64)
//go:linkname Fn13102 github.com/goccy/linuxwasm2go/p131.Fn13102
func Fn13102(*base.Module, int64, int64) int32
//go:linkname Fn13150 github.com/goccy/linuxwasm2go/p50.Fn13150
func Fn13150(*base.Module, int64) int32
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13210 github.com/goccy/linuxwasm2go/p136.Fn13210
func Fn13210(*base.Module, int64)
//go:linkname Fn13271 github.com/goccy/linuxwasm2go/p94.Fn13271
func Fn13271(*base.Module, int32) int32
//go:linkname Fn13321 github.com/goccy/linuxwasm2go/p114.Fn13321
func Fn13321(*base.Module, int64, int32) int32
//go:linkname Fn13322 github.com/goccy/linuxwasm2go/p116.Fn13322
func Fn13322(*base.Module, int64, int32)
//go:linkname Fn13388 github.com/goccy/linuxwasm2go/p42.Fn13388
func Fn13388(*base.Module, int64, int64, int32) int32
//go:linkname Fn13423 github.com/goccy/linuxwasm2go/p137.Fn13423
func Fn13423(*base.Module, int64, int64)
//go:linkname Fn13443 github.com/goccy/linuxwasm2go/p115.Fn13443
func Fn13443(*base.Module, int64, int64, int64) int64
//go:linkname Fn13466 github.com/goccy/linuxwasm2go/p136.Fn13466
func Fn13466(*base.Module, int64, int32, int64) int32
//go:linkname Fn13469 github.com/goccy/linuxwasm2go/p125.Fn13469
func Fn13469(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn13951 github.com/goccy/linuxwasm2go/p105.Fn13951
func Fn13951(*base.Module, int64, int64, int64)
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p45.Fn13957
func Fn13957(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn14022 github.com/goccy/linuxwasm2go/p137.Fn14022
func Fn14022(*base.Module, int64)
//go:linkname Fn14025 github.com/goccy/linuxwasm2go/p136.Fn14025
func Fn14025(*base.Module, int64, int64, int64) int32
//go:linkname Fn14039 github.com/goccy/linuxwasm2go/p60.Fn14039
func Fn14039(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14122 github.com/goccy/linuxwasm2go/p100.Fn14122
func Fn14122(*base.Module, int64, int32)
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p85.Fn14140
func Fn14140(*base.Module, int64)
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p119.Fn14151
func Fn14151(*base.Module, int64)
//go:linkname Fn14251 github.com/goccy/linuxwasm2go/p93.Fn14251
func Fn14251(*base.Module, int64)
//go:linkname Fn14382 github.com/goccy/linuxwasm2go/p72.Fn14382
func Fn14382(*base.Module, int64, int64, int64) int32
//go:linkname Fn14386 github.com/goccy/linuxwasm2go/p118.Fn14386
func Fn14386(*base.Module, int64, int32)
//go:linkname Fn14389 github.com/goccy/linuxwasm2go/p113.Fn14389
func Fn14389(*base.Module, int64, int64, int64) int64
//go:linkname Fn14439 github.com/goccy/linuxwasm2go/p104.Fn14439
func Fn14439(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn14518 github.com/goccy/linuxwasm2go/p98.Fn14518
func Fn14518(*base.Module, int64, int64, int32) int32
//go:linkname Fn14539 github.com/goccy/linuxwasm2go/p119.Fn14539
func Fn14539(*base.Module, int64, int32) int32
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p69.Fn14571
func Fn14571(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn14818 github.com/goccy/linuxwasm2go/p47.Fn14818
func Fn14818(*base.Module, int64, int32) int32
//go:linkname Fn14888 github.com/goccy/linuxwasm2go/p95.Fn14888
func Fn14888(*base.Module, int64, int32) int32
//go:linkname Fn14973 github.com/goccy/linuxwasm2go/p91.Fn14973
func Fn14973(*base.Module, int64, int64)
//go:linkname Fn14990 github.com/goccy/linuxwasm2go/p128.Fn14990
func Fn14990(*base.Module, int64, int64)
//go:linkname Fn15018 github.com/goccy/linuxwasm2go/p115.Fn15018
func Fn15018(*base.Module, int64, int32)
//go:linkname Fn15021 github.com/goccy/linuxwasm2go/p125.Fn15021
func Fn15021(*base.Module, int64)
//go:linkname Fn15022 github.com/goccy/linuxwasm2go/p88.Fn15022
func Fn15022(*base.Module, int64)
//go:linkname Fn15026 github.com/goccy/linuxwasm2go/p84.Fn15026
func Fn15026(*base.Module, int64)
//go:linkname Fn15029 github.com/goccy/linuxwasm2go/p130.Fn15029
func Fn15029(*base.Module, int64)
//go:linkname Fn15034 github.com/goccy/linuxwasm2go/p83.Fn15034
func Fn15034(*base.Module, int64, int64, int32)
//go:linkname Fn15055 github.com/goccy/linuxwasm2go/p89.Fn15055
func Fn15055(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn15057 github.com/goccy/linuxwasm2go/p138.Fn15057
func Fn15057(*base.Module, int32, int64)
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15489 github.com/goccy/linuxwasm2go/p59.Fn15489
func Fn15489(*base.Module, int64, int32, int64, int32, int64, int32, int32, int32, int32, int32)
//go:linkname Fn15872 github.com/goccy/linuxwasm2go/p122.Fn15872
func Fn15872(*base.Module, int64) int64
//go:linkname Fn15873 github.com/goccy/linuxwasm2go/p110.Fn15873
func Fn15873(*base.Module, int64, int32)
//go:linkname Fn15885 github.com/goccy/linuxwasm2go/p49.Fn15885
func Fn15885(*base.Module, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15929 github.com/goccy/linuxwasm2go/p98.Fn15929
func Fn15929(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15930 github.com/goccy/linuxwasm2go/p126.Fn15930
func Fn15930(*base.Module, int64, int32, int64) int32
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15955 github.com/goccy/linuxwasm2go/p126.Fn15955
func Fn15955(*base.Module, int64, int64) int32
//go:linkname Fn15963 github.com/goccy/linuxwasm2go/p108.Fn15963
func Fn15963(*base.Module, int64, int32) int32
//go:linkname Fn15964 github.com/goccy/linuxwasm2go/p73.Fn15964
func Fn15964(*base.Module, int64, int32) int32
//go:linkname Fn15970 github.com/goccy/linuxwasm2go/p109.Fn15970
func Fn15970(*base.Module, int64, int32) int32
//go:linkname Fn15974 github.com/goccy/linuxwasm2go/p88.Fn15974
func Fn15974(*base.Module, int64) int32
//go:linkname Fn16020 github.com/goccy/linuxwasm2go/p93.Fn16020
func Fn16020(*base.Module, int64, int64) int32
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16246 github.com/goccy/linuxwasm2go/p126.Fn16246
func Fn16246(*base.Module, int64, int64) int64
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16279 github.com/goccy/linuxwasm2go/p122.Fn16279
func Fn16279(*base.Module, int64) int64
//go:linkname Fn16286 github.com/goccy/linuxwasm2go/p131.Fn16286
func Fn16286(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16294 github.com/goccy/linuxwasm2go/p134.Fn16294
func Fn16294(*base.Module, int64) int64
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16298 github.com/goccy/linuxwasm2go/p136.Fn16298
func Fn16298(*base.Module, int64)
//go:linkname Fn16300 github.com/goccy/linuxwasm2go/p122.Fn16300
func Fn16300(*base.Module, int64, int64, int64) int64
//go:linkname Fn16303 github.com/goccy/linuxwasm2go/p75.Fn16303
func Fn16303(*base.Module, int64, int64, int64) int32
//go:linkname Fn16320 github.com/goccy/linuxwasm2go/p108.Fn16320
func Fn16320(*base.Module, int64) int64
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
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
//go:linkname Fn16374 github.com/goccy/linuxwasm2go/p132.Fn16374
func Fn16374(*base.Module, int64, int64) int32
//go:linkname Fn16390 github.com/goccy/linuxwasm2go/p101.Fn16390
func Fn16390(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16416 github.com/goccy/linuxwasm2go/p132.Fn16416
func Fn16416(*base.Module, int64, int64, int32, int64) int64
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
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17705 github.com/goccy/linuxwasm2go/p8.Fn17705
func Fn17705(*base.Module, int64, int64, int32)
//go:linkname Fn17976 github.com/goccy/linuxwasm2go/p138.Fn17976
func Fn17976(*base.Module, int64, int64, int64)
//go:linkname Fn17977 github.com/goccy/linuxwasm2go/p35.Fn17977
func Fn17977(*base.Module, int64)
