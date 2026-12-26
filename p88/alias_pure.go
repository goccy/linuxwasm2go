//go:build !(linux || darwin) || !arm64 && !amd64

package p88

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
//go:linkname Fn271 github.com/goccy/linuxwasm2go/p74.Fn271
func Fn271(*base.Module, int64, int64)
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p85.Fn272
func Fn272(*base.Module, int64, int64)
//go:linkname Fn280 github.com/goccy/linuxwasm2go/p99.Fn280
func Fn280(*base.Module, int64, int64) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn491 github.com/goccy/linuxwasm2go/p133.Fn491
func Fn491(*base.Module, int64)
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn734 github.com/goccy/linuxwasm2go/p100.Fn734
func Fn734(*base.Module, int64, int32, int64) int32
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p104.Fn810
func Fn810(*base.Module, int64, int32, int32) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p131.Fn921
func Fn921(*base.Module, int64, int32)
//go:linkname Fn925 github.com/goccy/linuxwasm2go/p127.Fn925
func Fn925(*base.Module, int64)
//go:linkname Fn958 github.com/goccy/linuxwasm2go/p133.Fn958
func Fn958(*base.Module, int64)
//go:linkname Fn959 github.com/goccy/linuxwasm2go/p133.Fn959
func Fn959(*base.Module, int64)
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1086 github.com/goccy/linuxwasm2go/p131.Fn1086
func Fn1086(*base.Module, int64, int64) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1189 github.com/goccy/linuxwasm2go/p45.Fn1189
func Fn1189(*base.Module, int64, int64, int32)
//go:linkname Fn1191 github.com/goccy/linuxwasm2go/p90.Fn1191
func Fn1191(*base.Module, int64)
//go:linkname Fn1199 github.com/goccy/linuxwasm2go/p89.Fn1199
func Fn1199(*base.Module, int64, int64, int32)
//go:linkname Fn1200 github.com/goccy/linuxwasm2go/p70.Fn1200
func Fn1200(*base.Module, int64, int64)
//go:linkname Fn1208 github.com/goccy/linuxwasm2go/p66.Fn1208
func Fn1208(*base.Module, int64, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1407 github.com/goccy/linuxwasm2go/p132.Fn1407
func Fn1407(*base.Module, int64, int64)
//go:linkname Fn1444 github.com/goccy/linuxwasm2go/p112.Fn1444
func Fn1444(*base.Module, int64, int32, int32)
//go:linkname Fn1450 github.com/goccy/linuxwasm2go/p135.Fn1450
func Fn1450(*base.Module, int64) int64
//go:linkname Fn1451 github.com/goccy/linuxwasm2go/p135.Fn1451
func Fn1451(*base.Module, int64, int64)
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
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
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
//go:linkname Fn1539 github.com/goccy/linuxwasm2go/p137.Fn1539
func Fn1539(*base.Module, int64) int64
//go:linkname Fn1542 github.com/goccy/linuxwasm2go/p137.Fn1542
func Fn1542(*base.Module, int64, int64)
//go:linkname Fn1551 github.com/goccy/linuxwasm2go/p86.Fn1551
func Fn1551(*base.Module, int64, int64, int64) int32
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p97.Fn1598
func Fn1598(*base.Module, int64)
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p102.Fn1742
func Fn1742(*base.Module, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1881 github.com/goccy/linuxwasm2go/p128.Fn1881
func Fn1881(*base.Module, int64, int64, int64)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p116.Fn1968
func Fn1968(*base.Module, int64)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2630 github.com/goccy/linuxwasm2go/p135.Fn2630
func Fn2630(*base.Module, int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p126.Fn2741
func Fn2741(*base.Module, int64, int32) int32
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2831 github.com/goccy/linuxwasm2go/p130.Fn2831
func Fn2831(*base.Module, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2840 github.com/goccy/linuxwasm2go/p98.Fn2840
func Fn2840(*base.Module, int32)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p98.Fn2853
func Fn2853(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2855 github.com/goccy/linuxwasm2go/p138.Fn2855
func Fn2855(*base.Module, int64, int64, int64) int64
//go:linkname Fn2875 github.com/goccy/linuxwasm2go/p86.Fn2875
func Fn2875(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p79.Fn2876
func Fn2876(*base.Module, int64) int32
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3158 github.com/goccy/linuxwasm2go/p100.Fn3158
func Fn3158(*base.Module, int64, int32, int64, int64, int64, int64, int32) int64
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p103.Fn3178
func Fn3178(*base.Module, int64, int64) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p96.Fn3231
func Fn3231(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3323 github.com/goccy/linuxwasm2go/p85.Fn3323
func Fn3323(*base.Module, int64, int64, int32)
//go:linkname Fn3324 github.com/goccy/linuxwasm2go/p120.Fn3324
func Fn3324(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3412 github.com/goccy/linuxwasm2go/p132.Fn3412
func Fn3412(*base.Module, int32) int32
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3495 github.com/goccy/linuxwasm2go/p96.Fn3495
func Fn3495(*base.Module, int64, int32, int32) int64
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
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3520 github.com/goccy/linuxwasm2go/p84.Fn3520
func Fn3520(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3731 github.com/goccy/linuxwasm2go/p92.Fn3731
func Fn3731(*base.Module, int64, int64, int64) int64
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3924 github.com/goccy/linuxwasm2go/p101.Fn3924
func Fn3924(*base.Module, int64, int64) int32
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p95.Fn3954
func Fn3954(*base.Module, int64, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4166 github.com/goccy/linuxwasm2go/p130.Fn4166
func Fn4166(*base.Module, int64) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4223 github.com/goccy/linuxwasm2go/p118.Fn4223
func Fn4223(*base.Module, int32, int64, int64) int64
//go:linkname Fn4224 github.com/goccy/linuxwasm2go/p22.Fn4224
func Fn4224(*base.Module, int64, int64, int32) int64
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4373 github.com/goccy/linuxwasm2go/p102.Fn4373
func Fn4373(*base.Module, int64) int64
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4409 github.com/goccy/linuxwasm2go/p125.Fn4409
func Fn4409(*base.Module, int64, int64)
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p131.Fn4410
func Fn4410(*base.Module, int64)
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4428 github.com/goccy/linuxwasm2go/p123.Fn4428
func Fn4428(*base.Module, int64) int64
//go:linkname Fn4430 github.com/goccy/linuxwasm2go/p130.Fn4430
func Fn4430(*base.Module, int64) int64
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4896 github.com/goccy/linuxwasm2go/p107.Fn4896
func Fn4896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5018 github.com/goccy/linuxwasm2go/p137.Fn5018
func Fn5018(*base.Module)
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p124.Fn5035
func Fn5035(*base.Module, int64, int32) int32
//go:linkname Fn5037 github.com/goccy/linuxwasm2go/p133.Fn5037
func Fn5037(*base.Module, int64) int32
//go:linkname Fn5058 github.com/goccy/linuxwasm2go/p102.Fn5058
func Fn5058(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5841 github.com/goccy/linuxwasm2go/p135.Fn5841
func Fn5841(*base.Module, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p91.Fn5955
func Fn5955(*base.Module, int64, int32, int64) int32
//go:linkname Fn5959 github.com/goccy/linuxwasm2go/p57.Fn5959
func Fn5959(*base.Module, int64, int32, int32) int64
//go:linkname Fn5963 github.com/goccy/linuxwasm2go/p129.Fn5963
func Fn5963(*base.Module, int64, int32, int64) int32
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6002 github.com/goccy/linuxwasm2go/p87.Fn6002
func Fn6002(*base.Module, int64, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn6043 github.com/goccy/linuxwasm2go/p97.Fn6043
func Fn6043(*base.Module, int64, int32, int32, int64, int32)
//go:linkname Fn6075 github.com/goccy/linuxwasm2go/p67.Fn6075
func Fn6075(*base.Module, int64, int32) int64
//go:linkname Fn6088 github.com/goccy/linuxwasm2go/p128.Fn6088
func Fn6088(*base.Module, int64) int32
//go:linkname Fn6090 github.com/goccy/linuxwasm2go/p118.Fn6090
func Fn6090(*base.Module, int64) int32
//go:linkname Fn6091 github.com/goccy/linuxwasm2go/p92.Fn6091
func Fn6091(*base.Module, int64, int64) int32
//go:linkname Fn6094 github.com/goccy/linuxwasm2go/p83.Fn6094
func Fn6094(*base.Module, int64, int64) int32
//go:linkname Fn6095 github.com/goccy/linuxwasm2go/p107.Fn6095
func Fn6095(*base.Module, int64, int64, int32) int32
//go:linkname Fn6096 github.com/goccy/linuxwasm2go/p101.Fn6096
func Fn6096(*base.Module, int64, int64, int32) int32
//go:linkname Fn6108 github.com/goccy/linuxwasm2go/p47.Fn6108
func Fn6108(*base.Module, int64) int32
//go:linkname Fn6123 github.com/goccy/linuxwasm2go/p66.Fn6123
func Fn6123(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p126.Fn6311
func Fn6311(*base.Module, int64, int32, int64) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6346 github.com/goccy/linuxwasm2go/p120.Fn6346
func Fn6346(*base.Module, int64, int32, int64) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p129.Fn6508
func Fn6508(*base.Module, int64) int32
//go:linkname Fn6633 github.com/goccy/linuxwasm2go/p100.Fn6633
func Fn6633(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6685 github.com/goccy/linuxwasm2go/p118.Fn6685
func Fn6685(*base.Module, int64, int64)
//go:linkname Fn6687 github.com/goccy/linuxwasm2go/p124.Fn6687
func Fn6687(*base.Module, int64, int64) int64
//go:linkname Fn6688 github.com/goccy/linuxwasm2go/p66.Fn6688
func Fn6688(*base.Module, int64, int64) int32
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p109.Fn7576
func Fn7576(*base.Module, int64, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p101.Fn8213
func Fn8213(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn8214 github.com/goccy/linuxwasm2go/p110.Fn8214
func Fn8214(*base.Module, int64)
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8265 github.com/goccy/linuxwasm2go/p102.Fn8265
func Fn8265(*base.Module, int64)
//go:linkname Fn8267 github.com/goccy/linuxwasm2go/p96.Fn8267
func Fn8267(*base.Module, int64)
//go:linkname Fn8311 github.com/goccy/linuxwasm2go/p21.Fn8311
func Fn8311(*base.Module, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8439 github.com/goccy/linuxwasm2go/p54.Fn8439
func Fn8439(*base.Module, int64, int32, int32) int32
//go:linkname Fn8440 github.com/goccy/linuxwasm2go/p77.Fn8440
func Fn8440(*base.Module, int64, int32)
//go:linkname Fn8443 github.com/goccy/linuxwasm2go/p110.Fn8443
func Fn8443(*base.Module, int64)
//go:linkname Fn8573 github.com/goccy/linuxwasm2go/p95.Fn8573
func Fn8573(*base.Module, int64, int32, int64, int64, int32, int64) int64
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p135.Fn8704
func Fn8704(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8713 github.com/goccy/linuxwasm2go/p137.Fn8713
func Fn8713(*base.Module, int32, int64, int64, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p122.Fn8722
func Fn8722(*base.Module, int64, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8764 github.com/goccy/linuxwasm2go/p133.Fn8764
func Fn8764(*base.Module, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8776 github.com/goccy/linuxwasm2go/p79.Fn8776
func Fn8776(*base.Module, int64, int64, int32) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8910 github.com/goccy/linuxwasm2go/p128.Fn8910
func Fn8910(*base.Module, int64, int64, int64) int64
//go:linkname Fn9023 github.com/goccy/linuxwasm2go/p99.Fn9023
func Fn9023(*base.Module, int64) int32
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p137.Fn9024
func Fn9024(*base.Module, int64)
//go:linkname Fn9062 github.com/goccy/linuxwasm2go/p129.Fn9062
func Fn9062(*base.Module, int64)
//go:linkname Fn9080 github.com/goccy/linuxwasm2go/p134.Fn9080
func Fn9080(*base.Module, int64, int32) int32
//go:linkname Fn9107 github.com/goccy/linuxwasm2go/p103.Fn9107
func Fn9107(*base.Module, int32, int64, int32) int32
//go:linkname Fn9124 github.com/goccy/linuxwasm2go/p137.Fn9124
func Fn9124(*base.Module, int64) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9466 github.com/goccy/linuxwasm2go/p128.Fn9466
func Fn9466(*base.Module, int64)
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p128.Fn9565
func Fn9565(*base.Module, int64)
//go:linkname Fn9566 github.com/goccy/linuxwasm2go/p78.Fn9566
func Fn9566(*base.Module, int64, int32, int64)
//go:linkname Fn9575 github.com/goccy/linuxwasm2go/p136.Fn9575
func Fn9575(*base.Module, int64, int32) int64
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9593 github.com/goccy/linuxwasm2go/p136.Fn9593
func Fn9593(*base.Module, int64, int32)
//go:linkname Fn9632 github.com/goccy/linuxwasm2go/p133.Fn9632
func Fn9632(*base.Module, int64, int64)
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9708 github.com/goccy/linuxwasm2go/p136.Fn9708
func Fn9708(*base.Module, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9778 github.com/goccy/linuxwasm2go/p112.Fn9778
func Fn9778(*base.Module, int64, int32) int32
//go:linkname Fn9789 github.com/goccy/linuxwasm2go/p106.Fn9789
func Fn9789(*base.Module, int64, int32) int32
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn9967 github.com/goccy/linuxwasm2go/p125.Fn9967
func Fn9967(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10252 github.com/goccy/linuxwasm2go/p136.Fn10252
func Fn10252(*base.Module, int64) int64
//go:linkname Fn10313 github.com/goccy/linuxwasm2go/p116.Fn10313
func Fn10313(*base.Module) int32
//go:linkname Fn10432 github.com/goccy/linuxwasm2go/p126.Fn10432
func Fn10432(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p93.Fn10439
func Fn10439(*base.Module, int64, int32, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10479 github.com/goccy/linuxwasm2go/p95.Fn10479
func Fn10479(*base.Module, int64, int32) int32
//go:linkname Fn10481 github.com/goccy/linuxwasm2go/p109.Fn10481
func Fn10481(*base.Module, int64)
//go:linkname Fn11919 github.com/goccy/linuxwasm2go/p71.Fn11919
func Fn11919(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn11926 github.com/goccy/linuxwasm2go/p91.Fn11926
func Fn11926(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn11963 github.com/goccy/linuxwasm2go/p137.Fn11963
func Fn11963(*base.Module, int64, int64) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12175 github.com/goccy/linuxwasm2go/p131.Fn12175
func Fn12175(*base.Module, int64, int32) int64
//go:linkname Fn12182 github.com/goccy/linuxwasm2go/p135.Fn12182
func Fn12182(*base.Module, int64)
//go:linkname Fn12253 github.com/goccy/linuxwasm2go/p47.Fn12253
func Fn12253(*base.Module, int64) int32
//go:linkname Fn12263 github.com/goccy/linuxwasm2go/p127.Fn12263
func Fn12263(*base.Module, int64) int32
//go:linkname Fn12264 github.com/goccy/linuxwasm2go/p79.Fn12264
func Fn12264(*base.Module, int64, int64, int64) int32
//go:linkname Fn12265 github.com/goccy/linuxwasm2go/p79.Fn12265
func Fn12265(*base.Module, int64, int32, int64) int32
//go:linkname Fn12301 github.com/goccy/linuxwasm2go/p103.Fn12301
func Fn12301(*base.Module, int64, int32)
//go:linkname Fn12416 github.com/goccy/linuxwasm2go/p112.Fn12416
func Fn12416(*base.Module, int64, int32) int64
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12777 github.com/goccy/linuxwasm2go/p121.Fn12777
func Fn12777(*base.Module, int64, int32) int32
//go:linkname Fn12778 github.com/goccy/linuxwasm2go/p91.Fn12778
func Fn12778(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12779 github.com/goccy/linuxwasm2go/p97.Fn12779
func Fn12779(*base.Module, int64) int64
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p100.Fn13118
func Fn13118(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13521 github.com/goccy/linuxwasm2go/p78.Fn13521
func Fn13521(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64, int64, int32) int32
//go:linkname Fn14028 github.com/goccy/linuxwasm2go/p104.Fn14028
func Fn14028(*base.Module, int64, int64, int64) int32
//go:linkname Fn14042 github.com/goccy/linuxwasm2go/p79.Fn14042
func Fn14042(*base.Module, int64, int64, int64, int64, int32, int32, int64, int32, int64, int32)
//go:linkname Fn14072 github.com/goccy/linuxwasm2go/p90.Fn14072
func Fn14072(*base.Module, int64, int64, int64) int32
//go:linkname Fn14104 github.com/goccy/linuxwasm2go/p100.Fn14104
func Fn14104(*base.Module, int64)
//go:linkname Fn14327 github.com/goccy/linuxwasm2go/p85.Fn14327
func Fn14327(*base.Module, int64, int64) int32
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p89.Fn14497
func Fn14497(*base.Module, int64, int64, int64) int32
//go:linkname Fn14534 github.com/goccy/linuxwasm2go/p137.Fn14534
func Fn14534(*base.Module, int64, int32)
//go:linkname Fn14555 github.com/goccy/linuxwasm2go/p115.Fn14555
func Fn14555(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14991 github.com/goccy/linuxwasm2go/p120.Fn14991
func Fn14991(*base.Module, int64, int64, int64) int32
//go:linkname Fn15034 github.com/goccy/linuxwasm2go/p83.Fn15034
func Fn15034(*base.Module, int64, int64, int32)
//go:linkname Fn15231 github.com/goccy/linuxwasm2go/p136.Fn15231
func Fn15231(*base.Module, int64, int32) int64
//go:linkname Fn15863 github.com/goccy/linuxwasm2go/p128.Fn15863
func Fn15863(*base.Module, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15908 github.com/goccy/linuxwasm2go/p134.Fn15908
func Fn15908(*base.Module, int32, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15960 github.com/goccy/linuxwasm2go/p118.Fn15960
func Fn15960(*base.Module, int64, int64) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16278 github.com/goccy/linuxwasm2go/p133.Fn16278
func Fn16278(*base.Module, int64)
//go:linkname Fn16279 github.com/goccy/linuxwasm2go/p122.Fn16279
func Fn16279(*base.Module, int64) int64
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16436 github.com/goccy/linuxwasm2go/p59.Fn16436
func Fn16436(*base.Module, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn16501 github.com/goccy/linuxwasm2go/p77.Fn16501
func Fn16501(*base.Module, int64, int64, int64) int64
//go:linkname Fn16578 github.com/goccy/linuxwasm2go/p71.Fn16578
func Fn16578(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn18038 github.com/goccy/linuxwasm2go/p43.Fn18038
func Fn18038(*base.Module, int64, int32)
