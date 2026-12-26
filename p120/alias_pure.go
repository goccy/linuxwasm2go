//go:build !(linux || darwin) || !arm64 && !amd64

package p120

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn160 github.com/goccy/linuxwasm2go/p136.Fn160
func Fn160(*base.Module) int64
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn220 github.com/goccy/linuxwasm2go/p138.Fn220
func Fn220(*base.Module, int32)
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
//go:linkname Fn397 github.com/goccy/linuxwasm2go/p61.Fn397
func Fn397(*base.Module, int64) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn428 github.com/goccy/linuxwasm2go/p133.Fn428
func Fn428(*base.Module, int32, int32)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn464 github.com/goccy/linuxwasm2go/p101.Fn464
func Fn464(*base.Module, int64) int64
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p103.Fn505
func Fn505(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p80.Fn511
func Fn511(*base.Module, int64, int32, int64, int64, int64, int32, int64) int32
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn569 github.com/goccy/linuxwasm2go/p84.Fn569
func Fn569(*base.Module, int32, int64, int64, int32, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p111.Fn593
func Fn593(*base.Module, int64, int64, int64)
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p94.Fn597
func Fn597(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn622 github.com/goccy/linuxwasm2go/p100.Fn622
func Fn622(*base.Module, int64, int64, int64) int32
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
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p103.Fn728
func Fn728(*base.Module, int64, int32) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn734 github.com/goccy/linuxwasm2go/p100.Fn734
func Fn734(*base.Module, int64, int32, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn762 github.com/goccy/linuxwasm2go/p95.Fn762
func Fn762(*base.Module, int64, int64, int64) int64
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p100.Fn763
func Fn763(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p136.Fn917
func Fn917(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn925 github.com/goccy/linuxwasm2go/p127.Fn925
func Fn925(*base.Module, int64)
//go:linkname Fn936 github.com/goccy/linuxwasm2go/p124.Fn936
func Fn936(*base.Module, int64, int64)
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p100.Fn1080
func Fn1080(*base.Module, int64, int32) int64
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p97.Fn1081
func Fn1081(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1103 github.com/goccy/linuxwasm2go/p137.Fn1103
func Fn1103(*base.Module, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p133.Fn1402
func Fn1402(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1458 github.com/goccy/linuxwasm2go/p91.Fn1458
func Fn1458(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn1459 github.com/goccy/linuxwasm2go/p97.Fn1459
func Fn1459(*base.Module, int64)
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
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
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
//go:linkname Fn1525 github.com/goccy/linuxwasm2go/p127.Fn1525
func Fn1525(*base.Module, int64) int32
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
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1659 github.com/goccy/linuxwasm2go/p137.Fn1659
func Fn1659(*base.Module, int32) int64
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p102.Fn1742
func Fn1742(*base.Module, int64)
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
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1844 github.com/goccy/linuxwasm2go/p116.Fn1844
func Fn1844(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn1853 github.com/goccy/linuxwasm2go/p127.Fn1853
func Fn1853(*base.Module, int64, int64)
//go:linkname Fn1854 github.com/goccy/linuxwasm2go/p102.Fn1854
func Fn1854(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p133.Fn1873
func Fn1873(*base.Module, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1883 github.com/goccy/linuxwasm2go/p136.Fn1883
func Fn1883(*base.Module, int64, int64) int32
//go:linkname Fn1885 github.com/goccy/linuxwasm2go/p135.Fn1885
func Fn1885(*base.Module, int64, int64) int32
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1922 github.com/goccy/linuxwasm2go/p128.Fn1922
func Fn1922(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p99.Fn1927
func Fn1927(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p136.Fn1988
func Fn1988(*base.Module) int64
//go:linkname Fn2042 github.com/goccy/linuxwasm2go/p11.Fn2042
func Fn2042(*base.Module, int64, int32, int64)
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2188 github.com/goccy/linuxwasm2go/p122.Fn2188
func Fn2188(*base.Module, int64)
//go:linkname Fn2195 github.com/goccy/linuxwasm2go/p130.Fn2195
func Fn2195(*base.Module)
//go:linkname Fn2266 github.com/goccy/linuxwasm2go/p97.Fn2266
func Fn2266(*base.Module, int64, int32, int32, int64, int64, int64) int32
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p126.Fn2318
func Fn2318(*base.Module, int64)
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p84.Fn2364
func Fn2364(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2753 github.com/goccy/linuxwasm2go/p106.Fn2753
func Fn2753(*base.Module, int64, int32) int64
//go:linkname Fn2795 github.com/goccy/linuxwasm2go/p110.Fn2795
func Fn2795(*base.Module, int64, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2911 github.com/goccy/linuxwasm2go/p79.Fn2911
func Fn2911(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn3001 github.com/goccy/linuxwasm2go/p136.Fn3001
func Fn3001(*base.Module, int64) int64
//go:linkname Fn3005 github.com/goccy/linuxwasm2go/p119.Fn3005
func Fn3005(*base.Module, int64) int32
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p56.Fn3098
func Fn3098(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p69.Fn3171
func Fn3171(*base.Module, int64, int64)
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p70.Fn3301
func Fn3301(*base.Module, int64, int64, int64) int32
//go:linkname Fn3356 github.com/goccy/linuxwasm2go/p63.Fn3356
func Fn3356(*base.Module, int64) int64
//go:linkname Fn3371 github.com/goccy/linuxwasm2go/p137.Fn3371
func Fn3371(*base.Module, int64, int32) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p134.Fn3382
func Fn3382(*base.Module, int64, int64) int32
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p134.Fn3383
func Fn3383(*base.Module, int64, int64) int32
//go:linkname Fn3385 github.com/goccy/linuxwasm2go/p131.Fn3385
func Fn3385(*base.Module, int64, int64, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p132.Fn3428
func Fn3428(*base.Module, int64, int32)
//go:linkname Fn3439 github.com/goccy/linuxwasm2go/p103.Fn3439
func Fn3439(*base.Module)
//go:linkname Fn3479 github.com/goccy/linuxwasm2go/p102.Fn3479
func Fn3479(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn3482 github.com/goccy/linuxwasm2go/p102.Fn3482
func Fn3482(*base.Module, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p122.Fn3485
func Fn3485(*base.Module, int64, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p58.Fn3486
func Fn3486(*base.Module, int64, int64, int64, int64, int32)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3492 github.com/goccy/linuxwasm2go/p52.Fn3492
func Fn3492(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3501 github.com/goccy/linuxwasm2go/p63.Fn3501
func Fn3501(*base.Module, int64, int64, int32, int32, int32) int32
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
//go:linkname Fn3534 github.com/goccy/linuxwasm2go/p95.Fn3534
func Fn3534(*base.Module, int64) int32
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3785 github.com/goccy/linuxwasm2go/p121.Fn3785
func Fn3785(*base.Module, int64)
//go:linkname Fn3932 github.com/goccy/linuxwasm2go/p130.Fn3932
func Fn3932(*base.Module, int64, int64) int32
//go:linkname Fn3978 github.com/goccy/linuxwasm2go/p93.Fn3978
func Fn3978(*base.Module, int32, int32, int64, int64, int64) int64
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3994 github.com/goccy/linuxwasm2go/p113.Fn3994
func Fn3994(*base.Module, int64, int64, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p118.Fn4005
func Fn4005(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p117.Fn4015
func Fn4015(*base.Module, int64, int32) int32
//go:linkname Fn4022 github.com/goccy/linuxwasm2go/p93.Fn4022
func Fn4022(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p80.Fn4056
func Fn4056(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p99.Fn4071
func Fn4071(*base.Module, int64, int32, int64, int64)
//go:linkname Fn4134 github.com/goccy/linuxwasm2go/p125.Fn4134
func Fn4134(*base.Module, int64)
//go:linkname Fn4144 github.com/goccy/linuxwasm2go/p62.Fn4144
func Fn4144(*base.Module, int64, int64) int64
//go:linkname Fn4164 github.com/goccy/linuxwasm2go/p131.Fn4164
func Fn4164(*base.Module, int64, int32) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p125.Fn4177
func Fn4177(*base.Module, int64, int64, int32) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4326 github.com/goccy/linuxwasm2go/p136.Fn4326
func Fn4326(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4331 github.com/goccy/linuxwasm2go/p86.Fn4331
func Fn4331(*base.Module, int64) int64
//go:linkname Fn4333 github.com/goccy/linuxwasm2go/p121.Fn4333
func Fn4333(*base.Module, int64, int64) int32
//go:linkname Fn4340 github.com/goccy/linuxwasm2go/p116.Fn4340
func Fn4340(*base.Module, int64)
//go:linkname Fn4341 github.com/goccy/linuxwasm2go/p117.Fn4341
func Fn4341(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4357 github.com/goccy/linuxwasm2go/p136.Fn4357
func Fn4357(*base.Module, int64, int64) int32
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p136.Fn4366
func Fn4366(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p98.Fn4370
func Fn4370(*base.Module, int64, int64)
//go:linkname Fn4373 github.com/goccy/linuxwasm2go/p102.Fn4373
func Fn4373(*base.Module, int64) int64
//go:linkname Fn4409 github.com/goccy/linuxwasm2go/p125.Fn4409
func Fn4409(*base.Module, int64, int64)
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p117.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn4428 github.com/goccy/linuxwasm2go/p123.Fn4428
func Fn4428(*base.Module, int64) int64
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4430 github.com/goccy/linuxwasm2go/p130.Fn4430
func Fn4430(*base.Module, int64) int64
//go:linkname Fn4433 github.com/goccy/linuxwasm2go/p121.Fn4433
func Fn4433(*base.Module, int64, int64)
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p89.Fn4442
func Fn4442(*base.Module, int64, int32) int32
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4557 github.com/goccy/linuxwasm2go/p124.Fn4557
func Fn4557(*base.Module, int64)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p135.Fn4692
func Fn4692(*base.Module, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4826 github.com/goccy/linuxwasm2go/p101.Fn4826
func Fn4826(*base.Module, int64, int64) int32
//go:linkname Fn4838 github.com/goccy/linuxwasm2go/p109.Fn4838
func Fn4838(*base.Module, int64, int64, int32) int64
//go:linkname Fn4851 github.com/goccy/linuxwasm2go/p109.Fn4851
func Fn4851(*base.Module, int64, int64) int32
//go:linkname Fn4852 github.com/goccy/linuxwasm2go/p122.Fn4852
func Fn4852(*base.Module, int32, int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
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
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5076 github.com/goccy/linuxwasm2go/p124.Fn5076
func Fn5076(*base.Module, int64)
//go:linkname Fn5272 github.com/goccy/linuxwasm2go/p45.Fn5272
func Fn5272(*base.Module, int64) int32
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5790 github.com/goccy/linuxwasm2go/p135.Fn5790
func Fn5790(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5805 github.com/goccy/linuxwasm2go/p135.Fn5805
func Fn5805(*base.Module, int64)
//go:linkname Fn5812 github.com/goccy/linuxwasm2go/p96.Fn5812
func Fn5812(*base.Module, int64, int32)
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p130.Fn5821
func Fn5821(*base.Module, int64)
//go:linkname Fn5845 github.com/goccy/linuxwasm2go/p136.Fn5845
func Fn5845(*base.Module, int64, int64) int64
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p137.Fn5846
func Fn5846(*base.Module, int64)
//go:linkname Fn5866 github.com/goccy/linuxwasm2go/p116.Fn5866
func Fn5866(*base.Module, int64, int64, int64) int32
//go:linkname Fn5867 github.com/goccy/linuxwasm2go/p137.Fn5867
func Fn5867(*base.Module, int64, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5914 github.com/goccy/linuxwasm2go/p130.Fn5914
func Fn5914(*base.Module, int64)
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p128.Fn5924
func Fn5924(*base.Module, int64)
//go:linkname Fn5959 github.com/goccy/linuxwasm2go/p57.Fn5959
func Fn5959(*base.Module, int64, int32, int32) int64
//go:linkname Fn5992 github.com/goccy/linuxwasm2go/p126.Fn5992
func Fn5992(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p38.Fn6152
func Fn6152(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn6221 github.com/goccy/linuxwasm2go/p44.Fn6221
func Fn6221(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn6253 github.com/goccy/linuxwasm2go/p56.Fn6253
func Fn6253(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn6287 github.com/goccy/linuxwasm2go/p87.Fn6287
func Fn6287(*base.Module, int64) int32
//go:linkname Fn6313 github.com/goccy/linuxwasm2go/p137.Fn6313
func Fn6313(*base.Module, int64, int64, int32) int64
//go:linkname Fn6314 github.com/goccy/linuxwasm2go/p130.Fn6314
func Fn6314(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p126.Fn6332
func Fn6332(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6356 github.com/goccy/linuxwasm2go/p79.Fn6356
func Fn6356(*base.Module, int64)
//go:linkname Fn6473 github.com/goccy/linuxwasm2go/p49.Fn6473
func Fn6473(*base.Module, int64, int64) int32
//go:linkname Fn6476 github.com/goccy/linuxwasm2go/p103.Fn6476
func Fn6476(*base.Module, int64)
//go:linkname Fn6477 github.com/goccy/linuxwasm2go/p123.Fn6477
func Fn6477(*base.Module, int64, int32, int32) int32
//go:linkname Fn6478 github.com/goccy/linuxwasm2go/p129.Fn6478
func Fn6478(*base.Module, int64, int32, int32) int32
//go:linkname Fn6479 github.com/goccy/linuxwasm2go/p129.Fn6479
func Fn6479(*base.Module, int64)
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p124.Fn6507
func Fn6507(*base.Module, int64, int32)
//go:linkname Fn6535 github.com/goccy/linuxwasm2go/p70.Fn6535
func Fn6535(*base.Module, int64, int32) int32
//go:linkname Fn6650 github.com/goccy/linuxwasm2go/p89.Fn6650
func Fn6650(*base.Module, int64, int64) int32
//go:linkname Fn6652 github.com/goccy/linuxwasm2go/p56.Fn6652
func Fn6652(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6656 github.com/goccy/linuxwasm2go/p67.Fn6656
func Fn6656(*base.Module, int64, int64, int32) int32
//go:linkname Fn6657 github.com/goccy/linuxwasm2go/p79.Fn6657
func Fn6657(*base.Module, int64, int32)
//go:linkname Fn6680 github.com/goccy/linuxwasm2go/p117.Fn6680
func Fn6680(*base.Module, int64, int64) int32
//go:linkname Fn6685 github.com/goccy/linuxwasm2go/p118.Fn6685
func Fn6685(*base.Module, int64, int64)
//go:linkname Fn6687 github.com/goccy/linuxwasm2go/p124.Fn6687
func Fn6687(*base.Module, int64, int64) int64
//go:linkname Fn6688 github.com/goccy/linuxwasm2go/p66.Fn6688
func Fn6688(*base.Module, int64, int64) int32
//go:linkname Fn6718 github.com/goccy/linuxwasm2go/p101.Fn6718
func Fn6718(*base.Module, int64, int32, int32) int32
//go:linkname Fn6741 github.com/goccy/linuxwasm2go/p40.Fn6741
func Fn6741(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn7409 github.com/goccy/linuxwasm2go/p89.Fn7409
func Fn7409(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7780 github.com/goccy/linuxwasm2go/p80.Fn7780
func Fn7780(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7858 github.com/goccy/linuxwasm2go/p70.Fn7858
func Fn7858(*base.Module, int64, int64) int32
//go:linkname Fn7893 github.com/goccy/linuxwasm2go/p108.Fn7893
func Fn7893(*base.Module, int64, int64, int32) int32
//go:linkname Fn7894 github.com/goccy/linuxwasm2go/p134.Fn7894
func Fn7894(*base.Module, int64) int32
//go:linkname Fn7898 github.com/goccy/linuxwasm2go/p98.Fn7898
func Fn7898(*base.Module, int64) int64
//go:linkname Fn7899 github.com/goccy/linuxwasm2go/p128.Fn7899
func Fn7899(*base.Module, int64) int64
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p108.Fn7964
func Fn7964(*base.Module, int64, int64) int32
//go:linkname Fn7969 github.com/goccy/linuxwasm2go/p135.Fn7969
func Fn7969(*base.Module, int64) int32
//go:linkname Fn7982 github.com/goccy/linuxwasm2go/p134.Fn7982
func Fn7982(*base.Module, int64) int32
//go:linkname Fn7986 github.com/goccy/linuxwasm2go/p134.Fn7986
func Fn7986(*base.Module, int64, int64, int64) int32
//go:linkname Fn8001 github.com/goccy/linuxwasm2go/p134.Fn8001
func Fn8001(*base.Module, int64)
//go:linkname Fn8008 github.com/goccy/linuxwasm2go/p135.Fn8008
func Fn8008(*base.Module, int64) int32
//go:linkname Fn8009 github.com/goccy/linuxwasm2go/p134.Fn8009
func Fn8009(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p134.Fn8022
func Fn8022(*base.Module, int64, int64)
//go:linkname Fn8030 github.com/goccy/linuxwasm2go/p134.Fn8030
func Fn8030(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8195 github.com/goccy/linuxwasm2go/p102.Fn8195
func Fn8195(*base.Module, int64, int32) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8679 github.com/goccy/linuxwasm2go/p131.Fn8679
func Fn8679(*base.Module, int64)
//go:linkname Fn8680 github.com/goccy/linuxwasm2go/p99.Fn8680
func Fn8680(*base.Module, int64, int32, int32) int32
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8775 github.com/goccy/linuxwasm2go/p84.Fn8775
func Fn8775(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p131.Fn8793
func Fn8793(*base.Module, int64, int32, int64) int32
//go:linkname Fn8815 github.com/goccy/linuxwasm2go/p38.Fn8815
func Fn8815(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p123.Fn8917
func Fn8917(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn9496 github.com/goccy/linuxwasm2go/p133.Fn9496
func Fn9496(*base.Module, int64)
//go:linkname Fn9543 github.com/goccy/linuxwasm2go/p72.Fn9543
func Fn9543(*base.Module, int64)
//go:linkname Fn9574 github.com/goccy/linuxwasm2go/p119.Fn9574
func Fn9574(*base.Module, int64, int64, int64)
//go:linkname Fn9577 github.com/goccy/linuxwasm2go/p118.Fn9577
func Fn9577(*base.Module, int64, int64, int64) int32
//go:linkname Fn9696 github.com/goccy/linuxwasm2go/p131.Fn9696
func Fn9696(*base.Module, int64, int32) int64
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10219 github.com/goccy/linuxwasm2go/p100.Fn10219
func Fn10219(*base.Module, int64, int64, int64)
//go:linkname Fn10492 github.com/goccy/linuxwasm2go/p79.Fn10492
func Fn10492(*base.Module, int64, int64, int64) int64
//go:linkname Fn10548 github.com/goccy/linuxwasm2go/p32.Fn10548
func Fn10548(*base.Module, int64, int64, int64, int64, int32, int32) int64
//go:linkname Fn10614 github.com/goccy/linuxwasm2go/p115.Fn10614
func Fn10614(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn10615 github.com/goccy/linuxwasm2go/p100.Fn10615
func Fn10615(*base.Module, int64, int32, int32) int32
//go:linkname Fn10620 github.com/goccy/linuxwasm2go/p119.Fn10620
func Fn10620(*base.Module, int64)
//go:linkname Fn10750 github.com/goccy/linuxwasm2go/p118.Fn10750
func Fn10750(*base.Module, int64)
//go:linkname Fn10784 github.com/goccy/linuxwasm2go/p133.Fn10784
func Fn10784(*base.Module, int64, int32) int32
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
//go:linkname Fn10830 github.com/goccy/linuxwasm2go/p57.Fn10830
func Fn10830(*base.Module, int64, int32) int32
//go:linkname Fn10965 github.com/goccy/linuxwasm2go/p92.Fn10965
func Fn10965(*base.Module, int64) int32
//go:linkname Fn11074 github.com/goccy/linuxwasm2go/p101.Fn11074
func Fn11074(*base.Module, int64, int64, int64)
//go:linkname Fn11145 github.com/goccy/linuxwasm2go/p131.Fn11145
func Fn11145(*base.Module, int64)
//go:linkname Fn11148 github.com/goccy/linuxwasm2go/p134.Fn11148
func Fn11148(*base.Module, int64, int64)
//go:linkname Fn11149 github.com/goccy/linuxwasm2go/p116.Fn11149
func Fn11149(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p85.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11689 github.com/goccy/linuxwasm2go/p68.Fn11689
func Fn11689(*base.Module, int64, int64) int32
//go:linkname Fn11849 github.com/goccy/linuxwasm2go/p42.Fn11849
func Fn11849(*base.Module, int64) int32
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11986 github.com/goccy/linuxwasm2go/p129.Fn11986
func Fn11986(*base.Module, int64, int32, int32) int64
//go:linkname Fn11988 github.com/goccy/linuxwasm2go/p95.Fn11988
func Fn11988(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn11994 github.com/goccy/linuxwasm2go/p102.Fn11994
func Fn11994(*base.Module, int64, int64)
//go:linkname Fn12021 github.com/goccy/linuxwasm2go/p91.Fn12021
func Fn12021(*base.Module, int64, int64, int32)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12048 github.com/goccy/linuxwasm2go/p115.Fn12048
func Fn12048(*base.Module, int64, int32) int64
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
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12080 github.com/goccy/linuxwasm2go/p126.Fn12080
func Fn12080(*base.Module, int64, int32) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12106 github.com/goccy/linuxwasm2go/p118.Fn12106
func Fn12106(*base.Module, int64)
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12124 github.com/goccy/linuxwasm2go/p59.Fn12124
func Fn12124(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12180 github.com/goccy/linuxwasm2go/p104.Fn12180
func Fn12180(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12223 github.com/goccy/linuxwasm2go/p137.Fn12223
func Fn12223(*base.Module)
//go:linkname Fn12244 github.com/goccy/linuxwasm2go/p130.Fn12244
func Fn12244(*base.Module, int64, int64) int32
//go:linkname Fn12247 github.com/goccy/linuxwasm2go/p119.Fn12247
func Fn12247(*base.Module, int64)
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12314 github.com/goccy/linuxwasm2go/p92.Fn12314
func Fn12314(*base.Module, int64, int64, int64)
//go:linkname Fn12317 github.com/goccy/linuxwasm2go/p114.Fn12317
func Fn12317(*base.Module, int64)
//go:linkname Fn12320 github.com/goccy/linuxwasm2go/p93.Fn12320
func Fn12320(*base.Module, int64)
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12437 github.com/goccy/linuxwasm2go/p113.Fn12437
func Fn12437(*base.Module, int64, int64, int64) int64
//go:linkname Fn12559 github.com/goccy/linuxwasm2go/p100.Fn12559
func Fn12559(*base.Module, int64)
//go:linkname Fn12573 github.com/goccy/linuxwasm2go/p67.Fn12573
func Fn12573(*base.Module, int64, int64) int64
//go:linkname Fn12782 github.com/goccy/linuxwasm2go/p106.Fn12782
func Fn12782(*base.Module, int64)
//go:linkname Fn12790 github.com/goccy/linuxwasm2go/p123.Fn12790
func Fn12790(*base.Module, int64)
//go:linkname Fn12791 github.com/goccy/linuxwasm2go/p135.Fn12791
func Fn12791(*base.Module, int64)
//go:linkname Fn12793 github.com/goccy/linuxwasm2go/p138.Fn12793
func Fn12793(*base.Module, int64) int32
//go:linkname Fn12981 github.com/goccy/linuxwasm2go/p107.Fn12981
func Fn12981(*base.Module, int64)
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13154 github.com/goccy/linuxwasm2go/p131.Fn13154
func Fn13154(*base.Module, int64, int32, int32, int64, int32, int32) int64
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13944 github.com/goccy/linuxwasm2go/p102.Fn13944
func Fn13944(*base.Module, int64, int64, int32)
//go:linkname Fn13991 github.com/goccy/linuxwasm2go/p73.Fn13991
func Fn13991(*base.Module, int64, int64) int64
//go:linkname Fn14025 github.com/goccy/linuxwasm2go/p136.Fn14025
func Fn14025(*base.Module, int64, int64, int64) int32
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p34.Fn14051
func Fn14051(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn14055 github.com/goccy/linuxwasm2go/p44.Fn14055
func Fn14055(*base.Module, int64, int32, int32, int64, int64) int32
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p40.Fn14246
func Fn14246(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14436 github.com/goccy/linuxwasm2go/p53.Fn14436
func Fn14436(*base.Module, int64, int64) int32
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p81.Fn14461
func Fn14461(*base.Module, int64, int64)
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p69.Fn14571
func Fn14571(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn14650 github.com/goccy/linuxwasm2go/p74.Fn14650
func Fn14650(*base.Module, int64, int64, int32) int32
//go:linkname Fn14700 github.com/goccy/linuxwasm2go/p92.Fn14700
func Fn14700(*base.Module, int64, int64) int32
//go:linkname Fn14970 github.com/goccy/linuxwasm2go/p114.Fn14970
func Fn14970(*base.Module, int64, int64, int32) int64
//go:linkname Fn14973 github.com/goccy/linuxwasm2go/p91.Fn14973
func Fn14973(*base.Module, int64, int64)
//go:linkname Fn14975 github.com/goccy/linuxwasm2go/p79.Fn14975
func Fn14975(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14976 github.com/goccy/linuxwasm2go/p125.Fn14976
func Fn14976(*base.Module, int64, int64)
//go:linkname Fn14977 github.com/goccy/linuxwasm2go/p132.Fn14977
func Fn14977(*base.Module, int64, int64, int32)
//go:linkname Fn15243 github.com/goccy/linuxwasm2go/p137.Fn15243
func Fn15243(*base.Module, int64) int32
//go:linkname Fn15264 github.com/goccy/linuxwasm2go/p86.Fn15264
func Fn15264(*base.Module, int64, int64) int32
//go:linkname Fn15282 github.com/goccy/linuxwasm2go/p128.Fn15282
func Fn15282(*base.Module, int64, int32)
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15661 github.com/goccy/linuxwasm2go/p134.Fn15661
func Fn15661(*base.Module, int64)
//go:linkname Fn15774 github.com/goccy/linuxwasm2go/p119.Fn15774
func Fn15774(*base.Module, int64, int32)
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p101.Fn15778
func Fn15778(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p125.Fn15909
func Fn15909(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15951 github.com/goccy/linuxwasm2go/p53.Fn15951
func Fn15951(*base.Module, int64) int32
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15984 github.com/goccy/linuxwasm2go/p132.Fn15984
func Fn15984(*base.Module, int64) int32
//go:linkname Fn15994 github.com/goccy/linuxwasm2go/p133.Fn15994
func Fn15994(*base.Module, int64)
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16178 github.com/goccy/linuxwasm2go/p92.Fn16178
func Fn16178(*base.Module, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16278 github.com/goccy/linuxwasm2go/p133.Fn16278
func Fn16278(*base.Module, int64)
//go:linkname Fn16279 github.com/goccy/linuxwasm2go/p122.Fn16279
func Fn16279(*base.Module, int64) int64
//go:linkname Fn16286 github.com/goccy/linuxwasm2go/p131.Fn16286
func Fn16286(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16288 github.com/goccy/linuxwasm2go/p123.Fn16288
func Fn16288(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16307 github.com/goccy/linuxwasm2go/p138.Fn16307
func Fn16307(*base.Module, int64, int32)
//go:linkname Fn16353 github.com/goccy/linuxwasm2go/p82.Fn16353
func Fn16353(*base.Module, int64, int64, int64) int64
//go:linkname Fn16359 github.com/goccy/linuxwasm2go/p127.Fn16359
func Fn16359(*base.Module, int64, int64)
//go:linkname Fn16364 github.com/goccy/linuxwasm2go/p110.Fn16364
func Fn16364(*base.Module, int64, int64) int64
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16419 github.com/goccy/linuxwasm2go/p20.Fn16419
func Fn16419(*base.Module, int64, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16435 github.com/goccy/linuxwasm2go/p136.Fn16435
func Fn16435(*base.Module, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17804 github.com/goccy/linuxwasm2go/p93.Fn17804
func Fn17804(*base.Module, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17819 github.com/goccy/linuxwasm2go/p56.Fn17819
func Fn17819(*base.Module, int64, int64, int32)
//go:linkname Fn17929 github.com/goccy/linuxwasm2go/p75.Fn17929
func Fn17929(*base.Module, int64)
