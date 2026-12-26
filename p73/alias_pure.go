//go:build !(linux || darwin) || !arm64 && !amd64

package p73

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
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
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
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p133.Fn584
func Fn584(*base.Module, int32, int64, int32)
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
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn733 github.com/goccy/linuxwasm2go/p130.Fn733
func Fn733(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p83.Fn1333
func Fn1333(*base.Module, int32, int32, int64) int32
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1375 github.com/goccy/linuxwasm2go/p114.Fn1375
func Fn1375(*base.Module, int64)
//go:linkname Fn1380 github.com/goccy/linuxwasm2go/p138.Fn1380
func Fn1380(*base.Module, int64, int64) int64
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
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
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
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
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1764 github.com/goccy/linuxwasm2go/p99.Fn1764
func Fn1764(*base.Module)
//go:linkname Fn1766 github.com/goccy/linuxwasm2go/p42.Fn1766
func Fn1766(*base.Module, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p133.Fn1873
func Fn1873(*base.Module, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1877 github.com/goccy/linuxwasm2go/p135.Fn1877
func Fn1877(*base.Module, int64) int64
//go:linkname Fn1882 github.com/goccy/linuxwasm2go/p133.Fn1882
func Fn1882(*base.Module, int64, int64) int32
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p99.Fn1927
func Fn1927(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p116.Fn1968
func Fn1968(*base.Module, int64)
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p120.Fn1978
func Fn1978(*base.Module, int64)
//go:linkname Fn2211 github.com/goccy/linuxwasm2go/p131.Fn2211
func Fn2211(*base.Module, int32, int64, int64) int64
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p107.Fn2221
func Fn2221(*base.Module, int64, int64) int32
//go:linkname Fn2223 github.com/goccy/linuxwasm2go/p105.Fn2223
func Fn2223(*base.Module, int64, int64, int64) int64
//go:linkname Fn2224 github.com/goccy/linuxwasm2go/p136.Fn2224
func Fn2224(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn2225 github.com/goccy/linuxwasm2go/p79.Fn2225
func Fn2225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn2315 github.com/goccy/linuxwasm2go/p130.Fn2315
func Fn2315(*base.Module, int64)
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p126.Fn2318
func Fn2318(*base.Module, int64)
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p84.Fn2320
func Fn2320(*base.Module, int64) int32
//go:linkname Fn2323 github.com/goccy/linuxwasm2go/p93.Fn2323
func Fn2323(*base.Module, int64) int32
//go:linkname Fn2324 github.com/goccy/linuxwasm2go/p70.Fn2324
func Fn2324(*base.Module, int64, int32)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2700 github.com/goccy/linuxwasm2go/p112.Fn2700
func Fn2700(*base.Module, int64, int64, int64) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2720 github.com/goccy/linuxwasm2go/p63.Fn2720
func Fn2720(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2726 github.com/goccy/linuxwasm2go/p117.Fn2726
func Fn2726(*base.Module, int64, int64) int64
//go:linkname Fn2738 github.com/goccy/linuxwasm2go/p121.Fn2738
func Fn2738(*base.Module, int64, int64) int64
//go:linkname Fn2753 github.com/goccy/linuxwasm2go/p106.Fn2753
func Fn2753(*base.Module, int64, int32) int64
//go:linkname Fn2774 github.com/goccy/linuxwasm2go/p100.Fn2774
func Fn2774(*base.Module, int64, int64) int32
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2855 github.com/goccy/linuxwasm2go/p138.Fn2855
func Fn2855(*base.Module, int64, int64, int64) int64
//go:linkname Fn2856 github.com/goccy/linuxwasm2go/p93.Fn2856
func Fn2856(*base.Module, int64, int64, int32) int32
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p103.Fn2857
func Fn2857(*base.Module, int64, int64, int64) int32
//go:linkname Fn2864 github.com/goccy/linuxwasm2go/p90.Fn2864
func Fn2864(*base.Module, int64, int32)
//go:linkname Fn2873 github.com/goccy/linuxwasm2go/p25.Fn2873
func Fn2873(*base.Module, int64, int64)
//go:linkname Fn3016 github.com/goccy/linuxwasm2go/p18.Fn3016
func Fn3016(*base.Module, int64, int32) int32
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3141 github.com/goccy/linuxwasm2go/p42.Fn3141
func Fn3141(*base.Module, int32, int64, int32)
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3410 github.com/goccy/linuxwasm2go/p119.Fn3410
func Fn3410(*base.Module, int64, int32, int64, int32, int32, int64) int32
//go:linkname Fn3427 github.com/goccy/linuxwasm2go/p134.Fn3427
func Fn3427(*base.Module, int64, int32)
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
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3539 github.com/goccy/linuxwasm2go/p113.Fn3539
func Fn3539(*base.Module, int64) int64
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p114.Fn3733
func Fn3733(*base.Module, int64, int64, int64)
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p68.Fn3738
func Fn3738(*base.Module, int64, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3917 github.com/goccy/linuxwasm2go/p68.Fn3917
func Fn3917(*base.Module, int64, int64) int32
//go:linkname Fn3932 github.com/goccy/linuxwasm2go/p130.Fn3932
func Fn3932(*base.Module, int64, int64) int32
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p99.Fn4071
func Fn4071(*base.Module, int64, int32, int64, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p98.Fn4370
func Fn4370(*base.Module, int64, int64)
//go:linkname Fn4379 github.com/goccy/linuxwasm2go/p138.Fn4379
func Fn4379(*base.Module, int64, int64) int64
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p134.Fn4417
func Fn4417(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p123.Fn4424
func Fn4424(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4439 github.com/goccy/linuxwasm2go/p116.Fn4439
func Fn4439(*base.Module, int64, int32) int32
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p89.Fn4442
func Fn4442(*base.Module, int64, int32) int32
//go:linkname Fn4457 github.com/goccy/linuxwasm2go/p137.Fn4457
func Fn4457(*base.Module, int64, int64, int32) int32
//go:linkname Fn4468 github.com/goccy/linuxwasm2go/p132.Fn4468
func Fn4468(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4573 github.com/goccy/linuxwasm2go/p84.Fn4573
func Fn4573(*base.Module, int64, int64) int32
//go:linkname Fn4820 github.com/goccy/linuxwasm2go/p135.Fn4820
func Fn4820(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5343 github.com/goccy/linuxwasm2go/p60.Fn5343
func Fn5343(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn5425 github.com/goccy/linuxwasm2go/p81.Fn5425
func Fn5425(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn5436 github.com/goccy/linuxwasm2go/p60.Fn5436
func Fn5436(*base.Module, int64, int64, int64, int64, int32, int64) int64
//go:linkname Fn5785 github.com/goccy/linuxwasm2go/p75.Fn5785
func Fn5785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5790 github.com/goccy/linuxwasm2go/p135.Fn5790
func Fn5790(*base.Module, int64)
//go:linkname Fn5799 github.com/goccy/linuxwasm2go/p127.Fn5799
func Fn5799(*base.Module, int64)
//go:linkname Fn5813 github.com/goccy/linuxwasm2go/p138.Fn5813
func Fn5813(*base.Module, int64)
//go:linkname Fn5988 github.com/goccy/linuxwasm2go/p123.Fn5988
func Fn5988(*base.Module, int64) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p113.Fn5993
func Fn5993(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p62.Fn6110
func Fn6110(*base.Module, int64, int64, int64) int32
//go:linkname Fn6133 github.com/goccy/linuxwasm2go/p64.Fn6133
func Fn6133(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6441 github.com/goccy/linuxwasm2go/p110.Fn6441
func Fn6441(*base.Module, int64, int64)
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6539 github.com/goccy/linuxwasm2go/p132.Fn6539
func Fn6539(*base.Module, int64) int64
//go:linkname Fn6540 github.com/goccy/linuxwasm2go/p90.Fn6540
func Fn6540(*base.Module, int64)
//go:linkname Fn6548 github.com/goccy/linuxwasm2go/p62.Fn6548
func Fn6548(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn7063 github.com/goccy/linuxwasm2go/p105.Fn7063
func Fn7063(*base.Module, int64, int64, int64, int64)
//go:linkname Fn7108 github.com/goccy/linuxwasm2go/p51.Fn7108
func Fn7108(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7117 github.com/goccy/linuxwasm2go/p74.Fn7117
func Fn7117(*base.Module, int64, int64) int64
//go:linkname Fn7119 github.com/goccy/linuxwasm2go/p64.Fn7119
func Fn7119(*base.Module, int64, int64) int64
//go:linkname Fn7150 github.com/goccy/linuxwasm2go/p138.Fn7150
func Fn7150(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn7151 github.com/goccy/linuxwasm2go/p107.Fn7151
func Fn7151(*base.Module, int64, int64, int64, int64, int64, int64)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7233 github.com/goccy/linuxwasm2go/p133.Fn7233
func Fn7233(*base.Module, int64)
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p109.Fn7462
func Fn7462(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7464 github.com/goccy/linuxwasm2go/p117.Fn7464
func Fn7464(*base.Module, int64, int64, int32) int64
//go:linkname Fn7467 github.com/goccy/linuxwasm2go/p111.Fn7467
func Fn7467(*base.Module, int64, int64, int64) int32
//go:linkname Fn7468 github.com/goccy/linuxwasm2go/p104.Fn7468
func Fn7468(*base.Module, int64, int64, int64, int32)
//go:linkname Fn7487 github.com/goccy/linuxwasm2go/p117.Fn7487
func Fn7487(*base.Module, int64, int64, int32) int64
//go:linkname Fn7490 github.com/goccy/linuxwasm2go/p84.Fn7490
func Fn7490(*base.Module, int64, int64, int32)
//go:linkname Fn7535 github.com/goccy/linuxwasm2go/p133.Fn7535
func Fn7535(*base.Module, int64, int64)
//go:linkname Fn8007 github.com/goccy/linuxwasm2go/p135.Fn8007
func Fn8007(*base.Module, int64) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p134.Fn8022
func Fn8022(*base.Module, int64, int64)
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8257 github.com/goccy/linuxwasm2go/p94.Fn8257
func Fn8257(*base.Module, int64, int32)
//go:linkname Fn8258 github.com/goccy/linuxwasm2go/p89.Fn8258
func Fn8258(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8267 github.com/goccy/linuxwasm2go/p96.Fn8267
func Fn8267(*base.Module, int64)
//go:linkname Fn8268 github.com/goccy/linuxwasm2go/p92.Fn8268
func Fn8268(*base.Module, int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p135.Fn8299
func Fn8299(*base.Module, int32) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8313 github.com/goccy/linuxwasm2go/p109.Fn8313
func Fn8313(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8416 github.com/goccy/linuxwasm2go/p58.Fn8416
func Fn8416(*base.Module, int64, int64, int64) int64
//go:linkname Fn8437 github.com/goccy/linuxwasm2go/p126.Fn8437
func Fn8437(*base.Module, int64)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8743 github.com/goccy/linuxwasm2go/p100.Fn8743
func Fn8743(*base.Module, int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p100.Fn8744
func Fn8744(*base.Module, int64) int64
//go:linkname Fn8753 github.com/goccy/linuxwasm2go/p103.Fn8753
func Fn8753(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8790 github.com/goccy/linuxwasm2go/p13.Fn8790
func Fn8790(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn9062 github.com/goccy/linuxwasm2go/p129.Fn9062
func Fn9062(*base.Module, int64)
//go:linkname Fn9106 github.com/goccy/linuxwasm2go/p88.Fn9106
func Fn9106(*base.Module, int64) int64
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9413 github.com/goccy/linuxwasm2go/p112.Fn9413
func Fn9413(*base.Module, int64) int64
//go:linkname Fn9416 github.com/goccy/linuxwasm2go/p125.Fn9416
func Fn9416(*base.Module, int64)
//go:linkname Fn9417 github.com/goccy/linuxwasm2go/p106.Fn9417
func Fn9417(*base.Module, int64, int64) int64
//go:linkname Fn9426 github.com/goccy/linuxwasm2go/p45.Fn9426
func Fn9426(*base.Module, int64) int32
//go:linkname Fn9433 github.com/goccy/linuxwasm2go/p100.Fn9433
func Fn9433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9434 github.com/goccy/linuxwasm2go/p74.Fn9434
func Fn9434(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9435 github.com/goccy/linuxwasm2go/p83.Fn9435
func Fn9435(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9629 github.com/goccy/linuxwasm2go/p130.Fn9629
func Fn9629(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9635 github.com/goccy/linuxwasm2go/p132.Fn9635
func Fn9635(*base.Module, int64)
//go:linkname Fn9665 github.com/goccy/linuxwasm2go/p123.Fn9665
func Fn9665(*base.Module, int64, int64) int32
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn10050 github.com/goccy/linuxwasm2go/p136.Fn10050
func Fn10050(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10564 github.com/goccy/linuxwasm2go/p76.Fn10564
func Fn10564(*base.Module, int64, int64, int32) int32
//go:linkname Fn10725 github.com/goccy/linuxwasm2go/p134.Fn10725
func Fn10725(*base.Module, int64, int32) int64
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10835 github.com/goccy/linuxwasm2go/p127.Fn10835
func Fn10835(*base.Module, int64, int64) int32
//go:linkname Fn11446 github.com/goccy/linuxwasm2go/p68.Fn11446
func Fn11446(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn11640 github.com/goccy/linuxwasm2go/p96.Fn11640
func Fn11640(*base.Module, int64, int32) int32
//go:linkname Fn11644 github.com/goccy/linuxwasm2go/p121.Fn11644
func Fn11644(*base.Module, int64, int32)
//go:linkname Fn11695 github.com/goccy/linuxwasm2go/p125.Fn11695
func Fn11695(*base.Module, int64, int64, int32) int32
//go:linkname Fn11769 github.com/goccy/linuxwasm2go/p83.Fn11769
func Fn11769(*base.Module, int64, int64)
//go:linkname Fn11770 github.com/goccy/linuxwasm2go/p93.Fn11770
func Fn11770(*base.Module, int64, int64) int32
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12055 github.com/goccy/linuxwasm2go/p101.Fn12055
func Fn12055(*base.Module, int64, int64)
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12075 github.com/goccy/linuxwasm2go/p76.Fn12075
func Fn12075(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn12077 github.com/goccy/linuxwasm2go/p103.Fn12077
func Fn12077(*base.Module, int64, int64, int32)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12080 github.com/goccy/linuxwasm2go/p126.Fn12080
func Fn12080(*base.Module, int64, int32) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12088 github.com/goccy/linuxwasm2go/p130.Fn12088
func Fn12088(*base.Module, int64, int32) int64
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12135 github.com/goccy/linuxwasm2go/p117.Fn12135
func Fn12135(*base.Module, int64) int64
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12182 github.com/goccy/linuxwasm2go/p135.Fn12182
func Fn12182(*base.Module, int64)
//go:linkname Fn12229 github.com/goccy/linuxwasm2go/p134.Fn12229
func Fn12229(*base.Module, int64, int32) int64
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12435 github.com/goccy/linuxwasm2go/p74.Fn12435
func Fn12435(*base.Module, int64, int32)
//go:linkname Fn12510 github.com/goccy/linuxwasm2go/p109.Fn12510
func Fn12510(*base.Module, int64, int64) int64
//go:linkname Fn12511 github.com/goccy/linuxwasm2go/p58.Fn12511
func Fn12511(*base.Module, int64, int64, int32, int32, int32, int64, int64, int64, int64) int32
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn12786 github.com/goccy/linuxwasm2go/p136.Fn12786
func Fn12786(*base.Module, int64, int32, int64) int32
//go:linkname Fn12851 github.com/goccy/linuxwasm2go/p117.Fn12851
func Fn12851(*base.Module, int64, int64) int64
//go:linkname Fn12979 github.com/goccy/linuxwasm2go/p112.Fn12979
func Fn12979(*base.Module, int64, int64)
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p100.Fn13118
func Fn13118(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13177 github.com/goccy/linuxwasm2go/p74.Fn13177
func Fn13177(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13436 github.com/goccy/linuxwasm2go/p120.Fn13436
func Fn13436(*base.Module, int64, int64)
//go:linkname Fn13442 github.com/goccy/linuxwasm2go/p108.Fn13442
func Fn13442(*base.Module, int64, int64)
//go:linkname Fn13457 github.com/goccy/linuxwasm2go/p94.Fn13457
func Fn13457(*base.Module, int64)
//go:linkname Fn13471 github.com/goccy/linuxwasm2go/p87.Fn13471
func Fn13471(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13492 github.com/goccy/linuxwasm2go/p95.Fn13492
func Fn13492(*base.Module, int64, int64)
//go:linkname Fn13534 github.com/goccy/linuxwasm2go/p99.Fn13534
func Fn13534(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn13567 github.com/goccy/linuxwasm2go/p67.Fn13567
func Fn13567(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13954 github.com/goccy/linuxwasm2go/p102.Fn13954
func Fn13954(*base.Module, int64)
//go:linkname Fn14609 github.com/goccy/linuxwasm2go/p81.Fn14609
func Fn14609(*base.Module, int64)
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p101.Fn14634
func Fn14634(*base.Module, int64, int64, int32) int32
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14650 github.com/goccy/linuxwasm2go/p74.Fn14650
func Fn14650(*base.Module, int64, int64, int32) int32
//go:linkname Fn14748 github.com/goccy/linuxwasm2go/p99.Fn14748
func Fn14748(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14880 github.com/goccy/linuxwasm2go/p81.Fn14880
func Fn14880(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn15172 github.com/goccy/linuxwasm2go/p98.Fn15172
func Fn15172(*base.Module, int64, int64) int32
//go:linkname Fn15174 github.com/goccy/linuxwasm2go/p132.Fn15174
func Fn15174(*base.Module, int32, int64, int64, int64, int64, int64, int64)
//go:linkname Fn15180 github.com/goccy/linuxwasm2go/p88.Fn15180
func Fn15180(*base.Module, int64, int64, int64) int32
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15255 github.com/goccy/linuxwasm2go/p128.Fn15255
func Fn15255(*base.Module, int64, int64, int64)
//go:linkname Fn15863 github.com/goccy/linuxwasm2go/p128.Fn15863
func Fn15863(*base.Module, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15908 github.com/goccy/linuxwasm2go/p134.Fn15908
func Fn15908(*base.Module, int32, int64) int64
//go:linkname Fn15929 github.com/goccy/linuxwasm2go/p98.Fn15929
func Fn15929(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15960 github.com/goccy/linuxwasm2go/p118.Fn15960
func Fn15960(*base.Module, int64, int64) int32
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16104 github.com/goccy/linuxwasm2go/p128.Fn16104
func Fn16104(*base.Module, int64) int64
//go:linkname Fn16107 github.com/goccy/linuxwasm2go/p105.Fn16107
func Fn16107(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn16108 github.com/goccy/linuxwasm2go/p125.Fn16108
func Fn16108(*base.Module, int64) int32
//go:linkname Fn16113 github.com/goccy/linuxwasm2go/p128.Fn16113
func Fn16113(*base.Module, int64) int64
//go:linkname Fn16114 github.com/goccy/linuxwasm2go/p128.Fn16114
func Fn16114(*base.Module, int64, int64) int64
//go:linkname Fn16121 github.com/goccy/linuxwasm2go/p133.Fn16121
func Fn16121(*base.Module, int64)
//go:linkname Fn16124 github.com/goccy/linuxwasm2go/p52.Fn16124
func Fn16124(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn16220 github.com/goccy/linuxwasm2go/p84.Fn16220
func Fn16220(*base.Module, int64, int64, int32, int64, int32, int32, int32, int32) int64
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16358 github.com/goccy/linuxwasm2go/p114.Fn16358
func Fn16358(*base.Module, int64, int64)
//go:linkname Fn16359 github.com/goccy/linuxwasm2go/p127.Fn16359
func Fn16359(*base.Module, int64, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16418 github.com/goccy/linuxwasm2go/p112.Fn16418
func Fn16418(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
