//go:build !(linux || darwin) || !arm64 && !amd64

package p50

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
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
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn454 github.com/goccy/linuxwasm2go/p57.Fn454
func Fn454(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn543 github.com/goccy/linuxwasm2go/p112.Fn543
func Fn543(*base.Module, int64, int32) int32
//go:linkname Fn561 github.com/goccy/linuxwasm2go/p129.Fn561
func Fn561(*base.Module, int64, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p137.Fn567
func Fn567(*base.Module, int64, int32)
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p91.Fn595
func Fn595(*base.Module, int64, int32) int32
//go:linkname Fn701 github.com/goccy/linuxwasm2go/p70.Fn701
func Fn701(*base.Module, int64, int32, int64)
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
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
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn782 github.com/goccy/linuxwasm2go/p124.Fn782
func Fn782(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn952 github.com/goccy/linuxwasm2go/p108.Fn952
func Fn952(*base.Module, int64, int32) int64
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn1055 github.com/goccy/linuxwasm2go/p133.Fn1055
func Fn1055(*base.Module, int64, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1061 github.com/goccy/linuxwasm2go/p135.Fn1061
func Fn1061(*base.Module, int64)
//go:linkname Fn1066 github.com/goccy/linuxwasm2go/p137.Fn1066
func Fn1066(*base.Module, int64, int64, int32)
//go:linkname Fn1067 github.com/goccy/linuxwasm2go/p130.Fn1067
func Fn1067(*base.Module, int64, int64, int32)
//go:linkname Fn1069 github.com/goccy/linuxwasm2go/p125.Fn1069
func Fn1069(*base.Module, int64, int64)
//go:linkname Fn1076 github.com/goccy/linuxwasm2go/p104.Fn1076
func Fn1076(*base.Module, int64, int32)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1286 github.com/goccy/linuxwasm2go/p110.Fn1286
func Fn1286(*base.Module, int64, int64)
//go:linkname Fn1295 github.com/goccy/linuxwasm2go/p93.Fn1295
func Fn1295(*base.Module, int64, int32)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p56.Fn1297
func Fn1297(*base.Module, int64, int32)
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p81.Fn1300
func Fn1300(*base.Module, int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p113.Fn1303
func Fn1303(*base.Module, int64, int64)
//go:linkname Fn1307 github.com/goccy/linuxwasm2go/p114.Fn1307
func Fn1307(*base.Module, int64, int64)
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p103.Fn1322
func Fn1322(*base.Module, int64, int64) int64
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p115.Fn1323
func Fn1323(*base.Module, int64) int64
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p137.Fn1396
func Fn1396(*base.Module, int64) int64
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p135.Fn1397
func Fn1397(*base.Module, int64, int64)
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p133.Fn1402
func Fn1402(*base.Module, int64, int64)
//go:linkname Fn1403 github.com/goccy/linuxwasm2go/p135.Fn1403
func Fn1403(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
//go:linkname Fn1503 github.com/goccy/linuxwasm2go/p128.Fn1503
func Fn1503(*base.Module, int64, int64, int64, int64) int32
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
//go:linkname Fn1526 github.com/goccy/linuxwasm2go/p118.Fn1526
func Fn1526(*base.Module, int64, int32, int32)
//go:linkname Fn1531 github.com/goccy/linuxwasm2go/p136.Fn1531
func Fn1531(*base.Module, int64) int32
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
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1667 github.com/goccy/linuxwasm2go/p115.Fn1667
func Fn1667(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p137.Fn1727
func Fn1727(*base.Module, int64)
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p114.Fn1728
func Fn1728(*base.Module, int64)
//go:linkname Fn1730 github.com/goccy/linuxwasm2go/p124.Fn1730
func Fn1730(*base.Module, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1838 github.com/goccy/linuxwasm2go/p115.Fn1838
func Fn1838(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn1850 github.com/goccy/linuxwasm2go/p137.Fn1850
func Fn1850(*base.Module, int64) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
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
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1955 github.com/goccy/linuxwasm2go/p129.Fn1955
func Fn1955(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p116.Fn1968
func Fn1968(*base.Module, int64)
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2693 github.com/goccy/linuxwasm2go/p132.Fn2693
func Fn2693(*base.Module, int64) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p70.Fn2704
func Fn2704(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2722 github.com/goccy/linuxwasm2go/p129.Fn2722
func Fn2722(*base.Module, int64, int64, int64) int32
//go:linkname Fn2784 github.com/goccy/linuxwasm2go/p84.Fn2784
func Fn2784(*base.Module, int64, int32)
//go:linkname Fn2786 github.com/goccy/linuxwasm2go/p102.Fn2786
func Fn2786(*base.Module, int64)
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p89.Fn2818
func Fn2818(*base.Module, int64)
//go:linkname Fn2820 github.com/goccy/linuxwasm2go/p69.Fn2820
func Fn2820(*base.Module, int64, int64)
//go:linkname Fn2821 github.com/goccy/linuxwasm2go/p82.Fn2821
func Fn2821(*base.Module, int64, int64, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2884 github.com/goccy/linuxwasm2go/p78.Fn2884
func Fn2884(*base.Module, int64)
//go:linkname Fn2910 github.com/goccy/linuxwasm2go/p120.Fn2910
func Fn2910(*base.Module, int64, int64, int64, int64, int32) int64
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
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3424 github.com/goccy/linuxwasm2go/p136.Fn3424
func Fn3424(*base.Module, int32, int32, int64) int64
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
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p55.Fn4014
func Fn4014(*base.Module, int64, int64, int64) int64
//go:linkname Fn4048 github.com/goccy/linuxwasm2go/p131.Fn4048
func Fn4048(*base.Module, int64, int64, int64) int32
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p134.Fn4417
func Fn4417(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p123.Fn4424
func Fn4424(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4453 github.com/goccy/linuxwasm2go/p133.Fn4453
func Fn4453(*base.Module, int64, int32, int32)
//go:linkname Fn4468 github.com/goccy/linuxwasm2go/p132.Fn4468
func Fn4468(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4500 github.com/goccy/linuxwasm2go/p131.Fn4500
func Fn4500(*base.Module, int32) int64
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4591 github.com/goccy/linuxwasm2go/p135.Fn4591
func Fn4591(*base.Module, int64, int64, int64) int32
//go:linkname Fn4603 github.com/goccy/linuxwasm2go/p61.Fn4603
func Fn4603(*base.Module, int64, int64) int32
//go:linkname Fn4629 github.com/goccy/linuxwasm2go/p100.Fn4629
func Fn4629(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4640 github.com/goccy/linuxwasm2go/p120.Fn4640
func Fn4640(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4866 github.com/goccy/linuxwasm2go/p138.Fn4866
func Fn4866(*base.Module, int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5068 github.com/goccy/linuxwasm2go/p116.Fn5068
func Fn5068(*base.Module, int64, int64, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn5157 github.com/goccy/linuxwasm2go/p101.Fn5157
func Fn5157(*base.Module, int64, int64, int32) int32
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p113.Fn5993
func Fn5993(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6002 github.com/goccy/linuxwasm2go/p87.Fn6002
func Fn6002(*base.Module, int64, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn6031 github.com/goccy/linuxwasm2go/p94.Fn6031
func Fn6031(*base.Module, int64, int32) int32
//go:linkname Fn6035 github.com/goccy/linuxwasm2go/p123.Fn6035
func Fn6035(*base.Module, int64, int64, int32, int32, int64)
//go:linkname Fn6039 github.com/goccy/linuxwasm2go/p57.Fn6039
func Fn6039(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn6040 github.com/goccy/linuxwasm2go/p59.Fn6040
func Fn6040(*base.Module, int64, int64, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p62.Fn6110
func Fn6110(*base.Module, int64, int64, int64) int32
//go:linkname Fn6114 github.com/goccy/linuxwasm2go/p9.Fn6114
func Fn6114(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6232 github.com/goccy/linuxwasm2go/p52.Fn6232
func Fn6232(*base.Module, int64) int32
//go:linkname Fn6260 github.com/goccy/linuxwasm2go/p66.Fn6260
func Fn6260(*base.Module, int64) int32
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6441 github.com/goccy/linuxwasm2go/p110.Fn6441
func Fn6441(*base.Module, int64, int64)
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6479 github.com/goccy/linuxwasm2go/p129.Fn6479
func Fn6479(*base.Module, int64)
//go:linkname Fn6535 github.com/goccy/linuxwasm2go/p70.Fn6535
func Fn6535(*base.Module, int64, int32) int32
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p109.Fn7462
func Fn7462(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7467 github.com/goccy/linuxwasm2go/p111.Fn7467
func Fn7467(*base.Module, int64, int64, int64) int32
//go:linkname Fn7468 github.com/goccy/linuxwasm2go/p104.Fn7468
func Fn7468(*base.Module, int64, int64, int64, int32)
//go:linkname Fn7490 github.com/goccy/linuxwasm2go/p84.Fn7490
func Fn7490(*base.Module, int64, int64, int32)
//go:linkname Fn7664 github.com/goccy/linuxwasm2go/p136.Fn7664
func Fn7664(*base.Module, int64, int64)
//go:linkname Fn7665 github.com/goccy/linuxwasm2go/p123.Fn7665
func Fn7665(*base.Module, int64, int64, int32) int32
//go:linkname Fn7722 github.com/goccy/linuxwasm2go/p82.Fn7722
func Fn7722(*base.Module, int64, int64) int32
//go:linkname Fn7724 github.com/goccy/linuxwasm2go/p125.Fn7724
func Fn7724(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn7725 github.com/goccy/linuxwasm2go/p115.Fn7725
func Fn7725(*base.Module, int64, int32, int64) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7969 github.com/goccy/linuxwasm2go/p135.Fn7969
func Fn7969(*base.Module, int64) int32
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p71.Fn8682
func Fn8682(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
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
//go:linkname Fn8801 github.com/goccy/linuxwasm2go/p103.Fn8801
func Fn8801(*base.Module, int64, int64, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn9579 github.com/goccy/linuxwasm2go/p89.Fn9579
func Fn9579(*base.Module, int64) int64
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9593 github.com/goccy/linuxwasm2go/p136.Fn9593
func Fn9593(*base.Module, int64, int32)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9801 github.com/goccy/linuxwasm2go/p136.Fn9801
func Fn9801(*base.Module, int64, int64, int64) int32
//go:linkname Fn9802 github.com/goccy/linuxwasm2go/p136.Fn9802
func Fn9802(*base.Module, int64, int64)
//go:linkname Fn9818 github.com/goccy/linuxwasm2go/p91.Fn9818
func Fn9818(*base.Module, int64)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10478 github.com/goccy/linuxwasm2go/p132.Fn10478
func Fn10478(*base.Module, int64)
//go:linkname Fn10479 github.com/goccy/linuxwasm2go/p95.Fn10479
func Fn10479(*base.Module, int64, int32) int32
//go:linkname Fn10632 github.com/goccy/linuxwasm2go/p98.Fn10632
func Fn10632(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn10635 github.com/goccy/linuxwasm2go/p93.Fn10635
func Fn10635(*base.Module, int64, int64, int32)
//go:linkname Fn10645 github.com/goccy/linuxwasm2go/p83.Fn10645
func Fn10645(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn10663 github.com/goccy/linuxwasm2go/p84.Fn10663
func Fn10663(*base.Module, int64)
//go:linkname Fn10693 github.com/goccy/linuxwasm2go/p97.Fn10693
func Fn10693(*base.Module, int64) int32
//go:linkname Fn11600 github.com/goccy/linuxwasm2go/p111.Fn11600
func Fn11600(*base.Module, int64, int64) int32
//go:linkname Fn11601 github.com/goccy/linuxwasm2go/p119.Fn11601
func Fn11601(*base.Module, int64, int64) int64
//go:linkname Fn11609 github.com/goccy/linuxwasm2go/p111.Fn11609
func Fn11609(*base.Module, int64, int64) int32
//go:linkname Fn11610 github.com/goccy/linuxwasm2go/p117.Fn11610
func Fn11610(*base.Module, int64, int64) int32
//go:linkname Fn11611 github.com/goccy/linuxwasm2go/p99.Fn11611
func Fn11611(*base.Module, int64, int64, int64) int32
//go:linkname Fn11613 github.com/goccy/linuxwasm2go/p86.Fn11613
func Fn11613(*base.Module, int64, int64, int32) int32
//go:linkname Fn11621 github.com/goccy/linuxwasm2go/p53.Fn11621
func Fn11621(*base.Module, int64, int64, int32) int32
//go:linkname Fn11689 github.com/goccy/linuxwasm2go/p68.Fn11689
func Fn11689(*base.Module, int64, int64) int32
//go:linkname Fn11721 github.com/goccy/linuxwasm2go/p77.Fn11721
func Fn11721(*base.Module, int64, int64) int32
//go:linkname Fn11788 github.com/goccy/linuxwasm2go/p117.Fn11788
func Fn11788(*base.Module, int64, int32) int32
//go:linkname Fn11809 github.com/goccy/linuxwasm2go/p130.Fn11809
func Fn11809(*base.Module, int64)
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p131.Fn11884
func Fn11884(*base.Module, int64)
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p104.Fn11892
func Fn11892(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11937 github.com/goccy/linuxwasm2go/p135.Fn11937
func Fn11937(*base.Module, int64, int64, int32) int32
//go:linkname Fn11938 github.com/goccy/linuxwasm2go/p135.Fn11938
func Fn11938(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn11939 github.com/goccy/linuxwasm2go/p137.Fn11939
func Fn11939(*base.Module, int64, int32)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12304 github.com/goccy/linuxwasm2go/p125.Fn12304
func Fn12304(*base.Module, int64)
//go:linkname Fn12307 github.com/goccy/linuxwasm2go/p93.Fn12307
func Fn12307(*base.Module, int32, int64, int64, int32, int32)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn13055 github.com/goccy/linuxwasm2go/p69.Fn13055
func Fn13055(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn13151 github.com/goccy/linuxwasm2go/p71.Fn13151
func Fn13151(*base.Module, int64) int32
//go:linkname Fn13152 github.com/goccy/linuxwasm2go/p78.Fn13152
func Fn13152(*base.Module, int32, int64, int64, int32)
//go:linkname Fn14426 github.com/goccy/linuxwasm2go/p91.Fn14426
func Fn14426(*base.Module, int64, int32)
//go:linkname Fn15286 github.com/goccy/linuxwasm2go/p91.Fn15286
func Fn15286(*base.Module, int64, int32) int32
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15295 github.com/goccy/linuxwasm2go/p62.Fn15295
func Fn15295(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16102 github.com/goccy/linuxwasm2go/p117.Fn16102
func Fn16102(*base.Module, int64)
//go:linkname Fn16104 github.com/goccy/linuxwasm2go/p128.Fn16104
func Fn16104(*base.Module, int64) int64
//go:linkname Fn16113 github.com/goccy/linuxwasm2go/p128.Fn16113
func Fn16113(*base.Module, int64) int64
//go:linkname Fn16114 github.com/goccy/linuxwasm2go/p128.Fn16114
func Fn16114(*base.Module, int64, int64) int64
//go:linkname Fn16121 github.com/goccy/linuxwasm2go/p133.Fn16121
func Fn16121(*base.Module, int64)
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
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16364 github.com/goccy/linuxwasm2go/p110.Fn16364
func Fn16364(*base.Module, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16374 github.com/goccy/linuxwasm2go/p132.Fn16374
func Fn16374(*base.Module, int64, int64) int32
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16418 github.com/goccy/linuxwasm2go/p112.Fn16418
func Fn16418(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16434 github.com/goccy/linuxwasm2go/p135.Fn16434
func Fn16434(*base.Module, int64, int64, int64, int64) int32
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
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
