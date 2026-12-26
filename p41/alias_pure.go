//go:build !(linux || darwin) || !arm64 && !amd64

package p41

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn223 github.com/goccy/linuxwasm2go/p137.Fn223
func Fn223(*base.Module, int64, int64) int64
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
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn428 github.com/goccy/linuxwasm2go/p133.Fn428
func Fn428(*base.Module, int32, int32)
//go:linkname Fn714 github.com/goccy/linuxwasm2go/p103.Fn714
func Fn714(*base.Module, int64, int32) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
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
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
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
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p78.Fn1675
func Fn1675(*base.Module, int32, int64)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p49.Fn1678
func Fn1678(*base.Module, int32, int64, int64) int32
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1834 github.com/goccy/linuxwasm2go/p92.Fn1834
func Fn1834(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn1852 github.com/goccy/linuxwasm2go/p102.Fn1852
func Fn1852(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1871 github.com/goccy/linuxwasm2go/p134.Fn1871
func Fn1871(*base.Module, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn2238 github.com/goccy/linuxwasm2go/p69.Fn2238
func Fn2238(*base.Module, int32, int32) int32
//go:linkname Fn2533 github.com/goccy/linuxwasm2go/p134.Fn2533
func Fn2533(*base.Module, int32) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p44.Fn2607
func Fn2607(*base.Module, int32, int32, int64) int64
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p126.Fn2741
func Fn2741(*base.Module, int64, int32) int32
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2879 github.com/goccy/linuxwasm2go/p114.Fn2879
func Fn2879(*base.Module, int64, int32, int32) int32
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p130.Fn3008
func Fn3008(*base.Module, int64, int32, int64)
//go:linkname Fn3129 github.com/goccy/linuxwasm2go/p126.Fn3129
func Fn3129(*base.Module, int64, int32, int32)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p69.Fn3171
func Fn3171(*base.Module, int64, int64)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3323 github.com/goccy/linuxwasm2go/p85.Fn3323
func Fn3323(*base.Module, int64, int64, int32)
//go:linkname Fn3324 github.com/goccy/linuxwasm2go/p120.Fn3324
func Fn3324(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p85.Fn3392
func Fn3392(*base.Module, int64, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p56.Fn3414
func Fn3414(*base.Module, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3416 github.com/goccy/linuxwasm2go/p56.Fn3416
func Fn3416(*base.Module, int64, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn3417 github.com/goccy/linuxwasm2go/p91.Fn3417
func Fn3417(*base.Module, int64, int32, int32, int32)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p87.Fn3505
func Fn3505(*base.Module, int64, int32, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3699 github.com/goccy/linuxwasm2go/p101.Fn3699
func Fn3699(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3761 github.com/goccy/linuxwasm2go/p111.Fn3761
func Fn3761(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p131.Fn4410
func Fn4410(*base.Module, int64)
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p134.Fn4417
func Fn4417(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p123.Fn4424
func Fn4424(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4495 github.com/goccy/linuxwasm2go/p137.Fn4495
func Fn4495(*base.Module, int32) int64
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5014 github.com/goccy/linuxwasm2go/p95.Fn5014
func Fn5014(*base.Module, int64) int32
//go:linkname Fn6920 github.com/goccy/linuxwasm2go/p101.Fn6920
func Fn6920(*base.Module, int64) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8885 github.com/goccy/linuxwasm2go/p92.Fn8885
func Fn8885(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn9031 github.com/goccy/linuxwasm2go/p105.Fn9031
func Fn9031(*base.Module, int64, int64, int64)
//go:linkname Fn9032 github.com/goccy/linuxwasm2go/p87.Fn9032
func Fn9032(*base.Module, int64)
//go:linkname Fn9632 github.com/goccy/linuxwasm2go/p133.Fn9632
func Fn9632(*base.Module, int64, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9711 github.com/goccy/linuxwasm2go/p110.Fn9711
func Fn9711(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn9713 github.com/goccy/linuxwasm2go/p113.Fn9713
func Fn9713(*base.Module, int64, int64, int64) int32
//go:linkname Fn9835 github.com/goccy/linuxwasm2go/p89.Fn9835
func Fn9835(*base.Module, int64, int32) int32
//go:linkname Fn9837 github.com/goccy/linuxwasm2go/p86.Fn9837
func Fn9837(*base.Module, int64, int64) int32
//go:linkname Fn9839 github.com/goccy/linuxwasm2go/p27.Fn9839
func Fn9839(*base.Module, int64)
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10156 github.com/goccy/linuxwasm2go/p46.Fn10156
func Fn10156(*base.Module, int64)
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p110.Fn10837
func Fn10837(*base.Module, int64) int32
//go:linkname Fn10840 github.com/goccy/linuxwasm2go/p112.Fn10840
func Fn10840(*base.Module, int64, int64) int32
//go:linkname Fn11010 github.com/goccy/linuxwasm2go/p118.Fn11010
func Fn11010(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12055 github.com/goccy/linuxwasm2go/p101.Fn12055
func Fn12055(*base.Module, int64, int64)
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12078 github.com/goccy/linuxwasm2go/p73.Fn12078
func Fn12078(*base.Module, int64, int32) int32
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12101 github.com/goccy/linuxwasm2go/p88.Fn12101
func Fn12101(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12139 github.com/goccy/linuxwasm2go/p117.Fn12139
func Fn12139(*base.Module, int64, int64, int32)
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16260 github.com/goccy/linuxwasm2go/p132.Fn16260
func Fn16260(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16353 github.com/goccy/linuxwasm2go/p82.Fn16353
func Fn16353(*base.Module, int64, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16415 github.com/goccy/linuxwasm2go/p23.Fn16415
func Fn16415(*base.Module, int64, int64, int32) int64
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16569 github.com/goccy/linuxwasm2go/p93.Fn16569
func Fn16569(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn16576 github.com/goccy/linuxwasm2go/p98.Fn16576
func Fn16576(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17745 github.com/goccy/linuxwasm2go/p86.Fn17745
func Fn17745(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17746 github.com/goccy/linuxwasm2go/p85.Fn17746
func Fn17746(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17747 github.com/goccy/linuxwasm2go/p87.Fn17747
func Fn17747(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17748 github.com/goccy/linuxwasm2go/p87.Fn17748
func Fn17748(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17751 github.com/goccy/linuxwasm2go/p87.Fn17751
func Fn17751(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17823 github.com/goccy/linuxwasm2go/p84.Fn17823
func Fn17823(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17824 github.com/goccy/linuxwasm2go/p49.Fn17824
func Fn17824(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn17849 github.com/goccy/linuxwasm2go/p30.Fn17849
func Fn17849(*base.Module, int64, int64, int32, int64, int32)
//go:linkname Fn17900 github.com/goccy/linuxwasm2go/p67.Fn17900
func Fn17900(*base.Module, int64, int32, int64, int64)
//go:linkname Fn17926 github.com/goccy/linuxwasm2go/p70.Fn17926
func Fn17926(*base.Module, int64)
