//go:build !(linux || darwin) || !arm64 && !amd64

package p114

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn127 github.com/goccy/linuxwasm2go/p87.Fn127
func Fn127(*base.Module, int64, int64) int64
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn173 github.com/goccy/linuxwasm2go/p135.Fn173
func Fn173(*base.Module, int64, int64)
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
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p136.Fn265
func Fn265(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p101.Fn319
func Fn319(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn320 github.com/goccy/linuxwasm2go/p96.Fn320
func Fn320(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p128.Fn398
func Fn398(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p137.Fn423
func Fn423(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn440 github.com/goccy/linuxwasm2go/p107.Fn440
func Fn440(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn464 github.com/goccy/linuxwasm2go/p101.Fn464
func Fn464(*base.Module, int64) int64
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn556 github.com/goccy/linuxwasm2go/p97.Fn556
func Fn556(*base.Module, int32) int64
//go:linkname Fn603 github.com/goccy/linuxwasm2go/p6.Fn603
func Fn603(*base.Module, int64, int64)
//go:linkname Fn627 github.com/goccy/linuxwasm2go/p102.Fn627
func Fn627(*base.Module, int64, int32, int32, int64, int32) int32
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
//go:linkname Fn744 github.com/goccy/linuxwasm2go/p69.Fn744
func Fn744(*base.Module, int64)
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn751 github.com/goccy/linuxwasm2go/p135.Fn751
func Fn751(*base.Module, int64)
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn754 github.com/goccy/linuxwasm2go/p133.Fn754
func Fn754(*base.Module, int64) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p133.Fn1033
func Fn1033(*base.Module, int64)
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1086 github.com/goccy/linuxwasm2go/p131.Fn1086
func Fn1086(*base.Module, int64, int64) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1189 github.com/goccy/linuxwasm2go/p45.Fn1189
func Fn1189(*base.Module, int64, int64, int32)
//go:linkname Fn1191 github.com/goccy/linuxwasm2go/p90.Fn1191
func Fn1191(*base.Module, int64)
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p132.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p133.Fn1402
func Fn1402(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
//go:linkname Fn1405 github.com/goccy/linuxwasm2go/p133.Fn1405
func Fn1405(*base.Module, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1437 github.com/goccy/linuxwasm2go/p135.Fn1437
func Fn1437(*base.Module, int32) int64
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
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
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
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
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
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p71.Fn1646
func Fn1646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1650 github.com/goccy/linuxwasm2go/p136.Fn1650
func Fn1650(*base.Module, int64, int64, int64) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1754 github.com/goccy/linuxwasm2go/p118.Fn1754
func Fn1754(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p73.Fn1763
func Fn1763(*base.Module)
//go:linkname Fn1764 github.com/goccy/linuxwasm2go/p99.Fn1764
func Fn1764(*base.Module)
//go:linkname Fn1765 github.com/goccy/linuxwasm2go/p128.Fn1765
func Fn1765(*base.Module, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1852 github.com/goccy/linuxwasm2go/p102.Fn1852
func Fn1852(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1918 github.com/goccy/linuxwasm2go/p29.Fn1918
func Fn1918(*base.Module, int64, int64) int64
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p136.Fn1926
func Fn1926(*base.Module, int64)
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p137.Fn1930
func Fn1930(*base.Module, int64)
//go:linkname Fn1936 github.com/goccy/linuxwasm2go/p136.Fn1936
func Fn1936(*base.Module, int64, int32)
//go:linkname Fn1937 github.com/goccy/linuxwasm2go/p122.Fn1937
func Fn1937(*base.Module, int64, int32, int32)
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
//go:linkname Fn2036 github.com/goccy/linuxwasm2go/p71.Fn2036
func Fn2036(*base.Module, int64, int32, int64)
//go:linkname Fn2037 github.com/goccy/linuxwasm2go/p97.Fn2037
func Fn2037(*base.Module, int64, int64, int32)
//go:linkname Fn2064 github.com/goccy/linuxwasm2go/p136.Fn2064
func Fn2064(*base.Module, int64)
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2273 github.com/goccy/linuxwasm2go/p135.Fn2273
func Fn2273(*base.Module, int32, int64)
//go:linkname Fn2279 github.com/goccy/linuxwasm2go/p71.Fn2279
func Fn2279(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2343 github.com/goccy/linuxwasm2go/p79.Fn2343
func Fn2343(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p84.Fn2364
func Fn2364(*base.Module, int64)
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p110.Fn2558
func Fn2558(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p127.Fn2628
func Fn2628(*base.Module, int64)
//go:linkname Fn2630 github.com/goccy/linuxwasm2go/p135.Fn2630
func Fn2630(*base.Module, int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p131.Fn2709
func Fn2709(*base.Module, int64, int32)
//go:linkname Fn2712 github.com/goccy/linuxwasm2go/p57.Fn2712
func Fn2712(*base.Module, int64)
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2746 github.com/goccy/linuxwasm2go/p123.Fn2746
func Fn2746(*base.Module, int64)
//go:linkname Fn2784 github.com/goccy/linuxwasm2go/p84.Fn2784
func Fn2784(*base.Module, int64, int32)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2864 github.com/goccy/linuxwasm2go/p90.Fn2864
func Fn2864(*base.Module, int64, int32)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p130.Fn3096
func Fn3096(*base.Module, int64) int32
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3141 github.com/goccy/linuxwasm2go/p42.Fn3141
func Fn3141(*base.Module, int32, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3436 github.com/goccy/linuxwasm2go/p133.Fn3436
func Fn3436(*base.Module, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p58.Fn3486
func Fn3486(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p97.Fn3494
func Fn3494(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p116.Fn3514
func Fn3514(*base.Module, int64) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3530 github.com/goccy/linuxwasm2go/p53.Fn3530
func Fn3530(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn3731 github.com/goccy/linuxwasm2go/p92.Fn3731
func Fn3731(*base.Module, int64, int64, int64) int64
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3850 github.com/goccy/linuxwasm2go/p90.Fn3850
func Fn3850(*base.Module, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3997 github.com/goccy/linuxwasm2go/p49.Fn3997
func Fn3997(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p101.Fn4179
func Fn4179(*base.Module, int64, int32, int64) int32
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4200 github.com/goccy/linuxwasm2go/p108.Fn4200
func Fn4200(*base.Module, int64, int64, int64) int32
//go:linkname Fn4203 github.com/goccy/linuxwasm2go/p137.Fn4203
func Fn4203(*base.Module, int64, int64) int64
//go:linkname Fn4211 github.com/goccy/linuxwasm2go/p125.Fn4211
func Fn4211(*base.Module, int64, int64) int64
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4338 github.com/goccy/linuxwasm2go/p127.Fn4338
func Fn4338(*base.Module, int64) int64
//go:linkname Fn4367 github.com/goccy/linuxwasm2go/p120.Fn4367
func Fn4367(*base.Module, int64, int64) int64
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p98.Fn4370
func Fn4370(*base.Module, int64, int64)
//go:linkname Fn4384 github.com/goccy/linuxwasm2go/p116.Fn4384
func Fn4384(*base.Module, int64, int64)
//go:linkname Fn4400 github.com/goccy/linuxwasm2go/p135.Fn4400
func Fn4400(*base.Module, int64)
//go:linkname Fn4403 github.com/goccy/linuxwasm2go/p134.Fn4403
func Fn4403(*base.Module, int64)
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p134.Fn4415
func Fn4415(*base.Module) int32
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4596 github.com/goccy/linuxwasm2go/p92.Fn4596
func Fn4596(*base.Module, int64, int64, int64) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p56.Fn4597
func Fn4597(*base.Module, int64, int64) int32
//go:linkname Fn4688 github.com/goccy/linuxwasm2go/p48.Fn4688
func Fn4688(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4711 github.com/goccy/linuxwasm2go/p109.Fn4711
func Fn4711(*base.Module, int64, int64, int32)
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4883 github.com/goccy/linuxwasm2go/p103.Fn4883
func Fn4883(*base.Module, int64, int64) int32
//go:linkname Fn4930 github.com/goccy/linuxwasm2go/p116.Fn4930
func Fn4930(*base.Module, int64, int32, int32) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p124.Fn5035
func Fn5035(*base.Module, int64, int32) int32
//go:linkname Fn5041 github.com/goccy/linuxwasm2go/p62.Fn5041
func Fn5041(*base.Module, int64)
//go:linkname Fn5057 github.com/goccy/linuxwasm2go/p103.Fn5057
func Fn5057(*base.Module, int64, int64, int32) int64
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5147 github.com/goccy/linuxwasm2go/p126.Fn5147
func Fn5147(*base.Module, int64, int64)
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p135.Fn5207
func Fn5207(*base.Module, int64)
//go:linkname Fn5269 github.com/goccy/linuxwasm2go/p127.Fn5269
func Fn5269(*base.Module, int64, int64, int64)
//go:linkname Fn5345 github.com/goccy/linuxwasm2go/p118.Fn5345
func Fn5345(*base.Module, int64, int64, int64, int64, int32, int64) int64
//go:linkname Fn5409 github.com/goccy/linuxwasm2go/p95.Fn5409
func Fn5409(*base.Module, int64, int64) int32
//go:linkname Fn5414 github.com/goccy/linuxwasm2go/p69.Fn5414
func Fn5414(*base.Module, int64, int64, int64) int32
//go:linkname Fn5713 github.com/goccy/linuxwasm2go/p124.Fn5713
func Fn5713(*base.Module, int64, int64) int64
//go:linkname Fn5717 github.com/goccy/linuxwasm2go/p136.Fn5717
func Fn5717(*base.Module, int64)
//go:linkname Fn5719 github.com/goccy/linuxwasm2go/p137.Fn5719
func Fn5719(*base.Module, int64)
//go:linkname Fn5831 github.com/goccy/linuxwasm2go/p127.Fn5831
func Fn5831(*base.Module, int64, int64, int32, int32, int32, int64, int64, int64) int64
//go:linkname Fn5847 github.com/goccy/linuxwasm2go/p137.Fn5847
func Fn5847(*base.Module, int64, int64)
//go:linkname Fn5863 github.com/goccy/linuxwasm2go/p134.Fn5863
func Fn5863(*base.Module, int64, int64)
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5876 github.com/goccy/linuxwasm2go/p135.Fn5876
func Fn5876(*base.Module, int64, int64)
//go:linkname Fn5914 github.com/goccy/linuxwasm2go/p130.Fn5914
func Fn5914(*base.Module, int64)
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p128.Fn5924
func Fn5924(*base.Module, int64)
//go:linkname Fn5946 github.com/goccy/linuxwasm2go/p106.Fn5946
func Fn5946(*base.Module, int64, int64, int64)
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p123.Fn5957
func Fn5957(*base.Module, int64, int32, int64) int64
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p132.Fn5958
func Fn5958(*base.Module, int64, int32) int64
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6221 github.com/goccy/linuxwasm2go/p44.Fn6221
func Fn6221(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn6225 github.com/goccy/linuxwasm2go/p103.Fn6225
func Fn6225(*base.Module, int64, int64, int32, int32, int64)
//go:linkname Fn6314 github.com/goccy/linuxwasm2go/p130.Fn6314
func Fn6314(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6339 github.com/goccy/linuxwasm2go/p85.Fn6339
func Fn6339(*base.Module, int64, int32, int64, int32, int64, int64, int64, int64)
//go:linkname Fn6473 github.com/goccy/linuxwasm2go/p49.Fn6473
func Fn6473(*base.Module, int64, int64) int32
//go:linkname Fn6476 github.com/goccy/linuxwasm2go/p103.Fn6476
func Fn6476(*base.Module, int64)
//go:linkname Fn6477 github.com/goccy/linuxwasm2go/p123.Fn6477
func Fn6477(*base.Module, int64, int32, int32) int32
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p124.Fn6507
func Fn6507(*base.Module, int64, int32)
//go:linkname Fn6769 github.com/goccy/linuxwasm2go/p96.Fn6769
func Fn6769(*base.Module, int64, int32) int32
//go:linkname Fn6776 github.com/goccy/linuxwasm2go/p78.Fn6776
func Fn6776(*base.Module, int64, int64, int64) int64
//go:linkname Fn6790 github.com/goccy/linuxwasm2go/p64.Fn6790
func Fn6790(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn7260 github.com/goccy/linuxwasm2go/p65.Fn7260
func Fn7260(*base.Module, int64) int32
//go:linkname Fn7285 github.com/goccy/linuxwasm2go/p109.Fn7285
func Fn7285(*base.Module, int64, int64)
//go:linkname Fn7367 github.com/goccy/linuxwasm2go/p105.Fn7367
func Fn7367(*base.Module, int64, int64) int64
//go:linkname Fn7400 github.com/goccy/linuxwasm2go/p126.Fn7400
func Fn7400(*base.Module, int64, int32) int64
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7599 github.com/goccy/linuxwasm2go/p95.Fn7599
func Fn7599(*base.Module, int64) int32
//go:linkname Fn7600 github.com/goccy/linuxwasm2go/p94.Fn7600
func Fn7600(*base.Module, int64) int32
//go:linkname Fn7665 github.com/goccy/linuxwasm2go/p123.Fn7665
func Fn7665(*base.Module, int64, int64, int32) int32
//go:linkname Fn7815 github.com/goccy/linuxwasm2go/p134.Fn7815
func Fn7815(*base.Module, int64, int64, int64)
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p129.Fn7830
func Fn7830(*base.Module, int64, int64)
//go:linkname Fn7831 github.com/goccy/linuxwasm2go/p137.Fn7831
func Fn7831(*base.Module)
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7860 github.com/goccy/linuxwasm2go/p135.Fn7860
func Fn7860(*base.Module, int64, int64) int32
//go:linkname Fn7861 github.com/goccy/linuxwasm2go/p27.Fn7861
func Fn7861(*base.Module, int64, int64, int64) int32
//go:linkname Fn7863 github.com/goccy/linuxwasm2go/p133.Fn7863
func Fn7863(*base.Module, int64, int64)
//go:linkname Fn7864 github.com/goccy/linuxwasm2go/p130.Fn7864
func Fn7864(*base.Module, int64, int64, int64)
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8003 github.com/goccy/linuxwasm2go/p135.Fn8003
func Fn8003(*base.Module, int64, int64, int32) int32
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p135.Fn8004
func Fn8004(*base.Module, int64, int64, int32) int32
//go:linkname Fn8014 github.com/goccy/linuxwasm2go/p135.Fn8014
func Fn8014(*base.Module, int64, int32) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p134.Fn8022
func Fn8022(*base.Module, int64, int64)
//go:linkname Fn8127 github.com/goccy/linuxwasm2go/p126.Fn8127
func Fn8127(*base.Module, int64, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8244 github.com/goccy/linuxwasm2go/p130.Fn8244
func Fn8244(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8257 github.com/goccy/linuxwasm2go/p94.Fn8257
func Fn8257(*base.Module, int64, int32)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8268 github.com/goccy/linuxwasm2go/p92.Fn8268
func Fn8268(*base.Module, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8712 github.com/goccy/linuxwasm2go/p99.Fn8712
func Fn8712(*base.Module, int32, int64, int64, int64, int64, int32) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8720 github.com/goccy/linuxwasm2go/p122.Fn8720
func Fn8720(*base.Module, int64, int64, int64) int64
//go:linkname Fn8721 github.com/goccy/linuxwasm2go/p76.Fn8721
func Fn8721(*base.Module, int64, int64) int64
//go:linkname Fn8739 github.com/goccy/linuxwasm2go/p135.Fn8739
func Fn8739(*base.Module, int64, int32)
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8751 github.com/goccy/linuxwasm2go/p129.Fn8751
func Fn8751(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8762 github.com/goccy/linuxwasm2go/p133.Fn8762
func Fn8762(*base.Module, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8913 github.com/goccy/linuxwasm2go/p133.Fn8913
func Fn8913(*base.Module, int64, int64) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn8951 github.com/goccy/linuxwasm2go/p67.Fn8951
func Fn8951(*base.Module, int64, int64) int32
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9373 github.com/goccy/linuxwasm2go/p104.Fn9373
func Fn9373(*base.Module) int32
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9413 github.com/goccy/linuxwasm2go/p112.Fn9413
func Fn9413(*base.Module, int64) int64
//go:linkname Fn9415 github.com/goccy/linuxwasm2go/p136.Fn9415
func Fn9415(*base.Module, int64)
//go:linkname Fn9416 github.com/goccy/linuxwasm2go/p125.Fn9416
func Fn9416(*base.Module, int64)
//go:linkname Fn9417 github.com/goccy/linuxwasm2go/p106.Fn9417
func Fn9417(*base.Module, int64, int64) int64
//go:linkname Fn9421 github.com/goccy/linuxwasm2go/p93.Fn9421
func Fn9421(*base.Module, int64, int64) int64
//go:linkname Fn9426 github.com/goccy/linuxwasm2go/p45.Fn9426
func Fn9426(*base.Module, int64) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9470 github.com/goccy/linuxwasm2go/p118.Fn9470
func Fn9470(*base.Module, int64) int64
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p137.Fn9471
func Fn9471(*base.Module, int64, int64)
//go:linkname Fn9472 github.com/goccy/linuxwasm2go/p128.Fn9472
func Fn9472(*base.Module, int64)
//go:linkname Fn9665 github.com/goccy/linuxwasm2go/p123.Fn9665
func Fn9665(*base.Module, int64, int64) int32
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p122.Fn9738
func Fn9738(*base.Module, int64, int64)
//go:linkname Fn9741 github.com/goccy/linuxwasm2go/p129.Fn9741
func Fn9741(*base.Module, int64)
//go:linkname Fn9750 github.com/goccy/linuxwasm2go/p70.Fn9750
func Fn9750(*base.Module, int64, int64, int32, int32, int64, int64, int64) int64
//go:linkname Fn9777 github.com/goccy/linuxwasm2go/p88.Fn9777
func Fn9777(*base.Module, int64, int32, int32)
//go:linkname Fn9789 github.com/goccy/linuxwasm2go/p106.Fn9789
func Fn9789(*base.Module, int64, int32) int32
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p137.Fn10063
func Fn10063(*base.Module, int64)
//go:linkname Fn10068 github.com/goccy/linuxwasm2go/p111.Fn10068
func Fn10068(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10108 github.com/goccy/linuxwasm2go/p127.Fn10108
func Fn10108(*base.Module, int64, int64) int32
//go:linkname Fn10109 github.com/goccy/linuxwasm2go/p128.Fn10109
func Fn10109(*base.Module, int64, int64)
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p93.Fn10439
func Fn10439(*base.Module, int64, int32, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10460 github.com/goccy/linuxwasm2go/p136.Fn10460
func Fn10460(*base.Module, int64) int64
//go:linkname Fn10461 github.com/goccy/linuxwasm2go/p136.Fn10461
func Fn10461(*base.Module, int64, int32) int64
//go:linkname Fn10462 github.com/goccy/linuxwasm2go/p104.Fn10462
func Fn10462(*base.Module, int64) int64
//go:linkname Fn10781 github.com/goccy/linuxwasm2go/p103.Fn10781
func Fn10781(*base.Module, int64)
//go:linkname Fn10784 github.com/goccy/linuxwasm2go/p133.Fn10784
func Fn10784(*base.Module, int64, int32) int32
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p117.Fn10785
func Fn10785(*base.Module, int64, int64, int32) int32
//go:linkname Fn10816 github.com/goccy/linuxwasm2go/p124.Fn10816
func Fn10816(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn11049 github.com/goccy/linuxwasm2go/p108.Fn11049
func Fn11049(*base.Module, int64, int32) int32
//go:linkname Fn11689 github.com/goccy/linuxwasm2go/p68.Fn11689
func Fn11689(*base.Module, int64, int64) int32
//go:linkname Fn11714 github.com/goccy/linuxwasm2go/p50.Fn11714
func Fn11714(*base.Module, int64, int64) int32
//go:linkname Fn11721 github.com/goccy/linuxwasm2go/p77.Fn11721
func Fn11721(*base.Module, int64, int64) int32
//go:linkname Fn11888 github.com/goccy/linuxwasm2go/p73.Fn11888
func Fn11888(*base.Module, int64, int64, int64)
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11968 github.com/goccy/linuxwasm2go/p91.Fn11968
func Fn11968(*base.Module, int64, int64) int32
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
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12060 github.com/goccy/linuxwasm2go/p129.Fn12060
func Fn12060(*base.Module, int64) int32
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12123 github.com/goccy/linuxwasm2go/p123.Fn12123
func Fn12123(*base.Module, int64) int64
//go:linkname Fn12147 github.com/goccy/linuxwasm2go/p137.Fn12147
func Fn12147(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12156 github.com/goccy/linuxwasm2go/p133.Fn12156
func Fn12156(*base.Module, int64)
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12304 github.com/goccy/linuxwasm2go/p125.Fn12304
func Fn12304(*base.Module, int64)
//go:linkname Fn12400 github.com/goccy/linuxwasm2go/p121.Fn12400
func Fn12400(*base.Module, int64)
//go:linkname Fn12416 github.com/goccy/linuxwasm2go/p112.Fn12416
func Fn12416(*base.Module, int64, int32) int64
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn13111 github.com/goccy/linuxwasm2go/p120.Fn13111
func Fn13111(*base.Module, int64, int32, int32, int32)
//go:linkname Fn13124 github.com/goccy/linuxwasm2go/p130.Fn13124
func Fn13124(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13204 github.com/goccy/linuxwasm2go/p132.Fn13204
func Fn13204(*base.Module, int64, int64) int32
//go:linkname Fn13206 github.com/goccy/linuxwasm2go/p130.Fn13206
func Fn13206(*base.Module, int64, int64, int32) int32
//go:linkname Fn13257 github.com/goccy/linuxwasm2go/p53.Fn13257
func Fn13257(*base.Module, int64) int32
//go:linkname Fn13268 github.com/goccy/linuxwasm2go/p104.Fn13268
func Fn13268(*base.Module, int64, int64)
//go:linkname Fn13338 github.com/goccy/linuxwasm2go/p86.Fn13338
func Fn13338(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13430 github.com/goccy/linuxwasm2go/p91.Fn13430
func Fn13430(*base.Module, int64, int64, int64) int32
//go:linkname Fn13705 github.com/goccy/linuxwasm2go/p75.Fn13705
func Fn13705(*base.Module, int64, int64, int32) int32
//go:linkname Fn13880 github.com/goccy/linuxwasm2go/p137.Fn13880
func Fn13880(*base.Module, int64) int32
//go:linkname Fn13991 github.com/goccy/linuxwasm2go/p73.Fn13991
func Fn13991(*base.Module, int64, int64) int64
//go:linkname Fn13994 github.com/goccy/linuxwasm2go/p110.Fn13994
func Fn13994(*base.Module, int64, int64, int32)
//go:linkname Fn14104 github.com/goccy/linuxwasm2go/p100.Fn14104
func Fn14104(*base.Module, int64)
//go:linkname Fn14710 github.com/goccy/linuxwasm2go/p51.Fn14710
func Fn14710(*base.Module, int64, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14867 github.com/goccy/linuxwasm2go/p106.Fn14867
func Fn14867(*base.Module, int64)
//go:linkname Fn14868 github.com/goccy/linuxwasm2go/p132.Fn14868
func Fn14868(*base.Module, int64)
//go:linkname Fn15199 github.com/goccy/linuxwasm2go/p107.Fn15199
func Fn15199(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15772 github.com/goccy/linuxwasm2go/p80.Fn15772
func Fn15772(*base.Module, int64, int64)
//go:linkname Fn15777 github.com/goccy/linuxwasm2go/p108.Fn15777
func Fn15777(*base.Module, int64, int32)
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p101.Fn15778
func Fn15778(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15787 github.com/goccy/linuxwasm2go/p69.Fn15787
func Fn15787(*base.Module, int64, int64, int64, int32)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p125.Fn15909
func Fn15909(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15953 github.com/goccy/linuxwasm2go/p137.Fn15953
func Fn15953(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15994 github.com/goccy/linuxwasm2go/p133.Fn15994
func Fn15994(*base.Module, int64)
//go:linkname Fn16100 github.com/goccy/linuxwasm2go/p137.Fn16100
func Fn16100(*base.Module, int64, int64, int32)
//go:linkname Fn16201 github.com/goccy/linuxwasm2go/p116.Fn16201
func Fn16201(*base.Module, int64)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16282 github.com/goccy/linuxwasm2go/p136.Fn16282
func Fn16282(*base.Module, int64, int64, int64)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16298 github.com/goccy/linuxwasm2go/p136.Fn16298
func Fn16298(*base.Module, int64)
//go:linkname Fn16300 github.com/goccy/linuxwasm2go/p122.Fn16300
func Fn16300(*base.Module, int64, int64, int64) int64
//go:linkname Fn16323 github.com/goccy/linuxwasm2go/p60.Fn16323
func Fn16323(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16342 github.com/goccy/linuxwasm2go/p111.Fn16342
func Fn16342(*base.Module, int64, int64, int64) int32
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16374 github.com/goccy/linuxwasm2go/p132.Fn16374
func Fn16374(*base.Module, int64, int64) int32
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16416 github.com/goccy/linuxwasm2go/p132.Fn16416
func Fn16416(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn16419 github.com/goccy/linuxwasm2go/p20.Fn16419
func Fn16419(*base.Module, int64, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16450 github.com/goccy/linuxwasm2go/p112.Fn16450
func Fn16450(*base.Module, int64)
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16461 github.com/goccy/linuxwasm2go/p129.Fn16461
func Fn16461(*base.Module, int64, int64) int64
//go:linkname Fn16466 github.com/goccy/linuxwasm2go/p136.Fn16466
func Fn16466(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
