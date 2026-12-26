//go:build !(linux || darwin) || !arm64 && !amd64

package p82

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
//go:linkname Fn271 github.com/goccy/linuxwasm2go/p74.Fn271
func Fn271(*base.Module, int64, int64)
//go:linkname Fn299 github.com/goccy/linuxwasm2go/p137.Fn299
func Fn299(*base.Module) int64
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
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn577 github.com/goccy/linuxwasm2go/p120.Fn577
func Fn577(*base.Module, int64, int64, int32)
//go:linkname Fn580 github.com/goccy/linuxwasm2go/p124.Fn580
func Fn580(*base.Module, int32, int64, int64) int32
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p133.Fn584
func Fn584(*base.Module, int32, int64, int32)
//go:linkname Fn603 github.com/goccy/linuxwasm2go/p6.Fn603
func Fn603(*base.Module, int64, int64)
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
//go:linkname Fn734 github.com/goccy/linuxwasm2go/p100.Fn734
func Fn734(*base.Module, int64, int32, int64) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p138.Fn1050
func Fn1050(*base.Module, int64)
//go:linkname Fn1054 github.com/goccy/linuxwasm2go/p106.Fn1054
func Fn1054(*base.Module, int64)
//go:linkname Fn1057 github.com/goccy/linuxwasm2go/p133.Fn1057
func Fn1057(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1178 github.com/goccy/linuxwasm2go/p75.Fn1178
func Fn1178(*base.Module, int64)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p98.Fn1185
func Fn1185(*base.Module, int64, int32)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1392 github.com/goccy/linuxwasm2go/p133.Fn1392
func Fn1392(*base.Module, int64, int64, int32)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1407 github.com/goccy/linuxwasm2go/p132.Fn1407
func Fn1407(*base.Module, int64, int64)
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
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1521 github.com/goccy/linuxwasm2go/p100.Fn1521
func Fn1521(*base.Module, int64, int32, int64)
//go:linkname Fn1524 github.com/goccy/linuxwasm2go/p137.Fn1524
func Fn1524(*base.Module, int64, int32, int32) int32
//go:linkname Fn1525 github.com/goccy/linuxwasm2go/p127.Fn1525
func Fn1525(*base.Module, int64) int32
//go:linkname Fn1526 github.com/goccy/linuxwasm2go/p118.Fn1526
func Fn1526(*base.Module, int64, int32, int32)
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
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1654 github.com/goccy/linuxwasm2go/p138.Fn1654
func Fn1654(*base.Module, int64) int32
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1834 github.com/goccy/linuxwasm2go/p92.Fn1834
func Fn1834(*base.Module, int64, int64, int64, int32, int64) int64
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
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2442 github.com/goccy/linuxwasm2go/p61.Fn2442
func Fn2442(*base.Module, int64)
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2575 github.com/goccy/linuxwasm2go/p135.Fn2575
func Fn2575(*base.Module, int64) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p70.Fn2704
func Fn2704(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p131.Fn2709
func Fn2709(*base.Module, int64, int32)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2754 github.com/goccy/linuxwasm2go/p104.Fn2754
func Fn2754(*base.Module, int64, int64)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p89.Fn2818
func Fn2818(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3104 github.com/goccy/linuxwasm2go/p132.Fn3104
func Fn3104(*base.Module, int32) int32
//go:linkname Fn3164 github.com/goccy/linuxwasm2go/p96.Fn3164
func Fn3164(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn3198 github.com/goccy/linuxwasm2go/p96.Fn3198
func Fn3198(*base.Module, int64, int64)
//go:linkname Fn3207 github.com/goccy/linuxwasm2go/p130.Fn3207
func Fn3207(*base.Module, int64, int64)
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p84.Fn3287
func Fn3287(*base.Module, int64)
//go:linkname Fn3288 github.com/goccy/linuxwasm2go/p128.Fn3288
func Fn3288(*base.Module, int64, int64)
//go:linkname Fn3289 github.com/goccy/linuxwasm2go/p131.Fn3289
func Fn3289(*base.Module, int64)
//go:linkname Fn3291 github.com/goccy/linuxwasm2go/p98.Fn3291
func Fn3291(*base.Module, int64, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn3323 github.com/goccy/linuxwasm2go/p85.Fn3323
func Fn3323(*base.Module, int64, int64, int32)
//go:linkname Fn3324 github.com/goccy/linuxwasm2go/p120.Fn3324
func Fn3324(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3424 github.com/goccy/linuxwasm2go/p136.Fn3424
func Fn3424(*base.Module, int32, int32, int64) int64
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p132.Fn3428
func Fn3428(*base.Module, int64, int32)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p58.Fn3486
func Fn3486(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3491 github.com/goccy/linuxwasm2go/p87.Fn3491
func Fn3491(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn3492 github.com/goccy/linuxwasm2go/p52.Fn3492
func Fn3492(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p97.Fn3494
func Fn3494(*base.Module, int64, int64, int32) int64
//go:linkname Fn3496 github.com/goccy/linuxwasm2go/p98.Fn3496
func Fn3496(*base.Module, int64, int32, int32) int64
//go:linkname Fn3498 github.com/goccy/linuxwasm2go/p120.Fn3498
func Fn3498(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p97.Fn3499
func Fn3499(*base.Module, int64, int64, int32) int32
//go:linkname Fn3500 github.com/goccy/linuxwasm2go/p106.Fn3500
func Fn3500(*base.Module, int64, int64, int64)
//go:linkname Fn3501 github.com/goccy/linuxwasm2go/p63.Fn3501
func Fn3501(*base.Module, int64, int64, int32, int32, int32) int32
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
//go:linkname Fn3649 github.com/goccy/linuxwasm2go/p112.Fn3649
func Fn3649(*base.Module, int64, int64)
//go:linkname Fn3675 github.com/goccy/linuxwasm2go/p94.Fn3675
func Fn3675(*base.Module, int64)
//go:linkname Fn3709 github.com/goccy/linuxwasm2go/p119.Fn3709
func Fn3709(*base.Module, int64, int64)
//go:linkname Fn3723 github.com/goccy/linuxwasm2go/p110.Fn3723
func Fn3723(*base.Module, int64, int32, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3758 github.com/goccy/linuxwasm2go/p68.Fn3758
func Fn3758(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3770 github.com/goccy/linuxwasm2go/p123.Fn3770
func Fn3770(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4180 github.com/goccy/linuxwasm2go/p74.Fn4180
func Fn4180(*base.Module, int64, int32) int64
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p70.Fn4182
func Fn4182(*base.Module, int64, int64) int32
//go:linkname Fn4188 github.com/goccy/linuxwasm2go/p116.Fn4188
func Fn4188(*base.Module, int64) int32
//go:linkname Fn4189 github.com/goccy/linuxwasm2go/p123.Fn4189
func Fn4189(*base.Module, int64)
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4196 github.com/goccy/linuxwasm2go/p135.Fn4196
func Fn4196(*base.Module, int64, int32, int64) int32
//go:linkname Fn4211 github.com/goccy/linuxwasm2go/p125.Fn4211
func Fn4211(*base.Module, int64, int64) int64
//go:linkname Fn4254 github.com/goccy/linuxwasm2go/p67.Fn4254
func Fn4254(*base.Module, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4335 github.com/goccy/linuxwasm2go/p127.Fn4335
func Fn4335(*base.Module, int64, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4574 github.com/goccy/linuxwasm2go/p43.Fn4574
func Fn4574(*base.Module, int64, int64) int32
//go:linkname Fn4578 github.com/goccy/linuxwasm2go/p73.Fn4578
func Fn4578(*base.Module, int64, int64, int32)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4838 github.com/goccy/linuxwasm2go/p109.Fn4838
func Fn4838(*base.Module, int64, int64, int32) int64
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4896 github.com/goccy/linuxwasm2go/p107.Fn4896
func Fn4896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4998 github.com/goccy/linuxwasm2go/p44.Fn4998
func Fn4998(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5009 github.com/goccy/linuxwasm2go/p128.Fn5009
func Fn5009(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5272 github.com/goccy/linuxwasm2go/p45.Fn5272
func Fn5272(*base.Module, int64) int32
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn6300 github.com/goccy/linuxwasm2go/p96.Fn6300
func Fn6300(*base.Module, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6335 github.com/goccy/linuxwasm2go/p130.Fn6335
func Fn6335(*base.Module, int32, int64) int64
//go:linkname Fn6486 github.com/goccy/linuxwasm2go/p80.Fn6486
func Fn6486(*base.Module, int64, int64) int32
//go:linkname Fn6533 github.com/goccy/linuxwasm2go/p80.Fn6533
func Fn6533(*base.Module, int64, int64, int64) int32
//go:linkname Fn6829 github.com/goccy/linuxwasm2go/p127.Fn6829
func Fn6829(*base.Module, int64, int64)
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p102.Fn6830
func Fn6830(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6832 github.com/goccy/linuxwasm2go/p93.Fn6832
func Fn6832(*base.Module, int64, int32, int32) int32
//go:linkname Fn6834 github.com/goccy/linuxwasm2go/p83.Fn6834
func Fn6834(*base.Module, int64, int64) int32
//go:linkname Fn6837 github.com/goccy/linuxwasm2go/p81.Fn6837
func Fn6837(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p126.Fn6843
func Fn6843(*base.Module, int64, int32, int64, int64)
//go:linkname Fn6873 github.com/goccy/linuxwasm2go/p131.Fn6873
func Fn6873(*base.Module, int64, int32) int32
//go:linkname Fn7098 github.com/goccy/linuxwasm2go/p95.Fn7098
func Fn7098(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn7101 github.com/goccy/linuxwasm2go/p113.Fn7101
func Fn7101(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn7102 github.com/goccy/linuxwasm2go/p113.Fn7102
func Fn7102(*base.Module, int64, int32)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7971 github.com/goccy/linuxwasm2go/p135.Fn7971
func Fn7971(*base.Module, int64)
//go:linkname Fn8023 github.com/goccy/linuxwasm2go/p135.Fn8023
func Fn8023(*base.Module, int32, int64) int32
//go:linkname Fn8024 github.com/goccy/linuxwasm2go/p135.Fn8024
func Fn8024(*base.Module, int64)
//go:linkname Fn8032 github.com/goccy/linuxwasm2go/p134.Fn8032
func Fn8032(*base.Module, int64, int64, int64) int32
//go:linkname Fn8036 github.com/goccy/linuxwasm2go/p135.Fn8036
func Fn8036(*base.Module, int64, int64)
//go:linkname Fn8038 github.com/goccy/linuxwasm2go/p136.Fn8038
func Fn8038(*base.Module, int64, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p121.Fn8285
func Fn8285(*base.Module, int64, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8416 github.com/goccy/linuxwasm2go/p58.Fn8416
func Fn8416(*base.Module, int64, int64, int64) int64
//go:linkname Fn8419 github.com/goccy/linuxwasm2go/p77.Fn8419
func Fn8419(*base.Module, int64, int64, int32) int32
//go:linkname Fn8421 github.com/goccy/linuxwasm2go/p76.Fn8421
func Fn8421(*base.Module, int64, int64, int32) int32
//go:linkname Fn8422 github.com/goccy/linuxwasm2go/p90.Fn8422
func Fn8422(*base.Module, int64, int64, int64) int32
//go:linkname Fn8437 github.com/goccy/linuxwasm2go/p126.Fn8437
func Fn8437(*base.Module, int64)
//go:linkname Fn8442 github.com/goccy/linuxwasm2go/p107.Fn8442
func Fn8442(*base.Module, int64)
//go:linkname Fn8443 github.com/goccy/linuxwasm2go/p110.Fn8443
func Fn8443(*base.Module, int64)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8721 github.com/goccy/linuxwasm2go/p76.Fn8721
func Fn8721(*base.Module, int64, int64) int64
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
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
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8826 github.com/goccy/linuxwasm2go/p135.Fn8826
func Fn8826(*base.Module, int32) int32
//go:linkname Fn8843 github.com/goccy/linuxwasm2go/p90.Fn8843
func Fn8843(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn9125 github.com/goccy/linuxwasm2go/p137.Fn9125
func Fn9125(*base.Module, int64)
//go:linkname Fn9152 github.com/goccy/linuxwasm2go/p119.Fn9152
func Fn9152(*base.Module, int64, int64)
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p136.Fn9176
func Fn9176(*base.Module, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p135.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9374 github.com/goccy/linuxwasm2go/p103.Fn9374
func Fn9374(*base.Module) int32
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9421 github.com/goccy/linuxwasm2go/p93.Fn9421
func Fn9421(*base.Module, int64, int64) int64
//go:linkname Fn9429 github.com/goccy/linuxwasm2go/p86.Fn9429
func Fn9429(*base.Module, int64, int64) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p117.Fn9572
func Fn9572(*base.Module, int32, int64, int64) int32
//go:linkname Fn9574 github.com/goccy/linuxwasm2go/p119.Fn9574
func Fn9574(*base.Module, int64, int64, int64)
//go:linkname Fn9577 github.com/goccy/linuxwasm2go/p118.Fn9577
func Fn9577(*base.Module, int64, int64, int64) int32
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9606 github.com/goccy/linuxwasm2go/p137.Fn9606
func Fn9606(*base.Module, int64) int64
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10404 github.com/goccy/linuxwasm2go/p95.Fn10404
func Fn10404(*base.Module, int64) int64
//go:linkname Fn10432 github.com/goccy/linuxwasm2go/p126.Fn10432
func Fn10432(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10481 github.com/goccy/linuxwasm2go/p109.Fn10481
func Fn10481(*base.Module, int64)
//go:linkname Fn10725 github.com/goccy/linuxwasm2go/p134.Fn10725
func Fn10725(*base.Module, int64, int32) int64
//go:linkname Fn10835 github.com/goccy/linuxwasm2go/p127.Fn10835
func Fn10835(*base.Module, int64, int64) int32
//go:linkname Fn11888 github.com/goccy/linuxwasm2go/p73.Fn11888
func Fn11888(*base.Module, int64, int64, int64)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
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
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12087 github.com/goccy/linuxwasm2go/p135.Fn12087
func Fn12087(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12142 github.com/goccy/linuxwasm2go/p103.Fn12142
func Fn12142(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn12146 github.com/goccy/linuxwasm2go/p100.Fn12146
func Fn12146(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12165 github.com/goccy/linuxwasm2go/p64.Fn12165
func Fn12165(*base.Module, int64, int64, int64)
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12307 github.com/goccy/linuxwasm2go/p93.Fn12307
func Fn12307(*base.Module, int32, int64, int64, int32, int32)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn13436 github.com/goccy/linuxwasm2go/p120.Fn13436
func Fn13436(*base.Module, int64, int64)
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p92.Fn13525
func Fn13525(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14016 github.com/goccy/linuxwasm2go/p79.Fn14016
func Fn14016(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14459 github.com/goccy/linuxwasm2go/p87.Fn14459
func Fn14459(*base.Module, int64, int64) int32
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p81.Fn14461
func Fn14461(*base.Module, int64, int64)
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p89.Fn14497
func Fn14497(*base.Module, int64, int64, int64) int32
//go:linkname Fn14609 github.com/goccy/linuxwasm2go/p81.Fn14609
func Fn14609(*base.Module, int64)
//go:linkname Fn14610 github.com/goccy/linuxwasm2go/p55.Fn14610
func Fn14610(*base.Module, int64, int64)
//go:linkname Fn14867 github.com/goccy/linuxwasm2go/p106.Fn14867
func Fn14867(*base.Module, int64)
//go:linkname Fn15335 github.com/goccy/linuxwasm2go/p108.Fn15335
func Fn15335(*base.Module, int64, int32)
//go:linkname Fn15543 github.com/goccy/linuxwasm2go/p113.Fn15543
func Fn15543(*base.Module, int64, int32)
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn16154 github.com/goccy/linuxwasm2go/p97.Fn16154
func Fn16154(*base.Module, int64, int64) int32
//go:linkname Fn16178 github.com/goccy/linuxwasm2go/p92.Fn16178
func Fn16178(*base.Module, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16267 github.com/goccy/linuxwasm2go/p108.Fn16267
func Fn16267(*base.Module, int64, int64, int64) int64
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16313 github.com/goccy/linuxwasm2go/p70.Fn16313
func Fn16313(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16316 github.com/goccy/linuxwasm2go/p92.Fn16316
func Fn16316(*base.Module, int64, int64)
//go:linkname Fn16317 github.com/goccy/linuxwasm2go/p26.Fn16317
func Fn16317(*base.Module, int64)
//go:linkname Fn16318 github.com/goccy/linuxwasm2go/p109.Fn16318
func Fn16318(*base.Module, int64, int32)
//go:linkname Fn16324 github.com/goccy/linuxwasm2go/p68.Fn16324
func Fn16324(*base.Module, int64) int32
//go:linkname Fn16339 github.com/goccy/linuxwasm2go/p61.Fn16339
func Fn16339(*base.Module, int64, int64, int32) int64
//go:linkname Fn16342 github.com/goccy/linuxwasm2go/p111.Fn16342
func Fn16342(*base.Module, int64, int64, int64) int32
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16351 github.com/goccy/linuxwasm2go/p81.Fn16351
func Fn16351(*base.Module, int64, int32)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16371 github.com/goccy/linuxwasm2go/p81.Fn16371
func Fn16371(*base.Module, int64, int64, int64)
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16446 github.com/goccy/linuxwasm2go/p71.Fn16446
func Fn16446(*base.Module, int64, int64, int64) int64
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17880 github.com/goccy/linuxwasm2go/p28.Fn17880
func Fn17880(*base.Module, int64, int32, int32)
//go:linkname Fn17994 github.com/goccy/linuxwasm2go/p91.Fn17994
func Fn17994(*base.Module, int64) int32
