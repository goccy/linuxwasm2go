//go:build !(linux || darwin) || !arm64 && !amd64

package p80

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
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn531 github.com/goccy/linuxwasm2go/p137.Fn531
func Fn531(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p133.Fn584
func Fn584(*base.Module, int32, int64, int32)
//go:linkname Fn719 github.com/goccy/linuxwasm2go/p116.Fn719
func Fn719(*base.Module, int64, int32) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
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
//go:linkname Fn1403 github.com/goccy/linuxwasm2go/p135.Fn1403
func Fn1403(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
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
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p50.Fn1501
func Fn1501(*base.Module, int64, int32, int64) int32
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1524 github.com/goccy/linuxwasm2go/p137.Fn1524
func Fn1524(*base.Module, int64, int32, int32) int32
//go:linkname Fn1530 github.com/goccy/linuxwasm2go/p134.Fn1530
func Fn1530(*base.Module, int64)
//go:linkname Fn1531 github.com/goccy/linuxwasm2go/p136.Fn1531
func Fn1531(*base.Module, int64) int32
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1535 github.com/goccy/linuxwasm2go/p132.Fn1535
func Fn1535(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1537 github.com/goccy/linuxwasm2go/p137.Fn1537
func Fn1537(*base.Module, int64)
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1546 github.com/goccy/linuxwasm2go/p137.Fn1546
func Fn1546(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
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
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2279 github.com/goccy/linuxwasm2go/p71.Fn2279
func Fn2279(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn2283 github.com/goccy/linuxwasm2go/p138.Fn2283
func Fn2283(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2712 github.com/goccy/linuxwasm2go/p57.Fn2712
func Fn2712(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn2995 github.com/goccy/linuxwasm2go/p88.Fn2995
func Fn2995(*base.Module, int64, int64)
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p130.Fn3008
func Fn3008(*base.Module, int64, int32, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p123.Fn3242
func Fn3242(*base.Module, int64)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p67.Fn3299
func Fn3299(*base.Module, int64) int32
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p72.Fn3398
func Fn3398(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3427 github.com/goccy/linuxwasm2go/p134.Fn3427
func Fn3427(*base.Module, int64, int32)
//go:linkname Fn3470 github.com/goccy/linuxwasm2go/p128.Fn3470
func Fn3470(*base.Module, int64, int64, int32) int64
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p62.Fn3481
func Fn3481(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p122.Fn3485
func Fn3485(*base.Module, int64, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p58.Fn3486
func Fn3486(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p97.Fn3494
func Fn3494(*base.Module, int64, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p87.Fn3507
func Fn3507(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3559 github.com/goccy/linuxwasm2go/p97.Fn3559
func Fn3559(*base.Module, int64) int32
//go:linkname Fn3609 github.com/goccy/linuxwasm2go/p70.Fn3609
func Fn3609(*base.Module, int64, int64)
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p102.Fn3619
func Fn3619(*base.Module, int64)
//go:linkname Fn3620 github.com/goccy/linuxwasm2go/p118.Fn3620
func Fn3620(*base.Module, int64) int64
//go:linkname Fn3624 github.com/goccy/linuxwasm2go/p77.Fn3624
func Fn3624(*base.Module, int64, int32, int64) int64
//go:linkname Fn3629 github.com/goccy/linuxwasm2go/p99.Fn3629
func Fn3629(*base.Module, int64, int32) int64
//go:linkname Fn3635 github.com/goccy/linuxwasm2go/p105.Fn3635
func Fn3635(*base.Module, int64) int64
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3785 github.com/goccy/linuxwasm2go/p121.Fn3785
func Fn3785(*base.Module, int64)
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p125.Fn4177
func Fn4177(*base.Module, int64, int64, int32) int32
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4200 github.com/goccy/linuxwasm2go/p108.Fn4200
func Fn4200(*base.Module, int64, int64, int64) int32
//go:linkname Fn4201 github.com/goccy/linuxwasm2go/p132.Fn4201
func Fn4201(*base.Module, int64, int64, int64) int64
//go:linkname Fn4202 github.com/goccy/linuxwasm2go/p136.Fn4202
func Fn4202(*base.Module, int64, int64, int64) int64
//go:linkname Fn4238 github.com/goccy/linuxwasm2go/p100.Fn4238
func Fn4238(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4242 github.com/goccy/linuxwasm2go/p90.Fn4242
func Fn4242(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4338 github.com/goccy/linuxwasm2go/p127.Fn4338
func Fn4338(*base.Module, int64) int64
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4495 github.com/goccy/linuxwasm2go/p137.Fn4495
func Fn4495(*base.Module, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4528 github.com/goccy/linuxwasm2go/p123.Fn4528
func Fn4528(*base.Module, int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p127.Fn4531
func Fn4531(*base.Module, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4923 github.com/goccy/linuxwasm2go/p135.Fn4923
func Fn4923(*base.Module, int64, int64, int32) int32
//go:linkname Fn4924 github.com/goccy/linuxwasm2go/p135.Fn4924
func Fn4924(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn5009 github.com/goccy/linuxwasm2go/p128.Fn5009
func Fn5009(*base.Module, int64)
//go:linkname Fn5021 github.com/goccy/linuxwasm2go/p121.Fn5021
func Fn5021(*base.Module, int64, int64, int64) int64
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5075 github.com/goccy/linuxwasm2go/p101.Fn5075
func Fn5075(*base.Module, int64)
//go:linkname Fn5175 github.com/goccy/linuxwasm2go/p133.Fn5175
func Fn5175(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5276 github.com/goccy/linuxwasm2go/p105.Fn5276
func Fn5276(*base.Module, int64)
//go:linkname Fn5279 github.com/goccy/linuxwasm2go/p95.Fn5279
func Fn5279(*base.Module, int64, int64)
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6072 github.com/goccy/linuxwasm2go/p39.Fn6072
func Fn6072(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6117 github.com/goccy/linuxwasm2go/p113.Fn6117
func Fn6117(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p9.Fn6119
func Fn6119(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p136.Fn6312
func Fn6312(*base.Module, int64, int32, int32) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6338 github.com/goccy/linuxwasm2go/p127.Fn6338
func Fn6338(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6483 github.com/goccy/linuxwasm2go/p89.Fn6483
func Fn6483(*base.Module, int64, int64, int32)
//go:linkname Fn6484 github.com/goccy/linuxwasm2go/p102.Fn6484
func Fn6484(*base.Module, int64)
//go:linkname Fn6501 github.com/goccy/linuxwasm2go/p124.Fn6501
func Fn6501(*base.Module, int64) int32
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p89.Fn6519
func Fn6519(*base.Module, int64, int32) int32
//go:linkname Fn6540 github.com/goccy/linuxwasm2go/p90.Fn6540
func Fn6540(*base.Module, int64)
//go:linkname Fn7270 github.com/goccy/linuxwasm2go/p137.Fn7270
func Fn7270(*base.Module, int64) int64
//go:linkname Fn7280 github.com/goccy/linuxwasm2go/p137.Fn7280
func Fn7280(*base.Module, int64) int64
//go:linkname Fn7299 github.com/goccy/linuxwasm2go/p137.Fn7299
func Fn7299(*base.Module, int64) int32
//go:linkname Fn7309 github.com/goccy/linuxwasm2go/p108.Fn7309
func Fn7309(*base.Module, int64)
//go:linkname Fn7312 github.com/goccy/linuxwasm2go/p126.Fn7312
func Fn7312(*base.Module, int64, int64) int32
//go:linkname Fn7324 github.com/goccy/linuxwasm2go/p91.Fn7324
func Fn7324(*base.Module, int64)
//go:linkname Fn7340 github.com/goccy/linuxwasm2go/p138.Fn7340
func Fn7340(*base.Module, int64) int32
//go:linkname Fn7376 github.com/goccy/linuxwasm2go/p100.Fn7376
func Fn7376(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7391 github.com/goccy/linuxwasm2go/p90.Fn7391
func Fn7391(*base.Module, int64, int64) int64
//go:linkname Fn7409 github.com/goccy/linuxwasm2go/p89.Fn7409
func Fn7409(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p37.Fn7423
func Fn7423(*base.Module, int64, int32) int32
//go:linkname Fn7426 github.com/goccy/linuxwasm2go/p138.Fn7426
func Fn7426(*base.Module, int64) int32
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p109.Fn7576
func Fn7576(*base.Module, int64, int64, int32) int64
//go:linkname Fn7577 github.com/goccy/linuxwasm2go/p129.Fn7577
func Fn7577(*base.Module, int64, int64, int32) int32
//go:linkname Fn7597 github.com/goccy/linuxwasm2go/p94.Fn7597
func Fn7597(*base.Module, int64) int32
//go:linkname Fn7600 github.com/goccy/linuxwasm2go/p94.Fn7600
func Fn7600(*base.Module, int64) int32
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p129.Fn7830
func Fn7830(*base.Module, int64, int64)
//go:linkname Fn7831 github.com/goccy/linuxwasm2go/p137.Fn7831
func Fn7831(*base.Module)
//go:linkname Fn7835 github.com/goccy/linuxwasm2go/p68.Fn7835
func Fn7835(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7837 github.com/goccy/linuxwasm2go/p113.Fn7837
func Fn7837(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7842 github.com/goccy/linuxwasm2go/p124.Fn7842
func Fn7842(*base.Module, int64)
//go:linkname Fn7865 github.com/goccy/linuxwasm2go/p103.Fn7865
func Fn7865(*base.Module, int64, int64) int32
//go:linkname Fn7893 github.com/goccy/linuxwasm2go/p108.Fn7893
func Fn7893(*base.Module, int64, int64, int32) int32
//go:linkname Fn7895 github.com/goccy/linuxwasm2go/p98.Fn7895
func Fn7895(*base.Module, int64, int64) int32
//go:linkname Fn7898 github.com/goccy/linuxwasm2go/p98.Fn7898
func Fn7898(*base.Module, int64) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7977 github.com/goccy/linuxwasm2go/p134.Fn7977
func Fn7977(*base.Module, int64, int64, int32) int32
//go:linkname Fn8026 github.com/goccy/linuxwasm2go/p134.Fn8026
func Fn8026(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8027 github.com/goccy/linuxwasm2go/p134.Fn8027
func Fn8027(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8195 github.com/goccy/linuxwasm2go/p102.Fn8195
func Fn8195(*base.Module, int64, int32) int32
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p101.Fn8213
func Fn8213(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8519 github.com/goccy/linuxwasm2go/p88.Fn8519
func Fn8519(*base.Module, int64, int64, int32) int32
//go:linkname Fn8521 github.com/goccy/linuxwasm2go/p37.Fn8521
func Fn8521(*base.Module, int64, int32, int32, int64, int64) int32
//go:linkname Fn8544 github.com/goccy/linuxwasm2go/p137.Fn8544
func Fn8544(*base.Module, int64, int32) int32
//go:linkname Fn8661 github.com/goccy/linuxwasm2go/p39.Fn8661
func Fn8661(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p135.Fn8704
func Fn8704(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8708 github.com/goccy/linuxwasm2go/p54.Fn8708
func Fn8708(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p122.Fn8722
func Fn8722(*base.Module, int64, int64, int64) int64
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8776 github.com/goccy/linuxwasm2go/p79.Fn8776
func Fn8776(*base.Module, int64, int64, int32) int32
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8811 github.com/goccy/linuxwasm2go/p76.Fn8811
func Fn8811(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p116.Fn8927
func Fn8927(*base.Module, int64, int64) int64
//go:linkname Fn9153 github.com/goccy/linuxwasm2go/p121.Fn9153
func Fn9153(*base.Module, int64, int64, int32) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10176 github.com/goccy/linuxwasm2go/p118.Fn10176
func Fn10176(*base.Module, int64, int64, int64)
//go:linkname Fn10177 github.com/goccy/linuxwasm2go/p135.Fn10177
func Fn10177(*base.Module, int64) int64
//go:linkname Fn10178 github.com/goccy/linuxwasm2go/p137.Fn10178
func Fn10178(*base.Module, int64)
//go:linkname Fn10180 github.com/goccy/linuxwasm2go/p111.Fn10180
func Fn10180(*base.Module, int64, int64, int64) int64
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p93.Fn10439
func Fn10439(*base.Module, int64, int32, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10460 github.com/goccy/linuxwasm2go/p136.Fn10460
func Fn10460(*base.Module, int64) int64
//go:linkname Fn10461 github.com/goccy/linuxwasm2go/p136.Fn10461
func Fn10461(*base.Module, int64, int32) int64
//go:linkname Fn10462 github.com/goccy/linuxwasm2go/p104.Fn10462
func Fn10462(*base.Module, int64) int64
//go:linkname Fn10479 github.com/goccy/linuxwasm2go/p95.Fn10479
func Fn10479(*base.Module, int64, int32) int32
//go:linkname Fn10480 github.com/goccy/linuxwasm2go/p102.Fn10480
func Fn10480(*base.Module, int64, int64, int32)
//go:linkname Fn10481 github.com/goccy/linuxwasm2go/p109.Fn10481
func Fn10481(*base.Module, int64)
//go:linkname Fn10482 github.com/goccy/linuxwasm2go/p82.Fn10482
func Fn10482(*base.Module, int64, int32, int64) int32
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p131.Fn11884
func Fn11884(*base.Module, int64)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11986 github.com/goccy/linuxwasm2go/p129.Fn11986
func Fn11986(*base.Module, int64, int32, int32) int64
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12021 github.com/goccy/linuxwasm2go/p91.Fn12021
func Fn12021(*base.Module, int64, int64, int32)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12227 github.com/goccy/linuxwasm2go/p134.Fn12227
func Fn12227(*base.Module, int64, int64) int64
//go:linkname Fn12244 github.com/goccy/linuxwasm2go/p130.Fn12244
func Fn12244(*base.Module, int64, int64) int32
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12354 github.com/goccy/linuxwasm2go/p53.Fn12354
func Fn12354(*base.Module, int64) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12361 github.com/goccy/linuxwasm2go/p85.Fn12361
func Fn12361(*base.Module, int64)
//go:linkname Fn12365 github.com/goccy/linuxwasm2go/p63.Fn12365
func Fn12365(*base.Module, int32, int64, int32, int64, int32, int32) int64
//go:linkname Fn12372 github.com/goccy/linuxwasm2go/p88.Fn12372
func Fn12372(*base.Module, int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12437 github.com/goccy/linuxwasm2go/p113.Fn12437
func Fn12437(*base.Module, int64, int64, int64) int64
//go:linkname Fn13115 github.com/goccy/linuxwasm2go/p77.Fn13115
func Fn13115(*base.Module, int64, int32) int32
//go:linkname Fn13436 github.com/goccy/linuxwasm2go/p120.Fn13436
func Fn13436(*base.Module, int64, int64)
//go:linkname Fn13440 github.com/goccy/linuxwasm2go/p123.Fn13440
func Fn13440(*base.Module, int64, int64)
//go:linkname Fn13458 github.com/goccy/linuxwasm2go/p130.Fn13458
func Fn13458(*base.Module, int64)
//go:linkname Fn13459 github.com/goccy/linuxwasm2go/p120.Fn13459
func Fn13459(*base.Module, int64, int32, int32) int64
//go:linkname Fn13509 github.com/goccy/linuxwasm2go/p98.Fn13509
func Fn13509(*base.Module, int64, int32) int64
//go:linkname Fn13514 github.com/goccy/linuxwasm2go/p107.Fn13514
func Fn13514(*base.Module, int64, int64) int32
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p92.Fn13525
func Fn13525(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn13542 github.com/goccy/linuxwasm2go/p103.Fn13542
func Fn13542(*base.Module, int64, int32, int64) int32
//go:linkname Fn13551 github.com/goccy/linuxwasm2go/p103.Fn13551
func Fn13551(*base.Module, int64, int32, int64) int64
//go:linkname Fn13796 github.com/goccy/linuxwasm2go/p99.Fn13796
func Fn13796(*base.Module, int64, int32, int32) int32
//go:linkname Fn13797 github.com/goccy/linuxwasm2go/p71.Fn13797
func Fn13797(*base.Module, int64)
//go:linkname Fn14439 github.com/goccy/linuxwasm2go/p104.Fn14439
func Fn14439(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn14487 github.com/goccy/linuxwasm2go/p115.Fn14487
func Fn14487(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn14970 github.com/goccy/linuxwasm2go/p114.Fn14970
func Fn14970(*base.Module, int64, int64, int32) int64
//go:linkname Fn14998 github.com/goccy/linuxwasm2go/p129.Fn14998
func Fn14998(*base.Module, int64, int64)
//go:linkname Fn14999 github.com/goccy/linuxwasm2go/p81.Fn14999
func Fn14999(*base.Module, int64)
//go:linkname Fn15003 github.com/goccy/linuxwasm2go/p126.Fn15003
func Fn15003(*base.Module, int64)
//go:linkname Fn15004 github.com/goccy/linuxwasm2go/p57.Fn15004
func Fn15004(*base.Module, int64, int64, int64) int32
//go:linkname Fn15042 github.com/goccy/linuxwasm2go/p126.Fn15042
func Fn15042(*base.Module, int64) int32
//go:linkname Fn15221 github.com/goccy/linuxwasm2go/p123.Fn15221
func Fn15221(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn15278 github.com/goccy/linuxwasm2go/p103.Fn15278
func Fn15278(*base.Module, int64, int64, int32)
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15295 github.com/goccy/linuxwasm2go/p62.Fn15295
func Fn15295(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn15307 github.com/goccy/linuxwasm2go/p102.Fn15307
func Fn15307(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn15322 github.com/goccy/linuxwasm2go/p102.Fn15322
func Fn15322(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15543 github.com/goccy/linuxwasm2go/p113.Fn15543
func Fn15543(*base.Module, int64, int32)
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15785 github.com/goccy/linuxwasm2go/p45.Fn15785
func Fn15785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p130.Fn15861
func Fn15861(*base.Module, int64, int64, int64) int32
//go:linkname Fn15862 github.com/goccy/linuxwasm2go/p92.Fn15862
func Fn15862(*base.Module, int64, int64) int32
//go:linkname Fn15866 github.com/goccy/linuxwasm2go/p77.Fn15866
func Fn15866(*base.Module, int64, int32) int32
//go:linkname Fn15867 github.com/goccy/linuxwasm2go/p97.Fn15867
func Fn15867(*base.Module, int64)
//go:linkname Fn15869 github.com/goccy/linuxwasm2go/p85.Fn15869
func Fn15869(*base.Module, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p135.Fn15898
func Fn15898(*base.Module, int64, int64)
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16360 github.com/goccy/linuxwasm2go/p136.Fn16360
func Fn16360(*base.Module, int64)
//go:linkname Fn16363 github.com/goccy/linuxwasm2go/p91.Fn16363
func Fn16363(*base.Module, int64, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16388 github.com/goccy/linuxwasm2go/p84.Fn16388
func Fn16388(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16408 github.com/goccy/linuxwasm2go/p136.Fn16408
func Fn16408(*base.Module, int64, int32, int64) int64
//go:linkname Fn16416 github.com/goccy/linuxwasm2go/p132.Fn16416
func Fn16416(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16436 github.com/goccy/linuxwasm2go/p59.Fn16436
func Fn16436(*base.Module, int64, int64, int64) int32
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16571 github.com/goccy/linuxwasm2go/p75.Fn16571
func Fn16571(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn16578 github.com/goccy/linuxwasm2go/p71.Fn16578
func Fn16578(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17674 github.com/goccy/linuxwasm2go/p71.Fn17674
func Fn17674(*base.Module, int64, int64)
//go:linkname Fn17734 github.com/goccy/linuxwasm2go/p47.Fn17734
func Fn17734(*base.Module, int64, int64, int64, int64, int64, int32, int64)
//go:linkname Fn17735 github.com/goccy/linuxwasm2go/p52.Fn17735
func Fn17735(*base.Module, int64, int64, int64, int64, int64, int32, int64)
//go:linkname Fn17754 github.com/goccy/linuxwasm2go/p99.Fn17754
func Fn17754(*base.Module, int32, int32, int64, int32, int32, int64) int32
//go:linkname Fn17764 github.com/goccy/linuxwasm2go/p103.Fn17764
func Fn17764(*base.Module, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn17768 github.com/goccy/linuxwasm2go/p101.Fn17768
func Fn17768(*base.Module, int32, int32, int64, int32, int32, int64) int32
//go:linkname Fn17976 github.com/goccy/linuxwasm2go/p138.Fn17976
func Fn17976(*base.Module, int64, int64, int64)
//go:linkname Fn17978 github.com/goccy/linuxwasm2go/p138.Fn17978
func Fn17978(*base.Module, int64, int64)
