//go:build !(linux || darwin) || !arm64 && !amd64

package p138

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn200 github.com/goccy/linuxwasm2go/p134.Fn200
func Fn200(*base.Module, int64, int64)
//go:linkname Fn216 github.com/goccy/linuxwasm2go/p137.Fn216
func Fn216(*base.Module, int64)
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p132.Fn222
func Fn222(*base.Module, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn256 github.com/goccy/linuxwasm2go/p135.Fn256
func Fn256(*base.Module) int64
//go:linkname Fn259 github.com/goccy/linuxwasm2go/p114.Fn259
func Fn259(*base.Module, int32, int64, int64) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p101.Fn319
func Fn319(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn320 github.com/goccy/linuxwasm2go/p96.Fn320
func Fn320(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn374 github.com/goccy/linuxwasm2go/p96.Fn374
func Fn374(*base.Module, int64)
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p137.Fn380
func Fn380(*base.Module, int64)
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p74.Fn405
func Fn405(*base.Module, int64) int32
//go:linkname Fn413 github.com/goccy/linuxwasm2go/p136.Fn413
func Fn413(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p107.Fn426
func Fn426(*base.Module, int32) int64
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn456 github.com/goccy/linuxwasm2go/p123.Fn456
func Fn456(*base.Module) int32
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn507 github.com/goccy/linuxwasm2go/p135.Fn507
func Fn507(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn508 github.com/goccy/linuxwasm2go/p134.Fn508
func Fn508(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn534 github.com/goccy/linuxwasm2go/p131.Fn534
func Fn534(*base.Module, int64, int32) int32
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p114.Fn555
func Fn555(*base.Module, int64)
//go:linkname Fn556 github.com/goccy/linuxwasm2go/p97.Fn556
func Fn556(*base.Module, int32) int64
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p132.Fn589
func Fn589(*base.Module, int64, int32, int32)
//go:linkname Fn715 github.com/goccy/linuxwasm2go/p122.Fn715
func Fn715(*base.Module)
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn733 github.com/goccy/linuxwasm2go/p130.Fn733
func Fn733(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn734 github.com/goccy/linuxwasm2go/p100.Fn734
func Fn734(*base.Module, int64, int32, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn754 github.com/goccy/linuxwasm2go/p133.Fn754
func Fn754(*base.Module, int64) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn780 github.com/goccy/linuxwasm2go/p111.Fn780
func Fn780(*base.Module, int64, int64)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn842 github.com/goccy/linuxwasm2go/p136.Fn842
func Fn842(*base.Module, int32) int64
//go:linkname Fn848 github.com/goccy/linuxwasm2go/p136.Fn848
func Fn848(*base.Module, int64, int32) int64
//go:linkname Fn853 github.com/goccy/linuxwasm2go/p134.Fn853
func Fn853(*base.Module, int64) int64
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn961 github.com/goccy/linuxwasm2go/p129.Fn961
func Fn961(*base.Module, int64, int64) int32
//go:linkname Fn962 github.com/goccy/linuxwasm2go/p133.Fn962
func Fn962(*base.Module, int64, int64) int32
//go:linkname Fn963 github.com/goccy/linuxwasm2go/p134.Fn963
func Fn963(*base.Module, int64, int64, int64) int32
//go:linkname Fn965 github.com/goccy/linuxwasm2go/p114.Fn965
func Fn965(*base.Module, int64, int64, int32) int32
//go:linkname Fn966 github.com/goccy/linuxwasm2go/p128.Fn966
func Fn966(*base.Module, int64, int64) int32
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn969 github.com/goccy/linuxwasm2go/p130.Fn969
func Fn969(*base.Module, int64, int64) int32
//go:linkname Fn970 github.com/goccy/linuxwasm2go/p135.Fn970
func Fn970(*base.Module, int64, int64) int32
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn983 github.com/goccy/linuxwasm2go/p130.Fn983
func Fn983(*base.Module, int64) int64
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p133.Fn984
func Fn984(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn986 github.com/goccy/linuxwasm2go/p133.Fn986
func Fn986(*base.Module, int64) int32
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn990 github.com/goccy/linuxwasm2go/p126.Fn990
func Fn990(*base.Module)
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p127.Fn1029
func Fn1029(*base.Module, int64, int32, int32) int64
//go:linkname Fn1035 github.com/goccy/linuxwasm2go/p133.Fn1035
func Fn1035(*base.Module, int64, int64) int32
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1061 github.com/goccy/linuxwasm2go/p135.Fn1061
func Fn1061(*base.Module, int64)
//go:linkname Fn1066 github.com/goccy/linuxwasm2go/p137.Fn1066
func Fn1066(*base.Module, int64, int64, int32)
//go:linkname Fn1067 github.com/goccy/linuxwasm2go/p130.Fn1067
func Fn1067(*base.Module, int64, int64, int32)
//go:linkname Fn1069 github.com/goccy/linuxwasm2go/p125.Fn1069
func Fn1069(*base.Module, int64, int64)
//go:linkname Fn1076 github.com/goccy/linuxwasm2go/p104.Fn1076
func Fn1076(*base.Module, int64, int32)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1086 github.com/goccy/linuxwasm2go/p131.Fn1086
func Fn1086(*base.Module, int64, int64) int32
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1113 github.com/goccy/linuxwasm2go/p34.Fn1113
func Fn1113(*base.Module, int32)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p67.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1176 github.com/goccy/linuxwasm2go/p65.Fn1176
func Fn1176(*base.Module, int64, int64) int64
//go:linkname Fn1202 github.com/goccy/linuxwasm2go/p88.Fn1202
func Fn1202(*base.Module, int64)
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p85.Fn1234
func Fn1234(*base.Module, int64, int32)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p32.Fn1236
func Fn1236(*base.Module, int32)
//go:linkname Fn1252 github.com/goccy/linuxwasm2go/p101.Fn1252
func Fn1252(*base.Module, int64, int32) int32
//go:linkname Fn1286 github.com/goccy/linuxwasm2go/p110.Fn1286
func Fn1286(*base.Module, int64, int64)
//go:linkname Fn1287 github.com/goccy/linuxwasm2go/p118.Fn1287
func Fn1287(*base.Module, int64, int64)
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p103.Fn1322
func Fn1322(*base.Module, int64, int64) int64
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p115.Fn1323
func Fn1323(*base.Module, int64) int64
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p83.Fn1333
func Fn1333(*base.Module, int32, int32, int64) int32
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p131.Fn1353
func Fn1353(*base.Module)
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p132.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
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
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1437 github.com/goccy/linuxwasm2go/p135.Fn1437
func Fn1437(*base.Module, int32) int64
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p102.Fn1454
func Fn1454(*base.Module, int64, int64, int32) int32
//go:linkname Fn1455 github.com/goccy/linuxwasm2go/p130.Fn1455
func Fn1455(*base.Module, int64) int32
//go:linkname Fn1458 github.com/goccy/linuxwasm2go/p91.Fn1458
func Fn1458(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn1459 github.com/goccy/linuxwasm2go/p97.Fn1459
func Fn1459(*base.Module, int64)
//go:linkname Fn1469 github.com/goccy/linuxwasm2go/p80.Fn1469
func Fn1469(*base.Module, int64, int64) int32
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1487 github.com/goccy/linuxwasm2go/p137.Fn1487
func Fn1487(*base.Module, int64)
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1490 github.com/goccy/linuxwasm2go/p63.Fn1490
func Fn1490(*base.Module, int64, int32) int32
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p137.Fn1507
func Fn1507(*base.Module, int64)
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1515 github.com/goccy/linuxwasm2go/p136.Fn1515
func Fn1515(*base.Module, int64) int32
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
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
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1546 github.com/goccy/linuxwasm2go/p137.Fn1546
func Fn1546(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1583 github.com/goccy/linuxwasm2go/p51.Fn1583
func Fn1583(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn1590 github.com/goccy/linuxwasm2go/p46.Fn1590
func Fn1590(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p97.Fn1598
func Fn1598(*base.Module, int64)
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p59.Fn1607
func Fn1607(*base.Module, int64)
//go:linkname Fn1615 github.com/goccy/linuxwasm2go/p131.Fn1615
func Fn1615(*base.Module, int32, int64)
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1667 github.com/goccy/linuxwasm2go/p115.Fn1667
func Fn1667(*base.Module, int64)
//go:linkname Fn1731 github.com/goccy/linuxwasm2go/p137.Fn1731
func Fn1731(*base.Module, int64) int32
//go:linkname Fn1737 github.com/goccy/linuxwasm2go/p75.Fn1737
func Fn1737(*base.Module, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1766 github.com/goccy/linuxwasm2go/p42.Fn1766
func Fn1766(*base.Module, int64)
//go:linkname Fn1790 github.com/goccy/linuxwasm2go/p61.Fn1790
func Fn1790(*base.Module)
//go:linkname Fn1809 github.com/goccy/linuxwasm2go/p30.Fn1809
func Fn1809(*base.Module, int64) int32
//go:linkname Fn1843 github.com/goccy/linuxwasm2go/p137.Fn1843
func Fn1843(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1846 github.com/goccy/linuxwasm2go/p136.Fn1846
func Fn1846(*base.Module, int64, int64)
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p133.Fn1873
func Fn1873(*base.Module, int64, int64)
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1918 github.com/goccy/linuxwasm2go/p29.Fn1918
func Fn1918(*base.Module, int64, int64) int64
//go:linkname Fn1920 github.com/goccy/linuxwasm2go/p84.Fn1920
func Fn1920(*base.Module)
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p136.Fn1926
func Fn1926(*base.Module, int64)
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p137.Fn1930
func Fn1930(*base.Module, int64)
//go:linkname Fn1936 github.com/goccy/linuxwasm2go/p136.Fn1936
func Fn1936(*base.Module, int64, int32)
//go:linkname Fn1937 github.com/goccy/linuxwasm2go/p122.Fn1937
func Fn1937(*base.Module, int64, int32, int32)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1989 github.com/goccy/linuxwasm2go/p53.Fn1989
func Fn1989(*base.Module, int64) int32
//go:linkname Fn2035 github.com/goccy/linuxwasm2go/p131.Fn2035
func Fn2035(*base.Module, int64, int64, int64)
//go:linkname Fn2036 github.com/goccy/linuxwasm2go/p71.Fn2036
func Fn2036(*base.Module, int64, int32, int64)
//go:linkname Fn2037 github.com/goccy/linuxwasm2go/p97.Fn2037
func Fn2037(*base.Module, int64, int64, int32)
//go:linkname Fn2165 github.com/goccy/linuxwasm2go/p137.Fn2165
func Fn2165(*base.Module, int32) int64
//go:linkname Fn2187 github.com/goccy/linuxwasm2go/p119.Fn2187
func Fn2187(*base.Module, int64, int64)
//go:linkname Fn2196 github.com/goccy/linuxwasm2go/p120.Fn2196
func Fn2196(*base.Module, int64)
//go:linkname Fn2203 github.com/goccy/linuxwasm2go/p102.Fn2203
func Fn2203(*base.Module, int32) int32
//go:linkname Fn2279 github.com/goccy/linuxwasm2go/p71.Fn2279
func Fn2279(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p126.Fn2318
func Fn2318(*base.Module, int64)
//go:linkname Fn2319 github.com/goccy/linuxwasm2go/p121.Fn2319
func Fn2319(*base.Module, int64, int32) int64
//go:linkname Fn2353 github.com/goccy/linuxwasm2go/p105.Fn2353
func Fn2353(*base.Module, int64, int64, int32) int32
//go:linkname Fn2354 github.com/goccy/linuxwasm2go/p109.Fn2354
func Fn2354(*base.Module, int64, int32, int64) int64
//go:linkname Fn2355 github.com/goccy/linuxwasm2go/p133.Fn2355
func Fn2355(*base.Module, int64, int32)
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p84.Fn2364
func Fn2364(*base.Module, int64)
//go:linkname Fn2365 github.com/goccy/linuxwasm2go/p120.Fn2365
func Fn2365(*base.Module, int64) int64
//go:linkname Fn2366 github.com/goccy/linuxwasm2go/p125.Fn2366
func Fn2366(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p110.Fn2558
func Fn2558(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2594 github.com/goccy/linuxwasm2go/p133.Fn2594
func Fn2594(*base.Module, int64, int64)
//go:linkname Fn2630 github.com/goccy/linuxwasm2go/p135.Fn2630
func Fn2630(*base.Module, int64)
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2780 github.com/goccy/linuxwasm2go/p136.Fn2780
func Fn2780(*base.Module, int32, int64)
//go:linkname Fn2785 github.com/goccy/linuxwasm2go/p50.Fn2785
func Fn2785(*base.Module, int64, int32) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p98.Fn2853
func Fn2853(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p103.Fn2857
func Fn2857(*base.Module, int64, int64, int64) int32
//go:linkname Fn2859 github.com/goccy/linuxwasm2go/p136.Fn2859
func Fn2859(*base.Module, int64, int64)
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn3001 github.com/goccy/linuxwasm2go/p136.Fn3001
func Fn3001(*base.Module, int64) int64
//go:linkname Fn3005 github.com/goccy/linuxwasm2go/p119.Fn3005
func Fn3005(*base.Module, int64) int32
//go:linkname Fn3018 github.com/goccy/linuxwasm2go/p78.Fn3018
func Fn3018(*base.Module, int32) int32
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3141 github.com/goccy/linuxwasm2go/p42.Fn3141
func Fn3141(*base.Module, int32, int64, int32)
//go:linkname Fn3151 github.com/goccy/linuxwasm2go/p137.Fn3151
func Fn3151(*base.Module, int64, int64) int32
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p120.Fn3175
func Fn3175(*base.Module, int64, int64)
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p96.Fn3231
func Fn3231(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3351 github.com/goccy/linuxwasm2go/p93.Fn3351
func Fn3351(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3354 github.com/goccy/linuxwasm2go/p123.Fn3354
func Fn3354(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3427 github.com/goccy/linuxwasm2go/p134.Fn3427
func Fn3427(*base.Module, int64, int32)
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
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p116.Fn3514
func Fn3514(*base.Module, int64) int64
//go:linkname Fn3639 github.com/goccy/linuxwasm2go/p103.Fn3639
func Fn3639(*base.Module, int64, int64) int64
//go:linkname Fn3647 github.com/goccy/linuxwasm2go/p98.Fn3647
func Fn3647(*base.Module, int64, int64, int64) int32
//go:linkname Fn3649 github.com/goccy/linuxwasm2go/p112.Fn3649
func Fn3649(*base.Module, int64, int64)
//go:linkname Fn3663 github.com/goccy/linuxwasm2go/p108.Fn3663
func Fn3663(*base.Module, int64, int64)
//go:linkname Fn3701 github.com/goccy/linuxwasm2go/p86.Fn3701
func Fn3701(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3730 github.com/goccy/linuxwasm2go/p106.Fn3730
func Fn3730(*base.Module, int64) int64
//go:linkname Fn3857 github.com/goccy/linuxwasm2go/p127.Fn3857
func Fn3857(*base.Module, int64)
//go:linkname Fn3927 github.com/goccy/linuxwasm2go/p88.Fn3927
func Fn3927(*base.Module, int64, int64, int32) int64
//go:linkname Fn3932 github.com/goccy/linuxwasm2go/p130.Fn3932
func Fn3932(*base.Module, int64, int64) int32
//go:linkname Fn3962 github.com/goccy/linuxwasm2go/p111.Fn3962
func Fn3962(*base.Module, int64, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3997 github.com/goccy/linuxwasm2go/p49.Fn3997
func Fn3997(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4010 github.com/goccy/linuxwasm2go/p135.Fn4010
func Fn4010(*base.Module, int64)
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p115.Fn4020
func Fn4020(*base.Module, int64, int64, int32)
//go:linkname Fn4036 github.com/goccy/linuxwasm2go/p131.Fn4036
func Fn4036(*base.Module, int64, int64) int32
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p131.Fn4037
func Fn4037(*base.Module, int64, int64) int32
//go:linkname Fn4044 github.com/goccy/linuxwasm2go/p76.Fn4044
func Fn4044(*base.Module, int64, int64, int32) int32
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p99.Fn4071
func Fn4071(*base.Module, int64, int32, int64, int64)
//go:linkname Fn4135 github.com/goccy/linuxwasm2go/p96.Fn4135
func Fn4135(*base.Module, int64, int32) int32
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4279 github.com/goccy/linuxwasm2go/p123.Fn4279
func Fn4279(*base.Module, int32, int64, int64, int64) int64
//go:linkname Fn4289 github.com/goccy/linuxwasm2go/p135.Fn4289
func Fn4289(*base.Module, int64, int64, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4331 github.com/goccy/linuxwasm2go/p86.Fn4331
func Fn4331(*base.Module, int64) int64
//go:linkname Fn4340 github.com/goccy/linuxwasm2go/p116.Fn4340
func Fn4340(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4357 github.com/goccy/linuxwasm2go/p136.Fn4357
func Fn4357(*base.Module, int64, int64) int32
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4373 github.com/goccy/linuxwasm2go/p102.Fn4373
func Fn4373(*base.Module, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4402 github.com/goccy/linuxwasm2go/p134.Fn4402
func Fn4402(*base.Module, int64, int32)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4431 github.com/goccy/linuxwasm2go/p125.Fn4431
func Fn4431(*base.Module, int64, int64) int64
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p89.Fn4442
func Fn4442(*base.Module, int64, int32) int32
//go:linkname Fn4448 github.com/goccy/linuxwasm2go/p130.Fn4448
func Fn4448(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4460 github.com/goccy/linuxwasm2go/p131.Fn4460
func Fn4460(*base.Module, int64, int64) int32
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4490 github.com/goccy/linuxwasm2go/p132.Fn4490
func Fn4490(*base.Module, int32, int64)
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4620 github.com/goccy/linuxwasm2go/p133.Fn4620
func Fn4620(*base.Module, int64, int64) int32
//go:linkname Fn4635 github.com/goccy/linuxwasm2go/p130.Fn4635
func Fn4635(*base.Module, int64, int64, int32) int64
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p61.Fn4653
func Fn4653(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4655 github.com/goccy/linuxwasm2go/p116.Fn4655
func Fn4655(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4658 github.com/goccy/linuxwasm2go/p93.Fn4658
func Fn4658(*base.Module, int64, int64, int64) int32
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p135.Fn4692
func Fn4692(*base.Module, int64)
//go:linkname Fn4711 github.com/goccy/linuxwasm2go/p109.Fn4711
func Fn4711(*base.Module, int64, int64, int32)
//go:linkname Fn4733 github.com/goccy/linuxwasm2go/p136.Fn4733
func Fn4733(*base.Module, int64, int64, int32, int32, int64) int64
//go:linkname Fn4734 github.com/goccy/linuxwasm2go/p135.Fn4734
func Fn4734(*base.Module, int64, int64, int32, int32, int64) int64
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4838 github.com/goccy/linuxwasm2go/p109.Fn4838
func Fn4838(*base.Module, int64, int64, int32) int64
//go:linkname Fn4861 github.com/goccy/linuxwasm2go/p118.Fn4861
func Fn4861(*base.Module, int64)
//go:linkname Fn4885 github.com/goccy/linuxwasm2go/p114.Fn4885
func Fn4885(*base.Module, int64, int64, int64) int32
//go:linkname Fn4889 github.com/goccy/linuxwasm2go/p95.Fn4889
func Fn4889(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4998 github.com/goccy/linuxwasm2go/p44.Fn4998
func Fn4998(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5028 github.com/goccy/linuxwasm2go/p84.Fn5028
func Fn5028(*base.Module, int64, int64) int32
//go:linkname Fn5034 github.com/goccy/linuxwasm2go/p135.Fn5034
func Fn5034(*base.Module, int64, int64, int64) int64
//go:linkname Fn5041 github.com/goccy/linuxwasm2go/p62.Fn5041
func Fn5041(*base.Module, int64)
//go:linkname Fn5048 github.com/goccy/linuxwasm2go/p98.Fn5048
func Fn5048(*base.Module, int64, int64, int64) int32
//go:linkname Fn5057 github.com/goccy/linuxwasm2go/p103.Fn5057
func Fn5057(*base.Module, int64, int64, int32) int64
//go:linkname Fn5075 github.com/goccy/linuxwasm2go/p101.Fn5075
func Fn5075(*base.Module, int64)
//go:linkname Fn5078 github.com/goccy/linuxwasm2go/p128.Fn5078
func Fn5078(*base.Module, int64, int32) int64
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p83.Fn5083
func Fn5083(*base.Module, int64)
//go:linkname Fn5084 github.com/goccy/linuxwasm2go/p110.Fn5084
func Fn5084(*base.Module, int64, int64) int64
//go:linkname Fn5088 github.com/goccy/linuxwasm2go/p125.Fn5088
func Fn5088(*base.Module, int64, int64)
//go:linkname Fn5090 github.com/goccy/linuxwasm2go/p109.Fn5090
func Fn5090(*base.Module, int64)
//go:linkname Fn5092 github.com/goccy/linuxwasm2go/p129.Fn5092
func Fn5092(*base.Module, int64) int64
//go:linkname Fn5157 github.com/goccy/linuxwasm2go/p101.Fn5157
func Fn5157(*base.Module, int64, int64, int32) int32
//go:linkname Fn5170 github.com/goccy/linuxwasm2go/p114.Fn5170
func Fn5170(*base.Module, int64)
//go:linkname Fn5175 github.com/goccy/linuxwasm2go/p133.Fn5175
func Fn5175(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5177 github.com/goccy/linuxwasm2go/p132.Fn5177
func Fn5177(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn5178 github.com/goccy/linuxwasm2go/p130.Fn5178
func Fn5178(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5250 github.com/goccy/linuxwasm2go/p84.Fn5250
func Fn5250(*base.Module, int64)
//go:linkname Fn5265 github.com/goccy/linuxwasm2go/p116.Fn5265
func Fn5265(*base.Module, int64) int64
//go:linkname Fn5267 github.com/goccy/linuxwasm2go/p106.Fn5267
func Fn5267(*base.Module, int64)
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p128.Fn5352
func Fn5352(*base.Module, int64, int64)
//go:linkname Fn5365 github.com/goccy/linuxwasm2go/p130.Fn5365
func Fn5365(*base.Module, int64, int32) int64
//go:linkname Fn5370 github.com/goccy/linuxwasm2go/p92.Fn5370
func Fn5370(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5409 github.com/goccy/linuxwasm2go/p95.Fn5409
func Fn5409(*base.Module, int64, int64) int32
//go:linkname Fn5457 github.com/goccy/linuxwasm2go/p74.Fn5457
func Fn5457(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5474 github.com/goccy/linuxwasm2go/p111.Fn5474
func Fn5474(*base.Module, int64, int64)
//go:linkname Fn5528 github.com/goccy/linuxwasm2go/p122.Fn5528
func Fn5528(*base.Module, int64, int64, int32) int64
//go:linkname Fn5530 github.com/goccy/linuxwasm2go/p128.Fn5530
func Fn5530(*base.Module, int64, int64)
//go:linkname Fn5536 github.com/goccy/linuxwasm2go/p117.Fn5536
func Fn5536(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5644 github.com/goccy/linuxwasm2go/p50.Fn5644
func Fn5644(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn5654 github.com/goccy/linuxwasm2go/p106.Fn5654
func Fn5654(*base.Module, int64, int64, int64) int32
//go:linkname Fn5657 github.com/goccy/linuxwasm2go/p128.Fn5657
func Fn5657(*base.Module, int64, int64, int64) int64
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5728 github.com/goccy/linuxwasm2go/p98.Fn5728
func Fn5728(*base.Module, int64, int64, int32) int64
//go:linkname Fn5756 github.com/goccy/linuxwasm2go/p80.Fn5756
func Fn5756(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5778 github.com/goccy/linuxwasm2go/p102.Fn5778
func Fn5778(*base.Module, int64, int64) int64
//go:linkname Fn5787 github.com/goccy/linuxwasm2go/p134.Fn5787
func Fn5787(*base.Module, int64) int64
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
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p130.Fn5821
func Fn5821(*base.Module, int64)
//go:linkname Fn5852 github.com/goccy/linuxwasm2go/p134.Fn5852
func Fn5852(*base.Module, int64, int64, int64) int32
//go:linkname Fn5853 github.com/goccy/linuxwasm2go/p132.Fn5853
func Fn5853(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5918 github.com/goccy/linuxwasm2go/p114.Fn5918
func Fn5918(*base.Module, int64, int64) int32
//go:linkname Fn5967 github.com/goccy/linuxwasm2go/p129.Fn5967
func Fn5967(*base.Module, int64, int64) int32
//go:linkname Fn5989 github.com/goccy/linuxwasm2go/p119.Fn5989
func Fn5989(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn5991 github.com/goccy/linuxwasm2go/p121.Fn5991
func Fn5991(*base.Module, int64, int32, int64) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p126.Fn6332
func Fn6332(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6354 github.com/goccy/linuxwasm2go/p137.Fn6354
func Fn6354(*base.Module, int64) int32
//go:linkname Fn6405 github.com/goccy/linuxwasm2go/p100.Fn6405
func Fn6405(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6415 github.com/goccy/linuxwasm2go/p9.Fn6415
func Fn6415(*base.Module, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn6422 github.com/goccy/linuxwasm2go/p124.Fn6422
func Fn6422(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6437 github.com/goccy/linuxwasm2go/p114.Fn6437
func Fn6437(*base.Module, int64, int32, int64)
//go:linkname Fn6516 github.com/goccy/linuxwasm2go/p89.Fn6516
func Fn6516(*base.Module, int64, int32)
//go:linkname Fn6687 github.com/goccy/linuxwasm2go/p124.Fn6687
func Fn6687(*base.Module, int64, int64) int64
//go:linkname Fn6689 github.com/goccy/linuxwasm2go/p128.Fn6689
func Fn6689(*base.Module, int64, int64, int64) int64
//go:linkname Fn6692 github.com/goccy/linuxwasm2go/p77.Fn6692
func Fn6692(*base.Module, int64, int64, int32) int32
//go:linkname Fn6693 github.com/goccy/linuxwasm2go/p40.Fn6693
func Fn6693(*base.Module, int64, int64, int64) int32
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p134.Fn6717
func Fn6717(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6769 github.com/goccy/linuxwasm2go/p96.Fn6769
func Fn6769(*base.Module, int64, int32) int32
//go:linkname Fn6978 github.com/goccy/linuxwasm2go/p127.Fn6978
func Fn6978(*base.Module, int64)
//go:linkname Fn7078 github.com/goccy/linuxwasm2go/p100.Fn7078
func Fn7078(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn7148 github.com/goccy/linuxwasm2go/p84.Fn7148
func Fn7148(*base.Module, int64, int64, int64, int64, int32, int64)
//go:linkname Fn7243 github.com/goccy/linuxwasm2go/p121.Fn7243
func Fn7243(*base.Module, int64, int32, int32) int32
//go:linkname Fn7266 github.com/goccy/linuxwasm2go/p137.Fn7266
func Fn7266(*base.Module, int64) int32
//go:linkname Fn7268 github.com/goccy/linuxwasm2go/p137.Fn7268
func Fn7268(*base.Module, int64)
//go:linkname Fn7270 github.com/goccy/linuxwasm2go/p137.Fn7270
func Fn7270(*base.Module, int64) int64
//go:linkname Fn7280 github.com/goccy/linuxwasm2go/p137.Fn7280
func Fn7280(*base.Module, int64) int64
//go:linkname Fn7282 github.com/goccy/linuxwasm2go/p134.Fn7282
func Fn7282(*base.Module, int64, int64)
//go:linkname Fn7286 github.com/goccy/linuxwasm2go/p136.Fn7286
func Fn7286(*base.Module, int64) int64
//go:linkname Fn7291 github.com/goccy/linuxwasm2go/p130.Fn7291
func Fn7291(*base.Module, int64, int64) int64
//go:linkname Fn7309 github.com/goccy/linuxwasm2go/p108.Fn7309
func Fn7309(*base.Module, int64)
//go:linkname Fn7332 github.com/goccy/linuxwasm2go/p116.Fn7332
func Fn7332(*base.Module, int64, int64, int32) int64
//go:linkname Fn7343 github.com/goccy/linuxwasm2go/p125.Fn7343
func Fn7343(*base.Module, int64, int32, int32) int64
//go:linkname Fn7383 github.com/goccy/linuxwasm2go/p128.Fn7383
func Fn7383(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn7385 github.com/goccy/linuxwasm2go/p80.Fn7385
func Fn7385(*base.Module, int64, int32) int32
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p37.Fn7423
func Fn7423(*base.Module, int64, int32) int32
//go:linkname Fn7472 github.com/goccy/linuxwasm2go/p90.Fn7472
func Fn7472(*base.Module, int64, int64, int32) int32
//go:linkname Fn7476 github.com/goccy/linuxwasm2go/p132.Fn7476
func Fn7476(*base.Module, int64, int64) int32
//go:linkname Fn7492 github.com/goccy/linuxwasm2go/p117.Fn7492
func Fn7492(*base.Module, int64, int64) int32
//go:linkname Fn7494 github.com/goccy/linuxwasm2go/p97.Fn7494
func Fn7494(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7647 github.com/goccy/linuxwasm2go/p92.Fn7647
func Fn7647(*base.Module, int64, int64)
//go:linkname Fn7798 github.com/goccy/linuxwasm2go/p70.Fn7798
func Fn7798(*base.Module, int64, int32, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7895 github.com/goccy/linuxwasm2go/p98.Fn7895
func Fn7895(*base.Module, int64, int64) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7984 github.com/goccy/linuxwasm2go/p135.Fn7984
func Fn7984(*base.Module, int64) int32
//go:linkname Fn8003 github.com/goccy/linuxwasm2go/p135.Fn8003
func Fn8003(*base.Module, int64, int64, int32) int32
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p135.Fn8004
func Fn8004(*base.Module, int64, int64, int32) int32
//go:linkname Fn8012 github.com/goccy/linuxwasm2go/p135.Fn8012
func Fn8012(*base.Module, int64)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p135.Fn8016
func Fn8016(*base.Module, int64)
//go:linkname Fn8019 github.com/goccy/linuxwasm2go/p135.Fn8019
func Fn8019(*base.Module, int64)
//go:linkname Fn8065 github.com/goccy/linuxwasm2go/p134.Fn8065
func Fn8065(*base.Module, int64)
//go:linkname Fn8084 github.com/goccy/linuxwasm2go/p74.Fn8084
func Fn8084(*base.Module, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn8094 github.com/goccy/linuxwasm2go/p65.Fn8094
func Fn8094(*base.Module, int64, int64, int32, int64, int64, int32, int64, int64) int32
//go:linkname Fn8110 github.com/goccy/linuxwasm2go/p111.Fn8110
func Fn8110(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8126 github.com/goccy/linuxwasm2go/p123.Fn8126
func Fn8126(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn8161 github.com/goccy/linuxwasm2go/p77.Fn8161
func Fn8161(*base.Module, int64, int32) int32
//go:linkname Fn8200 github.com/goccy/linuxwasm2go/p126.Fn8200
func Fn8200(*base.Module, int64) int32
//go:linkname Fn8201 github.com/goccy/linuxwasm2go/p131.Fn8201
func Fn8201(*base.Module, int64) int32
//go:linkname Fn8250 github.com/goccy/linuxwasm2go/p112.Fn8250
func Fn8250(*base.Module, int64)
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8272 github.com/goccy/linuxwasm2go/p98.Fn8272
func Fn8272(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn8286 github.com/goccy/linuxwasm2go/p96.Fn8286
func Fn8286(*base.Module, int64) int32
//go:linkname Fn8313 github.com/goccy/linuxwasm2go/p109.Fn8313
func Fn8313(*base.Module, int64)
//go:linkname Fn8416 github.com/goccy/linuxwasm2go/p58.Fn8416
func Fn8416(*base.Module, int64, int64, int64) int64
//go:linkname Fn8427 github.com/goccy/linuxwasm2go/p118.Fn8427
func Fn8427(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn8679 github.com/goccy/linuxwasm2go/p131.Fn8679
func Fn8679(*base.Module, int64)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8705 github.com/goccy/linuxwasm2go/p135.Fn8705
func Fn8705(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p121.Fn8723
func Fn8723(*base.Module, int64, int64, int64) int64
//go:linkname Fn8724 github.com/goccy/linuxwasm2go/p120.Fn8724
func Fn8724(*base.Module, int64, int64) int64
//go:linkname Fn8739 github.com/goccy/linuxwasm2go/p135.Fn8739
func Fn8739(*base.Module, int64, int32)
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8763 github.com/goccy/linuxwasm2go/p126.Fn8763
func Fn8763(*base.Module, int64, int64) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8794 github.com/goccy/linuxwasm2go/p126.Fn8794
func Fn8794(*base.Module, int64, int32, int64) int32
//go:linkname Fn8814 github.com/goccy/linuxwasm2go/p126.Fn8814
func Fn8814(*base.Module, int64, int64, int64)
//go:linkname Fn8914 github.com/goccy/linuxwasm2go/p132.Fn8914
func Fn8914(*base.Module, int64, int32, int32) int64
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p123.Fn8917
func Fn8917(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn9051 github.com/goccy/linuxwasm2go/p137.Fn9051
func Fn9051(*base.Module, int64) int64
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p58.Fn9055
func Fn9055(*base.Module, int64, int32)
//go:linkname Fn9064 github.com/goccy/linuxwasm2go/p86.Fn9064
func Fn9064(*base.Module, int64, int64) int64
//go:linkname Fn9111 github.com/goccy/linuxwasm2go/p68.Fn9111
func Fn9111(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn9166 github.com/goccy/linuxwasm2go/p130.Fn9166
func Fn9166(*base.Module, int64)
//go:linkname Fn9169 github.com/goccy/linuxwasm2go/p137.Fn9169
func Fn9169(*base.Module, int64)
//go:linkname Fn9175 github.com/goccy/linuxwasm2go/p93.Fn9175
func Fn9175(*base.Module, int64)
//go:linkname Fn9215 github.com/goccy/linuxwasm2go/p132.Fn9215
func Fn9215(*base.Module, int32) int32
//go:linkname Fn9283 github.com/goccy/linuxwasm2go/p123.Fn9283
func Fn9283(*base.Module, int64)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9463 github.com/goccy/linuxwasm2go/p88.Fn9463
func Fn9463(*base.Module, int64)
//go:linkname Fn9466 github.com/goccy/linuxwasm2go/p128.Fn9466
func Fn9466(*base.Module, int64)
//go:linkname Fn9482 github.com/goccy/linuxwasm2go/p122.Fn9482
func Fn9482(*base.Module, int64)
//go:linkname Fn9555 github.com/goccy/linuxwasm2go/p54.Fn9555
func Fn9555(*base.Module, int64, int64, int64) int64
//go:linkname Fn9579 github.com/goccy/linuxwasm2go/p89.Fn9579
func Fn9579(*base.Module, int64) int64
//go:linkname Fn9580 github.com/goccy/linuxwasm2go/p115.Fn9580
func Fn9580(*base.Module, int64, int64, int32, int32)
//go:linkname Fn9627 github.com/goccy/linuxwasm2go/p88.Fn9627
func Fn9627(*base.Module, int64)
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9674 github.com/goccy/linuxwasm2go/p116.Fn9674
func Fn9674(*base.Module, int64)
//go:linkname Fn9683 github.com/goccy/linuxwasm2go/p72.Fn9683
func Fn9683(*base.Module, int64, int64, int64) int32
//go:linkname Fn9702 github.com/goccy/linuxwasm2go/p133.Fn9702
func Fn9702(*base.Module, int64, int64, int32) int64
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9806 github.com/goccy/linuxwasm2go/p130.Fn9806
func Fn9806(*base.Module, int64)
//go:linkname Fn9839 github.com/goccy/linuxwasm2go/p27.Fn9839
func Fn9839(*base.Module, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10073 github.com/goccy/linuxwasm2go/p102.Fn10073
func Fn10073(*base.Module)
//go:linkname Fn10146 github.com/goccy/linuxwasm2go/p28.Fn10146
func Fn10146(*base.Module, int64, int32) int32
//go:linkname Fn10155 github.com/goccy/linuxwasm2go/p46.Fn10155
func Fn10155(*base.Module, int64, int64, int64)
//go:linkname Fn10164 github.com/goccy/linuxwasm2go/p130.Fn10164
func Fn10164(*base.Module)
//go:linkname Fn10304 github.com/goccy/linuxwasm2go/p76.Fn10304
func Fn10304(*base.Module)
//go:linkname Fn10325 github.com/goccy/linuxwasm2go/p112.Fn10325
func Fn10325(*base.Module, int64, int32)
//go:linkname Fn10407 github.com/goccy/linuxwasm2go/p124.Fn10407
func Fn10407(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10551 github.com/goccy/linuxwasm2go/p33.Fn10551
func Fn10551(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn10767 github.com/goccy/linuxwasm2go/p61.Fn10767
func Fn10767(*base.Module, int64, int32)
//go:linkname Fn10778 github.com/goccy/linuxwasm2go/p108.Fn10778
func Fn10778(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn11015 github.com/goccy/linuxwasm2go/p75.Fn11015
func Fn11015(*base.Module, int64, int64, int64) int32
//go:linkname Fn11163 github.com/goccy/linuxwasm2go/p95.Fn11163
func Fn11163(*base.Module, int64, int64)
//go:linkname Fn11164 github.com/goccy/linuxwasm2go/p107.Fn11164
func Fn11164(*base.Module, int64)
//go:linkname Fn11236 github.com/goccy/linuxwasm2go/p38.Fn11236
func Fn11236(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn11451 github.com/goccy/linuxwasm2go/p53.Fn11451
func Fn11451(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn11502 github.com/goccy/linuxwasm2go/p123.Fn11502
func Fn11502(*base.Module, int64, int64) int32
//go:linkname Fn11568 github.com/goccy/linuxwasm2go/p108.Fn11568
func Fn11568(*base.Module, int32)
//go:linkname Fn11648 github.com/goccy/linuxwasm2go/p123.Fn11648
func Fn11648(*base.Module, int64)
//go:linkname Fn11676 github.com/goccy/linuxwasm2go/p108.Fn11676
func Fn11676(*base.Module, int64)
//go:linkname Fn11695 github.com/goccy/linuxwasm2go/p125.Fn11695
func Fn11695(*base.Module, int64, int64, int32) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p73.Fn11772
func Fn11772(*base.Module, int64, int32) int32
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p104.Fn11892
func Fn11892(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn11999 github.com/goccy/linuxwasm2go/p134.Fn11999
func Fn11999(*base.Module, int64, int32) int64
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12031 github.com/goccy/linuxwasm2go/p126.Fn12031
func Fn12031(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12187 github.com/goccy/linuxwasm2go/p103.Fn12187
func Fn12187(*base.Module, int64, int64) int32
//go:linkname Fn12244 github.com/goccy/linuxwasm2go/p130.Fn12244
func Fn12244(*base.Module, int64, int64) int32
//go:linkname Fn12255 github.com/goccy/linuxwasm2go/p108.Fn12255
func Fn12255(*base.Module, int64, int64) int32
//go:linkname Fn12256 github.com/goccy/linuxwasm2go/p124.Fn12256
func Fn12256(*base.Module, int64, int64)
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12358 github.com/goccy/linuxwasm2go/p45.Fn12358
func Fn12358(*base.Module, int64, int32, int64)
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12361 github.com/goccy/linuxwasm2go/p85.Fn12361
func Fn12361(*base.Module, int64)
//go:linkname Fn12372 github.com/goccy/linuxwasm2go/p88.Fn12372
func Fn12372(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12420 github.com/goccy/linuxwasm2go/p125.Fn12420
func Fn12420(*base.Module, int64)
//go:linkname Fn12435 github.com/goccy/linuxwasm2go/p74.Fn12435
func Fn12435(*base.Module, int64, int32)
//go:linkname Fn12449 github.com/goccy/linuxwasm2go/p54.Fn12449
func Fn12449(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn12490 github.com/goccy/linuxwasm2go/p96.Fn12490
func Fn12490(*base.Module, int64, int32) int32
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12533 github.com/goccy/linuxwasm2go/p75.Fn12533
func Fn12533(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn12616 github.com/goccy/linuxwasm2go/p93.Fn12616
func Fn12616(*base.Module, int64, int32, int64) int32
//go:linkname Fn12619 github.com/goccy/linuxwasm2go/p102.Fn12619
func Fn12619(*base.Module, int64, int32, int64) int32
//go:linkname Fn13006 github.com/goccy/linuxwasm2go/p122.Fn13006
func Fn13006(*base.Module, int64)
//go:linkname Fn13048 github.com/goccy/linuxwasm2go/p133.Fn13048
func Fn13048(*base.Module, int64, int32) int32
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13123 github.com/goccy/linuxwasm2go/p125.Fn13123
func Fn13123(*base.Module, int64, int64)
//go:linkname Fn13207 github.com/goccy/linuxwasm2go/p134.Fn13207
func Fn13207(*base.Module, int64, int64, int32)
//go:linkname Fn13255 github.com/goccy/linuxwasm2go/p84.Fn13255
func Fn13255(*base.Module, int64, int64, int32) int64
//go:linkname Fn13261 github.com/goccy/linuxwasm2go/p24.Fn13261
func Fn13261(*base.Module, int64, int64) int32
//go:linkname Fn13442 github.com/goccy/linuxwasm2go/p108.Fn13442
func Fn13442(*base.Module, int64, int64)
//go:linkname Fn13448 github.com/goccy/linuxwasm2go/p130.Fn13448
func Fn13448(*base.Module, int64, int64, int64)
//go:linkname Fn13593 github.com/goccy/linuxwasm2go/p84.Fn13593
func Fn13593(*base.Module, int64, int64, int64) int32
//go:linkname Fn13681 github.com/goccy/linuxwasm2go/p89.Fn13681
func Fn13681(*base.Module, int64, int64, int32) int32
//go:linkname Fn13818 github.com/goccy/linuxwasm2go/p64.Fn13818
func Fn13818(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13845 github.com/goccy/linuxwasm2go/p92.Fn13845
func Fn13845(*base.Module, int64, int64, int32) int32
//go:linkname Fn14046 github.com/goccy/linuxwasm2go/p116.Fn14046
func Fn14046(*base.Module, int64, int32) int32
//go:linkname Fn14077 github.com/goccy/linuxwasm2go/p69.Fn14077
func Fn14077(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn14086 github.com/goccy/linuxwasm2go/p97.Fn14086
func Fn14086(*base.Module, int64)
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p101.Fn14101
func Fn14101(*base.Module, int64, int64, int32) int32
//go:linkname Fn14117 github.com/goccy/linuxwasm2go/p92.Fn14117
func Fn14117(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14510 github.com/goccy/linuxwasm2go/p88.Fn14510
func Fn14510(*base.Module, int64, int64, int32) int32
//go:linkname Fn14556 github.com/goccy/linuxwasm2go/p92.Fn14556
func Fn14556(*base.Module, int64, int32, int32)
//go:linkname Fn14575 github.com/goccy/linuxwasm2go/p126.Fn14575
func Fn14575(*base.Module, int64, int64) int64
//go:linkname Fn14650 github.com/goccy/linuxwasm2go/p74.Fn14650
func Fn14650(*base.Module, int64, int64, int32) int32
//go:linkname Fn14712 github.com/goccy/linuxwasm2go/p83.Fn14712
func Fn14712(*base.Module, int64, int32, int32)
//go:linkname Fn14779 github.com/goccy/linuxwasm2go/p135.Fn14779
func Fn14779(*base.Module, int64)
//go:linkname Fn14795 github.com/goccy/linuxwasm2go/p92.Fn14795
func Fn14795(*base.Module, int64, int32) int32
//go:linkname Fn14972 github.com/goccy/linuxwasm2go/p120.Fn14972
func Fn14972(*base.Module, int64, int64, int64)
//go:linkname Fn14973 github.com/goccy/linuxwasm2go/p91.Fn14973
func Fn14973(*base.Module, int64, int64)
//go:linkname Fn14999 github.com/goccy/linuxwasm2go/p81.Fn14999
func Fn14999(*base.Module, int64)
//go:linkname Fn15003 github.com/goccy/linuxwasm2go/p126.Fn15003
func Fn15003(*base.Module, int64)
//go:linkname Fn15004 github.com/goccy/linuxwasm2go/p57.Fn15004
func Fn15004(*base.Module, int64, int64, int64) int32
//go:linkname Fn15020 github.com/goccy/linuxwasm2go/p125.Fn15020
func Fn15020(*base.Module, int64)
//go:linkname Fn15026 github.com/goccy/linuxwasm2go/p84.Fn15026
func Fn15026(*base.Module, int64)
//go:linkname Fn15028 github.com/goccy/linuxwasm2go/p118.Fn15028
func Fn15028(*base.Module, int64)
//go:linkname Fn15040 github.com/goccy/linuxwasm2go/p94.Fn15040
func Fn15040(*base.Module, int64, int64) int32
//go:linkname Fn15042 github.com/goccy/linuxwasm2go/p126.Fn15042
func Fn15042(*base.Module, int64) int32
//go:linkname Fn15055 github.com/goccy/linuxwasm2go/p89.Fn15055
func Fn15055(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn15124 github.com/goccy/linuxwasm2go/p120.Fn15124
func Fn15124(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn15214 github.com/goccy/linuxwasm2go/p131.Fn15214
func Fn15214(*base.Module, int64)
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15233 github.com/goccy/linuxwasm2go/p135.Fn15233
func Fn15233(*base.Module, int64, int32) int64
//go:linkname Fn15243 github.com/goccy/linuxwasm2go/p137.Fn15243
func Fn15243(*base.Module, int64) int32
//go:linkname Fn15534 github.com/goccy/linuxwasm2go/p132.Fn15534
func Fn15534(*base.Module, int64) int32
//go:linkname Fn15619 github.com/goccy/linuxwasm2go/p102.Fn15619
func Fn15619(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn15661 github.com/goccy/linuxwasm2go/p134.Fn15661
func Fn15661(*base.Module, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15929 github.com/goccy/linuxwasm2go/p98.Fn15929
func Fn15929(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15938 github.com/goccy/linuxwasm2go/p119.Fn15938
func Fn15938(*base.Module, int64, int32, int32) int32
//go:linkname Fn15951 github.com/goccy/linuxwasm2go/p53.Fn15951
func Fn15951(*base.Module, int64) int32
//go:linkname Fn15957 github.com/goccy/linuxwasm2go/p82.Fn15957
func Fn15957(*base.Module, int64) int32
//go:linkname Fn15958 github.com/goccy/linuxwasm2go/p113.Fn15958
func Fn15958(*base.Module, int64) int32
//go:linkname Fn15962 github.com/goccy/linuxwasm2go/p111.Fn15962
func Fn15962(*base.Module, int64, int32) int32
//go:linkname Fn15963 github.com/goccy/linuxwasm2go/p108.Fn15963
func Fn15963(*base.Module, int64, int32) int32
//go:linkname Fn15964 github.com/goccy/linuxwasm2go/p73.Fn15964
func Fn15964(*base.Module, int64, int32) int32
//go:linkname Fn15970 github.com/goccy/linuxwasm2go/p109.Fn15970
func Fn15970(*base.Module, int64, int32) int32
//go:linkname Fn15971 github.com/goccy/linuxwasm2go/p117.Fn15971
func Fn15971(*base.Module, int64, int32) int32
//go:linkname Fn15974 github.com/goccy/linuxwasm2go/p88.Fn15974
func Fn15974(*base.Module, int64) int32
//go:linkname Fn15984 github.com/goccy/linuxwasm2go/p132.Fn15984
func Fn15984(*base.Module, int64) int32
//go:linkname Fn15993 github.com/goccy/linuxwasm2go/p105.Fn15993
func Fn15993(*base.Module, int64) int32
//go:linkname Fn16108 github.com/goccy/linuxwasm2go/p125.Fn16108
func Fn16108(*base.Module, int64) int32
//go:linkname Fn16160 github.com/goccy/linuxwasm2go/p136.Fn16160
func Fn16160(*base.Module, int64) int64
//go:linkname Fn16167 github.com/goccy/linuxwasm2go/p118.Fn16167
func Fn16167(*base.Module, int32, int64) int64
//go:linkname Fn16246 github.com/goccy/linuxwasm2go/p126.Fn16246
func Fn16246(*base.Module, int64, int64) int64
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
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
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16384 github.com/goccy/linuxwasm2go/p90.Fn16384
func Fn16384(*base.Module, int64, int64, int64) int64
//go:linkname Fn16388 github.com/goccy/linuxwasm2go/p84.Fn16388
func Fn16388(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16404 github.com/goccy/linuxwasm2go/p133.Fn16404
func Fn16404(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16415 github.com/goccy/linuxwasm2go/p23.Fn16415
func Fn16415(*base.Module, int64, int64, int32) int64
//go:linkname Fn16418 github.com/goccy/linuxwasm2go/p112.Fn16418
func Fn16418(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16434 github.com/goccy/linuxwasm2go/p135.Fn16434
func Fn16434(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16461 github.com/goccy/linuxwasm2go/p129.Fn16461
func Fn16461(*base.Module, int64, int64) int64
//go:linkname Fn16471 github.com/goccy/linuxwasm2go/p115.Fn16471
func Fn16471(*base.Module, int64)
//go:linkname Fn16475 github.com/goccy/linuxwasm2go/p71.Fn16475
func Fn16475(*base.Module, int64)
