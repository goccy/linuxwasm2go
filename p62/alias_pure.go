//go:build !(linux || darwin) || !arm64 && !amd64

package p62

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
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p136.Fn265
func Fn265(*base.Module, int64)
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn363 github.com/goccy/linuxwasm2go/p109.Fn363
func Fn363(*base.Module, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p135.Fn368
func Fn368(*base.Module, int64, int64, int32)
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
//go:linkname Fn531 github.com/goccy/linuxwasm2go/p137.Fn531
func Fn531(*base.Module, int64, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn577 github.com/goccy/linuxwasm2go/p120.Fn577
func Fn577(*base.Module, int64, int64, int32)
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p94.Fn597
func Fn597(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p100.Fn1080
func Fn1080(*base.Module, int64, int32) int64
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p97.Fn1081
func Fn1081(*base.Module, int64)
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p132.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1375 github.com/goccy/linuxwasm2go/p114.Fn1375
func Fn1375(*base.Module, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p133.Fn1402
func Fn1402(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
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
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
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
//go:linkname Fn1590 github.com/goccy/linuxwasm2go/p46.Fn1590
func Fn1590(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p78.Fn1675
func Fn1675(*base.Module, int32, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1843 github.com/goccy/linuxwasm2go/p137.Fn1843
func Fn1843(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1902 github.com/goccy/linuxwasm2go/p105.Fn1902
func Fn1902(*base.Module, int64, int32)
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p136.Fn1988
func Fn1988(*base.Module) int64
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p70.Fn2704
func Fn2704(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2732 github.com/goccy/linuxwasm2go/p87.Fn2732
func Fn2732(*base.Module, int64, int64, int64) int64
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2833 github.com/goccy/linuxwasm2go/p111.Fn2833
func Fn2833(*base.Module, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2860 github.com/goccy/linuxwasm2go/p134.Fn2860
func Fn2860(*base.Module, int64, int64)
//go:linkname Fn2861 github.com/goccy/linuxwasm2go/p105.Fn2861
func Fn2861(*base.Module, int64, int64, int64)
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p64.Fn2905
func Fn2905(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3104 github.com/goccy/linuxwasm2go/p132.Fn3104
func Fn3104(*base.Module, int32) int32
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p66.Fn3189
func Fn3189(*base.Module, int64) int64
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p100.Fn3203
func Fn3203(*base.Module, int64, int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p100.Fn3204
func Fn3204(*base.Module, int64, int64) int32
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3259 github.com/goccy/linuxwasm2go/p36.Fn3259
func Fn3259(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3333 github.com/goccy/linuxwasm2go/p99.Fn3333
func Fn3333(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p124.Fn3334
func Fn3334(*base.Module, int64, int64, int32, int64)
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p128.Fn3368
func Fn3368(*base.Module, int64, int64, int32) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3427 github.com/goccy/linuxwasm2go/p134.Fn3427
func Fn3427(*base.Module, int64, int32)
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
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p116.Fn3514
func Fn3514(*base.Module, int64) int64
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3520 github.com/goccy/linuxwasm2go/p84.Fn3520
func Fn3520(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3690 github.com/goccy/linuxwasm2go/p114.Fn3690
func Fn3690(*base.Module, int64)
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p41.Fn3705
func Fn3705(*base.Module, int64, int64, int64, int64, int32, int32, int64, int64, int32) int32
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3758 github.com/goccy/linuxwasm2go/p68.Fn3758
func Fn3758(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3949 github.com/goccy/linuxwasm2go/p91.Fn3949
func Fn3949(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3994 github.com/goccy/linuxwasm2go/p113.Fn3994
func Fn3994(*base.Module, int64, int64, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p137.Fn4191
func Fn4191(*base.Module, int64)
//go:linkname Fn4200 github.com/goccy/linuxwasm2go/p108.Fn4200
func Fn4200(*base.Module, int64, int64, int64) int32
//go:linkname Fn4202 github.com/goccy/linuxwasm2go/p136.Fn4202
func Fn4202(*base.Module, int64, int64, int64) int64
//go:linkname Fn4205 github.com/goccy/linuxwasm2go/p132.Fn4205
func Fn4205(*base.Module, int64, int64) int64
//go:linkname Fn4211 github.com/goccy/linuxwasm2go/p125.Fn4211
func Fn4211(*base.Module, int64, int64) int64
//go:linkname Fn4238 github.com/goccy/linuxwasm2go/p100.Fn4238
func Fn4238(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4242 github.com/goccy/linuxwasm2go/p90.Fn4242
func Fn4242(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4254 github.com/goccy/linuxwasm2go/p67.Fn4254
func Fn4254(*base.Module, int64) int32
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p136.Fn4366
func Fn4366(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p134.Fn4415
func Fn4415(*base.Module) int32
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4528 github.com/goccy/linuxwasm2go/p123.Fn4528
func Fn4528(*base.Module, int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p127.Fn4531
func Fn4531(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p61.Fn4653
func Fn4653(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4655 github.com/goccy/linuxwasm2go/p116.Fn4655
func Fn4655(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5004 github.com/goccy/linuxwasm2go/p83.Fn5004
func Fn5004(*base.Module, int64, int64, int32) int64
//go:linkname Fn5028 github.com/goccy/linuxwasm2go/p84.Fn5028
func Fn5028(*base.Module, int64, int64) int32
//go:linkname Fn5988 github.com/goccy/linuxwasm2go/p123.Fn5988
func Fn5988(*base.Module, int64) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6148 github.com/goccy/linuxwasm2go/p54.Fn6148
func Fn6148(*base.Module, int64, int64) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6337 github.com/goccy/linuxwasm2go/p130.Fn6337
func Fn6337(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6437 github.com/goccy/linuxwasm2go/p114.Fn6437
func Fn6437(*base.Module, int64, int32, int64)
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn7270 github.com/goccy/linuxwasm2go/p137.Fn7270
func Fn7270(*base.Module, int64) int64
//go:linkname Fn7280 github.com/goccy/linuxwasm2go/p137.Fn7280
func Fn7280(*base.Module, int64) int64
//go:linkname Fn7299 github.com/goccy/linuxwasm2go/p137.Fn7299
func Fn7299(*base.Module, int64) int32
//go:linkname Fn7301 github.com/goccy/linuxwasm2go/p138.Fn7301
func Fn7301(*base.Module, int64)
//go:linkname Fn7309 github.com/goccy/linuxwasm2go/p108.Fn7309
func Fn7309(*base.Module, int64)
//go:linkname Fn7312 github.com/goccy/linuxwasm2go/p126.Fn7312
func Fn7312(*base.Module, int64, int64) int32
//go:linkname Fn7317 github.com/goccy/linuxwasm2go/p130.Fn7317
func Fn7317(*base.Module, int64, int64, int32, int64, int64, int32) int32
//go:linkname Fn7324 github.com/goccy/linuxwasm2go/p91.Fn7324
func Fn7324(*base.Module, int64)
//go:linkname Fn7340 github.com/goccy/linuxwasm2go/p138.Fn7340
func Fn7340(*base.Module, int64) int32
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p91.Fn7382
func Fn7382(*base.Module, int64, int32) int32
//go:linkname Fn7391 github.com/goccy/linuxwasm2go/p90.Fn7391
func Fn7391(*base.Module, int64, int64) int64
//go:linkname Fn7409 github.com/goccy/linuxwasm2go/p89.Fn7409
func Fn7409(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p37.Fn7423
func Fn7423(*base.Module, int64, int32) int32
//go:linkname Fn7426 github.com/goccy/linuxwasm2go/p138.Fn7426
func Fn7426(*base.Module, int64) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p111.Fn8254
func Fn8254(*base.Module, int64, int64, int32, int32) int32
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
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8790 github.com/goccy/linuxwasm2go/p13.Fn8790
func Fn8790(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8891 github.com/goccy/linuxwasm2go/p93.Fn8891
func Fn8891(*base.Module, int64, int64) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10041 github.com/goccy/linuxwasm2go/p138.Fn10041
func Fn10041(*base.Module, int64, int64)
//go:linkname Fn10050 github.com/goccy/linuxwasm2go/p136.Fn10050
func Fn10050(*base.Module, int64, int64, int64)
//go:linkname Fn10054 github.com/goccy/linuxwasm2go/p129.Fn10054
func Fn10054(*base.Module, int64, int64) int32
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10732 github.com/goccy/linuxwasm2go/p82.Fn10732
func Fn10732(*base.Module, int64, int64, int32) int64
//go:linkname Fn10778 github.com/goccy/linuxwasm2go/p108.Fn10778
func Fn10778(*base.Module, int64)
//go:linkname Fn10798 github.com/goccy/linuxwasm2go/p93.Fn10798
func Fn10798(*base.Module, int64) int32
//go:linkname Fn11469 github.com/goccy/linuxwasm2go/p64.Fn11469
func Fn11469(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p85.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11476 github.com/goccy/linuxwasm2go/p83.Fn11476
func Fn11476(*base.Module, int64, int64, int64) int32
//go:linkname Fn11478 github.com/goccy/linuxwasm2go/p71.Fn11478
func Fn11478(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn11481 github.com/goccy/linuxwasm2go/p75.Fn11481
func Fn11481(*base.Module, int64, int32) int32
//go:linkname Fn11695 github.com/goccy/linuxwasm2go/p125.Fn11695
func Fn11695(*base.Module, int64, int64, int32) int32
//go:linkname Fn11770 github.com/goccy/linuxwasm2go/p93.Fn11770
func Fn11770(*base.Module, int64, int64) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p73.Fn11772
func Fn11772(*base.Module, int64, int32) int32
//go:linkname Fn11792 github.com/goccy/linuxwasm2go/p115.Fn11792
func Fn11792(*base.Module, int64, int64) int32
//go:linkname Fn11811 github.com/goccy/linuxwasm2go/p132.Fn11811
func Fn11811(*base.Module, int64, int32)
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p117.Fn11976
func Fn11976(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn11994 github.com/goccy/linuxwasm2go/p102.Fn11994
func Fn11994(*base.Module, int64, int64)
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p135.Fn12018
func Fn12018(*base.Module, int64, int64, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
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
//go:linkname Fn12070 github.com/goccy/linuxwasm2go/p131.Fn12070
func Fn12070(*base.Module, int64, int32)
//go:linkname Fn12071 github.com/goccy/linuxwasm2go/p102.Fn12071
func Fn12071(*base.Module, int64)
//go:linkname Fn12073 github.com/goccy/linuxwasm2go/p72.Fn12073
func Fn12073(*base.Module, int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p88.Fn12300
func Fn12300(*base.Module, int64)
//go:linkname Fn12416 github.com/goccy/linuxwasm2go/p112.Fn12416
func Fn12416(*base.Module, int64, int32) int64
//go:linkname Fn12438 github.com/goccy/linuxwasm2go/p137.Fn12438
func Fn12438(*base.Module, int64, int64, int32) int64
//go:linkname Fn12439 github.com/goccy/linuxwasm2go/p54.Fn12439
func Fn12439(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn12486 github.com/goccy/linuxwasm2go/p89.Fn12486
func Fn12486(*base.Module, int64, int64) int32
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12742 github.com/goccy/linuxwasm2go/p120.Fn12742
func Fn12742(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn12797 github.com/goccy/linuxwasm2go/p113.Fn12797
func Fn12797(*base.Module, int64, int32, int32)
//go:linkname Fn12816 github.com/goccy/linuxwasm2go/p61.Fn12816
func Fn12816(*base.Module, int64, int64) int32
//go:linkname Fn13038 github.com/goccy/linuxwasm2go/p104.Fn13038
func Fn13038(*base.Module, int64, int64) int32
//go:linkname Fn13953 github.com/goccy/linuxwasm2go/p120.Fn13953
func Fn13953(*base.Module, int64)
//go:linkname Fn13962 github.com/goccy/linuxwasm2go/p82.Fn13962
func Fn13962(*base.Module, int64, int32, int64, int64, int64, int32)
//go:linkname Fn14072 github.com/goccy/linuxwasm2go/p90.Fn14072
func Fn14072(*base.Module, int64, int64, int64) int32
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p101.Fn14101
func Fn14101(*base.Module, int64, int64, int32) int32
//go:linkname Fn14104 github.com/goccy/linuxwasm2go/p100.Fn14104
func Fn14104(*base.Module, int64)
//go:linkname Fn14107 github.com/goccy/linuxwasm2go/p72.Fn14107
func Fn14107(*base.Module, int64)
//go:linkname Fn14122 github.com/goccy/linuxwasm2go/p100.Fn14122
func Fn14122(*base.Module, int64, int32)
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p85.Fn14140
func Fn14140(*base.Module, int64)
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p119.Fn14151
func Fn14151(*base.Module, int64)
//go:linkname Fn14159 github.com/goccy/linuxwasm2go/p117.Fn14159
func Fn14159(*base.Module, int64, int64)
//go:linkname Fn14164 github.com/goccy/linuxwasm2go/p102.Fn14164
func Fn14164(*base.Module, int64, int32)
//go:linkname Fn14167 github.com/goccy/linuxwasm2go/p99.Fn14167
func Fn14167(*base.Module, int64)
//go:linkname Fn14225 github.com/goccy/linuxwasm2go/p72.Fn14225
func Fn14225(*base.Module, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14227 github.com/goccy/linuxwasm2go/p31.Fn14227
func Fn14227(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn14232 github.com/goccy/linuxwasm2go/p65.Fn14232
func Fn14232(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn14243 github.com/goccy/linuxwasm2go/p49.Fn14243
func Fn14243(*base.Module, int64, int64, int32) int32
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p40.Fn14246
func Fn14246(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14247 github.com/goccy/linuxwasm2go/p110.Fn14247
func Fn14247(*base.Module, int64, int64)
//go:linkname Fn14251 github.com/goccy/linuxwasm2go/p93.Fn14251
func Fn14251(*base.Module, int64)
//go:linkname Fn14252 github.com/goccy/linuxwasm2go/p103.Fn14252
func Fn14252(*base.Module, int64)
//go:linkname Fn14255 github.com/goccy/linuxwasm2go/p120.Fn14255
func Fn14255(*base.Module, int64, int32, int32) int32
//go:linkname Fn14257 github.com/goccy/linuxwasm2go/p114.Fn14257
func Fn14257(*base.Module, int64, int64) int32
//go:linkname Fn14260 github.com/goccy/linuxwasm2go/p48.Fn14260
func Fn14260(*base.Module, int64)
//go:linkname Fn14307 github.com/goccy/linuxwasm2go/p65.Fn14307
func Fn14307(*base.Module, int64, int32, int32)
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p136.Fn14601
func Fn14601(*base.Module, int64, int32) int64
//go:linkname Fn14635 github.com/goccy/linuxwasm2go/p72.Fn14635
func Fn14635(*base.Module, int64, int64, int64)
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14748 github.com/goccy/linuxwasm2go/p99.Fn14748
func Fn14748(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15255 github.com/goccy/linuxwasm2go/p128.Fn15255
func Fn15255(*base.Module, int64, int64, int64)
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15306 github.com/goccy/linuxwasm2go/p97.Fn15306
func Fn15306(*base.Module, int64, int64, int32, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn15307 github.com/goccy/linuxwasm2go/p102.Fn15307
func Fn15307(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn15322 github.com/goccy/linuxwasm2go/p102.Fn15322
func Fn15322(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15776 github.com/goccy/linuxwasm2go/p100.Fn15776
func Fn15776(*base.Module, int64, int64)
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p119.Fn15782
func Fn15782(*base.Module, int64, int32) int32
//go:linkname Fn15783 github.com/goccy/linuxwasm2go/p126.Fn15783
func Fn15783(*base.Module, int64)
//go:linkname Fn15796 github.com/goccy/linuxwasm2go/p90.Fn15796
func Fn15796(*base.Module, int64) int64
//go:linkname Fn15802 github.com/goccy/linuxwasm2go/p69.Fn15802
func Fn15802(*base.Module, int64)
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p125.Fn15803
func Fn15803(*base.Module, int64)
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p130.Fn15861
func Fn15861(*base.Module, int64, int64, int64) int32
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p86.Fn15871
func Fn15871(*base.Module, int64, int32) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p135.Fn15898
func Fn15898(*base.Module, int64, int64)
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16353 github.com/goccy/linuxwasm2go/p82.Fn16353
func Fn16353(*base.Module, int64, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16389 github.com/goccy/linuxwasm2go/p109.Fn16389
func Fn16389(*base.Module, int32) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16408 github.com/goccy/linuxwasm2go/p136.Fn16408
func Fn16408(*base.Module, int64, int32, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17998 github.com/goccy/linuxwasm2go/p51.Fn17998
func Fn17998(*base.Module, int64, int32, int64)
