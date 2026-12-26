//go:build !(linux || darwin) || !arm64 && !amd64

package p83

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
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p137.Fn380
func Fn380(*base.Module, int64)
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p134.Fn385
func Fn385(*base.Module, int64) int64
//go:linkname Fn415 github.com/goccy/linuxwasm2go/p136.Fn415
func Fn415(*base.Module, int64) int64
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p137.Fn423
func Fn423(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p103.Fn505
func Fn505(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn536 github.com/goccy/linuxwasm2go/p135.Fn536
func Fn536(*base.Module, int64, int64, int32) int32
//go:linkname Fn539 github.com/goccy/linuxwasm2go/p137.Fn539
func Fn539(*base.Module, int64, int64) int32
//go:linkname Fn545 github.com/goccy/linuxwasm2go/p40.Fn545
func Fn545(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn547 github.com/goccy/linuxwasm2go/p122.Fn547
func Fn547(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn618 github.com/goccy/linuxwasm2go/p89.Fn618
func Fn618(*base.Module, int64, int64)
//go:linkname Fn637 github.com/goccy/linuxwasm2go/p77.Fn637
func Fn637(*base.Module, int32, int64, int64) int32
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
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn788 github.com/goccy/linuxwasm2go/p86.Fn788
func Fn788(*base.Module, int64, int32)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p133.Fn791
func Fn791(*base.Module, int64, int32) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn963 github.com/goccy/linuxwasm2go/p134.Fn963
func Fn963(*base.Module, int64, int64, int64) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p137.Fn1078
func Fn1078(*base.Module, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1504 github.com/goccy/linuxwasm2go/p112.Fn1504
func Fn1504(*base.Module)
//go:linkname Fn1505 github.com/goccy/linuxwasm2go/p136.Fn1505
func Fn1505(*base.Module) int32
//go:linkname Fn1506 github.com/goccy/linuxwasm2go/p125.Fn1506
func Fn1506(*base.Module)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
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
//go:linkname Fn1730 github.com/goccy/linuxwasm2go/p124.Fn1730
func Fn1730(*base.Module, int64)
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
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1935 github.com/goccy/linuxwasm2go/p95.Fn1935
func Fn1935(*base.Module, int64, int64, int64, int32)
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
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p118.Fn1987
func Fn1987(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2158 github.com/goccy/linuxwasm2go/p116.Fn2158
func Fn2158(*base.Module, int64, int32)
//go:linkname Fn2159 github.com/goccy/linuxwasm2go/p104.Fn2159
func Fn2159(*base.Module, int64, int64, int32) int32
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p84.Fn2364
func Fn2364(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2575 github.com/goccy/linuxwasm2go/p135.Fn2575
func Fn2575(*base.Module, int64) int32
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p129.Fn2595
func Fn2595(*base.Module, int32, int64) int32
//go:linkname Fn2629 github.com/goccy/linuxwasm2go/p122.Fn2629
func Fn2629(*base.Module, int64, int32)
//go:linkname Fn2688 github.com/goccy/linuxwasm2go/p107.Fn2688
func Fn2688(*base.Module, int64, int64)
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p70.Fn2704
func Fn2704(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2895 github.com/goccy/linuxwasm2go/p129.Fn2895
func Fn2895(*base.Module, int64) int32
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3013 github.com/goccy/linuxwasm2go/p126.Fn3013
func Fn3013(*base.Module, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p96.Fn3231
func Fn3231(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3418 github.com/goccy/linuxwasm2go/p137.Fn3418
func Fn3418(*base.Module, int32, int32) int64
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
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3646 github.com/goccy/linuxwasm2go/p82.Fn3646
func Fn3646(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p125.Fn4177
func Fn4177(*base.Module, int64, int64, int32) int32
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4377 github.com/goccy/linuxwasm2go/p113.Fn4377
func Fn4377(*base.Module, int64, int64) int64
//go:linkname Fn4406 github.com/goccy/linuxwasm2go/p120.Fn4406
func Fn4406(*base.Module, int64)
//go:linkname Fn4408 github.com/goccy/linuxwasm2go/p126.Fn4408
func Fn4408(*base.Module, int64, int32)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p117.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p135.Fn4692
func Fn4692(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5076 github.com/goccy/linuxwasm2go/p124.Fn5076
func Fn5076(*base.Module, int64)
//go:linkname Fn5085 github.com/goccy/linuxwasm2go/p94.Fn5085
func Fn5085(*base.Module, int64, int64)
//go:linkname Fn5090 github.com/goccy/linuxwasm2go/p109.Fn5090
func Fn5090(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5812 github.com/goccy/linuxwasm2go/p96.Fn5812
func Fn5812(*base.Module, int64, int32)
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5988 github.com/goccy/linuxwasm2go/p123.Fn5988
func Fn5988(*base.Module, int64) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn6013 github.com/goccy/linuxwasm2go/p134.Fn6013
func Fn6013(*base.Module, int64, int32) int32
//go:linkname Fn6083 github.com/goccy/linuxwasm2go/p137.Fn6083
func Fn6083(*base.Module, int64, int32) int32
//go:linkname Fn6091 github.com/goccy/linuxwasm2go/p92.Fn6091
func Fn6091(*base.Module, int64, int64) int32
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p96.Fn6097
func Fn6097(*base.Module, int64, int64) int32
//go:linkname Fn6108 github.com/goccy/linuxwasm2go/p47.Fn6108
func Fn6108(*base.Module, int64) int32
//go:linkname Fn6123 github.com/goccy/linuxwasm2go/p66.Fn6123
func Fn6123(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6241 github.com/goccy/linuxwasm2go/p130.Fn6241
func Fn6241(*base.Module, int64, int64) int32
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p126.Fn6311
func Fn6311(*base.Module, int64, int32, int64) int32
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6337 github.com/goccy/linuxwasm2go/p130.Fn6337
func Fn6337(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6437 github.com/goccy/linuxwasm2go/p114.Fn6437
func Fn6437(*base.Module, int64, int32, int64)
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p73.Fn6452
func Fn6452(*base.Module, int64, int64) int32
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p85.Fn6453
func Fn6453(*base.Module, int64, int64) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p129.Fn6508
func Fn6508(*base.Module, int64) int32
//go:linkname Fn6549 github.com/goccy/linuxwasm2go/p77.Fn6549
func Fn6549(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p130.Fn6551
func Fn6551(*base.Module, int64)
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p102.Fn6830
func Fn6830(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6849 github.com/goccy/linuxwasm2go/p137.Fn6849
func Fn6849(*base.Module, int64, int32) int32
//go:linkname Fn6974 github.com/goccy/linuxwasm2go/p98.Fn6974
func Fn6974(*base.Module, int64, int32) int32
//go:linkname Fn6979 github.com/goccy/linuxwasm2go/p64.Fn6979
func Fn6979(*base.Module, int64, int64, int32) int32
//go:linkname Fn7032 github.com/goccy/linuxwasm2go/p33.Fn7032
func Fn7032(*base.Module, int64, int64, int64) int64
//go:linkname Fn7098 github.com/goccy/linuxwasm2go/p95.Fn7098
func Fn7098(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn7101 github.com/goccy/linuxwasm2go/p113.Fn7101
func Fn7101(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn7102 github.com/goccy/linuxwasm2go/p113.Fn7102
func Fn7102(*base.Module, int64, int32)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7971 github.com/goccy/linuxwasm2go/p135.Fn7971
func Fn7971(*base.Module, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p129.Fn8247
func Fn8247(*base.Module, int64, int64) int64
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8320 github.com/goccy/linuxwasm2go/p133.Fn8320
func Fn8320(*base.Module, int64)
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p137.Fn8321
func Fn8321(*base.Module, int64)
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8720 github.com/goccy/linuxwasm2go/p122.Fn8720
func Fn8720(*base.Module, int64, int64, int64) int64
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8762 github.com/goccy/linuxwasm2go/p133.Fn8762
func Fn8762(*base.Module, int64) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8778 github.com/goccy/linuxwasm2go/p87.Fn8778
func Fn8778(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p123.Fn8917
func Fn8917(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn8951 github.com/goccy/linuxwasm2go/p67.Fn8951
func Fn8951(*base.Module, int64, int64) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9522 github.com/goccy/linuxwasm2go/p96.Fn9522
func Fn9522(*base.Module, int64, int64, int64)
//go:linkname Fn9535 github.com/goccy/linuxwasm2go/p35.Fn9535
func Fn9535(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn9599 github.com/goccy/linuxwasm2go/p113.Fn9599
func Fn9599(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn9648 github.com/goccy/linuxwasm2go/p87.Fn9648
func Fn9648(*base.Module, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9650 github.com/goccy/linuxwasm2go/p99.Fn9650
func Fn9650(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10075 github.com/goccy/linuxwasm2go/p117.Fn10075
func Fn10075(*base.Module, int32, int64, int64, int64)
//go:linkname Fn10615 github.com/goccy/linuxwasm2go/p100.Fn10615
func Fn10615(*base.Module, int64, int32, int32) int32
//go:linkname Fn10620 github.com/goccy/linuxwasm2go/p119.Fn10620
func Fn10620(*base.Module, int64)
//go:linkname Fn11475 github.com/goccy/linuxwasm2go/p41.Fn11475
func Fn11475(*base.Module, int64) int32
//go:linkname Fn11477 github.com/goccy/linuxwasm2go/p111.Fn11477
func Fn11477(*base.Module, int64) int32
//go:linkname Fn11811 github.com/goccy/linuxwasm2go/p132.Fn11811
func Fn11811(*base.Module, int64, int32)
//go:linkname Fn11885 github.com/goccy/linuxwasm2go/p137.Fn11885
func Fn11885(*base.Module, int32, int64)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p99.Fn12001
func Fn12001(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn12002 github.com/goccy/linuxwasm2go/p94.Fn12002
func Fn12002(*base.Module, int64, int64, int64) int32
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p135.Fn12018
func Fn12018(*base.Module, int64, int64, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12047 github.com/goccy/linuxwasm2go/p135.Fn12047
func Fn12047(*base.Module, int64, int64) int64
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
//go:linkname Fn12067 github.com/goccy/linuxwasm2go/p62.Fn12067
func Fn12067(*base.Module, int64, int64, int32)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12139 github.com/goccy/linuxwasm2go/p117.Fn12139
func Fn12139(*base.Module, int64, int64, int32)
//go:linkname Fn12223 github.com/goccy/linuxwasm2go/p137.Fn12223
func Fn12223(*base.Module)
//go:linkname Fn12244 github.com/goccy/linuxwasm2go/p130.Fn12244
func Fn12244(*base.Module, int64, int64) int32
//go:linkname Fn12271 github.com/goccy/linuxwasm2go/p89.Fn12271
func Fn12271(*base.Module, int64, int32) int32
//go:linkname Fn12286 github.com/goccy/linuxwasm2go/p102.Fn12286
func Fn12286(*base.Module, int64) int32
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12314 github.com/goccy/linuxwasm2go/p92.Fn12314
func Fn12314(*base.Module, int64, int64, int64)
//go:linkname Fn12317 github.com/goccy/linuxwasm2go/p114.Fn12317
func Fn12317(*base.Module, int64)
//go:linkname Fn12320 github.com/goccy/linuxwasm2go/p93.Fn12320
func Fn12320(*base.Module, int64)
//go:linkname Fn12358 github.com/goccy/linuxwasm2go/p45.Fn12358
func Fn12358(*base.Module, int64, int32, int64)
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12370 github.com/goccy/linuxwasm2go/p43.Fn12370
func Fn12370(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12450 github.com/goccy/linuxwasm2go/p109.Fn12450
func Fn12450(*base.Module, int64)
//go:linkname Fn12471 github.com/goccy/linuxwasm2go/p94.Fn12471
func Fn12471(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12559 github.com/goccy/linuxwasm2go/p100.Fn12559
func Fn12559(*base.Module, int64)
//go:linkname Fn12742 github.com/goccy/linuxwasm2go/p120.Fn12742
func Fn12742(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn12790 github.com/goccy/linuxwasm2go/p123.Fn12790
func Fn12790(*base.Module, int64)
//go:linkname Fn12791 github.com/goccy/linuxwasm2go/p135.Fn12791
func Fn12791(*base.Module, int64)
//go:linkname Fn12792 github.com/goccy/linuxwasm2go/p125.Fn12792
func Fn12792(*base.Module, int64, int64, int32) int32
//go:linkname Fn12796 github.com/goccy/linuxwasm2go/p136.Fn12796
func Fn12796(*base.Module, int64) int32
//go:linkname Fn12854 github.com/goccy/linuxwasm2go/p96.Fn12854
func Fn12854(*base.Module, int64, int32, int32) int32
//go:linkname Fn12981 github.com/goccy/linuxwasm2go/p107.Fn12981
func Fn12981(*base.Module, int64)
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13111 github.com/goccy/linuxwasm2go/p120.Fn13111
func Fn13111(*base.Module, int64, int32, int32, int32)
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p100.Fn13118
func Fn13118(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13124 github.com/goccy/linuxwasm2go/p130.Fn13124
func Fn13124(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn13154 github.com/goccy/linuxwasm2go/p131.Fn13154
func Fn13154(*base.Module, int64, int32, int32, int64, int32, int32) int64
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p131.Fn13248
func Fn13248(*base.Module, int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p124.Fn13249
func Fn13249(*base.Module, int64)
//go:linkname Fn13251 github.com/goccy/linuxwasm2go/p104.Fn13251
func Fn13251(*base.Module, int64) int32
//go:linkname Fn13252 github.com/goccy/linuxwasm2go/p128.Fn13252
func Fn13252(*base.Module, int64, int64) int32
//go:linkname Fn13255 github.com/goccy/linuxwasm2go/p84.Fn13255
func Fn13255(*base.Module, int64, int64, int32) int64
//go:linkname Fn13295 github.com/goccy/linuxwasm2go/p128.Fn13295
func Fn13295(*base.Module, int64, int64) int32
//go:linkname Fn13296 github.com/goccy/linuxwasm2go/p118.Fn13296
func Fn13296(*base.Module, int64, int64, int64) int32
//go:linkname Fn13298 github.com/goccy/linuxwasm2go/p134.Fn13298
func Fn13298(*base.Module, int64)
//go:linkname Fn13341 github.com/goccy/linuxwasm2go/p86.Fn13341
func Fn13341(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn13344 github.com/goccy/linuxwasm2go/p68.Fn13344
func Fn13344(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13944 github.com/goccy/linuxwasm2go/p102.Fn13944
func Fn13944(*base.Module, int64, int64, int32)
//go:linkname Fn13946 github.com/goccy/linuxwasm2go/p69.Fn13946
func Fn13946(*base.Module, int64, int64, int32)
//go:linkname Fn13949 github.com/goccy/linuxwasm2go/p77.Fn13949
func Fn13949(*base.Module, int64, int64, int64, int32)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p91.Fn14048
func Fn14048(*base.Module, int64, int64, int32, int32, int32, int64)
//go:linkname Fn14066 github.com/goccy/linuxwasm2go/p93.Fn14066
func Fn14066(*base.Module, int64, int32, int64, int32, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14224 github.com/goccy/linuxwasm2go/p112.Fn14224
func Fn14224(*base.Module, int64, int32, int32)
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p40.Fn14246
func Fn14246(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14249 github.com/goccy/linuxwasm2go/p81.Fn14249
func Fn14249(*base.Module, int64) int32
//go:linkname Fn14379 github.com/goccy/linuxwasm2go/p102.Fn14379
func Fn14379(*base.Module, int64, int32, int32, int32, int32, int32, int64, int64) int64
//go:linkname Fn14713 github.com/goccy/linuxwasm2go/p96.Fn14713
func Fn14713(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15274 github.com/goccy/linuxwasm2go/p131.Fn15274
func Fn15274(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn15295 github.com/goccy/linuxwasm2go/p62.Fn15295
func Fn15295(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15518 github.com/goccy/linuxwasm2go/p119.Fn15518
func Fn15518(*base.Module, int64) int32
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15939 github.com/goccy/linuxwasm2go/p135.Fn15939
func Fn15939(*base.Module, int64, int32) int32
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16105 github.com/goccy/linuxwasm2go/p91.Fn16105
func Fn16105(*base.Module, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn16106 github.com/goccy/linuxwasm2go/p95.Fn16106
func Fn16106(*base.Module, int64, int64) int32
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16249 github.com/goccy/linuxwasm2go/p118.Fn16249
func Fn16249(*base.Module, int64, int64) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16264 github.com/goccy/linuxwasm2go/p124.Fn16264
func Fn16264(*base.Module, int64, int64, int64) int32
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16388 github.com/goccy/linuxwasm2go/p84.Fn16388
func Fn16388(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16436 github.com/goccy/linuxwasm2go/p59.Fn16436
func Fn16436(*base.Module, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16450 github.com/goccy/linuxwasm2go/p112.Fn16450
func Fn16450(*base.Module, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
