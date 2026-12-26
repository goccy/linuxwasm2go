//go:build !(linux || darwin) || !arm64 && !amd64

package p17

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
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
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
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn754 github.com/goccy/linuxwasm2go/p133.Fn754
func Fn754(*base.Module, int64) int32
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn925 github.com/goccy/linuxwasm2go/p127.Fn925
func Fn925(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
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
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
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
//go:linkname Fn1524 github.com/goccy/linuxwasm2go/p137.Fn1524
func Fn1524(*base.Module, int64, int32, int32) int32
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
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1904 github.com/goccy/linuxwasm2go/p116.Fn1904
func Fn1904(*base.Module, int64, int32) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p127.Fn2628
func Fn2628(*base.Module, int64)
//go:linkname Fn2693 github.com/goccy/linuxwasm2go/p132.Fn2693
func Fn2693(*base.Module, int64) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p126.Fn2741
func Fn2741(*base.Module, int64, int32) int32
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2840 github.com/goccy/linuxwasm2go/p98.Fn2840
func Fn2840(*base.Module, int32)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2851 github.com/goccy/linuxwasm2go/p138.Fn2851
func Fn2851(*base.Module, int64, int64)
//go:linkname Fn2855 github.com/goccy/linuxwasm2go/p138.Fn2855
func Fn2855(*base.Module, int64, int64, int64) int64
//go:linkname Fn2889 github.com/goccy/linuxwasm2go/p93.Fn2889
func Fn2889(*base.Module, int32) int64
//go:linkname Fn2890 github.com/goccy/linuxwasm2go/p131.Fn2890
func Fn2890(*base.Module, int64)
//go:linkname Fn2891 github.com/goccy/linuxwasm2go/p119.Fn2891
func Fn2891(*base.Module, int64)
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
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
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3949 github.com/goccy/linuxwasm2go/p91.Fn3949
func Fn3949(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p127.Fn4009
func Fn4009(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4432 github.com/goccy/linuxwasm2go/p136.Fn4432
func Fn4432(*base.Module, int64, int64) int32
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4466 github.com/goccy/linuxwasm2go/p133.Fn4466
func Fn4466(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4930 github.com/goccy/linuxwasm2go/p116.Fn4930
func Fn4930(*base.Module, int64, int32, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5004 github.com/goccy/linuxwasm2go/p83.Fn5004
func Fn5004(*base.Module, int64, int64, int32) int64
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5018 github.com/goccy/linuxwasm2go/p137.Fn5018
func Fn5018(*base.Module)
//go:linkname Fn5260 github.com/goccy/linuxwasm2go/p129.Fn5260
func Fn5260(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5263 github.com/goccy/linuxwasm2go/p65.Fn5263
func Fn5263(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn5266 github.com/goccy/linuxwasm2go/p103.Fn5266
func Fn5266(*base.Module, int64, int64) int32
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p128.Fn5352
func Fn5352(*base.Module, int64, int64)
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5956 github.com/goccy/linuxwasm2go/p120.Fn5956
func Fn5956(*base.Module, int64, int32) int32
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p123.Fn5957
func Fn5957(*base.Module, int64, int32, int64) int64
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5974 github.com/goccy/linuxwasm2go/p78.Fn5974
func Fn5974(*base.Module, int64) int32
//go:linkname Fn5988 github.com/goccy/linuxwasm2go/p123.Fn5988
func Fn5988(*base.Module, int64) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p113.Fn5993
func Fn5993(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6002 github.com/goccy/linuxwasm2go/p87.Fn6002
func Fn6002(*base.Module, int64, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn6004 github.com/goccy/linuxwasm2go/p110.Fn6004
func Fn6004(*base.Module, int64, int32, int64, int64, int32, int32) int64
//go:linkname Fn6013 github.com/goccy/linuxwasm2go/p134.Fn6013
func Fn6013(*base.Module, int64, int32) int32
//go:linkname Fn6030 github.com/goccy/linuxwasm2go/p58.Fn6030
func Fn6030(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn6080 github.com/goccy/linuxwasm2go/p95.Fn6080
func Fn6080(*base.Module, int64, int64) int64
//go:linkname Fn6083 github.com/goccy/linuxwasm2go/p137.Fn6083
func Fn6083(*base.Module, int64, int32) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6108 github.com/goccy/linuxwasm2go/p47.Fn6108
func Fn6108(*base.Module, int64) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p62.Fn6110
func Fn6110(*base.Module, int64, int64, int64) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6117 github.com/goccy/linuxwasm2go/p113.Fn6117
func Fn6117(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p9.Fn6119
func Fn6119(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p38.Fn6152
func Fn6152(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn6183 github.com/goccy/linuxwasm2go/p59.Fn6183
func Fn6183(*base.Module, int64, int64) int64
//go:linkname Fn6185 github.com/goccy/linuxwasm2go/p71.Fn6185
func Fn6185(*base.Module, int64, int64, int64) int32
//go:linkname Fn6189 github.com/goccy/linuxwasm2go/p132.Fn6189
func Fn6189(*base.Module, int64, int32) int32
//go:linkname Fn6191 github.com/goccy/linuxwasm2go/p102.Fn6191
func Fn6191(*base.Module, int64, int64)
//go:linkname Fn6195 github.com/goccy/linuxwasm2go/p89.Fn6195
func Fn6195(*base.Module, int64, int32, int32) int32
//go:linkname Fn6200 github.com/goccy/linuxwasm2go/p81.Fn6200
func Fn6200(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn6206 github.com/goccy/linuxwasm2go/p101.Fn6206
func Fn6206(*base.Module, int64, int32, int64) int32
//go:linkname Fn6208 github.com/goccy/linuxwasm2go/p74.Fn6208
func Fn6208(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn6209 github.com/goccy/linuxwasm2go/p74.Fn6209
func Fn6209(*base.Module, int64)
//go:linkname Fn6213 github.com/goccy/linuxwasm2go/p67.Fn6213
func Fn6213(*base.Module, int64)
//go:linkname Fn6221 github.com/goccy/linuxwasm2go/p44.Fn6221
func Fn6221(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn6232 github.com/goccy/linuxwasm2go/p52.Fn6232
func Fn6232(*base.Module, int64) int32
//go:linkname Fn6239 github.com/goccy/linuxwasm2go/p84.Fn6239
func Fn6239(*base.Module, int64, int64) int32
//go:linkname Fn6301 github.com/goccy/linuxwasm2go/p136.Fn6301
func Fn6301(*base.Module, int64)
//go:linkname Fn6305 github.com/goccy/linuxwasm2go/p31.Fn6305
func Fn6305(*base.Module, int64, int64, int64) int32
//go:linkname Fn6309 github.com/goccy/linuxwasm2go/p72.Fn6309
func Fn6309(*base.Module, int64, int64, int32) int32
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p126.Fn6311
func Fn6311(*base.Module, int64, int32, int64) int32
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p136.Fn6312
func Fn6312(*base.Module, int64, int32, int32) int32
//go:linkname Fn6314 github.com/goccy/linuxwasm2go/p130.Fn6314
func Fn6314(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6321 github.com/goccy/linuxwasm2go/p136.Fn6321
func Fn6321(*base.Module, int64, int64) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6331 github.com/goccy/linuxwasm2go/p120.Fn6331
func Fn6331(*base.Module, int64) int32
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p126.Fn6332
func Fn6332(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6337 github.com/goccy/linuxwasm2go/p130.Fn6337
func Fn6337(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6345 github.com/goccy/linuxwasm2go/p99.Fn6345
func Fn6345(*base.Module, int64, int32) int32
//go:linkname Fn6350 github.com/goccy/linuxwasm2go/p86.Fn6350
func Fn6350(*base.Module, int64, int32) int32
//go:linkname Fn6352 github.com/goccy/linuxwasm2go/p64.Fn6352
func Fn6352(*base.Module, int64) int32
//go:linkname Fn6354 github.com/goccy/linuxwasm2go/p137.Fn6354
func Fn6354(*base.Module, int64) int32
//go:linkname Fn6356 github.com/goccy/linuxwasm2go/p79.Fn6356
func Fn6356(*base.Module, int64)
//go:linkname Fn6361 github.com/goccy/linuxwasm2go/p52.Fn6361
func Fn6361(*base.Module, int64, int64) int32
//go:linkname Fn6365 github.com/goccy/linuxwasm2go/p97.Fn6365
func Fn6365(*base.Module, int64, int64) int32
//go:linkname Fn6368 github.com/goccy/linuxwasm2go/p98.Fn6368
func Fn6368(*base.Module, int64, int64) int32
//go:linkname Fn6369 github.com/goccy/linuxwasm2go/p90.Fn6369
func Fn6369(*base.Module, int64, int64, int32) int32
//go:linkname Fn6441 github.com/goccy/linuxwasm2go/p110.Fn6441
func Fn6441(*base.Module, int64, int64)
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p85.Fn6453
func Fn6453(*base.Module, int64, int64) int32
//go:linkname Fn6455 github.com/goccy/linuxwasm2go/p131.Fn6455
func Fn6455(*base.Module, int64) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6479 github.com/goccy/linuxwasm2go/p129.Fn6479
func Fn6479(*base.Module, int64)
//go:linkname Fn6480 github.com/goccy/linuxwasm2go/p126.Fn6480
func Fn6480(*base.Module, int64)
//go:linkname Fn6481 github.com/goccy/linuxwasm2go/p131.Fn6481
func Fn6481(*base.Module, int64)
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6492 github.com/goccy/linuxwasm2go/p100.Fn6492
func Fn6492(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6497 github.com/goccy/linuxwasm2go/p40.Fn6497
func Fn6497(*base.Module, int64, int64, int32) int32
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p124.Fn6507
func Fn6507(*base.Module, int64, int32)
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p129.Fn6508
func Fn6508(*base.Module, int64) int32
//go:linkname Fn6509 github.com/goccy/linuxwasm2go/p122.Fn6509
func Fn6509(*base.Module, int64, int32) int32
//go:linkname Fn6516 github.com/goccy/linuxwasm2go/p89.Fn6516
func Fn6516(*base.Module, int64, int32)
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p89.Fn6519
func Fn6519(*base.Module, int64, int32) int32
//go:linkname Fn6525 github.com/goccy/linuxwasm2go/p53.Fn6525
func Fn6525(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn6528 github.com/goccy/linuxwasm2go/p68.Fn6528
func Fn6528(*base.Module, int64) int32
//go:linkname Fn6530 github.com/goccy/linuxwasm2go/p75.Fn6530
func Fn6530(*base.Module, int64) int32
//go:linkname Fn6533 github.com/goccy/linuxwasm2go/p80.Fn6533
func Fn6533(*base.Module, int64, int64, int64) int32
//go:linkname Fn6534 github.com/goccy/linuxwasm2go/p102.Fn6534
func Fn6534(*base.Module, int64, int64, int64)
//go:linkname Fn6535 github.com/goccy/linuxwasm2go/p70.Fn6535
func Fn6535(*base.Module, int64, int32) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8189 github.com/goccy/linuxwasm2go/p138.Fn8189
func Fn8189(*base.Module, int64) int64
//go:linkname Fn8195 github.com/goccy/linuxwasm2go/p102.Fn8195
func Fn8195(*base.Module, int64, int32) int32
//go:linkname Fn8197 github.com/goccy/linuxwasm2go/p120.Fn8197
func Fn8197(*base.Module, int64, int32) int32
//go:linkname Fn8200 github.com/goccy/linuxwasm2go/p126.Fn8200
func Fn8200(*base.Module, int64) int32
//go:linkname Fn8201 github.com/goccy/linuxwasm2go/p131.Fn8201
func Fn8201(*base.Module, int64) int32
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p101.Fn8213
func Fn8213(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn8214 github.com/goccy/linuxwasm2go/p110.Fn8214
func Fn8214(*base.Module, int64)
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p125.Fn8215
func Fn8215(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8406 github.com/goccy/linuxwasm2go/p113.Fn8406
func Fn8406(*base.Module, int64, int32) int32
//go:linkname Fn8661 github.com/goccy/linuxwasm2go/p39.Fn8661
func Fn8661(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8751 github.com/goccy/linuxwasm2go/p129.Fn8751
func Fn8751(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8804 github.com/goccy/linuxwasm2go/p128.Fn8804
func Fn8804(*base.Module, int32, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8818 github.com/goccy/linuxwasm2go/p128.Fn8818
func Fn8818(*base.Module, int64, int64, int64)
//go:linkname Fn8820 github.com/goccy/linuxwasm2go/p102.Fn8820
func Fn8820(*base.Module, int64, int64)
//go:linkname Fn8821 github.com/goccy/linuxwasm2go/p126.Fn8821
func Fn8821(*base.Module, int64, int64, int64)
//go:linkname Fn8822 github.com/goccy/linuxwasm2go/p125.Fn8822
func Fn8822(*base.Module, int64, int64, int64)
//go:linkname Fn8824 github.com/goccy/linuxwasm2go/p76.Fn8824
func Fn8824(*base.Module, int64, int64)
//go:linkname Fn8825 github.com/goccy/linuxwasm2go/p125.Fn8825
func Fn8825(*base.Module, int64, int64, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16450 github.com/goccy/linuxwasm2go/p112.Fn16450
func Fn16450(*base.Module, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17820 github.com/goccy/linuxwasm2go/p41.Fn17820
func Fn17820(*base.Module, int64, int32)
//go:linkname Fn17840 github.com/goccy/linuxwasm2go/p66.Fn17840
func Fn17840(*base.Module, int64, int32, int32)
//go:linkname Fn17853 github.com/goccy/linuxwasm2go/p15.Fn17853
func Fn17853(*base.Module, int64, int64, int32, int32, int64)
//go:linkname Fn17907 github.com/goccy/linuxwasm2go/p101.Fn17907
func Fn17907(*base.Module, int64, int32, int32)
//go:linkname Fn17911 github.com/goccy/linuxwasm2go/p35.Fn17911
func Fn17911(*base.Module, int64, int32, int32, int64, int32, int32)
//go:linkname Fn17914 github.com/goccy/linuxwasm2go/p14.Fn17914
func Fn17914(*base.Module, int64, int64, int32)
//go:linkname Fn17915 github.com/goccy/linuxwasm2go/p46.Fn17915
func Fn17915(*base.Module, int64, int32, int32, int32)
//go:linkname Fn17916 github.com/goccy/linuxwasm2go/p36.Fn17916
func Fn17916(*base.Module, int64, int32, int32, int32)
//go:linkname Fn17918 github.com/goccy/linuxwasm2go/p24.Fn17918
func Fn17918(*base.Module, int64, int32, int32, int64, int64, int32)
//go:linkname Fn17919 github.com/goccy/linuxwasm2go/p90.Fn17919
func Fn17919(*base.Module, int64)
//go:linkname Fn17921 github.com/goccy/linuxwasm2go/p77.Fn17921
func Fn17921(*base.Module, int64, int32, int32)
