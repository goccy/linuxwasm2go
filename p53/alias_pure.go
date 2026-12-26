//go:build !(linux || darwin) || !arm64 && !amd64

package p53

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
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p104.Fn810
func Fn810(*base.Module, int64, int32, int32) int32
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn1055 github.com/goccy/linuxwasm2go/p133.Fn1055
func Fn1055(*base.Module, int64, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1108 github.com/goccy/linuxwasm2go/p87.Fn1108
func Fn1108(*base.Module, int64, int64)
//go:linkname Fn1375 github.com/goccy/linuxwasm2go/p114.Fn1375
func Fn1375(*base.Module, int64)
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
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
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
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1534 github.com/goccy/linuxwasm2go/p133.Fn1534
func Fn1534(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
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
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1920 github.com/goccy/linuxwasm2go/p84.Fn1920
func Fn1920(*base.Module)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p74.Fn1973
func Fn1973(*base.Module, int32)
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p102.Fn1975
func Fn1975(*base.Module, int64) int32
//go:linkname Fn1983 github.com/goccy/linuxwasm2go/p52.Fn1983
func Fn1983(*base.Module, int32) int32
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p136.Fn1988
func Fn1988(*base.Module) int64
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p107.Fn2221
func Fn2221(*base.Module, int64, int64) int32
//go:linkname Fn2223 github.com/goccy/linuxwasm2go/p105.Fn2223
func Fn2223(*base.Module, int64, int64, int64) int64
//go:linkname Fn2245 github.com/goccy/linuxwasm2go/p42.Fn2245
func Fn2245(*base.Module, int64, int32, int32, int64, int64, int32, int32) int64
//go:linkname Fn2265 github.com/goccy/linuxwasm2go/p102.Fn2265
func Fn2265(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn2325 github.com/goccy/linuxwasm2go/p132.Fn2325
func Fn2325(*base.Module, int64, int64) int64
//go:linkname Fn2499 github.com/goccy/linuxwasm2go/p102.Fn2499
func Fn2499(*base.Module, int64)
//go:linkname Fn2502 github.com/goccy/linuxwasm2go/p95.Fn2502
func Fn2502(*base.Module, int64, int64) int32
//go:linkname Fn2507 github.com/goccy/linuxwasm2go/p36.Fn2507
func Fn2507(*base.Module, int64, int64, int32)
//go:linkname Fn2508 github.com/goccy/linuxwasm2go/p87.Fn2508
func Fn2508(*base.Module)
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p36.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2527 github.com/goccy/linuxwasm2go/p116.Fn2527
func Fn2527(*base.Module, int64, int64, int64) int32
//go:linkname Fn2528 github.com/goccy/linuxwasm2go/p36.Fn2528
func Fn2528(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn2535 github.com/goccy/linuxwasm2go/p110.Fn2535
func Fn2535(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn2536 github.com/goccy/linuxwasm2go/p36.Fn2536
func Fn2536(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p127.Fn2628
func Fn2628(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2889 github.com/goccy/linuxwasm2go/p93.Fn2889
func Fn2889(*base.Module, int32) int64
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p103.Fn3178
func Fn3178(*base.Module, int64, int64) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3479 github.com/goccy/linuxwasm2go/p102.Fn3479
func Fn3479(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p62.Fn3481
func Fn3481(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3495 github.com/goccy/linuxwasm2go/p96.Fn3495
func Fn3495(*base.Module, int64, int32, int32) int64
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
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p58.Fn3531
func Fn3531(*base.Module, int64, int64) int32
//go:linkname Fn3532 github.com/goccy/linuxwasm2go/p74.Fn3532
func Fn3532(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3533 github.com/goccy/linuxwasm2go/p71.Fn3533
func Fn3533(*base.Module, int64, int64, int64)
//go:linkname Fn3534 github.com/goccy/linuxwasm2go/p95.Fn3534
func Fn3534(*base.Module, int64) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p84.Fn4176
func Fn4176(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn4225 github.com/goccy/linuxwasm2go/p94.Fn4225
func Fn4225(*base.Module, int64) int32
//go:linkname Fn4267 github.com/goccy/linuxwasm2go/p116.Fn4267
func Fn4267(*base.Module, int64) int32
//go:linkname Fn4268 github.com/goccy/linuxwasm2go/p99.Fn4268
func Fn4268(*base.Module, int64, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p131.Fn4410
func Fn4410(*base.Module, int64)
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p134.Fn4417
func Fn4417(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p123.Fn4424
func Fn4424(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4433 github.com/goccy/linuxwasm2go/p121.Fn4433
func Fn4433(*base.Module, int64, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4534 github.com/goccy/linuxwasm2go/p136.Fn4534
func Fn4534(*base.Module)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4838 github.com/goccy/linuxwasm2go/p109.Fn4838
func Fn4838(*base.Module, int64, int64, int32) int64
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4936 github.com/goccy/linuxwasm2go/p127.Fn4936
func Fn4936(*base.Module, int64, int32) int64
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5071 github.com/goccy/linuxwasm2go/p133.Fn5071
func Fn5071(*base.Module, int64, int64)
//go:linkname Fn5139 github.com/goccy/linuxwasm2go/p89.Fn5139
func Fn5139(*base.Module, int32, int64) int64
//go:linkname Fn5140 github.com/goccy/linuxwasm2go/p94.Fn5140
func Fn5140(*base.Module, int64, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn6549 github.com/goccy/linuxwasm2go/p77.Fn6549
func Fn6549(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p130.Fn6551
func Fn6551(*base.Module, int64)
//go:linkname Fn6555 github.com/goccy/linuxwasm2go/p109.Fn6555
func Fn6555(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p109.Fn7576
func Fn7576(*base.Module, int64, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8257 github.com/goccy/linuxwasm2go/p94.Fn8257
func Fn8257(*base.Module, int64, int32)
//go:linkname Fn8258 github.com/goccy/linuxwasm2go/p89.Fn8258
func Fn8258(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8265 github.com/goccy/linuxwasm2go/p102.Fn8265
func Fn8265(*base.Module, int64)
//go:linkname Fn8267 github.com/goccy/linuxwasm2go/p96.Fn8267
func Fn8267(*base.Module, int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p135.Fn8299
func Fn8299(*base.Module, int32) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8313 github.com/goccy/linuxwasm2go/p109.Fn8313
func Fn8313(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8764 github.com/goccy/linuxwasm2go/p133.Fn8764
func Fn8764(*base.Module, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8776 github.com/goccy/linuxwasm2go/p79.Fn8776
func Fn8776(*base.Module, int64, int64, int32) int32
//go:linkname Fn8814 github.com/goccy/linuxwasm2go/p126.Fn8814
func Fn8814(*base.Module, int64, int64, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8910 github.com/goccy/linuxwasm2go/p128.Fn8910
func Fn8910(*base.Module, int64, int64, int64) int64
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p136.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9373 github.com/goccy/linuxwasm2go/p104.Fn9373
func Fn9373(*base.Module) int32
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn11441 github.com/goccy/linuxwasm2go/p118.Fn11441
func Fn11441(*base.Module, int64)
//go:linkname Fn11442 github.com/goccy/linuxwasm2go/p86.Fn11442
func Fn11442(*base.Module, int64, int64, int32) int32
//go:linkname Fn11446 github.com/goccy/linuxwasm2go/p68.Fn11446
func Fn11446(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn11449 github.com/goccy/linuxwasm2go/p88.Fn11449
func Fn11449(*base.Module, int64, int64) int32
//go:linkname Fn11464 github.com/goccy/linuxwasm2go/p34.Fn11464
func Fn11464(*base.Module, int32) int64
//go:linkname Fn11600 github.com/goccy/linuxwasm2go/p111.Fn11600
func Fn11600(*base.Module, int64, int64) int32
//go:linkname Fn11629 github.com/goccy/linuxwasm2go/p129.Fn11629
func Fn11629(*base.Module, int64, int32)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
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
//go:linkname Fn12224 github.com/goccy/linuxwasm2go/p136.Fn12224
func Fn12224(*base.Module, int64) int32
//go:linkname Fn12229 github.com/goccy/linuxwasm2go/p134.Fn12229
func Fn12229(*base.Module, int64, int32) int64
//go:linkname Fn12239 github.com/goccy/linuxwasm2go/p88.Fn12239
func Fn12239(*base.Module, int64, int64, int64) int32
//go:linkname Fn12253 github.com/goccy/linuxwasm2go/p47.Fn12253
func Fn12253(*base.Module, int64) int32
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12356 github.com/goccy/linuxwasm2go/p100.Fn12356
func Fn12356(*base.Module, int64)
//go:linkname Fn12358 github.com/goccy/linuxwasm2go/p45.Fn12358
func Fn12358(*base.Module, int64, int32, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12437 github.com/goccy/linuxwasm2go/p113.Fn12437
func Fn12437(*base.Module, int64, int64, int64) int64
//go:linkname Fn12439 github.com/goccy/linuxwasm2go/p54.Fn12439
func Fn12439(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn12449 github.com/goccy/linuxwasm2go/p54.Fn12449
func Fn12449(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn12504 github.com/goccy/linuxwasm2go/p128.Fn12504
func Fn12504(*base.Module, int32, int64, int32, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn12854 github.com/goccy/linuxwasm2go/p96.Fn12854
func Fn12854(*base.Module, int64, int32, int32) int32
//go:linkname Fn12856 github.com/goccy/linuxwasm2go/p100.Fn12856
func Fn12856(*base.Module, int64, int32, int32) int32
//go:linkname Fn13124 github.com/goccy/linuxwasm2go/p130.Fn13124
func Fn13124(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn13210 github.com/goccy/linuxwasm2go/p136.Fn13210
func Fn13210(*base.Module, int64)
//go:linkname Fn13258 github.com/goccy/linuxwasm2go/p69.Fn13258
func Fn13258(*base.Module, int64, int64) int32
//go:linkname Fn13471 github.com/goccy/linuxwasm2go/p87.Fn13471
func Fn13471(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13532 github.com/goccy/linuxwasm2go/p85.Fn13532
func Fn13532(*base.Module, int64, int64)
//go:linkname Fn13541 github.com/goccy/linuxwasm2go/p122.Fn13541
func Fn13541(*base.Module, int64, int64, int64) int64
//go:linkname Fn13542 github.com/goccy/linuxwasm2go/p103.Fn13542
func Fn13542(*base.Module, int64, int32, int64) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p45.Fn13957
func Fn13957(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn14065 github.com/goccy/linuxwasm2go/p136.Fn14065
func Fn14065(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p85.Fn14140
func Fn14140(*base.Module, int64)
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p119.Fn14151
func Fn14151(*base.Module, int64)
//go:linkname Fn14169 github.com/goccy/linuxwasm2go/p77.Fn14169
func Fn14169(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn14203 github.com/goccy/linuxwasm2go/p101.Fn14203
func Fn14203(*base.Module, int64, int64)
//go:linkname Fn14224 github.com/goccy/linuxwasm2go/p112.Fn14224
func Fn14224(*base.Module, int64, int32, int32)
//go:linkname Fn14378 github.com/goccy/linuxwasm2go/p83.Fn14378
func Fn14378(*base.Module, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14398 github.com/goccy/linuxwasm2go/p91.Fn14398
func Fn14398(*base.Module, int64, int64) int32
//go:linkname Fn14439 github.com/goccy/linuxwasm2go/p104.Fn14439
func Fn14439(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p47.Fn14455
func Fn14455(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14486 github.com/goccy/linuxwasm2go/p133.Fn14486
func Fn14486(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15244 github.com/goccy/linuxwasm2go/p135.Fn15244
func Fn15244(*base.Module, int64, int64, int32) int64
//go:linkname Fn15863 github.com/goccy/linuxwasm2go/p128.Fn15863
func Fn15863(*base.Module, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15938 github.com/goccy/linuxwasm2go/p119.Fn15938
func Fn15938(*base.Module, int64, int32, int32) int32
//go:linkname Fn15939 github.com/goccy/linuxwasm2go/p135.Fn15939
func Fn15939(*base.Module, int64, int32) int32
//go:linkname Fn15960 github.com/goccy/linuxwasm2go/p118.Fn15960
func Fn15960(*base.Module, int64, int64) int32
//go:linkname Fn15971 github.com/goccy/linuxwasm2go/p117.Fn15971
func Fn15971(*base.Module, int64, int32) int32
//go:linkname Fn15978 github.com/goccy/linuxwasm2go/p126.Fn15978
func Fn15978(*base.Module, int64, int32, int64) int32
//go:linkname Fn15987 github.com/goccy/linuxwasm2go/p93.Fn15987
func Fn15987(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15990 github.com/goccy/linuxwasm2go/p83.Fn15990
func Fn15990(*base.Module, int64, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn16034 github.com/goccy/linuxwasm2go/p127.Fn16034
func Fn16034(*base.Module, int64, int64, int32)
//go:linkname Fn16242 github.com/goccy/linuxwasm2go/p101.Fn16242
func Fn16242(*base.Module, int64, int64, int64) int64
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16292 github.com/goccy/linuxwasm2go/p108.Fn16292
func Fn16292(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16307 github.com/goccy/linuxwasm2go/p138.Fn16307
func Fn16307(*base.Module, int64, int32)
//go:linkname Fn16353 github.com/goccy/linuxwasm2go/p82.Fn16353
func Fn16353(*base.Module, int64, int64, int64) int64
//go:linkname Fn16365 github.com/goccy/linuxwasm2go/p138.Fn16365
func Fn16365(*base.Module, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16384 github.com/goccy/linuxwasm2go/p90.Fn16384
func Fn16384(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16400 github.com/goccy/linuxwasm2go/p136.Fn16400
func Fn16400(*base.Module, int64, int32) int64
//go:linkname Fn16402 github.com/goccy/linuxwasm2go/p136.Fn16402
func Fn16402(*base.Module, int64, int64, int32) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16466 github.com/goccy/linuxwasm2go/p136.Fn16466
func Fn16466(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn16468 github.com/goccy/linuxwasm2go/p124.Fn16468
func Fn16468(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17809 github.com/goccy/linuxwasm2go/p82.Fn17809
func Fn17809(*base.Module, int64, int64, int64)
//go:linkname Fn17885 github.com/goccy/linuxwasm2go/p81.Fn17885
func Fn17885(*base.Module, int64, int32, int32)
