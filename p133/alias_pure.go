//go:build !(linux || darwin) || !arm64 && !amd64

package p133

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn160 github.com/goccy/linuxwasm2go/p136.Fn160
func Fn160(*base.Module) int64
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn172 github.com/goccy/linuxwasm2go/p137.Fn172
func Fn172(*base.Module)
//go:linkname Fn200 github.com/goccy/linuxwasm2go/p134.Fn200
func Fn200(*base.Module, int64, int64)
//go:linkname Fn220 github.com/goccy/linuxwasm2go/p138.Fn220
func Fn220(*base.Module, int32)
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
//go:linkname Fn256 github.com/goccy/linuxwasm2go/p135.Fn256
func Fn256(*base.Module) int64
//go:linkname Fn258 github.com/goccy/linuxwasm2go/p138.Fn258
func Fn258(*base.Module, int32)
//go:linkname Fn271 github.com/goccy/linuxwasm2go/p74.Fn271
func Fn271(*base.Module, int64, int64)
//go:linkname Fn344 github.com/goccy/linuxwasm2go/p56.Fn344
func Fn344(*base.Module, int64, int64) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p137.Fn380
func Fn380(*base.Module, int64)
//go:linkname Fn386 github.com/goccy/linuxwasm2go/p123.Fn386
func Fn386(*base.Module, int64, int32) int64
//go:linkname Fn397 github.com/goccy/linuxwasm2go/p61.Fn397
func Fn397(*base.Module, int64) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p137.Fn423
func Fn423(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn479 github.com/goccy/linuxwasm2go/p93.Fn479
func Fn479(*base.Module, int32)
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn534 github.com/goccy/linuxwasm2go/p131.Fn534
func Fn534(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn536 github.com/goccy/linuxwasm2go/p135.Fn536
func Fn536(*base.Module, int64, int64, int32) int32
//go:linkname Fn543 github.com/goccy/linuxwasm2go/p112.Fn543
func Fn543(*base.Module, int64, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn604 github.com/goccy/linuxwasm2go/p123.Fn604
func Fn604(*base.Module, int64, int64)
//go:linkname Fn667 github.com/goccy/linuxwasm2go/p94.Fn667
func Fn667(*base.Module, int32, int32, int32) int64
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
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
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p125.Fn781
func Fn781(*base.Module, int64, int64)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn848 github.com/goccy/linuxwasm2go/p136.Fn848
func Fn848(*base.Module, int64, int32) int64
//go:linkname Fn853 github.com/goccy/linuxwasm2go/p134.Fn853
func Fn853(*base.Module, int64) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn912 github.com/goccy/linuxwasm2go/p131.Fn912
func Fn912(*base.Module, int64, int64)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn957 github.com/goccy/linuxwasm2go/p137.Fn957
func Fn957(*base.Module, int64)
//go:linkname Fn963 github.com/goccy/linuxwasm2go/p134.Fn963
func Fn963(*base.Module, int64, int64, int64) int32
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn969 github.com/goccy/linuxwasm2go/p130.Fn969
func Fn969(*base.Module, int64, int64) int32
//go:linkname Fn970 github.com/goccy/linuxwasm2go/p135.Fn970
func Fn970(*base.Module, int64, int64) int32
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p130.Fn1030
func Fn1030(*base.Module, int64, int32)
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
//go:linkname Fn1066 github.com/goccy/linuxwasm2go/p137.Fn1066
func Fn1066(*base.Module, int64, int64, int32)
//go:linkname Fn1067 github.com/goccy/linuxwasm2go/p130.Fn1067
func Fn1067(*base.Module, int64, int64, int32)
//go:linkname Fn1069 github.com/goccy/linuxwasm2go/p125.Fn1069
func Fn1069(*base.Module, int64, int64)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p103.Fn1070
func Fn1070(*base.Module, int64, int32) int64
//go:linkname Fn1076 github.com/goccy/linuxwasm2go/p104.Fn1076
func Fn1076(*base.Module, int64, int32)
//go:linkname Fn1084 github.com/goccy/linuxwasm2go/p120.Fn1084
func Fn1084(*base.Module, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1086 github.com/goccy/linuxwasm2go/p131.Fn1086
func Fn1086(*base.Module, int64, int64) int32
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p67.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1178 github.com/goccy/linuxwasm2go/p75.Fn1178
func Fn1178(*base.Module, int64)
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p82.Fn1183
func Fn1183(*base.Module, int64, int32)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p98.Fn1185
func Fn1185(*base.Module, int64, int32)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p32.Fn1236
func Fn1236(*base.Module, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p79.Fn1242
func Fn1242(*base.Module, int64, int64, int64)
//go:linkname Fn1252 github.com/goccy/linuxwasm2go/p101.Fn1252
func Fn1252(*base.Module, int64, int32) int32
//go:linkname Fn1295 github.com/goccy/linuxwasm2go/p93.Fn1295
func Fn1295(*base.Module, int64, int32)
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p103.Fn1322
func Fn1322(*base.Module, int64, int64) int64
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p115.Fn1323
func Fn1323(*base.Module, int64) int64
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p95.Fn1349
func Fn1349(*base.Module, int32, int64) int64
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1407 github.com/goccy/linuxwasm2go/p132.Fn1407
func Fn1407(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p76.Fn1445
func Fn1445(*base.Module, int64, int32, int32, int32, int64, int32)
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
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p135.Fn1493
func Fn1493(*base.Module, int64)
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p50.Fn1501
func Fn1501(*base.Module, int64, int32, int64) int32
//go:linkname Fn1504 github.com/goccy/linuxwasm2go/p112.Fn1504
func Fn1504(*base.Module)
//go:linkname Fn1505 github.com/goccy/linuxwasm2go/p136.Fn1505
func Fn1505(*base.Module) int32
//go:linkname Fn1506 github.com/goccy/linuxwasm2go/p125.Fn1506
func Fn1506(*base.Module)
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p137.Fn1507
func Fn1507(*base.Module, int64)
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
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
//go:linkname Fn1528 github.com/goccy/linuxwasm2go/p121.Fn1528
func Fn1528(*base.Module, int64)
//go:linkname Fn1529 github.com/goccy/linuxwasm2go/p137.Fn1529
func Fn1529(*base.Module, int64)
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
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p59.Fn1607
func Fn1607(*base.Module, int64)
//go:linkname Fn1613 github.com/goccy/linuxwasm2go/p132.Fn1613
func Fn1613(*base.Module, int64, int64)
//go:linkname Fn1615 github.com/goccy/linuxwasm2go/p131.Fn1615
func Fn1615(*base.Module, int32, int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p135.Fn1620
func Fn1620(*base.Module)
//go:linkname Fn1621 github.com/goccy/linuxwasm2go/p135.Fn1621
func Fn1621(*base.Module)
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p71.Fn1646
func Fn1646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1650 github.com/goccy/linuxwasm2go/p136.Fn1650
func Fn1650(*base.Module, int64, int64, int64) int32
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1670 github.com/goccy/linuxwasm2go/p119.Fn1670
func Fn1670(*base.Module, int32, int64) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p114.Fn1728
func Fn1728(*base.Module, int64)
//go:linkname Fn1730 github.com/goccy/linuxwasm2go/p124.Fn1730
func Fn1730(*base.Module, int64)
//go:linkname Fn1732 github.com/goccy/linuxwasm2go/p86.Fn1732
func Fn1732(*base.Module, int64, int32) int32
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p102.Fn1742
func Fn1742(*base.Module, int64)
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
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1881 github.com/goccy/linuxwasm2go/p128.Fn1881
func Fn1881(*base.Module, int64, int64, int64)
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1906 github.com/goccy/linuxwasm2go/p134.Fn1906
func Fn1906(*base.Module, int64) int32
//go:linkname Fn1920 github.com/goccy/linuxwasm2go/p84.Fn1920
func Fn1920(*base.Module)
//go:linkname Fn1932 github.com/goccy/linuxwasm2go/p137.Fn1932
func Fn1932(*base.Module, int64) int64
//go:linkname Fn1940 github.com/goccy/linuxwasm2go/p108.Fn1940
func Fn1940(*base.Module, int64, int32) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1966 github.com/goccy/linuxwasm2go/p137.Fn1966
func Fn1966(*base.Module, int64, int32) int64
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p116.Fn1968
func Fn1968(*base.Module, int64)
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p111.Fn1971
func Fn1971(*base.Module)
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p74.Fn1973
func Fn1973(*base.Module, int32)
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p102.Fn1975
func Fn1975(*base.Module, int64) int32
//go:linkname Fn1977 github.com/goccy/linuxwasm2go/p104.Fn1977
func Fn1977(*base.Module, int64)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p120.Fn1978
func Fn1978(*base.Module, int64)
//go:linkname Fn2000 github.com/goccy/linuxwasm2go/p76.Fn2000
func Fn2000(*base.Module, int32)
//go:linkname Fn2043 github.com/goccy/linuxwasm2go/p137.Fn2043
func Fn2043(*base.Module, int64) int64
//go:linkname Fn2126 github.com/goccy/linuxwasm2go/p90.Fn2126
func Fn2126(*base.Module, int32, int32, int64) int32
//go:linkname Fn2158 github.com/goccy/linuxwasm2go/p116.Fn2158
func Fn2158(*base.Module, int64, int32)
//go:linkname Fn2159 github.com/goccy/linuxwasm2go/p104.Fn2159
func Fn2159(*base.Module, int64, int64, int32) int32
//go:linkname Fn2161 github.com/goccy/linuxwasm2go/p118.Fn2161
func Fn2161(*base.Module, int64, int64)
//go:linkname Fn2168 github.com/goccy/linuxwasm2go/p130.Fn2168
func Fn2168(*base.Module, int64)
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2182 github.com/goccy/linuxwasm2go/p135.Fn2182
func Fn2182(*base.Module) int32
//go:linkname Fn2189 github.com/goccy/linuxwasm2go/p120.Fn2189
func Fn2189(*base.Module)
//go:linkname Fn2212 github.com/goccy/linuxwasm2go/p132.Fn2212
func Fn2212(*base.Module, int64)
//go:linkname Fn2272 github.com/goccy/linuxwasm2go/p76.Fn2272
func Fn2272(*base.Module, int32)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p129.Fn2447
func Fn2447(*base.Module, int64)
//go:linkname Fn2544 github.com/goccy/linuxwasm2go/p131.Fn2544
func Fn2544(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p110.Fn2558
func Fn2558(*base.Module, int64, int32) int32
//go:linkname Fn2569 github.com/goccy/linuxwasm2go/p51.Fn2569
func Fn2569(*base.Module, int64, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2642 github.com/goccy/linuxwasm2go/p23.Fn2642
func Fn2642(*base.Module, int64, int64) int64
//go:linkname Fn2684 github.com/goccy/linuxwasm2go/p89.Fn2684
func Fn2684(*base.Module, int32)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2703 github.com/goccy/linuxwasm2go/p111.Fn2703
func Fn2703(*base.Module, int64, int64, int64) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p131.Fn2709
func Fn2709(*base.Module, int64, int32)
//go:linkname Fn2765 github.com/goccy/linuxwasm2go/p79.Fn2765
func Fn2765(*base.Module, int64) int32
//go:linkname Fn2771 github.com/goccy/linuxwasm2go/p67.Fn2771
func Fn2771(*base.Module, int64, int64)
//go:linkname Fn2780 github.com/goccy/linuxwasm2go/p136.Fn2780
func Fn2780(*base.Module, int32, int64)
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2907 github.com/goccy/linuxwasm2go/p28.Fn2907
func Fn2907(*base.Module, int64, int32, int64) int32
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p56.Fn3098
func Fn3098(*base.Module, int64)
//go:linkname Fn3100 github.com/goccy/linuxwasm2go/p61.Fn3100
func Fn3100(*base.Module, int64) int32
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3141 github.com/goccy/linuxwasm2go/p42.Fn3141
func Fn3141(*base.Module, int32, int64, int32)
//go:linkname Fn3145 github.com/goccy/linuxwasm2go/p130.Fn3145
func Fn3145(*base.Module, int64, int64, int64) int64
//go:linkname Fn3146 github.com/goccy/linuxwasm2go/p123.Fn3146
func Fn3146(*base.Module, int64, int64, int64) int64
//go:linkname Fn3181 github.com/goccy/linuxwasm2go/p112.Fn3181
func Fn3181(*base.Module, int64, int64, int32) int32
//go:linkname Fn3206 github.com/goccy/linuxwasm2go/p40.Fn3206
func Fn3206(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3211 github.com/goccy/linuxwasm2go/p93.Fn3211
func Fn3211(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3248 github.com/goccy/linuxwasm2go/p118.Fn3248
func Fn3248(*base.Module, int64, int64, int64) int32
//go:linkname Fn3259 github.com/goccy/linuxwasm2go/p36.Fn3259
func Fn3259(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3288 github.com/goccy/linuxwasm2go/p128.Fn3288
func Fn3288(*base.Module, int64, int64)
//go:linkname Fn3289 github.com/goccy/linuxwasm2go/p131.Fn3289
func Fn3289(*base.Module, int64)
//go:linkname Fn3355 github.com/goccy/linuxwasm2go/p120.Fn3355
func Fn3355(*base.Module, int64, int64, int64, int64, int64, int64) int64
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
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p97.Fn3494
func Fn3494(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn3645 github.com/goccy/linuxwasm2go/p101.Fn3645
func Fn3645(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p127.Fn3752
func Fn3752(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3857 github.com/goccy/linuxwasm2go/p127.Fn3857
func Fn3857(*base.Module, int64)
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p68.Fn3917
func Fn3917(*base.Module, int64, int64) int32
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3994 github.com/goccy/linuxwasm2go/p113.Fn3994
func Fn3994(*base.Module, int64, int64, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p101.Fn4073
func Fn4073(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4077 github.com/goccy/linuxwasm2go/p110.Fn4077
func Fn4077(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn4090 github.com/goccy/linuxwasm2go/p103.Fn4090
func Fn4090(*base.Module, int64, int64) int32
//go:linkname Fn4096 github.com/goccy/linuxwasm2go/p136.Fn4096
func Fn4096(*base.Module, int64) int32
//go:linkname Fn4162 github.com/goccy/linuxwasm2go/p131.Fn4162
func Fn4162(*base.Module, int64, int32) int64
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4165 github.com/goccy/linuxwasm2go/p117.Fn4165
func Fn4165(*base.Module, int64) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p102.Fn4168
func Fn4168(*base.Module, int64, int64, int32) int32
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p130.Fn4281
func Fn4281(*base.Module, int64, int32, int32)
//go:linkname Fn4307 github.com/goccy/linuxwasm2go/p109.Fn4307
func Fn4307(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4321 github.com/goccy/linuxwasm2go/p96.Fn4321
func Fn4321(*base.Module, int32, int64, int64, int64, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4334 github.com/goccy/linuxwasm2go/p116.Fn4334
func Fn4334(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p136.Fn4366
func Fn4366(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4406 github.com/goccy/linuxwasm2go/p120.Fn4406
func Fn4406(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4422 github.com/goccy/linuxwasm2go/p117.Fn4422
func Fn4422(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p123.Fn4424
func Fn4424(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4490 github.com/goccy/linuxwasm2go/p132.Fn4490
func Fn4490(*base.Module, int32, int64)
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4500 github.com/goccy/linuxwasm2go/p131.Fn4500
func Fn4500(*base.Module, int32) int64
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4561 github.com/goccy/linuxwasm2go/p69.Fn4561
func Fn4561(*base.Module, int64, int32) int32
//go:linkname Fn4570 github.com/goccy/linuxwasm2go/p84.Fn4570
func Fn4570(*base.Module, int32, int64, int32) int64
//go:linkname Fn4585 github.com/goccy/linuxwasm2go/p129.Fn4585
func Fn4585(*base.Module, int64)
//go:linkname Fn4630 github.com/goccy/linuxwasm2go/p101.Fn4630
func Fn4630(*base.Module, int64, int64, int64)
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p135.Fn4692
func Fn4692(*base.Module, int64)
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4778 github.com/goccy/linuxwasm2go/p136.Fn4778
func Fn4778(*base.Module, int64, int32) int32
//go:linkname Fn4787 github.com/goccy/linuxwasm2go/p83.Fn4787
func Fn4787(*base.Module, int64, int32) int32
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p111.Fn4812
func Fn4812(*base.Module, int64) int32
//go:linkname Fn4821 github.com/goccy/linuxwasm2go/p134.Fn4821
func Fn4821(*base.Module, int64, int32) int32
//go:linkname Fn4851 github.com/goccy/linuxwasm2go/p109.Fn4851
func Fn4851(*base.Module, int64, int64) int32
//go:linkname Fn4852 github.com/goccy/linuxwasm2go/p122.Fn4852
func Fn4852(*base.Module, int32, int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4889 github.com/goccy/linuxwasm2go/p95.Fn4889
func Fn4889(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4896 github.com/goccy/linuxwasm2go/p107.Fn4896
func Fn4896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4959 github.com/goccy/linuxwasm2go/p135.Fn4959
func Fn4959(*base.Module, int64, int64) int32
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5177 github.com/goccy/linuxwasm2go/p132.Fn5177
func Fn5177(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn5201 github.com/goccy/linuxwasm2go/p130.Fn5201
func Fn5201(*base.Module, int64) int64
//go:linkname Fn5250 github.com/goccy/linuxwasm2go/p84.Fn5250
func Fn5250(*base.Module, int64)
//go:linkname Fn5271 github.com/goccy/linuxwasm2go/p120.Fn5271
func Fn5271(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5272 github.com/goccy/linuxwasm2go/p45.Fn5272
func Fn5272(*base.Module, int64) int32
//go:linkname Fn5347 github.com/goccy/linuxwasm2go/p105.Fn5347
func Fn5347(*base.Module, int64, int64, int64) int32
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p114.Fn5413
func Fn5413(*base.Module, int64, int64, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p89.Fn5419
func Fn5419(*base.Module, int64, int64, int64)
//go:linkname Fn5430 github.com/goccy/linuxwasm2go/p124.Fn5430
func Fn5430(*base.Module, int64) int32
//go:linkname Fn5452 github.com/goccy/linuxwasm2go/p98.Fn5452
func Fn5452(*base.Module, int64, int32)
//go:linkname Fn5525 github.com/goccy/linuxwasm2go/p130.Fn5525
func Fn5525(*base.Module, int64, int64, int64) int32
//go:linkname Fn5615 github.com/goccy/linuxwasm2go/p105.Fn5615
func Fn5615(*base.Module, int64, int64, int64) int32
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p131.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p91.Fn5712
func Fn5712(*base.Module, int64)
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5805 github.com/goccy/linuxwasm2go/p135.Fn5805
func Fn5805(*base.Module, int64)
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5815 github.com/goccy/linuxwasm2go/p86.Fn5815
func Fn5815(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p130.Fn5821
func Fn5821(*base.Module, int64)
//go:linkname Fn5831 github.com/goccy/linuxwasm2go/p127.Fn5831
func Fn5831(*base.Module, int64, int64, int32, int32, int32, int64, int64, int64) int64
//go:linkname Fn5845 github.com/goccy/linuxwasm2go/p136.Fn5845
func Fn5845(*base.Module, int64, int64) int64
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p137.Fn5846
func Fn5846(*base.Module, int64)
//go:linkname Fn5849 github.com/goccy/linuxwasm2go/p137.Fn5849
func Fn5849(*base.Module, int64)
//go:linkname Fn5863 github.com/goccy/linuxwasm2go/p134.Fn5863
func Fn5863(*base.Module, int64, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p126.Fn5874
func Fn5874(*base.Module, int64, int64)
//go:linkname Fn5877 github.com/goccy/linuxwasm2go/p106.Fn5877
func Fn5877(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p9.Fn6119
func Fn6119(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p126.Fn6311
func Fn6311(*base.Module, int64, int32, int64) int32
//go:linkname Fn6849 github.com/goccy/linuxwasm2go/p137.Fn6849
func Fn6849(*base.Module, int64, int32) int32
//go:linkname Fn6929 github.com/goccy/linuxwasm2go/p119.Fn6929
func Fn6929(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn7030 github.com/goccy/linuxwasm2go/p43.Fn7030
func Fn7030(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn7087 github.com/goccy/linuxwasm2go/p77.Fn7087
func Fn7087(*base.Module, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn7260 github.com/goccy/linuxwasm2go/p65.Fn7260
func Fn7260(*base.Module, int64) int32
//go:linkname Fn7285 github.com/goccy/linuxwasm2go/p109.Fn7285
func Fn7285(*base.Module, int64, int64)
//go:linkname Fn7367 github.com/goccy/linuxwasm2go/p105.Fn7367
func Fn7367(*base.Module, int64, int64) int64
//go:linkname Fn7400 github.com/goccy/linuxwasm2go/p126.Fn7400
func Fn7400(*base.Module, int64, int32) int64
//go:linkname Fn7660 github.com/goccy/linuxwasm2go/p115.Fn7660
func Fn7660(*base.Module, int64, int64)
//go:linkname Fn7661 github.com/goccy/linuxwasm2go/p103.Fn7661
func Fn7661(*base.Module, int64, int64)
//go:linkname Fn7664 github.com/goccy/linuxwasm2go/p136.Fn7664
func Fn7664(*base.Module, int64, int64)
//go:linkname Fn7669 github.com/goccy/linuxwasm2go/p99.Fn7669
func Fn7669(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7816 github.com/goccy/linuxwasm2go/p128.Fn7816
func Fn7816(*base.Module, int64)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7981 github.com/goccy/linuxwasm2go/p134.Fn7981
func Fn7981(*base.Module, int64) int32
//go:linkname Fn7990 github.com/goccy/linuxwasm2go/p134.Fn7990
func Fn7990(*base.Module, int64)
//go:linkname Fn7991 github.com/goccy/linuxwasm2go/p134.Fn7991
func Fn7991(*base.Module, int64)
//go:linkname Fn7992 github.com/goccy/linuxwasm2go/p135.Fn7992
func Fn7992(*base.Module, int64, int32, int64) int32
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p135.Fn8004
func Fn8004(*base.Module, int64, int64, int32) int32
//go:linkname Fn8007 github.com/goccy/linuxwasm2go/p135.Fn8007
func Fn8007(*base.Module, int64) int32
//go:linkname Fn8061 github.com/goccy/linuxwasm2go/p136.Fn8061
func Fn8061(*base.Module, int64)
//go:linkname Fn8216 github.com/goccy/linuxwasm2go/p131.Fn8216
func Fn8216(*base.Module, int64, int32)
//go:linkname Fn8244 github.com/goccy/linuxwasm2go/p130.Fn8244
func Fn8244(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p84.Fn8428
func Fn8428(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p71.Fn8682
func Fn8682(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p128.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p129.Fn8700
func Fn8700(*base.Module, int64, int64)
//go:linkname Fn8701 github.com/goccy/linuxwasm2go/p126.Fn8701
func Fn8701(*base.Module, int64, int64)
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8741 github.com/goccy/linuxwasm2go/p131.Fn8741
func Fn8741(*base.Module, int64, int64)
//go:linkname Fn8742 github.com/goccy/linuxwasm2go/p132.Fn8742
func Fn8742(*base.Module, int64)
//go:linkname Fn8743 github.com/goccy/linuxwasm2go/p100.Fn8743
func Fn8743(*base.Module, int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p100.Fn8744
func Fn8744(*base.Module, int64) int64
//go:linkname Fn8745 github.com/goccy/linuxwasm2go/p127.Fn8745
func Fn8745(*base.Module, int64)
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p79.Fn8747
func Fn8747(*base.Module, int64, int64) int32
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8775 github.com/goccy/linuxwasm2go/p84.Fn8775
func Fn8775(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8794 github.com/goccy/linuxwasm2go/p126.Fn8794
func Fn8794(*base.Module, int64, int32, int64) int32
//go:linkname Fn8795 github.com/goccy/linuxwasm2go/p135.Fn8795
func Fn8795(*base.Module, int64, int32, int64) int32
//go:linkname Fn8815 github.com/goccy/linuxwasm2go/p38.Fn8815
func Fn8815(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p85.Fn8838
func Fn8838(*base.Module, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8897 github.com/goccy/linuxwasm2go/p126.Fn8897
func Fn8897(*base.Module, int64) int64
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn8936 github.com/goccy/linuxwasm2go/p92.Fn8936
func Fn8936(*base.Module, int64)
//go:linkname Fn8951 github.com/goccy/linuxwasm2go/p67.Fn8951
func Fn8951(*base.Module, int64, int64) int32
//go:linkname Fn9023 github.com/goccy/linuxwasm2go/p99.Fn9023
func Fn9023(*base.Module, int64) int32
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p137.Fn9024
func Fn9024(*base.Module, int64)
//go:linkname Fn9166 github.com/goccy/linuxwasm2go/p130.Fn9166
func Fn9166(*base.Module, int64)
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p136.Fn9176
func Fn9176(*base.Module, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p135.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p137.Fn9471
func Fn9471(*base.Module, int64, int64)
//go:linkname Fn9512 github.com/goccy/linuxwasm2go/p137.Fn9512
func Fn9512(*base.Module, int64)
//go:linkname Fn9573 github.com/goccy/linuxwasm2go/p125.Fn9573
func Fn9573(*base.Module, int64, int32, int64) int32
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9614 github.com/goccy/linuxwasm2go/p119.Fn9614
func Fn9614(*base.Module, int64)
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10041 github.com/goccy/linuxwasm2go/p138.Fn10041
func Fn10041(*base.Module, int64, int64)
//go:linkname Fn10073 github.com/goccy/linuxwasm2go/p102.Fn10073
func Fn10073(*base.Module)
//go:linkname Fn10164 github.com/goccy/linuxwasm2go/p130.Fn10164
func Fn10164(*base.Module)
//go:linkname Fn10211 github.com/goccy/linuxwasm2go/p98.Fn10211
func Fn10211(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10253 github.com/goccy/linuxwasm2go/p127.Fn10253
func Fn10253(*base.Module, int64, int64) int64
//go:linkname Fn10433 github.com/goccy/linuxwasm2go/p117.Fn10433
func Fn10433(*base.Module, int64)
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10479 github.com/goccy/linuxwasm2go/p95.Fn10479
func Fn10479(*base.Module, int64, int32) int32
//go:linkname Fn10778 github.com/goccy/linuxwasm2go/p108.Fn10778
func Fn10778(*base.Module, int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p117.Fn10785
func Fn10785(*base.Module, int64, int64, int32) int32
//go:linkname Fn10789 github.com/goccy/linuxwasm2go/p131.Fn10789
func Fn10789(*base.Module, int64, int64)
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10808 github.com/goccy/linuxwasm2go/p106.Fn10808
func Fn10808(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn11140 github.com/goccy/linuxwasm2go/p71.Fn11140
func Fn11140(*base.Module, int64, int32, int32, int32)
//go:linkname Fn11148 github.com/goccy/linuxwasm2go/p134.Fn11148
func Fn11148(*base.Module, int64, int64)
//go:linkname Fn11149 github.com/goccy/linuxwasm2go/p116.Fn11149
func Fn11149(*base.Module, int64)
//go:linkname Fn11163 github.com/goccy/linuxwasm2go/p95.Fn11163
func Fn11163(*base.Module, int64, int64)
//go:linkname Fn11227 github.com/goccy/linuxwasm2go/p98.Fn11227
func Fn11227(*base.Module, int64, int64, int32, int64)
//go:linkname Fn11270 github.com/goccy/linuxwasm2go/p98.Fn11270
func Fn11270(*base.Module, int64, int32) int32
//go:linkname Fn11439 github.com/goccy/linuxwasm2go/p137.Fn11439
func Fn11439(*base.Module, int64, int32) int64
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p95.Fn11457
func Fn11457(*base.Module, int64, int64) int32
//go:linkname Fn11575 github.com/goccy/linuxwasm2go/p125.Fn11575
func Fn11575(*base.Module, int32)
//go:linkname Fn11584 github.com/goccy/linuxwasm2go/p104.Fn11584
func Fn11584(*base.Module, int64)
//go:linkname Fn11652 github.com/goccy/linuxwasm2go/p121.Fn11652
func Fn11652(*base.Module, int64, int32, int64)
//go:linkname Fn11699 github.com/goccy/linuxwasm2go/p129.Fn11699
func Fn11699(*base.Module, int64)
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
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
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12094 github.com/goccy/linuxwasm2go/p96.Fn12094
func Fn12094(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12124 github.com/goccy/linuxwasm2go/p59.Fn12124
func Fn12124(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12132 github.com/goccy/linuxwasm2go/p127.Fn12132
func Fn12132(*base.Module, int64, int32) int32
//go:linkname Fn12182 github.com/goccy/linuxwasm2go/p135.Fn12182
func Fn12182(*base.Module, int64)
//go:linkname Fn12187 github.com/goccy/linuxwasm2go/p103.Fn12187
func Fn12187(*base.Module, int64, int64) int32
//go:linkname Fn12201 github.com/goccy/linuxwasm2go/p29.Fn12201
func Fn12201(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12229 github.com/goccy/linuxwasm2go/p134.Fn12229
func Fn12229(*base.Module, int64, int32) int64
//go:linkname Fn12247 github.com/goccy/linuxwasm2go/p119.Fn12247
func Fn12247(*base.Module, int64)
//go:linkname Fn12255 github.com/goccy/linuxwasm2go/p108.Fn12255
func Fn12255(*base.Module, int64, int64) int32
//go:linkname Fn12256 github.com/goccy/linuxwasm2go/p124.Fn12256
func Fn12256(*base.Module, int64, int64)
//go:linkname Fn12263 github.com/goccy/linuxwasm2go/p127.Fn12263
func Fn12263(*base.Module, int64) int32
//go:linkname Fn12333 github.com/goccy/linuxwasm2go/p118.Fn12333
func Fn12333(*base.Module, int64, int32, int32) int32
//go:linkname Fn12344 github.com/goccy/linuxwasm2go/p105.Fn12344
func Fn12344(*base.Module, int64, int64, int64) int32
//go:linkname Fn12348 github.com/goccy/linuxwasm2go/p136.Fn12348
func Fn12348(*base.Module, int64, int64) int32
//go:linkname Fn12354 github.com/goccy/linuxwasm2go/p53.Fn12354
func Fn12354(*base.Module, int64) int32
//go:linkname Fn12357 github.com/goccy/linuxwasm2go/p124.Fn12357
func Fn12357(*base.Module, int64, int64)
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12365 github.com/goccy/linuxwasm2go/p63.Fn12365
func Fn12365(*base.Module, int32, int64, int32, int64, int32, int32) int64
//go:linkname Fn12372 github.com/goccy/linuxwasm2go/p88.Fn12372
func Fn12372(*base.Module, int64)
//go:linkname Fn12391 github.com/goccy/linuxwasm2go/p129.Fn12391
func Fn12391(*base.Module, int64, int32) int32
//go:linkname Fn12400 github.com/goccy/linuxwasm2go/p121.Fn12400
func Fn12400(*base.Module, int64)
//go:linkname Fn12401 github.com/goccy/linuxwasm2go/p123.Fn12401
func Fn12401(*base.Module, int64, int64, int64)
//go:linkname Fn12404 github.com/goccy/linuxwasm2go/p135.Fn12404
func Fn12404(*base.Module, int64, int64) int32
//go:linkname Fn12412 github.com/goccy/linuxwasm2go/p137.Fn12412
func Fn12412(*base.Module, int64)
//go:linkname Fn12413 github.com/goccy/linuxwasm2go/p122.Fn12413
func Fn12413(*base.Module, int64)
//go:linkname Fn12416 github.com/goccy/linuxwasm2go/p112.Fn12416
func Fn12416(*base.Module, int64, int32) int64
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12428 github.com/goccy/linuxwasm2go/p138.Fn12428
func Fn12428(*base.Module, int64, int64)
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12556 github.com/goccy/linuxwasm2go/p119.Fn12556
func Fn12556(*base.Module, int64)
//go:linkname Fn12616 github.com/goccy/linuxwasm2go/p93.Fn12616
func Fn12616(*base.Module, int64, int32, int64) int32
//go:linkname Fn12619 github.com/goccy/linuxwasm2go/p102.Fn12619
func Fn12619(*base.Module, int64, int32, int64) int32
//go:linkname Fn12786 github.com/goccy/linuxwasm2go/p136.Fn12786
func Fn12786(*base.Module, int64, int32, int64) int32
//go:linkname Fn13057 github.com/goccy/linuxwasm2go/p136.Fn13057
func Fn13057(*base.Module, int64)
//go:linkname Fn13058 github.com/goccy/linuxwasm2go/p136.Fn13058
func Fn13058(*base.Module, int64)
//go:linkname Fn13075 github.com/goccy/linuxwasm2go/p71.Fn13075
func Fn13075(*base.Module, int64)
//go:linkname Fn13078 github.com/goccy/linuxwasm2go/p134.Fn13078
func Fn13078(*base.Module, int64, int32)
//go:linkname Fn13112 github.com/goccy/linuxwasm2go/p80.Fn13112
func Fn13112(*base.Module, int64, int32, int64) int64
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13204 github.com/goccy/linuxwasm2go/p132.Fn13204
func Fn13204(*base.Module, int64, int64) int32
//go:linkname Fn13219 github.com/goccy/linuxwasm2go/p130.Fn13219
func Fn13219(*base.Module, int64, int32, int32, int64, int64, int64, int64, int64, int64)
//go:linkname Fn13220 github.com/goccy/linuxwasm2go/p131.Fn13220
func Fn13220(*base.Module, int64, int64, int64)
//go:linkname Fn13231 github.com/goccy/linuxwasm2go/p119.Fn13231
func Fn13231(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn13246 github.com/goccy/linuxwasm2go/p123.Fn13246
func Fn13246(*base.Module, int64, int64) int32
//go:linkname Fn13271 github.com/goccy/linuxwasm2go/p94.Fn13271
func Fn13271(*base.Module, int32) int32
//go:linkname Fn13382 github.com/goccy/linuxwasm2go/p91.Fn13382
func Fn13382(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13391 github.com/goccy/linuxwasm2go/p91.Fn13391
func Fn13391(*base.Module, int64, int64, int64) int32
//go:linkname Fn13396 github.com/goccy/linuxwasm2go/p86.Fn13396
func Fn13396(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn13422 github.com/goccy/linuxwasm2go/p128.Fn13422
func Fn13422(*base.Module, int64, int64, int32) int32
//go:linkname Fn13447 github.com/goccy/linuxwasm2go/p112.Fn13447
func Fn13447(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p122.Fn13569
func Fn13569(*base.Module, int64, int64)
//go:linkname Fn13593 github.com/goccy/linuxwasm2go/p84.Fn13593
func Fn13593(*base.Module, int64, int64, int64) int32
//go:linkname Fn14037 github.com/goccy/linuxwasm2go/p106.Fn14037
func Fn14037(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14038 github.com/goccy/linuxwasm2go/p44.Fn14038
func Fn14038(*base.Module, int64, int64, int64, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn14082 github.com/goccy/linuxwasm2go/p137.Fn14082
func Fn14082(*base.Module, int64)
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14166 github.com/goccy/linuxwasm2go/p73.Fn14166
func Fn14166(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14854 github.com/goccy/linuxwasm2go/p56.Fn14854
func Fn14854(*base.Module, int64, int64, int64) int32
//go:linkname Fn14949 github.com/goccy/linuxwasm2go/p134.Fn14949
func Fn14949(*base.Module, int64, int32, int32)
//go:linkname Fn14970 github.com/goccy/linuxwasm2go/p114.Fn14970
func Fn14970(*base.Module, int64, int64, int32) int64
//go:linkname Fn14975 github.com/goccy/linuxwasm2go/p79.Fn14975
func Fn14975(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14977 github.com/goccy/linuxwasm2go/p132.Fn14977
func Fn14977(*base.Module, int64, int64, int32)
//go:linkname Fn14978 github.com/goccy/linuxwasm2go/p120.Fn14978
func Fn14978(*base.Module, int64, int64)
//go:linkname Fn14983 github.com/goccy/linuxwasm2go/p129.Fn14983
func Fn14983(*base.Module, int64, int64, int32)
//go:linkname Fn14999 github.com/goccy/linuxwasm2go/p81.Fn14999
func Fn14999(*base.Module, int64)
//go:linkname Fn15018 github.com/goccy/linuxwasm2go/p115.Fn15018
func Fn15018(*base.Module, int64, int32)
//go:linkname Fn15020 github.com/goccy/linuxwasm2go/p125.Fn15020
func Fn15020(*base.Module, int64)
//go:linkname Fn15021 github.com/goccy/linuxwasm2go/p125.Fn15021
func Fn15021(*base.Module, int64)
//go:linkname Fn15022 github.com/goccy/linuxwasm2go/p88.Fn15022
func Fn15022(*base.Module, int64)
//go:linkname Fn15026 github.com/goccy/linuxwasm2go/p84.Fn15026
func Fn15026(*base.Module, int64)
//go:linkname Fn15028 github.com/goccy/linuxwasm2go/p118.Fn15028
func Fn15028(*base.Module, int64)
//go:linkname Fn15029 github.com/goccy/linuxwasm2go/p130.Fn15029
func Fn15029(*base.Module, int64)
//go:linkname Fn15036 github.com/goccy/linuxwasm2go/p135.Fn15036
func Fn15036(*base.Module, int64)
//go:linkname Fn15041 github.com/goccy/linuxwasm2go/p119.Fn15041
func Fn15041(*base.Module, int64, int64)
//go:linkname Fn15054 github.com/goccy/linuxwasm2go/p123.Fn15054
func Fn15054(*base.Module, int32, int64, int64)
//go:linkname Fn15057 github.com/goccy/linuxwasm2go/p138.Fn15057
func Fn15057(*base.Module, int32, int64)
//go:linkname Fn15064 github.com/goccy/linuxwasm2go/p74.Fn15064
func Fn15064(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15073 github.com/goccy/linuxwasm2go/p136.Fn15073
func Fn15073(*base.Module, int64)
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p135.Fn15898
func Fn15898(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16205 github.com/goccy/linuxwasm2go/p73.Fn16205
func Fn16205(*base.Module, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16264 github.com/goccy/linuxwasm2go/p124.Fn16264
func Fn16264(*base.Module, int64, int64, int64) int32
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16279 github.com/goccy/linuxwasm2go/p122.Fn16279
func Fn16279(*base.Module, int64) int64
//go:linkname Fn16282 github.com/goccy/linuxwasm2go/p136.Fn16282
func Fn16282(*base.Module, int64, int64, int64)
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
//go:linkname Fn16341 github.com/goccy/linuxwasm2go/p135.Fn16341
func Fn16341(*base.Module, int64, int64) int64
//go:linkname Fn16342 github.com/goccy/linuxwasm2go/p111.Fn16342
func Fn16342(*base.Module, int64, int64, int64) int32
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16351 github.com/goccy/linuxwasm2go/p81.Fn16351
func Fn16351(*base.Module, int64, int32)
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16379 github.com/goccy/linuxwasm2go/p134.Fn16379
func Fn16379(*base.Module, int64) int64
//go:linkname Fn16380 github.com/goccy/linuxwasm2go/p136.Fn16380
func Fn16380(*base.Module, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16415 github.com/goccy/linuxwasm2go/p23.Fn16415
func Fn16415(*base.Module, int64, int64, int32) int64
//go:linkname Fn16416 github.com/goccy/linuxwasm2go/p132.Fn16416
func Fn16416(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16427 github.com/goccy/linuxwasm2go/p67.Fn16427
func Fn16427(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16434 github.com/goccy/linuxwasm2go/p135.Fn16434
func Fn16434(*base.Module, int64, int64, int64, int64) int32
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
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17673 github.com/goccy/linuxwasm2go/p93.Fn17673
func Fn17673(*base.Module, int64)
//go:linkname Fn17973 github.com/goccy/linuxwasm2go/p71.Fn17973
func Fn17973(*base.Module, int64)
//go:linkname Fn17976 github.com/goccy/linuxwasm2go/p138.Fn17976
func Fn17976(*base.Module, int64, int64, int64)
//go:linkname Fn17977 github.com/goccy/linuxwasm2go/p35.Fn17977
func Fn17977(*base.Module, int64)
