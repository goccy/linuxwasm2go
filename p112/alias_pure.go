//go:build !(linux || darwin) || !arm64 && !amd64

package p112

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn160 github.com/goccy/linuxwasm2go/p136.Fn160
func Fn160(*base.Module) int64
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p132.Fn222
func Fn222(*base.Module, int32)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn256 github.com/goccy/linuxwasm2go/p135.Fn256
func Fn256(*base.Module) int64
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn275 github.com/goccy/linuxwasm2go/p89.Fn275
func Fn275(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn442 github.com/goccy/linuxwasm2go/p89.Fn442
func Fn442(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn536 github.com/goccy/linuxwasm2go/p135.Fn536
func Fn536(*base.Module, int64, int64, int32) int32
//go:linkname Fn549 github.com/goccy/linuxwasm2go/p114.Fn549
func Fn549(*base.Module) int32
//go:linkname Fn550 github.com/goccy/linuxwasm2go/p93.Fn550
func Fn550(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn552 github.com/goccy/linuxwasm2go/p83.Fn552
func Fn552(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn580 github.com/goccy/linuxwasm2go/p124.Fn580
func Fn580(*base.Module, int32, int64, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p94.Fn597
func Fn597(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn604 github.com/goccy/linuxwasm2go/p123.Fn604
func Fn604(*base.Module, int64, int64)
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
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p134.Fn760
func Fn760(*base.Module, int64)
//go:linkname Fn850 github.com/goccy/linuxwasm2go/p135.Fn850
func Fn850(*base.Module, int32) int64
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p133.Fn856
func Fn856(*base.Module, int64) int32
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1057 github.com/goccy/linuxwasm2go/p133.Fn1057
func Fn1057(*base.Module, int64)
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
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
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
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p137.Fn1396
func Fn1396(*base.Module, int64) int64
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p135.Fn1397
func Fn1397(*base.Module, int64, int64)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p76.Fn1445
func Fn1445(*base.Module, int64, int32, int32, int32, int64, int32)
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
//go:linkname Fn1609 github.com/goccy/linuxwasm2go/p88.Fn1609
func Fn1609(*base.Module, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1626 github.com/goccy/linuxwasm2go/p82.Fn1626
func Fn1626(*base.Module, int64) int32
//go:linkname Fn1628 github.com/goccy/linuxwasm2go/p128.Fn1628
func Fn1628(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p117.Fn1629
func Fn1629(*base.Module, int64) int32
//go:linkname Fn1632 github.com/goccy/linuxwasm2go/p137.Fn1632
func Fn1632(*base.Module) int64
//go:linkname Fn1634 github.com/goccy/linuxwasm2go/p69.Fn1634
func Fn1634(*base.Module, int64, int32) int32
//go:linkname Fn1637 github.com/goccy/linuxwasm2go/p114.Fn1637
func Fn1637(*base.Module, int64)
//go:linkname Fn1732 github.com/goccy/linuxwasm2go/p86.Fn1732
func Fn1732(*base.Module, int64, int32) int32
//go:linkname Fn1738 github.com/goccy/linuxwasm2go/p134.Fn1738
func Fn1738(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p134.Fn1739
func Fn1739(*base.Module, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p73.Fn1763
func Fn1763(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1920 github.com/goccy/linuxwasm2go/p84.Fn1920
func Fn1920(*base.Module)
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p137.Fn1930
func Fn1930(*base.Module, int64)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1960 github.com/goccy/linuxwasm2go/p123.Fn1960
func Fn1960(*base.Module, int64, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p111.Fn1971
func Fn1971(*base.Module)
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p74.Fn1973
func Fn1973(*base.Module, int32)
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p136.Fn1988
func Fn1988(*base.Module) int64
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2502 github.com/goccy/linuxwasm2go/p95.Fn2502
func Fn2502(*base.Module, int64, int64) int32
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2675 github.com/goccy/linuxwasm2go/p100.Fn2675
func Fn2675(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2823 github.com/goccy/linuxwasm2go/p99.Fn2823
func Fn2823(*base.Module, int64, int64, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p98.Fn2853
func Fn2853(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p103.Fn2857
func Fn2857(*base.Module, int64, int64, int64) int32
//go:linkname Fn2858 github.com/goccy/linuxwasm2go/p138.Fn2858
func Fn2858(*base.Module, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3141 github.com/goccy/linuxwasm2go/p42.Fn3141
func Fn3141(*base.Module, int32, int64, int32)
//go:linkname Fn3180 github.com/goccy/linuxwasm2go/p54.Fn3180
func Fn3180(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p96.Fn3231
func Fn3231(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p138.Fn3271
func Fn3271(*base.Module, int64, int64)
//go:linkname Fn3367 github.com/goccy/linuxwasm2go/p76.Fn3367
func Fn3367(*base.Module, int64, int64) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3493 github.com/goccy/linuxwasm2go/p114.Fn3493
func Fn3493(*base.Module, int64, int64)
//go:linkname Fn3500 github.com/goccy/linuxwasm2go/p106.Fn3500
func Fn3500(*base.Module, int64, int64, int64)
//go:linkname Fn3501 github.com/goccy/linuxwasm2go/p63.Fn3501
func Fn3501(*base.Module, int64, int64, int32, int32, int32) int32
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
//go:linkname Fn3539 github.com/goccy/linuxwasm2go/p113.Fn3539
func Fn3539(*base.Module, int64) int64
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p61.Fn3751
func Fn3751(*base.Module, int64, int32, int32) int32
//go:linkname Fn3758 github.com/goccy/linuxwasm2go/p68.Fn3758
func Fn3758(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4022 github.com/goccy/linuxwasm2go/p93.Fn4022
func Fn4022(*base.Module, int64, int64) int64
//go:linkname Fn4031 github.com/goccy/linuxwasm2go/p83.Fn4031
func Fn4031(*base.Module, int64, int32, int64) int32
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p99.Fn4071
func Fn4071(*base.Module, int64, int32, int64, int64)
//go:linkname Fn4074 github.com/goccy/linuxwasm2go/p137.Fn4074
func Fn4074(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4166 github.com/goccy/linuxwasm2go/p130.Fn4166
func Fn4166(*base.Module, int64) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p102.Fn4168
func Fn4168(*base.Module, int64, int64, int32) int32
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4195 github.com/goccy/linuxwasm2go/p119.Fn4195
func Fn4195(*base.Module, int64, int32, int64) int32
//go:linkname Fn4198 github.com/goccy/linuxwasm2go/p109.Fn4198
func Fn4198(*base.Module, int64, int64) int64
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p99.Fn4240
func Fn4240(*base.Module, int32, int64) int32
//go:linkname Fn4251 github.com/goccy/linuxwasm2go/p89.Fn4251
func Fn4251(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p130.Fn4281
func Fn4281(*base.Module, int64, int32, int32)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4437 github.com/goccy/linuxwasm2go/p135.Fn4437
func Fn4437(*base.Module, int64, int64) int32
//go:linkname Fn4457 github.com/goccy/linuxwasm2go/p137.Fn4457
func Fn4457(*base.Module, int64, int64, int32) int32
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4500 github.com/goccy/linuxwasm2go/p131.Fn4500
func Fn4500(*base.Module, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4769 github.com/goccy/linuxwasm2go/p99.Fn4769
func Fn4769(*base.Module, int64, int64, int64) int32
//go:linkname Fn4866 github.com/goccy/linuxwasm2go/p138.Fn4866
func Fn4866(*base.Module, int64) int32
//go:linkname Fn4918 github.com/goccy/linuxwasm2go/p137.Fn4918
func Fn4918(*base.Module, int64)
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn5004 github.com/goccy/linuxwasm2go/p83.Fn5004
func Fn5004(*base.Module, int64, int64, int32) int64
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5221 github.com/goccy/linuxwasm2go/p62.Fn5221
func Fn5221(*base.Module, int32) int64
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5366 github.com/goccy/linuxwasm2go/p125.Fn5366
func Fn5366(*base.Module, int64, int32, int64)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p91.Fn5712
func Fn5712(*base.Module, int64)
//go:linkname Fn5718 github.com/goccy/linuxwasm2go/p131.Fn5718
func Fn5718(*base.Module, int64, int64, int64)
//go:linkname Fn5719 github.com/goccy/linuxwasm2go/p137.Fn5719
func Fn5719(*base.Module, int64)
//go:linkname Fn5845 github.com/goccy/linuxwasm2go/p136.Fn5845
func Fn5845(*base.Module, int64, int64) int64
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p137.Fn5846
func Fn5846(*base.Module, int64)
//go:linkname Fn5852 github.com/goccy/linuxwasm2go/p134.Fn5852
func Fn5852(*base.Module, int64, int64, int64) int32
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6070 github.com/goccy/linuxwasm2go/p95.Fn6070
func Fn6070(*base.Module, int64, int64, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p126.Fn6311
func Fn6311(*base.Module, int64, int32, int64) int32
//go:linkname Fn6313 github.com/goccy/linuxwasm2go/p137.Fn6313
func Fn6313(*base.Module, int64, int64, int32) int64
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6400 github.com/goccy/linuxwasm2go/p84.Fn6400
func Fn6400(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn6408 github.com/goccy/linuxwasm2go/p125.Fn6408
func Fn6408(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn6415 github.com/goccy/linuxwasm2go/p9.Fn6415
func Fn6415(*base.Module, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p129.Fn6508
func Fn6508(*base.Module, int64) int32
//go:linkname Fn6516 github.com/goccy/linuxwasm2go/p89.Fn6516
func Fn6516(*base.Module, int64, int32)
//go:linkname Fn6547 github.com/goccy/linuxwasm2go/p73.Fn6547
func Fn6547(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn7490 github.com/goccy/linuxwasm2go/p84.Fn7490
func Fn7490(*base.Module, int64, int64, int32)
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p54.Fn7611
func Fn7611(*base.Module, int64, int64, int32) int32
//go:linkname Fn7617 github.com/goccy/linuxwasm2go/p123.Fn7617
func Fn7617(*base.Module, int64, int64) int32
//go:linkname Fn7621 github.com/goccy/linuxwasm2go/p42.Fn7621
func Fn7621(*base.Module, int64, int64, int32) int32
//go:linkname Fn7837 github.com/goccy/linuxwasm2go/p113.Fn7837
func Fn7837(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7893 github.com/goccy/linuxwasm2go/p108.Fn7893
func Fn7893(*base.Module, int64, int64, int32) int32
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7979 github.com/goccy/linuxwasm2go/p134.Fn7979
func Fn7979(*base.Module, int64, int32) int32
//go:linkname Fn7998 github.com/goccy/linuxwasm2go/p135.Fn7998
func Fn7998(*base.Module, int64) int32
//go:linkname Fn8029 github.com/goccy/linuxwasm2go/p135.Fn8029
func Fn8029(*base.Module, int64, int64, int32) int32
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p114.Fn8192
func Fn8192(*base.Module, int64, int64, int64) int32
//go:linkname Fn8208 github.com/goccy/linuxwasm2go/p125.Fn8208
func Fn8208(*base.Module, int32) int64
//go:linkname Fn8209 github.com/goccy/linuxwasm2go/p67.Fn8209
func Fn8209(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn8306 github.com/goccy/linuxwasm2go/p131.Fn8306
func Fn8306(*base.Module, int64)
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p84.Fn8428
func Fn8428(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8437 github.com/goccy/linuxwasm2go/p126.Fn8437
func Fn8437(*base.Module, int64)
//go:linkname Fn8439 github.com/goccy/linuxwasm2go/p54.Fn8439
func Fn8439(*base.Module, int64, int32, int32) int32
//go:linkname Fn8440 github.com/goccy/linuxwasm2go/p77.Fn8440
func Fn8440(*base.Module, int64, int32)
//go:linkname Fn8446 github.com/goccy/linuxwasm2go/p113.Fn8446
func Fn8446(*base.Module, int64) int32
//go:linkname Fn8447 github.com/goccy/linuxwasm2go/p95.Fn8447
func Fn8447(*base.Module, int64, int64)
//go:linkname Fn8456 github.com/goccy/linuxwasm2go/p117.Fn8456
func Fn8456(*base.Module, int64)
//go:linkname Fn8457 github.com/goccy/linuxwasm2go/p71.Fn8457
func Fn8457(*base.Module, int64, int32)
//go:linkname Fn8482 github.com/goccy/linuxwasm2go/p109.Fn8482
func Fn8482(*base.Module, int64, int32) int32
//go:linkname Fn8495 github.com/goccy/linuxwasm2go/p106.Fn8495
func Fn8495(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn8512 github.com/goccy/linuxwasm2go/p134.Fn8512
func Fn8512(*base.Module, int64)
//go:linkname Fn8673 github.com/goccy/linuxwasm2go/p137.Fn8673
func Fn8673(*base.Module, int32, int32) int64
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8814 github.com/goccy/linuxwasm2go/p126.Fn8814
func Fn8814(*base.Module, int64, int64, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8897 github.com/goccy/linuxwasm2go/p126.Fn8897
func Fn8897(*base.Module, int64) int64
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p136.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8930 github.com/goccy/linuxwasm2go/p106.Fn8930
func Fn8930(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn8933 github.com/goccy/linuxwasm2go/p136.Fn8933
func Fn8933(*base.Module, int64, int32)
//go:linkname Fn9027 github.com/goccy/linuxwasm2go/p60.Fn9027
func Fn9027(*base.Module, int64, int64) int64
//go:linkname Fn9029 github.com/goccy/linuxwasm2go/p86.Fn9029
func Fn9029(*base.Module, int64) int32
//go:linkname Fn9062 github.com/goccy/linuxwasm2go/p129.Fn9062
func Fn9062(*base.Module, int64)
//go:linkname Fn9106 github.com/goccy/linuxwasm2go/p88.Fn9106
func Fn9106(*base.Module, int64) int64
//go:linkname Fn9115 github.com/goccy/linuxwasm2go/p123.Fn9115
func Fn9115(*base.Module, int64, int32, int32) int32
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn9443 github.com/goccy/linuxwasm2go/p106.Fn9443
func Fn9443(*base.Module, int64, int64) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9577 github.com/goccy/linuxwasm2go/p118.Fn9577
func Fn9577(*base.Module, int64, int64, int64) int32
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9629 github.com/goccy/linuxwasm2go/p130.Fn9629
func Fn9629(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9662 github.com/goccy/linuxwasm2go/p97.Fn9662
func Fn9662(*base.Module, int64, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9984 github.com/goccy/linuxwasm2go/p50.Fn9984
func Fn9984(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10433 github.com/goccy/linuxwasm2go/p117.Fn10433
func Fn10433(*base.Module, int64)
//go:linkname Fn10436 github.com/goccy/linuxwasm2go/p117.Fn10436
func Fn10436(*base.Module, int64, int64)
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10703 github.com/goccy/linuxwasm2go/p101.Fn10703
func Fn10703(*base.Module, int64, int64, int64) int32
//go:linkname Fn10733 github.com/goccy/linuxwasm2go/p137.Fn10733
func Fn10733(*base.Module, int64)
//go:linkname Fn10736 github.com/goccy/linuxwasm2go/p137.Fn10736
func Fn10736(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p73.Fn11448
func Fn11448(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11451 github.com/goccy/linuxwasm2go/p53.Fn11451
func Fn11451(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn11691 github.com/goccy/linuxwasm2go/p133.Fn11691
func Fn11691(*base.Module, int64) int32
//go:linkname Fn11702 github.com/goccy/linuxwasm2go/p124.Fn11702
func Fn11702(*base.Module, int64) int32
//go:linkname Fn11713 github.com/goccy/linuxwasm2go/p118.Fn11713
func Fn11713(*base.Module, int64, int32, int64) int32
//go:linkname Fn11715 github.com/goccy/linuxwasm2go/p100.Fn11715
func Fn11715(*base.Module, int64, int64) int64
//go:linkname Fn11717 github.com/goccy/linuxwasm2go/p126.Fn11717
func Fn11717(*base.Module, int64, int64) int32
//go:linkname Fn11718 github.com/goccy/linuxwasm2go/p131.Fn11718
func Fn11718(*base.Module, int64, int64, int32) int32
//go:linkname Fn11719 github.com/goccy/linuxwasm2go/p78.Fn11719
func Fn11719(*base.Module, int64, int64) int32
//go:linkname Fn11720 github.com/goccy/linuxwasm2go/p102.Fn11720
func Fn11720(*base.Module, int64, int64) int32
//go:linkname Fn11793 github.com/goccy/linuxwasm2go/p62.Fn11793
func Fn11793(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p137.Fn11882
func Fn11882(*base.Module, int64) int64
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
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12080 github.com/goccy/linuxwasm2go/p126.Fn12080
func Fn12080(*base.Module, int64, int32) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12084 github.com/goccy/linuxwasm2go/p77.Fn12084
func Fn12084(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn12087 github.com/goccy/linuxwasm2go/p135.Fn12087
func Fn12087(*base.Module, int64, int32) int64
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12103 github.com/goccy/linuxwasm2go/p127.Fn12103
func Fn12103(*base.Module, int64) int32
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12129 github.com/goccy/linuxwasm2go/p70.Fn12129
func Fn12129(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12182 github.com/goccy/linuxwasm2go/p135.Fn12182
func Fn12182(*base.Module, int64)
//go:linkname Fn12320 github.com/goccy/linuxwasm2go/p93.Fn12320
func Fn12320(*base.Module, int64)
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12978 github.com/goccy/linuxwasm2go/p111.Fn12978
func Fn12978(*base.Module, int64, int64, int32)
//go:linkname Fn12986 github.com/goccy/linuxwasm2go/p101.Fn12986
func Fn12986(*base.Module, int64, int64, int64) int32
//go:linkname Fn13107 github.com/goccy/linuxwasm2go/p128.Fn13107
func Fn13107(*base.Module, int64, int32) int32
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13177 github.com/goccy/linuxwasm2go/p74.Fn13177
func Fn13177(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13333 github.com/goccy/linuxwasm2go/p133.Fn13333
func Fn13333(*base.Module, int64, int64) int32
//go:linkname Fn13396 github.com/goccy/linuxwasm2go/p86.Fn13396
func Fn13396(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn13425 github.com/goccy/linuxwasm2go/p102.Fn13425
func Fn13425(*base.Module, int64, int64) int32
//go:linkname Fn13880 github.com/goccy/linuxwasm2go/p137.Fn13880
func Fn13880(*base.Module, int64) int32
//go:linkname Fn14122 github.com/goccy/linuxwasm2go/p100.Fn14122
func Fn14122(*base.Module, int64, int32)
//go:linkname Fn14219 github.com/goccy/linuxwasm2go/p137.Fn14219
func Fn14219(*base.Module, int64)
//go:linkname Fn14225 github.com/goccy/linuxwasm2go/p72.Fn14225
func Fn14225(*base.Module, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14227 github.com/goccy/linuxwasm2go/p31.Fn14227
func Fn14227(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p40.Fn14246
func Fn14246(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14307 github.com/goccy/linuxwasm2go/p65.Fn14307
func Fn14307(*base.Module, int64, int32, int32)
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p89.Fn14497
func Fn14497(*base.Module, int64, int64, int64) int32
//go:linkname Fn14768 github.com/goccy/linuxwasm2go/p73.Fn14768
func Fn14768(*base.Module, int64, int64)
//go:linkname Fn15194 github.com/goccy/linuxwasm2go/p133.Fn15194
func Fn15194(*base.Module, int64, int64)
//go:linkname Fn15198 github.com/goccy/linuxwasm2go/p82.Fn15198
func Fn15198(*base.Module, int64, int64) int64
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15241 github.com/goccy/linuxwasm2go/p130.Fn15241
func Fn15241(*base.Module, int64, int64)
//go:linkname Fn15279 github.com/goccy/linuxwasm2go/p99.Fn15279
func Fn15279(*base.Module, int64, int32, int32, int64, int64)
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15743 github.com/goccy/linuxwasm2go/p99.Fn15743
func Fn15743(*base.Module, int64, int32) int64
//go:linkname Fn15772 github.com/goccy/linuxwasm2go/p80.Fn15772
func Fn15772(*base.Module, int64, int64)
//go:linkname Fn15789 github.com/goccy/linuxwasm2go/p87.Fn15789
func Fn15789(*base.Module, int64)
//go:linkname Fn15876 github.com/goccy/linuxwasm2go/p102.Fn15876
func Fn15876(*base.Module, int64, int64, int32) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p135.Fn15898
func Fn15898(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15905 github.com/goccy/linuxwasm2go/p122.Fn15905
func Fn15905(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15908 github.com/goccy/linuxwasm2go/p134.Fn15908
func Fn15908(*base.Module, int32, int64) int64
//go:linkname Fn15912 github.com/goccy/linuxwasm2go/p125.Fn15912
func Fn15912(*base.Module, int64, int32, int64, int64, int32) int64
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15939 github.com/goccy/linuxwasm2go/p135.Fn15939
func Fn15939(*base.Module, int64, int32) int32
//go:linkname Fn15953 github.com/goccy/linuxwasm2go/p137.Fn15953
func Fn15953(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15955 github.com/goccy/linuxwasm2go/p126.Fn15955
func Fn15955(*base.Module, int64, int64) int32
//go:linkname Fn15994 github.com/goccy/linuxwasm2go/p133.Fn15994
func Fn15994(*base.Module, int64)
//go:linkname Fn16005 github.com/goccy/linuxwasm2go/p57.Fn16005
func Fn16005(*base.Module, int64) int32
//go:linkname Fn16020 github.com/goccy/linuxwasm2go/p93.Fn16020
func Fn16020(*base.Module, int64, int64) int32
//go:linkname Fn16039 github.com/goccy/linuxwasm2go/p127.Fn16039
func Fn16039(*base.Module, int64)
//go:linkname Fn16051 github.com/goccy/linuxwasm2go/p113.Fn16051
func Fn16051(*base.Module, int64, int32)
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16114 github.com/goccy/linuxwasm2go/p128.Fn16114
func Fn16114(*base.Module, int64, int64) int64
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16154 github.com/goccy/linuxwasm2go/p97.Fn16154
func Fn16154(*base.Module, int64, int64) int32
//go:linkname Fn16155 github.com/goccy/linuxwasm2go/p95.Fn16155
func Fn16155(*base.Module, int64, int64, int64, int32, int32) int64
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
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16316 github.com/goccy/linuxwasm2go/p92.Fn16316
func Fn16316(*base.Module, int64, int64)
//go:linkname Fn16317 github.com/goccy/linuxwasm2go/p26.Fn16317
func Fn16317(*base.Module, int64)
//go:linkname Fn16318 github.com/goccy/linuxwasm2go/p109.Fn16318
func Fn16318(*base.Module, int64, int32)
//go:linkname Fn16353 github.com/goccy/linuxwasm2go/p82.Fn16353
func Fn16353(*base.Module, int64, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16416 github.com/goccy/linuxwasm2go/p132.Fn16416
func Fn16416(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn16420 github.com/goccy/linuxwasm2go/p130.Fn16420
func Fn16420(*base.Module, int64, int32) int64
//go:linkname Fn16421 github.com/goccy/linuxwasm2go/p124.Fn16421
func Fn16421(*base.Module, int64, int32) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16469 github.com/goccy/linuxwasm2go/p130.Fn16469
func Fn16469(*base.Module, int64, int64, int64) int64
//go:linkname Fn16470 github.com/goccy/linuxwasm2go/p129.Fn16470
func Fn16470(*base.Module, int64, int64, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
