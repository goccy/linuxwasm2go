//go:build !(linux || darwin) || !arm64 && !amd64

package p23

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn105 github.com/goccy/linuxwasm2go/p101.Fn105
func Fn105(*base.Module, int64)
//go:linkname Fn107 github.com/goccy/linuxwasm2go/p126.Fn107
func Fn107(*base.Module, int64) int32
//go:linkname Fn119 github.com/goccy/linuxwasm2go/p98.Fn119
func Fn119(*base.Module, int64, int32)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn199 github.com/goccy/linuxwasm2go/p66.Fn199
func Fn199(*base.Module, int64)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn391 github.com/goccy/linuxwasm2go/p15.Fn391
func Fn391(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn437 github.com/goccy/linuxwasm2go/p104.Fn437
func Fn437(*base.Module, int32, int32, int32, int64, int64) int32
//go:linkname Fn438 github.com/goccy/linuxwasm2go/p86.Fn438
func Fn438(*base.Module, int32) int32
//go:linkname Fn442 github.com/goccy/linuxwasm2go/p89.Fn442
func Fn442(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn458 github.com/goccy/linuxwasm2go/p29.Fn458
func Fn458(*base.Module, int64)
//go:linkname Fn463 github.com/goccy/linuxwasm2go/p137.Fn463
func Fn463(*base.Module, int64, int64)
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p85.Fn565
func Fn565(*base.Module, int64, int64, int64) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn578 github.com/goccy/linuxwasm2go/p115.Fn578
func Fn578(*base.Module, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p94.Fn597
func Fn597(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn599 github.com/goccy/linuxwasm2go/p103.Fn599
func Fn599(*base.Module, int32) int32
//go:linkname Fn719 github.com/goccy/linuxwasm2go/p116.Fn719
func Fn719(*base.Module, int64, int32) int32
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
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn777 github.com/goccy/linuxwasm2go/p112.Fn777
func Fn777(*base.Module, int64, int32)
//go:linkname Fn778 github.com/goccy/linuxwasm2go/p120.Fn778
func Fn778(*base.Module, int64, int32) int32
//go:linkname Fn784 github.com/goccy/linuxwasm2go/p96.Fn784
func Fn784(*base.Module, int64) int64
//go:linkname Fn788 github.com/goccy/linuxwasm2go/p86.Fn788
func Fn788(*base.Module, int64, int32)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p133.Fn791
func Fn791(*base.Module, int64, int32) int64
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p86.Fn805
func Fn805(*base.Module, int64, int64)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn843 github.com/goccy/linuxwasm2go/p21.Fn843
func Fn843(*base.Module, int64) int64
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn871 github.com/goccy/linuxwasm2go/p93.Fn871
func Fn871(*base.Module, int64, int64, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p136.Fn917
func Fn917(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn918 github.com/goccy/linuxwasm2go/p70.Fn918
func Fn918(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn919 github.com/goccy/linuxwasm2go/p129.Fn919
func Fn919(*base.Module, int64, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p131.Fn921
func Fn921(*base.Module, int64, int32)
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p127.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn926 github.com/goccy/linuxwasm2go/p136.Fn926
func Fn926(*base.Module, int64)
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p138.Fn1015
func Fn1015(*base.Module)
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p110.Fn1016
func Fn1016(*base.Module, int64, int64)
//go:linkname Fn1020 github.com/goccy/linuxwasm2go/p115.Fn1020
func Fn1020(*base.Module, int64, int32) int32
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
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p103.Fn1070
func Fn1070(*base.Module, int64, int32) int64
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1083 github.com/goccy/linuxwasm2go/p132.Fn1083
func Fn1083(*base.Module, int64, int64)
//go:linkname Fn1084 github.com/goccy/linuxwasm2go/p120.Fn1084
func Fn1084(*base.Module, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1164 github.com/goccy/linuxwasm2go/p135.Fn1164
func Fn1164(*base.Module, int64, int64, int64)
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p39.Fn1339
func Fn1339(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1408 github.com/goccy/linuxwasm2go/p132.Fn1408
func Fn1408(*base.Module, int64, int32)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1434 github.com/goccy/linuxwasm2go/p27.Fn1434
func Fn1434(*base.Module, int64, int64, int64) int32
//go:linkname Fn1435 github.com/goccy/linuxwasm2go/p90.Fn1435
func Fn1435(*base.Module, int32)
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
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p137.Fn1507
func Fn1507(*base.Module, int64)
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1668 github.com/goccy/linuxwasm2go/p135.Fn1668
func Fn1668(*base.Module, int32) int32
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p102.Fn1742
func Fn1742(*base.Module, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1967 github.com/goccy/linuxwasm2go/p126.Fn1967
func Fn1967(*base.Module) int64
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p116.Fn2479
func Fn2479(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p137.Fn2971
func Fn2971(*base.Module, int64, int32) int64
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3002 github.com/goccy/linuxwasm2go/p134.Fn3002
func Fn3002(*base.Module, int64, int32, int64) int64
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p98.Fn3042
func Fn3042(*base.Module, int64) int32
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p56.Fn3098
func Fn3098(*base.Module, int64)
//go:linkname Fn3099 github.com/goccy/linuxwasm2go/p138.Fn3099
func Fn3099(*base.Module) int32
//go:linkname Fn3102 github.com/goccy/linuxwasm2go/p119.Fn3102
func Fn3102(*base.Module, int64) int64
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3436 github.com/goccy/linuxwasm2go/p133.Fn3436
func Fn3436(*base.Module, int64)
//go:linkname Fn3459 github.com/goccy/linuxwasm2go/p57.Fn3459
func Fn3459(*base.Module, int64, int64, int64, int64, int64) int32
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
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3919 github.com/goccy/linuxwasm2go/p138.Fn3919
func Fn3919(*base.Module, int64, int64, int32) int64
//go:linkname Fn3924 github.com/goccy/linuxwasm2go/p101.Fn3924
func Fn3924(*base.Module, int64, int64) int32
//go:linkname Fn3932 github.com/goccy/linuxwasm2go/p130.Fn3932
func Fn3932(*base.Module, int64, int64) int32
//go:linkname Fn3944 github.com/goccy/linuxwasm2go/p136.Fn3944
func Fn3944(*base.Module, int64, int64, int32) int64
//go:linkname Fn3949 github.com/goccy/linuxwasm2go/p91.Fn3949
func Fn3949(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p95.Fn3954
func Fn3954(*base.Module, int64, int64, int64) int64
//go:linkname Fn3955 github.com/goccy/linuxwasm2go/p132.Fn3955
func Fn3955(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4047 github.com/goccy/linuxwasm2go/p108.Fn4047
func Fn4047(*base.Module, int64) int32
//go:linkname Fn4113 github.com/goccy/linuxwasm2go/p87.Fn4113
func Fn4113(*base.Module, int64, int64, int64) int32
//go:linkname Fn4166 github.com/goccy/linuxwasm2go/p130.Fn4166
func Fn4166(*base.Module, int64) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4195 github.com/goccy/linuxwasm2go/p119.Fn4195
func Fn4195(*base.Module, int64, int32, int64) int32
//go:linkname Fn4223 github.com/goccy/linuxwasm2go/p118.Fn4223
func Fn4223(*base.Module, int32, int64, int64) int64
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p95.Fn4230
func Fn4230(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p98.Fn4243
func Fn4243(*base.Module, int32, int64) int32
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p134.Fn4415
func Fn4415(*base.Module) int32
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4437 github.com/goccy/linuxwasm2go/p135.Fn4437
func Fn4437(*base.Module, int64, int64) int32
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4482 github.com/goccy/linuxwasm2go/p78.Fn4482
func Fn4482(*base.Module, int64, int64) int64
//go:linkname Fn4484 github.com/goccy/linuxwasm2go/p125.Fn4484
func Fn4484(*base.Module, int64)
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4490 github.com/goccy/linuxwasm2go/p132.Fn4490
func Fn4490(*base.Module, int32, int64)
//go:linkname Fn4494 github.com/goccy/linuxwasm2go/p135.Fn4494
func Fn4494(*base.Module, int64) int64
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4541 github.com/goccy/linuxwasm2go/p122.Fn4541
func Fn4541(*base.Module, int64) int64
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p128.Fn4543
func Fn4543(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4561 github.com/goccy/linuxwasm2go/p69.Fn4561
func Fn4561(*base.Module, int64, int32) int32
//go:linkname Fn4576 github.com/goccy/linuxwasm2go/p46.Fn4576
func Fn4576(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4592 github.com/goccy/linuxwasm2go/p68.Fn4592
func Fn4592(*base.Module, int64, int64) int32
//go:linkname Fn4884 github.com/goccy/linuxwasm2go/p129.Fn4884
func Fn4884(*base.Module, int64, int64, int64) int32
//go:linkname Fn4888 github.com/goccy/linuxwasm2go/p138.Fn4888
func Fn4888(*base.Module, int64, int32) int64
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p98.Fn4890
func Fn4890(*base.Module, int64)
//go:linkname Fn4893 github.com/goccy/linuxwasm2go/p137.Fn4893
func Fn4893(*base.Module, int64, int64) int32
//go:linkname Fn4913 github.com/goccy/linuxwasm2go/p135.Fn4913
func Fn4913(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4914 github.com/goccy/linuxwasm2go/p134.Fn4914
func Fn4914(*base.Module, int64)
//go:linkname Fn5384 github.com/goccy/linuxwasm2go/p137.Fn5384
func Fn5384(*base.Module, int64, int64, int64) int32
//go:linkname Fn5385 github.com/goccy/linuxwasm2go/p121.Fn5385
func Fn5385(*base.Module, int64, int64, int64) int32
//go:linkname Fn5396 github.com/goccy/linuxwasm2go/p104.Fn5396
func Fn5396(*base.Module, int64, int64, int64) int32
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5623 github.com/goccy/linuxwasm2go/p133.Fn5623
func Fn5623(*base.Module, int64, int64) int64
//go:linkname Fn5625 github.com/goccy/linuxwasm2go/p128.Fn5625
func Fn5625(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn5628 github.com/goccy/linuxwasm2go/p127.Fn5628
func Fn5628(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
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
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5831 github.com/goccy/linuxwasm2go/p127.Fn5831
func Fn5831(*base.Module, int64, int64, int32, int32, int32, int64, int64, int64) int64
//go:linkname Fn5863 github.com/goccy/linuxwasm2go/p134.Fn5863
func Fn5863(*base.Module, int64, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5876 github.com/goccy/linuxwasm2go/p135.Fn5876
func Fn5876(*base.Module, int64, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8602 github.com/goccy/linuxwasm2go/p80.Fn8602
func Fn8602(*base.Module, int64) int32
//go:linkname Fn8661 github.com/goccy/linuxwasm2go/p39.Fn8661
func Fn8661(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p73.Fn8663
func Fn8663(*base.Module, int64)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p137.Fn8665
func Fn8665(*base.Module, int32, int64, int64) int64
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p135.Fn8704
func Fn8704(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8858 github.com/goccy/linuxwasm2go/p40.Fn8858
func Fn8858(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8868 github.com/goccy/linuxwasm2go/p135.Fn8868
func Fn8868(*base.Module, int64)
//go:linkname Fn8869 github.com/goccy/linuxwasm2go/p91.Fn8869
func Fn8869(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn8871 github.com/goccy/linuxwasm2go/p68.Fn8871
func Fn8871(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8872 github.com/goccy/linuxwasm2go/p97.Fn8872
func Fn8872(*base.Module, int64)
//go:linkname Fn8879 github.com/goccy/linuxwasm2go/p10.Fn8879
func Fn8879(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn8885 github.com/goccy/linuxwasm2go/p92.Fn8885
func Fn8885(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn9007 github.com/goccy/linuxwasm2go/p136.Fn9007
func Fn9007(*base.Module, int64)
//go:linkname Fn9023 github.com/goccy/linuxwasm2go/p99.Fn9023
func Fn9023(*base.Module, int64) int32
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p137.Fn9024
func Fn9024(*base.Module, int64)
//go:linkname Fn9460 github.com/goccy/linuxwasm2go/p41.Fn9460
func Fn9460(*base.Module, int64, int64)
//go:linkname Fn9466 github.com/goccy/linuxwasm2go/p128.Fn9466
func Fn9466(*base.Module, int64)
//go:linkname Fn9468 github.com/goccy/linuxwasm2go/p95.Fn9468
func Fn9468(*base.Module, int64) int32
//go:linkname Fn9470 github.com/goccy/linuxwasm2go/p118.Fn9470
func Fn9470(*base.Module, int64) int64
//go:linkname Fn9479 github.com/goccy/linuxwasm2go/p135.Fn9479
func Fn9479(*base.Module, int64)
//go:linkname Fn9480 github.com/goccy/linuxwasm2go/p89.Fn9480
func Fn9480(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9489 github.com/goccy/linuxwasm2go/p71.Fn9489
func Fn9489(*base.Module, int64) int64
//go:linkname Fn9495 github.com/goccy/linuxwasm2go/p134.Fn9495
func Fn9495(*base.Module, int64)
//go:linkname Fn9501 github.com/goccy/linuxwasm2go/p93.Fn9501
func Fn9501(*base.Module, int64, int32) int32
//go:linkname Fn9512 github.com/goccy/linuxwasm2go/p137.Fn9512
func Fn9512(*base.Module, int64)
//go:linkname Fn9522 github.com/goccy/linuxwasm2go/p96.Fn9522
func Fn9522(*base.Module, int64, int64, int64)
//go:linkname Fn9523 github.com/goccy/linuxwasm2go/p95.Fn9523
func Fn9523(*base.Module, int64) int64
//go:linkname Fn9537 github.com/goccy/linuxwasm2go/p135.Fn9537
func Fn9537(*base.Module, int64)
//go:linkname Fn9614 github.com/goccy/linuxwasm2go/p119.Fn9614
func Fn9614(*base.Module, int64)
//go:linkname Fn9616 github.com/goccy/linuxwasm2go/p137.Fn9616
func Fn9616(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9619 github.com/goccy/linuxwasm2go/p106.Fn9619
func Fn9619(*base.Module, int64)
//go:linkname Fn9627 github.com/goccy/linuxwasm2go/p88.Fn9627
func Fn9627(*base.Module, int64)
//go:linkname Fn9630 github.com/goccy/linuxwasm2go/p132.Fn9630
func Fn9630(*base.Module, int64, int64, int32) int32
//go:linkname Fn9632 github.com/goccy/linuxwasm2go/p133.Fn9632
func Fn9632(*base.Module, int64, int64)
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9636 github.com/goccy/linuxwasm2go/p123.Fn9636
func Fn9636(*base.Module, int64, int64, int64)
//go:linkname Fn9637 github.com/goccy/linuxwasm2go/p127.Fn9637
func Fn9637(*base.Module, int64, int64, int64) int32
//go:linkname Fn9675 github.com/goccy/linuxwasm2go/p135.Fn9675
func Fn9675(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9711 github.com/goccy/linuxwasm2go/p110.Fn9711
func Fn9711(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn9713 github.com/goccy/linuxwasm2go/p113.Fn9713
func Fn9713(*base.Module, int64, int64, int64) int32
//go:linkname Fn9720 github.com/goccy/linuxwasm2go/p124.Fn9720
func Fn9720(*base.Module, int64, int64, int64) int64
//go:linkname Fn9918 github.com/goccy/linuxwasm2go/p117.Fn9918
func Fn9918(*base.Module, int64)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn9989 github.com/goccy/linuxwasm2go/p63.Fn9989
func Fn9989(*base.Module, int64, int32, int32) int64
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p137.Fn10063
func Fn10063(*base.Module, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10108 github.com/goccy/linuxwasm2go/p127.Fn10108
func Fn10108(*base.Module, int64, int64) int32
//go:linkname Fn10109 github.com/goccy/linuxwasm2go/p128.Fn10109
func Fn10109(*base.Module, int64, int64)
//go:linkname Fn10122 github.com/goccy/linuxwasm2go/p114.Fn10122
func Fn10122(*base.Module, int64, int64, int64) int32
//go:linkname Fn10167 github.com/goccy/linuxwasm2go/p48.Fn10167
func Fn10167(*base.Module, int64) int32
//go:linkname Fn10215 github.com/goccy/linuxwasm2go/p133.Fn10215
func Fn10215(*base.Module, int64)
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p137.Fn11882
func Fn11882(*base.Module, int64) int64
//go:linkname Fn11883 github.com/goccy/linuxwasm2go/p119.Fn11883
func Fn11883(*base.Module, int64, int32, int64) int64
//go:linkname Fn11887 github.com/goccy/linuxwasm2go/p124.Fn11887
func Fn11887(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11890 github.com/goccy/linuxwasm2go/p134.Fn11890
func Fn11890(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p104.Fn11892
func Fn11892(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11938 github.com/goccy/linuxwasm2go/p135.Fn11938
func Fn11938(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn11939 github.com/goccy/linuxwasm2go/p137.Fn11939
func Fn11939(*base.Module, int64, int32)
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16282 github.com/goccy/linuxwasm2go/p136.Fn16282
func Fn16282(*base.Module, int64, int64, int64)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16286 github.com/goccy/linuxwasm2go/p131.Fn16286
func Fn16286(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16292 github.com/goccy/linuxwasm2go/p108.Fn16292
func Fn16292(*base.Module, int64)
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16298 github.com/goccy/linuxwasm2go/p136.Fn16298
func Fn16298(*base.Module, int64)
//go:linkname Fn16300 github.com/goccy/linuxwasm2go/p122.Fn16300
func Fn16300(*base.Module, int64, int64, int64) int64
//go:linkname Fn16307 github.com/goccy/linuxwasm2go/p138.Fn16307
func Fn16307(*base.Module, int64, int32)
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16364 github.com/goccy/linuxwasm2go/p110.Fn16364
func Fn16364(*base.Module, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16401 github.com/goccy/linuxwasm2go/p136.Fn16401
func Fn16401(*base.Module, int64, int32) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16434 github.com/goccy/linuxwasm2go/p135.Fn16434
func Fn16434(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16435 github.com/goccy/linuxwasm2go/p136.Fn16435
func Fn16435(*base.Module, int64, int64, int64) int32
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16462 github.com/goccy/linuxwasm2go/p108.Fn16462
func Fn16462(*base.Module, int64, int32) int32
//go:linkname Fn16463 github.com/goccy/linuxwasm2go/p107.Fn16463
func Fn16463(*base.Module, int64, int64, int64) int64
