//go:build !(linux || darwin) || !arm64 && !amd64

package p85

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
//go:linkname Fn171 github.com/goccy/linuxwasm2go/p104.Fn171
func Fn171(*base.Module, int64, int64)
//go:linkname Fn200 github.com/goccy/linuxwasm2go/p134.Fn200
func Fn200(*base.Module, int64, int64)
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
//go:linkname Fn353 github.com/goccy/linuxwasm2go/p103.Fn353
func Fn353(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p134.Fn371
func Fn371(*base.Module, int64)
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn428 github.com/goccy/linuxwasm2go/p133.Fn428
func Fn428(*base.Module, int32, int32)
//go:linkname Fn441 github.com/goccy/linuxwasm2go/p103.Fn441
func Fn441(*base.Module, int32, int64, int32) int32
//go:linkname Fn457 github.com/goccy/linuxwasm2go/p91.Fn457
func Fn457(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p133.Fn564
func Fn564(*base.Module, int64, int32) int32
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p98.Fn566
func Fn566(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn577 github.com/goccy/linuxwasm2go/p120.Fn577
func Fn577(*base.Module, int64, int64, int32)
//go:linkname Fn579 github.com/goccy/linuxwasm2go/p132.Fn579
func Fn579(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn591 github.com/goccy/linuxwasm2go/p77.Fn591
func Fn591(*base.Module, int64)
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
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn780 github.com/goccy/linuxwasm2go/p111.Fn780
func Fn780(*base.Module, int64, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1065 github.com/goccy/linuxwasm2go/p124.Fn1065
func Fn1065(*base.Module, int64, int64, int32)
//go:linkname Fn1067 github.com/goccy/linuxwasm2go/p130.Fn1067
func Fn1067(*base.Module, int64, int64, int32)
//go:linkname Fn1069 github.com/goccy/linuxwasm2go/p125.Fn1069
func Fn1069(*base.Module, int64, int64)
//go:linkname Fn1076 github.com/goccy/linuxwasm2go/p104.Fn1076
func Fn1076(*base.Module, int64, int32)
//go:linkname Fn1082 github.com/goccy/linuxwasm2go/p105.Fn1082
func Fn1082(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1108 github.com/goccy/linuxwasm2go/p87.Fn1108
func Fn1108(*base.Module, int64, int64)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p59.Fn1231
func Fn1231(*base.Module, int64, int64) int32
//go:linkname Fn1258 github.com/goccy/linuxwasm2go/p81.Fn1258
func Fn1258(*base.Module, int64, int32)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p133.Fn1402
func Fn1402(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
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
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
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
//go:linkname Fn1555 github.com/goccy/linuxwasm2go/p53.Fn1555
func Fn1555(*base.Module, int64, int32, int64, int64, int64, int64) int32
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
//go:linkname Fn1834 github.com/goccy/linuxwasm2go/p92.Fn1834
func Fn1834(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn1843 github.com/goccy/linuxwasm2go/p137.Fn1843
func Fn1843(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1877 github.com/goccy/linuxwasm2go/p135.Fn1877
func Fn1877(*base.Module, int64) int64
//go:linkname Fn1884 github.com/goccy/linuxwasm2go/p135.Fn1884
func Fn1884(*base.Module, int64, int64) int32
//go:linkname Fn1885 github.com/goccy/linuxwasm2go/p135.Fn1885
func Fn1885(*base.Module, int64, int64) int32
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p137.Fn1930
func Fn1930(*base.Module, int64)
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1960 github.com/goccy/linuxwasm2go/p123.Fn1960
func Fn1960(*base.Module, int64, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2272 github.com/goccy/linuxwasm2go/p76.Fn2272
func Fn2272(*base.Module, int32)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2594 github.com/goccy/linuxwasm2go/p133.Fn2594
func Fn2594(*base.Module, int64, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p129.Fn2595
func Fn2595(*base.Module, int32, int64) int32
//go:linkname Fn2621 github.com/goccy/linuxwasm2go/p71.Fn2621
func Fn2621(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2624 github.com/goccy/linuxwasm2go/p88.Fn2624
func Fn2624(*base.Module, int64, int32, int32) int32
//go:linkname Fn2712 github.com/goccy/linuxwasm2go/p57.Fn2712
func Fn2712(*base.Module, int64)
//go:linkname Fn2720 github.com/goccy/linuxwasm2go/p63.Fn2720
func Fn2720(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2727 github.com/goccy/linuxwasm2go/p98.Fn2727
func Fn2727(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2901 github.com/goccy/linuxwasm2go/p72.Fn2901
func Fn2901(*base.Module, int64, int64, int64, int32)
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p69.Fn3171
func Fn3171(*base.Module, int64, int64)
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p100.Fn3203
func Fn3203(*base.Module, int64, int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p100.Fn3204
func Fn3204(*base.Module, int64, int64) int32
//go:linkname Fn3206 github.com/goccy/linuxwasm2go/p40.Fn3206
func Fn3206(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3216 github.com/goccy/linuxwasm2go/p132.Fn3216
func Fn3216(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p119.Fn3219
func Fn3219(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3232 github.com/goccy/linuxwasm2go/p129.Fn3232
func Fn3232(*base.Module, int64)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p84.Fn3287
func Fn3287(*base.Module, int64)
//go:linkname Fn3288 github.com/goccy/linuxwasm2go/p128.Fn3288
func Fn3288(*base.Module, int64, int64)
//go:linkname Fn3289 github.com/goccy/linuxwasm2go/p131.Fn3289
func Fn3289(*base.Module, int64)
//go:linkname Fn3390 github.com/goccy/linuxwasm2go/p121.Fn3390
func Fn3390(*base.Module, int64, int64)
//go:linkname Fn3391 github.com/goccy/linuxwasm2go/p133.Fn3391
func Fn3391(*base.Module, int64) int64
//go:linkname Fn3393 github.com/goccy/linuxwasm2go/p90.Fn3393
func Fn3393(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3427 github.com/goccy/linuxwasm2go/p134.Fn3427
func Fn3427(*base.Module, int64, int32)
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p132.Fn3428
func Fn3428(*base.Module, int64, int32)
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
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3723 github.com/goccy/linuxwasm2go/p110.Fn3723
func Fn3723(*base.Module, int64, int32, int32)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3747 github.com/goccy/linuxwasm2go/p97.Fn3747
func Fn3747(*base.Module) int64
//go:linkname Fn3750 github.com/goccy/linuxwasm2go/p112.Fn3750
func Fn3750(*base.Module, int64, int32, int32) int32
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p61.Fn3751
func Fn3751(*base.Module, int64, int32, int32) int32
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p127.Fn3752
func Fn3752(*base.Module, int64, int32)
//go:linkname Fn3758 github.com/goccy/linuxwasm2go/p68.Fn3758
func Fn3758(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3840 github.com/goccy/linuxwasm2go/p79.Fn3840
func Fn3840(*base.Module, int64, int64)
//go:linkname Fn3846 github.com/goccy/linuxwasm2go/p81.Fn3846
func Fn3846(*base.Module, int64) int64
//go:linkname Fn3850 github.com/goccy/linuxwasm2go/p90.Fn3850
func Fn3850(*base.Module, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p80.Fn4056
func Fn4056(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4073 github.com/goccy/linuxwasm2go/p101.Fn4073
func Fn4073(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p102.Fn4168
func Fn4168(*base.Module, int64, int64, int32) int32
//go:linkname Fn4199 github.com/goccy/linuxwasm2go/p127.Fn4199
func Fn4199(*base.Module, int64, int64, int32) int64
//go:linkname Fn4200 github.com/goccy/linuxwasm2go/p108.Fn4200
func Fn4200(*base.Module, int64, int64, int64) int32
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4353 github.com/goccy/linuxwasm2go/p120.Fn4353
func Fn4353(*base.Module, int64, int32)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4377 github.com/goccy/linuxwasm2go/p113.Fn4377
func Fn4377(*base.Module, int64, int64) int64
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p134.Fn4417
func Fn4417(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4426 github.com/goccy/linuxwasm2go/p92.Fn4426
func Fn4426(*base.Module, int64, int64) int64
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4461 github.com/goccy/linuxwasm2go/p93.Fn4461
func Fn4461(*base.Module, int64, int64, int64) int32
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p96.Fn4463
func Fn4463(*base.Module, int64, int64, int64)
//go:linkname Fn4468 github.com/goccy/linuxwasm2go/p132.Fn4468
func Fn4468(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4490 github.com/goccy/linuxwasm2go/p132.Fn4490
func Fn4490(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4500 github.com/goccy/linuxwasm2go/p131.Fn4500
func Fn4500(*base.Module, int32) int64
//go:linkname Fn4554 github.com/goccy/linuxwasm2go/p111.Fn4554
func Fn4554(*base.Module, int64)
//go:linkname Fn4591 github.com/goccy/linuxwasm2go/p135.Fn4591
func Fn4591(*base.Module, int64, int64, int64) int32
//go:linkname Fn4629 github.com/goccy/linuxwasm2go/p100.Fn4629
func Fn4629(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4630 github.com/goccy/linuxwasm2go/p101.Fn4630
func Fn4630(*base.Module, int64, int64, int64)
//go:linkname Fn4639 github.com/goccy/linuxwasm2go/p135.Fn4639
func Fn4639(*base.Module, int64, int64, int64)
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5071 github.com/goccy/linuxwasm2go/p133.Fn5071
func Fn5071(*base.Module, int64, int64)
//go:linkname Fn5373 github.com/goccy/linuxwasm2go/p99.Fn5373
func Fn5373(*base.Module, int64, int64, int32) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p113.Fn5993
func Fn5993(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p62.Fn6110
func Fn6110(*base.Module, int64, int64, int64) int32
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
//go:linkname Fn6549 github.com/goccy/linuxwasm2go/p77.Fn6549
func Fn6549(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p130.Fn6551
func Fn6551(*base.Module, int64)
//go:linkname Fn6571 github.com/goccy/linuxwasm2go/p53.Fn6571
func Fn6571(*base.Module, int64, int64) int32
//go:linkname Fn6636 github.com/goccy/linuxwasm2go/p116.Fn6636
func Fn6636(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6637 github.com/goccy/linuxwasm2go/p109.Fn6637
func Fn6637(*base.Module, int64, int64, int32, int64, int32, int32) int32
//go:linkname Fn7150 github.com/goccy/linuxwasm2go/p138.Fn7150
func Fn7150(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7836 github.com/goccy/linuxwasm2go/p124.Fn7836
func Fn7836(*base.Module, int64, int64) int32
//go:linkname Fn7858 github.com/goccy/linuxwasm2go/p70.Fn7858
func Fn7858(*base.Module, int64, int64) int32
//go:linkname Fn7861 github.com/goccy/linuxwasm2go/p27.Fn7861
func Fn7861(*base.Module, int64, int64, int64) int32
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p108.Fn7964
func Fn7964(*base.Module, int64, int64) int32
//go:linkname Fn7968 github.com/goccy/linuxwasm2go/p135.Fn7968
func Fn7968(*base.Module, int64, int64) int32
//go:linkname Fn7981 github.com/goccy/linuxwasm2go/p134.Fn7981
func Fn7981(*base.Module, int64) int32
//go:linkname Fn8028 github.com/goccy/linuxwasm2go/p135.Fn8028
func Fn8028(*base.Module, int64, int32) int32
//go:linkname Fn8031 github.com/goccy/linuxwasm2go/p135.Fn8031
func Fn8031(*base.Module, int64, int32) int32
//go:linkname Fn8038 github.com/goccy/linuxwasm2go/p136.Fn8038
func Fn8038(*base.Module, int64, int64)
//go:linkname Fn8065 github.com/goccy/linuxwasm2go/p134.Fn8065
func Fn8065(*base.Module, int64)
//go:linkname Fn8094 github.com/goccy/linuxwasm2go/p65.Fn8094
func Fn8094(*base.Module, int64, int64, int32, int64, int64, int32, int64, int64) int32
//go:linkname Fn8110 github.com/goccy/linuxwasm2go/p111.Fn8110
func Fn8110(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8127 github.com/goccy/linuxwasm2go/p126.Fn8127
func Fn8127(*base.Module, int64, int64)
//go:linkname Fn8204 github.com/goccy/linuxwasm2go/p135.Fn8204
func Fn8204(*base.Module, int64, int64)
//go:linkname Fn8212 github.com/goccy/linuxwasm2go/p137.Fn8212
func Fn8212(*base.Module, int64) int32
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8657 github.com/goccy/linuxwasm2go/p135.Fn8657
func Fn8657(*base.Module, int64) int32
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8716 github.com/goccy/linuxwasm2go/p46.Fn8716
func Fn8716(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8720 github.com/goccy/linuxwasm2go/p122.Fn8720
func Fn8720(*base.Module, int64, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8778 github.com/goccy/linuxwasm2go/p87.Fn8778
func Fn8778(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8830 github.com/goccy/linuxwasm2go/p127.Fn8830
func Fn8830(*base.Module, int64, int64) int64
//go:linkname Fn8833 github.com/goccy/linuxwasm2go/p134.Fn8833
func Fn8833(*base.Module, int64)
//go:linkname Fn8835 github.com/goccy/linuxwasm2go/p66.Fn8835
func Fn8835(*base.Module, int64, int64) int64
//go:linkname Fn8843 github.com/goccy/linuxwasm2go/p90.Fn8843
func Fn8843(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8846 github.com/goccy/linuxwasm2go/p98.Fn8846
func Fn8846(*base.Module, int64, int64, int64)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8915 github.com/goccy/linuxwasm2go/p125.Fn8915
func Fn8915(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8956 github.com/goccy/linuxwasm2go/p101.Fn8956
func Fn8956(*base.Module, int64, int64) int32
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p58.Fn9055
func Fn9055(*base.Module, int64, int32)
//go:linkname Fn9060 github.com/goccy/linuxwasm2go/p132.Fn9060
func Fn9060(*base.Module, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9376 github.com/goccy/linuxwasm2go/p104.Fn9376
func Fn9376(*base.Module) int64
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn9448 github.com/goccy/linuxwasm2go/p128.Fn9448
func Fn9448(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10068 github.com/goccy/linuxwasm2go/p111.Fn10068
func Fn10068(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10211 github.com/goccy/linuxwasm2go/p98.Fn10211
func Fn10211(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p136.Fn10357
func Fn10357(*base.Module, int64)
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
//go:linkname Fn11474 github.com/goccy/linuxwasm2go/p106.Fn11474
func Fn11474(*base.Module, int64, int32)
//go:linkname Fn11883 github.com/goccy/linuxwasm2go/p119.Fn11883
func Fn11883(*base.Module, int64, int32, int64) int64
//go:linkname Fn11884 github.com/goccy/linuxwasm2go/p131.Fn11884
func Fn11884(*base.Module, int64)
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p104.Fn11892
func Fn11892(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11896 github.com/goccy/linuxwasm2go/p92.Fn11896
func Fn11896(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p123.Fn11898
func Fn11898(*base.Module, int32, int64, int32) int32
//go:linkname Fn11902 github.com/goccy/linuxwasm2go/p98.Fn11902
func Fn11902(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn11905 github.com/goccy/linuxwasm2go/p121.Fn11905
func Fn11905(*base.Module, int32, int64, int32) int32
//go:linkname Fn11907 github.com/goccy/linuxwasm2go/p119.Fn11907
func Fn11907(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn11910 github.com/goccy/linuxwasm2go/p112.Fn11910
func Fn11910(*base.Module, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p120.Fn11912
func Fn11912(*base.Module, int32, int64, int64, int32, int64, int64) int32
//go:linkname Fn11914 github.com/goccy/linuxwasm2go/p114.Fn11914
func Fn11914(*base.Module, int32, int32, int32, int64, int32) int32
//go:linkname Fn11916 github.com/goccy/linuxwasm2go/p81.Fn11916
func Fn11916(*base.Module, int32, int32, int32, int64, int64) int32
//go:linkname Fn11919 github.com/goccy/linuxwasm2go/p71.Fn11919
func Fn11919(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn11921 github.com/goccy/linuxwasm2go/p114.Fn11921
func Fn11921(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11923 github.com/goccy/linuxwasm2go/p88.Fn11923
func Fn11923(*base.Module, int32, int64, int32, int32, int32) int32
//go:linkname Fn11926 github.com/goccy/linuxwasm2go/p91.Fn11926
func Fn11926(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn11929 github.com/goccy/linuxwasm2go/p88.Fn11929
func Fn11929(*base.Module, int32, int64, int32, int32, int64) int32
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12068 github.com/goccy/linuxwasm2go/p121.Fn12068
func Fn12068(*base.Module, int64)
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12106 github.com/goccy/linuxwasm2go/p118.Fn12106
func Fn12106(*base.Module, int64)
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12272 github.com/goccy/linuxwasm2go/p136.Fn12272
func Fn12272(*base.Module, int64, int64, int64)
//go:linkname Fn12320 github.com/goccy/linuxwasm2go/p93.Fn12320
func Fn12320(*base.Module, int64)
//go:linkname Fn12396 github.com/goccy/linuxwasm2go/p119.Fn12396
func Fn12396(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12402 github.com/goccy/linuxwasm2go/p125.Fn12402
func Fn12402(*base.Module, int64)
//go:linkname Fn12509 github.com/goccy/linuxwasm2go/p121.Fn12509
func Fn12509(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12790 github.com/goccy/linuxwasm2go/p123.Fn12790
func Fn12790(*base.Module, int64)
//go:linkname Fn12798 github.com/goccy/linuxwasm2go/p129.Fn12798
func Fn12798(*base.Module, int64)
//go:linkname Fn13025 github.com/goccy/linuxwasm2go/p113.Fn13025
func Fn13025(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13111 github.com/goccy/linuxwasm2go/p120.Fn13111
func Fn13111(*base.Module, int64, int32, int32, int32)
//go:linkname Fn13124 github.com/goccy/linuxwasm2go/p130.Fn13124
func Fn13124(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn13154 github.com/goccy/linuxwasm2go/p131.Fn13154
func Fn13154(*base.Module, int64, int32, int32, int64, int32, int32) int64
//go:linkname Fn13471 github.com/goccy/linuxwasm2go/p87.Fn13471
func Fn13471(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p137.Fn13965
func Fn13965(*base.Module, int64)
//go:linkname Fn14470 github.com/goccy/linuxwasm2go/p126.Fn14470
func Fn14470(*base.Module, int64)
//go:linkname Fn14565 github.com/goccy/linuxwasm2go/p94.Fn14565
func Fn14565(*base.Module, int64, int64, int32)
//go:linkname Fn15274 github.com/goccy/linuxwasm2go/p131.Fn15274
func Fn15274(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15770 github.com/goccy/linuxwasm2go/p97.Fn15770
func Fn15770(*base.Module, int64, int32)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15907 github.com/goccy/linuxwasm2go/p119.Fn15907
func Fn15907(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16320 github.com/goccy/linuxwasm2go/p108.Fn16320
func Fn16320(*base.Module, int64) int64
//go:linkname Fn16321 github.com/goccy/linuxwasm2go/p99.Fn16321
func Fn16321(*base.Module, int64) int64
//go:linkname Fn16342 github.com/goccy/linuxwasm2go/p111.Fn16342
func Fn16342(*base.Module, int64, int64, int64) int32
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16371 github.com/goccy/linuxwasm2go/p81.Fn16371
func Fn16371(*base.Module, int64, int64, int64)
//go:linkname Fn16375 github.com/goccy/linuxwasm2go/p100.Fn16375
func Fn16375(*base.Module, int64, int64, int64)
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16415 github.com/goccy/linuxwasm2go/p23.Fn16415
func Fn16415(*base.Module, int64, int64, int32) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16574 github.com/goccy/linuxwasm2go/p94.Fn16574
func Fn16574(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn16577 github.com/goccy/linuxwasm2go/p74.Fn16577
func Fn16577(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17976 github.com/goccy/linuxwasm2go/p138.Fn17976
func Fn17976(*base.Module, int64, int64, int64)
