//go:build !(linux || darwin) || !arm64 && !amd64

package p81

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
//go:linkname Fn171 github.com/goccy/linuxwasm2go/p104.Fn171
func Fn171(*base.Module, int64, int64)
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
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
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
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn536 github.com/goccy/linuxwasm2go/p135.Fn536
func Fn536(*base.Module, int64, int64, int32) int32
//go:linkname Fn569 github.com/goccy/linuxwasm2go/p84.Fn569
func Fn569(*base.Module, int32, int64, int64, int32, int32) int32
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
//go:linkname Fn740 github.com/goccy/linuxwasm2go/p102.Fn740
func Fn740(*base.Module, int64, int64, int64) int32
//go:linkname Fn741 github.com/goccy/linuxwasm2go/p77.Fn741
func Fn741(*base.Module, int64)
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn784 github.com/goccy/linuxwasm2go/p96.Fn784
func Fn784(*base.Module, int64) int64
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn848 github.com/goccy/linuxwasm2go/p136.Fn848
func Fn848(*base.Module, int64, int32) int64
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p133.Fn856
func Fn856(*base.Module, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn918 github.com/goccy/linuxwasm2go/p70.Fn918
func Fn918(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p103.Fn1070
func Fn1070(*base.Module, int64, int32) int64
//go:linkname Fn1072 github.com/goccy/linuxwasm2go/p135.Fn1072
func Fn1072(*base.Module)
//go:linkname Fn1084 github.com/goccy/linuxwasm2go/p120.Fn1084
func Fn1084(*base.Module, int64, int64)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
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
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1525 github.com/goccy/linuxwasm2go/p127.Fn1525
func Fn1525(*base.Module, int64) int32
//go:linkname Fn1526 github.com/goccy/linuxwasm2go/p118.Fn1526
func Fn1526(*base.Module, int64, int32, int32)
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
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1590 github.com/goccy/linuxwasm2go/p46.Fn1590
func Fn1590(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1661 github.com/goccy/linuxwasm2go/p131.Fn1661
func Fn1661(*base.Module, int32, int64, int32, int32) int64
//go:linkname Fn1662 github.com/goccy/linuxwasm2go/p136.Fn1662
func Fn1662(*base.Module, int64, int64, int32)
//go:linkname Fn1674 github.com/goccy/linuxwasm2go/p103.Fn1674
func Fn1674(*base.Module, int64, int64) int32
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
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1922 github.com/goccy/linuxwasm2go/p128.Fn1922
func Fn1922(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p136.Fn1926
func Fn1926(*base.Module, int64)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2161 github.com/goccy/linuxwasm2go/p118.Fn2161
func Fn2161(*base.Module, int64, int64)
//go:linkname Fn2169 github.com/goccy/linuxwasm2go/p128.Fn2169
func Fn2169(*base.Module, int64, int64, int32, int64)
//go:linkname Fn2170 github.com/goccy/linuxwasm2go/p115.Fn2170
func Fn2170(*base.Module, int64, int64) int32
//go:linkname Fn2193 github.com/goccy/linuxwasm2go/p137.Fn2193
func Fn2193(*base.Module)
//go:linkname Fn2344 github.com/goccy/linuxwasm2go/p130.Fn2344
func Fn2344(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2713 github.com/goccy/linuxwasm2go/p138.Fn2713
func Fn2713(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2718 github.com/goccy/linuxwasm2go/p138.Fn2718
func Fn2718(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2785 github.com/goccy/linuxwasm2go/p50.Fn2785
func Fn2785(*base.Module, int64, int32) int32
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2889 github.com/goccy/linuxwasm2go/p93.Fn2889
func Fn2889(*base.Module, int32) int64
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3182 github.com/goccy/linuxwasm2go/p128.Fn3182
func Fn3182(*base.Module, int64, int64) int64
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p99.Fn3300
func Fn3300(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3326 github.com/goccy/linuxwasm2go/p117.Fn3326
func Fn3326(*base.Module, int64) int32
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p72.Fn3398
func Fn3398(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3484 github.com/goccy/linuxwasm2go/p80.Fn3484
func Fn3484(*base.Module, int64, int64, int32) int64
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p58.Fn3486
func Fn3486(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p87.Fn3507
func Fn3507(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3760 github.com/goccy/linuxwasm2go/p105.Fn3760
func Fn3760(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3850 github.com/goccy/linuxwasm2go/p90.Fn3850
func Fn3850(*base.Module, int64)
//go:linkname Fn3893 github.com/goccy/linuxwasm2go/p95.Fn3893
func Fn3893(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3963 github.com/goccy/linuxwasm2go/p100.Fn3963
func Fn3963(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4286 github.com/goccy/linuxwasm2go/p38.Fn4286
func Fn4286(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4338 github.com/goccy/linuxwasm2go/p127.Fn4338
func Fn4338(*base.Module, int64) int64
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4928 github.com/goccy/linuxwasm2go/p94.Fn4928
func Fn4928(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5037 github.com/goccy/linuxwasm2go/p133.Fn5037
func Fn5037(*base.Module, int64) int32
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5080 github.com/goccy/linuxwasm2go/p133.Fn5080
func Fn5080(*base.Module, int64)
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p83.Fn5083
func Fn5083(*base.Module, int64)
//go:linkname Fn5300 github.com/goccy/linuxwasm2go/p88.Fn5300
func Fn5300(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn5409 github.com/goccy/linuxwasm2go/p95.Fn5409
func Fn5409(*base.Module, int64, int64) int32
//go:linkname Fn5426 github.com/goccy/linuxwasm2go/p48.Fn5426
func Fn5426(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5427 github.com/goccy/linuxwasm2go/p100.Fn5427
func Fn5427(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5785 github.com/goccy/linuxwasm2go/p75.Fn5785
func Fn5785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn6002 github.com/goccy/linuxwasm2go/p87.Fn6002
func Fn6002(*base.Module, int64, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn6043 github.com/goccy/linuxwasm2go/p97.Fn6043
func Fn6043(*base.Module, int64, int32, int32, int64, int32)
//go:linkname Fn6195 github.com/goccy/linuxwasm2go/p89.Fn6195
func Fn6195(*base.Module, int64, int32, int32) int32
//go:linkname Fn6196 github.com/goccy/linuxwasm2go/p63.Fn6196
func Fn6196(*base.Module, int64, int64, int32) int32
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p126.Fn6311
func Fn6311(*base.Module, int64, int32, int64) int32
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6832 github.com/goccy/linuxwasm2go/p93.Fn6832
func Fn6832(*base.Module, int64, int32, int32) int32
//go:linkname Fn6834 github.com/goccy/linuxwasm2go/p83.Fn6834
func Fn6834(*base.Module, int64, int64) int32
//go:linkname Fn6849 github.com/goccy/linuxwasm2go/p137.Fn6849
func Fn6849(*base.Module, int64, int32) int32
//go:linkname Fn6874 github.com/goccy/linuxwasm2go/p95.Fn6874
func Fn6874(*base.Module, int64, int32) int32
//go:linkname Fn6929 github.com/goccy/linuxwasm2go/p119.Fn6929
func Fn6929(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p37.Fn7423
func Fn7423(*base.Module, int64, int32) int32
//go:linkname Fn7662 github.com/goccy/linuxwasm2go/p137.Fn7662
func Fn7662(*base.Module, int64, int64)
//go:linkname Fn7665 github.com/goccy/linuxwasm2go/p123.Fn7665
func Fn7665(*base.Module, int64, int64, int32) int32
//go:linkname Fn7666 github.com/goccy/linuxwasm2go/p128.Fn7666
func Fn7666(*base.Module, int64, int64)
//go:linkname Fn7667 github.com/goccy/linuxwasm2go/p137.Fn7667
func Fn7667(*base.Module, int64, int32) int64
//go:linkname Fn7668 github.com/goccy/linuxwasm2go/p135.Fn7668
func Fn7668(*base.Module, int64, int32) int64
//go:linkname Fn7670 github.com/goccy/linuxwasm2go/p131.Fn7670
func Fn7670(*base.Module, int64, int64) int32
//go:linkname Fn7671 github.com/goccy/linuxwasm2go/p130.Fn7671
func Fn7671(*base.Module, int64, int64, int32) int64
//go:linkname Fn7733 github.com/goccy/linuxwasm2go/p119.Fn7733
func Fn7733(*base.Module, int64, int64)
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p100.Fn7746
func Fn7746(*base.Module, int64, int32, int32) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8009 github.com/goccy/linuxwasm2go/p134.Fn8009
func Fn8009(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn8018 github.com/goccy/linuxwasm2go/p135.Fn8018
func Fn8018(*base.Module, int64, int32) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8657 github.com/goccy/linuxwasm2go/p135.Fn8657
func Fn8657(*base.Module, int64) int32
//go:linkname Fn8697 github.com/goccy/linuxwasm2go/p58.Fn8697
func Fn8697(*base.Module, int64, int64, int64, int64) int64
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
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p122.Fn8722
func Fn8722(*base.Module, int64, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8790 github.com/goccy/linuxwasm2go/p13.Fn8790
func Fn8790(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8908 github.com/goccy/linuxwasm2go/p137.Fn8908
func Fn8908(*base.Module, int64, int32, int64, int32, int64, int32, int64) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p51.Fn8919
func Fn8919(*base.Module, int64, int32, int32) int32
//go:linkname Fn9182 github.com/goccy/linuxwasm2go/p115.Fn9182
func Fn9182(*base.Module, int64, int32, int32)
//go:linkname Fn9373 github.com/goccy/linuxwasm2go/p104.Fn9373
func Fn9373(*base.Module) int32
//go:linkname Fn9388 github.com/goccy/linuxwasm2go/p91.Fn9388
func Fn9388(*base.Module, int32, int32, int32)
//go:linkname Fn9577 github.com/goccy/linuxwasm2go/p118.Fn9577
func Fn9577(*base.Module, int64, int64, int64) int32
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9618 github.com/goccy/linuxwasm2go/p82.Fn9618
func Fn9618(*base.Module, int64)
//go:linkname Fn9622 github.com/goccy/linuxwasm2go/p90.Fn9622
func Fn9622(*base.Module, int64, int64, int64) int32
//go:linkname Fn9689 github.com/goccy/linuxwasm2go/p137.Fn9689
func Fn9689(*base.Module, int64)
//go:linkname Fn9801 github.com/goccy/linuxwasm2go/p136.Fn9801
func Fn9801(*base.Module, int64, int64, int64) int32
//go:linkname Fn9802 github.com/goccy/linuxwasm2go/p136.Fn9802
func Fn9802(*base.Module, int64, int64)
//go:linkname Fn9924 github.com/goccy/linuxwasm2go/p137.Fn9924
func Fn9924(*base.Module) int64
//go:linkname Fn9925 github.com/goccy/linuxwasm2go/p130.Fn9925
func Fn9925(*base.Module, int64, int64)
//go:linkname Fn9928 github.com/goccy/linuxwasm2go/p133.Fn9928
func Fn9928(*base.Module, int64)
//go:linkname Fn9952 github.com/goccy/linuxwasm2go/p133.Fn9952
func Fn9952(*base.Module, int64)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn9954 github.com/goccy/linuxwasm2go/p122.Fn9954
func Fn9954(*base.Module, int64, int64)
//go:linkname Fn9967 github.com/goccy/linuxwasm2go/p125.Fn9967
func Fn9967(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn9979 github.com/goccy/linuxwasm2go/p134.Fn9979
func Fn9979(*base.Module, int64)
//go:linkname Fn9984 github.com/goccy/linuxwasm2go/p50.Fn9984
func Fn9984(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10478 github.com/goccy/linuxwasm2go/p132.Fn10478
func Fn10478(*base.Module, int64)
//go:linkname Fn10784 github.com/goccy/linuxwasm2go/p133.Fn10784
func Fn10784(*base.Module, int64, int32) int32
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn11110 github.com/goccy/linuxwasm2go/p84.Fn11110
func Fn11110(*base.Module, int64, int64) int32
//go:linkname Fn11140 github.com/goccy/linuxwasm2go/p71.Fn11140
func Fn11140(*base.Module, int64, int32, int32, int32)
//go:linkname Fn11141 github.com/goccy/linuxwasm2go/p114.Fn11141
func Fn11141(*base.Module, int64, int64, int32)
//go:linkname Fn11147 github.com/goccy/linuxwasm2go/p104.Fn11147
func Fn11147(*base.Module, int64, int32)
//go:linkname Fn11213 github.com/goccy/linuxwasm2go/p135.Fn11213
func Fn11213(*base.Module, int64)
//go:linkname Fn11270 github.com/goccy/linuxwasm2go/p98.Fn11270
func Fn11270(*base.Module, int64, int32) int32
//go:linkname Fn11943 github.com/goccy/linuxwasm2go/p71.Fn11943
func Fn11943(*base.Module, int64, int32, int64) int64
//go:linkname Fn11944 github.com/goccy/linuxwasm2go/p117.Fn11944
func Fn11944(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11982 github.com/goccy/linuxwasm2go/p42.Fn11982
func Fn11982(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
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
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12083 github.com/goccy/linuxwasm2go/p100.Fn12083
func Fn12083(*base.Module, int64, int32) int64
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12328 github.com/goccy/linuxwasm2go/p67.Fn12328
func Fn12328(*base.Module, int64, int64)
//go:linkname Fn12333 github.com/goccy/linuxwasm2go/p118.Fn12333
func Fn12333(*base.Module, int64, int32, int32) int32
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p116.Fn12335
func Fn12335(*base.Module, int64, int32, int32) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12402 github.com/goccy/linuxwasm2go/p125.Fn12402
func Fn12402(*base.Module, int64)
//go:linkname Fn12404 github.com/goccy/linuxwasm2go/p135.Fn12404
func Fn12404(*base.Module, int64, int64) int32
//go:linkname Fn12412 github.com/goccy/linuxwasm2go/p137.Fn12412
func Fn12412(*base.Module, int64)
//go:linkname Fn12413 github.com/goccy/linuxwasm2go/p122.Fn12413
func Fn12413(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12429 github.com/goccy/linuxwasm2go/p118.Fn12429
func Fn12429(*base.Module, int64) int32
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12437 github.com/goccy/linuxwasm2go/p113.Fn12437
func Fn12437(*base.Module, int64, int64, int64) int64
//go:linkname Fn12448 github.com/goccy/linuxwasm2go/p138.Fn12448
func Fn12448(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12505 github.com/goccy/linuxwasm2go/p84.Fn12505
func Fn12505(*base.Module, int64, int32) int64
//go:linkname Fn12509 github.com/goccy/linuxwasm2go/p121.Fn12509
func Fn12509(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12775 github.com/goccy/linuxwasm2go/p16.Fn12775
func Fn12775(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn13101 github.com/goccy/linuxwasm2go/p94.Fn13101
func Fn13101(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13102 github.com/goccy/linuxwasm2go/p131.Fn13102
func Fn13102(*base.Module, int64, int64) int32
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13111 github.com/goccy/linuxwasm2go/p120.Fn13111
func Fn13111(*base.Module, int64, int32, int32, int32)
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p100.Fn13118
func Fn13118(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13124 github.com/goccy/linuxwasm2go/p130.Fn13124
func Fn13124(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn13151 github.com/goccy/linuxwasm2go/p71.Fn13151
func Fn13151(*base.Module, int64) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13991 github.com/goccy/linuxwasm2go/p73.Fn13991
func Fn13991(*base.Module, int64, int64) int64
//go:linkname Fn14016 github.com/goccy/linuxwasm2go/p79.Fn14016
func Fn14016(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14036 github.com/goccy/linuxwasm2go/p133.Fn14036
func Fn14036(*base.Module, int64, int64, int64, int64, int32, int32, int64, int64, int32) int32
//go:linkname Fn14040 github.com/goccy/linuxwasm2go/p126.Fn14040
func Fn14040(*base.Module, int64, int64) int32
//go:linkname Fn14041 github.com/goccy/linuxwasm2go/p127.Fn14041
func Fn14041(*base.Module, int64)
//go:linkname Fn14600 github.com/goccy/linuxwasm2go/p107.Fn14600
func Fn14600(*base.Module, int64, int32) int64
//go:linkname Fn14606 github.com/goccy/linuxwasm2go/p95.Fn14606
func Fn14606(*base.Module, int64) int32
//go:linkname Fn14629 github.com/goccy/linuxwasm2go/p69.Fn14629
func Fn14629(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn14638 github.com/goccy/linuxwasm2go/p35.Fn14638
func Fn14638(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14652 github.com/goccy/linuxwasm2go/p138.Fn14652
func Fn14652(*base.Module, int64)
//go:linkname Fn14972 github.com/goccy/linuxwasm2go/p120.Fn14972
func Fn14972(*base.Module, int64, int64, int64)
//go:linkname Fn14973 github.com/goccy/linuxwasm2go/p91.Fn14973
func Fn14973(*base.Module, int64, int64)
//go:linkname Fn14983 github.com/goccy/linuxwasm2go/p129.Fn14983
func Fn14983(*base.Module, int64, int64, int32)
//go:linkname Fn15018 github.com/goccy/linuxwasm2go/p115.Fn15018
func Fn15018(*base.Module, int64, int32)
//go:linkname Fn15020 github.com/goccy/linuxwasm2go/p125.Fn15020
func Fn15020(*base.Module, int64)
//go:linkname Fn15026 github.com/goccy/linuxwasm2go/p84.Fn15026
func Fn15026(*base.Module, int64)
//go:linkname Fn15027 github.com/goccy/linuxwasm2go/p135.Fn15027
func Fn15027(*base.Module, int64)
//go:linkname Fn15028 github.com/goccy/linuxwasm2go/p118.Fn15028
func Fn15028(*base.Module, int64)
//go:linkname Fn15054 github.com/goccy/linuxwasm2go/p123.Fn15054
func Fn15054(*base.Module, int32, int64, int64)
//go:linkname Fn15057 github.com/goccy/linuxwasm2go/p138.Fn15057
func Fn15057(*base.Module, int32, int64)
//go:linkname Fn15220 github.com/goccy/linuxwasm2go/p127.Fn15220
func Fn15220(*base.Module, int64, int64) int64
//go:linkname Fn15221 github.com/goccy/linuxwasm2go/p123.Fn15221
func Fn15221(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn15224 github.com/goccy/linuxwasm2go/p97.Fn15224
func Fn15224(*base.Module, int64, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn15238 github.com/goccy/linuxwasm2go/p117.Fn15238
func Fn15238(*base.Module, int64, int32, int32, int64, int32, int64)
//go:linkname Fn15274 github.com/goccy/linuxwasm2go/p131.Fn15274
func Fn15274(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn15278 github.com/goccy/linuxwasm2go/p103.Fn15278
func Fn15278(*base.Module, int64, int64, int32)
//go:linkname Fn15335 github.com/goccy/linuxwasm2go/p108.Fn15335
func Fn15335(*base.Module, int64, int32)
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15774 github.com/goccy/linuxwasm2go/p119.Fn15774
func Fn15774(*base.Module, int64, int32)
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p101.Fn15778
func Fn15778(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p119.Fn15782
func Fn15782(*base.Module, int64, int32) int32
//go:linkname Fn15783 github.com/goccy/linuxwasm2go/p126.Fn15783
func Fn15783(*base.Module, int64)
//go:linkname Fn15796 github.com/goccy/linuxwasm2go/p90.Fn15796
func Fn15796(*base.Module, int64) int64
//go:linkname Fn15802 github.com/goccy/linuxwasm2go/p69.Fn15802
func Fn15802(*base.Module, int64)
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p125.Fn15803
func Fn15803(*base.Module, int64)
//go:linkname Fn15809 github.com/goccy/linuxwasm2go/p106.Fn15809
func Fn15809(*base.Module, int64, int64) int64
//go:linkname Fn15827 github.com/goccy/linuxwasm2go/p106.Fn15827
func Fn15827(*base.Module, int64, int32)
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p86.Fn15871
func Fn15871(*base.Module, int64, int32) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15955 github.com/goccy/linuxwasm2go/p126.Fn15955
func Fn15955(*base.Module, int64, int64) int32
//go:linkname Fn16020 github.com/goccy/linuxwasm2go/p93.Fn16020
func Fn16020(*base.Module, int64, int64) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16292 github.com/goccy/linuxwasm2go/p108.Fn16292
func Fn16292(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16374 github.com/goccy/linuxwasm2go/p132.Fn16374
func Fn16374(*base.Module, int64, int64) int32
//go:linkname Fn16375 github.com/goccy/linuxwasm2go/p100.Fn16375
func Fn16375(*base.Module, int64, int64, int64)
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16436 github.com/goccy/linuxwasm2go/p59.Fn16436
func Fn16436(*base.Module, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16578 github.com/goccy/linuxwasm2go/p71.Fn16578
func Fn16578(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
