//go:build !(linux || darwin) || !arm64 && !amd64

package p93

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
//go:linkname Fn193 github.com/goccy/linuxwasm2go/p132.Fn193
func Fn193(*base.Module)
//go:linkname Fn194 github.com/goccy/linuxwasm2go/p112.Fn194
func Fn194(*base.Module)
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
//go:linkname Fn234 github.com/goccy/linuxwasm2go/p31.Fn234
func Fn234(*base.Module, int64)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p38.Fn253
func Fn253(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn374 github.com/goccy/linuxwasm2go/p96.Fn374
func Fn374(*base.Module, int64)
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn458 github.com/goccy/linuxwasm2go/p29.Fn458
func Fn458(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn538 github.com/goccy/linuxwasm2go/p124.Fn538
func Fn538(*base.Module, int64, int64, int32) int32
//go:linkname Fn543 github.com/goccy/linuxwasm2go/p112.Fn543
func Fn543(*base.Module, int64, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn576 github.com/goccy/linuxwasm2go/p138.Fn576
func Fn576(*base.Module, int64)
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p133.Fn584
func Fn584(*base.Module, int32, int64, int32)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p120.Fn596
func Fn596(*base.Module, int32, int64) int32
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
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p104.Fn810
func Fn810(*base.Module, int64, int32, int32) int32
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p127.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p109.Fn1046
func Fn1046(*base.Module, int32) int32
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p138.Fn1050
func Fn1050(*base.Module, int64)
//go:linkname Fn1051 github.com/goccy/linuxwasm2go/p138.Fn1051
func Fn1051(*base.Module, int64) int32
//go:linkname Fn1052 github.com/goccy/linuxwasm2go/p133.Fn1052
func Fn1052(*base.Module, int64, int64)
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1064 github.com/goccy/linuxwasm2go/p126.Fn1064
func Fn1064(*base.Module, int64, int32)
//go:linkname Fn1066 github.com/goccy/linuxwasm2go/p137.Fn1066
func Fn1066(*base.Module, int64, int64, int32)
//go:linkname Fn1067 github.com/goccy/linuxwasm2go/p130.Fn1067
func Fn1067(*base.Module, int64, int64, int32)
//go:linkname Fn1069 github.com/goccy/linuxwasm2go/p125.Fn1069
func Fn1069(*base.Module, int64, int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1076 github.com/goccy/linuxwasm2go/p104.Fn1076
func Fn1076(*base.Module, int64, int32)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p100.Fn1080
func Fn1080(*base.Module, int64, int32) int64
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p97.Fn1081
func Fn1081(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1099 github.com/goccy/linuxwasm2go/p86.Fn1099
func Fn1099(*base.Module, int64)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1280 github.com/goccy/linuxwasm2go/p97.Fn1280
func Fn1280(*base.Module, int64, int32)
//go:linkname Fn1302 github.com/goccy/linuxwasm2go/p74.Fn1302
func Fn1302(*base.Module, int64, int32)
//go:linkname Fn1335 github.com/goccy/linuxwasm2go/p115.Fn1335
func Fn1335(*base.Module, int64, int64)
//go:linkname Fn1336 github.com/goccy/linuxwasm2go/p136.Fn1336
func Fn1336(*base.Module, int64, int32) int32
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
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
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p135.Fn1493
func Fn1493(*base.Module, int64)
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p50.Fn1501
func Fn1501(*base.Module, int64, int32, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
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
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1534 github.com/goccy/linuxwasm2go/p133.Fn1534
func Fn1534(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1671 github.com/goccy/linuxwasm2go/p124.Fn1671
func Fn1671(*base.Module, int32)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p137.Fn1727
func Fn1727(*base.Module, int64)
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p114.Fn1728
func Fn1728(*base.Module, int64)
//go:linkname Fn1730 github.com/goccy/linuxwasm2go/p124.Fn1730
func Fn1730(*base.Module, int64)
//go:linkname Fn1753 github.com/goccy/linuxwasm2go/p126.Fn1753
func Fn1753(*base.Module)
//go:linkname Fn1754 github.com/goccy/linuxwasm2go/p118.Fn1754
func Fn1754(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p116.Fn1968
func Fn1968(*base.Module, int64)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p120.Fn1978
func Fn1978(*base.Module, int64)
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p74.Fn2327
func Fn2327(*base.Module, int64) int32
//go:linkname Fn2329 github.com/goccy/linuxwasm2go/p102.Fn2329
func Fn2329(*base.Module, int64) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p59.Fn2331
func Fn2331(*base.Module, int64) int32
//go:linkname Fn2344 github.com/goccy/linuxwasm2go/p130.Fn2344
func Fn2344(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p129.Fn2595
func Fn2595(*base.Module, int32, int64) int32
//go:linkname Fn2688 github.com/goccy/linuxwasm2go/p107.Fn2688
func Fn2688(*base.Module, int64, int64)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2712 github.com/goccy/linuxwasm2go/p57.Fn2712
func Fn2712(*base.Module, int64)
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p126.Fn2741
func Fn2741(*base.Module, int64, int32) int32
//go:linkname Fn2792 github.com/goccy/linuxwasm2go/p100.Fn2792
func Fn2792(*base.Module, int64) int32
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2826 github.com/goccy/linuxwasm2go/p125.Fn2826
func Fn2826(*base.Module, int64, int32) int32
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2861 github.com/goccy/linuxwasm2go/p105.Fn2861
func Fn2861(*base.Module, int64, int64, int64)
//go:linkname Fn2895 github.com/goccy/linuxwasm2go/p129.Fn2895
func Fn2895(*base.Module, int64) int32
//go:linkname Fn2970 github.com/goccy/linuxwasm2go/p135.Fn2970
func Fn2970(*base.Module, int64, int32) int64
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p137.Fn2971
func Fn2971(*base.Module, int64, int32) int64
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3180 github.com/goccy/linuxwasm2go/p54.Fn3180
func Fn3180(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p100.Fn3203
func Fn3203(*base.Module, int64, int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p100.Fn3204
func Fn3204(*base.Module, int64, int64) int32
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p119.Fn3219
func Fn3219(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3280 github.com/goccy/linuxwasm2go/p130.Fn3280
func Fn3280(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p124.Fn3334
func Fn3334(*base.Module, int64, int64, int32, int64)
//go:linkname Fn3352 github.com/goccy/linuxwasm2go/p77.Fn3352
func Fn3352(*base.Module, int64, int64) int32
//go:linkname Fn3353 github.com/goccy/linuxwasm2go/p82.Fn3353
func Fn3353(*base.Module, int64, int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3427 github.com/goccy/linuxwasm2go/p134.Fn3427
func Fn3427(*base.Module, int64, int32)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3502 github.com/goccy/linuxwasm2go/p109.Fn3502
func Fn3502(*base.Module, int64, int32, int64)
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
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p137.Fn3541
func Fn3541(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3549 github.com/goccy/linuxwasm2go/p94.Fn3549
func Fn3549(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3550 github.com/goccy/linuxwasm2go/p87.Fn3550
func Fn3550(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3553 github.com/goccy/linuxwasm2go/p106.Fn3553
func Fn3553(*base.Module, int64, int64)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3731 github.com/goccy/linuxwasm2go/p92.Fn3731
func Fn3731(*base.Module, int64, int64, int64) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p128.Fn3732
func Fn3732(*base.Module, int64, int64)
//go:linkname Fn3743 github.com/goccy/linuxwasm2go/p125.Fn3743
func Fn3743(*base.Module, int64, int32)
//go:linkname Fn3745 github.com/goccy/linuxwasm2go/p90.Fn3745
func Fn3745(*base.Module, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3786 github.com/goccy/linuxwasm2go/p136.Fn3786
func Fn3786(*base.Module, int64, int32, int32) int32
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4200 github.com/goccy/linuxwasm2go/p108.Fn4200
func Fn4200(*base.Module, int64, int64, int64) int32
//go:linkname Fn4201 github.com/goccy/linuxwasm2go/p132.Fn4201
func Fn4201(*base.Module, int64, int64, int64) int64
//go:linkname Fn4233 github.com/goccy/linuxwasm2go/p104.Fn4233
func Fn4233(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4408 github.com/goccy/linuxwasm2go/p126.Fn4408
func Fn4408(*base.Module, int64, int32)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4449 github.com/goccy/linuxwasm2go/p133.Fn4449
func Fn4449(*base.Module, int64, int64) int32
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p96.Fn4463
func Fn4463(*base.Module, int64, int64, int64)
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4657 github.com/goccy/linuxwasm2go/p118.Fn4657
func Fn4657(*base.Module, int64, int64, int64) int32
//go:linkname Fn4769 github.com/goccy/linuxwasm2go/p99.Fn4769
func Fn4769(*base.Module, int64, int64, int64) int32
//go:linkname Fn4798 github.com/goccy/linuxwasm2go/p90.Fn4798
func Fn4798(*base.Module, int64, int64, int64) int64
//go:linkname Fn4803 github.com/goccy/linuxwasm2go/p110.Fn4803
func Fn4803(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p133.Fn4997
func Fn4997(*base.Module, int64, int32)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5009 github.com/goccy/linuxwasm2go/p128.Fn5009
func Fn5009(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p135.Fn5207
func Fn5207(*base.Module, int64)
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p128.Fn5352
func Fn5352(*base.Module, int64, int64)
//go:linkname Fn5357 github.com/goccy/linuxwasm2go/p126.Fn5357
func Fn5357(*base.Module, int64, int32, int64) int64
//go:linkname Fn5382 github.com/goccy/linuxwasm2go/p89.Fn5382
func Fn5382(*base.Module, int64, int64, int64) int32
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
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p130.Fn5821
func Fn5821(*base.Module, int64)
//go:linkname Fn5863 github.com/goccy/linuxwasm2go/p134.Fn5863
func Fn5863(*base.Module, int64, int64)
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6039 github.com/goccy/linuxwasm2go/p57.Fn6039
func Fn6039(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p9.Fn6119
func Fn6119(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p38.Fn6152
func Fn6152(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn6221 github.com/goccy/linuxwasm2go/p44.Fn6221
func Fn6221(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p136.Fn6312
func Fn6312(*base.Module, int64, int32, int32) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6337 github.com/goccy/linuxwasm2go/p130.Fn6337
func Fn6337(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6424 github.com/goccy/linuxwasm2go/p66.Fn6424
func Fn6424(*base.Module, int64, int64, int64, int64, int32, int32, int32)
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p134.Fn6717
func Fn6717(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6772 github.com/goccy/linuxwasm2go/p65.Fn6772
func Fn6772(*base.Module, int64, int32, int64, int64, int32, int64) int32
//go:linkname Fn6849 github.com/goccy/linuxwasm2go/p137.Fn6849
func Fn6849(*base.Module, int64, int32) int32
//go:linkname Fn6929 github.com/goccy/linuxwasm2go/p119.Fn6929
func Fn6929(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn7254 github.com/goccy/linuxwasm2go/p128.Fn7254
func Fn7254(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn7413 github.com/goccy/linuxwasm2go/p96.Fn7413
func Fn7413(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p123.Fn7421
func Fn7421(*base.Module, int64, int64, int32) int64
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8005 github.com/goccy/linuxwasm2go/p135.Fn8005
func Fn8005(*base.Module, int64, int32) int32
//go:linkname Fn8040 github.com/goccy/linuxwasm2go/p135.Fn8040
func Fn8040(*base.Module, int32) int32
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p121.Fn8723
func Fn8723(*base.Module, int64, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8781 github.com/goccy/linuxwasm2go/p137.Fn8781
func Fn8781(*base.Module, int64) int64
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8892 github.com/goccy/linuxwasm2go/p31.Fn8892
func Fn8892(*base.Module, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8910 github.com/goccy/linuxwasm2go/p128.Fn8910
func Fn8910(*base.Module, int64, int64, int64) int64
//go:linkname Fn8930 github.com/goccy/linuxwasm2go/p106.Fn8930
func Fn8930(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn9060 github.com/goccy/linuxwasm2go/p132.Fn9060
func Fn9060(*base.Module, int64)
//go:linkname Fn9068 github.com/goccy/linuxwasm2go/p96.Fn9068
func Fn9068(*base.Module, int64, int32) int64
//go:linkname Fn9069 github.com/goccy/linuxwasm2go/p94.Fn9069
func Fn9069(*base.Module, int64, int32)
//go:linkname Fn9177 github.com/goccy/linuxwasm2go/p89.Fn9177
func Fn9177(*base.Module, int64, int64) int32
//go:linkname Fn9179 github.com/goccy/linuxwasm2go/p136.Fn9179
func Fn9179(*base.Module, int64)
//go:linkname Fn9180 github.com/goccy/linuxwasm2go/p135.Fn9180
func Fn9180(*base.Module, int64) int32
//go:linkname Fn9181 github.com/goccy/linuxwasm2go/p130.Fn9181
func Fn9181(*base.Module, int64) int32
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn9417 github.com/goccy/linuxwasm2go/p106.Fn9417
func Fn9417(*base.Module, int64, int64) int64
//go:linkname Fn9616 github.com/goccy/linuxwasm2go/p137.Fn9616
func Fn9616(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9689 github.com/goccy/linuxwasm2go/p137.Fn9689
func Fn9689(*base.Module, int64)
//go:linkname Fn9692 github.com/goccy/linuxwasm2go/p118.Fn9692
func Fn9692(*base.Module, int64, int64, int64) int64
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9734 github.com/goccy/linuxwasm2go/p101.Fn9734
func Fn9734(*base.Module, int64, int64, int64, int64)
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p122.Fn9738
func Fn9738(*base.Module, int64, int64)
//go:linkname Fn9741 github.com/goccy/linuxwasm2go/p129.Fn9741
func Fn9741(*base.Module, int64)
//go:linkname Fn9952 github.com/goccy/linuxwasm2go/p133.Fn9952
func Fn9952(*base.Module, int64)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn9954 github.com/goccy/linuxwasm2go/p122.Fn9954
func Fn9954(*base.Module, int64, int64)
//go:linkname Fn9979 github.com/goccy/linuxwasm2go/p134.Fn9979
func Fn9979(*base.Module, int64)
//go:linkname Fn9980 github.com/goccy/linuxwasm2go/p128.Fn9980
func Fn9980(*base.Module, int64)
//go:linkname Fn9982 github.com/goccy/linuxwasm2go/p113.Fn9982
func Fn9982(*base.Module, int64)
//go:linkname Fn10050 github.com/goccy/linuxwasm2go/p136.Fn10050
func Fn10050(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10403 github.com/goccy/linuxwasm2go/p136.Fn10403
func Fn10403(*base.Module, int64)
//go:linkname Fn10407 github.com/goccy/linuxwasm2go/p124.Fn10407
func Fn10407(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn10409 github.com/goccy/linuxwasm2go/p130.Fn10409
func Fn10409(*base.Module, int64, int64)
//go:linkname Fn10410 github.com/goccy/linuxwasm2go/p135.Fn10410
func Fn10410(*base.Module, int64) int32
//go:linkname Fn10411 github.com/goccy/linuxwasm2go/p135.Fn10411
func Fn10411(*base.Module, int64)
//go:linkname Fn10412 github.com/goccy/linuxwasm2go/p115.Fn10412
func Fn10412(*base.Module, int64, int32) int64
//go:linkname Fn10414 github.com/goccy/linuxwasm2go/p132.Fn10414
func Fn10414(*base.Module, int64, int64)
//go:linkname Fn10440 github.com/goccy/linuxwasm2go/p116.Fn10440
func Fn10440(*base.Module, int64) int32
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10483 github.com/goccy/linuxwasm2go/p107.Fn10483
func Fn10483(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn10645 github.com/goccy/linuxwasm2go/p83.Fn10645
func Fn10645(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn10744 github.com/goccy/linuxwasm2go/p129.Fn10744
func Fn10744(*base.Module, int64)
//go:linkname Fn10750 github.com/goccy/linuxwasm2go/p118.Fn10750
func Fn10750(*base.Module, int64)
//go:linkname Fn10752 github.com/goccy/linuxwasm2go/p29.Fn10752
func Fn10752(*base.Module, int64) int32
//go:linkname Fn10813 github.com/goccy/linuxwasm2go/p121.Fn10813
func Fn10813(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn10857 github.com/goccy/linuxwasm2go/p96.Fn10857
func Fn10857(*base.Module, int64) int32
//go:linkname Fn11652 github.com/goccy/linuxwasm2go/p121.Fn11652
func Fn11652(*base.Module, int64, int32, int64)
//go:linkname Fn11695 github.com/goccy/linuxwasm2go/p125.Fn11695
func Fn11695(*base.Module, int64, int64, int32) int32
//go:linkname Fn11699 github.com/goccy/linuxwasm2go/p129.Fn11699
func Fn11699(*base.Module, int64)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11980 github.com/goccy/linuxwasm2go/p133.Fn11980
func Fn11980(*base.Module, int64)
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p135.Fn12018
func Fn12018(*base.Module, int64, int64, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12073 github.com/goccy/linuxwasm2go/p72.Fn12073
func Fn12073(*base.Module, int64)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12080 github.com/goccy/linuxwasm2go/p126.Fn12080
func Fn12080(*base.Module, int64, int32) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12087 github.com/goccy/linuxwasm2go/p135.Fn12087
func Fn12087(*base.Module, int64, int32) int64
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12280 github.com/goccy/linuxwasm2go/p137.Fn12280
func Fn12280(*base.Module, int64, int32)
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p88.Fn12300
func Fn12300(*base.Module, int64)
//go:linkname Fn12302 github.com/goccy/linuxwasm2go/p129.Fn12302
func Fn12302(*base.Module, int64) int32
//go:linkname Fn12308 github.com/goccy/linuxwasm2go/p115.Fn12308
func Fn12308(*base.Module, int64, int32, int32)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12611 github.com/goccy/linuxwasm2go/p87.Fn12611
func Fn12611(*base.Module, int64, int32, int32) int32
//go:linkname Fn12783 github.com/goccy/linuxwasm2go/p83.Fn12783
func Fn12783(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p100.Fn13118
func Fn13118(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13455 github.com/goccy/linuxwasm2go/p91.Fn13455
func Fn13455(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p45.Fn13957
func Fn13957(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p119.Fn14151
func Fn14151(*base.Module, int64)
//go:linkname Fn14170 github.com/goccy/linuxwasm2go/p137.Fn14170
func Fn14170(*base.Module, int64, int32)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14227 github.com/goccy/linuxwasm2go/p31.Fn14227
func Fn14227(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn14232 github.com/goccy/linuxwasm2go/p65.Fn14232
func Fn14232(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p40.Fn14246
func Fn14246(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14247 github.com/goccy/linuxwasm2go/p110.Fn14247
func Fn14247(*base.Module, int64, int64)
//go:linkname Fn14252 github.com/goccy/linuxwasm2go/p103.Fn14252
func Fn14252(*base.Module, int64)
//go:linkname Fn14255 github.com/goccy/linuxwasm2go/p120.Fn14255
func Fn14255(*base.Module, int64, int32, int32) int32
//go:linkname Fn14307 github.com/goccy/linuxwasm2go/p65.Fn14307
func Fn14307(*base.Module, int64, int32, int32)
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p47.Fn14455
func Fn14455(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14970 github.com/goccy/linuxwasm2go/p114.Fn14970
func Fn14970(*base.Module, int64, int64, int32) int64
//go:linkname Fn14975 github.com/goccy/linuxwasm2go/p79.Fn14975
func Fn14975(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14977 github.com/goccy/linuxwasm2go/p132.Fn14977
func Fn14977(*base.Module, int64, int64, int32)
//go:linkname Fn14994 github.com/goccy/linuxwasm2go/p111.Fn14994
func Fn14994(*base.Module, int64, int64, int32)
//go:linkname Fn14995 github.com/goccy/linuxwasm2go/p103.Fn14995
func Fn14995(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn15074 github.com/goccy/linuxwasm2go/p80.Fn15074
func Fn15074(*base.Module, int64, int64, int64)
//go:linkname Fn15221 github.com/goccy/linuxwasm2go/p123.Fn15221
func Fn15221(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn15244 github.com/goccy/linuxwasm2go/p135.Fn15244
func Fn15244(*base.Module, int64, int64, int32) int64
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p135.Fn15898
func Fn15898(*base.Module, int64, int64)
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn16001 github.com/goccy/linuxwasm2go/p101.Fn16001
func Fn16001(*base.Module, int64, int64) int32
//go:linkname Fn16034 github.com/goccy/linuxwasm2go/p127.Fn16034
func Fn16034(*base.Module, int64, int64, int32)
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16314 github.com/goccy/linuxwasm2go/p126.Fn16314
func Fn16314(*base.Module, int64, int32) int32
//go:linkname Fn16316 github.com/goccy/linuxwasm2go/p92.Fn16316
func Fn16316(*base.Module, int64, int64)
//go:linkname Fn16317 github.com/goccy/linuxwasm2go/p26.Fn16317
func Fn16317(*base.Module, int64)
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16351 github.com/goccy/linuxwasm2go/p81.Fn16351
func Fn16351(*base.Module, int64, int32)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16450 github.com/goccy/linuxwasm2go/p112.Fn16450
func Fn16450(*base.Module, int64)
//go:linkname Fn16457 github.com/goccy/linuxwasm2go/p91.Fn16457
func Fn16457(*base.Module, int64, int64, int32) int64
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16462 github.com/goccy/linuxwasm2go/p108.Fn16462
func Fn16462(*base.Module, int64, int32) int32
//go:linkname Fn16478 github.com/goccy/linuxwasm2go/p1.Fn16478
func Fn16478(*base.Module, int64, int64, int64, int64)
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn16515 github.com/goccy/linuxwasm2go/p97.Fn16515
func Fn16515(*base.Module, int64, int64, int64, int64, int32, int32, int32, int32, int32)
//go:linkname Fn16570 github.com/goccy/linuxwasm2go/p71.Fn16570
func Fn16570(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn16577 github.com/goccy/linuxwasm2go/p74.Fn16577
func Fn16577(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn16645 github.com/goccy/linuxwasm2go/p117.Fn16645
func Fn16645(*base.Module, int64, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17674 github.com/goccy/linuxwasm2go/p71.Fn17674
func Fn17674(*base.Module, int64, int64)
//go:linkname Fn17700 github.com/goccy/linuxwasm2go/p38.Fn17700
func Fn17700(*base.Module, int64, int64, int32)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
