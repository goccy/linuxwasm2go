//go:build !(linux || darwin) || !arm64 && !amd64

package p60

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
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn536 github.com/goccy/linuxwasm2go/p135.Fn536
func Fn536(*base.Module, int64, int64, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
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
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p135.Fn855
func Fn855(*base.Module, int64, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1086 github.com/goccy/linuxwasm2go/p131.Fn1086
func Fn1086(*base.Module, int64, int64) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1403 github.com/goccy/linuxwasm2go/p135.Fn1403
func Fn1403(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1512 github.com/goccy/linuxwasm2go/p134.Fn1512
func Fn1512(*base.Module, int64) int32
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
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
//go:linkname Fn1546 github.com/goccy/linuxwasm2go/p137.Fn1546
func Fn1546(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p73.Fn1763
func Fn1763(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1909 github.com/goccy/linuxwasm2go/p80.Fn1909
func Fn1909(*base.Module, int64)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2197 github.com/goccy/linuxwasm2go/p94.Fn2197
func Fn2197(*base.Module, int64, int64, int64) int32
//go:linkname Fn2361 github.com/goccy/linuxwasm2go/p127.Fn2361
func Fn2361(*base.Module, int64, int64) int64
//go:linkname Fn2362 github.com/goccy/linuxwasm2go/p130.Fn2362
func Fn2362(*base.Module, int64) int64
//go:linkname Fn2363 github.com/goccy/linuxwasm2go/p131.Fn2363
func Fn2363(*base.Module, int64, int32, int64)
//go:linkname Fn2365 github.com/goccy/linuxwasm2go/p120.Fn2365
func Fn2365(*base.Module, int64) int64
//go:linkname Fn2366 github.com/goccy/linuxwasm2go/p125.Fn2366
func Fn2366(*base.Module, int64)
//go:linkname Fn2496 github.com/goccy/linuxwasm2go/p92.Fn2496
func Fn2496(*base.Module)
//go:linkname Fn2499 github.com/goccy/linuxwasm2go/p102.Fn2499
func Fn2499(*base.Module, int64)
//go:linkname Fn2525 github.com/goccy/linuxwasm2go/p90.Fn2525
func Fn2525(*base.Module, int64, int64)
//go:linkname Fn2526 github.com/goccy/linuxwasm2go/p36.Fn2526
func Fn2526(*base.Module, int64, int64)
//go:linkname Fn2528 github.com/goccy/linuxwasm2go/p36.Fn2528
func Fn2528(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p110.Fn2558
func Fn2558(*base.Module, int64, int32) int32
//go:linkname Fn2693 github.com/goccy/linuxwasm2go/p132.Fn2693
func Fn2693(*base.Module, int64) int32
//go:linkname Fn2700 github.com/goccy/linuxwasm2go/p112.Fn2700
func Fn2700(*base.Module, int64, int64, int64) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2724 github.com/goccy/linuxwasm2go/p126.Fn2724
func Fn2724(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p69.Fn3171
func Fn3171(*base.Module, int64, int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p122.Fn3485
func Fn3485(*base.Module, int64, int64)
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
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3760 github.com/goccy/linuxwasm2go/p105.Fn3760
func Fn3760(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3963 github.com/goccy/linuxwasm2go/p100.Fn3963
func Fn3963(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4393 github.com/goccy/linuxwasm2go/p115.Fn4393
func Fn4393(*base.Module) int64
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4439 github.com/goccy/linuxwasm2go/p116.Fn4439
func Fn4439(*base.Module, int64, int32) int32
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p89.Fn4442
func Fn4442(*base.Module, int64, int32) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4754 github.com/goccy/linuxwasm2go/p124.Fn4754
func Fn4754(*base.Module, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4770 github.com/goccy/linuxwasm2go/p119.Fn4770
func Fn4770(*base.Module, int64, int64, int32)
//go:linkname Fn4793 github.com/goccy/linuxwasm2go/p103.Fn4793
func Fn4793(*base.Module, int64, int64, int64) int64
//go:linkname Fn4923 github.com/goccy/linuxwasm2go/p135.Fn4923
func Fn4923(*base.Module, int64, int64, int32) int32
//go:linkname Fn4924 github.com/goccy/linuxwasm2go/p135.Fn4924
func Fn4924(*base.Module, int64, int64, int32) int32
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5024 github.com/goccy/linuxwasm2go/p59.Fn5024
func Fn5024(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5276 github.com/goccy/linuxwasm2go/p105.Fn5276
func Fn5276(*base.Module, int64)
//go:linkname Fn5278 github.com/goccy/linuxwasm2go/p109.Fn5278
func Fn5278(*base.Module, int64)
//go:linkname Fn5283 github.com/goccy/linuxwasm2go/p120.Fn5283
func Fn5283(*base.Module, int64)
//go:linkname Fn5285 github.com/goccy/linuxwasm2go/p103.Fn5285
func Fn5285(*base.Module, int64, int64, int64)
//go:linkname Fn5288 github.com/goccy/linuxwasm2go/p116.Fn5288
func Fn5288(*base.Module, int64, int64)
//go:linkname Fn5289 github.com/goccy/linuxwasm2go/p119.Fn5289
func Fn5289(*base.Module, int64, int64, int32) int64
//go:linkname Fn5407 github.com/goccy/linuxwasm2go/p129.Fn5407
func Fn5407(*base.Module, int64, int64) int32
//go:linkname Fn5409 github.com/goccy/linuxwasm2go/p95.Fn5409
func Fn5409(*base.Module, int64, int64) int32
//go:linkname Fn5431 github.com/goccy/linuxwasm2go/p101.Fn5431
func Fn5431(*base.Module, int64) int64
//go:linkname Fn5435 github.com/goccy/linuxwasm2go/p8.Fn5435
func Fn5435(*base.Module, int64, int64) int32
//go:linkname Fn5488 github.com/goccy/linuxwasm2go/p118.Fn5488
func Fn5488(*base.Module, int64, int64)
//go:linkname Fn5710 github.com/goccy/linuxwasm2go/p72.Fn5710
func Fn5710(*base.Module, int64, int64) int32
//go:linkname Fn5711 github.com/goccy/linuxwasm2go/p136.Fn5711
func Fn5711(*base.Module, int64)
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p91.Fn5712
func Fn5712(*base.Module, int64)
//go:linkname Fn5715 github.com/goccy/linuxwasm2go/p91.Fn5715
func Fn5715(*base.Module, int64)
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5989 github.com/goccy/linuxwasm2go/p119.Fn5989
func Fn5989(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5991 github.com/goccy/linuxwasm2go/p121.Fn5991
func Fn5991(*base.Module, int64, int32, int64) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p113.Fn5993
func Fn5993(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6102 github.com/goccy/linuxwasm2go/p79.Fn6102
func Fn6102(*base.Module, int64, int64, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6123 github.com/goccy/linuxwasm2go/p66.Fn6123
func Fn6123(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn6145 github.com/goccy/linuxwasm2go/p131.Fn6145
func Fn6145(*base.Module, int64, int32) int32
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p134.Fn6146
func Fn6146(*base.Module, int64, int64) int32
//go:linkname Fn6253 github.com/goccy/linuxwasm2go/p56.Fn6253
func Fn6253(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn6262 github.com/goccy/linuxwasm2go/p97.Fn6262
func Fn6262(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6438 github.com/goccy/linuxwasm2go/p105.Fn6438
func Fn6438(*base.Module, int64, int64, int64)
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p73.Fn6452
func Fn6452(*base.Module, int64, int64) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6491 github.com/goccy/linuxwasm2go/p137.Fn6491
func Fn6491(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p129.Fn6508
func Fn6508(*base.Module, int64) int32
//go:linkname Fn7015 github.com/goccy/linuxwasm2go/p65.Fn7015
func Fn7015(*base.Module, int64, int32)
//go:linkname Fn7021 github.com/goccy/linuxwasm2go/p96.Fn7021
func Fn7021(*base.Module, int64, int32) int64
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8439 github.com/goccy/linuxwasm2go/p54.Fn8439
func Fn8439(*base.Module, int64, int32, int32) int32
//go:linkname Fn8440 github.com/goccy/linuxwasm2go/p77.Fn8440
func Fn8440(*base.Module, int64, int32)
//go:linkname Fn8446 github.com/goccy/linuxwasm2go/p113.Fn8446
func Fn8446(*base.Module, int64) int32
//go:linkname Fn8447 github.com/goccy/linuxwasm2go/p95.Fn8447
func Fn8447(*base.Module, int64, int64)
//go:linkname Fn8449 github.com/goccy/linuxwasm2go/p121.Fn8449
func Fn8449(*base.Module, int64)
//go:linkname Fn8488 github.com/goccy/linuxwasm2go/p128.Fn8488
func Fn8488(*base.Module, int64)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8696 github.com/goccy/linuxwasm2go/p61.Fn8696
func Fn8696(*base.Module, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8708 github.com/goccy/linuxwasm2go/p54.Fn8708
func Fn8708(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn8712 github.com/goccy/linuxwasm2go/p99.Fn8712
func Fn8712(*base.Module, int32, int64, int64, int64, int64, int32) int64
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p122.Fn8722
func Fn8722(*base.Module, int64, int64, int64) int64
//go:linkname Fn8723 github.com/goccy/linuxwasm2go/p121.Fn8723
func Fn8723(*base.Module, int64, int64, int64) int64
//go:linkname Fn8724 github.com/goccy/linuxwasm2go/p120.Fn8724
func Fn8724(*base.Module, int64, int64) int64
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p121.Fn8918
func Fn8918(*base.Module, int64, int32) int32
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p136.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8929 github.com/goccy/linuxwasm2go/p109.Fn8929
func Fn8929(*base.Module, int64) int32
//go:linkname Fn8937 github.com/goccy/linuxwasm2go/p132.Fn8937
func Fn8937(*base.Module, int64, int32, int32)
//go:linkname Fn9025 github.com/goccy/linuxwasm2go/p82.Fn9025
func Fn9025(*base.Module, int64, int32) int32
//go:linkname Fn9026 github.com/goccy/linuxwasm2go/p95.Fn9026
func Fn9026(*base.Module, int64, int32)
//go:linkname Fn9060 github.com/goccy/linuxwasm2go/p132.Fn9060
func Fn9060(*base.Module, int64)
//go:linkname Fn9069 github.com/goccy/linuxwasm2go/p94.Fn9069
func Fn9069(*base.Module, int64, int32)
//go:linkname Fn9148 github.com/goccy/linuxwasm2go/p129.Fn9148
func Fn9148(*base.Module, int64)
//go:linkname Fn9175 github.com/goccy/linuxwasm2go/p93.Fn9175
func Fn9175(*base.Module, int64)
//go:linkname Fn9177 github.com/goccy/linuxwasm2go/p89.Fn9177
func Fn9177(*base.Module, int64, int64) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn11471 github.com/goccy/linuxwasm2go/p75.Fn11471
func Fn11471(*base.Module, int64, int32, int32)
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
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
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12103 github.com/goccy/linuxwasm2go/p127.Fn12103
func Fn12103(*base.Module, int64) int32
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12835 github.com/goccy/linuxwasm2go/p102.Fn12835
func Fn12835(*base.Module, int64, int64) int32
//go:linkname Fn12836 github.com/goccy/linuxwasm2go/p103.Fn12836
func Fn12836(*base.Module, int64, int64) int32
//go:linkname Fn12837 github.com/goccy/linuxwasm2go/p105.Fn12837
func Fn12837(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn12979 github.com/goccy/linuxwasm2go/p112.Fn12979
func Fn12979(*base.Module, int64, int64)
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13209 github.com/goccy/linuxwasm2go/p136.Fn13209
func Fn13209(*base.Module, int64, int64)
//go:linkname Fn13447 github.com/goccy/linuxwasm2go/p112.Fn13447
func Fn13447(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13947 github.com/goccy/linuxwasm2go/p132.Fn13947
func Fn13947(*base.Module, int64, int64) int64
//go:linkname Fn13951 github.com/goccy/linuxwasm2go/p105.Fn13951
func Fn13951(*base.Module, int64, int64, int64)
//go:linkname Fn14025 github.com/goccy/linuxwasm2go/p136.Fn14025
func Fn14025(*base.Module, int64, int64, int64) int32
//go:linkname Fn14082 github.com/goccy/linuxwasm2go/p137.Fn14082
func Fn14082(*base.Module, int64)
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14344 github.com/goccy/linuxwasm2go/p66.Fn14344
func Fn14344(*base.Module, int64, int64, int64) int64
//go:linkname Fn14483 github.com/goccy/linuxwasm2go/p87.Fn14483
func Fn14483(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p89.Fn14497
func Fn14497(*base.Module, int64, int64, int64) int32
//go:linkname Fn14537 github.com/goccy/linuxwasm2go/p134.Fn14537
func Fn14537(*base.Module) int32
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p138.Fn14573
func Fn14573(*base.Module, int64, int64) int32
//go:linkname Fn14600 github.com/goccy/linuxwasm2go/p107.Fn14600
func Fn14600(*base.Module, int64, int32) int64
//go:linkname Fn14638 github.com/goccy/linuxwasm2go/p35.Fn14638
func Fn14638(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14646 github.com/goccy/linuxwasm2go/p68.Fn14646
func Fn14646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14652 github.com/goccy/linuxwasm2go/p138.Fn14652
func Fn14652(*base.Module, int64)
//go:linkname Fn14700 github.com/goccy/linuxwasm2go/p92.Fn14700
func Fn14700(*base.Module, int64, int64) int32
//go:linkname Fn14710 github.com/goccy/linuxwasm2go/p51.Fn14710
func Fn14710(*base.Module, int64, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14711 github.com/goccy/linuxwasm2go/p91.Fn14711
func Fn14711(*base.Module, int64, int64)
//go:linkname Fn14776 github.com/goccy/linuxwasm2go/p95.Fn14776
func Fn14776(*base.Module, int64, int64, int64) int32
//go:linkname Fn14783 github.com/goccy/linuxwasm2go/p97.Fn14783
func Fn14783(*base.Module, int64, int32, int32)
//go:linkname Fn14788 github.com/goccy/linuxwasm2go/p64.Fn14788
func Fn14788(*base.Module, int64, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn14789 github.com/goccy/linuxwasm2go/p86.Fn14789
func Fn14789(*base.Module, int64, int64) int32
//go:linkname Fn14803 github.com/goccy/linuxwasm2go/p92.Fn14803
func Fn14803(*base.Module, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16322 github.com/goccy/linuxwasm2go/p99.Fn16322
func Fn16322(*base.Module, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16390 github.com/goccy/linuxwasm2go/p101.Fn16390
func Fn16390(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16418 github.com/goccy/linuxwasm2go/p112.Fn16418
func Fn16418(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
