//go:build !(linux || darwin) || !arm64 && !amd64

package p95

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
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn394 github.com/goccy/linuxwasm2go/p136.Fn394
func Fn394(*base.Module, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn543 github.com/goccy/linuxwasm2go/p112.Fn543
func Fn543(*base.Module, int64, int32) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn733 github.com/goccy/linuxwasm2go/p130.Fn733
func Fn733(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p74.Fn790
func Fn790(*base.Module, int64, int64) int64
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn936 github.com/goccy/linuxwasm2go/p124.Fn936
func Fn936(*base.Module, int64, int64)
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p134.Fn1383
func Fn1383(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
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
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1530 github.com/goccy/linuxwasm2go/p134.Fn1530
func Fn1530(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1534 github.com/goccy/linuxwasm2go/p133.Fn1534
func Fn1534(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1753 github.com/goccy/linuxwasm2go/p126.Fn1753
func Fn1753(*base.Module)
//go:linkname Fn1754 github.com/goccy/linuxwasm2go/p118.Fn1754
func Fn1754(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1966 github.com/goccy/linuxwasm2go/p137.Fn1966
func Fn1966(*base.Module, int64, int32) int64
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2276 github.com/goccy/linuxwasm2go/p117.Fn2276
func Fn2276(*base.Module, int32, int64) int32
//go:linkname Fn2529 github.com/goccy/linuxwasm2go/p125.Fn2529
func Fn2529(*base.Module, int64, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2795 github.com/goccy/linuxwasm2go/p110.Fn2795
func Fn2795(*base.Module, int64, int64)
//go:linkname Fn2800 github.com/goccy/linuxwasm2go/p131.Fn2800
func Fn2800(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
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
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3727 github.com/goccy/linuxwasm2go/p118.Fn3727
func Fn3727(*base.Module, int64) int64
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3785 github.com/goccy/linuxwasm2go/p121.Fn3785
func Fn3785(*base.Module, int64)
//go:linkname Fn3886 github.com/goccy/linuxwasm2go/p112.Fn3886
func Fn3886(*base.Module, int64, int64) int32
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p68.Fn3917
func Fn3917(*base.Module, int64, int64) int32
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3924 github.com/goccy/linuxwasm2go/p101.Fn3924
func Fn3924(*base.Module, int64, int64) int32
//go:linkname Fn3962 github.com/goccy/linuxwasm2go/p111.Fn3962
func Fn3962(*base.Module, int64, int64, int64) int64
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3991 github.com/goccy/linuxwasm2go/p102.Fn3991
func Fn3991(*base.Module, int32, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3994 github.com/goccy/linuxwasm2go/p113.Fn3994
func Fn3994(*base.Module, int64, int64, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4166 github.com/goccy/linuxwasm2go/p130.Fn4166
func Fn4166(*base.Module, int64) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p135.Fn4175
func Fn4175(*base.Module, int64) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p137.Fn4191
func Fn4191(*base.Module, int64)
//go:linkname Fn4193 github.com/goccy/linuxwasm2go/p110.Fn4193
func Fn4193(*base.Module, int32, int64, int32, int64, int64, int64) int32
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p117.Fn4216
func Fn4216(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn4220 github.com/goccy/linuxwasm2go/p92.Fn4220
func Fn4220(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4223 github.com/goccy/linuxwasm2go/p118.Fn4223
func Fn4223(*base.Module, int32, int64, int64) int64
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p104.Fn4229
func Fn4229(*base.Module, int64, int64, int64, int32, int32, int64) int32
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p130.Fn4281
func Fn4281(*base.Module, int64, int32, int32)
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
//go:linkname Fn4379 github.com/goccy/linuxwasm2go/p138.Fn4379
func Fn4379(*base.Module, int64, int64) int64
//go:linkname Fn4388 github.com/goccy/linuxwasm2go/p122.Fn4388
func Fn4388(*base.Module, int64, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4408 github.com/goccy/linuxwasm2go/p126.Fn4408
func Fn4408(*base.Module, int64, int32)
//go:linkname Fn4409 github.com/goccy/linuxwasm2go/p125.Fn4409
func Fn4409(*base.Module, int64, int64)
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p134.Fn4415
func Fn4415(*base.Module) int32
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4447 github.com/goccy/linuxwasm2go/p133.Fn4447
func Fn4447(*base.Module, int64, int32, int32)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4528 github.com/goccy/linuxwasm2go/p123.Fn4528
func Fn4528(*base.Module, int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p127.Fn4531
func Fn4531(*base.Module, int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4552 github.com/goccy/linuxwasm2go/p126.Fn4552
func Fn4552(*base.Module, int64) int32
//go:linkname Fn4613 github.com/goccy/linuxwasm2go/p138.Fn4613
func Fn4613(*base.Module, int64) int64
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p98.Fn4890
func Fn4890(*base.Module, int64)
//go:linkname Fn4923 github.com/goccy/linuxwasm2go/p135.Fn4923
func Fn4923(*base.Module, int64, int64, int32) int32
//go:linkname Fn4924 github.com/goccy/linuxwasm2go/p135.Fn4924
func Fn4924(*base.Module, int64, int64, int32) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p83.Fn5083
func Fn5083(*base.Module, int64)
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5794 github.com/goccy/linuxwasm2go/p134.Fn5794
func Fn5794(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5796 github.com/goccy/linuxwasm2go/p104.Fn5796
func Fn5796(*base.Module, int64) int32
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5843 github.com/goccy/linuxwasm2go/p131.Fn5843
func Fn5843(*base.Module, int64, int64) int32
//go:linkname Fn5863 github.com/goccy/linuxwasm2go/p134.Fn5863
func Fn5863(*base.Module, int64, int64)
//go:linkname Fn5981 github.com/goccy/linuxwasm2go/p94.Fn5981
func Fn5981(*base.Module, int64, int32, int64, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn6072 github.com/goccy/linuxwasm2go/p39.Fn6072
func Fn6072(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6075 github.com/goccy/linuxwasm2go/p67.Fn6075
func Fn6075(*base.Module, int64, int32) int64
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p38.Fn6152
func Fn6152(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn6249 github.com/goccy/linuxwasm2go/p80.Fn6249
func Fn6249(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6984 github.com/goccy/linuxwasm2go/p126.Fn6984
func Fn6984(*base.Module, int64, int64) int64
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7277 github.com/goccy/linuxwasm2go/p128.Fn7277
func Fn7277(*base.Module, int64, int64, int64)
//go:linkname Fn7280 github.com/goccy/linuxwasm2go/p137.Fn7280
func Fn7280(*base.Module, int64) int64
//go:linkname Fn7304 github.com/goccy/linuxwasm2go/p138.Fn7304
func Fn7304(*base.Module, int64)
//go:linkname Fn7349 github.com/goccy/linuxwasm2go/p65.Fn7349
func Fn7349(*base.Module, int64, int64) int64
//go:linkname Fn7394 github.com/goccy/linuxwasm2go/p121.Fn7394
func Fn7394(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p37.Fn7423
func Fn7423(*base.Module, int64, int32) int32
//go:linkname Fn7464 github.com/goccy/linuxwasm2go/p117.Fn7464
func Fn7464(*base.Module, int64, int64, int32) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p91.Fn7478
func Fn7478(*base.Module, int64, int64, int64, int64, int32, int32) int64
//go:linkname Fn7487 github.com/goccy/linuxwasm2go/p117.Fn7487
func Fn7487(*base.Module, int64, int64, int32) int64
//go:linkname Fn7535 github.com/goccy/linuxwasm2go/p133.Fn7535
func Fn7535(*base.Module, int64, int64)
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7580 github.com/goccy/linuxwasm2go/p99.Fn7580
func Fn7580(*base.Module, int64, int64) int32
//go:linkname Fn7647 github.com/goccy/linuxwasm2go/p92.Fn7647
func Fn7647(*base.Module, int64, int64)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7975 github.com/goccy/linuxwasm2go/p133.Fn7975
func Fn7975(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8006 github.com/goccy/linuxwasm2go/p135.Fn8006
func Fn8006(*base.Module, int64) int32
//go:linkname Fn8007 github.com/goccy/linuxwasm2go/p135.Fn8007
func Fn8007(*base.Module, int64) int32
//go:linkname Fn8034 github.com/goccy/linuxwasm2go/p135.Fn8034
func Fn8034(*base.Module, int64)
//go:linkname Fn8035 github.com/goccy/linuxwasm2go/p136.Fn8035
func Fn8035(*base.Module, int64, int64)
//go:linkname Fn8046 github.com/goccy/linuxwasm2go/p99.Fn8046
func Fn8046(*base.Module, int64, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8657 github.com/goccy/linuxwasm2go/p135.Fn8657
func Fn8657(*base.Module, int64) int32
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8705 github.com/goccy/linuxwasm2go/p135.Fn8705
func Fn8705(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8743 github.com/goccy/linuxwasm2go/p100.Fn8743
func Fn8743(*base.Module, int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p100.Fn8744
func Fn8744(*base.Module, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8897 github.com/goccy/linuxwasm2go/p126.Fn8897
func Fn8897(*base.Module, int64) int64
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn9489 github.com/goccy/linuxwasm2go/p71.Fn9489
func Fn9489(*base.Module, int64) int64
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn10022 github.com/goccy/linuxwasm2go/p69.Fn10022
func Fn10022(*base.Module, int64, int64) int32
//go:linkname Fn10023 github.com/goccy/linuxwasm2go/p115.Fn10023
func Fn10023(*base.Module, int64, int64)
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p137.Fn10063
func Fn10063(*base.Module, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10156 github.com/goccy/linuxwasm2go/p46.Fn10156
func Fn10156(*base.Module, int64)
//go:linkname Fn10211 github.com/goccy/linuxwasm2go/p98.Fn10211
func Fn10211(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10397 github.com/goccy/linuxwasm2go/p100.Fn10397
func Fn10397(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn10433 github.com/goccy/linuxwasm2go/p117.Fn10433
func Fn10433(*base.Module, int64)
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10707 github.com/goccy/linuxwasm2go/p78.Fn10707
func Fn10707(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p110.Fn10837
func Fn10837(*base.Module, int64) int32
//go:linkname Fn10946 github.com/goccy/linuxwasm2go/p104.Fn10946
func Fn10946(*base.Module, int64, int64)
//go:linkname Fn11148 github.com/goccy/linuxwasm2go/p134.Fn11148
func Fn11148(*base.Module, int64, int64)
//go:linkname Fn11149 github.com/goccy/linuxwasm2go/p116.Fn11149
func Fn11149(*base.Module, int64)
//go:linkname Fn11182 github.com/goccy/linuxwasm2go/p88.Fn11182
func Fn11182(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn11212 github.com/goccy/linuxwasm2go/p126.Fn11212
func Fn11212(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11888 github.com/goccy/linuxwasm2go/p73.Fn11888
func Fn11888(*base.Module, int64, int64, int64)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11986 github.com/goccy/linuxwasm2go/p129.Fn11986
func Fn11986(*base.Module, int64, int32, int32) int64
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12021 github.com/goccy/linuxwasm2go/p91.Fn12021
func Fn12021(*base.Module, int64, int64, int32)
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
//go:linkname Fn12073 github.com/goccy/linuxwasm2go/p72.Fn12073
func Fn12073(*base.Module, int64)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12146 github.com/goccy/linuxwasm2go/p100.Fn12146
func Fn12146(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12201 github.com/goccy/linuxwasm2go/p29.Fn12201
func Fn12201(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12221 github.com/goccy/linuxwasm2go/p121.Fn12221
func Fn12221(*base.Module, int64)
//go:linkname Fn12280 github.com/goccy/linuxwasm2go/p137.Fn12280
func Fn12280(*base.Module, int64, int32)
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p88.Fn12300
func Fn12300(*base.Module, int64)
//go:linkname Fn12381 github.com/goccy/linuxwasm2go/p109.Fn12381
func Fn12381(*base.Module, int64, int64) int32
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12812 github.com/goccy/linuxwasm2go/p116.Fn12812
func Fn12812(*base.Module, int64, int64)
//go:linkname Fn13012 github.com/goccy/linuxwasm2go/p76.Fn13012
func Fn13012(*base.Module, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13111 github.com/goccy/linuxwasm2go/p120.Fn13111
func Fn13111(*base.Module, int64, int32, int32, int32)
//go:linkname Fn13124 github.com/goccy/linuxwasm2go/p130.Fn13124
func Fn13124(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn13177 github.com/goccy/linuxwasm2go/p74.Fn13177
func Fn13177(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13210 github.com/goccy/linuxwasm2go/p136.Fn13210
func Fn13210(*base.Module, int64)
//go:linkname Fn13415 github.com/goccy/linuxwasm2go/p132.Fn13415
func Fn13415(*base.Module, int64, int64, int32)
//go:linkname Fn13457 github.com/goccy/linuxwasm2go/p94.Fn13457
func Fn13457(*base.Module, int64)
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14044 github.com/goccy/linuxwasm2go/p82.Fn14044
func Fn14044(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p136.Fn14309
func Fn14309(*base.Module, int64, int32)
//go:linkname Fn14485 github.com/goccy/linuxwasm2go/p114.Fn14485
func Fn14485(*base.Module, int64, int32, int32) int32
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14710 github.com/goccy/linuxwasm2go/p51.Fn14710
func Fn14710(*base.Module, int64, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14748 github.com/goccy/linuxwasm2go/p99.Fn14748
func Fn14748(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16105 github.com/goccy/linuxwasm2go/p91.Fn16105
func Fn16105(*base.Module, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn16107 github.com/goccy/linuxwasm2go/p105.Fn16107
func Fn16107(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn16108 github.com/goccy/linuxwasm2go/p125.Fn16108
func Fn16108(*base.Module, int64) int32
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16257 github.com/goccy/linuxwasm2go/p98.Fn16257
func Fn16257(*base.Module, int64)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16267 github.com/goccy/linuxwasm2go/p108.Fn16267
func Fn16267(*base.Module, int64, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16286 github.com/goccy/linuxwasm2go/p131.Fn16286
func Fn16286(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16305 github.com/goccy/linuxwasm2go/p126.Fn16305
func Fn16305(*base.Module, int64, int64, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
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
//go:linkname Fn16465 github.com/goccy/linuxwasm2go/p91.Fn16465
func Fn16465(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn16575 github.com/goccy/linuxwasm2go/p101.Fn16575
func Fn16575(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn16576 github.com/goccy/linuxwasm2go/p98.Fn16576
func Fn16576(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
