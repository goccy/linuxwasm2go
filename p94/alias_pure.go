//go:build !(linux || darwin) || !arm64 && !amd64

package p94

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn216 github.com/goccy/linuxwasm2go/p137.Fn216
func Fn216(*base.Module, int64)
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
//go:linkname Fn260 github.com/goccy/linuxwasm2go/p124.Fn260
func Fn260(*base.Module, int32) int32
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p136.Fn265
func Fn265(*base.Module, int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p134.Fn266
func Fn266(*base.Module, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn458 github.com/goccy/linuxwasm2go/p29.Fn458
func Fn458(*base.Module, int64)
//go:linkname Fn463 github.com/goccy/linuxwasm2go/p137.Fn463
func Fn463(*base.Module, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn556 github.com/goccy/linuxwasm2go/p97.Fn556
func Fn556(*base.Module, int32) int64
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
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
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn754 github.com/goccy/linuxwasm2go/p133.Fn754
func Fn754(*base.Module, int64) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn843 github.com/goccy/linuxwasm2go/p21.Fn843
func Fn843(*base.Module, int64) int64
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p136.Fn917
func Fn917(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn925 github.com/goccy/linuxwasm2go/p127.Fn925
func Fn925(*base.Module, int64)
//go:linkname Fn961 github.com/goccy/linuxwasm2go/p129.Fn961
func Fn961(*base.Module, int64, int64) int32
//go:linkname Fn962 github.com/goccy/linuxwasm2go/p133.Fn962
func Fn962(*base.Module, int64, int64) int32
//go:linkname Fn963 github.com/goccy/linuxwasm2go/p134.Fn963
func Fn963(*base.Module, int64, int64, int64) int32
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
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn990 github.com/goccy/linuxwasm2go/p126.Fn990
func Fn990(*base.Module)
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1086 github.com/goccy/linuxwasm2go/p131.Fn1086
func Fn1086(*base.Module, int64, int64) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1189 github.com/goccy/linuxwasm2go/p45.Fn1189
func Fn1189(*base.Module, int64, int64, int32)
//go:linkname Fn1190 github.com/goccy/linuxwasm2go/p108.Fn1190
func Fn1190(*base.Module, int64, int64)
//go:linkname Fn1191 github.com/goccy/linuxwasm2go/p90.Fn1191
func Fn1191(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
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
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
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
//go:linkname Fn1525 github.com/goccy/linuxwasm2go/p127.Fn1525
func Fn1525(*base.Module, int64) int32
//go:linkname Fn1526 github.com/goccy/linuxwasm2go/p118.Fn1526
func Fn1526(*base.Module, int64, int32, int32)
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
//go:linkname Fn1539 github.com/goccy/linuxwasm2go/p137.Fn1539
func Fn1539(*base.Module, int64) int64
//go:linkname Fn1542 github.com/goccy/linuxwasm2go/p137.Fn1542
func Fn1542(*base.Module, int64, int64)
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p97.Fn1598
func Fn1598(*base.Module, int64)
//go:linkname Fn1615 github.com/goccy/linuxwasm2go/p131.Fn1615
func Fn1615(*base.Module, int32, int64)
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1670 github.com/goccy/linuxwasm2go/p119.Fn1670
func Fn1670(*base.Module, int32, int64) int32
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p78.Fn1675
func Fn1675(*base.Module, int32, int64)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p49.Fn1678
func Fn1678(*base.Module, int32, int64, int64) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1731 github.com/goccy/linuxwasm2go/p137.Fn1731
func Fn1731(*base.Module, int64) int32
//go:linkname Fn1737 github.com/goccy/linuxwasm2go/p75.Fn1737
func Fn1737(*base.Module, int64)
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p102.Fn1742
func Fn1742(*base.Module, int64)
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
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p116.Fn2479
func Fn2479(*base.Module, int64)
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2630 github.com/goccy/linuxwasm2go/p135.Fn2630
func Fn2630(*base.Module, int64)
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p116.Fn2689
func Fn2689(*base.Module, int64)
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2815 github.com/goccy/linuxwasm2go/p137.Fn2815
func Fn2815(*base.Module, int64)
//go:linkname Fn2817 github.com/goccy/linuxwasm2go/p110.Fn2817
func Fn2817(*base.Module, int64, int64, int64)
//go:linkname Fn2823 github.com/goccy/linuxwasm2go/p99.Fn2823
func Fn2823(*base.Module, int64, int64, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2840 github.com/goccy/linuxwasm2go/p98.Fn2840
func Fn2840(*base.Module, int32)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2846 github.com/goccy/linuxwasm2go/p116.Fn2846
func Fn2846(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p98.Fn2853
func Fn2853(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2855 github.com/goccy/linuxwasm2go/p138.Fn2855
func Fn2855(*base.Module, int64, int64, int64) int64
//go:linkname Fn2884 github.com/goccy/linuxwasm2go/p78.Fn2884
func Fn2884(*base.Module, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3011 github.com/goccy/linuxwasm2go/p128.Fn3011
func Fn3011(*base.Module, int64, int32, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3083 github.com/goccy/linuxwasm2go/p65.Fn3083
func Fn3083(*base.Module, int64, int32, int32)
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p56.Fn3098
func Fn3098(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3151 github.com/goccy/linuxwasm2go/p137.Fn3151
func Fn3151(*base.Module, int64, int64) int32
//go:linkname Fn3152 github.com/goccy/linuxwasm2go/p120.Fn3152
func Fn3152(*base.Module, int64, int64, int64) int32
//go:linkname Fn3201 github.com/goccy/linuxwasm2go/p70.Fn3201
func Fn3201(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3323 github.com/goccy/linuxwasm2go/p85.Fn3323
func Fn3323(*base.Module, int64, int64, int32)
//go:linkname Fn3324 github.com/goccy/linuxwasm2go/p120.Fn3324
func Fn3324(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3326 github.com/goccy/linuxwasm2go/p117.Fn3326
func Fn3326(*base.Module, int64) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3470 github.com/goccy/linuxwasm2go/p128.Fn3470
func Fn3470(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn3546 github.com/goccy/linuxwasm2go/p131.Fn3546
func Fn3546(*base.Module, int64, int64, int64)
//go:linkname Fn3547 github.com/goccy/linuxwasm2go/p137.Fn3547
func Fn3547(*base.Module, int64)
//go:linkname Fn3696 github.com/goccy/linuxwasm2go/p69.Fn3696
func Fn3696(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3697 github.com/goccy/linuxwasm2go/p97.Fn3697
func Fn3697(*base.Module, int64, int64)
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3727 github.com/goccy/linuxwasm2go/p118.Fn3727
func Fn3727(*base.Module, int64) int64
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p113.Fn3753
func Fn3753(*base.Module, int64, int32)
//go:linkname Fn3756 github.com/goccy/linuxwasm2go/p101.Fn3756
func Fn3756(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3840 github.com/goccy/linuxwasm2go/p79.Fn3840
func Fn3840(*base.Module, int64, int64)
//go:linkname Fn3919 github.com/goccy/linuxwasm2go/p138.Fn3919
func Fn3919(*base.Module, int64, int64, int32) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4011 github.com/goccy/linuxwasm2go/p134.Fn4011
func Fn4011(*base.Module, int64) int32
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4242 github.com/goccy/linuxwasm2go/p90.Fn4242
func Fn4242(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4266 github.com/goccy/linuxwasm2go/p100.Fn4266
func Fn4266(*base.Module, int64)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4333 github.com/goccy/linuxwasm2go/p121.Fn4333
func Fn4333(*base.Module, int64, int64) int32
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4413 github.com/goccy/linuxwasm2go/p75.Fn4413
func Fn4413(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4525 github.com/goccy/linuxwasm2go/p115.Fn4525
func Fn4525(*base.Module, int64) int32
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4534 github.com/goccy/linuxwasm2go/p136.Fn4534
func Fn4534(*base.Module)
//go:linkname Fn4627 github.com/goccy/linuxwasm2go/p133.Fn4627
func Fn4627(*base.Module, int64, int64, int64)
//go:linkname Fn4758 github.com/goccy/linuxwasm2go/p129.Fn4758
func Fn4758(*base.Module, int64) int32
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5018 github.com/goccy/linuxwasm2go/p137.Fn5018
func Fn5018(*base.Module)
//go:linkname Fn5023 github.com/goccy/linuxwasm2go/p106.Fn5023
func Fn5023(*base.Module, int64, int64, int64)
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p91.Fn5712
func Fn5712(*base.Module, int64)
//go:linkname Fn5722 github.com/goccy/linuxwasm2go/p114.Fn5722
func Fn5722(*base.Module, int64, int64) int32
//go:linkname Fn5723 github.com/goccy/linuxwasm2go/p110.Fn5723
func Fn5723(*base.Module, int64, int64, int64) int64
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5805 github.com/goccy/linuxwasm2go/p135.Fn5805
func Fn5805(*base.Module, int64)
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn6006 github.com/goccy/linuxwasm2go/p81.Fn6006
func Fn6006(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn6098 github.com/goccy/linuxwasm2go/p90.Fn6098
func Fn6098(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6108 github.com/goccy/linuxwasm2go/p47.Fn6108
func Fn6108(*base.Module, int64) int32
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p126.Fn6332
func Fn6332(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6356 github.com/goccy/linuxwasm2go/p79.Fn6356
func Fn6356(*base.Module, int64)
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p73.Fn6452
func Fn6452(*base.Module, int64, int64) int32
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p85.Fn6453
func Fn6453(*base.Module, int64, int64) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p89.Fn6519
func Fn6519(*base.Module, int64, int32) int32
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p41.Fn6887
func Fn6887(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6929 github.com/goccy/linuxwasm2go/p119.Fn6929
func Fn6929(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6979 github.com/goccy/linuxwasm2go/p64.Fn6979
func Fn6979(*base.Module, int64, int64, int32) int32
//go:linkname Fn6983 github.com/goccy/linuxwasm2go/p103.Fn6983
func Fn6983(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p109.Fn7576
func Fn7576(*base.Module, int64, int64, int32) int64
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p54.Fn7611
func Fn7611(*base.Module, int64, int64, int32) int32
//go:linkname Fn7621 github.com/goccy/linuxwasm2go/p42.Fn7621
func Fn7621(*base.Module, int64, int64, int32) int32
//go:linkname Fn7622 github.com/goccy/linuxwasm2go/p57.Fn7622
func Fn7622(*base.Module, int64, int32) int32
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8003 github.com/goccy/linuxwasm2go/p135.Fn8003
func Fn8003(*base.Module, int64, int64, int32) int32
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8216 github.com/goccy/linuxwasm2go/p131.Fn8216
func Fn8216(*base.Module, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8401 github.com/goccy/linuxwasm2go/p58.Fn8401
func Fn8401(*base.Module, int64) int32
//go:linkname Fn8546 github.com/goccy/linuxwasm2go/p137.Fn8546
func Fn8546(*base.Module, int64)
//go:linkname Fn8574 github.com/goccy/linuxwasm2go/p30.Fn8574
func Fn8574(*base.Module, int64, int32) int32
//go:linkname Fn8680 github.com/goccy/linuxwasm2go/p99.Fn8680
func Fn8680(*base.Module, int64, int32, int32) int32
//go:linkname Fn8708 github.com/goccy/linuxwasm2go/p54.Fn8708
func Fn8708(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8739 github.com/goccy/linuxwasm2go/p135.Fn8739
func Fn8739(*base.Module, int64, int32)
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8763 github.com/goccy/linuxwasm2go/p126.Fn8763
func Fn8763(*base.Module, int64, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8775 github.com/goccy/linuxwasm2go/p84.Fn8775
func Fn8775(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8790 github.com/goccy/linuxwasm2go/p13.Fn8790
func Fn8790(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8850 github.com/goccy/linuxwasm2go/p24.Fn8850
func Fn8850(*base.Module, int64, int32) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8920 github.com/goccy/linuxwasm2go/p122.Fn8920
func Fn8920(*base.Module, int64, int32) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p136.Fn9176
func Fn9176(*base.Module, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p135.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn9579 github.com/goccy/linuxwasm2go/p89.Fn9579
func Fn9579(*base.Module, int64) int64
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10031 github.com/goccy/linuxwasm2go/p122.Fn10031
func Fn10031(*base.Module, int64)
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10073 github.com/goccy/linuxwasm2go/p102.Fn10073
func Fn10073(*base.Module)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10164 github.com/goccy/linuxwasm2go/p130.Fn10164
func Fn10164(*base.Module)
//go:linkname Fn10217 github.com/goccy/linuxwasm2go/p119.Fn10217
func Fn10217(*base.Module, int64, int64, int64) int32
//go:linkname Fn10250 github.com/goccy/linuxwasm2go/p136.Fn10250
func Fn10250(*base.Module, int64) int64
//go:linkname Fn10251 github.com/goccy/linuxwasm2go/p133.Fn10251
func Fn10251(*base.Module, int64) int64
//go:linkname Fn10404 github.com/goccy/linuxwasm2go/p95.Fn10404
func Fn10404(*base.Module, int64) int64
//go:linkname Fn10416 github.com/goccy/linuxwasm2go/p112.Fn10416
func Fn10416(*base.Module, int64, int64) int32
//go:linkname Fn10614 github.com/goccy/linuxwasm2go/p115.Fn10614
func Fn10614(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn10615 github.com/goccy/linuxwasm2go/p100.Fn10615
func Fn10615(*base.Module, int64, int32, int32) int32
//go:linkname Fn10620 github.com/goccy/linuxwasm2go/p119.Fn10620
func Fn10620(*base.Module, int64)
//go:linkname Fn10701 github.com/goccy/linuxwasm2go/p83.Fn10701
func Fn10701(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn11160 github.com/goccy/linuxwasm2go/p68.Fn11160
func Fn11160(*base.Module, int64) int32
//go:linkname Fn11164 github.com/goccy/linuxwasm2go/p107.Fn11164
func Fn11164(*base.Module, int64)
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12180 github.com/goccy/linuxwasm2go/p104.Fn12180
func Fn12180(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12187 github.com/goccy/linuxwasm2go/p103.Fn12187
func Fn12187(*base.Module, int64, int64) int32
//go:linkname Fn12223 github.com/goccy/linuxwasm2go/p137.Fn12223
func Fn12223(*base.Module)
//go:linkname Fn12244 github.com/goccy/linuxwasm2go/p130.Fn12244
func Fn12244(*base.Module, int64, int64) int32
//go:linkname Fn12253 github.com/goccy/linuxwasm2go/p47.Fn12253
func Fn12253(*base.Module, int64) int32
//go:linkname Fn12255 github.com/goccy/linuxwasm2go/p108.Fn12255
func Fn12255(*base.Module, int64, int64) int32
//go:linkname Fn12256 github.com/goccy/linuxwasm2go/p124.Fn12256
func Fn12256(*base.Module, int64, int64)
//go:linkname Fn12317 github.com/goccy/linuxwasm2go/p114.Fn12317
func Fn12317(*base.Module, int64)
//go:linkname Fn12320 github.com/goccy/linuxwasm2go/p93.Fn12320
func Fn12320(*base.Module, int64)
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12460 github.com/goccy/linuxwasm2go/p121.Fn12460
func Fn12460(*base.Module, int64) int64
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12790 github.com/goccy/linuxwasm2go/p123.Fn12790
func Fn12790(*base.Module, int64)
//go:linkname Fn12791 github.com/goccy/linuxwasm2go/p135.Fn12791
func Fn12791(*base.Module, int64)
//go:linkname Fn12793 github.com/goccy/linuxwasm2go/p138.Fn12793
func Fn12793(*base.Module, int64) int32
//go:linkname Fn12981 github.com/goccy/linuxwasm2go/p107.Fn12981
func Fn12981(*base.Module, int64)
//go:linkname Fn13057 github.com/goccy/linuxwasm2go/p136.Fn13057
func Fn13057(*base.Module, int64)
//go:linkname Fn13058 github.com/goccy/linuxwasm2go/p136.Fn13058
func Fn13058(*base.Module, int64)
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13388 github.com/goccy/linuxwasm2go/p42.Fn13388
func Fn13388(*base.Module, int64, int64, int32) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14025 github.com/goccy/linuxwasm2go/p136.Fn14025
func Fn14025(*base.Module, int64, int64, int64) int32
//go:linkname Fn14489 github.com/goccy/linuxwasm2go/p121.Fn14489
func Fn14489(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14490 github.com/goccy/linuxwasm2go/p105.Fn14490
func Fn14490(*base.Module, int64, int32, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p69.Fn14571
func Fn14571(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn15018 github.com/goccy/linuxwasm2go/p115.Fn15018
func Fn15018(*base.Module, int64, int32)
//go:linkname Fn15021 github.com/goccy/linuxwasm2go/p125.Fn15021
func Fn15021(*base.Module, int64)
//go:linkname Fn15029 github.com/goccy/linuxwasm2go/p130.Fn15029
func Fn15029(*base.Module, int64)
//go:linkname Fn15057 github.com/goccy/linuxwasm2go/p138.Fn15057
func Fn15057(*base.Module, int32, int64)
//go:linkname Fn15785 github.com/goccy/linuxwasm2go/p45.Fn15785
func Fn15785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15900 github.com/goccy/linuxwasm2go/p101.Fn15900
func Fn15900(*base.Module, int64) int32
//go:linkname Fn15901 github.com/goccy/linuxwasm2go/p73.Fn15901
func Fn15901(*base.Module, int64, int64) int32
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15938 github.com/goccy/linuxwasm2go/p119.Fn15938
func Fn15938(*base.Module, int64, int32, int32) int32
//go:linkname Fn15939 github.com/goccy/linuxwasm2go/p135.Fn15939
func Fn15939(*base.Module, int64, int32) int32
//go:linkname Fn15971 github.com/goccy/linuxwasm2go/p117.Fn15971
func Fn15971(*base.Module, int64, int32) int32
//go:linkname Fn15978 github.com/goccy/linuxwasm2go/p126.Fn15978
func Fn15978(*base.Module, int64, int32, int64) int32
//go:linkname Fn16110 github.com/goccy/linuxwasm2go/p95.Fn16110
func Fn16110(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16144 github.com/goccy/linuxwasm2go/p125.Fn16144
func Fn16144(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16384 github.com/goccy/linuxwasm2go/p90.Fn16384
func Fn16384(*base.Module, int64, int64, int64) int64
//go:linkname Fn16390 github.com/goccy/linuxwasm2go/p101.Fn16390
func Fn16390(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16434 github.com/goccy/linuxwasm2go/p135.Fn16434
func Fn16434(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16569 github.com/goccy/linuxwasm2go/p93.Fn16569
func Fn16569(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
