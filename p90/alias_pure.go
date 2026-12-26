//go:build !(linux || darwin) || !arm64 && !amd64

package p90

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn159 github.com/goccy/linuxwasm2go/p137.Fn159
func Fn159(*base.Module, int32, int32)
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
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p137.Fn423
func Fn423(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn440 github.com/goccy/linuxwasm2go/p107.Fn440
func Fn440(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn441 github.com/goccy/linuxwasm2go/p103.Fn441
func Fn441(*base.Module, int32, int64, int32) int32
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn482 github.com/goccy/linuxwasm2go/p131.Fn482
func Fn482(*base.Module, int32)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn538 github.com/goccy/linuxwasm2go/p124.Fn538
func Fn538(*base.Module, int64, int64, int32) int32
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p114.Fn555
func Fn555(*base.Module, int64)
//go:linkname Fn575 github.com/goccy/linuxwasm2go/p135.Fn575
func Fn575(*base.Module, int64, int64) int64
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
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn842 github.com/goccy/linuxwasm2go/p136.Fn842
func Fn842(*base.Module, int32) int64
//go:linkname Fn848 github.com/goccy/linuxwasm2go/p136.Fn848
func Fn848(*base.Module, int64, int32) int64
//go:linkname Fn850 github.com/goccy/linuxwasm2go/p135.Fn850
func Fn850(*base.Module, int32) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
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
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p109.Fn1046
func Fn1046(*base.Module, int32) int32
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p138.Fn1050
func Fn1050(*base.Module, int64)
//go:linkname Fn1054 github.com/goccy/linuxwasm2go/p106.Fn1054
func Fn1054(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1061 github.com/goccy/linuxwasm2go/p135.Fn1061
func Fn1061(*base.Module, int64)
//go:linkname Fn1065 github.com/goccy/linuxwasm2go/p124.Fn1065
func Fn1065(*base.Module, int64, int64, int32)
//go:linkname Fn1076 github.com/goccy/linuxwasm2go/p104.Fn1076
func Fn1076(*base.Module, int64, int32)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p67.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1167 github.com/goccy/linuxwasm2go/p89.Fn1167
func Fn1167(*base.Module, int64)
//go:linkname Fn1170 github.com/goccy/linuxwasm2go/p101.Fn1170
func Fn1170(*base.Module, int64) int32
//go:linkname Fn1171 github.com/goccy/linuxwasm2go/p113.Fn1171
func Fn1171(*base.Module, int64, int64) int32
//go:linkname Fn1189 github.com/goccy/linuxwasm2go/p45.Fn1189
func Fn1189(*base.Module, int64, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p79.Fn1242
func Fn1242(*base.Module, int64, int64, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p132.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p134.Fn1383
func Fn1383(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p133.Fn1402
func Fn1402(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1412 github.com/goccy/linuxwasm2go/p133.Fn1412
func Fn1412(*base.Module, int64, int32, int64) int64
//go:linkname Fn1444 github.com/goccy/linuxwasm2go/p112.Fn1444
func Fn1444(*base.Module, int64, int32, int32)
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p76.Fn1445
func Fn1445(*base.Module, int64, int32, int32, int32, int64, int32)
//go:linkname Fn1449 github.com/goccy/linuxwasm2go/p133.Fn1449
func Fn1449(*base.Module, int64)
//go:linkname Fn1450 github.com/goccy/linuxwasm2go/p135.Fn1450
func Fn1450(*base.Module, int64) int64
//go:linkname Fn1451 github.com/goccy/linuxwasm2go/p135.Fn1451
func Fn1451(*base.Module, int64, int64)
//go:linkname Fn1452 github.com/goccy/linuxwasm2go/p134.Fn1452
func Fn1452(*base.Module, int64)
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
//go:linkname Fn1504 github.com/goccy/linuxwasm2go/p112.Fn1504
func Fn1504(*base.Module)
//go:linkname Fn1505 github.com/goccy/linuxwasm2go/p136.Fn1505
func Fn1505(*base.Module) int32
//go:linkname Fn1506 github.com/goccy/linuxwasm2go/p125.Fn1506
func Fn1506(*base.Module)
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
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
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1587 github.com/goccy/linuxwasm2go/p108.Fn1587
func Fn1587(*base.Module, int64)
//go:linkname Fn1589 github.com/goccy/linuxwasm2go/p78.Fn1589
func Fn1589(*base.Module, int32, int64, int64) int32
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1613 github.com/goccy/linuxwasm2go/p132.Fn1613
func Fn1613(*base.Module, int64, int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p135.Fn1620
func Fn1620(*base.Module)
//go:linkname Fn1621 github.com/goccy/linuxwasm2go/p135.Fn1621
func Fn1621(*base.Module)
//go:linkname Fn1650 github.com/goccy/linuxwasm2go/p136.Fn1650
func Fn1650(*base.Module, int64, int64, int64) int32
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p73.Fn1763
func Fn1763(*base.Module)
//go:linkname Fn1772 github.com/goccy/linuxwasm2go/p111.Fn1772
func Fn1772(*base.Module, int64, int64, int64) int32
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1801 github.com/goccy/linuxwasm2go/p99.Fn1801
func Fn1801(*base.Module, int64, int64) int32
//go:linkname Fn1825 github.com/goccy/linuxwasm2go/p137.Fn1825
func Fn1825(*base.Module, int64) int32
//go:linkname Fn1830 github.com/goccy/linuxwasm2go/p109.Fn1830
func Fn1830(*base.Module, int64, int64) int32
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1877 github.com/goccy/linuxwasm2go/p135.Fn1877
func Fn1877(*base.Module, int64) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1900 github.com/goccy/linuxwasm2go/p138.Fn1900
func Fn1900(*base.Module, int64, int64)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn2064 github.com/goccy/linuxwasm2go/p136.Fn2064
func Fn2064(*base.Module, int64)
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p70.Fn2128
func Fn2128(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2276 github.com/goccy/linuxwasm2go/p117.Fn2276
func Fn2276(*base.Module, int32, int64) int32
//go:linkname Fn2325 github.com/goccy/linuxwasm2go/p132.Fn2325
func Fn2325(*base.Module, int64, int64) int64
//go:linkname Fn2344 github.com/goccy/linuxwasm2go/p130.Fn2344
func Fn2344(*base.Module, int64)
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
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p103.Fn2857
func Fn2857(*base.Module, int64, int64, int64) int32
//go:linkname Fn2877 github.com/goccy/linuxwasm2go/p109.Fn2877
func Fn2877(*base.Module, int64, int64, int32, int32, int64) int64
//go:linkname Fn2910 github.com/goccy/linuxwasm2go/p120.Fn2910
func Fn2910(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3199 github.com/goccy/linuxwasm2go/p108.Fn3199
func Fn3199(*base.Module, int64, int64) int32
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p100.Fn3203
func Fn3203(*base.Module, int64, int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p100.Fn3204
func Fn3204(*base.Module, int64, int64) int32
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p72.Fn3398
func Fn3398(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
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
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3846 github.com/goccy/linuxwasm2go/p81.Fn3846
func Fn3846(*base.Module, int64) int64
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p103.Fn3872
func Fn3872(*base.Module, int64) int32
//go:linkname Fn3880 github.com/goccy/linuxwasm2go/p99.Fn3880
func Fn3880(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3985 github.com/goccy/linuxwasm2go/p17.Fn3985
func Fn3985(*base.Module, int64) int64
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p137.Fn3986
func Fn3986(*base.Module, int64, int64)
//go:linkname Fn3991 github.com/goccy/linuxwasm2go/p102.Fn3991
func Fn3991(*base.Module, int32, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p101.Fn4073
func Fn4073(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p101.Fn4179
func Fn4179(*base.Module, int64, int32, int64) int32
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p137.Fn4191
func Fn4191(*base.Module, int64)
//go:linkname Fn4201 github.com/goccy/linuxwasm2go/p132.Fn4201
func Fn4201(*base.Module, int64, int64, int64) int64
//go:linkname Fn4204 github.com/goccy/linuxwasm2go/p135.Fn4204
func Fn4204(*base.Module, int64, int64, int64) int64
//go:linkname Fn4205 github.com/goccy/linuxwasm2go/p132.Fn4205
func Fn4205(*base.Module, int64, int64) int64
//go:linkname Fn4208 github.com/goccy/linuxwasm2go/p99.Fn4208
func Fn4208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p131.Fn4213
func Fn4213(*base.Module, int64, int64) int64
//go:linkname Fn4238 github.com/goccy/linuxwasm2go/p100.Fn4238
func Fn4238(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4254 github.com/goccy/linuxwasm2go/p67.Fn4254
func Fn4254(*base.Module, int64) int32
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4326 github.com/goccy/linuxwasm2go/p136.Fn4326
func Fn4326(*base.Module, int64)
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
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p98.Fn4370
func Fn4370(*base.Module, int64, int64)
//go:linkname Fn4371 github.com/goccy/linuxwasm2go/p121.Fn4371
func Fn4371(*base.Module, int64, int64)
//go:linkname Fn4382 github.com/goccy/linuxwasm2go/p108.Fn4382
func Fn4382(*base.Module, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4400 github.com/goccy/linuxwasm2go/p135.Fn4400
func Fn4400(*base.Module, int64)
//go:linkname Fn4402 github.com/goccy/linuxwasm2go/p134.Fn4402
func Fn4402(*base.Module, int64, int32)
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p134.Fn4417
func Fn4417(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4495 github.com/goccy/linuxwasm2go/p137.Fn4495
func Fn4495(*base.Module, int32) int64
//go:linkname Fn4500 github.com/goccy/linuxwasm2go/p131.Fn4500
func Fn4500(*base.Module, int32) int64
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4542 github.com/goccy/linuxwasm2go/p93.Fn4542
func Fn4542(*base.Module, int64) int64
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p120.Fn4556
func Fn4556(*base.Module, int64, int64)
//go:linkname Fn4557 github.com/goccy/linuxwasm2go/p124.Fn4557
func Fn4557(*base.Module, int64)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4640 github.com/goccy/linuxwasm2go/p120.Fn4640
func Fn4640(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4739 github.com/goccy/linuxwasm2go/p132.Fn4739
func Fn4739(*base.Module, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4792 github.com/goccy/linuxwasm2go/p87.Fn4792
func Fn4792(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn4866 github.com/goccy/linuxwasm2go/p138.Fn4866
func Fn4866(*base.Module, int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p124.Fn5035
func Fn5035(*base.Module, int64, int32) int32
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p135.Fn5207
func Fn5207(*base.Module, int64)
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5616 github.com/goccy/linuxwasm2go/p131.Fn5616
func Fn5616(*base.Module, int64)
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p130.Fn5821
func Fn5821(*base.Module, int64)
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn6077 github.com/goccy/linuxwasm2go/p9.Fn6077
func Fn6077(*base.Module, int64, int64, int64, int32, int64, int32, int64, int32, int32, int32, int32) int64
//go:linkname Fn6093 github.com/goccy/linuxwasm2go/p130.Fn6093
func Fn6093(*base.Module, int64, int64, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6108 github.com/goccy/linuxwasm2go/p47.Fn6108
func Fn6108(*base.Module, int64) int32
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p9.Fn6119
func Fn6119(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p134.Fn6146
func Fn6146(*base.Module, int64, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6221 github.com/goccy/linuxwasm2go/p44.Fn6221
func Fn6221(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn6257 github.com/goccy/linuxwasm2go/p96.Fn6257
func Fn6257(*base.Module, int64, int64, int64, int32, int64, int32) int32
//go:linkname Fn6259 github.com/goccy/linuxwasm2go/p115.Fn6259
func Fn6259(*base.Module, int64, int64, int64) int64
//go:linkname Fn6265 github.com/goccy/linuxwasm2go/p39.Fn6265
func Fn6265(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p136.Fn6312
func Fn6312(*base.Module, int64, int32, int32) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p126.Fn6332
func Fn6332(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6335 github.com/goccy/linuxwasm2go/p130.Fn6335
func Fn6335(*base.Module, int32, int64) int64
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6356 github.com/goccy/linuxwasm2go/p79.Fn6356
func Fn6356(*base.Module, int64)
//go:linkname Fn6409 github.com/goccy/linuxwasm2go/p114.Fn6409
func Fn6409(*base.Module, int64, int64, int64) int32
//go:linkname Fn6438 github.com/goccy/linuxwasm2go/p105.Fn6438
func Fn6438(*base.Module, int64, int64, int64)
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p73.Fn6452
func Fn6452(*base.Module, int64, int64) int32
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p85.Fn6453
func Fn6453(*base.Module, int64, int64) int32
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6485 github.com/goccy/linuxwasm2go/p71.Fn6485
func Fn6485(*base.Module, int64, int64) int32
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p129.Fn6508
func Fn6508(*base.Module, int64) int32
//go:linkname Fn6806 github.com/goccy/linuxwasm2go/p113.Fn6806
func Fn6806(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p102.Fn6830
func Fn6830(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6831 github.com/goccy/linuxwasm2go/p120.Fn6831
func Fn6831(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p137.Fn7019
func Fn7019(*base.Module, int64, int64, int64, int64)
//go:linkname Fn7046 github.com/goccy/linuxwasm2go/p112.Fn7046
func Fn7046(*base.Module, int64, int64)
//go:linkname Fn7058 github.com/goccy/linuxwasm2go/p136.Fn7058
func Fn7058(*base.Module, int64)
//go:linkname Fn7059 github.com/goccy/linuxwasm2go/p132.Fn7059
func Fn7059(*base.Module, int64)
//go:linkname Fn7151 github.com/goccy/linuxwasm2go/p107.Fn7151
func Fn7151(*base.Module, int64, int64, int64, int64, int64, int64)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7233 github.com/goccy/linuxwasm2go/p133.Fn7233
func Fn7233(*base.Module, int64)
//go:linkname Fn7301 github.com/goccy/linuxwasm2go/p138.Fn7301
func Fn7301(*base.Module, int64)
//go:linkname Fn7317 github.com/goccy/linuxwasm2go/p130.Fn7317
func Fn7317(*base.Module, int64, int64, int32, int64, int64, int32) int32
//go:linkname Fn7378 github.com/goccy/linuxwasm2go/p100.Fn7378
func Fn7378(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn7418 github.com/goccy/linuxwasm2go/p86.Fn7418
func Fn7418(*base.Module, int64, int64, int64) int32
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7835 github.com/goccy/linuxwasm2go/p68.Fn7835
func Fn7835(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7837 github.com/goccy/linuxwasm2go/p113.Fn7837
func Fn7837(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7893 github.com/goccy/linuxwasm2go/p108.Fn7893
func Fn7893(*base.Module, int64, int64, int32) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7974 github.com/goccy/linuxwasm2go/p135.Fn7974
func Fn7974(*base.Module, int64, int64, int64) int32
//go:linkname Fn7981 github.com/goccy/linuxwasm2go/p134.Fn7981
func Fn7981(*base.Module, int64) int32
//go:linkname Fn7983 github.com/goccy/linuxwasm2go/p135.Fn7983
func Fn7983(*base.Module, int64, int64) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p134.Fn8022
func Fn8022(*base.Module, int64, int64)
//go:linkname Fn8127 github.com/goccy/linuxwasm2go/p126.Fn8127
func Fn8127(*base.Module, int64, int64)
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8313 github.com/goccy/linuxwasm2go/p109.Fn8313
func Fn8313(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8492 github.com/goccy/linuxwasm2go/p103.Fn8492
func Fn8492(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8588 github.com/goccy/linuxwasm2go/p136.Fn8588
func Fn8588(*base.Module, int64, int64, int64)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8850 github.com/goccy/linuxwasm2go/p24.Fn8850
func Fn8850(*base.Module, int64, int32) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn8950 github.com/goccy/linuxwasm2go/p117.Fn8950
func Fn8950(*base.Module, int64, int64) int32
//go:linkname Fn8951 github.com/goccy/linuxwasm2go/p67.Fn8951
func Fn8951(*base.Module, int64, int64) int32
//go:linkname Fn8952 github.com/goccy/linuxwasm2go/p134.Fn8952
func Fn8952(*base.Module, int64, int32) int32
//go:linkname Fn8957 github.com/goccy/linuxwasm2go/p85.Fn8957
func Fn8957(*base.Module, int64, int64) int32
//go:linkname Fn9125 github.com/goccy/linuxwasm2go/p137.Fn9125
func Fn9125(*base.Module, int64)
//go:linkname Fn9127 github.com/goccy/linuxwasm2go/p116.Fn9127
func Fn9127(*base.Module, int64, int64)
//go:linkname Fn9152 github.com/goccy/linuxwasm2go/p119.Fn9152
func Fn9152(*base.Module, int64, int64)
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p136.Fn9176
func Fn9176(*base.Module, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p135.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9618 github.com/goccy/linuxwasm2go/p82.Fn9618
func Fn9618(*base.Module, int64)
//go:linkname Fn9734 github.com/goccy/linuxwasm2go/p101.Fn9734
func Fn9734(*base.Module, int64, int64, int64, int64)
//go:linkname Fn9735 github.com/goccy/linuxwasm2go/p122.Fn9735
func Fn9735(*base.Module, int64, int64)
//go:linkname Fn9736 github.com/goccy/linuxwasm2go/p101.Fn9736
func Fn9736(*base.Module, int64, int64)
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p122.Fn9738
func Fn9738(*base.Module, int64, int64)
//go:linkname Fn9739 github.com/goccy/linuxwasm2go/p86.Fn9739
func Fn9739(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10437 github.com/goccy/linuxwasm2go/p137.Fn10437
func Fn10437(*base.Module, int32) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p66.Fn10477
func Fn10477(*base.Module, int64, int64, int64) int64
//go:linkname Fn10482 github.com/goccy/linuxwasm2go/p82.Fn10482
func Fn10482(*base.Module, int64, int32, int64) int32
//go:linkname Fn11481 github.com/goccy/linuxwasm2go/p75.Fn11481
func Fn11481(*base.Module, int64, int32) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p73.Fn11772
func Fn11772(*base.Module, int64, int32) int32
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12106 github.com/goccy/linuxwasm2go/p118.Fn12106
func Fn12106(*base.Module, int64)
//go:linkname Fn12173 github.com/goccy/linuxwasm2go/p121.Fn12173
func Fn12173(*base.Module, int64, int64) int32
//go:linkname Fn12221 github.com/goccy/linuxwasm2go/p121.Fn12221
func Fn12221(*base.Module, int64)
//go:linkname Fn12222 github.com/goccy/linuxwasm2go/p119.Fn12222
func Fn12222(*base.Module, int64)
//go:linkname Fn12287 github.com/goccy/linuxwasm2go/p75.Fn12287
func Fn12287(*base.Module, int64, int64) int64
//go:linkname Fn12290 github.com/goccy/linuxwasm2go/p79.Fn12290
func Fn12290(*base.Module, int64, int64) int32
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12333 github.com/goccy/linuxwasm2go/p118.Fn12333
func Fn12333(*base.Module, int64, int32, int32) int32
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p116.Fn12335
func Fn12335(*base.Module, int64, int32, int32) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12396 github.com/goccy/linuxwasm2go/p119.Fn12396
func Fn12396(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12402 github.com/goccy/linuxwasm2go/p125.Fn12402
func Fn12402(*base.Module, int64)
//go:linkname Fn12412 github.com/goccy/linuxwasm2go/p137.Fn12412
func Fn12412(*base.Module, int64)
//go:linkname Fn12413 github.com/goccy/linuxwasm2go/p122.Fn12413
func Fn12413(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p100.Fn13118
func Fn13118(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13479 github.com/goccy/linuxwasm2go/p59.Fn13479
func Fn13479(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn13777 github.com/goccy/linuxwasm2go/p83.Fn13777
func Fn13777(*base.Module, int64) int64
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13946 github.com/goccy/linuxwasm2go/p69.Fn13946
func Fn13946(*base.Module, int64, int64, int32)
//go:linkname Fn13949 github.com/goccy/linuxwasm2go/p77.Fn13949
func Fn13949(*base.Module, int64, int64, int64, int32)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p91.Fn14048
func Fn14048(*base.Module, int64, int64, int32, int32, int32, int64)
//go:linkname Fn14117 github.com/goccy/linuxwasm2go/p92.Fn14117
func Fn14117(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14768 github.com/goccy/linuxwasm2go/p73.Fn14768
func Fn14768(*base.Module, int64, int64)
//go:linkname Fn15234 github.com/goccy/linuxwasm2go/p127.Fn15234
func Fn15234(*base.Module, int64, int32) int32
//go:linkname Fn15491 github.com/goccy/linuxwasm2go/p65.Fn15491
func Fn15491(*base.Module, int64, int32, int64, int32, int64, int32, int32, int32, int32, int64, int32, int32, int64)
//go:linkname Fn15515 github.com/goccy/linuxwasm2go/p136.Fn15515
func Fn15515(*base.Module, int64, int64, int32)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn16000 github.com/goccy/linuxwasm2go/p70.Fn16000
func Fn16000(*base.Module, int64) int32
//go:linkname Fn16003 github.com/goccy/linuxwasm2go/p19.Fn16003
func Fn16003(*base.Module, int64) int32
//go:linkname Fn16005 github.com/goccy/linuxwasm2go/p57.Fn16005
func Fn16005(*base.Module, int64) int32
//go:linkname Fn16006 github.com/goccy/linuxwasm2go/p94.Fn16006
func Fn16006(*base.Module, int64) int32
//go:linkname Fn16007 github.com/goccy/linuxwasm2go/p74.Fn16007
func Fn16007(*base.Module, int64, int64, int32) int32
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16104 github.com/goccy/linuxwasm2go/p128.Fn16104
func Fn16104(*base.Module, int64) int64
//go:linkname Fn16108 github.com/goccy/linuxwasm2go/p125.Fn16108
func Fn16108(*base.Module, int64) int32
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16264 github.com/goccy/linuxwasm2go/p124.Fn16264
func Fn16264(*base.Module, int64, int64, int64) int32
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16375 github.com/goccy/linuxwasm2go/p100.Fn16375
func Fn16375(*base.Module, int64, int64, int64)
//go:linkname Fn16379 github.com/goccy/linuxwasm2go/p134.Fn16379
func Fn16379(*base.Module, int64) int64
//go:linkname Fn16380 github.com/goccy/linuxwasm2go/p136.Fn16380
func Fn16380(*base.Module, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16413 github.com/goccy/linuxwasm2go/p134.Fn16413
func Fn16413(*base.Module, int64, int64) int32
//go:linkname Fn16415 github.com/goccy/linuxwasm2go/p23.Fn16415
func Fn16415(*base.Module, int64, int64, int32) int64
//go:linkname Fn16418 github.com/goccy/linuxwasm2go/p112.Fn16418
func Fn16418(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn16510 github.com/goccy/linuxwasm2go/p50.Fn16510
func Fn16510(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16511 github.com/goccy/linuxwasm2go/p52.Fn16511
func Fn16511(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17926 github.com/goccy/linuxwasm2go/p70.Fn17926
func Fn17926(*base.Module, int64)
