//go:build !(linux || darwin) || !arm64 && !amd64

package p84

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
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn363 github.com/goccy/linuxwasm2go/p109.Fn363
func Fn363(*base.Module, int64, int64)
//go:linkname Fn374 github.com/goccy/linuxwasm2go/p96.Fn374
func Fn374(*base.Module, int64)
//go:linkname Fn379 github.com/goccy/linuxwasm2go/p80.Fn379
func Fn379(*base.Module, int64, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p114.Fn555
func Fn555(*base.Module, int64)
//go:linkname Fn570 github.com/goccy/linuxwasm2go/p90.Fn570
func Fn570(*base.Module, int32, int64, int32) int32
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p89.Fn572
func Fn572(*base.Module, int32, int64, int32)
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
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn918 github.com/goccy/linuxwasm2go/p70.Fn918
func Fn918(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn954 github.com/goccy/linuxwasm2go/p137.Fn954
func Fn954(*base.Module, int64, int64) int64
//go:linkname Fn956 github.com/goccy/linuxwasm2go/p128.Fn956
func Fn956(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p127.Fn1029
func Fn1029(*base.Module, int64, int32, int32) int64
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p130.Fn1030
func Fn1030(*base.Module, int64, int32)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1375 github.com/goccy/linuxwasm2go/p114.Fn1375
func Fn1375(*base.Module, int64)
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p131.Fn1389
func Fn1389(*base.Module, int64, int64, int32)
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
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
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
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p118.Fn1987
func Fn1987(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2279 github.com/goccy/linuxwasm2go/p71.Fn2279
func Fn2279(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2321 github.com/goccy/linuxwasm2go/p128.Fn2321
func Fn2321(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2712 github.com/goccy/linuxwasm2go/p57.Fn2712
func Fn2712(*base.Module, int64)
//go:linkname Fn2753 github.com/goccy/linuxwasm2go/p106.Fn2753
func Fn2753(*base.Module, int64, int32) int64
//go:linkname Fn2790 github.com/goccy/linuxwasm2go/p101.Fn2790
func Fn2790(*base.Module, int64, int64, int64)
//go:linkname Fn2792 github.com/goccy/linuxwasm2go/p100.Fn2792
func Fn2792(*base.Module, int64) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2802 github.com/goccy/linuxwasm2go/p99.Fn2802
func Fn2802(*base.Module, int64, int32)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2861 github.com/goccy/linuxwasm2go/p105.Fn2861
func Fn2861(*base.Module, int64, int64, int64)
//go:linkname Fn2911 github.com/goccy/linuxwasm2go/p79.Fn2911
func Fn2911(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3260 github.com/goccy/linuxwasm2go/p135.Fn3260
func Fn3260(*base.Module, int64, int64, int64) int64
//go:linkname Fn3361 github.com/goccy/linuxwasm2go/p110.Fn3361
func Fn3361(*base.Module, int64, int64) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p63.Fn3407
func Fn3407(*base.Module, int64)
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p122.Fn3485
func Fn3485(*base.Module, int64, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p58.Fn3486
func Fn3486(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3492 github.com/goccy/linuxwasm2go/p52.Fn3492
func Fn3492(*base.Module, int64, int32, int32, int64) int64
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
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3622 github.com/goccy/linuxwasm2go/p127.Fn3622
func Fn3622(*base.Module, int64)
//go:linkname Fn3758 github.com/goccy/linuxwasm2go/p68.Fn3758
func Fn3758(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3783 github.com/goccy/linuxwasm2go/p132.Fn3783
func Fn3783(*base.Module, int64)
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4116 github.com/goccy/linuxwasm2go/p49.Fn4116
func Fn4116(*base.Module, int64)
//go:linkname Fn4134 github.com/goccy/linuxwasm2go/p125.Fn4134
func Fn4134(*base.Module, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p125.Fn4177
func Fn4177(*base.Module, int64, int64, int32) int32
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p101.Fn4179
func Fn4179(*base.Module, int64, int32, int64) int32
//go:linkname Fn4223 github.com/goccy/linuxwasm2go/p118.Fn4223
func Fn4223(*base.Module, int32, int64, int64) int64
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4335 github.com/goccy/linuxwasm2go/p127.Fn4335
func Fn4335(*base.Module, int64, int64)
//go:linkname Fn4387 github.com/goccy/linuxwasm2go/p128.Fn4387
func Fn4387(*base.Module, int64, int64) int32
//go:linkname Fn4401 github.com/goccy/linuxwasm2go/p136.Fn4401
func Fn4401(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4461 github.com/goccy/linuxwasm2go/p93.Fn4461
func Fn4461(*base.Module, int64, int64, int64) int32
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p96.Fn4463
func Fn4463(*base.Module, int64, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4533 github.com/goccy/linuxwasm2go/p122.Fn4533
func Fn4533(*base.Module, int64, int32) int32
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4547 github.com/goccy/linuxwasm2go/p90.Fn4547
func Fn4547(*base.Module, int64, int64, int32) int64
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4564 github.com/goccy/linuxwasm2go/p75.Fn4564
func Fn4564(*base.Module, int64, int64, int32) int64
//go:linkname Fn4571 github.com/goccy/linuxwasm2go/p91.Fn4571
func Fn4571(*base.Module, int64, int64, int32, int32)
//go:linkname Fn4574 github.com/goccy/linuxwasm2go/p43.Fn4574
func Fn4574(*base.Module, int64, int64) int32
//go:linkname Fn4584 github.com/goccy/linuxwasm2go/p103.Fn4584
func Fn4584(*base.Module, int64, int64)
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p68.Fn4588
func Fn4588(*base.Module, int64, int32) int64
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p61.Fn4653
func Fn4653(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5004 github.com/goccy/linuxwasm2go/p83.Fn5004
func Fn5004(*base.Module, int64, int64, int32) int64
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5376 github.com/goccy/linuxwasm2go/p114.Fn5376
func Fn5376(*base.Module, int64, int64, int64) int64
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p73.Fn5380
func Fn5380(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5922 github.com/goccy/linuxwasm2go/p89.Fn5922
func Fn5922(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5923 github.com/goccy/linuxwasm2go/p102.Fn5923
func Fn5923(*base.Module, int64)
//go:linkname Fn5937 github.com/goccy/linuxwasm2go/p127.Fn5937
func Fn5937(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn5951 github.com/goccy/linuxwasm2go/p59.Fn5951
func Fn5951(*base.Module, int64, int64, int64) int32
//go:linkname Fn5952 github.com/goccy/linuxwasm2go/p120.Fn5952
func Fn5952(*base.Module, int64)
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p126.Fn6311
func Fn6311(*base.Module, int64, int32, int64) int32
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6337 github.com/goccy/linuxwasm2go/p130.Fn6337
func Fn6337(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6517 github.com/goccy/linuxwasm2go/p126.Fn6517
func Fn6517(*base.Module, int64, int64, int64) int32
//go:linkname Fn6853 github.com/goccy/linuxwasm2go/p100.Fn6853
func Fn6853(*base.Module, int64) int32
//go:linkname Fn6857 github.com/goccy/linuxwasm2go/p82.Fn6857
func Fn6857(*base.Module, int64, int64) int32
//go:linkname Fn7659 github.com/goccy/linuxwasm2go/p77.Fn7659
func Fn7659(*base.Module, int64, int64, int32) int32
//go:linkname Fn7831 github.com/goccy/linuxwasm2go/p137.Fn7831
func Fn7831(*base.Module)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p108.Fn7964
func Fn7964(*base.Module, int64, int64) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p135.Fn8016
func Fn8016(*base.Module, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p111.Fn8254
func Fn8254(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8265 github.com/goccy/linuxwasm2go/p102.Fn8265
func Fn8265(*base.Module, int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p135.Fn8299
func Fn8299(*base.Module, int32) int32
//go:linkname Fn8313 github.com/goccy/linuxwasm2go/p109.Fn8313
func Fn8313(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8695 github.com/goccy/linuxwasm2go/p122.Fn8695
func Fn8695(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8764 github.com/goccy/linuxwasm2go/p133.Fn8764
func Fn8764(*base.Module, int64) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn9182 github.com/goccy/linuxwasm2go/p115.Fn9182
func Fn9182(*base.Module, int64, int32, int32)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10781 github.com/goccy/linuxwasm2go/p103.Fn10781
func Fn10781(*base.Module, int64)
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn11691 github.com/goccy/linuxwasm2go/p133.Fn11691
func Fn11691(*base.Module, int64) int32
//go:linkname Fn11702 github.com/goccy/linuxwasm2go/p124.Fn11702
func Fn11702(*base.Module, int64) int32
//go:linkname Fn11713 github.com/goccy/linuxwasm2go/p118.Fn11713
func Fn11713(*base.Module, int64, int32, int64) int32
//go:linkname Fn11717 github.com/goccy/linuxwasm2go/p126.Fn11717
func Fn11717(*base.Module, int64, int64) int32
//go:linkname Fn11718 github.com/goccy/linuxwasm2go/p131.Fn11718
func Fn11718(*base.Module, int64, int64, int32) int32
//go:linkname Fn11719 github.com/goccy/linuxwasm2go/p78.Fn11719
func Fn11719(*base.Module, int64, int64) int32
//go:linkname Fn11793 github.com/goccy/linuxwasm2go/p62.Fn11793
func Fn11793(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn11849 github.com/goccy/linuxwasm2go/p42.Fn11849
func Fn11849(*base.Module, int64) int32
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p131.Fn11884
func Fn11884(*base.Module, int64)
//go:linkname Fn11939 github.com/goccy/linuxwasm2go/p137.Fn11939
func Fn11939(*base.Module, int64, int32)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn11994 github.com/goccy/linuxwasm2go/p102.Fn11994
func Fn11994(*base.Module, int64, int64)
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
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12078 github.com/goccy/linuxwasm2go/p73.Fn12078
func Fn12078(*base.Module, int64, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12134 github.com/goccy/linuxwasm2go/p86.Fn12134
func Fn12134(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn12149 github.com/goccy/linuxwasm2go/p105.Fn12149
func Fn12149(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12151 github.com/goccy/linuxwasm2go/p122.Fn12151
func Fn12151(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn12173 github.com/goccy/linuxwasm2go/p121.Fn12173
func Fn12173(*base.Module, int64, int64) int32
//go:linkname Fn12180 github.com/goccy/linuxwasm2go/p104.Fn12180
func Fn12180(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12221 github.com/goccy/linuxwasm2go/p121.Fn12221
func Fn12221(*base.Module, int64)
//go:linkname Fn12222 github.com/goccy/linuxwasm2go/p119.Fn12222
func Fn12222(*base.Module, int64)
//go:linkname Fn12223 github.com/goccy/linuxwasm2go/p137.Fn12223
func Fn12223(*base.Module)
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn13198 github.com/goccy/linuxwasm2go/p101.Fn13198
func Fn13198(*base.Module, int64, int64) int64
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13204 github.com/goccy/linuxwasm2go/p132.Fn13204
func Fn13204(*base.Module, int64, int64) int32
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p131.Fn13248
func Fn13248(*base.Module, int64)
//go:linkname Fn13251 github.com/goccy/linuxwasm2go/p104.Fn13251
func Fn13251(*base.Module, int64) int32
//go:linkname Fn13785 github.com/goccy/linuxwasm2go/p80.Fn13785
func Fn13785(*base.Module, int64, int64)
//go:linkname Fn14643 github.com/goccy/linuxwasm2go/p56.Fn14643
func Fn14643(*base.Module, int64) int64
//go:linkname Fn15054 github.com/goccy/linuxwasm2go/p123.Fn15054
func Fn15054(*base.Module, int32, int64, int64)
//go:linkname Fn15182 github.com/goccy/linuxwasm2go/p76.Fn15182
func Fn15182(*base.Module, int64, int64, int64) int32
//go:linkname Fn15274 github.com/goccy/linuxwasm2go/p131.Fn15274
func Fn15274(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn15322 github.com/goccy/linuxwasm2go/p102.Fn15322
func Fn15322(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15770 github.com/goccy/linuxwasm2go/p97.Fn15770
func Fn15770(*base.Module, int64, int32)
//go:linkname Fn15771 github.com/goccy/linuxwasm2go/p128.Fn15771
func Fn15771(*base.Module, int64)
//go:linkname Fn15772 github.com/goccy/linuxwasm2go/p80.Fn15772
func Fn15772(*base.Module, int64, int64)
//go:linkname Fn15774 github.com/goccy/linuxwasm2go/p119.Fn15774
func Fn15774(*base.Module, int64, int32)
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p101.Fn15778
func Fn15778(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15787 github.com/goccy/linuxwasm2go/p69.Fn15787
func Fn15787(*base.Module, int64, int64, int64, int32)
//go:linkname Fn15789 github.com/goccy/linuxwasm2go/p87.Fn15789
func Fn15789(*base.Module, int64)
//go:linkname Fn15802 github.com/goccy/linuxwasm2go/p69.Fn15802
func Fn15802(*base.Module, int64)
//go:linkname Fn15819 github.com/goccy/linuxwasm2go/p91.Fn15819
func Fn15819(*base.Module, int64, int64, int64) int32
//go:linkname Fn15821 github.com/goccy/linuxwasm2go/p111.Fn15821
func Fn15821(*base.Module, int64, int64)
//go:linkname Fn15823 github.com/goccy/linuxwasm2go/p89.Fn15823
func Fn15823(*base.Module, int64, int64)
//go:linkname Fn15825 github.com/goccy/linuxwasm2go/p81.Fn15825
func Fn15825(*base.Module, int64)
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p86.Fn15871
func Fn15871(*base.Module, int64, int32) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15955 github.com/goccy/linuxwasm2go/p126.Fn15955
func Fn15955(*base.Module, int64, int64) int32
//go:linkname Fn16020 github.com/goccy/linuxwasm2go/p93.Fn16020
func Fn16020(*base.Module, int64, int64) int32
//go:linkname Fn16205 github.com/goccy/linuxwasm2go/p73.Fn16205
func Fn16205(*base.Module, int64, int64) int32
//go:linkname Fn16260 github.com/goccy/linuxwasm2go/p132.Fn16260
func Fn16260(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16364 github.com/goccy/linuxwasm2go/p110.Fn16364
func Fn16364(*base.Module, int64, int64) int64
//go:linkname Fn16366 github.com/goccy/linuxwasm2go/p128.Fn16366
func Fn16366(*base.Module, int32)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16371 github.com/goccy/linuxwasm2go/p81.Fn16371
func Fn16371(*base.Module, int64, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16384 github.com/goccy/linuxwasm2go/p90.Fn16384
func Fn16384(*base.Module, int64, int64, int64) int64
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
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16457 github.com/goccy/linuxwasm2go/p91.Fn16457
func Fn16457(*base.Module, int64, int64, int32) int64
//go:linkname Fn16473 github.com/goccy/linuxwasm2go/p132.Fn16473
func Fn16473(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16486 github.com/goccy/linuxwasm2go/p88.Fn16486
func Fn16486(*base.Module, int64, int64, int64) int32
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn16583 github.com/goccy/linuxwasm2go/p27.Fn16583
func Fn16583(*base.Module, int64, int64, int32) int32
//go:linkname Fn16584 github.com/goccy/linuxwasm2go/p88.Fn16584
func Fn16584(*base.Module, int64, int64) int32
//go:linkname Fn16585 github.com/goccy/linuxwasm2go/p68.Fn16585
func Fn16585(*base.Module, int64, int64) int32
//go:linkname Fn16645 github.com/goccy/linuxwasm2go/p117.Fn16645
func Fn16645(*base.Module, int64, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn18024 github.com/goccy/linuxwasm2go/p93.Fn18024
func Fn18024(*base.Module, int64)
//go:linkname Fn18026 github.com/goccy/linuxwasm2go/p50.Fn18026
func Fn18026(*base.Module, int64)
//go:linkname Fn18029 github.com/goccy/linuxwasm2go/p101.Fn18029
func Fn18029(*base.Module, int64, int32, int32, int32, int32)
//go:linkname Fn18030 github.com/goccy/linuxwasm2go/p63.Fn18030
func Fn18030(*base.Module, int64, int32)
//go:linkname Fn18157 github.com/goccy/linuxwasm2go/p56.Fn18157
func Fn18157(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18158 github.com/goccy/linuxwasm2go/p70.Fn18158
func Fn18158(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18160 github.com/goccy/linuxwasm2go/p75.Fn18160
func Fn18160(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18167 github.com/goccy/linuxwasm2go/p135.Fn18167
func Fn18167(*base.Module, int64, int64, int64, int32)
