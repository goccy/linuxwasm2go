//go:build !(linux || darwin) || !arm64 && !amd64

package p44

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
//go:linkname Fn187 github.com/goccy/linuxwasm2go/p127.Fn187
func Fn187(*base.Module)
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p132.Fn222
func Fn222(*base.Module, int32)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn362 github.com/goccy/linuxwasm2go/p102.Fn362
func Fn362(*base.Module, int64)
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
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
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p137.Fn1078
func Fn1078(*base.Module, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1099 github.com/goccy/linuxwasm2go/p86.Fn1099
func Fn1099(*base.Module, int64)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1176 github.com/goccy/linuxwasm2go/p65.Fn1176
func Fn1176(*base.Module, int64, int64) int64
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p137.Fn1396
func Fn1396(*base.Module, int64) int64
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p135.Fn1397
func Fn1397(*base.Module, int64, int64)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p76.Fn1445
func Fn1445(*base.Module, int64, int32, int32, int32, int64, int32)
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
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
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1525 github.com/goccy/linuxwasm2go/p127.Fn1525
func Fn1525(*base.Module, int64) int32
//go:linkname Fn1526 github.com/goccy/linuxwasm2go/p118.Fn1526
func Fn1526(*base.Module, int64, int32, int32)
//go:linkname Fn1530 github.com/goccy/linuxwasm2go/p134.Fn1530
func Fn1530(*base.Module, int64)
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
//go:linkname Fn1538 github.com/goccy/linuxwasm2go/p137.Fn1538
func Fn1538(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1590 github.com/goccy/linuxwasm2go/p46.Fn1590
func Fn1590(*base.Module, int32, int32, int64, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1613 github.com/goccy/linuxwasm2go/p132.Fn1613
func Fn1613(*base.Module, int64, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1754 github.com/goccy/linuxwasm2go/p118.Fn1754
func Fn1754(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p73.Fn1763
func Fn1763(*base.Module)
//go:linkname Fn1764 github.com/goccy/linuxwasm2go/p99.Fn1764
func Fn1764(*base.Module)
//go:linkname Fn1765 github.com/goccy/linuxwasm2go/p128.Fn1765
func Fn1765(*base.Module, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1871 github.com/goccy/linuxwasm2go/p134.Fn1871
func Fn1871(*base.Module, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2631 github.com/goccy/linuxwasm2go/p108.Fn2631
func Fn2631(*base.Module, int32, int32) int64
//go:linkname Fn2632 github.com/goccy/linuxwasm2go/p135.Fn2632
func Fn2632(*base.Module, int64)
//go:linkname Fn2636 github.com/goccy/linuxwasm2go/p134.Fn2636
func Fn2636(*base.Module, int64)
//go:linkname Fn2690 github.com/goccy/linuxwasm2go/p132.Fn2690
func Fn2690(*base.Module, int64, int64, int64) int32
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2750 github.com/goccy/linuxwasm2go/p114.Fn2750
func Fn2750(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3079 github.com/goccy/linuxwasm2go/p30.Fn3079
func Fn3079(*base.Module, int32, int32) int64
//go:linkname Fn3083 github.com/goccy/linuxwasm2go/p65.Fn3083
func Fn3083(*base.Module, int64, int32, int32)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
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
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3723 github.com/goccy/linuxwasm2go/p110.Fn3723
func Fn3723(*base.Module, int64, int32, int32)
//go:linkname Fn3747 github.com/goccy/linuxwasm2go/p97.Fn3747
func Fn3747(*base.Module) int64
//go:linkname Fn3750 github.com/goccy/linuxwasm2go/p112.Fn3750
func Fn3750(*base.Module, int64, int32, int32) int32
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p113.Fn3753
func Fn3753(*base.Module, int64, int32)
//go:linkname Fn3756 github.com/goccy/linuxwasm2go/p101.Fn3756
func Fn3756(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3757 github.com/goccy/linuxwasm2go/p129.Fn3757
func Fn3757(*base.Module, int64, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4386 github.com/goccy/linuxwasm2go/p51.Fn4386
func Fn4386(*base.Module, int64, int64, int32)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4849 github.com/goccy/linuxwasm2go/p131.Fn4849
func Fn4849(*base.Module, int64, int64) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4995 github.com/goccy/linuxwasm2go/p82.Fn4995
func Fn4995(*base.Module, int64) int32
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5008 github.com/goccy/linuxwasm2go/p136.Fn5008
func Fn5008(*base.Module, int64)
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5077 github.com/goccy/linuxwasm2go/p136.Fn5077
func Fn5077(*base.Module, int64)
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p99.Fn5081
func Fn5081(*base.Module, int64)
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p83.Fn5083
func Fn5083(*base.Module, int64)
//go:linkname Fn5087 github.com/goccy/linuxwasm2go/p131.Fn5087
func Fn5087(*base.Module, int64)
//go:linkname Fn5091 github.com/goccy/linuxwasm2go/p64.Fn5091
func Fn5091(*base.Module, int64, int64, int32) int32
//go:linkname Fn5092 github.com/goccy/linuxwasm2go/p129.Fn5092
func Fn5092(*base.Module, int64) int64
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p95.Fn5094
func Fn5094(*base.Module, int64, int32)
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p128.Fn5352
func Fn5352(*base.Module, int64, int64)
//go:linkname Fn5357 github.com/goccy/linuxwasm2go/p126.Fn5357
func Fn5357(*base.Module, int64, int32, int64) int64
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p123.Fn5957
func Fn5957(*base.Module, int64, int32, int64) int64
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p132.Fn5958
func Fn5958(*base.Module, int64, int32) int64
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5995 github.com/goccy/linuxwasm2go/p82.Fn5995
func Fn5995(*base.Module, int32, int64, int32, int64, int64, int64)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6075 github.com/goccy/linuxwasm2go/p67.Fn6075
func Fn6075(*base.Module, int64, int32) int64
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6108 github.com/goccy/linuxwasm2go/p47.Fn6108
func Fn6108(*base.Module, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6200 github.com/goccy/linuxwasm2go/p81.Fn6200
func Fn6200(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn6210 github.com/goccy/linuxwasm2go/p54.Fn6210
func Fn6210(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6211 github.com/goccy/linuxwasm2go/p74.Fn6211
func Fn6211(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn6314 github.com/goccy/linuxwasm2go/p130.Fn6314
func Fn6314(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6339 github.com/goccy/linuxwasm2go/p85.Fn6339
func Fn6339(*base.Module, int64, int32, int64, int32, int64, int64, int64, int64)
//go:linkname Fn6342 github.com/goccy/linuxwasm2go/p71.Fn6342
func Fn6342(*base.Module, int64)
//go:linkname Fn6346 github.com/goccy/linuxwasm2go/p120.Fn6346
func Fn6346(*base.Module, int64, int32, int64) int32
//go:linkname Fn6400 github.com/goccy/linuxwasm2go/p84.Fn6400
func Fn6400(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn6403 github.com/goccy/linuxwasm2go/p93.Fn6403
func Fn6403(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6421 github.com/goccy/linuxwasm2go/p93.Fn6421
func Fn6421(*base.Module, int64, int64, int64, int32)
//go:linkname Fn6424 github.com/goccy/linuxwasm2go/p66.Fn6424
func Fn6424(*base.Module, int64, int64, int64, int64, int32, int32, int32)
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p85.Fn6453
func Fn6453(*base.Module, int64, int64) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6473 github.com/goccy/linuxwasm2go/p49.Fn6473
func Fn6473(*base.Module, int64, int64) int32
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6476 github.com/goccy/linuxwasm2go/p103.Fn6476
func Fn6476(*base.Module, int64)
//go:linkname Fn6477 github.com/goccy/linuxwasm2go/p123.Fn6477
func Fn6477(*base.Module, int64, int32, int32) int32
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p124.Fn6507
func Fn6507(*base.Module, int64, int32)
//go:linkname Fn6516 github.com/goccy/linuxwasm2go/p89.Fn6516
func Fn6516(*base.Module, int64, int32)
//go:linkname Fn6776 github.com/goccy/linuxwasm2go/p78.Fn6776
func Fn6776(*base.Module, int64, int64, int64) int64
//go:linkname Fn6806 github.com/goccy/linuxwasm2go/p113.Fn6806
func Fn6806(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6807 github.com/goccy/linuxwasm2go/p97.Fn6807
func Fn6807(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn6809 github.com/goccy/linuxwasm2go/p98.Fn6809
func Fn6809(*base.Module, int64, int64) int32
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p102.Fn6830
func Fn6830(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6831 github.com/goccy/linuxwasm2go/p120.Fn6831
func Fn6831(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn6842 github.com/goccy/linuxwasm2go/p89.Fn6842
func Fn6842(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6850 github.com/goccy/linuxwasm2go/p128.Fn6850
func Fn6850(*base.Module, int64, int32, int32) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7970 github.com/goccy/linuxwasm2go/p135.Fn7970
func Fn7970(*base.Module, int64, int64, int32) int32
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p129.Fn8247
func Fn8247(*base.Module, int64, int64) int64
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8320 github.com/goccy/linuxwasm2go/p133.Fn8320
func Fn8320(*base.Module, int64)
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p137.Fn8321
func Fn8321(*base.Module, int64)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8763 github.com/goccy/linuxwasm2go/p126.Fn8763
func Fn8763(*base.Module, int64, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8829 github.com/goccy/linuxwasm2go/p114.Fn8829
func Fn8829(*base.Module, int64, int64, int64) int32
//go:linkname Fn8832 github.com/goccy/linuxwasm2go/p89.Fn8832
func Fn8832(*base.Module, int64, int64)
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p85.Fn8838
func Fn8838(*base.Module, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9376 github.com/goccy/linuxwasm2go/p104.Fn9376
func Fn9376(*base.Module) int64
//go:linkname Fn10712 github.com/goccy/linuxwasm2go/p103.Fn10712
func Fn10712(*base.Module, int64, int64) int64
//go:linkname Fn10714 github.com/goccy/linuxwasm2go/p96.Fn10714
func Fn10714(*base.Module, int64, int64) int32
//go:linkname Fn10715 github.com/goccy/linuxwasm2go/p95.Fn10715
func Fn10715(*base.Module, int64, int64, int64, int32)
//go:linkname Fn10716 github.com/goccy/linuxwasm2go/p97.Fn10716
func Fn10716(*base.Module, int64, int64)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn11994 github.com/goccy/linuxwasm2go/p102.Fn11994
func Fn11994(*base.Module, int64, int64)
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p99.Fn12001
func Fn12001(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn12005 github.com/goccy/linuxwasm2go/p135.Fn12005
func Fn12005(*base.Module, int64, int64) int32
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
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
//go:linkname Fn12075 github.com/goccy/linuxwasm2go/p76.Fn12075
func Fn12075(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn12077 github.com/goccy/linuxwasm2go/p103.Fn12077
func Fn12077(*base.Module, int64, int64, int32)
//go:linkname Fn12078 github.com/goccy/linuxwasm2go/p73.Fn12078
func Fn12078(*base.Module, int64, int32) int32
//go:linkname Fn12101 github.com/goccy/linuxwasm2go/p88.Fn12101
func Fn12101(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12122 github.com/goccy/linuxwasm2go/p107.Fn12122
func Fn12122(*base.Module, int64, int64) int32
//go:linkname Fn12137 github.com/goccy/linuxwasm2go/p85.Fn12137
func Fn12137(*base.Module, int64, int64, int64) int64
//go:linkname Fn12151 github.com/goccy/linuxwasm2go/p122.Fn12151
func Fn12151(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12282 github.com/goccy/linuxwasm2go/p99.Fn12282
func Fn12282(*base.Module, int64) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12573 github.com/goccy/linuxwasm2go/p67.Fn12573
func Fn12573(*base.Module, int64, int64) int64
//go:linkname Fn12576 github.com/goccy/linuxwasm2go/p136.Fn12576
func Fn12576(*base.Module, int64)
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14033 github.com/goccy/linuxwasm2go/p95.Fn14033
func Fn14033(*base.Module, int64, int64)
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p101.Fn14101
func Fn14101(*base.Module, int64, int64, int32) int32
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p114.Fn14105
func Fn14105(*base.Module, int64, int64, int64)
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p85.Fn14140
func Fn14140(*base.Module, int64)
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p119.Fn14151
func Fn14151(*base.Module, int64)
//go:linkname Fn14166 github.com/goccy/linuxwasm2go/p73.Fn14166
func Fn14166(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn14169 github.com/goccy/linuxwasm2go/p77.Fn14169
func Fn14169(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn14257 github.com/goccy/linuxwasm2go/p114.Fn14257
func Fn14257(*base.Module, int64, int64) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p136.Fn14601
func Fn14601(*base.Module, int64, int32) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15322 github.com/goccy/linuxwasm2go/p102.Fn15322
func Fn15322(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p101.Fn15778
func Fn15778(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p86.Fn15871
func Fn15871(*base.Module, int64, int32) int32
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16599 github.com/goccy/linuxwasm2go/p64.Fn16599
func Fn16599(*base.Module, int64, int64, int64, int32, int32, int32, int64, int32)
//go:linkname Fn16600 github.com/goccy/linuxwasm2go/p78.Fn16600
func Fn16600(*base.Module, int64, int64, int64, int32, int32, int64, int32)
//go:linkname Fn16612 github.com/goccy/linuxwasm2go/p103.Fn16612
func Fn16612(*base.Module, int64, int64, int32, int64)
//go:linkname Fn16615 github.com/goccy/linuxwasm2go/p104.Fn16615
func Fn16615(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16616 github.com/goccy/linuxwasm2go/p84.Fn16616
func Fn16616(*base.Module, int64, int64, int64, int32)
//go:linkname Fn18051 github.com/goccy/linuxwasm2go/p51.Fn18051
func Fn18051(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18074 github.com/goccy/linuxwasm2go/p46.Fn18074
func Fn18074(*base.Module, int64, int64, int64, int64)
//go:linkname Fn18136 github.com/goccy/linuxwasm2go/p90.Fn18136
func Fn18136(*base.Module, int64, int32, int32, int32, int32, int64)
//go:linkname Fn18137 github.com/goccy/linuxwasm2go/p95.Fn18137
func Fn18137(*base.Module, int64, int32, int64)
//go:linkname Fn18157 github.com/goccy/linuxwasm2go/p56.Fn18157
func Fn18157(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18158 github.com/goccy/linuxwasm2go/p70.Fn18158
func Fn18158(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18160 github.com/goccy/linuxwasm2go/p75.Fn18160
func Fn18160(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18167 github.com/goccy/linuxwasm2go/p135.Fn18167
func Fn18167(*base.Module, int64, int64, int64, int32)
