//go:build !(linux || darwin) || !arm64 && !amd64

package p55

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
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p136.Fn265
func Fn265(*base.Module, int64)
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
//go:linkname Fn533 github.com/goccy/linuxwasm2go/p131.Fn533
func Fn533(*base.Module, int64, int32) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p134.Fn760
func Fn760(*base.Module, int64)
//go:linkname Fn843 github.com/goccy/linuxwasm2go/p21.Fn843
func Fn843(*base.Module, int64) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p132.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p137.Fn1396
func Fn1396(*base.Module, int64) int64
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p135.Fn1397
func Fn1397(*base.Module, int64, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1498 github.com/goccy/linuxwasm2go/p137.Fn1498
func Fn1498(*base.Module, int64) int32
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1523 github.com/goccy/linuxwasm2go/p122.Fn1523
func Fn1523(*base.Module, int64)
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
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1877 github.com/goccy/linuxwasm2go/p135.Fn1877
func Fn1877(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2713 github.com/goccy/linuxwasm2go/p138.Fn2713
func Fn2713(*base.Module, int64)
//go:linkname Fn2718 github.com/goccy/linuxwasm2go/p138.Fn2718
func Fn2718(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn2791 github.com/goccy/linuxwasm2go/p84.Fn2791
func Fn2791(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2802 github.com/goccy/linuxwasm2go/p99.Fn2802
func Fn2802(*base.Module, int64, int32)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p103.Fn2857
func Fn2857(*base.Module, int64, int64, int64) int32
//go:linkname Fn2889 github.com/goccy/linuxwasm2go/p93.Fn2889
func Fn2889(*base.Module, int32) int64
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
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
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p101.Fn4073
func Fn4073(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4074 github.com/goccy/linuxwasm2go/p137.Fn4074
func Fn4074(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4430 github.com/goccy/linuxwasm2go/p130.Fn4430
func Fn4430(*base.Module, int64) int64
//go:linkname Fn4433 github.com/goccy/linuxwasm2go/p121.Fn4433
func Fn4433(*base.Module, int64, int64)
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4461 github.com/goccy/linuxwasm2go/p93.Fn4461
func Fn4461(*base.Module, int64, int64, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4740 github.com/goccy/linuxwasm2go/p125.Fn4740
func Fn4740(*base.Module, int64, int32) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4778 github.com/goccy/linuxwasm2go/p136.Fn4778
func Fn4778(*base.Module, int64, int32) int32
//go:linkname Fn4821 github.com/goccy/linuxwasm2go/p134.Fn4821
func Fn4821(*base.Module, int64, int32) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4998 github.com/goccy/linuxwasm2go/p44.Fn4998
func Fn4998(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5000 github.com/goccy/linuxwasm2go/p123.Fn5000
func Fn5000(*base.Module, int64, int64)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5009 github.com/goccy/linuxwasm2go/p128.Fn5009
func Fn5009(*base.Module, int64)
//go:linkname Fn5014 github.com/goccy/linuxwasm2go/p95.Fn5014
func Fn5014(*base.Module, int64) int32
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5033 github.com/goccy/linuxwasm2go/p66.Fn5033
func Fn5033(*base.Module, int64, int64, int64) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p124.Fn5035
func Fn5035(*base.Module, int64, int32) int32
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p138.Fn5036
func Fn5036(*base.Module, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p134.Fn5954
func Fn5954(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6226 github.com/goccy/linuxwasm2go/p64.Fn6226
func Fn6226(*base.Module, int64, int64) int32
//go:linkname Fn6632 github.com/goccy/linuxwasm2go/p86.Fn6632
func Fn6632(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6633 github.com/goccy/linuxwasm2go/p100.Fn6633
func Fn6633(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6649 github.com/goccy/linuxwasm2go/p118.Fn6649
func Fn6649(*base.Module, int64, int64, int32) int32
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p134.Fn6717
func Fn6717(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6721 github.com/goccy/linuxwasm2go/p122.Fn6721
func Fn6721(*base.Module, int64, int64, int32)
//go:linkname Fn6741 github.com/goccy/linuxwasm2go/p40.Fn6741
func Fn6741(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn6806 github.com/goccy/linuxwasm2go/p113.Fn6806
func Fn6806(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6807 github.com/goccy/linuxwasm2go/p97.Fn6807
func Fn6807(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p102.Fn6830
func Fn6830(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6831 github.com/goccy/linuxwasm2go/p120.Fn6831
func Fn6831(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p101.Fn6841
func Fn6841(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn7110 github.com/goccy/linuxwasm2go/p91.Fn7110
func Fn7110(*base.Module, int64)
//go:linkname Fn7148 github.com/goccy/linuxwasm2go/p84.Fn7148
func Fn7148(*base.Module, int64, int64, int64, int64, int32, int64)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7965 github.com/goccy/linuxwasm2go/p135.Fn7965
func Fn7965(*base.Module, int64)
//go:linkname Fn8035 github.com/goccy/linuxwasm2go/p136.Fn8035
func Fn8035(*base.Module, int64, int64)
//go:linkname Fn8190 github.com/goccy/linuxwasm2go/p137.Fn8190
func Fn8190(*base.Module, int64)
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p114.Fn8192
func Fn8192(*base.Module, int64, int64, int64) int32
//go:linkname Fn8194 github.com/goccy/linuxwasm2go/p132.Fn8194
func Fn8194(*base.Module, int64, int64)
//go:linkname Fn8196 github.com/goccy/linuxwasm2go/p137.Fn8196
func Fn8196(*base.Module, int64) int32
//go:linkname Fn8204 github.com/goccy/linuxwasm2go/p135.Fn8204
func Fn8204(*base.Module, int64, int64)
//go:linkname Fn8212 github.com/goccy/linuxwasm2go/p137.Fn8212
func Fn8212(*base.Module, int64) int32
//go:linkname Fn8216 github.com/goccy/linuxwasm2go/p131.Fn8216
func Fn8216(*base.Module, int64, int32)
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p111.Fn8254
func Fn8254(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8401 github.com/goccy/linuxwasm2go/p58.Fn8401
func Fn8401(*base.Module, int64) int32
//go:linkname Fn8402 github.com/goccy/linuxwasm2go/p129.Fn8402
func Fn8402(*base.Module, int64, int64) int32
//go:linkname Fn8430 github.com/goccy/linuxwasm2go/p123.Fn8430
func Fn8430(*base.Module, int64, int32)
//go:linkname Fn8432 github.com/goccy/linuxwasm2go/p131.Fn8432
func Fn8432(*base.Module, int64)
//go:linkname Fn8433 github.com/goccy/linuxwasm2go/p134.Fn8433
func Fn8433(*base.Module, int64)
//go:linkname Fn8434 github.com/goccy/linuxwasm2go/p132.Fn8434
func Fn8434(*base.Module, int64)
//go:linkname Fn8546 github.com/goccy/linuxwasm2go/p137.Fn8546
func Fn8546(*base.Module, int64)
//go:linkname Fn8574 github.com/goccy/linuxwasm2go/p30.Fn8574
func Fn8574(*base.Module, int64, int32) int32
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8735 github.com/goccy/linuxwasm2go/p123.Fn8735
func Fn8735(*base.Module, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p51.Fn8919
func Fn8919(*base.Module, int64, int32, int32) int32
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10336 github.com/goccy/linuxwasm2go/p77.Fn10336
func Fn10336(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10341 github.com/goccy/linuxwasm2go/p87.Fn10341
func Fn10341(*base.Module, int64, int64) int32
//go:linkname Fn10353 github.com/goccy/linuxwasm2go/p105.Fn10353
func Fn10353(*base.Module, int64, int64, int32)
//go:linkname Fn10801 github.com/goccy/linuxwasm2go/p133.Fn10801
func Fn10801(*base.Module, int32, int32) int64
//go:linkname Fn10802 github.com/goccy/linuxwasm2go/p135.Fn10802
func Fn10802(*base.Module, int64)
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p127.Fn10805
func Fn10805(*base.Module, int64)
//go:linkname Fn10811 github.com/goccy/linuxwasm2go/p131.Fn10811
func Fn10811(*base.Module, int64, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11969 github.com/goccy/linuxwasm2go/p79.Fn11969
func Fn11969(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p110.Fn11985
func Fn11985(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12024 github.com/goccy/linuxwasm2go/p136.Fn12024
func Fn12024(*base.Module, int64, int64)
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
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12103 github.com/goccy/linuxwasm2go/p127.Fn12103
func Fn12103(*base.Module, int64) int32
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13210 github.com/goccy/linuxwasm2go/p136.Fn13210
func Fn13210(*base.Module, int64)
//go:linkname Fn13220 github.com/goccy/linuxwasm2go/p131.Fn13220
func Fn13220(*base.Module, int64, int64, int64)
//go:linkname Fn13379 github.com/goccy/linuxwasm2go/p81.Fn13379
func Fn13379(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13549 github.com/goccy/linuxwasm2go/p97.Fn13549
func Fn13549(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn13551 github.com/goccy/linuxwasm2go/p103.Fn13551
func Fn13551(*base.Module, int64, int32, int64) int64
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p45.Fn13957
func Fn13957(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn13964 github.com/goccy/linuxwasm2go/p75.Fn13964
func Fn13964(*base.Module, int32, int32, int64, int32, int32, int64, int64, int32, int32, int32) int32
//go:linkname Fn14082 github.com/goccy/linuxwasm2go/p137.Fn14082
func Fn14082(*base.Module, int64)
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14600 github.com/goccy/linuxwasm2go/p107.Fn14600
func Fn14600(*base.Module, int64, int32) int64
//go:linkname Fn14606 github.com/goccy/linuxwasm2go/p95.Fn14606
func Fn14606(*base.Module, int64) int32
//go:linkname Fn14629 github.com/goccy/linuxwasm2go/p69.Fn14629
func Fn14629(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14646 github.com/goccy/linuxwasm2go/p68.Fn14646
func Fn14646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14650 github.com/goccy/linuxwasm2go/p74.Fn14650
func Fn14650(*base.Module, int64, int64, int32) int32
//go:linkname Fn14652 github.com/goccy/linuxwasm2go/p138.Fn14652
func Fn14652(*base.Module, int64)
//go:linkname Fn15195 github.com/goccy/linuxwasm2go/p133.Fn15195
func Fn15195(*base.Module, int64, int64) int32
//go:linkname Fn15196 github.com/goccy/linuxwasm2go/p108.Fn15196
func Fn15196(*base.Module, int64, int64, int32)
//go:linkname Fn15243 github.com/goccy/linuxwasm2go/p137.Fn15243
func Fn15243(*base.Module, int64) int32
//go:linkname Fn15534 github.com/goccy/linuxwasm2go/p132.Fn15534
func Fn15534(*base.Module, int64) int32
//go:linkname Fn15661 github.com/goccy/linuxwasm2go/p134.Fn15661
func Fn15661(*base.Module, int64)
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15742 github.com/goccy/linuxwasm2go/p112.Fn15742
func Fn15742(*base.Module, int64, int32)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15938 github.com/goccy/linuxwasm2go/p119.Fn15938
func Fn15938(*base.Module, int64, int32, int32) int32
//go:linkname Fn15939 github.com/goccy/linuxwasm2go/p135.Fn15939
func Fn15939(*base.Module, int64, int32) int32
//go:linkname Fn15951 github.com/goccy/linuxwasm2go/p53.Fn15951
func Fn15951(*base.Module, int64) int32
//go:linkname Fn15953 github.com/goccy/linuxwasm2go/p137.Fn15953
func Fn15953(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15971 github.com/goccy/linuxwasm2go/p117.Fn15971
func Fn15971(*base.Module, int64, int32) int32
//go:linkname Fn15978 github.com/goccy/linuxwasm2go/p126.Fn15978
func Fn15978(*base.Module, int64, int32, int64) int32
//go:linkname Fn15984 github.com/goccy/linuxwasm2go/p132.Fn15984
func Fn15984(*base.Module, int64) int32
//go:linkname Fn15994 github.com/goccy/linuxwasm2go/p133.Fn15994
func Fn15994(*base.Module, int64)
//go:linkname Fn16004 github.com/goccy/linuxwasm2go/p96.Fn16004
func Fn16004(*base.Module, int64) int32
//go:linkname Fn16006 github.com/goccy/linuxwasm2go/p94.Fn16006
func Fn16006(*base.Module, int64) int32
//go:linkname Fn16007 github.com/goccy/linuxwasm2go/p74.Fn16007
func Fn16007(*base.Module, int64, int64, int32) int32
//go:linkname Fn16012 github.com/goccy/linuxwasm2go/p121.Fn16012
func Fn16012(*base.Module, int64, int32, int32) int32
//go:linkname Fn16014 github.com/goccy/linuxwasm2go/p78.Fn16014
func Fn16014(*base.Module, int64, int32) int32
//go:linkname Fn16058 github.com/goccy/linuxwasm2go/p104.Fn16058
func Fn16058(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn16063 github.com/goccy/linuxwasm2go/p119.Fn16063
func Fn16063(*base.Module, int64)
//go:linkname Fn16069 github.com/goccy/linuxwasm2go/p124.Fn16069
func Fn16069(*base.Module, int64)
//go:linkname Fn16088 github.com/goccy/linuxwasm2go/p121.Fn16088
func Fn16088(*base.Module, int64, int32)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17727 github.com/goccy/linuxwasm2go/p41.Fn17727
func Fn17727(*base.Module, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn17736 github.com/goccy/linuxwasm2go/p36.Fn17736
func Fn17736(*base.Module, int32, int64, int64, int64, int32, int64) int64
//go:linkname Fn17739 github.com/goccy/linuxwasm2go/p27.Fn17739
func Fn17739(*base.Module, int64, int32, int32, int64, int64, int64, int64, int64, int64, int32, int64, int32, int64)
