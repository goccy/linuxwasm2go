//go:build !(linux || darwin) || !arm64 && !amd64

package p7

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
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn245 github.com/goccy/linuxwasm2go/p81.Fn245
func Fn245(*base.Module)
//go:linkname Fn257 github.com/goccy/linuxwasm2go/p135.Fn257
func Fn257(*base.Module) int64
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn397 github.com/goccy/linuxwasm2go/p61.Fn397
func Fn397(*base.Module, int64) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn442 github.com/goccy/linuxwasm2go/p89.Fn442
func Fn442(*base.Module, int32, int64, int32, int64, int64, int32) int32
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
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p88.Fn802
func Fn802(*base.Module, int64) int32
//go:linkname Fn871 github.com/goccy/linuxwasm2go/p93.Fn871
func Fn871(*base.Module, int64, int64, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p131.Fn921
func Fn921(*base.Module, int64, int32)
//go:linkname Fn949 github.com/goccy/linuxwasm2go/p137.Fn949
func Fn949(*base.Module, int64)
//go:linkname Fn950 github.com/goccy/linuxwasm2go/p85.Fn950
func Fn950(*base.Module, int64, int64)
//go:linkname Fn954 github.com/goccy/linuxwasm2go/p137.Fn954
func Fn954(*base.Module, int64, int64) int64
//go:linkname Fn963 github.com/goccy/linuxwasm2go/p134.Fn963
func Fn963(*base.Module, int64, int64, int64) int32
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1083 github.com/goccy/linuxwasm2go/p132.Fn1083
func Fn1083(*base.Module, int64, int64)
//go:linkname Fn1097 github.com/goccy/linuxwasm2go/p137.Fn1097
func Fn1097(*base.Module, int64, int64) int64
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1164 github.com/goccy/linuxwasm2go/p135.Fn1164
func Fn1164(*base.Module, int64, int64, int64)
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p32.Fn1236
func Fn1236(*base.Module, int32)
//go:linkname Fn1330 github.com/goccy/linuxwasm2go/p131.Fn1330
func Fn1330(*base.Module, int64)
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p39.Fn1339
func Fn1339(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1429 github.com/goccy/linuxwasm2go/p83.Fn1429
func Fn1429(*base.Module, int64, int64)
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p137.Fn1507
func Fn1507(*base.Module, int64)
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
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
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p135.Fn1620
func Fn1620(*base.Module)
//go:linkname Fn1621 github.com/goccy/linuxwasm2go/p135.Fn1621
func Fn1621(*base.Module)
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p71.Fn1646
func Fn1646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1647 github.com/goccy/linuxwasm2go/p71.Fn1647
func Fn1647(*base.Module, int64, int64, int64) int32
//go:linkname Fn1648 github.com/goccy/linuxwasm2go/p121.Fn1648
func Fn1648(*base.Module, int64)
//go:linkname Fn1654 github.com/goccy/linuxwasm2go/p138.Fn1654
func Fn1654(*base.Module, int64) int32
//go:linkname Fn1661 github.com/goccy/linuxwasm2go/p131.Fn1661
func Fn1661(*base.Module, int32, int64, int32, int32) int64
//go:linkname Fn1662 github.com/goccy/linuxwasm2go/p136.Fn1662
func Fn1662(*base.Module, int64, int64, int32)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p49.Fn1678
func Fn1678(*base.Module, int32, int64, int64) int32
//go:linkname Fn1697 github.com/goccy/linuxwasm2go/p89.Fn1697
func Fn1697(*base.Module, int32, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1780 github.com/goccy/linuxwasm2go/p81.Fn1780
func Fn1780(*base.Module, int64)
//go:linkname Fn1783 github.com/goccy/linuxwasm2go/p95.Fn1783
func Fn1783(*base.Module, int32)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1823 github.com/goccy/linuxwasm2go/p113.Fn1823
func Fn1823(*base.Module, int64)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1933 github.com/goccy/linuxwasm2go/p119.Fn1933
func Fn1933(*base.Module, int64, int64, int32, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1969 github.com/goccy/linuxwasm2go/p137.Fn1969
func Fn1969(*base.Module) int64
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p74.Fn1973
func Fn1973(*base.Module, int32)
//go:linkname Fn1977 github.com/goccy/linuxwasm2go/p104.Fn1977
func Fn1977(*base.Module, int64)
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p136.Fn1988
func Fn1988(*base.Module) int64
//go:linkname Fn2001 github.com/goccy/linuxwasm2go/p77.Fn2001
func Fn2001(*base.Module, int64, int32, int32) int32
//go:linkname Fn2042 github.com/goccy/linuxwasm2go/p11.Fn2042
func Fn2042(*base.Module, int64, int32, int64)
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2173 github.com/goccy/linuxwasm2go/p99.Fn2173
func Fn2173(*base.Module, int64, int64)
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2337 github.com/goccy/linuxwasm2go/p102.Fn2337
func Fn2337(*base.Module, int64)
//go:linkname Fn2338 github.com/goccy/linuxwasm2go/p71.Fn2338
func Fn2338(*base.Module, int64, int32) int32
//go:linkname Fn2343 github.com/goccy/linuxwasm2go/p79.Fn2343
func Fn2343(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2356 github.com/goccy/linuxwasm2go/p115.Fn2356
func Fn2356(*base.Module, int64, int32) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p118.Fn2357
func Fn2357(*base.Module, int64, int64) int32
//go:linkname Fn2358 github.com/goccy/linuxwasm2go/p116.Fn2358
func Fn2358(*base.Module, int64, int64) int32
//go:linkname Fn2372 github.com/goccy/linuxwasm2go/p84.Fn2372
func Fn2372(*base.Module, int64, int32)
//go:linkname Fn2889 github.com/goccy/linuxwasm2go/p93.Fn2889
func Fn2889(*base.Module, int32) int64
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3072 github.com/goccy/linuxwasm2go/p74.Fn3072
func Fn3072(*base.Module, int64, int64, int64, int32, int32, int64, int64, int64, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3086 github.com/goccy/linuxwasm2go/p88.Fn3086
func Fn3086(*base.Module, int64, int64)
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p94.Fn3087
func Fn3087(*base.Module, int64, int32) int64
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p56.Fn3098
func Fn3098(*base.Module, int64)
//go:linkname Fn3099 github.com/goccy/linuxwasm2go/p138.Fn3099
func Fn3099(*base.Module) int32
//go:linkname Fn3101 github.com/goccy/linuxwasm2go/p119.Fn3101
func Fn3101(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p85.Fn3392
func Fn3392(*base.Module, int64, int32, int32)
//go:linkname Fn3434 github.com/goccy/linuxwasm2go/p98.Fn3434
func Fn3434(*base.Module, int64, int32)
//go:linkname Fn3436 github.com/goccy/linuxwasm2go/p133.Fn3436
func Fn3436(*base.Module, int64)
//go:linkname Fn3452 github.com/goccy/linuxwasm2go/p57.Fn3452
func Fn3452(*base.Module, int64, int64)
//go:linkname Fn3454 github.com/goccy/linuxwasm2go/p57.Fn3454
func Fn3454(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3455 github.com/goccy/linuxwasm2go/p127.Fn3455
func Fn3455(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p57.Fn3456
func Fn3456(*base.Module, int64, int64, int64) int32
//go:linkname Fn3458 github.com/goccy/linuxwasm2go/p129.Fn3458
func Fn3458(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3459 github.com/goccy/linuxwasm2go/p57.Fn3459
func Fn3459(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3465 github.com/goccy/linuxwasm2go/p121.Fn3465
func Fn3465(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3468 github.com/goccy/linuxwasm2go/p135.Fn3468
func Fn3468(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn3470 github.com/goccy/linuxwasm2go/p128.Fn3470
func Fn3470(*base.Module, int64, int64, int32) int64
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p62.Fn3481
func Fn3481(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3530 github.com/goccy/linuxwasm2go/p53.Fn3530
func Fn3530(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn3673 github.com/goccy/linuxwasm2go/p138.Fn3673
func Fn3673(*base.Module, int64)
//go:linkname Fn4047 github.com/goccy/linuxwasm2go/p108.Fn4047
func Fn4047(*base.Module, int64) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4281 github.com/goccy/linuxwasm2go/p130.Fn4281
func Fn4281(*base.Module, int64, int32, int32)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4335 github.com/goccy/linuxwasm2go/p127.Fn4335
func Fn4335(*base.Module, int64, int64)
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p98.Fn4370
func Fn4370(*base.Module, int64, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4541 github.com/goccy/linuxwasm2go/p122.Fn4541
func Fn4541(*base.Module, int64) int64
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p128.Fn4543
func Fn4543(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4547 github.com/goccy/linuxwasm2go/p90.Fn4547
func Fn4547(*base.Module, int64, int64, int32) int64
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4571 github.com/goccy/linuxwasm2go/p91.Fn4571
func Fn4571(*base.Module, int64, int64, int32, int32)
//go:linkname Fn4584 github.com/goccy/linuxwasm2go/p103.Fn4584
func Fn4584(*base.Module, int64, int64)
//go:linkname Fn4884 github.com/goccy/linuxwasm2go/p129.Fn4884
func Fn4884(*base.Module, int64, int64, int64) int32
//go:linkname Fn4888 github.com/goccy/linuxwasm2go/p138.Fn4888
func Fn4888(*base.Module, int64, int32) int64
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p98.Fn4890
func Fn4890(*base.Module, int64)
//go:linkname Fn4893 github.com/goccy/linuxwasm2go/p137.Fn4893
func Fn4893(*base.Module, int64, int64) int32
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5784 github.com/goccy/linuxwasm2go/p134.Fn5784
func Fn5784(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5795 github.com/goccy/linuxwasm2go/p99.Fn5795
func Fn5795(*base.Module, int64, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5796 github.com/goccy/linuxwasm2go/p104.Fn5796
func Fn5796(*base.Module, int64) int32
//go:linkname Fn5798 github.com/goccy/linuxwasm2go/p121.Fn5798
func Fn5798(*base.Module, int64)
//go:linkname Fn5804 github.com/goccy/linuxwasm2go/p83.Fn5804
func Fn5804(*base.Module, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p134.Fn8022
func Fn8022(*base.Module, int64, int64)
//go:linkname Fn8047 github.com/goccy/linuxwasm2go/p95.Fn8047
func Fn8047(*base.Module, int64, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p79.Fn8747
func Fn8747(*base.Module, int64, int64) int32
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8778 github.com/goccy/linuxwasm2go/p87.Fn8778
func Fn8778(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn8814 github.com/goccy/linuxwasm2go/p126.Fn8814
func Fn8814(*base.Module, int64, int64, int64)
//go:linkname Fn8815 github.com/goccy/linuxwasm2go/p38.Fn8815
func Fn8815(*base.Module, int64, int64, int64, int32)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9381 github.com/goccy/linuxwasm2go/p118.Fn9381
func Fn9381(*base.Module, int64)
//go:linkname Fn9383 github.com/goccy/linuxwasm2go/p86.Fn9383
func Fn9383(*base.Module, int64)
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p136.Fn10248
func Fn10248(*base.Module, int64) int64
//go:linkname Fn10249 github.com/goccy/linuxwasm2go/p136.Fn10249
func Fn10249(*base.Module, int64) int64
//go:linkname Fn12179 github.com/goccy/linuxwasm2go/p114.Fn12179
func Fn12179(*base.Module, int64, int64) int32
//go:linkname Fn12180 github.com/goccy/linuxwasm2go/p104.Fn12180
func Fn12180(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12187 github.com/goccy/linuxwasm2go/p103.Fn12187
func Fn12187(*base.Module, int64, int64) int32
//go:linkname Fn12490 github.com/goccy/linuxwasm2go/p96.Fn12490
func Fn12490(*base.Module, int64, int32) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16260 github.com/goccy/linuxwasm2go/p132.Fn16260
func Fn16260(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16286 github.com/goccy/linuxwasm2go/p131.Fn16286
func Fn16286(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16366 github.com/goccy/linuxwasm2go/p128.Fn16366
func Fn16366(*base.Module, int32)
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16427 github.com/goccy/linuxwasm2go/p67.Fn16427
func Fn16427(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16429 github.com/goccy/linuxwasm2go/p118.Fn16429
func Fn16429(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16430 github.com/goccy/linuxwasm2go/p101.Fn16430
func Fn16430(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn16431 github.com/goccy/linuxwasm2go/p75.Fn16431
func Fn16431(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16435 github.com/goccy/linuxwasm2go/p136.Fn16435
func Fn16435(*base.Module, int64, int64, int64) int32
//go:linkname Fn16440 github.com/goccy/linuxwasm2go/p98.Fn16440
func Fn16440(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16444 github.com/goccy/linuxwasm2go/p82.Fn16444
func Fn16444(*base.Module, int64, int64) int64
//go:linkname Fn16446 github.com/goccy/linuxwasm2go/p71.Fn16446
func Fn16446(*base.Module, int64, int64, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
