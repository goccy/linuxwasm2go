//go:build !(linux || darwin) || !arm64 && !amd64

package p15

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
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
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p91.Fn322
func Fn322(*base.Module, int64, int64) int32
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p137.Fn350
func Fn350(*base.Module, int64) int64
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn363 github.com/goccy/linuxwasm2go/p109.Fn363
func Fn363(*base.Module, int64, int64)
//go:linkname Fn374 github.com/goccy/linuxwasm2go/p96.Fn374
func Fn374(*base.Module, int64)
//go:linkname Fn379 github.com/goccy/linuxwasm2go/p80.Fn379
func Fn379(*base.Module, int64, int64) int64
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn388 github.com/goccy/linuxwasm2go/p123.Fn388
func Fn388(*base.Module, int64)
//go:linkname Fn394 github.com/goccy/linuxwasm2go/p136.Fn394
func Fn394(*base.Module, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn531 github.com/goccy/linuxwasm2go/p137.Fn531
func Fn531(*base.Module, int64, int32) int32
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
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn838 github.com/goccy/linuxwasm2go/p92.Fn838
func Fn838(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn941 github.com/goccy/linuxwasm2go/p111.Fn941
func Fn941(*base.Module, int64)
//go:linkname Fn944 github.com/goccy/linuxwasm2go/p35.Fn944
func Fn944(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn958 github.com/goccy/linuxwasm2go/p133.Fn958
func Fn958(*base.Module, int64)
//go:linkname Fn959 github.com/goccy/linuxwasm2go/p133.Fn959
func Fn959(*base.Module, int64)
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1064 github.com/goccy/linuxwasm2go/p126.Fn1064
func Fn1064(*base.Module, int64, int32)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1284 github.com/goccy/linuxwasm2go/p105.Fn1284
func Fn1284(*base.Module, int64, int64)
//go:linkname Fn1330 github.com/goccy/linuxwasm2go/p131.Fn1330
func Fn1330(*base.Module, int64)
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p133.Fn1402
func Fn1402(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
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
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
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
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2212 github.com/goccy/linuxwasm2go/p132.Fn2212
func Fn2212(*base.Module, int64)
//go:linkname Fn2238 github.com/goccy/linuxwasm2go/p69.Fn2238
func Fn2238(*base.Module, int32, int32) int32
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2350 github.com/goccy/linuxwasm2go/p51.Fn2350
func Fn2350(*base.Module, int64, int64) int64
//go:linkname Fn2352 github.com/goccy/linuxwasm2go/p96.Fn2352
func Fn2352(*base.Module, int64, int64, int64, int32)
//go:linkname Fn2377 github.com/goccy/linuxwasm2go/p98.Fn2377
func Fn2377(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2378 github.com/goccy/linuxwasm2go/p111.Fn2378
func Fn2378(*base.Module, int64)
//go:linkname Fn2549 github.com/goccy/linuxwasm2go/p63.Fn2549
func Fn2549(*base.Module, int64) int32
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3011 github.com/goccy/linuxwasm2go/p128.Fn3011
func Fn3011(*base.Module, int64, int32, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3147 github.com/goccy/linuxwasm2go/p119.Fn3147
func Fn3147(*base.Module, int64, int64)
//go:linkname Fn3198 github.com/goccy/linuxwasm2go/p96.Fn3198
func Fn3198(*base.Module, int64, int64)
//go:linkname Fn3201 github.com/goccy/linuxwasm2go/p70.Fn3201
func Fn3201(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p100.Fn3203
func Fn3203(*base.Module, int64, int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p100.Fn3204
func Fn3204(*base.Module, int64, int64) int32
//go:linkname Fn3207 github.com/goccy/linuxwasm2go/p130.Fn3207
func Fn3207(*base.Module, int64, int64)
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p123.Fn3275
func Fn3275(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3288 github.com/goccy/linuxwasm2go/p128.Fn3288
func Fn3288(*base.Module, int64, int64)
//go:linkname Fn3289 github.com/goccy/linuxwasm2go/p131.Fn3289
func Fn3289(*base.Module, int64)
//go:linkname Fn3333 github.com/goccy/linuxwasm2go/p99.Fn3333
func Fn3333(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p128.Fn3363
func Fn3363(*base.Module, int64, int64) int32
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
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3493 github.com/goccy/linuxwasm2go/p114.Fn3493
func Fn3493(*base.Module, int64, int64)
//go:linkname Fn3495 github.com/goccy/linuxwasm2go/p96.Fn3495
func Fn3495(*base.Module, int64, int32, int32) int64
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
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3635 github.com/goccy/linuxwasm2go/p105.Fn3635
func Fn3635(*base.Module, int64) int64
//go:linkname Fn3643 github.com/goccy/linuxwasm2go/p87.Fn3643
func Fn3643(*base.Module, int64, int64, int32) int32
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3727 github.com/goccy/linuxwasm2go/p118.Fn3727
func Fn3727(*base.Module, int64) int64
//go:linkname Fn3758 github.com/goccy/linuxwasm2go/p68.Fn3758
func Fn3758(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3778 github.com/goccy/linuxwasm2go/p129.Fn3778
func Fn3778(*base.Module, int64, int64, int32) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3855 github.com/goccy/linuxwasm2go/p79.Fn3855
func Fn3855(*base.Module, int64, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4482 github.com/goccy/linuxwasm2go/p78.Fn4482
func Fn4482(*base.Module, int64, int64) int64
//go:linkname Fn4484 github.com/goccy/linuxwasm2go/p125.Fn4484
func Fn4484(*base.Module, int64)
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4869 github.com/goccy/linuxwasm2go/p127.Fn4869
func Fn4869(*base.Module, int64)
//go:linkname Fn4936 github.com/goccy/linuxwasm2go/p127.Fn4936
func Fn4936(*base.Module, int64, int32) int64
//go:linkname Fn5778 github.com/goccy/linuxwasm2go/p102.Fn5778
func Fn5778(*base.Module, int64, int64) int64
//go:linkname Fn5793 github.com/goccy/linuxwasm2go/p136.Fn5793
func Fn5793(*base.Module, int64) int64
//go:linkname Fn7729 github.com/goccy/linuxwasm2go/p63.Fn7729
func Fn7729(*base.Module, int64)
//go:linkname Fn7853 github.com/goccy/linuxwasm2go/p135.Fn7853
func Fn7853(*base.Module, int64, int32, int32, int64, int32, int64, int64) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p108.Fn7964
func Fn7964(*base.Module, int64, int64) int32
//go:linkname Fn7997 github.com/goccy/linuxwasm2go/p135.Fn7997
func Fn7997(*base.Module, int64, int64, int32) int32
//go:linkname Fn8000 github.com/goccy/linuxwasm2go/p135.Fn8000
func Fn8000(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8762 github.com/goccy/linuxwasm2go/p133.Fn8762
func Fn8762(*base.Module, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10034 github.com/goccy/linuxwasm2go/p122.Fn10034
func Fn10034(*base.Module, int64) int32
//go:linkname Fn10041 github.com/goccy/linuxwasm2go/p138.Fn10041
func Fn10041(*base.Module, int64, int64)
//go:linkname Fn10054 github.com/goccy/linuxwasm2go/p129.Fn10054
func Fn10054(*base.Module, int64, int64) int32
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p137.Fn10063
func Fn10063(*base.Module, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10142 github.com/goccy/linuxwasm2go/p28.Fn10142
func Fn10142(*base.Module, int64) int32
//go:linkname Fn10156 github.com/goccy/linuxwasm2go/p46.Fn10156
func Fn10156(*base.Module, int64)
//go:linkname Fn10725 github.com/goccy/linuxwasm2go/p134.Fn10725
func Fn10725(*base.Module, int64, int32) int64
//go:linkname Fn10753 github.com/goccy/linuxwasm2go/p52.Fn10753
func Fn10753(*base.Module, int64) int32
//go:linkname Fn10784 github.com/goccy/linuxwasm2go/p133.Fn10784
func Fn10784(*base.Module, int64, int32) int32
//go:linkname Fn10787 github.com/goccy/linuxwasm2go/p88.Fn10787
func Fn10787(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn10789 github.com/goccy/linuxwasm2go/p131.Fn10789
func Fn10789(*base.Module, int64, int64)
//go:linkname Fn10790 github.com/goccy/linuxwasm2go/p119.Fn10790
func Fn10790(*base.Module, int64, int64, int32) int32
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10808 github.com/goccy/linuxwasm2go/p106.Fn10808
func Fn10808(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10817 github.com/goccy/linuxwasm2go/p134.Fn10817
func Fn10817(*base.Module, int64, int32) int64
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p101.Fn10824
func Fn10824(*base.Module, int64, int32)
//go:linkname Fn10827 github.com/goccy/linuxwasm2go/p72.Fn10827
func Fn10827(*base.Module, int64, int32, int32) int32
//go:linkname Fn10830 github.com/goccy/linuxwasm2go/p57.Fn10830
func Fn10830(*base.Module, int64, int32) int32
//go:linkname Fn10835 github.com/goccy/linuxwasm2go/p127.Fn10835
func Fn10835(*base.Module, int64, int64) int32
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p110.Fn10837
func Fn10837(*base.Module, int64) int32
//go:linkname Fn10942 github.com/goccy/linuxwasm2go/p82.Fn10942
func Fn10942(*base.Module, int64, int64) int32
//go:linkname Fn10944 github.com/goccy/linuxwasm2go/p81.Fn10944
func Fn10944(*base.Module, int64, int64) int32
//go:linkname Fn10946 github.com/goccy/linuxwasm2go/p104.Fn10946
func Fn10946(*base.Module, int64, int64)
//go:linkname Fn10949 github.com/goccy/linuxwasm2go/p77.Fn10949
func Fn10949(*base.Module, int64, int64) int32
//go:linkname Fn10950 github.com/goccy/linuxwasm2go/p73.Fn10950
func Fn10950(*base.Module, int64, int64) int32
//go:linkname Fn10952 github.com/goccy/linuxwasm2go/p43.Fn10952
func Fn10952(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn10953 github.com/goccy/linuxwasm2go/p107.Fn10953
func Fn10953(*base.Module, int64, int64) int32
//go:linkname Fn10954 github.com/goccy/linuxwasm2go/p87.Fn10954
func Fn10954(*base.Module, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16314 github.com/goccy/linuxwasm2go/p126.Fn16314
func Fn16314(*base.Module, int64, int32) int32
//go:linkname Fn16316 github.com/goccy/linuxwasm2go/p92.Fn16316
func Fn16316(*base.Module, int64, int64)
//go:linkname Fn16317 github.com/goccy/linuxwasm2go/p26.Fn16317
func Fn16317(*base.Module, int64)
//go:linkname Fn16322 github.com/goccy/linuxwasm2go/p99.Fn16322
func Fn16322(*base.Module, int64) int32
//go:linkname Fn16324 github.com/goccy/linuxwasm2go/p68.Fn16324
func Fn16324(*base.Module, int64) int32
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16351 github.com/goccy/linuxwasm2go/p81.Fn16351
func Fn16351(*base.Module, int64, int32)
//go:linkname Fn16362 github.com/goccy/linuxwasm2go/p118.Fn16362
func Fn16362(*base.Module, int64, int64, int64, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16375 github.com/goccy/linuxwasm2go/p100.Fn16375
func Fn16375(*base.Module, int64, int64, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17840 github.com/goccy/linuxwasm2go/p66.Fn17840
func Fn17840(*base.Module, int64, int32, int32)
//go:linkname Fn17907 github.com/goccy/linuxwasm2go/p101.Fn17907
func Fn17907(*base.Module, int64, int32, int32)
