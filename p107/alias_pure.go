//go:build !(linux || darwin) || !arm64 && !amd64

package p107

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
//go:linkname Fn223 github.com/goccy/linuxwasm2go/p137.Fn223
func Fn223(*base.Module, int64, int64) int64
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
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p137.Fn423
func Fn423(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn437 github.com/goccy/linuxwasm2go/p104.Fn437
func Fn437(*base.Module, int32, int32, int32, int64, int64) int32
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p138.Fn797
func Fn797(*base.Module, int64)
//go:linkname Fn925 github.com/goccy/linuxwasm2go/p127.Fn925
func Fn925(*base.Module, int64)
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn964 github.com/goccy/linuxwasm2go/p138.Fn964
func Fn964(*base.Module, int64, int64) int32
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn1013 github.com/goccy/linuxwasm2go/p111.Fn1013
func Fn1013(*base.Module, int64, int64, int64) int64
//go:linkname Fn1020 github.com/goccy/linuxwasm2go/p115.Fn1020
func Fn1020(*base.Module, int64, int32) int32
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p103.Fn1070
func Fn1070(*base.Module, int64, int32) int64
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
//go:linkname Fn1254 github.com/goccy/linuxwasm2go/p86.Fn1254
func Fn1254(*base.Module, int64) int32
//go:linkname Fn1284 github.com/goccy/linuxwasm2go/p105.Fn1284
func Fn1284(*base.Module, int64, int64)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p131.Fn1389
func Fn1389(*base.Module, int64, int64, int32)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p137.Fn1396
func Fn1396(*base.Module, int64) int64
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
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
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1504 github.com/goccy/linuxwasm2go/p112.Fn1504
func Fn1504(*base.Module)
//go:linkname Fn1505 github.com/goccy/linuxwasm2go/p136.Fn1505
func Fn1505(*base.Module) int32
//go:linkname Fn1506 github.com/goccy/linuxwasm2go/p125.Fn1506
func Fn1506(*base.Module)
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1525 github.com/goccy/linuxwasm2go/p127.Fn1525
func Fn1525(*base.Module, int64) int32
//go:linkname Fn1530 github.com/goccy/linuxwasm2go/p134.Fn1530
func Fn1530(*base.Module, int64)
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
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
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
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p135.Fn1620
func Fn1620(*base.Module)
//go:linkname Fn1621 github.com/goccy/linuxwasm2go/p135.Fn1621
func Fn1621(*base.Module)
//go:linkname Fn1650 github.com/goccy/linuxwasm2go/p136.Fn1650
func Fn1650(*base.Module, int64, int64, int64) int32
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p78.Fn1675
func Fn1675(*base.Module, int32, int64)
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
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1920 github.com/goccy/linuxwasm2go/p84.Fn1920
func Fn1920(*base.Module)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p111.Fn1971
func Fn1971(*base.Module)
//go:linkname Fn1972 github.com/goccy/linuxwasm2go/p121.Fn1972
func Fn1972(*base.Module, int64)
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p74.Fn1973
func Fn1973(*base.Module, int32)
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p102.Fn1975
func Fn1975(*base.Module, int64) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2276 github.com/goccy/linuxwasm2go/p117.Fn2276
func Fn2276(*base.Module, int32, int64) int32
//go:linkname Fn2344 github.com/goccy/linuxwasm2go/p130.Fn2344
func Fn2344(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2702 github.com/goccy/linuxwasm2go/p138.Fn2702
func Fn2702(*base.Module, int64, int32)
//go:linkname Fn2712 github.com/goccy/linuxwasm2go/p57.Fn2712
func Fn2712(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2840 github.com/goccy/linuxwasm2go/p98.Fn2840
func Fn2840(*base.Module, int32)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2855 github.com/goccy/linuxwasm2go/p138.Fn2855
func Fn2855(*base.Module, int64, int64, int64) int64
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p103.Fn2857
func Fn2857(*base.Module, int64, int64, int64) int32
//go:linkname Fn2899 github.com/goccy/linuxwasm2go/p113.Fn2899
func Fn2899(*base.Module, int64, int64, int64) int64
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn3011 github.com/goccy/linuxwasm2go/p128.Fn3011
func Fn3011(*base.Module, int64, int32, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p69.Fn3171
func Fn3171(*base.Module, int64, int64)
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3306 github.com/goccy/linuxwasm2go/p121.Fn3306
func Fn3306(*base.Module, int64, int64, int64)
//go:linkname Fn3323 github.com/goccy/linuxwasm2go/p85.Fn3323
func Fn3323(*base.Module, int64, int64, int32)
//go:linkname Fn3324 github.com/goccy/linuxwasm2go/p120.Fn3324
func Fn3324(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p85.Fn3392
func Fn3392(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p58.Fn3486
func Fn3486(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p97.Fn3494
func Fn3494(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn3690 github.com/goccy/linuxwasm2go/p114.Fn3690
func Fn3690(*base.Module, int64)
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3761 github.com/goccy/linuxwasm2go/p111.Fn3761
func Fn3761(*base.Module, int64, int32)
//go:linkname Fn3785 github.com/goccy/linuxwasm2go/p121.Fn3785
func Fn3785(*base.Module, int64)
//go:linkname Fn3939 github.com/goccy/linuxwasm2go/p112.Fn3939
func Fn3939(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4047 github.com/goccy/linuxwasm2go/p108.Fn4047
func Fn4047(*base.Module, int64) int32
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p80.Fn4056
func Fn4056(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p101.Fn4073
func Fn4073(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4164 github.com/goccy/linuxwasm2go/p131.Fn4164
func Fn4164(*base.Module, int64, int32) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p137.Fn4191
func Fn4191(*base.Module, int64)
//go:linkname Fn4193 github.com/goccy/linuxwasm2go/p110.Fn4193
func Fn4193(*base.Module, int32, int64, int32, int64, int64, int64) int32
//go:linkname Fn4246 github.com/goccy/linuxwasm2go/p119.Fn4246
func Fn4246(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p130.Fn4281
func Fn4281(*base.Module, int64, int32, int32)
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4408 github.com/goccy/linuxwasm2go/p126.Fn4408
func Fn4408(*base.Module, int64, int32)
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p134.Fn4417
func Fn4417(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p123.Fn4424
func Fn4424(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4433 github.com/goccy/linuxwasm2go/p121.Fn4433
func Fn4433(*base.Module, int64, int64)
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p89.Fn4442
func Fn4442(*base.Module, int64, int32) int32
//go:linkname Fn4468 github.com/goccy/linuxwasm2go/p132.Fn4468
func Fn4468(*base.Module, int64)
//go:linkname Fn4500 github.com/goccy/linuxwasm2go/p131.Fn4500
func Fn4500(*base.Module, int32) int64
//go:linkname Fn4528 github.com/goccy/linuxwasm2go/p123.Fn4528
func Fn4528(*base.Module, int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p127.Fn4531
func Fn4531(*base.Module, int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4542 github.com/goccy/linuxwasm2go/p93.Fn4542
func Fn4542(*base.Module, int64) int64
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4655 github.com/goccy/linuxwasm2go/p116.Fn4655
func Fn4655(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4826 github.com/goccy/linuxwasm2go/p101.Fn4826
func Fn4826(*base.Module, int64, int64) int32
//go:linkname Fn4850 github.com/goccy/linuxwasm2go/p125.Fn4850
func Fn4850(*base.Module, int64, int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4889 github.com/goccy/linuxwasm2go/p95.Fn4889
func Fn4889(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p98.Fn4890
func Fn4890(*base.Module, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4998 github.com/goccy/linuxwasm2go/p44.Fn4998
func Fn4998(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5018 github.com/goccy/linuxwasm2go/p137.Fn5018
func Fn5018(*base.Module)
//go:linkname Fn5263 github.com/goccy/linuxwasm2go/p65.Fn5263
func Fn5263(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5412 github.com/goccy/linuxwasm2go/p119.Fn5412
func Fn5412(*base.Module, int64, int64, int64, int32)
//go:linkname Fn5474 github.com/goccy/linuxwasm2go/p111.Fn5474
func Fn5474(*base.Module, int64, int64)
//go:linkname Fn5477 github.com/goccy/linuxwasm2go/p103.Fn5477
func Fn5477(*base.Module, int64, int64, int32)
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p131.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5717 github.com/goccy/linuxwasm2go/p136.Fn5717
func Fn5717(*base.Module, int64)
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5876 github.com/goccy/linuxwasm2go/p135.Fn5876
func Fn5876(*base.Module, int64, int64)
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn6012 github.com/goccy/linuxwasm2go/p94.Fn6012
func Fn6012(*base.Module, int64, int64, int64) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p62.Fn6110
func Fn6110(*base.Module, int64, int64, int64) int32
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p134.Fn6146
func Fn6146(*base.Module, int64, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6221 github.com/goccy/linuxwasm2go/p44.Fn6221
func Fn6221(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6402 github.com/goccy/linuxwasm2go/p9.Fn6402
func Fn6402(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6410 github.com/goccy/linuxwasm2go/p9.Fn6410
func Fn6410(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6518 github.com/goccy/linuxwasm2go/p115.Fn6518
func Fn6518(*base.Module, int64, int64) int32
//go:linkname Fn7049 github.com/goccy/linuxwasm2go/p135.Fn7049
func Fn7049(*base.Module, int64)
//go:linkname Fn7061 github.com/goccy/linuxwasm2go/p73.Fn7061
func Fn7061(*base.Module, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn7098 github.com/goccy/linuxwasm2go/p95.Fn7098
func Fn7098(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn7099 github.com/goccy/linuxwasm2go/p90.Fn7099
func Fn7099(*base.Module, int64, int64) int32
//go:linkname Fn7102 github.com/goccy/linuxwasm2go/p113.Fn7102
func Fn7102(*base.Module, int64, int32)
//go:linkname Fn7110 github.com/goccy/linuxwasm2go/p91.Fn7110
func Fn7110(*base.Module, int64)
//go:linkname Fn7148 github.com/goccy/linuxwasm2go/p84.Fn7148
func Fn7148(*base.Module, int64, int64, int64, int64, int32, int64)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7224 github.com/goccy/linuxwasm2go/p79.Fn7224
func Fn7224(*base.Module, int64, int64, int32) int32
//go:linkname Fn7229 github.com/goccy/linuxwasm2go/p130.Fn7229
func Fn7229(*base.Module, int64)
//go:linkname Fn7232 github.com/goccy/linuxwasm2go/p135.Fn7232
func Fn7232(*base.Module, int64)
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p109.Fn7462
func Fn7462(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7467 github.com/goccy/linuxwasm2go/p111.Fn7467
func Fn7467(*base.Module, int64, int64, int64) int32
//go:linkname Fn7468 github.com/goccy/linuxwasm2go/p104.Fn7468
func Fn7468(*base.Module, int64, int64, int64, int32)
//go:linkname Fn7490 github.com/goccy/linuxwasm2go/p84.Fn7490
func Fn7490(*base.Module, int64, int64, int32)
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7617 github.com/goccy/linuxwasm2go/p123.Fn7617
func Fn7617(*base.Module, int64, int64) int32
//go:linkname Fn7963 github.com/goccy/linuxwasm2go/p135.Fn7963
func Fn7963(*base.Module, int64, int64) int32
//go:linkname Fn7981 github.com/goccy/linuxwasm2go/p134.Fn7981
func Fn7981(*base.Module, int64) int32
//go:linkname Fn7997 github.com/goccy/linuxwasm2go/p135.Fn7997
func Fn7997(*base.Module, int64, int64, int32) int32
//go:linkname Fn8038 github.com/goccy/linuxwasm2go/p136.Fn8038
func Fn8038(*base.Module, int64, int64)
//go:linkname Fn8125 github.com/goccy/linuxwasm2go/p123.Fn8125
func Fn8125(*base.Module, int64, int64, int32) int64
//go:linkname Fn8126 github.com/goccy/linuxwasm2go/p123.Fn8126
func Fn8126(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn8127 github.com/goccy/linuxwasm2go/p126.Fn8127
func Fn8127(*base.Module, int64, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8306 github.com/goccy/linuxwasm2go/p131.Fn8306
func Fn8306(*base.Module, int64)
//go:linkname Fn8401 github.com/goccy/linuxwasm2go/p58.Fn8401
func Fn8401(*base.Module, int64) int32
//go:linkname Fn8430 github.com/goccy/linuxwasm2go/p123.Fn8430
func Fn8430(*base.Module, int64, int32)
//go:linkname Fn8432 github.com/goccy/linuxwasm2go/p131.Fn8432
func Fn8432(*base.Module, int64)
//go:linkname Fn8495 github.com/goccy/linuxwasm2go/p106.Fn8495
func Fn8495(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p122.Fn8722
func Fn8722(*base.Module, int64, int64, int64) int64
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8735 github.com/goccy/linuxwasm2go/p123.Fn8735
func Fn8735(*base.Module, int64)
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8763 github.com/goccy/linuxwasm2go/p126.Fn8763
func Fn8763(*base.Module, int64, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8819 github.com/goccy/linuxwasm2go/p57.Fn8819
func Fn8819(*base.Module, int64, int64, int64)
//go:linkname Fn8820 github.com/goccy/linuxwasm2go/p102.Fn8820
func Fn8820(*base.Module, int64, int64)
//go:linkname Fn8823 github.com/goccy/linuxwasm2go/p51.Fn8823
func Fn8823(*base.Module, int64, int64, int64)
//go:linkname Fn8824 github.com/goccy/linuxwasm2go/p76.Fn8824
func Fn8824(*base.Module, int64, int64)
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8998 github.com/goccy/linuxwasm2go/p95.Fn8998
func Fn8998(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn9023 github.com/goccy/linuxwasm2go/p99.Fn9023
func Fn9023(*base.Module, int64) int32
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p137.Fn9024
func Fn9024(*base.Module, int64)
//go:linkname Fn9273 github.com/goccy/linuxwasm2go/p114.Fn9273
func Fn9273(*base.Module, int64, int64, int64)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9385 github.com/goccy/linuxwasm2go/p120.Fn9385
func Fn9385(*base.Module, int64, int64)
//go:linkname Fn9388 github.com/goccy/linuxwasm2go/p91.Fn9388
func Fn9388(*base.Module, int32, int32, int32)
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p137.Fn9471
func Fn9471(*base.Module, int64, int64)
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9662 github.com/goccy/linuxwasm2go/p97.Fn9662
func Fn9662(*base.Module, int64, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9722 github.com/goccy/linuxwasm2go/p138.Fn9722
func Fn9722(*base.Module, int64)
//go:linkname Fn9928 github.com/goccy/linuxwasm2go/p133.Fn9928
func Fn9928(*base.Module, int64)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10036 github.com/goccy/linuxwasm2go/p129.Fn10036
func Fn10036(*base.Module, int64, int64, int64) int32
//go:linkname Fn10050 github.com/goccy/linuxwasm2go/p136.Fn10050
func Fn10050(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10146 github.com/goccy/linuxwasm2go/p28.Fn10146
func Fn10146(*base.Module, int64, int32) int32
//go:linkname Fn10149 github.com/goccy/linuxwasm2go/p132.Fn10149
func Fn10149(*base.Module, int64, int64) int32
//go:linkname Fn10150 github.com/goccy/linuxwasm2go/p63.Fn10150
func Fn10150(*base.Module, int64, int64) int32
//go:linkname Fn10156 github.com/goccy/linuxwasm2go/p46.Fn10156
func Fn10156(*base.Module, int64)
//go:linkname Fn10211 github.com/goccy/linuxwasm2go/p98.Fn10211
func Fn10211(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10404 github.com/goccy/linuxwasm2go/p95.Fn10404
func Fn10404(*base.Module, int64) int64
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p93.Fn10439
func Fn10439(*base.Module, int64, int32, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10481 github.com/goccy/linuxwasm2go/p109.Fn10481
func Fn10481(*base.Module, int64)
//go:linkname Fn10633 github.com/goccy/linuxwasm2go/p50.Fn10633
func Fn10633(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn10650 github.com/goccy/linuxwasm2go/p48.Fn10650
func Fn10650(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn10651 github.com/goccy/linuxwasm2go/p100.Fn10651
func Fn10651(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn10751 github.com/goccy/linuxwasm2go/p78.Fn10751
func Fn10751(*base.Module, int64)
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p110.Fn10837
func Fn10837(*base.Module, int64) int32
//go:linkname Fn11141 github.com/goccy/linuxwasm2go/p114.Fn11141
func Fn11141(*base.Module, int64, int64, int32)
//go:linkname Fn11224 github.com/goccy/linuxwasm2go/p133.Fn11224
func Fn11224(*base.Module, int64)
//go:linkname Fn11443 github.com/goccy/linuxwasm2go/p135.Fn11443
func Fn11443(*base.Module, int64, int32)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p136.Fn11456
func Fn11456(*base.Module, int64, int32)
//go:linkname Fn11469 github.com/goccy/linuxwasm2go/p64.Fn11469
func Fn11469(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p85.Fn11574
func Fn11574(*base.Module, int32, int64) int32
//go:linkname Fn11575 github.com/goccy/linuxwasm2go/p125.Fn11575
func Fn11575(*base.Module, int32)
//go:linkname Fn11888 github.com/goccy/linuxwasm2go/p73.Fn11888
func Fn11888(*base.Module, int64, int64, int64)
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11968 github.com/goccy/linuxwasm2go/p91.Fn11968
func Fn11968(*base.Module, int64, int64) int32
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11986 github.com/goccy/linuxwasm2go/p129.Fn11986
func Fn11986(*base.Module, int64, int32, int32) int64
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p99.Fn12001
func Fn12001(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn12021 github.com/goccy/linuxwasm2go/p91.Fn12021
func Fn12021(*base.Module, int64, int64, int32)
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
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12084 github.com/goccy/linuxwasm2go/p77.Fn12084
func Fn12084(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12132 github.com/goccy/linuxwasm2go/p127.Fn12132
func Fn12132(*base.Module, int64, int32) int32
//go:linkname Fn12140 github.com/goccy/linuxwasm2go/p116.Fn12140
func Fn12140(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn12143 github.com/goccy/linuxwasm2go/p118.Fn12143
func Fn12143(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn12146 github.com/goccy/linuxwasm2go/p100.Fn12146
func Fn12146(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12275 github.com/goccy/linuxwasm2go/p130.Fn12275
func Fn12275(*base.Module, int64, int64)
//go:linkname Fn12323 github.com/goccy/linuxwasm2go/p67.Fn12323
func Fn12323(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn12328 github.com/goccy/linuxwasm2go/p67.Fn12328
func Fn12328(*base.Module, int64, int64)
//go:linkname Fn12334 github.com/goccy/linuxwasm2go/p97.Fn12334
func Fn12334(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12354 github.com/goccy/linuxwasm2go/p53.Fn12354
func Fn12354(*base.Module, int64) int32
//go:linkname Fn12358 github.com/goccy/linuxwasm2go/p45.Fn12358
func Fn12358(*base.Module, int64, int32, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn12979 github.com/goccy/linuxwasm2go/p112.Fn12979
func Fn12979(*base.Module, int64, int64)
//go:linkname Fn12982 github.com/goccy/linuxwasm2go/p79.Fn12982
func Fn12982(*base.Module, int64) int32
//go:linkname Fn12986 github.com/goccy/linuxwasm2go/p101.Fn12986
func Fn12986(*base.Module, int64, int64, int64) int32
//go:linkname Fn13021 github.com/goccy/linuxwasm2go/p128.Fn13021
func Fn13021(*base.Module, int64)
//go:linkname Fn13107 github.com/goccy/linuxwasm2go/p128.Fn13107
func Fn13107(*base.Module, int64, int32) int32
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13210 github.com/goccy/linuxwasm2go/p136.Fn13210
func Fn13210(*base.Module, int64)
//go:linkname Fn13231 github.com/goccy/linuxwasm2go/p119.Fn13231
func Fn13231(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn13246 github.com/goccy/linuxwasm2go/p123.Fn13246
func Fn13246(*base.Module, int64, int64) int32
//go:linkname Fn13280 github.com/goccy/linuxwasm2go/p97.Fn13280
func Fn13280(*base.Module, int64, int64, int64)
//go:linkname Fn13295 github.com/goccy/linuxwasm2go/p128.Fn13295
func Fn13295(*base.Module, int64, int64) int32
//go:linkname Fn13296 github.com/goccy/linuxwasm2go/p118.Fn13296
func Fn13296(*base.Module, int64, int64, int64) int32
//go:linkname Fn13301 github.com/goccy/linuxwasm2go/p130.Fn13301
func Fn13301(*base.Module, int64, int64, int64)
//go:linkname Fn13341 github.com/goccy/linuxwasm2go/p86.Fn13341
func Fn13341(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn13391 github.com/goccy/linuxwasm2go/p91.Fn13391
func Fn13391(*base.Module, int64, int64, int64) int32
//go:linkname Fn13396 github.com/goccy/linuxwasm2go/p86.Fn13396
func Fn13396(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn13443 github.com/goccy/linuxwasm2go/p115.Fn13443
func Fn13443(*base.Module, int64, int64, int64) int64
//go:linkname Fn13471 github.com/goccy/linuxwasm2go/p87.Fn13471
func Fn13471(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p61.Fn13512
func Fn13512(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64, int64) int32
//go:linkname Fn13516 github.com/goccy/linuxwasm2go/p101.Fn13516
func Fn13516(*base.Module, int64, int32, int64) int64
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p122.Fn13569
func Fn13569(*base.Module, int64, int64)
//go:linkname Fn13570 github.com/goccy/linuxwasm2go/p73.Fn13570
func Fn13570(*base.Module, int64, int64)
//go:linkname Fn13703 github.com/goccy/linuxwasm2go/p85.Fn13703
func Fn13703(*base.Module, int64, int64) int64
//go:linkname Fn14018 github.com/goccy/linuxwasm2go/p63.Fn14018
func Fn14018(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14082 github.com/goccy/linuxwasm2go/p137.Fn14082
func Fn14082(*base.Module, int64)
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p136.Fn14309
func Fn14309(*base.Module, int64, int32)
//go:linkname Fn14322 github.com/goccy/linuxwasm2go/p86.Fn14322
func Fn14322(*base.Module, int64, int64, int32) int64
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p47.Fn14455
func Fn14455(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p137.Fn14475
func Fn14475(*base.Module, int64, int32) int64
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p99.Fn14563
func Fn14563(*base.Module, int64, int32)
//go:linkname Fn14575 github.com/goccy/linuxwasm2go/p126.Fn14575
func Fn14575(*base.Module, int64, int64) int64
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p85.Fn14578
func Fn14578(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14652 github.com/goccy/linuxwasm2go/p138.Fn14652
func Fn14652(*base.Module, int64)
//go:linkname Fn14675 github.com/goccy/linuxwasm2go/p94.Fn14675
func Fn14675(*base.Module, int64, int32) int32
//go:linkname Fn15220 github.com/goccy/linuxwasm2go/p127.Fn15220
func Fn15220(*base.Module, int64, int64) int64
//go:linkname Fn15221 github.com/goccy/linuxwasm2go/p123.Fn15221
func Fn15221(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn15335 github.com/goccy/linuxwasm2go/p108.Fn15335
func Fn15335(*base.Module, int64, int32)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15951 github.com/goccy/linuxwasm2go/p53.Fn15951
func Fn15951(*base.Module, int64) int32
//go:linkname Fn15985 github.com/goccy/linuxwasm2go/p109.Fn15985
func Fn15985(*base.Module, int64, int32, int32) int32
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
//go:linkname Fn16114 github.com/goccy/linuxwasm2go/p128.Fn16114
func Fn16114(*base.Module, int64, int64) int64
//go:linkname Fn16121 github.com/goccy/linuxwasm2go/p133.Fn16121
func Fn16121(*base.Module, int64)
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16264 github.com/goccy/linuxwasm2go/p124.Fn16264
func Fn16264(*base.Module, int64, int64, int64) int32
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16278 github.com/goccy/linuxwasm2go/p133.Fn16278
func Fn16278(*base.Module, int64)
//go:linkname Fn16279 github.com/goccy/linuxwasm2go/p122.Fn16279
func Fn16279(*base.Module, int64) int64
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16292 github.com/goccy/linuxwasm2go/p108.Fn16292
func Fn16292(*base.Module, int64)
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16298 github.com/goccy/linuxwasm2go/p136.Fn16298
func Fn16298(*base.Module, int64)
//go:linkname Fn16360 github.com/goccy/linuxwasm2go/p136.Fn16360
func Fn16360(*base.Module, int64)
//go:linkname Fn16365 github.com/goccy/linuxwasm2go/p138.Fn16365
func Fn16365(*base.Module, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16388 github.com/goccy/linuxwasm2go/p84.Fn16388
func Fn16388(*base.Module, int64, int64, int64, int64, int64) int64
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
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16469 github.com/goccy/linuxwasm2go/p130.Fn16469
func Fn16469(*base.Module, int64, int64, int64) int64
//go:linkname Fn16470 github.com/goccy/linuxwasm2go/p129.Fn16470
func Fn16470(*base.Module, int64, int64, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
