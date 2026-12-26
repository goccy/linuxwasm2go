//go:build !(linux || darwin) || !arm64 && !amd64

package p101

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
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn394 github.com/goccy/linuxwasm2go/p136.Fn394
func Fn394(*base.Module, int64) int64
//go:linkname Fn413 github.com/goccy/linuxwasm2go/p136.Fn413
func Fn413(*base.Module, int64)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p137.Fn423
func Fn423(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn465 github.com/goccy/linuxwasm2go/p50.Fn465
func Fn465(*base.Module, int64, int32, int64) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn579 github.com/goccy/linuxwasm2go/p132.Fn579
func Fn579(*base.Module, int32, int64, int64, int32) int32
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
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p104.Fn810
func Fn810(*base.Module, int64, int32, int32) int32
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p133.Fn856
func Fn856(*base.Module, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p138.Fn1050
func Fn1050(*base.Module, int64)
//go:linkname Fn1051 github.com/goccy/linuxwasm2go/p138.Fn1051
func Fn1051(*base.Module, int64) int32
//go:linkname Fn1052 github.com/goccy/linuxwasm2go/p133.Fn1052
func Fn1052(*base.Module, int64, int64)
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1062 github.com/goccy/linuxwasm2go/p132.Fn1062
func Fn1062(*base.Module, int64, int64, int64, int64)
//go:linkname Fn1065 github.com/goccy/linuxwasm2go/p124.Fn1065
func Fn1065(*base.Module, int64, int64, int32)
//go:linkname Fn1067 github.com/goccy/linuxwasm2go/p130.Fn1067
func Fn1067(*base.Module, int64, int64, int32)
//go:linkname Fn1069 github.com/goccy/linuxwasm2go/p125.Fn1069
func Fn1069(*base.Module, int64, int64)
//go:linkname Fn1076 github.com/goccy/linuxwasm2go/p104.Fn1076
func Fn1076(*base.Module, int64, int32)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1253 github.com/goccy/linuxwasm2go/p107.Fn1253
func Fn1253(*base.Module, int64) int64
//go:linkname Fn1254 github.com/goccy/linuxwasm2go/p86.Fn1254
func Fn1254(*base.Module, int64) int32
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
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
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
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1538 github.com/goccy/linuxwasm2go/p137.Fn1538
func Fn1538(*base.Module, int64)
//go:linkname Fn1541 github.com/goccy/linuxwasm2go/p137.Fn1541
func Fn1541(*base.Module, int64)
//go:linkname Fn1543 github.com/goccy/linuxwasm2go/p138.Fn1543
func Fn1543(*base.Module, int64)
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
//go:linkname Fn1650 github.com/goccy/linuxwasm2go/p136.Fn1650
func Fn1650(*base.Module, int64, int64, int64) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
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
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p136.Fn1926
func Fn1926(*base.Module, int64)
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p136.Fn1988
func Fn1988(*base.Module) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p129.Fn2595
func Fn2595(*base.Module, int32, int64) int32
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p127.Fn2628
func Fn2628(*base.Module, int64)
//go:linkname Fn2675 github.com/goccy/linuxwasm2go/p100.Fn2675
func Fn2675(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p70.Fn2704
func Fn2704(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2722 github.com/goccy/linuxwasm2go/p129.Fn2722
func Fn2722(*base.Module, int64, int64, int64) int32
//go:linkname Fn2779 github.com/goccy/linuxwasm2go/p80.Fn2779
func Fn2779(*base.Module, int64, int64, int64) int64
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2795 github.com/goccy/linuxwasm2go/p110.Fn2795
func Fn2795(*base.Module, int64, int64)
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2851 github.com/goccy/linuxwasm2go/p138.Fn2851
func Fn2851(*base.Module, int64, int64)
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p103.Fn2857
func Fn2857(*base.Module, int64, int64, int64) int32
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3100 github.com/goccy/linuxwasm2go/p61.Fn3100
func Fn3100(*base.Module, int64) int32
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3147 github.com/goccy/linuxwasm2go/p119.Fn3147
func Fn3147(*base.Module, int64, int64)
//go:linkname Fn3149 github.com/goccy/linuxwasm2go/p84.Fn3149
func Fn3149(*base.Module, int64, int64)
//go:linkname Fn3164 github.com/goccy/linuxwasm2go/p96.Fn3164
func Fn3164(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn3315 github.com/goccy/linuxwasm2go/p132.Fn3315
func Fn3315(*base.Module, int64)
//go:linkname Fn3350 github.com/goccy/linuxwasm2go/p66.Fn3350
func Fn3350(*base.Module, int64) int32
//go:linkname Fn3365 github.com/goccy/linuxwasm2go/p113.Fn3365
func Fn3365(*base.Module, int64) int64
//go:linkname Fn3366 github.com/goccy/linuxwasm2go/p114.Fn3366
func Fn3366(*base.Module, int64) int64
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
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
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p116.Fn3514
func Fn3514(*base.Module, int64) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3646 github.com/goccy/linuxwasm2go/p82.Fn3646
func Fn3646(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3647 github.com/goccy/linuxwasm2go/p98.Fn3647
func Fn3647(*base.Module, int64, int64, int64) int32
//go:linkname Fn3696 github.com/goccy/linuxwasm2go/p69.Fn3696
func Fn3696(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3697 github.com/goccy/linuxwasm2go/p97.Fn3697
func Fn3697(*base.Module, int64, int64)
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3744 github.com/goccy/linuxwasm2go/p75.Fn3744
func Fn3744(*base.Module, int64, int32)
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p113.Fn3753
func Fn3753(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3919 github.com/goccy/linuxwasm2go/p138.Fn3919
func Fn3919(*base.Module, int64, int64, int32) int64
//go:linkname Fn3949 github.com/goccy/linuxwasm2go/p91.Fn3949
func Fn3949(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p99.Fn4071
func Fn4071(*base.Module, int64, int32, int64, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4180 github.com/goccy/linuxwasm2go/p74.Fn4180
func Fn4180(*base.Module, int64, int32) int64
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p70.Fn4182
func Fn4182(*base.Module, int64, int64) int32
//go:linkname Fn4185 github.com/goccy/linuxwasm2go/p133.Fn4185
func Fn4185(*base.Module, int64)
//go:linkname Fn4186 github.com/goccy/linuxwasm2go/p68.Fn4186
func Fn4186(*base.Module, int64, int32) int64
//go:linkname Fn4187 github.com/goccy/linuxwasm2go/p53.Fn4187
func Fn4187(*base.Module, int64, int32, int64) int64
//go:linkname Fn4188 github.com/goccy/linuxwasm2go/p116.Fn4188
func Fn4188(*base.Module, int64) int32
//go:linkname Fn4199 github.com/goccy/linuxwasm2go/p127.Fn4199
func Fn4199(*base.Module, int64, int64, int32) int64
//go:linkname Fn4225 github.com/goccy/linuxwasm2go/p94.Fn4225
func Fn4225(*base.Module, int64) int32
//go:linkname Fn4266 github.com/goccy/linuxwasm2go/p100.Fn4266
func Fn4266(*base.Module, int64)
//go:linkname Fn4268 github.com/goccy/linuxwasm2go/p99.Fn4268
func Fn4268(*base.Module, int64, int64) int32
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4353 github.com/goccy/linuxwasm2go/p120.Fn4353
func Fn4353(*base.Module, int64, int32)
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p98.Fn4370
func Fn4370(*base.Module, int64, int64)
//go:linkname Fn4377 github.com/goccy/linuxwasm2go/p113.Fn4377
func Fn4377(*base.Module, int64, int64) int64
//go:linkname Fn4378 github.com/goccy/linuxwasm2go/p123.Fn4378
func Fn4378(*base.Module, int64, int64, int64) int64
//go:linkname Fn4406 github.com/goccy/linuxwasm2go/p120.Fn4406
func Fn4406(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p117.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4554 github.com/goccy/linuxwasm2go/p111.Fn4554
func Fn4554(*base.Module, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4773 github.com/goccy/linuxwasm2go/p132.Fn4773
func Fn4773(*base.Module, int64) int32
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4820 github.com/goccy/linuxwasm2go/p135.Fn4820
func Fn4820(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4960 github.com/goccy/linuxwasm2go/p90.Fn4960
func Fn4960(*base.Module, int64, int64, int64) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4998 github.com/goccy/linuxwasm2go/p44.Fn4998
func Fn4998(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5004 github.com/goccy/linuxwasm2go/p83.Fn5004
func Fn5004(*base.Module, int64, int64, int32) int64
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5014 github.com/goccy/linuxwasm2go/p95.Fn5014
func Fn5014(*base.Module, int64) int32
//go:linkname Fn5018 github.com/goccy/linuxwasm2go/p137.Fn5018
func Fn5018(*base.Module)
//go:linkname Fn5076 github.com/goccy/linuxwasm2go/p124.Fn5076
func Fn5076(*base.Module, int64)
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p95.Fn5094
func Fn5094(*base.Module, int64, int32)
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p135.Fn5207
func Fn5207(*base.Module, int64)
//go:linkname Fn5250 github.com/goccy/linuxwasm2go/p84.Fn5250
func Fn5250(*base.Module, int64)
//go:linkname Fn5265 github.com/goccy/linuxwasm2go/p116.Fn5265
func Fn5265(*base.Module, int64) int64
//go:linkname Fn5267 github.com/goccy/linuxwasm2go/p106.Fn5267
func Fn5267(*base.Module, int64)
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5288 github.com/goccy/linuxwasm2go/p116.Fn5288
func Fn5288(*base.Module, int64, int64)
//go:linkname Fn5494 github.com/goccy/linuxwasm2go/p118.Fn5494
func Fn5494(*base.Module, int64, int64)
//go:linkname Fn5914 github.com/goccy/linuxwasm2go/p130.Fn5914
func Fn5914(*base.Module, int64)
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p128.Fn5924
func Fn5924(*base.Module, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p91.Fn5955
func Fn5955(*base.Module, int64, int32, int64) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p113.Fn5993
func Fn5993(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p62.Fn6110
func Fn6110(*base.Module, int64, int64, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6410 github.com/goccy/linuxwasm2go/p9.Fn6410
func Fn6410(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6441 github.com/goccy/linuxwasm2go/p110.Fn6441
func Fn6441(*base.Module, int64, int64)
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p73.Fn6452
func Fn6452(*base.Module, int64, int64) int32
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p85.Fn6453
func Fn6453(*base.Module, int64, int64) int32
//go:linkname Fn6471 github.com/goccy/linuxwasm2go/p137.Fn6471
func Fn6471(*base.Module, int64)
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6502 github.com/goccy/linuxwasm2go/p90.Fn6502
func Fn6502(*base.Module, int64, int64)
//go:linkname Fn6540 github.com/goccy/linuxwasm2go/p90.Fn6540
func Fn6540(*base.Module, int64)
//go:linkname Fn6549 github.com/goccy/linuxwasm2go/p77.Fn6549
func Fn6549(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p130.Fn6551
func Fn6551(*base.Module, int64)
//go:linkname Fn6629 github.com/goccy/linuxwasm2go/p74.Fn6629
func Fn6629(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6653 github.com/goccy/linuxwasm2go/p93.Fn6653
func Fn6653(*base.Module, int64, int64, int32) int32
//go:linkname Fn6654 github.com/goccy/linuxwasm2go/p131.Fn6654
func Fn6654(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p134.Fn6717
func Fn6717(*base.Module, int64, int64, int64, int64)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7704 github.com/goccy/linuxwasm2go/p68.Fn7704
func Fn7704(*base.Module, int64, int64)
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7989 github.com/goccy/linuxwasm2go/p131.Fn7989
func Fn7989(*base.Module, int64) int32
//go:linkname Fn8000 github.com/goccy/linuxwasm2go/p135.Fn8000
func Fn8000(*base.Module, int64)
//go:linkname Fn8011 github.com/goccy/linuxwasm2go/p135.Fn8011
func Fn8011(*base.Module, int64)
//go:linkname Fn8021 github.com/goccy/linuxwasm2go/p135.Fn8021
func Fn8021(*base.Module, int64, int32) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p134.Fn8022
func Fn8022(*base.Module, int64, int64)
//go:linkname Fn8208 github.com/goccy/linuxwasm2go/p125.Fn8208
func Fn8208(*base.Module, int32) int64
//go:linkname Fn8209 github.com/goccy/linuxwasm2go/p67.Fn8209
func Fn8209(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8446 github.com/goccy/linuxwasm2go/p113.Fn8446
func Fn8446(*base.Module, int64) int32
//go:linkname Fn8447 github.com/goccy/linuxwasm2go/p95.Fn8447
func Fn8447(*base.Module, int64, int64)
//go:linkname Fn8591 github.com/goccy/linuxwasm2go/p137.Fn8591
func Fn8591(*base.Module, int64)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p79.Fn8747
func Fn8747(*base.Module, int64, int64) int32
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8763 github.com/goccy/linuxwasm2go/p126.Fn8763
func Fn8763(*base.Module, int64, int64) int32
//go:linkname Fn8764 github.com/goccy/linuxwasm2go/p133.Fn8764
func Fn8764(*base.Module, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8770 github.com/goccy/linuxwasm2go/p137.Fn8770
func Fn8770(*base.Module, int64) int32
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8814 github.com/goccy/linuxwasm2go/p126.Fn8814
func Fn8814(*base.Module, int64, int64, int64)
//go:linkname Fn8874 github.com/goccy/linuxwasm2go/p23.Fn8874
func Fn8874(*base.Module, int64, int64, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8910 github.com/goccy/linuxwasm2go/p128.Fn8910
func Fn8910(*base.Module, int64, int64, int64) int64
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p116.Fn8927
func Fn8927(*base.Module, int64, int64) int64
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p58.Fn9055
func Fn9055(*base.Module, int64, int32)
//go:linkname Fn9577 github.com/goccy/linuxwasm2go/p118.Fn9577
func Fn9577(*base.Module, int64, int64, int64) int32
//go:linkname Fn9579 github.com/goccy/linuxwasm2go/p89.Fn9579
func Fn9579(*base.Module, int64) int64
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9735 github.com/goccy/linuxwasm2go/p122.Fn9735
func Fn9735(*base.Module, int64, int64)
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p122.Fn9738
func Fn9738(*base.Module, int64, int64)
//go:linkname Fn9967 github.com/goccy/linuxwasm2go/p125.Fn9967
func Fn9967(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn9984 github.com/goccy/linuxwasm2go/p50.Fn9984
func Fn9984(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10156 github.com/goccy/linuxwasm2go/p46.Fn10156
func Fn10156(*base.Module, int64)
//go:linkname Fn10432 github.com/goccy/linuxwasm2go/p126.Fn10432
func Fn10432(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10434 github.com/goccy/linuxwasm2go/p135.Fn10434
func Fn10434(*base.Module) int64
//go:linkname Fn10436 github.com/goccy/linuxwasm2go/p117.Fn10436
func Fn10436(*base.Module, int64, int64)
//go:linkname Fn10437 github.com/goccy/linuxwasm2go/p137.Fn10437
func Fn10437(*base.Module, int32) int64
//go:linkname Fn10440 github.com/goccy/linuxwasm2go/p116.Fn10440
func Fn10440(*base.Module, int64) int32
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10462 github.com/goccy/linuxwasm2go/p104.Fn10462
func Fn10462(*base.Module, int64) int64
//go:linkname Fn10464 github.com/goccy/linuxwasm2go/p123.Fn10464
func Fn10464(*base.Module, int64, int64) int32
//go:linkname Fn10701 github.com/goccy/linuxwasm2go/p83.Fn10701
func Fn10701(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10784 github.com/goccy/linuxwasm2go/p133.Fn10784
func Fn10784(*base.Module, int64, int32) int32
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p117.Fn10785
func Fn10785(*base.Module, int64, int64, int32) int32
//go:linkname Fn10787 github.com/goccy/linuxwasm2go/p88.Fn10787
func Fn10787(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10788 github.com/goccy/linuxwasm2go/p136.Fn10788
func Fn10788(*base.Module, int64, int64)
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
//go:linkname Fn10827 github.com/goccy/linuxwasm2go/p72.Fn10827
func Fn10827(*base.Module, int64, int32, int32) int32
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p110.Fn10837
func Fn10837(*base.Module, int64) int32
//go:linkname Fn11010 github.com/goccy/linuxwasm2go/p118.Fn11010
func Fn11010(*base.Module, int64)
//go:linkname Fn11146 github.com/goccy/linuxwasm2go/p113.Fn11146
func Fn11146(*base.Module, int64) int32
//go:linkname Fn11621 github.com/goccy/linuxwasm2go/p53.Fn11621
func Fn11621(*base.Module, int64, int64, int32) int32
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12019 github.com/goccy/linuxwasm2go/p137.Fn12019
func Fn12019(*base.Module, int64, int64)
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
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12080 github.com/goccy/linuxwasm2go/p126.Fn12080
func Fn12080(*base.Module, int64, int32) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12428 github.com/goccy/linuxwasm2go/p138.Fn12428
func Fn12428(*base.Module, int64, int64)
//go:linkname Fn12431 github.com/goccy/linuxwasm2go/p132.Fn12431
func Fn12431(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12471 github.com/goccy/linuxwasm2go/p94.Fn12471
func Fn12471(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12786 github.com/goccy/linuxwasm2go/p136.Fn12786
func Fn12786(*base.Module, int64, int32, int64) int32
//go:linkname Fn12978 github.com/goccy/linuxwasm2go/p111.Fn12978
func Fn12978(*base.Module, int64, int64, int32)
//go:linkname Fn13102 github.com/goccy/linuxwasm2go/p131.Fn13102
func Fn13102(*base.Module, int64, int64) int32
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p100.Fn13118
func Fn13118(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13205 github.com/goccy/linuxwasm2go/p118.Fn13205
func Fn13205(*base.Module, int64, int32, int64) int32
//go:linkname Fn13321 github.com/goccy/linuxwasm2go/p114.Fn13321
func Fn13321(*base.Module, int64, int32) int32
//go:linkname Fn13322 github.com/goccy/linuxwasm2go/p116.Fn13322
func Fn13322(*base.Module, int64, int32)
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p61.Fn13512
func Fn13512(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64, int64) int32
//go:linkname Fn14063 github.com/goccy/linuxwasm2go/p87.Fn14063
func Fn14063(*base.Module, int64)
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p85.Fn14140
func Fn14140(*base.Module, int64)
//go:linkname Fn14224 github.com/goccy/linuxwasm2go/p112.Fn14224
func Fn14224(*base.Module, int64, int32, int32)
//go:linkname Fn14439 github.com/goccy/linuxwasm2go/p104.Fn14439
func Fn14439(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn14478 github.com/goccy/linuxwasm2go/p82.Fn14478
func Fn14478(*base.Module, int64, int64, int32, int64, int32)
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p89.Fn14497
func Fn14497(*base.Module, int64, int64, int64) int32
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15278 github.com/goccy/linuxwasm2go/p103.Fn15278
func Fn15278(*base.Module, int64, int64, int32)
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p116.Fn15740
func Fn15740(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p135.Fn15898
func Fn15898(*base.Module, int64, int64)
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16110 github.com/goccy/linuxwasm2go/p95.Fn16110
func Fn16110(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16313 github.com/goccy/linuxwasm2go/p70.Fn16313
func Fn16313(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16321 github.com/goccy/linuxwasm2go/p99.Fn16321
func Fn16321(*base.Module, int64) int64
//go:linkname Fn16341 github.com/goccy/linuxwasm2go/p135.Fn16341
func Fn16341(*base.Module, int64, int64) int64
//go:linkname Fn16342 github.com/goccy/linuxwasm2go/p111.Fn16342
func Fn16342(*base.Module, int64, int64, int64) int32
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16366 github.com/goccy/linuxwasm2go/p128.Fn16366
func Fn16366(*base.Module, int32)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16374 github.com/goccy/linuxwasm2go/p132.Fn16374
func Fn16374(*base.Module, int64, int64) int32
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16377 github.com/goccy/linuxwasm2go/p134.Fn16377
func Fn16377(*base.Module, int64) int64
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
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16450 github.com/goccy/linuxwasm2go/p112.Fn16450
func Fn16450(*base.Module, int64)
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16457 github.com/goccy/linuxwasm2go/p91.Fn16457
func Fn16457(*base.Module, int64, int64, int32) int64
//go:linkname Fn16462 github.com/goccy/linuxwasm2go/p108.Fn16462
func Fn16462(*base.Module, int64, int32) int32
//go:linkname Fn16471 github.com/goccy/linuxwasm2go/p115.Fn16471
func Fn16471(*base.Module, int64)
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
