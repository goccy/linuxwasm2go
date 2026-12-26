//go:build !(linux || darwin) || !arm64 && !amd64

package p57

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
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn388 github.com/goccy/linuxwasm2go/p123.Fn388
func Fn388(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p114.Fn555
func Fn555(*base.Module, int64)
//go:linkname Fn561 github.com/goccy/linuxwasm2go/p129.Fn561
func Fn561(*base.Module, int64, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p137.Fn567
func Fn567(*base.Module, int64, int32)
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p134.Fn574
func Fn574(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p91.Fn595
func Fn595(*base.Module, int64, int32) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn744 github.com/goccy/linuxwasm2go/p69.Fn744
func Fn744(*base.Module, int64)
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn838 github.com/goccy/linuxwasm2go/p92.Fn838
func Fn838(*base.Module, int64)
//go:linkname Fn848 github.com/goccy/linuxwasm2go/p136.Fn848
func Fn848(*base.Module, int64, int32) int64
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p133.Fn856
func Fn856(*base.Module, int64) int32
//go:linkname Fn925 github.com/goccy/linuxwasm2go/p127.Fn925
func Fn925(*base.Module, int64)
//go:linkname Fn958 github.com/goccy/linuxwasm2go/p133.Fn958
func Fn958(*base.Module, int64)
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p133.Fn1033
func Fn1033(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1061 github.com/goccy/linuxwasm2go/p135.Fn1061
func Fn1061(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1110 github.com/goccy/linuxwasm2go/p134.Fn1110
func Fn1110(*base.Module, int64) int64
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p67.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1170 github.com/goccy/linuxwasm2go/p101.Fn1170
func Fn1170(*base.Module, int64) int32
//go:linkname Fn1171 github.com/goccy/linuxwasm2go/p113.Fn1171
func Fn1171(*base.Module, int64, int64) int32
//go:linkname Fn1189 github.com/goccy/linuxwasm2go/p45.Fn1189
func Fn1189(*base.Module, int64, int64, int32)
//go:linkname Fn1198 github.com/goccy/linuxwasm2go/p88.Fn1198
func Fn1198(*base.Module, int64, int64)
//go:linkname Fn1199 github.com/goccy/linuxwasm2go/p89.Fn1199
func Fn1199(*base.Module, int64, int64, int32)
//go:linkname Fn1200 github.com/goccy/linuxwasm2go/p70.Fn1200
func Fn1200(*base.Module, int64, int64)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p79.Fn1242
func Fn1242(*base.Module, int64, int64, int64)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p56.Fn1297
func Fn1297(*base.Module, int64, int32)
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
//go:linkname Fn1444 github.com/goccy/linuxwasm2go/p112.Fn1444
func Fn1444(*base.Module, int64, int32, int32)
//go:linkname Fn1450 github.com/goccy/linuxwasm2go/p135.Fn1450
func Fn1450(*base.Module, int64) int64
//go:linkname Fn1451 github.com/goccy/linuxwasm2go/p135.Fn1451
func Fn1451(*base.Module, int64, int64)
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
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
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
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p137.Fn1727
func Fn1727(*base.Module, int64)
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p114.Fn1728
func Fn1728(*base.Module, int64)
//go:linkname Fn1730 github.com/goccy/linuxwasm2go/p124.Fn1730
func Fn1730(*base.Module, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p73.Fn1763
func Fn1763(*base.Module)
//go:linkname Fn1764 github.com/goccy/linuxwasm2go/p99.Fn1764
func Fn1764(*base.Module)
//go:linkname Fn1765 github.com/goccy/linuxwasm2go/p128.Fn1765
func Fn1765(*base.Module, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p136.Fn1988
func Fn1988(*base.Module) int64
//go:linkname Fn2064 github.com/goccy/linuxwasm2go/p136.Fn2064
func Fn2064(*base.Module, int64)
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p70.Fn2704
func Fn2704(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2753 github.com/goccy/linuxwasm2go/p106.Fn2753
func Fn2753(*base.Module, int64, int32) int64
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2856 github.com/goccy/linuxwasm2go/p93.Fn2856
func Fn2856(*base.Module, int64, int64, int32) int32
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3099 github.com/goccy/linuxwasm2go/p138.Fn3099
func Fn3099(*base.Module) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3435 github.com/goccy/linuxwasm2go/p125.Fn3435
func Fn3435(*base.Module)
//go:linkname Fn3436 github.com/goccy/linuxwasm2go/p133.Fn3436
func Fn3436(*base.Module, int64)
//go:linkname Fn3455 github.com/goccy/linuxwasm2go/p127.Fn3455
func Fn3455(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn3466 github.com/goccy/linuxwasm2go/p106.Fn3466
func Fn3466(*base.Module, int64, int64, int64, int64, int32) int64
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
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p116.Fn3514
func Fn3514(*base.Module, int64) int64
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn4010 github.com/goccy/linuxwasm2go/p135.Fn4010
func Fn4010(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p125.Fn4177
func Fn4177(*base.Module, int64, int64, int32) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p136.Fn4337
func Fn4337(*base.Module, int64) int64
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p121.Fn4339
func Fn4339(*base.Module, int64) int64
//go:linkname Fn4361 github.com/goccy/linuxwasm2go/p120.Fn4361
func Fn4361(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4430 github.com/goccy/linuxwasm2go/p130.Fn4430
func Fn4430(*base.Module, int64) int64
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p111.Fn4812
func Fn4812(*base.Module, int64) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5028 github.com/goccy/linuxwasm2go/p84.Fn5028
func Fn5028(*base.Module, int64, int64) int32
//go:linkname Fn5271 github.com/goccy/linuxwasm2go/p120.Fn5271
func Fn5271(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5272 github.com/goccy/linuxwasm2go/p45.Fn5272
func Fn5272(*base.Module, int64) int32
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
//go:linkname Fn5842 github.com/goccy/linuxwasm2go/p124.Fn5842
func Fn5842(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5863 github.com/goccy/linuxwasm2go/p134.Fn5863
func Fn5863(*base.Module, int64, int64)
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p123.Fn5957
func Fn5957(*base.Module, int64, int32, int64) int64
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p132.Fn5958
func Fn5958(*base.Module, int64, int32) int64
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p71.Fn5962
func Fn5962(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn5974 github.com/goccy/linuxwasm2go/p78.Fn5974
func Fn5974(*base.Module, int64) int32
//go:linkname Fn6040 github.com/goccy/linuxwasm2go/p59.Fn6040
func Fn6040(*base.Module, int64, int64, int64) int32
//go:linkname Fn6041 github.com/goccy/linuxwasm2go/p103.Fn6041
func Fn6041(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6239 github.com/goccy/linuxwasm2go/p84.Fn6239
func Fn6239(*base.Module, int64, int64) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6331 github.com/goccy/linuxwasm2go/p120.Fn6331
func Fn6331(*base.Module, int64) int32
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p126.Fn6332
func Fn6332(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6350 github.com/goccy/linuxwasm2go/p86.Fn6350
func Fn6350(*base.Module, int64, int32) int32
//go:linkname Fn6356 github.com/goccy/linuxwasm2go/p79.Fn6356
func Fn6356(*base.Module, int64)
//go:linkname Fn6365 github.com/goccy/linuxwasm2go/p97.Fn6365
func Fn6365(*base.Module, int64, int64) int32
//go:linkname Fn6368 github.com/goccy/linuxwasm2go/p98.Fn6368
func Fn6368(*base.Module, int64, int64) int32
//go:linkname Fn6369 github.com/goccy/linuxwasm2go/p90.Fn6369
func Fn6369(*base.Module, int64, int64, int32) int32
//go:linkname Fn6455 github.com/goccy/linuxwasm2go/p131.Fn6455
func Fn6455(*base.Module, int64) int32
//go:linkname Fn6480 github.com/goccy/linuxwasm2go/p126.Fn6480
func Fn6480(*base.Module, int64)
//go:linkname Fn6481 github.com/goccy/linuxwasm2go/p131.Fn6481
func Fn6481(*base.Module, int64)
//go:linkname Fn6535 github.com/goccy/linuxwasm2go/p70.Fn6535
func Fn6535(*base.Module, int64, int32) int32
//go:linkname Fn6886 github.com/goccy/linuxwasm2go/p94.Fn6886
func Fn6886(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6937 github.com/goccy/linuxwasm2go/p104.Fn6937
func Fn6937(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn7580 github.com/goccy/linuxwasm2go/p99.Fn7580
func Fn7580(*base.Module, int64, int64) int32
//go:linkname Fn7628 github.com/goccy/linuxwasm2go/p47.Fn7628
func Fn7628(*base.Module, int64, int64) int32
//go:linkname Fn7646 github.com/goccy/linuxwasm2go/p105.Fn7646
func Fn7646(*base.Module, int64)
//go:linkname Fn7835 github.com/goccy/linuxwasm2go/p68.Fn7835
func Fn7835(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7837 github.com/goccy/linuxwasm2go/p113.Fn7837
func Fn7837(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7893 github.com/goccy/linuxwasm2go/p108.Fn7893
func Fn7893(*base.Module, int64, int64, int32) int32
//go:linkname Fn7894 github.com/goccy/linuxwasm2go/p134.Fn7894
func Fn7894(*base.Module, int64) int32
//go:linkname Fn7895 github.com/goccy/linuxwasm2go/p98.Fn7895
func Fn7895(*base.Module, int64, int64) int32
//go:linkname Fn7898 github.com/goccy/linuxwasm2go/p98.Fn7898
func Fn7898(*base.Module, int64) int64
//go:linkname Fn7902 github.com/goccy/linuxwasm2go/p90.Fn7902
func Fn7902(*base.Module, int64) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7997 github.com/goccy/linuxwasm2go/p135.Fn7997
func Fn7997(*base.Module, int64, int64, int32) int32
//go:linkname Fn8032 github.com/goccy/linuxwasm2go/p134.Fn8032
func Fn8032(*base.Module, int64, int64, int64) int32
//go:linkname Fn8127 github.com/goccy/linuxwasm2go/p126.Fn8127
func Fn8127(*base.Module, int64, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p111.Fn8254
func Fn8254(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8406 github.com/goccy/linuxwasm2go/p113.Fn8406
func Fn8406(*base.Module, int64, int32) int32
//go:linkname Fn8695 github.com/goccy/linuxwasm2go/p122.Fn8695
func Fn8695(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8804 github.com/goccy/linuxwasm2go/p128.Fn8804
func Fn8804(*base.Module, int32, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8814 github.com/goccy/linuxwasm2go/p126.Fn8814
func Fn8814(*base.Module, int64, int64, int64)
//go:linkname Fn8850 github.com/goccy/linuxwasm2go/p24.Fn8850
func Fn8850(*base.Module, int64, int32) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8912 github.com/goccy/linuxwasm2go/p134.Fn8912
func Fn8912(*base.Module, int64, int64, int32)
//go:linkname Fn8913 github.com/goccy/linuxwasm2go/p133.Fn8913
func Fn8913(*base.Module, int64, int64) int32
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10034 github.com/goccy/linuxwasm2go/p122.Fn10034
func Fn10034(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10050 github.com/goccy/linuxwasm2go/p136.Fn10050
func Fn10050(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10749 github.com/goccy/linuxwasm2go/p113.Fn10749
func Fn10749(*base.Module, int64, int32)
//go:linkname Fn10786 github.com/goccy/linuxwasm2go/p114.Fn10786
func Fn10786(*base.Module, int64, int64)
//go:linkname Fn10787 github.com/goccy/linuxwasm2go/p88.Fn10787
func Fn10787(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10788 github.com/goccy/linuxwasm2go/p136.Fn10788
func Fn10788(*base.Module, int64, int64)
//go:linkname Fn10789 github.com/goccy/linuxwasm2go/p131.Fn10789
func Fn10789(*base.Module, int64, int64)
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10815 github.com/goccy/linuxwasm2go/p119.Fn10815
func Fn10815(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p101.Fn10824
func Fn10824(*base.Module, int64, int32)
//go:linkname Fn10926 github.com/goccy/linuxwasm2go/p137.Fn10926
func Fn10926(*base.Module, int64)
//go:linkname Fn11891 github.com/goccy/linuxwasm2go/p134.Fn11891
func Fn11891(*base.Module, int64, int32, int32)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p99.Fn12001
func Fn12001(*base.Module, int64, int64, int64, int32, int64, int32) int64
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
//go:linkname Fn12080 github.com/goccy/linuxwasm2go/p126.Fn12080
func Fn12080(*base.Module, int64, int32) int64
//go:linkname Fn12137 github.com/goccy/linuxwasm2go/p85.Fn12137
func Fn12137(*base.Module, int64, int64, int64) int64
//go:linkname Fn12149 github.com/goccy/linuxwasm2go/p105.Fn12149
func Fn12149(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12156 github.com/goccy/linuxwasm2go/p133.Fn12156
func Fn12156(*base.Module, int64)
//go:linkname Fn12157 github.com/goccy/linuxwasm2go/p72.Fn12157
func Fn12157(*base.Module, int64, int64, int64) int32
//go:linkname Fn12227 github.com/goccy/linuxwasm2go/p134.Fn12227
func Fn12227(*base.Module, int64, int64) int64
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12250 github.com/goccy/linuxwasm2go/p121.Fn12250
func Fn12250(*base.Module, int64)
//go:linkname Fn12323 github.com/goccy/linuxwasm2go/p67.Fn12323
func Fn12323(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn12328 github.com/goccy/linuxwasm2go/p67.Fn12328
func Fn12328(*base.Module, int64, int64)
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p116.Fn12335
func Fn12335(*base.Module, int64, int32, int32) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12372 github.com/goccy/linuxwasm2go/p88.Fn12372
func Fn12372(*base.Module, int64)
//go:linkname Fn12391 github.com/goccy/linuxwasm2go/p129.Fn12391
func Fn12391(*base.Module, int64, int32) int32
//go:linkname Fn12393 github.com/goccy/linuxwasm2go/p131.Fn12393
func Fn12393(*base.Module, int64, int32) int32
//go:linkname Fn12396 github.com/goccy/linuxwasm2go/p119.Fn12396
func Fn12396(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12397 github.com/goccy/linuxwasm2go/p109.Fn12397
func Fn12397(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12402 github.com/goccy/linuxwasm2go/p125.Fn12402
func Fn12402(*base.Module, int64)
//go:linkname Fn12404 github.com/goccy/linuxwasm2go/p135.Fn12404
func Fn12404(*base.Module, int64, int64) int32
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
//go:linkname Fn12439 github.com/goccy/linuxwasm2go/p54.Fn12439
func Fn12439(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn12444 github.com/goccy/linuxwasm2go/p100.Fn12444
func Fn12444(*base.Module, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn12445 github.com/goccy/linuxwasm2go/p126.Fn12445
func Fn12445(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12448 github.com/goccy/linuxwasm2go/p138.Fn12448
func Fn12448(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn12449 github.com/goccy/linuxwasm2go/p54.Fn12449
func Fn12449(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn13423 github.com/goccy/linuxwasm2go/p137.Fn13423
func Fn13423(*base.Module, int64, int64)
//go:linkname Fn13430 github.com/goccy/linuxwasm2go/p91.Fn13430
func Fn13430(*base.Module, int64, int64, int64) int32
//go:linkname Fn13443 github.com/goccy/linuxwasm2go/p115.Fn13443
func Fn13443(*base.Module, int64, int64, int64) int64
//go:linkname Fn13947 github.com/goccy/linuxwasm2go/p132.Fn13947
func Fn13947(*base.Module, int64, int64) int64
//go:linkname Fn14477 github.com/goccy/linuxwasm2go/p47.Fn14477
func Fn14477(*base.Module, int64, int32, int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p75.Fn14608
func Fn14608(*base.Module, int64, int32, int64) int32
//go:linkname Fn14768 github.com/goccy/linuxwasm2go/p73.Fn14768
func Fn14768(*base.Module, int64, int64)
//go:linkname Fn14844 github.com/goccy/linuxwasm2go/p94.Fn14844
func Fn14844(*base.Module, int64, int64, int32) int32
//go:linkname Fn14866 github.com/goccy/linuxwasm2go/p93.Fn14866
func Fn14866(*base.Module, int64, int64)
//go:linkname Fn14949 github.com/goccy/linuxwasm2go/p134.Fn14949
func Fn14949(*base.Module, int64, int32, int32)
//go:linkname Fn14970 github.com/goccy/linuxwasm2go/p114.Fn14970
func Fn14970(*base.Module, int64, int64, int32) int64
//go:linkname Fn14972 github.com/goccy/linuxwasm2go/p120.Fn14972
func Fn14972(*base.Module, int64, int64, int64)
//go:linkname Fn14973 github.com/goccy/linuxwasm2go/p91.Fn14973
func Fn14973(*base.Module, int64, int64)
//go:linkname Fn14975 github.com/goccy/linuxwasm2go/p79.Fn14975
func Fn14975(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14976 github.com/goccy/linuxwasm2go/p125.Fn14976
func Fn14976(*base.Module, int64, int64)
//go:linkname Fn14977 github.com/goccy/linuxwasm2go/p132.Fn14977
func Fn14977(*base.Module, int64, int64, int32)
//go:linkname Fn14990 github.com/goccy/linuxwasm2go/p128.Fn14990
func Fn14990(*base.Module, int64, int64)
//go:linkname Fn14996 github.com/goccy/linuxwasm2go/p111.Fn14996
func Fn14996(*base.Module, int64) int32
//go:linkname Fn15018 github.com/goccy/linuxwasm2go/p115.Fn15018
func Fn15018(*base.Module, int64, int32)
//go:linkname Fn15027 github.com/goccy/linuxwasm2go/p135.Fn15027
func Fn15027(*base.Module, int64)
//go:linkname Fn15028 github.com/goccy/linuxwasm2go/p118.Fn15028
func Fn15028(*base.Module, int64)
//go:linkname Fn15041 github.com/goccy/linuxwasm2go/p119.Fn15041
func Fn15041(*base.Module, int64, int64)
//go:linkname Fn15054 github.com/goccy/linuxwasm2go/p123.Fn15054
func Fn15054(*base.Module, int32, int64, int64)
//go:linkname Fn15057 github.com/goccy/linuxwasm2go/p138.Fn15057
func Fn15057(*base.Module, int32, int64)
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p116.Fn15740
func Fn15740(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15742 github.com/goccy/linuxwasm2go/p112.Fn15742
func Fn15742(*base.Module, int64, int32)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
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
//go:linkname Fn15956 github.com/goccy/linuxwasm2go/p125.Fn15956
func Fn15956(*base.Module, int64, int64, int64)
//go:linkname Fn15994 github.com/goccy/linuxwasm2go/p133.Fn15994
func Fn15994(*base.Module, int64)
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16257 github.com/goccy/linuxwasm2go/p98.Fn16257
func Fn16257(*base.Module, int64)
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
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16413 github.com/goccy/linuxwasm2go/p134.Fn16413
func Fn16413(*base.Module, int64, int64) int32
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16486 github.com/goccy/linuxwasm2go/p88.Fn16486
func Fn16486(*base.Module, int64, int64, int64) int32
//go:linkname Fn16487 github.com/goccy/linuxwasm2go/p95.Fn16487
func Fn16487(*base.Module, int64, int64, int32) int32
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
