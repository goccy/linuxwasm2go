//go:build !(linux || darwin) || !arm64 && !amd64

package p78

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
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn366 github.com/goccy/linuxwasm2go/p135.Fn366
func Fn366(*base.Module, int64, int64)
//go:linkname Fn374 github.com/goccy/linuxwasm2go/p96.Fn374
func Fn374(*base.Module, int64)
//go:linkname Fn392 github.com/goccy/linuxwasm2go/p136.Fn392
func Fn392(*base.Module, int64)
//go:linkname Fn421 github.com/goccy/linuxwasm2go/p138.Fn421
func Fn421(*base.Module) int32
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn428 github.com/goccy/linuxwasm2go/p133.Fn428
func Fn428(*base.Module, int32, int32)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p114.Fn555
func Fn555(*base.Module, int64)
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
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
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn925 github.com/goccy/linuxwasm2go/p127.Fn925
func Fn925(*base.Module, int64)
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p138.Fn1050
func Fn1050(*base.Module, int64)
//go:linkname Fn1051 github.com/goccy/linuxwasm2go/p138.Fn1051
func Fn1051(*base.Module, int64) int32
//go:linkname Fn1052 github.com/goccy/linuxwasm2go/p133.Fn1052
func Fn1052(*base.Module, int64, int64)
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
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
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
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p135.Fn1493
func Fn1493(*base.Module, int64)
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1496 github.com/goccy/linuxwasm2go/p133.Fn1496
func Fn1496(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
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
//go:linkname Fn1573 github.com/goccy/linuxwasm2go/p96.Fn1573
func Fn1573(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1622 github.com/goccy/linuxwasm2go/p134.Fn1622
func Fn1622(*base.Module) int32
//go:linkname Fn1631 github.com/goccy/linuxwasm2go/p121.Fn1631
func Fn1631(*base.Module, int64, int32) int32
//go:linkname Fn1632 github.com/goccy/linuxwasm2go/p137.Fn1632
func Fn1632(*base.Module) int64
//go:linkname Fn1667 github.com/goccy/linuxwasm2go/p115.Fn1667
func Fn1667(*base.Module, int64)
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p134.Fn1739
func Fn1739(*base.Module, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p136.Fn1988
func Fn1988(*base.Module) int64
//go:linkname Fn2042 github.com/goccy/linuxwasm2go/p11.Fn2042
func Fn2042(*base.Module, int64, int32, int64)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2273 github.com/goccy/linuxwasm2go/p135.Fn2273
func Fn2273(*base.Module, int32, int64)
//go:linkname Fn2276 github.com/goccy/linuxwasm2go/p117.Fn2276
func Fn2276(*base.Module, int32, int64) int32
//go:linkname Fn2496 github.com/goccy/linuxwasm2go/p92.Fn2496
func Fn2496(*base.Module)
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p129.Fn2595
func Fn2595(*base.Module, int32, int64) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2839 github.com/goccy/linuxwasm2go/p138.Fn2839
func Fn2839(*base.Module)
//go:linkname Fn2907 github.com/goccy/linuxwasm2go/p28.Fn2907
func Fn2907(*base.Module, int64, int32, int64) int32
//go:linkname Fn2970 github.com/goccy/linuxwasm2go/p135.Fn2970
func Fn2970(*base.Module, int64, int32) int64
//go:linkname Fn3011 github.com/goccy/linuxwasm2go/p128.Fn3011
func Fn3011(*base.Module, int64, int32, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p56.Fn3098
func Fn3098(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p69.Fn3171
func Fn3171(*base.Module, int64, int64)
//go:linkname Fn3180 github.com/goccy/linuxwasm2go/p54.Fn3180
func Fn3180(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn3198 github.com/goccy/linuxwasm2go/p96.Fn3198
func Fn3198(*base.Module, int64, int64)
//go:linkname Fn3206 github.com/goccy/linuxwasm2go/p40.Fn3206
func Fn3206(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3259 github.com/goccy/linuxwasm2go/p36.Fn3259
func Fn3259(*base.Module, int64, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3260 github.com/goccy/linuxwasm2go/p135.Fn3260
func Fn3260(*base.Module, int64, int64, int64) int64
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p138.Fn3271
func Fn3271(*base.Module, int64, int64)
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p123.Fn3275
func Fn3275(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p84.Fn3287
func Fn3287(*base.Module, int64)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p67.Fn3299
func Fn3299(*base.Module, int64) int32
//go:linkname Fn3390 github.com/goccy/linuxwasm2go/p121.Fn3390
func Fn3390(*base.Module, int64, int64)
//go:linkname Fn3391 github.com/goccy/linuxwasm2go/p133.Fn3391
func Fn3391(*base.Module, int64) int64
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p85.Fn3392
func Fn3392(*base.Module, int64, int32, int32)
//go:linkname Fn3393 github.com/goccy/linuxwasm2go/p90.Fn3393
func Fn3393(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p72.Fn3398
func Fn3398(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3406 github.com/goccy/linuxwasm2go/p81.Fn3406
func Fn3406(*base.Module, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p132.Fn3428
func Fn3428(*base.Module, int64, int32)
//go:linkname Fn3479 github.com/goccy/linuxwasm2go/p102.Fn3479
func Fn3479(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p87.Fn3505
func Fn3505(*base.Module, int64, int32, int32) int64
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
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3530 github.com/goccy/linuxwasm2go/p53.Fn3530
func Fn3530(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p127.Fn3752
func Fn3752(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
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
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4386 github.com/goccy/linuxwasm2go/p51.Fn4386
func Fn4386(*base.Module, int64, int64, int32)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4400 github.com/goccy/linuxwasm2go/p135.Fn4400
func Fn4400(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4430 github.com/goccy/linuxwasm2go/p130.Fn4430
func Fn4430(*base.Module, int64) int64
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p131.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5631 github.com/goccy/linuxwasm2go/p97.Fn5631
func Fn5631(*base.Module, int64, int64)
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
//go:linkname Fn5842 github.com/goccy/linuxwasm2go/p124.Fn5842
func Fn5842(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5866 github.com/goccy/linuxwasm2go/p116.Fn5866
func Fn5866(*base.Module, int64, int64, int64) int32
//go:linkname Fn5867 github.com/goccy/linuxwasm2go/p137.Fn5867
func Fn5867(*base.Module, int64, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p38.Fn6152
func Fn6152(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6339 github.com/goccy/linuxwasm2go/p85.Fn6339
func Fn6339(*base.Module, int64, int32, int64, int32, int64, int64, int64, int64)
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7660 github.com/goccy/linuxwasm2go/p115.Fn7660
func Fn7660(*base.Module, int64, int64)
//go:linkname Fn7664 github.com/goccy/linuxwasm2go/p136.Fn7664
func Fn7664(*base.Module, int64, int64)
//go:linkname Fn7665 github.com/goccy/linuxwasm2go/p123.Fn7665
func Fn7665(*base.Module, int64, int64, int32) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7993 github.com/goccy/linuxwasm2go/p133.Fn7993
func Fn7993(*base.Module, int64, int64, int64) int32
//go:linkname Fn8032 github.com/goccy/linuxwasm2go/p134.Fn8032
func Fn8032(*base.Module, int64, int64, int64) int32
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8195 github.com/goccy/linuxwasm2go/p102.Fn8195
func Fn8195(*base.Module, int64, int32) int32
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p101.Fn8213
func Fn8213(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn8519 github.com/goccy/linuxwasm2go/p88.Fn8519
func Fn8519(*base.Module, int64, int64, int32) int32
//go:linkname Fn8521 github.com/goccy/linuxwasm2go/p37.Fn8521
func Fn8521(*base.Module, int64, int32, int32, int64, int64) int32
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8814 github.com/goccy/linuxwasm2go/p126.Fn8814
func Fn8814(*base.Module, int64, int64, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8910 github.com/goccy/linuxwasm2go/p128.Fn8910
func Fn8910(*base.Module, int64, int64, int64) int64
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn9592 github.com/goccy/linuxwasm2go/p119.Fn9592
func Fn9592(*base.Module, int64, int32, int64)
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9708 github.com/goccy/linuxwasm2go/p136.Fn9708
func Fn9708(*base.Module, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p137.Fn10063
func Fn10063(*base.Module, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10749 github.com/goccy/linuxwasm2go/p113.Fn10749
func Fn10749(*base.Module, int64, int32)
//go:linkname Fn10750 github.com/goccy/linuxwasm2go/p118.Fn10750
func Fn10750(*base.Module, int64)
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p101.Fn10824
func Fn10824(*base.Module, int64, int32)
//go:linkname Fn10926 github.com/goccy/linuxwasm2go/p137.Fn10926
func Fn10926(*base.Module, int64)
//go:linkname Fn11695 github.com/goccy/linuxwasm2go/p125.Fn11695
func Fn11695(*base.Module, int64, int64, int32) int32
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p131.Fn11884
func Fn11884(*base.Module, int64)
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
//go:linkname Fn12048 github.com/goccy/linuxwasm2go/p115.Fn12048
func Fn12048(*base.Module, int64, int32) int64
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
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12073 github.com/goccy/linuxwasm2go/p72.Fn12073
func Fn12073(*base.Module, int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12157 github.com/goccy/linuxwasm2go/p72.Fn12157
func Fn12157(*base.Module, int64, int64, int64) int32
//go:linkname Fn12172 github.com/goccy/linuxwasm2go/p129.Fn12172
func Fn12172(*base.Module, int64, int32, int32, int32, int64, int32)
//go:linkname Fn12249 github.com/goccy/linuxwasm2go/p99.Fn12249
func Fn12249(*base.Module, int64)
//go:linkname Fn12272 github.com/goccy/linuxwasm2go/p136.Fn12272
func Fn12272(*base.Module, int64, int64, int64)
//go:linkname Fn12280 github.com/goccy/linuxwasm2go/p137.Fn12280
func Fn12280(*base.Module, int64, int32)
//go:linkname Fn12333 github.com/goccy/linuxwasm2go/p118.Fn12333
func Fn12333(*base.Module, int64, int32, int32) int32
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p116.Fn12335
func Fn12335(*base.Module, int64, int32, int32) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12381 github.com/goccy/linuxwasm2go/p109.Fn12381
func Fn12381(*base.Module, int64, int64) int32
//go:linkname Fn12402 github.com/goccy/linuxwasm2go/p125.Fn12402
func Fn12402(*base.Module, int64)
//go:linkname Fn13006 github.com/goccy/linuxwasm2go/p122.Fn13006
func Fn13006(*base.Module, int64)
//go:linkname Fn13075 github.com/goccy/linuxwasm2go/p71.Fn13075
func Fn13075(*base.Module, int64)
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13106 github.com/goccy/linuxwasm2go/p116.Fn13106
func Fn13106(*base.Module, int64, int32, int64) int64
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13112 github.com/goccy/linuxwasm2go/p80.Fn13112
func Fn13112(*base.Module, int64, int32, int64) int64
//go:linkname Fn13115 github.com/goccy/linuxwasm2go/p77.Fn13115
func Fn13115(*base.Module, int64, int32) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13153 github.com/goccy/linuxwasm2go/p81.Fn13153
func Fn13153(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn13257 github.com/goccy/linuxwasm2go/p53.Fn13257
func Fn13257(*base.Module, int64) int32
//go:linkname Fn13338 github.com/goccy/linuxwasm2go/p86.Fn13338
func Fn13338(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13422 github.com/goccy/linuxwasm2go/p128.Fn13422
func Fn13422(*base.Module, int64, int64, int32) int32
//go:linkname Fn13542 github.com/goccy/linuxwasm2go/p103.Fn13542
func Fn13542(*base.Module, int64, int32, int64) int32
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p137.Fn13965
func Fn13965(*base.Module, int64)
//go:linkname Fn14025 github.com/goccy/linuxwasm2go/p136.Fn14025
func Fn14025(*base.Module, int64, int64, int64) int32
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p136.Fn14309
func Fn14309(*base.Module, int64, int32)
//go:linkname Fn14470 github.com/goccy/linuxwasm2go/p126.Fn14470
func Fn14470(*base.Module, int64)
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p69.Fn14571
func Fn14571(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn14650 github.com/goccy/linuxwasm2go/p74.Fn14650
func Fn14650(*base.Module, int64, int64, int32) int32
//go:linkname Fn14652 github.com/goccy/linuxwasm2go/p138.Fn14652
func Fn14652(*base.Module, int64)
//go:linkname Fn15243 github.com/goccy/linuxwasm2go/p137.Fn15243
func Fn15243(*base.Module, int64) int32
//go:linkname Fn15252 github.com/goccy/linuxwasm2go/p120.Fn15252
func Fn15252(*base.Module, int64)
//go:linkname Fn15274 github.com/goccy/linuxwasm2go/p131.Fn15274
func Fn15274(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15661 github.com/goccy/linuxwasm2go/p134.Fn15661
func Fn15661(*base.Module, int64)
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15863 github.com/goccy/linuxwasm2go/p128.Fn15863
func Fn15863(*base.Module, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15938 github.com/goccy/linuxwasm2go/p119.Fn15938
func Fn15938(*base.Module, int64, int32, int32) int32
//go:linkname Fn15939 github.com/goccy/linuxwasm2go/p135.Fn15939
func Fn15939(*base.Module, int64, int32) int32
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15951 github.com/goccy/linuxwasm2go/p53.Fn15951
func Fn15951(*base.Module, int64) int32
//go:linkname Fn15953 github.com/goccy/linuxwasm2go/p137.Fn15953
func Fn15953(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15960 github.com/goccy/linuxwasm2go/p118.Fn15960
func Fn15960(*base.Module, int64, int64) int32
//go:linkname Fn15971 github.com/goccy/linuxwasm2go/p117.Fn15971
func Fn15971(*base.Module, int64, int32) int32
//go:linkname Fn15978 github.com/goccy/linuxwasm2go/p126.Fn15978
func Fn15978(*base.Module, int64, int32, int64) int32
//go:linkname Fn15984 github.com/goccy/linuxwasm2go/p132.Fn15984
func Fn15984(*base.Module, int64) int32
//go:linkname Fn15985 github.com/goccy/linuxwasm2go/p109.Fn15985
func Fn15985(*base.Module, int64, int32, int32) int32
//go:linkname Fn15990 github.com/goccy/linuxwasm2go/p83.Fn15990
func Fn15990(*base.Module, int64, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn15994 github.com/goccy/linuxwasm2go/p133.Fn15994
func Fn15994(*base.Module, int64)
//go:linkname Fn16058 github.com/goccy/linuxwasm2go/p104.Fn16058
func Fn16058(*base.Module, int64, int64, int64, int32, int64, int64) int64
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
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16260 github.com/goccy/linuxwasm2go/p132.Fn16260
func Fn16260(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16264 github.com/goccy/linuxwasm2go/p124.Fn16264
func Fn16264(*base.Module, int64, int64, int64) int32
//go:linkname Fn16282 github.com/goccy/linuxwasm2go/p136.Fn16282
func Fn16282(*base.Module, int64, int64, int64)
//go:linkname Fn16288 github.com/goccy/linuxwasm2go/p123.Fn16288
func Fn16288(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16299 github.com/goccy/linuxwasm2go/p127.Fn16299
func Fn16299(*base.Module, int64, int64) int64
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16322 github.com/goccy/linuxwasm2go/p99.Fn16322
func Fn16322(*base.Module, int64) int32
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16351 github.com/goccy/linuxwasm2go/p81.Fn16351
func Fn16351(*base.Module, int64, int32)
//go:linkname Fn16353 github.com/goccy/linuxwasm2go/p82.Fn16353
func Fn16353(*base.Module, int64, int64, int64) int64
//go:linkname Fn16365 github.com/goccy/linuxwasm2go/p138.Fn16365
func Fn16365(*base.Module, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16377 github.com/goccy/linuxwasm2go/p134.Fn16377
func Fn16377(*base.Module, int64) int64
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
//go:linkname Fn16402 github.com/goccy/linuxwasm2go/p136.Fn16402
func Fn16402(*base.Module, int64, int64, int32) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
