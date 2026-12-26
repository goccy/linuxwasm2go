//go:build !(linux || darwin) || !arm64 && !amd64

package p113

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
//go:linkname Fn223 github.com/goccy/linuxwasm2go/p137.Fn223
func Fn223(*base.Module, int64, int64) int64
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn260 github.com/goccy/linuxwasm2go/p124.Fn260
func Fn260(*base.Module, int32) int32
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn271 github.com/goccy/linuxwasm2go/p74.Fn271
func Fn271(*base.Module, int64, int64)
//go:linkname Fn275 github.com/goccy/linuxwasm2go/p89.Fn275
func Fn275(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn392 github.com/goccy/linuxwasm2go/p136.Fn392
func Fn392(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn437 github.com/goccy/linuxwasm2go/p104.Fn437
func Fn437(*base.Module, int32, int32, int32, int64, int64) int32
//go:linkname Fn458 github.com/goccy/linuxwasm2go/p29.Fn458
func Fn458(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn545 github.com/goccy/linuxwasm2go/p40.Fn545
func Fn545(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn549 github.com/goccy/linuxwasm2go/p114.Fn549
func Fn549(*base.Module) int32
//go:linkname Fn550 github.com/goccy/linuxwasm2go/p93.Fn550
func Fn550(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn579 github.com/goccy/linuxwasm2go/p132.Fn579
func Fn579(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn591 github.com/goccy/linuxwasm2go/p77.Fn591
func Fn591(*base.Module, int64)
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
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn848 github.com/goccy/linuxwasm2go/p136.Fn848
func Fn848(*base.Module, int64, int32) int64
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p131.Fn921
func Fn921(*base.Module, int64, int32)
//go:linkname Fn925 github.com/goccy/linuxwasm2go/p127.Fn925
func Fn925(*base.Module, int64)
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p120.Fn951
func Fn951(*base.Module, int64, int64)
//go:linkname Fn957 github.com/goccy/linuxwasm2go/p137.Fn957
func Fn957(*base.Module, int64)
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p130.Fn1030
func Fn1030(*base.Module, int64, int32)
//go:linkname Fn1057 github.com/goccy/linuxwasm2go/p133.Fn1057
func Fn1057(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p103.Fn1070
func Fn1070(*base.Module, int64, int32) int64
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1086 github.com/goccy/linuxwasm2go/p131.Fn1086
func Fn1086(*base.Module, int64, int64) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p39.Fn1339
func Fn1339(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p132.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1407 github.com/goccy/linuxwasm2go/p132.Fn1407
func Fn1407(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1487 github.com/goccy/linuxwasm2go/p137.Fn1487
func Fn1487(*base.Module, int64)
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
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p135.Fn1493
func Fn1493(*base.Module, int64)
//go:linkname Fn1495 github.com/goccy/linuxwasm2go/p127.Fn1495
func Fn1495(*base.Module, int64, int64, int64)
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p50.Fn1501
func Fn1501(*base.Module, int64, int32, int64) int32
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p137.Fn1507
func Fn1507(*base.Module, int64)
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1512 github.com/goccy/linuxwasm2go/p134.Fn1512
func Fn1512(*base.Module, int64) int32
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1515 github.com/goccy/linuxwasm2go/p136.Fn1515
func Fn1515(*base.Module, int64) int32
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
//go:linkname Fn1535 github.com/goccy/linuxwasm2go/p132.Fn1535
func Fn1535(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1537 github.com/goccy/linuxwasm2go/p137.Fn1537
func Fn1537(*base.Module, int64)
//go:linkname Fn1538 github.com/goccy/linuxwasm2go/p137.Fn1538
func Fn1538(*base.Module, int64)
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
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1738 github.com/goccy/linuxwasm2go/p134.Fn1738
func Fn1738(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p134.Fn1739
func Fn1739(*base.Module, int64, int32)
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
//go:linkname Fn1774 github.com/goccy/linuxwasm2go/p134.Fn1774
func Fn1774(*base.Module, int64) int32
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p118.Fn2068
func Fn2068(*base.Module, int64, int64)
//go:linkname Fn2442 github.com/goccy/linuxwasm2go/p61.Fn2442
func Fn2442(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p52.Fn2605
func Fn2605(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/goccy/linuxwasm2go/p132.Fn2691
func Fn2691(*base.Module, int64) int32
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2712 github.com/goccy/linuxwasm2go/p57.Fn2712
func Fn2712(*base.Module, int64)
//go:linkname Fn2779 github.com/goccy/linuxwasm2go/p80.Fn2779
func Fn2779(*base.Module, int64, int64, int64) int64
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2831 github.com/goccy/linuxwasm2go/p130.Fn2831
func Fn2831(*base.Module, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2889 github.com/goccy/linuxwasm2go/p93.Fn2889
func Fn2889(*base.Module, int32) int64
//go:linkname Fn2907 github.com/goccy/linuxwasm2go/p28.Fn2907
func Fn2907(*base.Module, int64, int32, int64) int32
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3072 github.com/goccy/linuxwasm2go/p74.Fn3072
func Fn3072(*base.Module, int64, int64, int64, int32, int32, int64, int64, int64, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3213 github.com/goccy/linuxwasm2go/p102.Fn3213
func Fn3213(*base.Module, int64, int64, int64) int32
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p84.Fn3287
func Fn3287(*base.Module, int64)
//go:linkname Fn3396 github.com/goccy/linuxwasm2go/p80.Fn3396
func Fn3396(*base.Module, int64, int64, int32) int32
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p72.Fn3398
func Fn3398(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3408 github.com/goccy/linuxwasm2go/p89.Fn3408
func Fn3408(*base.Module, int64, int32) int32
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p132.Fn3428
func Fn3428(*base.Module, int64, int32)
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
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3597 github.com/goccy/linuxwasm2go/p32.Fn3597
func Fn3597(*base.Module, int64, int64, int64) int32
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p105.Fn3720
func Fn3720(*base.Module, int64, int64, int32)
//go:linkname Fn3754 github.com/goccy/linuxwasm2go/p93.Fn3754
func Fn3754(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3944 github.com/goccy/linuxwasm2go/p136.Fn3944
func Fn3944(*base.Module, int64, int64, int32) int64
//go:linkname Fn3962 github.com/goccy/linuxwasm2go/p111.Fn3962
func Fn3962(*base.Module, int64, int64, int64) int64
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p80.Fn4056
func Fn4056(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p137.Fn4064
func Fn4064(*base.Module, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p101.Fn4073
func Fn4073(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4077 github.com/goccy/linuxwasm2go/p110.Fn4077
func Fn4077(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn4162 github.com/goccy/linuxwasm2go/p131.Fn4162
func Fn4162(*base.Module, int64, int32) int64
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4201 github.com/goccy/linuxwasm2go/p132.Fn4201
func Fn4201(*base.Module, int64, int64, int64) int64
//go:linkname Fn4278 github.com/goccy/linuxwasm2go/p15.Fn4278
func Fn4278(*base.Module, int64, int64, int32, int32, int32)
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p130.Fn4281
func Fn4281(*base.Module, int64, int32, int32)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4501 github.com/goccy/linuxwasm2go/p133.Fn4501
func Fn4501(*base.Module, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4576 github.com/goccy/linuxwasm2go/p46.Fn4576
func Fn4576(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4627 github.com/goccy/linuxwasm2go/p133.Fn4627
func Fn4627(*base.Module, int64, int64, int64)
//go:linkname Fn4637 github.com/goccy/linuxwasm2go/p136.Fn4637
func Fn4637(*base.Module, int64, int32)
//go:linkname Fn4639 github.com/goccy/linuxwasm2go/p135.Fn4639
func Fn4639(*base.Module, int64, int64, int64)
//go:linkname Fn4655 github.com/goccy/linuxwasm2go/p116.Fn4655
func Fn4655(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p135.Fn4692
func Fn4692(*base.Module, int64)
//go:linkname Fn4740 github.com/goccy/linuxwasm2go/p125.Fn4740
func Fn4740(*base.Module, int64, int32) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4778 github.com/goccy/linuxwasm2go/p136.Fn4778
func Fn4778(*base.Module, int64, int32) int32
//go:linkname Fn4837 github.com/goccy/linuxwasm2go/p89.Fn4837
func Fn4837(*base.Module, int64, int64, int64) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5000 github.com/goccy/linuxwasm2go/p123.Fn5000
func Fn5000(*base.Module, int64, int64)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5008 github.com/goccy/linuxwasm2go/p136.Fn5008
func Fn5008(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p124.Fn5035
func Fn5035(*base.Module, int64, int32) int32
//go:linkname Fn5036 github.com/goccy/linuxwasm2go/p138.Fn5036
func Fn5036(*base.Module, int64) int32
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p99.Fn5081
func Fn5081(*base.Module, int64)
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p135.Fn5207
func Fn5207(*base.Module, int64)
//go:linkname Fn5300 github.com/goccy/linuxwasm2go/p88.Fn5300
func Fn5300(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5805 github.com/goccy/linuxwasm2go/p135.Fn5805
func Fn5805(*base.Module, int64)
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p130.Fn5821
func Fn5821(*base.Module, int64)
//go:linkname Fn5843 github.com/goccy/linuxwasm2go/p131.Fn5843
func Fn5843(*base.Module, int64, int64) int32
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p126.Fn5874
func Fn5874(*base.Module, int64, int64)
//go:linkname Fn5875 github.com/goccy/linuxwasm2go/p132.Fn5875
func Fn5875(*base.Module, int64, int64) int32
//go:linkname Fn5876 github.com/goccy/linuxwasm2go/p135.Fn5876
func Fn5876(*base.Module, int64, int64)
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6335 github.com/goccy/linuxwasm2go/p130.Fn6335
func Fn6335(*base.Module, int32, int64) int64
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6540 github.com/goccy/linuxwasm2go/p90.Fn6540
func Fn6540(*base.Module, int64)
//go:linkname Fn6633 github.com/goccy/linuxwasm2go/p100.Fn6633
func Fn6633(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6649 github.com/goccy/linuxwasm2go/p118.Fn6649
func Fn6649(*base.Module, int64, int64, int32) int32
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p134.Fn6717
func Fn6717(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6721 github.com/goccy/linuxwasm2go/p122.Fn6721
func Fn6721(*base.Module, int64, int64, int32)
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p70.Fn6760
func Fn6760(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6807 github.com/goccy/linuxwasm2go/p97.Fn6807
func Fn6807(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p102.Fn6830
func Fn6830(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6833 github.com/goccy/linuxwasm2go/p136.Fn6833
func Fn6833(*base.Module, int64, int64) int32
//go:linkname Fn6850 github.com/goccy/linuxwasm2go/p128.Fn6850
func Fn6850(*base.Module, int64, int32, int32) int32
//go:linkname Fn6851 github.com/goccy/linuxwasm2go/p137.Fn6851
func Fn6851(*base.Module, int64, int32, int32, int32)
//go:linkname Fn7056 github.com/goccy/linuxwasm2go/p99.Fn7056
func Fn7056(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7224 github.com/goccy/linuxwasm2go/p79.Fn7224
func Fn7224(*base.Module, int64, int64, int32) int32
//go:linkname Fn7229 github.com/goccy/linuxwasm2go/p130.Fn7229
func Fn7229(*base.Module, int64)
//go:linkname Fn7233 github.com/goccy/linuxwasm2go/p133.Fn7233
func Fn7233(*base.Module, int64)
//go:linkname Fn7280 github.com/goccy/linuxwasm2go/p137.Fn7280
func Fn7280(*base.Module, int64) int64
//go:linkname Fn7295 github.com/goccy/linuxwasm2go/p137.Fn7295
func Fn7295(*base.Module, int64) int64
//go:linkname Fn7296 github.com/goccy/linuxwasm2go/p138.Fn7296
func Fn7296(*base.Module, int64, int64)
//go:linkname Fn7341 github.com/goccy/linuxwasm2go/p127.Fn7341
func Fn7341(*base.Module, int64, int64, int64) int32
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p37.Fn7423
func Fn7423(*base.Module, int64, int32) int32
//go:linkname Fn7647 github.com/goccy/linuxwasm2go/p92.Fn7647
func Fn7647(*base.Module, int64, int64)
//go:linkname Fn7649 github.com/goccy/linuxwasm2go/p77.Fn7649
func Fn7649(*base.Module, int64, int64, int64) int32
//go:linkname Fn7660 github.com/goccy/linuxwasm2go/p115.Fn7660
func Fn7660(*base.Module, int64, int64)
//go:linkname Fn7664 github.com/goccy/linuxwasm2go/p136.Fn7664
func Fn7664(*base.Module, int64, int64)
//go:linkname Fn7836 github.com/goccy/linuxwasm2go/p124.Fn7836
func Fn7836(*base.Module, int64, int64) int32
//go:linkname Fn7838 github.com/goccy/linuxwasm2go/p119.Fn7838
func Fn7838(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7859 github.com/goccy/linuxwasm2go/p120.Fn7859
func Fn7859(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7861 github.com/goccy/linuxwasm2go/p27.Fn7861
func Fn7861(*base.Module, int64, int64, int64) int32
//go:linkname Fn7865 github.com/goccy/linuxwasm2go/p103.Fn7865
func Fn7865(*base.Module, int64, int64) int32
//go:linkname Fn7893 github.com/goccy/linuxwasm2go/p108.Fn7893
func Fn7893(*base.Module, int64, int64, int32) int32
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7981 github.com/goccy/linuxwasm2go/p134.Fn7981
func Fn7981(*base.Module, int64) int32
//go:linkname Fn8023 github.com/goccy/linuxwasm2go/p135.Fn8023
func Fn8023(*base.Module, int32, int64) int32
//go:linkname Fn8024 github.com/goccy/linuxwasm2go/p135.Fn8024
func Fn8024(*base.Module, int64)
//go:linkname Fn8035 github.com/goccy/linuxwasm2go/p136.Fn8035
func Fn8035(*base.Module, int64, int64)
//go:linkname Fn8123 github.com/goccy/linuxwasm2go/p118.Fn8123
func Fn8123(*base.Module, int64, int32, int32) int64
//go:linkname Fn8124 github.com/goccy/linuxwasm2go/p128.Fn8124
func Fn8124(*base.Module, int64)
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8199 github.com/goccy/linuxwasm2go/p137.Fn8199
func Fn8199(*base.Module, int64) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8401 github.com/goccy/linuxwasm2go/p58.Fn8401
func Fn8401(*base.Module, int64) int32
//go:linkname Fn8430 github.com/goccy/linuxwasm2go/p123.Fn8430
func Fn8430(*base.Module, int64, int32)
//go:linkname Fn8432 github.com/goccy/linuxwasm2go/p131.Fn8432
func Fn8432(*base.Module, int64)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8705 github.com/goccy/linuxwasm2go/p135.Fn8705
func Fn8705(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8712 github.com/goccy/linuxwasm2go/p99.Fn8712
func Fn8712(*base.Module, int32, int64, int64, int64, int64, int32) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8735 github.com/goccy/linuxwasm2go/p123.Fn8735
func Fn8735(*base.Module, int64)
//go:linkname Fn8754 github.com/goccy/linuxwasm2go/p131.Fn8754
func Fn8754(*base.Module, int64)
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8833 github.com/goccy/linuxwasm2go/p134.Fn8833
func Fn8833(*base.Module, int64)
//go:linkname Fn8834 github.com/goccy/linuxwasm2go/p134.Fn8834
func Fn8834(*base.Module, int64, int64)
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p85.Fn8838
func Fn8838(*base.Module, int64)
//go:linkname Fn8885 github.com/goccy/linuxwasm2go/p92.Fn8885
func Fn8885(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p116.Fn8927
func Fn8927(*base.Module, int64, int64) int64
//go:linkname Fn9023 github.com/goccy/linuxwasm2go/p99.Fn9023
func Fn9023(*base.Module, int64) int32
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p137.Fn9024
func Fn9024(*base.Module, int64)
//go:linkname Fn9083 github.com/goccy/linuxwasm2go/p77.Fn9083
func Fn9083(*base.Module, int64) int32
//go:linkname Fn9125 github.com/goccy/linuxwasm2go/p137.Fn9125
func Fn9125(*base.Module, int64)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9448 github.com/goccy/linuxwasm2go/p128.Fn9448
func Fn9448(*base.Module, int64)
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p137.Fn9471
func Fn9471(*base.Module, int64, int64)
//go:linkname Fn9606 github.com/goccy/linuxwasm2go/p137.Fn9606
func Fn9606(*base.Module, int64) int64
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9735 github.com/goccy/linuxwasm2go/p122.Fn9735
func Fn9735(*base.Module, int64, int64)
//go:linkname Fn9736 github.com/goccy/linuxwasm2go/p101.Fn9736
func Fn9736(*base.Module, int64, int64)
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p122.Fn9738
func Fn9738(*base.Module, int64, int64)
//go:linkname Fn9741 github.com/goccy/linuxwasm2go/p129.Fn9741
func Fn9741(*base.Module, int64)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p70.Fn9953
func Fn9953(*base.Module, int64, int64, int64) int32
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10039 github.com/goccy/linuxwasm2go/p124.Fn10039
func Fn10039(*base.Module, int64, int64)
//go:linkname Fn10041 github.com/goccy/linuxwasm2go/p138.Fn10041
func Fn10041(*base.Module, int64, int64)
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p137.Fn10063
func Fn10063(*base.Module, int64)
//go:linkname Fn10068 github.com/goccy/linuxwasm2go/p111.Fn10068
func Fn10068(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn10070 github.com/goccy/linuxwasm2go/p136.Fn10070
func Fn10070(*base.Module, int64, int32)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10108 github.com/goccy/linuxwasm2go/p127.Fn10108
func Fn10108(*base.Module, int64, int64) int32
//go:linkname Fn10109 github.com/goccy/linuxwasm2go/p128.Fn10109
func Fn10109(*base.Module, int64, int64)
//go:linkname Fn10180 github.com/goccy/linuxwasm2go/p111.Fn10180
func Fn10180(*base.Module, int64, int64, int64) int64
//go:linkname Fn10211 github.com/goccy/linuxwasm2go/p98.Fn10211
func Fn10211(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10212 github.com/goccy/linuxwasm2go/p127.Fn10212
func Fn10212(*base.Module, int64, int32, int64)
//go:linkname Fn10412 github.com/goccy/linuxwasm2go/p115.Fn10412
func Fn10412(*base.Module, int64, int32) int64
//go:linkname Fn10415 github.com/goccy/linuxwasm2go/p128.Fn10415
func Fn10415(*base.Module, int64, int64, int32)
//go:linkname Fn10432 github.com/goccy/linuxwasm2go/p126.Fn10432
func Fn10432(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10436 github.com/goccy/linuxwasm2go/p117.Fn10436
func Fn10436(*base.Module, int64, int64)
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p93.Fn10439
func Fn10439(*base.Module, int64, int32, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10750 github.com/goccy/linuxwasm2go/p118.Fn10750
func Fn10750(*base.Module, int64)
//go:linkname Fn10784 github.com/goccy/linuxwasm2go/p133.Fn10784
func Fn10784(*base.Module, int64, int32) int32
//go:linkname Fn10803 github.com/goccy/linuxwasm2go/p37.Fn10803
func Fn10803(*base.Module, int64, int32) int32
//go:linkname Fn11049 github.com/goccy/linuxwasm2go/p108.Fn11049
func Fn11049(*base.Module, int64, int32) int32
//go:linkname Fn11061 github.com/goccy/linuxwasm2go/p133.Fn11061
func Fn11061(*base.Module, int64, int64, int32)
//go:linkname Fn11147 github.com/goccy/linuxwasm2go/p104.Fn11147
func Fn11147(*base.Module, int64, int32)
//go:linkname Fn11213 github.com/goccy/linuxwasm2go/p135.Fn11213
func Fn11213(*base.Module, int64)
//go:linkname Fn11438 github.com/goccy/linuxwasm2go/p116.Fn11438
func Fn11438(*base.Module, int64, int32) int64
//go:linkname Fn11968 github.com/goccy/linuxwasm2go/p91.Fn11968
func Fn11968(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p110.Fn11985
func Fn11985(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn11987 github.com/goccy/linuxwasm2go/p135.Fn11987
func Fn11987(*base.Module, int64)
//go:linkname Fn11988 github.com/goccy/linuxwasm2go/p95.Fn11988
func Fn11988(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p135.Fn12018
func Fn12018(*base.Module, int64, int64, int64)
//go:linkname Fn12024 github.com/goccy/linuxwasm2go/p136.Fn12024
func Fn12024(*base.Module, int64, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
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
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12201 github.com/goccy/linuxwasm2go/p29.Fn12201
func Fn12201(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12202 github.com/goccy/linuxwasm2go/p115.Fn12202
func Fn12202(*base.Module, int64) int32
//go:linkname Fn12224 github.com/goccy/linuxwasm2go/p136.Fn12224
func Fn12224(*base.Module, int64) int32
//go:linkname Fn12229 github.com/goccy/linuxwasm2go/p134.Fn12229
func Fn12229(*base.Module, int64, int32) int64
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12250 github.com/goccy/linuxwasm2go/p121.Fn12250
func Fn12250(*base.Module, int64)
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12507 github.com/goccy/linuxwasm2go/p134.Fn12507
func Fn12507(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn12782 github.com/goccy/linuxwasm2go/p106.Fn12782
func Fn12782(*base.Module, int64)
//go:linkname Fn12979 github.com/goccy/linuxwasm2go/p112.Fn12979
func Fn12979(*base.Module, int64, int64)
//go:linkname Fn13070 github.com/goccy/linuxwasm2go/p127.Fn13070
func Fn13070(*base.Module, int64)
//go:linkname Fn13075 github.com/goccy/linuxwasm2go/p71.Fn13075
func Fn13075(*base.Module, int64)
//go:linkname Fn13077 github.com/goccy/linuxwasm2go/p72.Fn13077
func Fn13077(*base.Module, int64, int32)
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13106 github.com/goccy/linuxwasm2go/p116.Fn13106
func Fn13106(*base.Module, int64, int32, int64) int64
//go:linkname Fn13107 github.com/goccy/linuxwasm2go/p128.Fn13107
func Fn13107(*base.Module, int64, int32) int32
//go:linkname Fn13115 github.com/goccy/linuxwasm2go/p77.Fn13115
func Fn13115(*base.Module, int64, int32) int32
//go:linkname Fn13153 github.com/goccy/linuxwasm2go/p81.Fn13153
func Fn13153(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn13567 github.com/goccy/linuxwasm2go/p67.Fn13567
func Fn13567(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13949 github.com/goccy/linuxwasm2go/p77.Fn13949
func Fn13949(*base.Module, int64, int64, int64, int32)
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p119.Fn14151
func Fn14151(*base.Module, int64)
//go:linkname Fn14167 github.com/goccy/linuxwasm2go/p99.Fn14167
func Fn14167(*base.Module, int64)
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p115.Fn14181
func Fn14181(*base.Module, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14227 github.com/goccy/linuxwasm2go/p31.Fn14227
func Fn14227(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn14232 github.com/goccy/linuxwasm2go/p65.Fn14232
func Fn14232(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p40.Fn14246
func Fn14246(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14252 github.com/goccy/linuxwasm2go/p103.Fn14252
func Fn14252(*base.Module, int64)
//go:linkname Fn14489 github.com/goccy/linuxwasm2go/p121.Fn14489
func Fn14489(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14565 github.com/goccy/linuxwasm2go/p94.Fn14565
func Fn14565(*base.Module, int64, int64, int32)
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15295 github.com/goccy/linuxwasm2go/p62.Fn15295
func Fn15295(*base.Module, int64, int32, int64, int32, int32, int32) int64
//go:linkname Fn15341 github.com/goccy/linuxwasm2go/p99.Fn15341
func Fn15341(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p101.Fn15778
func Fn15778(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15862 github.com/goccy/linuxwasm2go/p92.Fn15862
func Fn15862(*base.Module, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16273 github.com/goccy/linuxwasm2go/p136.Fn16273
func Fn16273(*base.Module, int64, int64, int64)
//go:linkname Fn16278 github.com/goccy/linuxwasm2go/p133.Fn16278
func Fn16278(*base.Module, int64)
//go:linkname Fn16279 github.com/goccy/linuxwasm2go/p122.Fn16279
func Fn16279(*base.Module, int64) int64
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16297 github.com/goccy/linuxwasm2go/p128.Fn16297
func Fn16297(*base.Module, int64) int32
//go:linkname Fn16298 github.com/goccy/linuxwasm2go/p136.Fn16298
func Fn16298(*base.Module, int64)
//go:linkname Fn16300 github.com/goccy/linuxwasm2go/p122.Fn16300
func Fn16300(*base.Module, int64, int64, int64) int64
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16313 github.com/goccy/linuxwasm2go/p70.Fn16313
func Fn16313(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16342 github.com/goccy/linuxwasm2go/p111.Fn16342
func Fn16342(*base.Module, int64, int64, int64) int32
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16349 github.com/goccy/linuxwasm2go/p115.Fn16349
func Fn16349(*base.Module, int64, int64) int64
//go:linkname Fn16364 github.com/goccy/linuxwasm2go/p110.Fn16364
func Fn16364(*base.Module, int64, int64) int64
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16457 github.com/goccy/linuxwasm2go/p91.Fn16457
func Fn16457(*base.Module, int64, int64, int32) int64
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16486 github.com/goccy/linuxwasm2go/p88.Fn16486
func Fn16486(*base.Module, int64, int64, int64) int32
//go:linkname Fn16487 github.com/goccy/linuxwasm2go/p95.Fn16487
func Fn16487(*base.Module, int64, int64, int32) int32
//go:linkname Fn16494 github.com/goccy/linuxwasm2go/p68.Fn16494
func Fn16494(*base.Module, int64, int64, int64) int32
//go:linkname Fn16645 github.com/goccy/linuxwasm2go/p117.Fn16645
func Fn16645(*base.Module, int64, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17775 github.com/goccy/linuxwasm2go/p28.Fn17775
func Fn17775(*base.Module, int64, int64)
