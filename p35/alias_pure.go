//go:build !(linux || darwin) || !arm64 && !amd64

package p35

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
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn456 github.com/goccy/linuxwasm2go/p123.Fn456
func Fn456(*base.Module) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn579 github.com/goccy/linuxwasm2go/p132.Fn579
func Fn579(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p133.Fn584
func Fn584(*base.Module, int32, int64, int32)
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p132.Fn589
func Fn589(*base.Module, int64, int32, int32)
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
//go:linkname Fn733 github.com/goccy/linuxwasm2go/p130.Fn733
func Fn733(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn949 github.com/goccy/linuxwasm2go/p137.Fn949
func Fn949(*base.Module, int64)
//go:linkname Fn950 github.com/goccy/linuxwasm2go/p85.Fn950
func Fn950(*base.Module, int64, int64)
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn954 github.com/goccy/linuxwasm2go/p137.Fn954
func Fn954(*base.Module, int64, int64) int64
//go:linkname Fn956 github.com/goccy/linuxwasm2go/p128.Fn956
func Fn956(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn957 github.com/goccy/linuxwasm2go/p137.Fn957
func Fn957(*base.Module, int64)
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p127.Fn1029
func Fn1029(*base.Module, int64, int32, int32) int64
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p130.Fn1030
func Fn1030(*base.Module, int64, int32)
//go:linkname Fn1057 github.com/goccy/linuxwasm2go/p133.Fn1057
func Fn1057(*base.Module, int64)
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p131.Fn1389
func Fn1389(*base.Module, int64, int64, int32)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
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
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1444 github.com/goccy/linuxwasm2go/p112.Fn1444
func Fn1444(*base.Module, int64, int32, int32)
//go:linkname Fn1450 github.com/goccy/linuxwasm2go/p135.Fn1450
func Fn1450(*base.Module, int64) int64
//go:linkname Fn1451 github.com/goccy/linuxwasm2go/p135.Fn1451
func Fn1451(*base.Module, int64, int64)
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p137.Fn1507
func Fn1507(*base.Module, int64)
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
//go:linkname Fn1521 github.com/goccy/linuxwasm2go/p100.Fn1521
func Fn1521(*base.Module, int64, int32, int64)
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
//go:linkname Fn1539 github.com/goccy/linuxwasm2go/p137.Fn1539
func Fn1539(*base.Module, int64) int64
//go:linkname Fn1542 github.com/goccy/linuxwasm2go/p137.Fn1542
func Fn1542(*base.Module, int64, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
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
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p129.Fn2447
func Fn2447(*base.Module, int64)
//go:linkname Fn2532 github.com/goccy/linuxwasm2go/p132.Fn2532
func Fn2532(*base.Module, int64) int32
//go:linkname Fn2533 github.com/goccy/linuxwasm2go/p134.Fn2533
func Fn2533(*base.Module, int32) int32
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2710 github.com/goccy/linuxwasm2go/p130.Fn2710
func Fn2710(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p126.Fn2741
func Fn2741(*base.Module, int64, int32) int32
//go:linkname Fn2754 github.com/goccy/linuxwasm2go/p104.Fn2754
func Fn2754(*base.Module, int64, int64)
//go:linkname Fn2765 github.com/goccy/linuxwasm2go/p79.Fn2765
func Fn2765(*base.Module, int64) int32
//go:linkname Fn2785 github.com/goccy/linuxwasm2go/p50.Fn2785
func Fn2785(*base.Module, int64, int32) int32
//go:linkname Fn2792 github.com/goccy/linuxwasm2go/p100.Fn2792
func Fn2792(*base.Module, int64) int32
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2863 github.com/goccy/linuxwasm2go/p89.Fn2863
func Fn2863(*base.Module, int64) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p83.Fn2866
func Fn2866(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn2872 github.com/goccy/linuxwasm2go/p73.Fn2872
func Fn2872(*base.Module, int64, int64) int64
//go:linkname Fn2879 github.com/goccy/linuxwasm2go/p114.Fn2879
func Fn2879(*base.Module, int64, int32, int32) int32
//go:linkname Fn2898 github.com/goccy/linuxwasm2go/p92.Fn2898
func Fn2898(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3129 github.com/goccy/linuxwasm2go/p126.Fn3129
func Fn3129(*base.Module, int64, int32, int32)
//go:linkname Fn3141 github.com/goccy/linuxwasm2go/p42.Fn3141
func Fn3141(*base.Module, int32, int64, int32)
//go:linkname Fn3182 github.com/goccy/linuxwasm2go/p128.Fn3182
func Fn3182(*base.Module, int64, int64) int64
//go:linkname Fn3323 github.com/goccy/linuxwasm2go/p85.Fn3323
func Fn3323(*base.Module, int64, int64, int32)
//go:linkname Fn3324 github.com/goccy/linuxwasm2go/p120.Fn3324
func Fn3324(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3403 github.com/goccy/linuxwasm2go/p103.Fn3403
func Fn3403(*base.Module, int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p63.Fn3407
func Fn3407(*base.Module, int64)
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p41.Fn3420
func Fn3420(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn3421 github.com/goccy/linuxwasm2go/p74.Fn3421
func Fn3421(*base.Module, int32, int32, int32, int64, int32, int64) int64
//go:linkname Fn3444 github.com/goccy/linuxwasm2go/p75.Fn3444
func Fn3444(*base.Module, int64, int32) int32
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3606 github.com/goccy/linuxwasm2go/p36.Fn3606
func Fn3606(*base.Module, int64, int64) int32
//go:linkname Fn3618 github.com/goccy/linuxwasm2go/p131.Fn3618
func Fn3618(*base.Module, int64)
//go:linkname Fn3621 github.com/goccy/linuxwasm2go/p109.Fn3621
func Fn3621(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3622 github.com/goccy/linuxwasm2go/p127.Fn3622
func Fn3622(*base.Module, int64)
//go:linkname Fn3637 github.com/goccy/linuxwasm2go/p43.Fn3637
func Fn3637(*base.Module, int64) int32
//go:linkname Fn3643 github.com/goccy/linuxwasm2go/p87.Fn3643
func Fn3643(*base.Module, int64, int64, int32) int32
//go:linkname Fn3645 github.com/goccy/linuxwasm2go/p101.Fn3645
func Fn3645(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3747 github.com/goccy/linuxwasm2go/p97.Fn3747
func Fn3747(*base.Module) int64
//go:linkname Fn3750 github.com/goccy/linuxwasm2go/p112.Fn3750
func Fn3750(*base.Module, int64, int32, int32) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3781 github.com/goccy/linuxwasm2go/p105.Fn3781
func Fn3781(*base.Module, int64, int64)
//go:linkname Fn3782 github.com/goccy/linuxwasm2go/p124.Fn3782
func Fn3782(*base.Module, int64)
//go:linkname Fn3796 github.com/goccy/linuxwasm2go/p133.Fn3796
func Fn3796(*base.Module, int64)
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4047 github.com/goccy/linuxwasm2go/p108.Fn4047
func Fn4047(*base.Module, int64) int32
//go:linkname Fn4094 github.com/goccy/linuxwasm2go/p132.Fn4094
func Fn4094(*base.Module, int64, int64)
//go:linkname Fn4206 github.com/goccy/linuxwasm2go/p111.Fn4206
func Fn4206(*base.Module, int64) int32
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4439 github.com/goccy/linuxwasm2go/p116.Fn4439
func Fn4439(*base.Module, int64, int32) int32
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p89.Fn4442
func Fn4442(*base.Module, int64, int32) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4541 github.com/goccy/linuxwasm2go/p122.Fn4541
func Fn4541(*base.Module, int64) int64
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4547 github.com/goccy/linuxwasm2go/p90.Fn4547
func Fn4547(*base.Module, int64, int64, int32) int64
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4564 github.com/goccy/linuxwasm2go/p75.Fn4564
func Fn4564(*base.Module, int64, int64, int32) int64
//go:linkname Fn4584 github.com/goccy/linuxwasm2go/p103.Fn4584
func Fn4584(*base.Module, int64, int64)
//go:linkname Fn4820 github.com/goccy/linuxwasm2go/p135.Fn4820
func Fn4820(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4888 github.com/goccy/linuxwasm2go/p138.Fn4888
func Fn4888(*base.Module, int64, int32) int64
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p98.Fn4890
func Fn4890(*base.Module, int64)
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn5612 github.com/goccy/linuxwasm2go/p136.Fn5612
func Fn5612(*base.Module, int64) int32
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5717 github.com/goccy/linuxwasm2go/p136.Fn5717
func Fn5717(*base.Module, int64)
//go:linkname Fn5718 github.com/goccy/linuxwasm2go/p131.Fn5718
func Fn5718(*base.Module, int64, int64, int64)
//go:linkname Fn5719 github.com/goccy/linuxwasm2go/p137.Fn5719
func Fn5719(*base.Module, int64)
//go:linkname Fn5898 github.com/goccy/linuxwasm2go/p74.Fn5898
func Fn5898(*base.Module, int64, int64) int64
//go:linkname Fn5900 github.com/goccy/linuxwasm2go/p66.Fn5900
func Fn5900(*base.Module, int64, int64, int64) int64
//go:linkname Fn5918 github.com/goccy/linuxwasm2go/p114.Fn5918
func Fn5918(*base.Module, int64, int64) int32
//go:linkname Fn5921 github.com/goccy/linuxwasm2go/p98.Fn5921
func Fn5921(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5922 github.com/goccy/linuxwasm2go/p89.Fn5922
func Fn5922(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5923 github.com/goccy/linuxwasm2go/p102.Fn5923
func Fn5923(*base.Module, int64)
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p128.Fn5924
func Fn5924(*base.Module, int64)
//go:linkname Fn5929 github.com/goccy/linuxwasm2go/p120.Fn5929
func Fn5929(*base.Module, int64) int64
//go:linkname Fn5937 github.com/goccy/linuxwasm2go/p127.Fn5937
func Fn5937(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn5940 github.com/goccy/linuxwasm2go/p109.Fn5940
func Fn5940(*base.Module, int64, int64, int32) int64
//go:linkname Fn5948 github.com/goccy/linuxwasm2go/p134.Fn5948
func Fn5948(*base.Module, int64)
//go:linkname Fn5949 github.com/goccy/linuxwasm2go/p114.Fn5949
func Fn5949(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5951 github.com/goccy/linuxwasm2go/p59.Fn5951
func Fn5951(*base.Module, int64, int64, int64) int32
//go:linkname Fn5952 github.com/goccy/linuxwasm2go/p120.Fn5952
func Fn5952(*base.Module, int64)
//go:linkname Fn7657 github.com/goccy/linuxwasm2go/p133.Fn7657
func Fn7657(*base.Module, int64)
//go:linkname Fn7816 github.com/goccy/linuxwasm2go/p128.Fn7816
func Fn7816(*base.Module, int64)
//go:linkname Fn7823 github.com/goccy/linuxwasm2go/p100.Fn7823
func Fn7823(*base.Module, int64) int32
//go:linkname Fn7831 github.com/goccy/linuxwasm2go/p137.Fn7831
func Fn7831(*base.Module)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8696 github.com/goccy/linuxwasm2go/p61.Fn8696
func Fn8696(*base.Module, int64, int64) int64
//go:linkname Fn8697 github.com/goccy/linuxwasm2go/p58.Fn8697
func Fn8697(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8698 github.com/goccy/linuxwasm2go/p131.Fn8698
func Fn8698(*base.Module, int64, int64)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p128.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p129.Fn8700
func Fn8700(*base.Module, int64, int64)
//go:linkname Fn8701 github.com/goccy/linuxwasm2go/p126.Fn8701
func Fn8701(*base.Module, int64, int64)
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p79.Fn8747
func Fn8747(*base.Module, int64, int64) int32
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8763 github.com/goccy/linuxwasm2go/p126.Fn8763
func Fn8763(*base.Module, int64, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8898 github.com/goccy/linuxwasm2go/p117.Fn8898
func Fn8898(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn9050 github.com/goccy/linuxwasm2go/p138.Fn9050
func Fn9050(*base.Module, int64) int64
//go:linkname Fn9051 github.com/goccy/linuxwasm2go/p137.Fn9051
func Fn9051(*base.Module, int64) int64
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p58.Fn9055
func Fn9055(*base.Module, int64, int32)
//go:linkname Fn9060 github.com/goccy/linuxwasm2go/p132.Fn9060
func Fn9060(*base.Module, int64)
//go:linkname Fn9062 github.com/goccy/linuxwasm2go/p129.Fn9062
func Fn9062(*base.Module, int64)
//go:linkname Fn9076 github.com/goccy/linuxwasm2go/p104.Fn9076
func Fn9076(*base.Module, int64, int64, int32) int32
//go:linkname Fn9106 github.com/goccy/linuxwasm2go/p88.Fn9106
func Fn9106(*base.Module, int64) int64
//go:linkname Fn9115 github.com/goccy/linuxwasm2go/p123.Fn9115
func Fn9115(*base.Module, int64, int32, int32) int32
//go:linkname Fn9116 github.com/goccy/linuxwasm2go/p102.Fn9116
func Fn9116(*base.Module, int64, int32, int32)
//go:linkname Fn9119 github.com/goccy/linuxwasm2go/p88.Fn9119
func Fn9119(*base.Module, int64, int32)
//go:linkname Fn9120 github.com/goccy/linuxwasm2go/p104.Fn9120
func Fn9120(*base.Module, int64, int32, int32)
//go:linkname Fn9121 github.com/goccy/linuxwasm2go/p130.Fn9121
func Fn9121(*base.Module, int64)
//go:linkname Fn9127 github.com/goccy/linuxwasm2go/p116.Fn9127
func Fn9127(*base.Module, int64, int64)
//go:linkname Fn9139 github.com/goccy/linuxwasm2go/p91.Fn9139
func Fn9139(*base.Module, int64) int64
//go:linkname Fn9146 github.com/goccy/linuxwasm2go/p123.Fn9146
func Fn9146(*base.Module, int64, int32) int32
//go:linkname Fn9152 github.com/goccy/linuxwasm2go/p119.Fn9152
func Fn9152(*base.Module, int64, int64)
//go:linkname Fn9175 github.com/goccy/linuxwasm2go/p93.Fn9175
func Fn9175(*base.Module, int64)
//go:linkname Fn9177 github.com/goccy/linuxwasm2go/p89.Fn9177
func Fn9177(*base.Module, int64, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p135.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9184 github.com/goccy/linuxwasm2go/p121.Fn9184
func Fn9184(*base.Module, int64, int32) int32
//go:linkname Fn9189 github.com/goccy/linuxwasm2go/p85.Fn9189
func Fn9189(*base.Module, int32)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9650 github.com/goccy/linuxwasm2go/p99.Fn9650
func Fn9650(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn12179 github.com/goccy/linuxwasm2go/p114.Fn12179
func Fn12179(*base.Module, int64, int64) int32
//go:linkname Fn12180 github.com/goccy/linuxwasm2go/p104.Fn12180
func Fn12180(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12182 github.com/goccy/linuxwasm2go/p135.Fn12182
func Fn12182(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn14072 github.com/goccy/linuxwasm2go/p90.Fn14072
func Fn14072(*base.Module, int64, int64, int64) int32
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p114.Fn14105
func Fn14105(*base.Module, int64, int64, int64)
//go:linkname Fn14169 github.com/goccy/linuxwasm2go/p77.Fn14169
func Fn14169(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn14205 github.com/goccy/linuxwasm2go/p77.Fn14205
func Fn14205(*base.Module, int64)
//go:linkname Fn14335 github.com/goccy/linuxwasm2go/p92.Fn14335
func Fn14335(*base.Module, int64, int64)
//go:linkname Fn14485 github.com/goccy/linuxwasm2go/p114.Fn14485
func Fn14485(*base.Module, int64, int32, int32) int32
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p127.Fn14624
func Fn14624(*base.Module, int64)
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p104.Fn14627
func Fn14627(*base.Module, int64)
//go:linkname Fn14628 github.com/goccy/linuxwasm2go/p81.Fn14628
func Fn14628(*base.Module, int32, int32, int64, int32, int32, int64, int32)
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p73.Fn14631
func Fn14631(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn14640 github.com/goccy/linuxwasm2go/p79.Fn14640
func Fn14640(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn14641 github.com/goccy/linuxwasm2go/p84.Fn14641
func Fn14641(*base.Module, int64, int64, int64)
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14662 github.com/goccy/linuxwasm2go/p132.Fn14662
func Fn14662(*base.Module, int64, int32, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17924 github.com/goccy/linuxwasm2go/p34.Fn17924
func Fn17924(*base.Module, int64, int32)
