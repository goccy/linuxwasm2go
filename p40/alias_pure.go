//go:build !(linux || darwin) || !arm64 && !amd64

package p40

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
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn357 github.com/goccy/linuxwasm2go/p133.Fn357
func Fn357(*base.Module, int64, int64) int64
//go:linkname Fn363 github.com/goccy/linuxwasm2go/p109.Fn363
func Fn363(*base.Module, int64, int64)
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p137.Fn380
func Fn380(*base.Module, int64)
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p134.Fn385
func Fn385(*base.Module, int64) int64
//go:linkname Fn415 github.com/goccy/linuxwasm2go/p136.Fn415
func Fn415(*base.Module, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn463 github.com/goccy/linuxwasm2go/p137.Fn463
func Fn463(*base.Module, int64, int64)
//go:linkname Fn491 github.com/goccy/linuxwasm2go/p133.Fn491
func Fn491(*base.Module, int64)
//go:linkname Fn539 github.com/goccy/linuxwasm2go/p137.Fn539
func Fn539(*base.Module, int64, int64) int32
//go:linkname Fn541 github.com/goccy/linuxwasm2go/p107.Fn541
func Fn541(*base.Module, int64)
//go:linkname Fn547 github.com/goccy/linuxwasm2go/p122.Fn547
func Fn547(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p91.Fn595
func Fn595(*base.Module, int64, int32) int32
//go:linkname Fn618 github.com/goccy/linuxwasm2go/p89.Fn618
func Fn618(*base.Module, int64, int64)
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn964 github.com/goccy/linuxwasm2go/p138.Fn964
func Fn964(*base.Module, int64, int64) int32
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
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
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p59.Fn1607
func Fn1607(*base.Module, int64)
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p78.Fn1675
func Fn1675(*base.Module, int32, int64)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p49.Fn1678
func Fn1678(*base.Module, int32, int64, int64) int32
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p136.Fn1926
func Fn1926(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn2042 github.com/goccy/linuxwasm2go/p11.Fn2042
func Fn2042(*base.Module, int64, int32, int64)
//go:linkname Fn2636 github.com/goccy/linuxwasm2go/p134.Fn2636
func Fn2636(*base.Module, int64)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2753 github.com/goccy/linuxwasm2go/p106.Fn2753
func Fn2753(*base.Module, int64, int32) int64
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3201 github.com/goccy/linuxwasm2go/p70.Fn3201
func Fn3201(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p100.Fn3203
func Fn3203(*base.Module, int64, int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p100.Fn3204
func Fn3204(*base.Module, int64, int64) int32
//go:linkname Fn3222 github.com/goccy/linuxwasm2go/p49.Fn3222
func Fn3222(*base.Module, int64) int32
//go:linkname Fn3224 github.com/goccy/linuxwasm2go/p46.Fn3224
func Fn3224(*base.Module, int64) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p96.Fn3231
func Fn3231(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p123.Fn3242
func Fn3242(*base.Module, int64)
//go:linkname Fn3243 github.com/goccy/linuxwasm2go/p132.Fn3243
func Fn3243(*base.Module, int64)
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p84.Fn3287
func Fn3287(*base.Module, int64)
//go:linkname Fn3333 github.com/goccy/linuxwasm2go/p99.Fn3333
func Fn3333(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3425 github.com/goccy/linuxwasm2go/p136.Fn3425
func Fn3425(*base.Module, int32, int32) int64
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
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3609 github.com/goccy/linuxwasm2go/p70.Fn3609
func Fn3609(*base.Module, int64, int64)
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p102.Fn3619
func Fn3619(*base.Module, int64)
//go:linkname Fn3620 github.com/goccy/linuxwasm2go/p118.Fn3620
func Fn3620(*base.Module, int64) int64
//go:linkname Fn3621 github.com/goccy/linuxwasm2go/p109.Fn3621
func Fn3621(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3622 github.com/goccy/linuxwasm2go/p127.Fn3622
func Fn3622(*base.Module, int64)
//go:linkname Fn3624 github.com/goccy/linuxwasm2go/p77.Fn3624
func Fn3624(*base.Module, int64, int32, int64) int64
//go:linkname Fn3630 github.com/goccy/linuxwasm2go/p80.Fn3630
func Fn3630(*base.Module, int64, int64) int64
//go:linkname Fn3635 github.com/goccy/linuxwasm2go/p105.Fn3635
func Fn3635(*base.Module, int64) int64
//go:linkname Fn3645 github.com/goccy/linuxwasm2go/p101.Fn3645
func Fn3645(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3651 github.com/goccy/linuxwasm2go/p119.Fn3651
func Fn3651(*base.Module, int64, int32)
//go:linkname Fn3695 github.com/goccy/linuxwasm2go/p94.Fn3695
func Fn3695(*base.Module, int64, int64)
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3786 github.com/goccy/linuxwasm2go/p136.Fn3786
func Fn3786(*base.Module, int64, int32, int32) int32
//go:linkname Fn4048 github.com/goccy/linuxwasm2go/p131.Fn4048
func Fn4048(*base.Module, int64, int64, int64) int32
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p137.Fn4064
func Fn4064(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p125.Fn4177
func Fn4177(*base.Module, int64, int64, int32) int32
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4402 github.com/goccy/linuxwasm2go/p134.Fn4402
func Fn4402(*base.Module, int64, int32)
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4433 github.com/goccy/linuxwasm2go/p121.Fn4433
func Fn4433(*base.Module, int64, int64)
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p138.Fn5036
func Fn5036(*base.Module, int64) int32
//go:linkname Fn5071 github.com/goccy/linuxwasm2go/p133.Fn5071
func Fn5071(*base.Module, int64, int64)
//go:linkname Fn5072 github.com/goccy/linuxwasm2go/p115.Fn5072
func Fn5072(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn6498 github.com/goccy/linuxwasm2go/p84.Fn6498
func Fn6498(*base.Module, int64, int64, int32) int32
//go:linkname Fn6629 github.com/goccy/linuxwasm2go/p74.Fn6629
func Fn6629(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6633 github.com/goccy/linuxwasm2go/p100.Fn6633
func Fn6633(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6652 github.com/goccy/linuxwasm2go/p56.Fn6652
func Fn6652(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p134.Fn6717
func Fn6717(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6929 github.com/goccy/linuxwasm2go/p119.Fn6929
func Fn6929(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6935 github.com/goccy/linuxwasm2go/p103.Fn6935
func Fn6935(*base.Module, int64, int32, int64) int32
//go:linkname Fn7564 github.com/goccy/linuxwasm2go/p88.Fn7564
func Fn7564(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7569 github.com/goccy/linuxwasm2go/p53.Fn7569
func Fn7569(*base.Module, int64, int64) int64
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p109.Fn7576
func Fn7576(*base.Module, int64, int64, int32) int64
//go:linkname Fn7629 github.com/goccy/linuxwasm2go/p98.Fn7629
func Fn7629(*base.Module, int32) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8195 github.com/goccy/linuxwasm2go/p102.Fn8195
func Fn8195(*base.Module, int64, int32) int32
//go:linkname Fn8197 github.com/goccy/linuxwasm2go/p120.Fn8197
func Fn8197(*base.Module, int64, int32) int32
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8886 github.com/goccy/linuxwasm2go/p41.Fn8886
func Fn8886(*base.Module, int64, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn9081 github.com/goccy/linuxwasm2go/p87.Fn9081
func Fn9081(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn9083 github.com/goccy/linuxwasm2go/p77.Fn9083
func Fn9083(*base.Module, int64) int32
//go:linkname Fn9151 github.com/goccy/linuxwasm2go/p122.Fn9151
func Fn9151(*base.Module, int64)
//go:linkname Fn9159 github.com/goccy/linuxwasm2go/p138.Fn9159
func Fn9159(*base.Module, int64)
//go:linkname Fn9275 github.com/goccy/linuxwasm2go/p90.Fn9275
func Fn9275(*base.Module, int64, int64)
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10070 github.com/goccy/linuxwasm2go/p136.Fn10070
func Fn10070(*base.Module, int64, int32)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10189 github.com/goccy/linuxwasm2go/p47.Fn10189
func Fn10189(*base.Module, int64) int64
//go:linkname Fn10252 github.com/goccy/linuxwasm2go/p136.Fn10252
func Fn10252(*base.Module, int64) int64
//go:linkname Fn11969 github.com/goccy/linuxwasm2go/p79.Fn11969
func Fn11969(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11980 github.com/goccy/linuxwasm2go/p133.Fn11980
func Fn11980(*base.Module, int64)
//go:linkname Fn12006 github.com/goccy/linuxwasm2go/p132.Fn12006
func Fn12006(*base.Module, int64)
//go:linkname Fn12009 github.com/goccy/linuxwasm2go/p135.Fn12009
func Fn12009(*base.Module, int64, int32, int32) int32
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12084 github.com/goccy/linuxwasm2go/p77.Fn12084
func Fn12084(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn12576 github.com/goccy/linuxwasm2go/p136.Fn12576
func Fn12576(*base.Module, int64)
//go:linkname Fn14109 github.com/goccy/linuxwasm2go/p131.Fn14109
func Fn14109(*base.Module, int64)
//go:linkname Fn14118 github.com/goccy/linuxwasm2go/p124.Fn14118
func Fn14118(*base.Module, int64, int32)
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p85.Fn14140
func Fn14140(*base.Module, int64)
//go:linkname Fn14206 github.com/goccy/linuxwasm2go/p111.Fn14206
func Fn14206(*base.Module, int64, int64)
//go:linkname Fn14239 github.com/goccy/linuxwasm2go/p118.Fn14239
func Fn14239(*base.Module, int64, int32, int32) int32
//go:linkname Fn14249 github.com/goccy/linuxwasm2go/p81.Fn14249
func Fn14249(*base.Module, int64) int32
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p136.Fn14309
func Fn14309(*base.Module, int64, int32)
//go:linkname Fn14322 github.com/goccy/linuxwasm2go/p86.Fn14322
func Fn14322(*base.Module, int64, int64, int32) int64
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16364 github.com/goccy/linuxwasm2go/p110.Fn16364
func Fn16364(*base.Module, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16374 github.com/goccy/linuxwasm2go/p132.Fn16374
func Fn16374(*base.Module, int64, int64) int32
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17976 github.com/goccy/linuxwasm2go/p138.Fn17976
func Fn17976(*base.Module, int64, int64, int64)
