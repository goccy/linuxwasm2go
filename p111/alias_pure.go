//go:build !(linux || darwin) || !arm64 && !amd64

package p111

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
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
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
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn543 github.com/goccy/linuxwasm2go/p112.Fn543
func Fn543(*base.Module, int64, int32) int32
//go:linkname Fn603 github.com/goccy/linuxwasm2go/p6.Fn603
func Fn603(*base.Module, int64, int64)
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
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn957 github.com/goccy/linuxwasm2go/p137.Fn957
func Fn957(*base.Module, int64)
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p130.Fn1030
func Fn1030(*base.Module, int64, int32)
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p133.Fn1033
func Fn1033(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1062 github.com/goccy/linuxwasm2go/p132.Fn1062
func Fn1062(*base.Module, int64, int64, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1195 github.com/goccy/linuxwasm2go/p108.Fn1195
func Fn1195(*base.Module, int64, int64) int32
//go:linkname Fn1252 github.com/goccy/linuxwasm2go/p101.Fn1252
func Fn1252(*base.Module, int64, int32) int32
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p134.Fn1383
func Fn1383(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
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
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p133.Fn1873
func Fn1873(*base.Module, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1922 github.com/goccy/linuxwasm2go/p128.Fn1922
func Fn1922(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p136.Fn1926
func Fn1926(*base.Module, int64)
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1929 github.com/goccy/linuxwasm2go/p132.Fn1929
func Fn1929(*base.Module, int64) int32
//go:linkname Fn1931 github.com/goccy/linuxwasm2go/p133.Fn1931
func Fn1931(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2157 github.com/goccy/linuxwasm2go/p98.Fn2157
func Fn2157(*base.Module, int64, int32, int64, int64)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2272 github.com/goccy/linuxwasm2go/p76.Fn2272
func Fn2272(*base.Module, int32)
//go:linkname Fn2273 github.com/goccy/linuxwasm2go/p135.Fn2273
func Fn2273(*base.Module, int32, int64)
//go:linkname Fn2311 github.com/goccy/linuxwasm2go/p138.Fn2311
func Fn2311(*base.Module, int64, int64) int32
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2691 github.com/goccy/linuxwasm2go/p132.Fn2691
func Fn2691(*base.Module, int64) int32
//go:linkname Fn2693 github.com/goccy/linuxwasm2go/p132.Fn2693
func Fn2693(*base.Module, int64) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2700 github.com/goccy/linuxwasm2go/p112.Fn2700
func Fn2700(*base.Module, int64, int64, int64) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2702 github.com/goccy/linuxwasm2go/p138.Fn2702
func Fn2702(*base.Module, int64, int32)
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2719 github.com/goccy/linuxwasm2go/p73.Fn2719
func Fn2719(*base.Module, int64, int64, int64) int64
//go:linkname Fn2726 github.com/goccy/linuxwasm2go/p117.Fn2726
func Fn2726(*base.Module, int64, int64) int64
//go:linkname Fn2728 github.com/goccy/linuxwasm2go/p85.Fn2728
func Fn2728(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2839 github.com/goccy/linuxwasm2go/p138.Fn2839
func Fn2839(*base.Module)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2872 github.com/goccy/linuxwasm2go/p73.Fn2872
func Fn2872(*base.Module, int64, int64) int64
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2970 github.com/goccy/linuxwasm2go/p135.Fn2970
func Fn2970(*base.Module, int64, int32) int64
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p137.Fn2971
func Fn2971(*base.Module, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3180 github.com/goccy/linuxwasm2go/p54.Fn3180
func Fn3180(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p114.Fn3256
func Fn3256(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn3260 github.com/goccy/linuxwasm2go/p135.Fn3260
func Fn3260(*base.Module, int64, int64, int64) int64
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p138.Fn3271
func Fn3271(*base.Module, int64, int64)
//go:linkname Fn3349 github.com/goccy/linuxwasm2go/p101.Fn3349
func Fn3349(*base.Module, int64) int32
//go:linkname Fn3351 github.com/goccy/linuxwasm2go/p93.Fn3351
func Fn3351(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3364 github.com/goccy/linuxwasm2go/p86.Fn3364
func Fn3364(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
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
//go:linkname Fn3523 github.com/goccy/linuxwasm2go/p103.Fn3523
func Fn3523(*base.Module, int64)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p137.Fn3541
func Fn3541(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3548 github.com/goccy/linuxwasm2go/p125.Fn3548
func Fn3548(*base.Module, int64, int64) int32
//go:linkname Fn3550 github.com/goccy/linuxwasm2go/p87.Fn3550
func Fn3550(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3556 github.com/goccy/linuxwasm2go/p94.Fn3556
func Fn3556(*base.Module, int64, int64, int64) int32
//go:linkname Fn3740 github.com/goccy/linuxwasm2go/p61.Fn3740
func Fn3740(*base.Module, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3855 github.com/goccy/linuxwasm2go/p79.Fn3855
func Fn3855(*base.Module, int64, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p101.Fn4073
func Fn4073(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4077 github.com/goccy/linuxwasm2go/p110.Fn4077
func Fn4077(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn4162 github.com/goccy/linuxwasm2go/p131.Fn4162
func Fn4162(*base.Module, int64, int32) int64
//go:linkname Fn4165 github.com/goccy/linuxwasm2go/p117.Fn4165
func Fn4165(*base.Module, int64) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p84.Fn4176
func Fn4176(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4331 github.com/goccy/linuxwasm2go/p86.Fn4331
func Fn4331(*base.Module, int64) int64
//go:linkname Fn4334 github.com/goccy/linuxwasm2go/p116.Fn4334
func Fn4334(*base.Module, int64)
//go:linkname Fn4335 github.com/goccy/linuxwasm2go/p127.Fn4335
func Fn4335(*base.Module, int64, int64)
//go:linkname Fn4341 github.com/goccy/linuxwasm2go/p117.Fn4341
func Fn4341(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4353 github.com/goccy/linuxwasm2go/p120.Fn4353
func Fn4353(*base.Module, int64, int32)
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p98.Fn4370
func Fn4370(*base.Module, int64, int64)
//go:linkname Fn4373 github.com/goccy/linuxwasm2go/p102.Fn4373
func Fn4373(*base.Module, int64) int64
//go:linkname Fn4377 github.com/goccy/linuxwasm2go/p113.Fn4377
func Fn4377(*base.Module, int64, int64) int64
//go:linkname Fn4382 github.com/goccy/linuxwasm2go/p108.Fn4382
func Fn4382(*base.Module, int64)
//go:linkname Fn4409 github.com/goccy/linuxwasm2go/p125.Fn4409
func Fn4409(*base.Module, int64, int64)
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4425 github.com/goccy/linuxwasm2go/p124.Fn4425
func Fn4425(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn4428 github.com/goccy/linuxwasm2go/p123.Fn4428
func Fn4428(*base.Module, int64) int64
//go:linkname Fn4433 github.com/goccy/linuxwasm2go/p121.Fn4433
func Fn4433(*base.Module, int64, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4501 github.com/goccy/linuxwasm2go/p133.Fn4501
func Fn4501(*base.Module, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4622 github.com/goccy/linuxwasm2go/p75.Fn4622
func Fn4622(*base.Module, int64, int64) int64
//go:linkname Fn4637 github.com/goccy/linuxwasm2go/p136.Fn4637
func Fn4637(*base.Module, int64, int32)
//go:linkname Fn4641 github.com/goccy/linuxwasm2go/p138.Fn4641
func Fn4641(*base.Module, int64, int64, int64)
//go:linkname Fn4642 github.com/goccy/linuxwasm2go/p110.Fn4642
func Fn4642(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4772 github.com/goccy/linuxwasm2go/p91.Fn4772
func Fn4772(*base.Module, int64)
//go:linkname Fn4778 github.com/goccy/linuxwasm2go/p136.Fn4778
func Fn4778(*base.Module, int64, int32) int32
//go:linkname Fn4792 github.com/goccy/linuxwasm2go/p87.Fn4792
func Fn4792(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn4838 github.com/goccy/linuxwasm2go/p109.Fn4838
func Fn4838(*base.Module, int64, int64, int32) int64
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5071 github.com/goccy/linuxwasm2go/p133.Fn5071
func Fn5071(*base.Module, int64, int64)
//go:linkname Fn5075 github.com/goccy/linuxwasm2go/p101.Fn5075
func Fn5075(*base.Module, int64)
//go:linkname Fn5221 github.com/goccy/linuxwasm2go/p62.Fn5221
func Fn5221(*base.Module, int32) int64
//go:linkname Fn5230 github.com/goccy/linuxwasm2go/p102.Fn5230
func Fn5230(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn5265 github.com/goccy/linuxwasm2go/p116.Fn5265
func Fn5265(*base.Module, int64) int64
//go:linkname Fn5267 github.com/goccy/linuxwasm2go/p106.Fn5267
func Fn5267(*base.Module, int64)
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5341 github.com/goccy/linuxwasm2go/p67.Fn5341
func Fn5341(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn5345 github.com/goccy/linuxwasm2go/p118.Fn5345
func Fn5345(*base.Module, int64, int64, int64, int64, int32, int64) int64
//go:linkname Fn5374 github.com/goccy/linuxwasm2go/p100.Fn5374
func Fn5374(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5794 github.com/goccy/linuxwasm2go/p134.Fn5794
func Fn5794(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5796 github.com/goccy/linuxwasm2go/p104.Fn5796
func Fn5796(*base.Module, int64) int32
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5863 github.com/goccy/linuxwasm2go/p134.Fn5863
func Fn5863(*base.Module, int64, int64)
//go:linkname Fn5988 github.com/goccy/linuxwasm2go/p123.Fn5988
func Fn5988(*base.Module, int64) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn6013 github.com/goccy/linuxwasm2go/p134.Fn6013
func Fn6013(*base.Module, int64, int32) int32
//go:linkname Fn6083 github.com/goccy/linuxwasm2go/p137.Fn6083
func Fn6083(*base.Module, int64, int32) int32
//go:linkname Fn6102 github.com/goccy/linuxwasm2go/p79.Fn6102
func Fn6102(*base.Module, int64, int64, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6314 github.com/goccy/linuxwasm2go/p130.Fn6314
func Fn6314(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6400 github.com/goccy/linuxwasm2go/p84.Fn6400
func Fn6400(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6494 github.com/goccy/linuxwasm2go/p25.Fn6494
func Fn6494(*base.Module, int64)
//go:linkname Fn6633 github.com/goccy/linuxwasm2go/p100.Fn6633
func Fn6633(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6652 github.com/goccy/linuxwasm2go/p56.Fn6652
func Fn6652(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6685 github.com/goccy/linuxwasm2go/p118.Fn6685
func Fn6685(*base.Module, int64, int64)
//go:linkname Fn6687 github.com/goccy/linuxwasm2go/p124.Fn6687
func Fn6687(*base.Module, int64, int64) int64
//go:linkname Fn6688 github.com/goccy/linuxwasm2go/p66.Fn6688
func Fn6688(*base.Module, int64, int64) int32
//go:linkname Fn6720 github.com/goccy/linuxwasm2go/p118.Fn6720
func Fn6720(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn6721 github.com/goccy/linuxwasm2go/p122.Fn6721
func Fn6721(*base.Module, int64, int64, int32)
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p70.Fn6760
func Fn6760(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p137.Fn7019
func Fn7019(*base.Module, int64, int64, int64, int64)
//go:linkname Fn7061 github.com/goccy/linuxwasm2go/p73.Fn7061
func Fn7061(*base.Module, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn7078 github.com/goccy/linuxwasm2go/p100.Fn7078
func Fn7078(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn7108 github.com/goccy/linuxwasm2go/p51.Fn7108
func Fn7108(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7117 github.com/goccy/linuxwasm2go/p74.Fn7117
func Fn7117(*base.Module, int64, int64) int64
//go:linkname Fn7349 github.com/goccy/linuxwasm2go/p65.Fn7349
func Fn7349(*base.Module, int64, int64) int64
//go:linkname Fn7435 github.com/goccy/linuxwasm2go/p64.Fn7435
func Fn7435(*base.Module, int64, int64, int64) int64
//go:linkname Fn7468 github.com/goccy/linuxwasm2go/p104.Fn7468
func Fn7468(*base.Module, int64, int64, int64, int32)
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p91.Fn7478
func Fn7478(*base.Module, int64, int64, int64, int64, int32, int32) int64
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7976 github.com/goccy/linuxwasm2go/p135.Fn7976
func Fn7976(*base.Module, int64) int32
//go:linkname Fn7981 github.com/goccy/linuxwasm2go/p134.Fn7981
func Fn7981(*base.Module, int64) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn7998 github.com/goccy/linuxwasm2go/p135.Fn7998
func Fn7998(*base.Module, int64) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p134.Fn8022
func Fn8022(*base.Module, int64, int64)
//go:linkname Fn8174 github.com/goccy/linuxwasm2go/p22.Fn8174
func Fn8174(*base.Module, int64, int64, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8199 github.com/goccy/linuxwasm2go/p137.Fn8199
func Fn8199(*base.Module, int64) int32
//go:linkname Fn8230 github.com/goccy/linuxwasm2go/p53.Fn8230
func Fn8230(*base.Module, int64, int64) int64
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8456 github.com/goccy/linuxwasm2go/p117.Fn8456
func Fn8456(*base.Module, int64)
//go:linkname Fn8457 github.com/goccy/linuxwasm2go/p71.Fn8457
func Fn8457(*base.Module, int64, int32)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8657 github.com/goccy/linuxwasm2go/p135.Fn8657
func Fn8657(*base.Module, int64) int32
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8762 github.com/goccy/linuxwasm2go/p133.Fn8762
func Fn8762(*base.Module, int64) int32
//go:linkname Fn8763 github.com/goccy/linuxwasm2go/p126.Fn8763
func Fn8763(*base.Module, int64, int64) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8779 github.com/goccy/linuxwasm2go/p136.Fn8779
func Fn8779(*base.Module, int64, int32, int32) int64
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn9023 github.com/goccy/linuxwasm2go/p99.Fn9023
func Fn9023(*base.Module, int64) int32
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p137.Fn9024
func Fn9024(*base.Module, int64)
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p137.Fn9471
func Fn9471(*base.Module, int64, int64)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn11061 github.com/goccy/linuxwasm2go/p133.Fn11061
func Fn11061(*base.Module, int64, int64, int32)
//go:linkname Fn11110 github.com/goccy/linuxwasm2go/p84.Fn11110
func Fn11110(*base.Module, int64, int64) int32
//go:linkname Fn11451 github.com/goccy/linuxwasm2go/p53.Fn11451
func Fn11451(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn11474 github.com/goccy/linuxwasm2go/p106.Fn11474
func Fn11474(*base.Module, int64, int32)
//go:linkname Fn11629 github.com/goccy/linuxwasm2go/p129.Fn11629
func Fn11629(*base.Module, int64, int32)
//go:linkname Fn11689 github.com/goccy/linuxwasm2go/p68.Fn11689
func Fn11689(*base.Module, int64, int64) int32
//go:linkname Fn11700 github.com/goccy/linuxwasm2go/p89.Fn11700
func Fn11700(*base.Module, int64)
//go:linkname Fn11703 github.com/goccy/linuxwasm2go/p48.Fn11703
func Fn11703(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11978 github.com/goccy/linuxwasm2go/p29.Fn11978
func Fn11978(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11982 github.com/goccy/linuxwasm2go/p42.Fn11982
func Fn11982(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12015 github.com/goccy/linuxwasm2go/p138.Fn12015
func Fn12015(*base.Module, int64)
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p135.Fn12018
func Fn12018(*base.Module, int64, int64, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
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
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12087 github.com/goccy/linuxwasm2go/p135.Fn12087
func Fn12087(*base.Module, int64, int32) int64
//go:linkname Fn12139 github.com/goccy/linuxwasm2go/p117.Fn12139
func Fn12139(*base.Module, int64, int64, int32)
//go:linkname Fn12146 github.com/goccy/linuxwasm2go/p100.Fn12146
func Fn12146(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn12153 github.com/goccy/linuxwasm2go/p119.Fn12153
func Fn12153(*base.Module, int64, int64, int64) int32
//go:linkname Fn12250 github.com/goccy/linuxwasm2go/p121.Fn12250
func Fn12250(*base.Module, int64)
//go:linkname Fn12251 github.com/goccy/linuxwasm2go/p130.Fn12251
func Fn12251(*base.Module, int64)
//go:linkname Fn12252 github.com/goccy/linuxwasm2go/p132.Fn12252
func Fn12252(*base.Module, int64) int64
//go:linkname Fn12253 github.com/goccy/linuxwasm2go/p47.Fn12253
func Fn12253(*base.Module, int64) int32
//go:linkname Fn12260 github.com/goccy/linuxwasm2go/p134.Fn12260
func Fn12260(*base.Module, int64, int64) int32
//go:linkname Fn12264 github.com/goccy/linuxwasm2go/p79.Fn12264
func Fn12264(*base.Module, int64, int64, int64) int32
//go:linkname Fn12265 github.com/goccy/linuxwasm2go/p79.Fn12265
func Fn12265(*base.Module, int64, int32, int64) int32
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12510 github.com/goccy/linuxwasm2go/p109.Fn12510
func Fn12510(*base.Module, int64, int64) int64
//go:linkname Fn12511 github.com/goccy/linuxwasm2go/p58.Fn12511
func Fn12511(*base.Module, int64, int64, int32, int32, int32, int64, int64, int64, int64) int32
//go:linkname Fn12529 github.com/goccy/linuxwasm2go/p103.Fn12529
func Fn12529(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12559 github.com/goccy/linuxwasm2go/p100.Fn12559
func Fn12559(*base.Module, int64)
//go:linkname Fn12979 github.com/goccy/linuxwasm2go/p112.Fn12979
func Fn12979(*base.Module, int64, int64)
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13388 github.com/goccy/linuxwasm2go/p42.Fn13388
func Fn13388(*base.Module, int64, int64, int32) int32
//go:linkname Fn13502 github.com/goccy/linuxwasm2go/p97.Fn13502
func Fn13502(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn13939 github.com/goccy/linuxwasm2go/p138.Fn13939
func Fn13939(*base.Module, int64)
//go:linkname Fn14122 github.com/goccy/linuxwasm2go/p100.Fn14122
func Fn14122(*base.Module, int64, int32)
//go:linkname Fn14205 github.com/goccy/linuxwasm2go/p77.Fn14205
func Fn14205(*base.Module, int64)
//go:linkname Fn14650 github.com/goccy/linuxwasm2go/p74.Fn14650
func Fn14650(*base.Module, int64, int64, int32) int32
//go:linkname Fn14707 github.com/goccy/linuxwasm2go/p120.Fn14707
func Fn14707(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn14708 github.com/goccy/linuxwasm2go/p114.Fn14708
func Fn14708(*base.Module, int32, int64, int64)
//go:linkname Fn14709 github.com/goccy/linuxwasm2go/p60.Fn14709
func Fn14709(*base.Module, int64, int64, int64) int32
//go:linkname Fn14917 github.com/goccy/linuxwasm2go/p124.Fn14917
func Fn14917(*base.Module, int64, int64) int32
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15252 github.com/goccy/linuxwasm2go/p120.Fn15252
func Fn15252(*base.Module, int64)
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15337 github.com/goccy/linuxwasm2go/p133.Fn15337
func Fn15337(*base.Module, int64)
//go:linkname Fn15533 github.com/goccy/linuxwasm2go/p119.Fn15533
func Fn15533(*base.Module, int64)
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15825 github.com/goccy/linuxwasm2go/p81.Fn15825
func Fn15825(*base.Module, int64)
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p130.Fn15861
func Fn15861(*base.Module, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p135.Fn15898
func Fn15898(*base.Module, int64, int64)
//go:linkname Fn15902 github.com/goccy/linuxwasm2go/p134.Fn15902
func Fn15902(*base.Module, int64, int32, int32) int64
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15926 github.com/goccy/linuxwasm2go/p121.Fn15926
func Fn15926(*base.Module, int64, int64, int32) int32
//go:linkname Fn15929 github.com/goccy/linuxwasm2go/p98.Fn15929
func Fn15929(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15930 github.com/goccy/linuxwasm2go/p126.Fn15930
func Fn15930(*base.Module, int64, int32, int64) int32
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15994 github.com/goccy/linuxwasm2go/p133.Fn15994
func Fn15994(*base.Module, int64)
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16104 github.com/goccy/linuxwasm2go/p128.Fn16104
func Fn16104(*base.Module, int64) int64
//go:linkname Fn16108 github.com/goccy/linuxwasm2go/p125.Fn16108
func Fn16108(*base.Module, int64) int32
//go:linkname Fn16113 github.com/goccy/linuxwasm2go/p128.Fn16113
func Fn16113(*base.Module, int64) int64
//go:linkname Fn16121 github.com/goccy/linuxwasm2go/p133.Fn16121
func Fn16121(*base.Module, int64)
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16246 github.com/goccy/linuxwasm2go/p126.Fn16246
func Fn16246(*base.Module, int64, int64) int64
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16278 github.com/goccy/linuxwasm2go/p133.Fn16278
func Fn16278(*base.Module, int64)
//go:linkname Fn16279 github.com/goccy/linuxwasm2go/p122.Fn16279
func Fn16279(*base.Module, int64) int64
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16320 github.com/goccy/linuxwasm2go/p108.Fn16320
func Fn16320(*base.Module, int64) int64
//go:linkname Fn16321 github.com/goccy/linuxwasm2go/p99.Fn16321
func Fn16321(*base.Module, int64) int64
//go:linkname Fn16339 github.com/goccy/linuxwasm2go/p61.Fn16339
func Fn16339(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16409 github.com/goccy/linuxwasm2go/p89.Fn16409
func Fn16409(*base.Module, int64, int32, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16436 github.com/goccy/linuxwasm2go/p59.Fn16436
func Fn16436(*base.Module, int64, int64, int64) int32
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16457 github.com/goccy/linuxwasm2go/p91.Fn16457
func Fn16457(*base.Module, int64, int64, int32) int64
//go:linkname Fn16471 github.com/goccy/linuxwasm2go/p115.Fn16471
func Fn16471(*base.Module, int64)
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
