//go:build !(linux || darwin) || !arm64 && !amd64

package p72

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
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn394 github.com/goccy/linuxwasm2go/p136.Fn394
func Fn394(*base.Module, int64) int64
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
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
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
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p127.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn926 github.com/goccy/linuxwasm2go/p136.Fn926
func Fn926(*base.Module, int64)
//go:linkname Fn952 github.com/goccy/linuxwasm2go/p108.Fn952
func Fn952(*base.Module, int64, int32) int64
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn1020 github.com/goccy/linuxwasm2go/p115.Fn1020
func Fn1020(*base.Module, int64, int32) int32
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
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p131.Fn1389
func Fn1389(*base.Module, int64, int64, int32)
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
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p135.Fn1493
func Fn1493(*base.Module, int64)
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1510 github.com/goccy/linuxwasm2go/p129.Fn1510
func Fn1510(*base.Module, int64) int32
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
//go:linkname Fn1520 github.com/goccy/linuxwasm2go/p132.Fn1520
func Fn1520(*base.Module, int64)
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
//go:linkname Fn1551 github.com/goccy/linuxwasm2go/p86.Fn1551
func Fn1551(*base.Module, int64, int64, int64) int32
//go:linkname Fn1554 github.com/goccy/linuxwasm2go/p75.Fn1554
func Fn1554(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p85.Fn1556
func Fn1556(*base.Module, int64, int64)
//go:linkname Fn1557 github.com/goccy/linuxwasm2go/p100.Fn1557
func Fn1557(*base.Module, int64, int64, int64) int32
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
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
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1918 github.com/goccy/linuxwasm2go/p29.Fn1918
func Fn1918(*base.Module, int64, int64) int64
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p99.Fn1927
func Fn1927(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1937 github.com/goccy/linuxwasm2go/p122.Fn1937
func Fn1937(*base.Module, int64, int32, int32)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2209 github.com/goccy/linuxwasm2go/p62.Fn2209
func Fn2209(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p107.Fn2221
func Fn2221(*base.Module, int64, int64) int32
//go:linkname Fn2223 github.com/goccy/linuxwasm2go/p105.Fn2223
func Fn2223(*base.Module, int64, int64, int64) int64
//go:linkname Fn2225 github.com/goccy/linuxwasm2go/p79.Fn2225
func Fn2225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn2256 github.com/goccy/linuxwasm2go/p121.Fn2256
func Fn2256(*base.Module, int64)
//go:linkname Fn2258 github.com/goccy/linuxwasm2go/p61.Fn2258
func Fn2258(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn2260 github.com/goccy/linuxwasm2go/p88.Fn2260
func Fn2260(*base.Module, int64, int64, int64) int32
//go:linkname Fn2276 github.com/goccy/linuxwasm2go/p117.Fn2276
func Fn2276(*base.Module, int32, int64) int32
//go:linkname Fn2344 github.com/goccy/linuxwasm2go/p130.Fn2344
func Fn2344(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p110.Fn2558
func Fn2558(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p116.Fn2689
func Fn2689(*base.Module, int64)
//go:linkname Fn2694 github.com/goccy/linuxwasm2go/p124.Fn2694
func Fn2694(*base.Module, int64, int64, int64) int32
//go:linkname Fn2700 github.com/goccy/linuxwasm2go/p112.Fn2700
func Fn2700(*base.Module, int64, int64, int64) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2713 github.com/goccy/linuxwasm2go/p138.Fn2713
func Fn2713(*base.Module, int64)
//go:linkname Fn2714 github.com/goccy/linuxwasm2go/p87.Fn2714
func Fn2714(*base.Module, int64, int64) int64
//go:linkname Fn2717 github.com/goccy/linuxwasm2go/p95.Fn2717
func Fn2717(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn2770 github.com/goccy/linuxwasm2go/p73.Fn2770
func Fn2770(*base.Module, int64)
//go:linkname Fn2771 github.com/goccy/linuxwasm2go/p67.Fn2771
func Fn2771(*base.Module, int64, int64)
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2846 github.com/goccy/linuxwasm2go/p116.Fn2846
func Fn2846(*base.Module, int64)
//go:linkname Fn2847 github.com/goccy/linuxwasm2go/p94.Fn2847
func Fn2847(*base.Module, int64, int64, int64) int32
//go:linkname Fn2904 github.com/goccy/linuxwasm2go/p59.Fn2904
func Fn2904(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2979 github.com/goccy/linuxwasm2go/p130.Fn2979
func Fn2979(*base.Module, int64, int64) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p103.Fn3178
func Fn3178(*base.Module, int64, int64) int32
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p62.Fn3481
func Fn3481(*base.Module, int64, int32, int32, int32) int64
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
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p137.Fn3517
func Fn3517(*base.Module, int64, int64)
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3651 github.com/goccy/linuxwasm2go/p119.Fn3651
func Fn3651(*base.Module, int64, int32)
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p114.Fn3733
func Fn3733(*base.Module, int64, int64, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3786 github.com/goccy/linuxwasm2go/p136.Fn3786
func Fn3786(*base.Module, int64, int32, int32) int32
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p55.Fn4014
func Fn4014(*base.Module, int64, int64, int64) int64
//go:linkname Fn4036 github.com/goccy/linuxwasm2go/p131.Fn4036
func Fn4036(*base.Module, int64, int64) int32
//go:linkname Fn4044 github.com/goccy/linuxwasm2go/p76.Fn4044
func Fn4044(*base.Module, int64, int64, int32) int32
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4094 github.com/goccy/linuxwasm2go/p132.Fn4094
func Fn4094(*base.Module, int64, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p101.Fn4179
func Fn4179(*base.Module, int64, int32, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4405 github.com/goccy/linuxwasm2go/p137.Fn4405
func Fn4405(*base.Module, int64, int64) int64
//go:linkname Fn4408 github.com/goccy/linuxwasm2go/p126.Fn4408
func Fn4408(*base.Module, int64, int32)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4500 github.com/goccy/linuxwasm2go/p131.Fn4500
func Fn4500(*base.Module, int32) int64
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4769 github.com/goccy/linuxwasm2go/p99.Fn4769
func Fn4769(*base.Module, int64, int64, int64) int32
//go:linkname Fn4775 github.com/goccy/linuxwasm2go/p99.Fn4775
func Fn4775(*base.Module, int64, int64) int32
//go:linkname Fn4866 github.com/goccy/linuxwasm2go/p138.Fn4866
func Fn4866(*base.Module, int64) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5488 github.com/goccy/linuxwasm2go/p118.Fn5488
func Fn5488(*base.Module, int64, int64)
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p131.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5711 github.com/goccy/linuxwasm2go/p136.Fn5711
func Fn5711(*base.Module, int64)
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p91.Fn5712
func Fn5712(*base.Module, int64)
//go:linkname Fn5713 github.com/goccy/linuxwasm2go/p124.Fn5713
func Fn5713(*base.Module, int64, int64) int64
//go:linkname Fn5714 github.com/goccy/linuxwasm2go/p102.Fn5714
func Fn5714(*base.Module, int64, int64, int64) int32
//go:linkname Fn5715 github.com/goccy/linuxwasm2go/p91.Fn5715
func Fn5715(*base.Module, int64)
//go:linkname Fn5785 github.com/goccy/linuxwasm2go/p75.Fn5785
func Fn5785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5891 github.com/goccy/linuxwasm2go/p66.Fn5891
func Fn5891(*base.Module, int64)
//go:linkname Fn5899 github.com/goccy/linuxwasm2go/p85.Fn5899
func Fn5899(*base.Module, int64, int64, int64) int64
//go:linkname Fn5900 github.com/goccy/linuxwasm2go/p66.Fn5900
func Fn5900(*base.Module, int64, int64, int64) int64
//go:linkname Fn5917 github.com/goccy/linuxwasm2go/p122.Fn5917
func Fn5917(*base.Module, int64, int64) int64
//go:linkname Fn5918 github.com/goccy/linuxwasm2go/p114.Fn5918
func Fn5918(*base.Module, int64, int64) int32
//go:linkname Fn5922 github.com/goccy/linuxwasm2go/p89.Fn5922
func Fn5922(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5923 github.com/goccy/linuxwasm2go/p102.Fn5923
func Fn5923(*base.Module, int64)
//go:linkname Fn5929 github.com/goccy/linuxwasm2go/p120.Fn5929
func Fn5929(*base.Module, int64) int64
//go:linkname Fn5934 github.com/goccy/linuxwasm2go/p122.Fn5934
func Fn5934(*base.Module, int64)
//go:linkname Fn5937 github.com/goccy/linuxwasm2go/p127.Fn5937
func Fn5937(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn5940 github.com/goccy/linuxwasm2go/p109.Fn5940
func Fn5940(*base.Module, int64, int64, int32) int64
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6200 github.com/goccy/linuxwasm2go/p81.Fn6200
func Fn6200(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn6210 github.com/goccy/linuxwasm2go/p54.Fn6210
func Fn6210(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6211 github.com/goccy/linuxwasm2go/p74.Fn6211
func Fn6211(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6473 github.com/goccy/linuxwasm2go/p49.Fn6473
func Fn6473(*base.Module, int64, int64) int32
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6476 github.com/goccy/linuxwasm2go/p103.Fn6476
func Fn6476(*base.Module, int64)
//go:linkname Fn6477 github.com/goccy/linuxwasm2go/p123.Fn6477
func Fn6477(*base.Module, int64, int32, int32) int32
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p124.Fn6507
func Fn6507(*base.Module, int64, int32)
//go:linkname Fn7159 github.com/goccy/linuxwasm2go/p126.Fn7159
func Fn7159(*base.Module, int64)
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p129.Fn7830
func Fn7830(*base.Module, int64, int64)
//go:linkname Fn7831 github.com/goccy/linuxwasm2go/p137.Fn7831
func Fn7831(*base.Module)
//go:linkname Fn7836 github.com/goccy/linuxwasm2go/p124.Fn7836
func Fn7836(*base.Module, int64, int64) int32
//go:linkname Fn7837 github.com/goccy/linuxwasm2go/p113.Fn7837
func Fn7837(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7839 github.com/goccy/linuxwasm2go/p113.Fn7839
func Fn7839(*base.Module, int64, int32, int32, int64, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7841 github.com/goccy/linuxwasm2go/p135.Fn7841
func Fn7841(*base.Module, int64) int64
//go:linkname Fn7842 github.com/goccy/linuxwasm2go/p124.Fn7842
func Fn7842(*base.Module, int64)
//go:linkname Fn7853 github.com/goccy/linuxwasm2go/p135.Fn7853
func Fn7853(*base.Module, int64, int32, int32, int64, int32, int64, int64) int64
//go:linkname Fn7859 github.com/goccy/linuxwasm2go/p120.Fn7859
func Fn7859(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7865 github.com/goccy/linuxwasm2go/p103.Fn7865
func Fn7865(*base.Module, int64, int64) int32
//go:linkname Fn7875 github.com/goccy/linuxwasm2go/p112.Fn7875
func Fn7875(*base.Module, int32, int64, int64) int64
//go:linkname Fn7879 github.com/goccy/linuxwasm2go/p85.Fn7879
func Fn7879(*base.Module, int32, int32, int32, int32) int64
//go:linkname Fn7882 github.com/goccy/linuxwasm2go/p108.Fn7882
func Fn7882(*base.Module, int32, int64, int64) int64
//go:linkname Fn7883 github.com/goccy/linuxwasm2go/p94.Fn7883
func Fn7883(*base.Module, int32, int32, int32) int64
//go:linkname Fn7885 github.com/goccy/linuxwasm2go/p137.Fn7885
func Fn7885(*base.Module)
//go:linkname Fn7889 github.com/goccy/linuxwasm2go/p120.Fn7889
func Fn7889(*base.Module, int32, int64, int64) int64
//go:linkname Fn7890 github.com/goccy/linuxwasm2go/p87.Fn7890
func Fn7890(*base.Module) int64
//go:linkname Fn7891 github.com/goccy/linuxwasm2go/p101.Fn7891
func Fn7891(*base.Module, int32, int64, int64) int64
//go:linkname Fn7893 github.com/goccy/linuxwasm2go/p108.Fn7893
func Fn7893(*base.Module, int64, int64, int32) int32
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7902 github.com/goccy/linuxwasm2go/p90.Fn7902
func Fn7902(*base.Module, int64) int64
//go:linkname Fn7914 github.com/goccy/linuxwasm2go/p132.Fn7914
func Fn7914(*base.Module, int64) int64
//go:linkname Fn7915 github.com/goccy/linuxwasm2go/p136.Fn7915
func Fn7915(*base.Module, int64)
//go:linkname Fn7917 github.com/goccy/linuxwasm2go/p120.Fn7917
func Fn7917(*base.Module, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7969 github.com/goccy/linuxwasm2go/p135.Fn7969
func Fn7969(*base.Module, int64) int32
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p137.Fn8319
func Fn8319(*base.Module, int32, int64, int64)
//go:linkname Fn8439 github.com/goccy/linuxwasm2go/p54.Fn8439
func Fn8439(*base.Module, int64, int32, int32) int32
//go:linkname Fn8440 github.com/goccy/linuxwasm2go/p77.Fn8440
func Fn8440(*base.Module, int64, int32)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8657 github.com/goccy/linuxwasm2go/p135.Fn8657
func Fn8657(*base.Module, int64) int32
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p137.Fn8665
func Fn8665(*base.Module, int32, int64, int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8696 github.com/goccy/linuxwasm2go/p61.Fn8696
func Fn8696(*base.Module, int64, int64) int64
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p128.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p129.Fn8700
func Fn8700(*base.Module, int64, int64)
//go:linkname Fn8701 github.com/goccy/linuxwasm2go/p126.Fn8701
func Fn8701(*base.Module, int64, int64)
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8712 github.com/goccy/linuxwasm2go/p99.Fn8712
func Fn8712(*base.Module, int32, int64, int64, int64, int64, int32) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8739 github.com/goccy/linuxwasm2go/p135.Fn8739
func Fn8739(*base.Module, int64, int32)
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8768 github.com/goccy/linuxwasm2go/p122.Fn8768
func Fn8768(*base.Module, int64, int64) int32
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8830 github.com/goccy/linuxwasm2go/p127.Fn8830
func Fn8830(*base.Module, int64, int64) int64
//go:linkname Fn8835 github.com/goccy/linuxwasm2go/p66.Fn8835
func Fn8835(*base.Module, int64, int64) int64
//go:linkname Fn8837 github.com/goccy/linuxwasm2go/p133.Fn8837
func Fn8837(*base.Module, int64) int64
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p85.Fn8838
func Fn8838(*base.Module, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p121.Fn8918
func Fn8918(*base.Module, int64, int32) int32
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p51.Fn8919
func Fn8919(*base.Module, int64, int32, int32) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p116.Fn8927
func Fn8927(*base.Module, int64, int64) int64
//go:linkname Fn8937 github.com/goccy/linuxwasm2go/p132.Fn8937
func Fn8937(*base.Module, int64, int32, int32)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9555 github.com/goccy/linuxwasm2go/p54.Fn9555
func Fn9555(*base.Module, int64, int64, int64) int64
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9680 github.com/goccy/linuxwasm2go/p128.Fn9680
func Fn9680(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn9681 github.com/goccy/linuxwasm2go/p115.Fn9681
func Fn9681(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9741 github.com/goccy/linuxwasm2go/p129.Fn9741
func Fn9741(*base.Module, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10034 github.com/goccy/linuxwasm2go/p122.Fn10034
func Fn10034(*base.Module, int64) int32
//go:linkname Fn10041 github.com/goccy/linuxwasm2go/p138.Fn10041
func Fn10041(*base.Module, int64, int64)
//go:linkname Fn10054 github.com/goccy/linuxwasm2go/p129.Fn10054
func Fn10054(*base.Module, int64, int64) int32
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p137.Fn10063
func Fn10063(*base.Module, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10631 github.com/goccy/linuxwasm2go/p110.Fn10631
func Fn10631(*base.Module, int64, int64, int32) int64
//go:linkname Fn10633 github.com/goccy/linuxwasm2go/p50.Fn10633
func Fn10633(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p131.Fn10634
func Fn10634(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10635 github.com/goccy/linuxwasm2go/p93.Fn10635
func Fn10635(*base.Module, int64, int64, int32)
//go:linkname Fn10637 github.com/goccy/linuxwasm2go/p123.Fn10637
func Fn10637(*base.Module, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn10650 github.com/goccy/linuxwasm2go/p48.Fn10650
func Fn10650(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn10651 github.com/goccy/linuxwasm2go/p100.Fn10651
func Fn10651(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn10692 github.com/goccy/linuxwasm2go/p112.Fn10692
func Fn10692(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10693 github.com/goccy/linuxwasm2go/p97.Fn10693
func Fn10693(*base.Module, int64) int32
//go:linkname Fn10778 github.com/goccy/linuxwasm2go/p108.Fn10778
func Fn10778(*base.Module, int64)
//go:linkname Fn10781 github.com/goccy/linuxwasm2go/p103.Fn10781
func Fn10781(*base.Module, int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p117.Fn10785
func Fn10785(*base.Module, int64, int64, int32) int32
//go:linkname Fn10786 github.com/goccy/linuxwasm2go/p114.Fn10786
func Fn10786(*base.Module, int64, int64)
//go:linkname Fn10787 github.com/goccy/linuxwasm2go/p88.Fn10787
func Fn10787(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10788 github.com/goccy/linuxwasm2go/p136.Fn10788
func Fn10788(*base.Module, int64, int64)
//go:linkname Fn10789 github.com/goccy/linuxwasm2go/p131.Fn10789
func Fn10789(*base.Module, int64, int64)
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10817 github.com/goccy/linuxwasm2go/p134.Fn10817
func Fn10817(*base.Module, int64, int32) int64
//go:linkname Fn11000 github.com/goccy/linuxwasm2go/p120.Fn11000
func Fn11000(*base.Module, int64)
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11980 github.com/goccy/linuxwasm2go/p133.Fn11980
func Fn11980(*base.Module, int64)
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
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12119 github.com/goccy/linuxwasm2go/p73.Fn12119
func Fn12119(*base.Module, int64, int64, int32) int64
//go:linkname Fn12187 github.com/goccy/linuxwasm2go/p103.Fn12187
func Fn12187(*base.Module, int64, int64) int32
//go:linkname Fn12229 github.com/goccy/linuxwasm2go/p134.Fn12229
func Fn12229(*base.Module, int64, int32) int64
//go:linkname Fn12275 github.com/goccy/linuxwasm2go/p130.Fn12275
func Fn12275(*base.Module, int64, int64)
//go:linkname Fn12279 github.com/goccy/linuxwasm2go/p128.Fn12279
func Fn12279(*base.Module, int64, int32)
//go:linkname Fn12280 github.com/goccy/linuxwasm2go/p137.Fn12280
func Fn12280(*base.Module, int64, int32)
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12323 github.com/goccy/linuxwasm2go/p67.Fn12323
func Fn12323(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn12328 github.com/goccy/linuxwasm2go/p67.Fn12328
func Fn12328(*base.Module, int64, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12437 github.com/goccy/linuxwasm2go/p113.Fn12437
func Fn12437(*base.Module, int64, int64, int64) int64
//go:linkname Fn12742 github.com/goccy/linuxwasm2go/p120.Fn12742
func Fn12742(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn12794 github.com/goccy/linuxwasm2go/p101.Fn12794
func Fn12794(*base.Module, int64, int32, int64) int64
//go:linkname Fn12974 github.com/goccy/linuxwasm2go/p71.Fn12974
func Fn12974(*base.Module, int64, int32) int64
//go:linkname Fn12979 github.com/goccy/linuxwasm2go/p112.Fn12979
func Fn12979(*base.Module, int64, int64)
//go:linkname Fn12981 github.com/goccy/linuxwasm2go/p107.Fn12981
func Fn12981(*base.Module, int64)
//go:linkname Fn12982 github.com/goccy/linuxwasm2go/p79.Fn12982
func Fn12982(*base.Module, int64) int32
//go:linkname Fn12988 github.com/goccy/linuxwasm2go/p118.Fn12988
func Fn12988(*base.Module, int64, int32)
//go:linkname Fn13072 github.com/goccy/linuxwasm2go/p117.Fn13072
func Fn13072(*base.Module, int64)
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p131.Fn13248
func Fn13248(*base.Module, int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p124.Fn13249
func Fn13249(*base.Module, int64)
//go:linkname Fn13251 github.com/goccy/linuxwasm2go/p104.Fn13251
func Fn13251(*base.Module, int64) int32
//go:linkname Fn13298 github.com/goccy/linuxwasm2go/p134.Fn13298
func Fn13298(*base.Module, int64)
//go:linkname Fn13361 github.com/goccy/linuxwasm2go/p67.Fn13361
func Fn13361(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14069 github.com/goccy/linuxwasm2go/p134.Fn14069
func Fn14069(*base.Module, int64)
//go:linkname Fn14082 github.com/goccy/linuxwasm2go/p137.Fn14082
func Fn14082(*base.Module, int64)
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p114.Fn14105
func Fn14105(*base.Module, int64, int64, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14243 github.com/goccy/linuxwasm2go/p49.Fn14243
func Fn14243(*base.Module, int64, int64, int32) int32
//go:linkname Fn14342 github.com/goccy/linuxwasm2go/p63.Fn14342
func Fn14342(*base.Module, int64, int64) int64
//go:linkname Fn14344 github.com/goccy/linuxwasm2go/p66.Fn14344
func Fn14344(*base.Module, int64, int64, int64) int64
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p137.Fn14475
func Fn14475(*base.Module, int64, int32) int64
//go:linkname Fn14561 github.com/goccy/linuxwasm2go/p78.Fn14561
func Fn14561(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p99.Fn14563
func Fn14563(*base.Module, int64, int32)
//go:linkname Fn14575 github.com/goccy/linuxwasm2go/p126.Fn14575
func Fn14575(*base.Module, int64, int64) int64
//go:linkname Fn14577 github.com/goccy/linuxwasm2go/p108.Fn14577
func Fn14577(*base.Module, int64, int64) int32
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p85.Fn14578
func Fn14578(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p136.Fn14601
func Fn14601(*base.Module, int64, int32) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15255 github.com/goccy/linuxwasm2go/p128.Fn15255
func Fn15255(*base.Module, int64, int64, int64)
//go:linkname Fn15295 github.com/goccy/linuxwasm2go/p62.Fn15295
func Fn15295(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn15770 github.com/goccy/linuxwasm2go/p97.Fn15770
func Fn15770(*base.Module, int64, int32)
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p101.Fn15778
func Fn15778(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15802 github.com/goccy/linuxwasm2go/p69.Fn15802
func Fn15802(*base.Module, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16264 github.com/goccy/linuxwasm2go/p124.Fn16264
func Fn16264(*base.Module, int64, int64, int64) int32
//go:linkname Fn16266 github.com/goccy/linuxwasm2go/p115.Fn16266
func Fn16266(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16281 github.com/goccy/linuxwasm2go/p136.Fn16281
func Fn16281(*base.Module, int64) int64
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16358 github.com/goccy/linuxwasm2go/p114.Fn16358
func Fn16358(*base.Module, int64, int64)
//go:linkname Fn16359 github.com/goccy/linuxwasm2go/p127.Fn16359
func Fn16359(*base.Module, int64, int64)
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16388 github.com/goccy/linuxwasm2go/p84.Fn16388
func Fn16388(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16435 github.com/goccy/linuxwasm2go/p136.Fn16435
func Fn16435(*base.Module, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16469 github.com/goccy/linuxwasm2go/p130.Fn16469
func Fn16469(*base.Module, int64, int64, int64) int64
//go:linkname Fn16470 github.com/goccy/linuxwasm2go/p129.Fn16470
func Fn16470(*base.Module, int64, int64, int64) int64
//go:linkname Fn16471 github.com/goccy/linuxwasm2go/p115.Fn16471
func Fn16471(*base.Module, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17727 github.com/goccy/linuxwasm2go/p41.Fn17727
func Fn17727(*base.Module, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn17736 github.com/goccy/linuxwasm2go/p36.Fn17736
func Fn17736(*base.Module, int32, int64, int64, int64, int32, int64) int64
