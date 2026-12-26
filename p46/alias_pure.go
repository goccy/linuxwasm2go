//go:build !(linux || darwin) || !arm64 && !amd64

package p46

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
//go:linkname Fn256 github.com/goccy/linuxwasm2go/p135.Fn256
func Fn256(*base.Module) int64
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
//go:linkname Fn392 github.com/goccy/linuxwasm2go/p136.Fn392
func Fn392(*base.Module, int64)
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p137.Fn423
func Fn423(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p125.Fn781
func Fn781(*base.Module, int64, int64)
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p104.Fn810
func Fn810(*base.Module, int64, int32, int32) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn912 github.com/goccy/linuxwasm2go/p131.Fn912
func Fn912(*base.Module, int64, int64)
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p138.Fn1015
func Fn1015(*base.Module)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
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
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1505 github.com/goccy/linuxwasm2go/p136.Fn1505
func Fn1505(*base.Module) int32
//go:linkname Fn1506 github.com/goccy/linuxwasm2go/p125.Fn1506
func Fn1506(*base.Module)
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
//go:linkname Fn1551 github.com/goccy/linuxwasm2go/p86.Fn1551
func Fn1551(*base.Module, int64, int64, int64) int32
//go:linkname Fn1554 github.com/goccy/linuxwasm2go/p75.Fn1554
func Fn1554(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p85.Fn1556
func Fn1556(*base.Module, int64, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1570 github.com/goccy/linuxwasm2go/p136.Fn1570
func Fn1570(*base.Module, int32)
//go:linkname Fn1587 github.com/goccy/linuxwasm2go/p108.Fn1587
func Fn1587(*base.Module, int64)
//go:linkname Fn1589 github.com/goccy/linuxwasm2go/p78.Fn1589
func Fn1589(*base.Module, int32, int64, int64) int32
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p135.Fn1620
func Fn1620(*base.Module)
//go:linkname Fn1621 github.com/goccy/linuxwasm2go/p135.Fn1621
func Fn1621(*base.Module)
//go:linkname Fn1622 github.com/goccy/linuxwasm2go/p134.Fn1622
func Fn1622(*base.Module) int32
//go:linkname Fn1632 github.com/goccy/linuxwasm2go/p137.Fn1632
func Fn1632(*base.Module) int64
//go:linkname Fn1636 github.com/goccy/linuxwasm2go/p112.Fn1636
func Fn1636(*base.Module, int64, int64) int32
//go:linkname Fn1637 github.com/goccy/linuxwasm2go/p114.Fn1637
func Fn1637(*base.Module, int64)
//go:linkname Fn1644 github.com/goccy/linuxwasm2go/p109.Fn1644
func Fn1644(*base.Module, int64, int64) int32
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p71.Fn1646
func Fn1646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1647 github.com/goccy/linuxwasm2go/p71.Fn1647
func Fn1647(*base.Module, int64, int64, int64) int32
//go:linkname Fn1649 github.com/goccy/linuxwasm2go/p119.Fn1649
func Fn1649(*base.Module, int64) int64
//go:linkname Fn1650 github.com/goccy/linuxwasm2go/p136.Fn1650
func Fn1650(*base.Module, int64, int64, int64) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1738 github.com/goccy/linuxwasm2go/p134.Fn1738
func Fn1738(*base.Module, int64) int32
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
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p107.Fn2221
func Fn2221(*base.Module, int64, int64) int32
//go:linkname Fn2223 github.com/goccy/linuxwasm2go/p105.Fn2223
func Fn2223(*base.Module, int64, int64, int64) int64
//go:linkname Fn2225 github.com/goccy/linuxwasm2go/p79.Fn2225
func Fn2225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn2258 github.com/goccy/linuxwasm2go/p61.Fn2258
func Fn2258(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p127.Fn2628
func Fn2628(*base.Module, int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2713 github.com/goccy/linuxwasm2go/p138.Fn2713
func Fn2713(*base.Module, int64)
//go:linkname Fn2787 github.com/goccy/linuxwasm2go/p138.Fn2787
func Fn2787(*base.Module, int64)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2888 github.com/goccy/linuxwasm2go/p95.Fn2888
func Fn2888(*base.Module, int64, int64, int32) int64
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2975 github.com/goccy/linuxwasm2go/p135.Fn2975
func Fn2975(*base.Module, int64, int64) int64
//go:linkname Fn3011 github.com/goccy/linuxwasm2go/p128.Fn3011
func Fn3011(*base.Module, int64, int32, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p103.Fn3178
func Fn3178(*base.Module, int64, int64) int32
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p114.Fn3184
func Fn3184(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p123.Fn3185
func Fn3185(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn3229 github.com/goccy/linuxwasm2go/p77.Fn3229
func Fn3229(*base.Module, int64) int32
//go:linkname Fn3233 github.com/goccy/linuxwasm2go/p121.Fn3233
func Fn3233(*base.Module, int64) int32
//go:linkname Fn3314 github.com/goccy/linuxwasm2go/p85.Fn3314
func Fn3314(*base.Module, int64) int32
//go:linkname Fn3333 github.com/goccy/linuxwasm2go/p99.Fn3333
func Fn3333(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p63.Fn3407
func Fn3407(*base.Module, int64)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3427 github.com/goccy/linuxwasm2go/p134.Fn3427
func Fn3427(*base.Module, int64, int32)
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
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3778 github.com/goccy/linuxwasm2go/p129.Fn3778
func Fn3778(*base.Module, int64, int64, int32) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3783 github.com/goccy/linuxwasm2go/p132.Fn3783
func Fn3783(*base.Module, int64)
//go:linkname Fn3853 github.com/goccy/linuxwasm2go/p74.Fn3853
func Fn3853(*base.Module, int64) int32
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4023 github.com/goccy/linuxwasm2go/p76.Fn4023
func Fn4023(*base.Module, int64) int32
//go:linkname Fn4047 github.com/goccy/linuxwasm2go/p108.Fn4047
func Fn4047(*base.Module, int64) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4335 github.com/goccy/linuxwasm2go/p127.Fn4335
func Fn4335(*base.Module, int64, int64)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4387 github.com/goccy/linuxwasm2go/p128.Fn4387
func Fn4387(*base.Module, int64, int64) int32
//go:linkname Fn4441 github.com/goccy/linuxwasm2go/p138.Fn4441
func Fn4441(*base.Module, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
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
//go:linkname Fn4547 github.com/goccy/linuxwasm2go/p90.Fn4547
func Fn4547(*base.Module, int64, int64, int32) int64
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4564 github.com/goccy/linuxwasm2go/p75.Fn4564
func Fn4564(*base.Module, int64, int64, int32) int64
//go:linkname Fn4574 github.com/goccy/linuxwasm2go/p43.Fn4574
func Fn4574(*base.Module, int64, int64) int32
//go:linkname Fn4578 github.com/goccy/linuxwasm2go/p73.Fn4578
func Fn4578(*base.Module, int64, int64, int32)
//go:linkname Fn4581 github.com/goccy/linuxwasm2go/p82.Fn4581
func Fn4581(*base.Module, int64, int64, int32) int32
//go:linkname Fn4613 github.com/goccy/linuxwasm2go/p138.Fn4613
func Fn4613(*base.Module, int64) int64
//go:linkname Fn4626 github.com/goccy/linuxwasm2go/p123.Fn4626
func Fn4626(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn4640 github.com/goccy/linuxwasm2go/p120.Fn4640
func Fn4640(*base.Module, int64, int64, int64, int32)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p61.Fn4653
func Fn4653(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4655 github.com/goccy/linuxwasm2go/p116.Fn4655
func Fn4655(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4785 github.com/goccy/linuxwasm2go/p97.Fn4785
func Fn4785(*base.Module, int64, int32)
//go:linkname Fn4838 github.com/goccy/linuxwasm2go/p109.Fn4838
func Fn4838(*base.Module, int64, int64, int32) int64
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4883 github.com/goccy/linuxwasm2go/p103.Fn4883
func Fn4883(*base.Module, int64, int64) int32
//go:linkname Fn4889 github.com/goccy/linuxwasm2go/p95.Fn4889
func Fn4889(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p98.Fn4890
func Fn4890(*base.Module, int64)
//go:linkname Fn4893 github.com/goccy/linuxwasm2go/p137.Fn4893
func Fn4893(*base.Module, int64, int64) int32
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p133.Fn4997
func Fn4997(*base.Module, int64, int32)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5009 github.com/goccy/linuxwasm2go/p128.Fn5009
func Fn5009(*base.Module, int64)
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5147 github.com/goccy/linuxwasm2go/p126.Fn5147
func Fn5147(*base.Module, int64, int64)
//go:linkname Fn5152 github.com/goccy/linuxwasm2go/p120.Fn5152
func Fn5152(*base.Module, int64, int64, int32) int32
//go:linkname Fn5153 github.com/goccy/linuxwasm2go/p129.Fn5153
func Fn5153(*base.Module, int64, int32) int32
//go:linkname Fn5155 github.com/goccy/linuxwasm2go/p128.Fn5155
func Fn5155(*base.Module, int64, int64, int32) int32
//go:linkname Fn5157 github.com/goccy/linuxwasm2go/p101.Fn5157
func Fn5157(*base.Module, int64, int64, int32) int32
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5847 github.com/goccy/linuxwasm2go/p137.Fn5847
func Fn5847(*base.Module, int64, int64)
//go:linkname Fn5867 github.com/goccy/linuxwasm2go/p137.Fn5867
func Fn5867(*base.Module, int64, int64)
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p126.Fn5874
func Fn5874(*base.Module, int64, int64)
//go:linkname Fn5876 github.com/goccy/linuxwasm2go/p135.Fn5876
func Fn5876(*base.Module, int64, int64)
//go:linkname Fn6787 github.com/goccy/linuxwasm2go/p61.Fn6787
func Fn6787(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6810 github.com/goccy/linuxwasm2go/p90.Fn6810
func Fn6810(*base.Module, int64, int64) int32
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p101.Fn6841
func Fn6841(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6842 github.com/goccy/linuxwasm2go/p89.Fn6842
func Fn6842(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6856 github.com/goccy/linuxwasm2go/p84.Fn6856
func Fn6856(*base.Module, int64, int64, int64) int32
//go:linkname Fn6874 github.com/goccy/linuxwasm2go/p95.Fn6874
func Fn6874(*base.Module, int64, int32) int32
//go:linkname Fn7251 github.com/goccy/linuxwasm2go/p128.Fn7251
func Fn7251(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7254 github.com/goccy/linuxwasm2go/p128.Fn7254
func Fn7254(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn7259 github.com/goccy/linuxwasm2go/p93.Fn7259
func Fn7259(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7264 github.com/goccy/linuxwasm2go/p79.Fn7264
func Fn7264(*base.Module, int64, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn7271 github.com/goccy/linuxwasm2go/p136.Fn7271
func Fn7271(*base.Module, int64) int32
//go:linkname Fn7312 github.com/goccy/linuxwasm2go/p126.Fn7312
func Fn7312(*base.Module, int64, int64) int32
//go:linkname Fn7349 github.com/goccy/linuxwasm2go/p65.Fn7349
func Fn7349(*base.Module, int64, int64) int64
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p123.Fn7421
func Fn7421(*base.Module, int64, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7967 github.com/goccy/linuxwasm2go/p135.Fn7967
func Fn7967(*base.Module, int64) int32
//go:linkname Fn7980 github.com/goccy/linuxwasm2go/p134.Fn7980
func Fn7980(*base.Module, int64, int64, int64) int32
//go:linkname Fn8200 github.com/goccy/linuxwasm2go/p126.Fn8200
func Fn8200(*base.Module, int64) int32
//go:linkname Fn8201 github.com/goccy/linuxwasm2go/p131.Fn8201
func Fn8201(*base.Module, int64) int32
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p129.Fn8247
func Fn8247(*base.Module, int64, int64) int64
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8320 github.com/goccy/linuxwasm2go/p133.Fn8320
func Fn8320(*base.Module, int64)
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p137.Fn8321
func Fn8321(*base.Module, int64)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8897 github.com/goccy/linuxwasm2go/p126.Fn8897
func Fn8897(*base.Module, int64) int64
//go:linkname Fn8910 github.com/goccy/linuxwasm2go/p128.Fn8910
func Fn8910(*base.Module, int64, int64, int64) int64
//go:linkname Fn10064 github.com/goccy/linuxwasm2go/p120.Fn10064
func Fn10064(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn10078 github.com/goccy/linuxwasm2go/p136.Fn10078
func Fn10078(*base.Module, int64, int64)
//go:linkname Fn10080 github.com/goccy/linuxwasm2go/p137.Fn10080
func Fn10080(*base.Module, int64, int64) int32
//go:linkname Fn10169 github.com/goccy/linuxwasm2go/p130.Fn10169
func Fn10169(*base.Module, int64) int64
//go:linkname Fn10218 github.com/goccy/linuxwasm2go/p128.Fn10218
func Fn10218(*base.Module, int64)
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn12007 github.com/goccy/linuxwasm2go/p136.Fn12007
func Fn12007(*base.Module, int64)
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12073 github.com/goccy/linuxwasm2go/p72.Fn12073
func Fn12073(*base.Module, int64)
//go:linkname Fn12146 github.com/goccy/linuxwasm2go/p100.Fn12146
func Fn12146(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn13415 github.com/goccy/linuxwasm2go/p132.Fn13415
func Fn13415(*base.Module, int64, int64, int32)
//go:linkname Fn13424 github.com/goccy/linuxwasm2go/p132.Fn13424
func Fn13424(*base.Module, int64, int64)
//go:linkname Fn13425 github.com/goccy/linuxwasm2go/p102.Fn13425
func Fn13425(*base.Module, int64, int64) int32
//go:linkname Fn13444 github.com/goccy/linuxwasm2go/p109.Fn13444
func Fn13444(*base.Module, int64, int64, int64) int32
//go:linkname Fn13514 github.com/goccy/linuxwasm2go/p107.Fn13514
func Fn13514(*base.Module, int64, int64) int32
//go:linkname Fn13516 github.com/goccy/linuxwasm2go/p101.Fn13516
func Fn13516(*base.Module, int64, int32, int64) int64
//go:linkname Fn13703 github.com/goccy/linuxwasm2go/p85.Fn13703
func Fn13703(*base.Module, int64, int64) int64
//go:linkname Fn14211 github.com/goccy/linuxwasm2go/p58.Fn14211
func Fn14211(*base.Module, int64, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn14219 github.com/goccy/linuxwasm2go/p137.Fn14219
func Fn14219(*base.Module, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14228 github.com/goccy/linuxwasm2go/p137.Fn14228
func Fn14228(*base.Module, int64)
//go:linkname Fn14249 github.com/goccy/linuxwasm2go/p81.Fn14249
func Fn14249(*base.Module, int64) int32
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16275 github.com/goccy/linuxwasm2go/p72.Fn16275
func Fn16275(*base.Module, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16292 github.com/goccy/linuxwasm2go/p108.Fn16292
func Fn16292(*base.Module, int64)
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16359 github.com/goccy/linuxwasm2go/p127.Fn16359
func Fn16359(*base.Module, int64, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16400 github.com/goccy/linuxwasm2go/p136.Fn16400
func Fn16400(*base.Module, int64, int32) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16418 github.com/goccy/linuxwasm2go/p112.Fn16418
func Fn16418(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16460 github.com/goccy/linuxwasm2go/p131.Fn16460
func Fn16460(*base.Module, int64, int64) int64
//go:linkname Fn16464 github.com/goccy/linuxwasm2go/p137.Fn16464
func Fn16464(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17976 github.com/goccy/linuxwasm2go/p138.Fn17976
func Fn17976(*base.Module, int64, int64, int64)
//go:linkname Fn17997 github.com/goccy/linuxwasm2go/p33.Fn17997
func Fn17997(*base.Module, int64, int32)
//go:linkname Fn17998 github.com/goccy/linuxwasm2go/p51.Fn17998
func Fn17998(*base.Module, int64, int32, int64)
//go:linkname Fn17999 github.com/goccy/linuxwasm2go/p11.Fn17999
func Fn17999(*base.Module, int64, int32)
//go:linkname Fn18000 github.com/goccy/linuxwasm2go/p89.Fn18000
func Fn18000(*base.Module, int64, int32)
//go:linkname Fn18002 github.com/goccy/linuxwasm2go/p18.Fn18002
func Fn18002(*base.Module, int64, int64)
//go:linkname Fn18007 github.com/goccy/linuxwasm2go/p62.Fn18007
func Fn18007(*base.Module, int64, int64)
//go:linkname Fn18008 github.com/goccy/linuxwasm2go/p71.Fn18008
func Fn18008(*base.Module, int64, int64, int64)
//go:linkname Fn18011 github.com/goccy/linuxwasm2go/p84.Fn18011
func Fn18011(*base.Module, int64, int64, int64)
//go:linkname Fn18051 github.com/goccy/linuxwasm2go/p51.Fn18051
func Fn18051(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18137 github.com/goccy/linuxwasm2go/p95.Fn18137
func Fn18137(*base.Module, int64, int32, int64)
//go:linkname Fn18148 github.com/goccy/linuxwasm2go/p37.Fn18148
func Fn18148(*base.Module, int64, int64, int64, int64)
