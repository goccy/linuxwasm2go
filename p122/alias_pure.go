//go:build !(linux || darwin) || !arm64 && !amd64

package p122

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
//go:linkname Fn204 github.com/goccy/linuxwasm2go/p87.Fn204
func Fn204(*base.Module, int32, int64, int64, int32)
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p138.Fn221
func Fn221(*base.Module, int32)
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
//go:linkname Fn415 github.com/goccy/linuxwasm2go/p136.Fn415
func Fn415(*base.Module, int64) int64
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn531 github.com/goccy/linuxwasm2go/p137.Fn531
func Fn531(*base.Module, int64, int32) int32
//go:linkname Fn542 github.com/goccy/linuxwasm2go/p136.Fn542
func Fn542(*base.Module, int64, int32) int32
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
//go:linkname Fn734 github.com/goccy/linuxwasm2go/p100.Fn734
func Fn734(*base.Module, int64, int32, int64) int32
//go:linkname Fn739 github.com/goccy/linuxwasm2go/p100.Fn739
func Fn739(*base.Module, int64)
//go:linkname Fn744 github.com/goccy/linuxwasm2go/p69.Fn744
func Fn744(*base.Module, int64)
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn850 github.com/goccy/linuxwasm2go/p135.Fn850
func Fn850(*base.Module, int32) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn949 github.com/goccy/linuxwasm2go/p137.Fn949
func Fn949(*base.Module, int64)
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn957 github.com/goccy/linuxwasm2go/p137.Fn957
func Fn957(*base.Module, int64)
//go:linkname Fn964 github.com/goccy/linuxwasm2go/p138.Fn964
func Fn964(*base.Module, int64, int64) int32
//go:linkname Fn965 github.com/goccy/linuxwasm2go/p114.Fn965
func Fn965(*base.Module, int64, int64, int32) int32
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p130.Fn1030
func Fn1030(*base.Module, int64, int32)
//go:linkname Fn1041 github.com/goccy/linuxwasm2go/p126.Fn1041
func Fn1041(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1064 github.com/goccy/linuxwasm2go/p126.Fn1064
func Fn1064(*base.Module, int64, int32)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p100.Fn1080
func Fn1080(*base.Module, int64, int32) int64
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p97.Fn1081
func Fn1081(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1104 github.com/goccy/linuxwasm2go/p125.Fn1104
func Fn1104(*base.Module, int64) int64
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1166 github.com/goccy/linuxwasm2go/p48.Fn1166
func Fn1166(*base.Module, int64, int64, int32) int32
//go:linkname Fn1167 github.com/goccy/linuxwasm2go/p89.Fn1167
func Fn1167(*base.Module, int64)
//go:linkname Fn1202 github.com/goccy/linuxwasm2go/p88.Fn1202
func Fn1202(*base.Module, int64)
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p39.Fn1339
func Fn1339(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p134.Fn1383
func Fn1383(*base.Module, int64)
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
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1403 github.com/goccy/linuxwasm2go/p135.Fn1403
func Fn1403(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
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
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p50.Fn1501
func Fn1501(*base.Module, int64, int32, int64) int32
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1511 github.com/goccy/linuxwasm2go/p129.Fn1511
func Fn1511(*base.Module, int64) int32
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
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1546 github.com/goccy/linuxwasm2go/p137.Fn1546
func Fn1546(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p49.Fn1678
func Fn1678(*base.Module, int32, int64, int64) int32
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
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1852 github.com/goccy/linuxwasm2go/p102.Fn1852
func Fn1852(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p133.Fn1873
func Fn1873(*base.Module, int64, int64)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1877 github.com/goccy/linuxwasm2go/p135.Fn1877
func Fn1877(*base.Module, int64) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1983 github.com/goccy/linuxwasm2go/p52.Fn1983
func Fn1983(*base.Module, int32) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2344 github.com/goccy/linuxwasm2go/p130.Fn2344
func Fn2344(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2693 github.com/goccy/linuxwasm2go/p132.Fn2693
func Fn2693(*base.Module, int64) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2712 github.com/goccy/linuxwasm2go/p57.Fn2712
func Fn2712(*base.Module, int64)
//go:linkname Fn2754 github.com/goccy/linuxwasm2go/p104.Fn2754
func Fn2754(*base.Module, int64, int64)
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2795 github.com/goccy/linuxwasm2go/p110.Fn2795
func Fn2795(*base.Module, int64, int64)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2861 github.com/goccy/linuxwasm2go/p105.Fn2861
func Fn2861(*base.Module, int64, int64, int64)
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p130.Fn3008
func Fn3008(*base.Module, int64, int32, int64)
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
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p69.Fn3171
func Fn3171(*base.Module, int64, int64)
//go:linkname Fn3201 github.com/goccy/linuxwasm2go/p70.Fn3201
func Fn3201(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3214 github.com/goccy/linuxwasm2go/p103.Fn3214
func Fn3214(*base.Module, int64, int64, int64) int32
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p123.Fn3242
func Fn3242(*base.Module, int64)
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p138.Fn3271
func Fn3271(*base.Module, int64, int64)
//go:linkname Fn3356 github.com/goccy/linuxwasm2go/p63.Fn3356
func Fn3356(*base.Module, int64) int64
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p63.Fn3407
func Fn3407(*base.Module, int64)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p58.Fn3486
func Fn3486(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p116.Fn3514
func Fn3514(*base.Module, int64) int64
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3559 github.com/goccy/linuxwasm2go/p97.Fn3559
func Fn3559(*base.Module, int64) int32
//go:linkname Fn3621 github.com/goccy/linuxwasm2go/p109.Fn3621
func Fn3621(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p125.Fn3735
func Fn3735(*base.Module, int64, int64) int64
//go:linkname Fn3736 github.com/goccy/linuxwasm2go/p126.Fn3736
func Fn3736(*base.Module, int64, int32, int32, int64)
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p113.Fn3753
func Fn3753(*base.Module, int64, int32)
//go:linkname Fn3756 github.com/goccy/linuxwasm2go/p101.Fn3756
func Fn3756(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3781 github.com/goccy/linuxwasm2go/p105.Fn3781
func Fn3781(*base.Module, int64, int64)
//go:linkname Fn3782 github.com/goccy/linuxwasm2go/p124.Fn3782
func Fn3782(*base.Module, int64)
//go:linkname Fn3850 github.com/goccy/linuxwasm2go/p90.Fn3850
func Fn3850(*base.Module, int64)
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p68.Fn3917
func Fn3917(*base.Module, int64, int64) int32
//go:linkname Fn3969 github.com/goccy/linuxwasm2go/p91.Fn3969
func Fn3969(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3972 github.com/goccy/linuxwasm2go/p81.Fn3972
func Fn3972(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4029 github.com/goccy/linuxwasm2go/p65.Fn4029
func Fn4029(*base.Module, int64, int32, int64) int32
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p80.Fn4056
func Fn4056(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn4063 github.com/goccy/linuxwasm2go/p127.Fn4063
func Fn4063(*base.Module, int32, int32, int32)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p99.Fn4071
func Fn4071(*base.Module, int64, int32, int64, int64)
//go:linkname Fn4094 github.com/goccy/linuxwasm2go/p132.Fn4094
func Fn4094(*base.Module, int64, int64)
//go:linkname Fn4135 github.com/goccy/linuxwasm2go/p96.Fn4135
func Fn4135(*base.Module, int64, int32) int32
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p125.Fn4177
func Fn4177(*base.Module, int64, int64, int32) int32
//go:linkname Fn4187 github.com/goccy/linuxwasm2go/p53.Fn4187
func Fn4187(*base.Module, int64, int32, int64) int64
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4353 github.com/goccy/linuxwasm2go/p120.Fn4353
func Fn4353(*base.Module, int64, int32)
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4374 github.com/goccy/linuxwasm2go/p65.Fn4374
func Fn4374(*base.Module, int64, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4377 github.com/goccy/linuxwasm2go/p113.Fn4377
func Fn4377(*base.Module, int64, int64) int64
//go:linkname Fn4379 github.com/goccy/linuxwasm2go/p138.Fn4379
func Fn4379(*base.Module, int64, int64) int64
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4400 github.com/goccy/linuxwasm2go/p135.Fn4400
func Fn4400(*base.Module, int64)
//go:linkname Fn4401 github.com/goccy/linuxwasm2go/p136.Fn4401
func Fn4401(*base.Module, int64)
//go:linkname Fn4402 github.com/goccy/linuxwasm2go/p134.Fn4402
func Fn4402(*base.Module, int64, int32)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4500 github.com/goccy/linuxwasm2go/p131.Fn4500
func Fn4500(*base.Module, int32) int64
//go:linkname Fn4502 github.com/goccy/linuxwasm2go/p126.Fn4502
func Fn4502(*base.Module, int32) int64
//go:linkname Fn4503 github.com/goccy/linuxwasm2go/p138.Fn4503
func Fn4503(*base.Module, int64)
//go:linkname Fn4542 github.com/goccy/linuxwasm2go/p93.Fn4542
func Fn4542(*base.Module, int64) int64
//go:linkname Fn4554 github.com/goccy/linuxwasm2go/p111.Fn4554
func Fn4554(*base.Module, int64)
//go:linkname Fn4574 github.com/goccy/linuxwasm2go/p43.Fn4574
func Fn4574(*base.Module, int64, int64) int32
//go:linkname Fn4737 github.com/goccy/linuxwasm2go/p124.Fn4737
func Fn4737(*base.Module, int64) int64
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4896 github.com/goccy/linuxwasm2go/p107.Fn4896
func Fn4896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5015 github.com/goccy/linuxwasm2go/p124.Fn5015
func Fn5015(*base.Module, int64, int64, int32)
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p83.Fn5083
func Fn5083(*base.Module, int64)
//go:linkname Fn5139 github.com/goccy/linuxwasm2go/p89.Fn5139
func Fn5139(*base.Module, int32, int64) int64
//go:linkname Fn5276 github.com/goccy/linuxwasm2go/p105.Fn5276
func Fn5276(*base.Module, int64)
//go:linkname Fn5283 github.com/goccy/linuxwasm2go/p120.Fn5283
func Fn5283(*base.Module, int64)
//go:linkname Fn5530 github.com/goccy/linuxwasm2go/p128.Fn5530
func Fn5530(*base.Module, int64, int64)
//go:linkname Fn5612 github.com/goccy/linuxwasm2go/p136.Fn5612
func Fn5612(*base.Module, int64) int32
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5723 github.com/goccy/linuxwasm2go/p110.Fn5723
func Fn5723(*base.Module, int64, int64, int64) int64
//go:linkname Fn5784 github.com/goccy/linuxwasm2go/p134.Fn5784
func Fn5784(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5790 github.com/goccy/linuxwasm2go/p135.Fn5790
func Fn5790(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5794 github.com/goccy/linuxwasm2go/p134.Fn5794
func Fn5794(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5796 github.com/goccy/linuxwasm2go/p104.Fn5796
func Fn5796(*base.Module, int64) int32
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5805 github.com/goccy/linuxwasm2go/p135.Fn5805
func Fn5805(*base.Module, int64)
//go:linkname Fn5813 github.com/goccy/linuxwasm2go/p138.Fn5813
func Fn5813(*base.Module, int64)
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5845 github.com/goccy/linuxwasm2go/p136.Fn5845
func Fn5845(*base.Module, int64, int64) int64
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p137.Fn5846
func Fn5846(*base.Module, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5876 github.com/goccy/linuxwasm2go/p135.Fn5876
func Fn5876(*base.Module, int64, int64)
//go:linkname Fn5914 github.com/goccy/linuxwasm2go/p130.Fn5914
func Fn5914(*base.Module, int64)
//go:linkname Fn5918 github.com/goccy/linuxwasm2go/p114.Fn5918
func Fn5918(*base.Module, int64, int64) int32
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p128.Fn5924
func Fn5924(*base.Module, int64)
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5988 github.com/goccy/linuxwasm2go/p123.Fn5988
func Fn5988(*base.Module, int64) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn6077 github.com/goccy/linuxwasm2go/p9.Fn6077
func Fn6077(*base.Module, int64, int64, int64, int32, int64, int32, int64, int32, int32, int32, int32) int64
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6213 github.com/goccy/linuxwasm2go/p67.Fn6213
func Fn6213(*base.Module, int64)
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6437 github.com/goccy/linuxwasm2go/p114.Fn6437
func Fn6437(*base.Module, int64, int32, int64)
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p73.Fn6452
func Fn6452(*base.Module, int64, int64) int32
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p129.Fn6508
func Fn6508(*base.Module, int64) int32
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p102.Fn6830
func Fn6830(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p126.Fn6843
func Fn6843(*base.Module, int64, int32, int64, int64)
//go:linkname Fn6873 github.com/goccy/linuxwasm2go/p131.Fn6873
func Fn6873(*base.Module, int64, int32) int32
//go:linkname Fn7046 github.com/goccy/linuxwasm2go/p112.Fn7046
func Fn7046(*base.Module, int64, int64)
//go:linkname Fn7056 github.com/goccy/linuxwasm2go/p99.Fn7056
func Fn7056(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7059 github.com/goccy/linuxwasm2go/p132.Fn7059
func Fn7059(*base.Module, int64)
//go:linkname Fn7078 github.com/goccy/linuxwasm2go/p100.Fn7078
func Fn7078(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn7087 github.com/goccy/linuxwasm2go/p77.Fn7087
func Fn7087(*base.Module, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn7157 github.com/goccy/linuxwasm2go/p136.Fn7157
func Fn7157(*base.Module, int64) int32
//go:linkname Fn7158 github.com/goccy/linuxwasm2go/p138.Fn7158
func Fn7158(*base.Module, int64, int32)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p91.Fn7478
func Fn7478(*base.Module, int64, int64, int64, int64, int32, int32) int64
//go:linkname Fn7722 github.com/goccy/linuxwasm2go/p82.Fn7722
func Fn7722(*base.Module, int64, int64) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7969 github.com/goccy/linuxwasm2go/p135.Fn7969
func Fn7969(*base.Module, int64) int32
//go:linkname Fn7974 github.com/goccy/linuxwasm2go/p135.Fn7974
func Fn7974(*base.Module, int64, int64, int64) int32
//go:linkname Fn8010 github.com/goccy/linuxwasm2go/p136.Fn8010
func Fn8010(*base.Module, int64, int64)
//go:linkname Fn8126 github.com/goccy/linuxwasm2go/p123.Fn8126
func Fn8126(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn8296 github.com/goccy/linuxwasm2go/p137.Fn8296
func Fn8296(*base.Module, int32, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8320 github.com/goccy/linuxwasm2go/p133.Fn8320
func Fn8320(*base.Module, int64)
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p137.Fn8321
func Fn8321(*base.Module, int64)
//go:linkname Fn8447 github.com/goccy/linuxwasm2go/p95.Fn8447
func Fn8447(*base.Module, int64, int64)
//go:linkname Fn8461 github.com/goccy/linuxwasm2go/p107.Fn8461
func Fn8461(*base.Module, int64, int64, int32)
//go:linkname Fn8462 github.com/goccy/linuxwasm2go/p79.Fn8462
func Fn8462(*base.Module, int64, int32, int32) int64
//go:linkname Fn8496 github.com/goccy/linuxwasm2go/p136.Fn8496
func Fn8496(*base.Module, int64)
//go:linkname Fn8526 github.com/goccy/linuxwasm2go/p118.Fn8526
func Fn8526(*base.Module, int64, int64) int32
//go:linkname Fn8534 github.com/goccy/linuxwasm2go/p75.Fn8534
func Fn8534(*base.Module, int64)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8721 github.com/goccy/linuxwasm2go/p76.Fn8721
func Fn8721(*base.Module, int64, int64) int64
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8762 github.com/goccy/linuxwasm2go/p133.Fn8762
func Fn8762(*base.Module, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8775 github.com/goccy/linuxwasm2go/p84.Fn8775
func Fn8775(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8801 github.com/goccy/linuxwasm2go/p103.Fn8801
func Fn8801(*base.Module, int64, int64, int64) int64
//go:linkname Fn8810 github.com/goccy/linuxwasm2go/p102.Fn8810
func Fn8810(*base.Module, int64, int64, int64) int64
//go:linkname Fn8846 github.com/goccy/linuxwasm2go/p98.Fn8846
func Fn8846(*base.Module, int64, int64, int64)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p136.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9060 github.com/goccy/linuxwasm2go/p132.Fn9060
func Fn9060(*base.Module, int64)
//go:linkname Fn9274 github.com/goccy/linuxwasm2go/p121.Fn9274
func Fn9274(*base.Module, int64, int64)
//go:linkname Fn9294 github.com/goccy/linuxwasm2go/p127.Fn9294
func Fn9294(*base.Module, int64)
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9585 github.com/goccy/linuxwasm2go/p123.Fn9585
func Fn9585(*base.Module, int64)
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9623 github.com/goccy/linuxwasm2go/p81.Fn9623
func Fn9623(*base.Module, int64)
//go:linkname Fn9630 github.com/goccy/linuxwasm2go/p132.Fn9630
func Fn9630(*base.Module, int64, int64, int32) int32
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9736 github.com/goccy/linuxwasm2go/p101.Fn9736
func Fn9736(*base.Module, int64, int64)
//go:linkname Fn9789 github.com/goccy/linuxwasm2go/p106.Fn9789
func Fn9789(*base.Module, int64, int32) int32
//go:linkname Fn9802 github.com/goccy/linuxwasm2go/p136.Fn9802
func Fn9802(*base.Module, int64, int64)
//go:linkname Fn9818 github.com/goccy/linuxwasm2go/p91.Fn9818
func Fn9818(*base.Module, int64)
//go:linkname Fn9933 github.com/goccy/linuxwasm2go/p138.Fn9933
func Fn9933(*base.Module, int64) int32
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10041 github.com/goccy/linuxwasm2go/p138.Fn10041
func Fn10041(*base.Module, int64, int64)
//go:linkname Fn10054 github.com/goccy/linuxwasm2go/p129.Fn10054
func Fn10054(*base.Module, int64, int64) int32
//go:linkname Fn10070 github.com/goccy/linuxwasm2go/p136.Fn10070
func Fn10070(*base.Module, int64, int32)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10212 github.com/goccy/linuxwasm2go/p127.Fn10212
func Fn10212(*base.Module, int64, int32, int64)
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p136.Fn10357
func Fn10357(*base.Module, int64)
//go:linkname Fn10364 github.com/goccy/linuxwasm2go/p109.Fn10364
func Fn10364(*base.Module, int64, int64)
//go:linkname Fn10415 github.com/goccy/linuxwasm2go/p128.Fn10415
func Fn10415(*base.Module, int64, int64, int32)
//go:linkname Fn10418 github.com/goccy/linuxwasm2go/p117.Fn10418
func Fn10418(*base.Module, int64, int64)
//go:linkname Fn10434 github.com/goccy/linuxwasm2go/p135.Fn10434
func Fn10434(*base.Module) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10462 github.com/goccy/linuxwasm2go/p104.Fn10462
func Fn10462(*base.Module, int64) int64
//go:linkname Fn10464 github.com/goccy/linuxwasm2go/p123.Fn10464
func Fn10464(*base.Module, int64, int64) int32
//go:linkname Fn10733 github.com/goccy/linuxwasm2go/p137.Fn10733
func Fn10733(*base.Module, int64)
//go:linkname Fn10736 github.com/goccy/linuxwasm2go/p137.Fn10736
func Fn10736(*base.Module, int64)
//go:linkname Fn10796 github.com/goccy/linuxwasm2go/p62.Fn10796
func Fn10796(*base.Module, int64) int32
//go:linkname Fn10800 github.com/goccy/linuxwasm2go/p107.Fn10800
func Fn10800(*base.Module, int64)
//go:linkname Fn10808 github.com/goccy/linuxwasm2go/p106.Fn10808
func Fn10808(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10817 github.com/goccy/linuxwasm2go/p134.Fn10817
func Fn10817(*base.Module, int64, int32) int64
//go:linkname Fn10973 github.com/goccy/linuxwasm2go/p55.Fn10973
func Fn10973(*base.Module, int64, int64, int64, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn10975 github.com/goccy/linuxwasm2go/p136.Fn10975
func Fn10975(*base.Module, int64) int32
//go:linkname Fn11641 github.com/goccy/linuxwasm2go/p124.Fn11641
func Fn11641(*base.Module, int64) int64
//go:linkname Fn11791 github.com/goccy/linuxwasm2go/p90.Fn11791
func Fn11791(*base.Module, int64, int32, int64) int32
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
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12087 github.com/goccy/linuxwasm2go/p135.Fn12087
func Fn12087(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12103 github.com/goccy/linuxwasm2go/p127.Fn12103
func Fn12103(*base.Module, int64) int32
//go:linkname Fn12127 github.com/goccy/linuxwasm2go/p136.Fn12127
func Fn12127(*base.Module, int64)
//go:linkname Fn12150 github.com/goccy/linuxwasm2go/p80.Fn12150
func Fn12150(*base.Module, int64, int64, int64) int32
//go:linkname Fn12269 github.com/goccy/linuxwasm2go/p52.Fn12269
func Fn12269(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12291 github.com/goccy/linuxwasm2go/p125.Fn12291
func Fn12291(*base.Module, int64, int64) int64
//go:linkname Fn12299 github.com/goccy/linuxwasm2go/p52.Fn12299
func Fn12299(*base.Module, int64, int32, int64) int32
//go:linkname Fn12346 github.com/goccy/linuxwasm2go/p136.Fn12346
func Fn12346(*base.Module, int64, int32) int32
//go:linkname Fn12358 github.com/goccy/linuxwasm2go/p45.Fn12358
func Fn12358(*base.Module, int64, int32, int64)
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p95.Fn12380
func Fn12380(*base.Module, int64, int64)
//go:linkname Fn12410 github.com/goccy/linuxwasm2go/p74.Fn12410
func Fn12410(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12420 github.com/goccy/linuxwasm2go/p125.Fn12420
func Fn12420(*base.Module, int64)
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p134.Fn12421
func Fn12421(*base.Module, int64)
//go:linkname Fn12509 github.com/goccy/linuxwasm2go/p121.Fn12509
func Fn12509(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn13112 github.com/goccy/linuxwasm2go/p80.Fn13112
func Fn13112(*base.Module, int64, int32, int64) int64
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13337 github.com/goccy/linuxwasm2go/p125.Fn13337
func Fn13337(*base.Module, int64, int32) int64
//go:linkname Fn13489 github.com/goccy/linuxwasm2go/p121.Fn13489
func Fn13489(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13949 github.com/goccy/linuxwasm2go/p77.Fn13949
func Fn13949(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13998 github.com/goccy/linuxwasm2go/p76.Fn13998
func Fn13998(*base.Module, int64, int64) int64
//go:linkname Fn14002 github.com/goccy/linuxwasm2go/p92.Fn14002
func Fn14002(*base.Module, int64, int64, int64)
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14426 github.com/goccy/linuxwasm2go/p91.Fn14426
func Fn14426(*base.Module, int64, int32)
//go:linkname Fn14980 github.com/goccy/linuxwasm2go/p86.Fn14980
func Fn14980(*base.Module, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn14991 github.com/goccy/linuxwasm2go/p120.Fn14991
func Fn14991(*base.Module, int64, int64, int64) int32
//go:linkname Fn15244 github.com/goccy/linuxwasm2go/p135.Fn15244
func Fn15244(*base.Module, int64, int64, int32) int64
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p116.Fn15740
func Fn15740(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15862 github.com/goccy/linuxwasm2go/p92.Fn15862
func Fn15862(*base.Module, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p125.Fn15909
func Fn15909(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p134.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15920 github.com/goccy/linuxwasm2go/p133.Fn15920
func Fn15920(*base.Module, int64)
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15951 github.com/goccy/linuxwasm2go/p53.Fn15951
func Fn15951(*base.Module, int64) int32
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15956 github.com/goccy/linuxwasm2go/p125.Fn15956
func Fn15956(*base.Module, int64, int64, int64)
//go:linkname Fn16003 github.com/goccy/linuxwasm2go/p19.Fn16003
func Fn16003(*base.Module, int64) int32
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16112 github.com/goccy/linuxwasm2go/p103.Fn16112
func Fn16112(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16137 github.com/goccy/linuxwasm2go/p108.Fn16137
func Fn16137(*base.Module, int64)
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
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
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16298 github.com/goccy/linuxwasm2go/p136.Fn16298
func Fn16298(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16364 github.com/goccy/linuxwasm2go/p110.Fn16364
func Fn16364(*base.Module, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16465 github.com/goccy/linuxwasm2go/p91.Fn16465
func Fn16465(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn16480 github.com/goccy/linuxwasm2go/p47.Fn16480
func Fn16480(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn16483 github.com/goccy/linuxwasm2go/p49.Fn16483
func Fn16483(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
