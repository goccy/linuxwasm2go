//go:build !(linux || darwin) || !arm64 && !amd64

package p118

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
//go:linkname Fn193 github.com/goccy/linuxwasm2go/p132.Fn193
func Fn193(*base.Module)
//go:linkname Fn194 github.com/goccy/linuxwasm2go/p112.Fn194
func Fn194(*base.Module)
//go:linkname Fn220 github.com/goccy/linuxwasm2go/p138.Fn220
func Fn220(*base.Module, int32)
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
//go:linkname Fn234 github.com/goccy/linuxwasm2go/p31.Fn234
func Fn234(*base.Module, int64)
//go:linkname Fn256 github.com/goccy/linuxwasm2go/p135.Fn256
func Fn256(*base.Module) int64
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn397 github.com/goccy/linuxwasm2go/p61.Fn397
func Fn397(*base.Module, int64) int32
//go:linkname Fn415 github.com/goccy/linuxwasm2go/p136.Fn415
func Fn415(*base.Module, int64) int64
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn442 github.com/goccy/linuxwasm2go/p89.Fn442
func Fn442(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn538 github.com/goccy/linuxwasm2go/p124.Fn538
func Fn538(*base.Module, int64, int64, int32) int32
//go:linkname Fn577 github.com/goccy/linuxwasm2go/p120.Fn577
func Fn577(*base.Module, int64, int64, int32)
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p133.Fn584
func Fn584(*base.Module, int32, int64, int32)
//go:linkname Fn608 github.com/goccy/linuxwasm2go/p134.Fn608
func Fn608(*base.Module, int64)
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
//go:linkname Fn733 github.com/goccy/linuxwasm2go/p130.Fn733
func Fn733(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn762 github.com/goccy/linuxwasm2go/p95.Fn762
func Fn762(*base.Module, int64, int64, int64) int64
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p100.Fn763
func Fn763(*base.Module, int64)
//go:linkname Fn777 github.com/goccy/linuxwasm2go/p112.Fn777
func Fn777(*base.Module, int64, int32)
//go:linkname Fn778 github.com/goccy/linuxwasm2go/p120.Fn778
func Fn778(*base.Module, int64, int32) int32
//go:linkname Fn852 github.com/goccy/linuxwasm2go/p134.Fn852
func Fn852(*base.Module, int64, int32) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p127.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn926 github.com/goccy/linuxwasm2go/p136.Fn926
func Fn926(*base.Module, int64)
//go:linkname Fn936 github.com/goccy/linuxwasm2go/p124.Fn936
func Fn936(*base.Module, int64, int64)
//go:linkname Fn963 github.com/goccy/linuxwasm2go/p134.Fn963
func Fn963(*base.Module, int64, int64, int64) int32
//go:linkname Fn1020 github.com/goccy/linuxwasm2go/p115.Fn1020
func Fn1020(*base.Module, int64, int32) int32
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p109.Fn1046
func Fn1046(*base.Module, int32) int32
//go:linkname Fn1055 github.com/goccy/linuxwasm2go/p133.Fn1055
func Fn1055(*base.Module, int64, int64)
//go:linkname Fn1057 github.com/goccy/linuxwasm2go/p133.Fn1057
func Fn1057(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p103.Fn1070
func Fn1070(*base.Module, int64, int32) int64
//go:linkname Fn1084 github.com/goccy/linuxwasm2go/p120.Fn1084
func Fn1084(*base.Module, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p67.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1170 github.com/goccy/linuxwasm2go/p101.Fn1170
func Fn1170(*base.Module, int64) int32
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p79.Fn1242
func Fn1242(*base.Module, int64, int64, int64)
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p83.Fn1333
func Fn1333(*base.Module, int32, int32, int64) int32
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1375 github.com/goccy/linuxwasm2go/p114.Fn1375
func Fn1375(*base.Module, int64)
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p133.Fn1402
func Fn1402(*base.Module, int64, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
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
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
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
//go:linkname Fn1541 github.com/goccy/linuxwasm2go/p137.Fn1541
func Fn1541(*base.Module, int64)
//go:linkname Fn1543 github.com/goccy/linuxwasm2go/p138.Fn1543
func Fn1543(*base.Module, int64)
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1589 github.com/goccy/linuxwasm2go/p78.Fn1589
func Fn1589(*base.Module, int32, int64, int64) int32
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1622 github.com/goccy/linuxwasm2go/p134.Fn1622
func Fn1622(*base.Module) int32
//go:linkname Fn1632 github.com/goccy/linuxwasm2go/p137.Fn1632
func Fn1632(*base.Module) int64
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p71.Fn1646
func Fn1646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1883 github.com/goccy/linuxwasm2go/p136.Fn1883
func Fn1883(*base.Module, int64, int64) int32
//go:linkname Fn1885 github.com/goccy/linuxwasm2go/p135.Fn1885
func Fn1885(*base.Module, int64, int64) int32
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p116.Fn1968
func Fn1968(*base.Module, int64)
//go:linkname Fn2000 github.com/goccy/linuxwasm2go/p76.Fn2000
func Fn2000(*base.Module, int32)
//go:linkname Fn2043 github.com/goccy/linuxwasm2go/p137.Fn2043
func Fn2043(*base.Module, int64) int64
//go:linkname Fn2265 github.com/goccy/linuxwasm2go/p102.Fn2265
func Fn2265(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn2343 github.com/goccy/linuxwasm2go/p79.Fn2343
func Fn2343(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2738 github.com/goccy/linuxwasm2go/p121.Fn2738
func Fn2738(*base.Module, int64, int64) int64
//go:linkname Fn2739 github.com/goccy/linuxwasm2go/p102.Fn2739
func Fn2739(*base.Module, int64, int64) int64
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2839 github.com/goccy/linuxwasm2go/p138.Fn2839
func Fn2839(*base.Module)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2855 github.com/goccy/linuxwasm2go/p138.Fn2855
func Fn2855(*base.Module, int64, int64, int64) int64
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3142 github.com/goccy/linuxwasm2go/p19.Fn3142
func Fn3142(*base.Module, int64, int64)
//go:linkname Fn3151 github.com/goccy/linuxwasm2go/p137.Fn3151
func Fn3151(*base.Module, int64, int64) int32
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p103.Fn3178
func Fn3178(*base.Module, int64, int64) int32
//go:linkname Fn3305 github.com/goccy/linuxwasm2go/p137.Fn3305
func Fn3305(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3355 github.com/goccy/linuxwasm2go/p120.Fn3355
func Fn3355(*base.Module, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p58.Fn3486
func Fn3486(*base.Module, int64, int64, int64, int64, int32)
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
//go:linkname Fn3745 github.com/goccy/linuxwasm2go/p90.Fn3745
func Fn3745(*base.Module, int32)
//go:linkname Fn3758 github.com/goccy/linuxwasm2go/p68.Fn3758
func Fn3758(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3981 github.com/goccy/linuxwasm2go/p63.Fn3981
func Fn3981(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p115.Fn4178
func Fn4178(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn4224 github.com/goccy/linuxwasm2go/p22.Fn4224
func Fn4224(*base.Module, int64, int64, int32) int64
//go:linkname Fn4235 github.com/goccy/linuxwasm2go/p102.Fn4235
func Fn4235(*base.Module, int32, int64, int32) int32
//go:linkname Fn4290 github.com/goccy/linuxwasm2go/p114.Fn4290
func Fn4290(*base.Module, int64, int64) int32
//go:linkname Fn4321 github.com/goccy/linuxwasm2go/p96.Fn4321
func Fn4321(*base.Module, int32, int64, int64, int64, int64) int32
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4338 github.com/goccy/linuxwasm2go/p127.Fn4338
func Fn4338(*base.Module, int64) int64
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4353 github.com/goccy/linuxwasm2go/p120.Fn4353
func Fn4353(*base.Module, int64, int32)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4409 github.com/goccy/linuxwasm2go/p125.Fn4409
func Fn4409(*base.Module, int64, int64)
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p134.Fn4415
func Fn4415(*base.Module) int32
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4428 github.com/goccy/linuxwasm2go/p123.Fn4428
func Fn4428(*base.Module, int64) int64
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4439 github.com/goccy/linuxwasm2go/p116.Fn4439
func Fn4439(*base.Module, int64, int32) int32
//go:linkname Fn4442 github.com/goccy/linuxwasm2go/p89.Fn4442
func Fn4442(*base.Module, int64, int32) int32
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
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
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4554 github.com/goccy/linuxwasm2go/p111.Fn4554
func Fn4554(*base.Module, int64)
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4792 github.com/goccy/linuxwasm2go/p87.Fn4792
func Fn4792(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn4820 github.com/goccy/linuxwasm2go/p135.Fn4820
func Fn4820(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4851 github.com/goccy/linuxwasm2go/p109.Fn4851
func Fn4851(*base.Module, int64, int64) int32
//go:linkname Fn4852 github.com/goccy/linuxwasm2go/p122.Fn4852
func Fn4852(*base.Module, int32, int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4928 github.com/goccy/linuxwasm2go/p94.Fn4928
func Fn4928(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4929 github.com/goccy/linuxwasm2go/p109.Fn4929
func Fn4929(*base.Module, int64, int64, int64, int64, int64, int32) int64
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
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5014 github.com/goccy/linuxwasm2go/p95.Fn5014
func Fn5014(*base.Module, int64) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p124.Fn5035
func Fn5035(*base.Module, int64, int32) int32
//go:linkname Fn5037 github.com/goccy/linuxwasm2go/p133.Fn5037
func Fn5037(*base.Module, int64) int32
//go:linkname Fn5075 github.com/goccy/linuxwasm2go/p101.Fn5075
func Fn5075(*base.Module, int64)
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p83.Fn5083
func Fn5083(*base.Module, int64)
//go:linkname Fn5084 github.com/goccy/linuxwasm2go/p110.Fn5084
func Fn5084(*base.Module, int64, int64) int64
//go:linkname Fn5088 github.com/goccy/linuxwasm2go/p125.Fn5088
func Fn5088(*base.Module, int64, int64)
//go:linkname Fn5092 github.com/goccy/linuxwasm2go/p129.Fn5092
func Fn5092(*base.Module, int64) int64
//go:linkname Fn5265 github.com/goccy/linuxwasm2go/p116.Fn5265
func Fn5265(*base.Module, int64) int64
//go:linkname Fn5267 github.com/goccy/linuxwasm2go/p106.Fn5267
func Fn5267(*base.Module, int64)
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5798 github.com/goccy/linuxwasm2go/p121.Fn5798
func Fn5798(*base.Module, int64)
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p130.Fn5821
func Fn5821(*base.Module, int64)
//go:linkname Fn5980 github.com/goccy/linuxwasm2go/p116.Fn5980
func Fn5980(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn5998 github.com/goccy/linuxwasm2go/p134.Fn5998
func Fn5998(*base.Module, int64)
//go:linkname Fn5999 github.com/goccy/linuxwasm2go/p128.Fn5999
func Fn5999(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn6006 github.com/goccy/linuxwasm2go/p81.Fn6006
func Fn6006(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn6007 github.com/goccy/linuxwasm2go/p9.Fn6007
func Fn6007(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn6138 github.com/goccy/linuxwasm2go/p80.Fn6138
func Fn6138(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6160 github.com/goccy/linuxwasm2go/p132.Fn6160
func Fn6160(*base.Module, int64, int32) int32
//go:linkname Fn6311 github.com/goccy/linuxwasm2go/p126.Fn6311
func Fn6311(*base.Module, int64, int32, int64) int32
//go:linkname Fn6314 github.com/goccy/linuxwasm2go/p130.Fn6314
func Fn6314(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6501 github.com/goccy/linuxwasm2go/p124.Fn6501
func Fn6501(*base.Module, int64) int32
//go:linkname Fn6515 github.com/goccy/linuxwasm2go/p115.Fn6515
func Fn6515(*base.Module, int64, int64) int32
//go:linkname Fn6516 github.com/goccy/linuxwasm2go/p89.Fn6516
func Fn6516(*base.Module, int64, int32)
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p89.Fn6519
func Fn6519(*base.Module, int64, int32) int32
//go:linkname Fn6540 github.com/goccy/linuxwasm2go/p90.Fn6540
func Fn6540(*base.Module, int64)
//go:linkname Fn6633 github.com/goccy/linuxwasm2go/p100.Fn6633
func Fn6633(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6687 github.com/goccy/linuxwasm2go/p124.Fn6687
func Fn6687(*base.Module, int64, int64) int64
//go:linkname Fn6688 github.com/goccy/linuxwasm2go/p66.Fn6688
func Fn6688(*base.Module, int64, int64) int32
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p70.Fn6760
func Fn6760(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7260 github.com/goccy/linuxwasm2go/p65.Fn7260
func Fn7260(*base.Module, int64) int32
//go:linkname Fn7264 github.com/goccy/linuxwasm2go/p79.Fn7264
func Fn7264(*base.Module, int64, int64, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn7285 github.com/goccy/linuxwasm2go/p109.Fn7285
func Fn7285(*base.Module, int64, int64)
//go:linkname Fn7367 github.com/goccy/linuxwasm2go/p105.Fn7367
func Fn7367(*base.Module, int64, int64) int64
//go:linkname Fn7400 github.com/goccy/linuxwasm2go/p126.Fn7400
func Fn7400(*base.Module, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p108.Fn7964
func Fn7964(*base.Module, int64, int64) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8010 github.com/goccy/linuxwasm2go/p136.Fn8010
func Fn8010(*base.Module, int64, int64)
//go:linkname Fn8036 github.com/goccy/linuxwasm2go/p135.Fn8036
func Fn8036(*base.Module, int64, int64)
//go:linkname Fn8062 github.com/goccy/linuxwasm2go/p86.Fn8062
func Fn8062(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p135.Fn8299
func Fn8299(*base.Module, int32) int32
//go:linkname Fn8313 github.com/goccy/linuxwasm2go/p109.Fn8313
func Fn8313(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8396 github.com/goccy/linuxwasm2go/p72.Fn8396
func Fn8396(*base.Module, int64, int64, int32, int32)
//go:linkname Fn8431 github.com/goccy/linuxwasm2go/p119.Fn8431
func Fn8431(*base.Module, int64, int32)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8657 github.com/goccy/linuxwasm2go/p135.Fn8657
func Fn8657(*base.Module, int64) int32
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8790 github.com/goccy/linuxwasm2go/p13.Fn8790
func Fn8790(*base.Module, int64, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn8937 github.com/goccy/linuxwasm2go/p132.Fn8937
func Fn8937(*base.Module, int64, int32, int32)
//go:linkname Fn9062 github.com/goccy/linuxwasm2go/p129.Fn9062
func Fn9062(*base.Module, int64)
//go:linkname Fn9368 github.com/goccy/linuxwasm2go/p96.Fn9368
func Fn9368(*base.Module)
//go:linkname Fn9383 github.com/goccy/linuxwasm2go/p86.Fn9383
func Fn9383(*base.Module, int64)
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p115.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9586 github.com/goccy/linuxwasm2go/p137.Fn9586
func Fn9586(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10069 github.com/goccy/linuxwasm2go/p136.Fn10069
func Fn10069(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn10070 github.com/goccy/linuxwasm2go/p136.Fn10070
func Fn10070(*base.Module, int64, int32)
//go:linkname Fn10318 github.com/goccy/linuxwasm2go/p91.Fn10318
func Fn10318(*base.Module, int32) int32
//go:linkname Fn10407 github.com/goccy/linuxwasm2go/p124.Fn10407
func Fn10407(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn10409 github.com/goccy/linuxwasm2go/p130.Fn10409
func Fn10409(*base.Module, int64, int64)
//go:linkname Fn10412 github.com/goccy/linuxwasm2go/p115.Fn10412
func Fn10412(*base.Module, int64, int32) int64
//go:linkname Fn10415 github.com/goccy/linuxwasm2go/p128.Fn10415
func Fn10415(*base.Module, int64, int64, int32)
//go:linkname Fn10440 github.com/goccy/linuxwasm2go/p116.Fn10440
func Fn10440(*base.Module, int64) int32
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10462 github.com/goccy/linuxwasm2go/p104.Fn10462
func Fn10462(*base.Module, int64) int64
//go:linkname Fn10546 github.com/goccy/linuxwasm2go/p58.Fn10546
func Fn10546(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn10642 github.com/goccy/linuxwasm2go/p116.Fn10642
func Fn10642(*base.Module, int64, int32) int64
//go:linkname Fn10645 github.com/goccy/linuxwasm2go/p83.Fn10645
func Fn10645(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn11478 github.com/goccy/linuxwasm2go/p71.Fn11478
func Fn11478(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn11695 github.com/goccy/linuxwasm2go/p125.Fn11695
func Fn11695(*base.Module, int64, int64, int32) int32
//go:linkname Fn11714 github.com/goccy/linuxwasm2go/p50.Fn11714
func Fn11714(*base.Module, int64, int64) int32
//go:linkname Fn11715 github.com/goccy/linuxwasm2go/p100.Fn11715
func Fn11715(*base.Module, int64, int64) int64
//go:linkname Fn11716 github.com/goccy/linuxwasm2go/p100.Fn11716
func Fn11716(*base.Module, int64, int64) int32
//go:linkname Fn11719 github.com/goccy/linuxwasm2go/p78.Fn11719
func Fn11719(*base.Module, int64, int64) int32
//go:linkname Fn11720 github.com/goccy/linuxwasm2go/p102.Fn11720
func Fn11720(*base.Module, int64, int64) int32
//go:linkname Fn11723 github.com/goccy/linuxwasm2go/p124.Fn11723
func Fn11723(*base.Module, int64, int64, int32) int32
//go:linkname Fn11849 github.com/goccy/linuxwasm2go/p42.Fn11849
func Fn11849(*base.Module, int64) int32
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11973 github.com/goccy/linuxwasm2go/p133.Fn11973
func Fn11973(*base.Module, int64) int64
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn11990 github.com/goccy/linuxwasm2go/p107.Fn11990
func Fn11990(*base.Module, int64, int64)
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p99.Fn12001
func Fn12001(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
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
//go:linkname Fn12073 github.com/goccy/linuxwasm2go/p72.Fn12073
func Fn12073(*base.Module, int64)
//go:linkname Fn12078 github.com/goccy/linuxwasm2go/p73.Fn12078
func Fn12078(*base.Module, int64, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12109 github.com/goccy/linuxwasm2go/p134.Fn12109
func Fn12109(*base.Module, int64, int64)
//go:linkname Fn12142 github.com/goccy/linuxwasm2go/p103.Fn12142
func Fn12142(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12307 github.com/goccy/linuxwasm2go/p93.Fn12307
func Fn12307(*base.Module, int32, int64, int64, int32, int32)
//go:linkname Fn12334 github.com/goccy/linuxwasm2go/p97.Fn12334
func Fn12334(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12428 github.com/goccy/linuxwasm2go/p138.Fn12428
func Fn12428(*base.Module, int64, int64)
//go:linkname Fn12431 github.com/goccy/linuxwasm2go/p132.Fn12431
func Fn12431(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12559 github.com/goccy/linuxwasm2go/p100.Fn12559
func Fn12559(*base.Module, int64)
//go:linkname Fn12778 github.com/goccy/linuxwasm2go/p91.Fn12778
func Fn12778(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12779 github.com/goccy/linuxwasm2go/p97.Fn12779
func Fn12779(*base.Module, int64) int64
//go:linkname Fn12797 github.com/goccy/linuxwasm2go/p113.Fn12797
func Fn12797(*base.Module, int64, int32, int32)
//go:linkname Fn12986 github.com/goccy/linuxwasm2go/p101.Fn12986
func Fn12986(*base.Module, int64, int64, int64) int32
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p67.Fn13109
func Fn13109(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13198 github.com/goccy/linuxwasm2go/p101.Fn13198
func Fn13198(*base.Module, int64, int64) int64
//go:linkname Fn13471 github.com/goccy/linuxwasm2go/p87.Fn13471
func Fn13471(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13947 github.com/goccy/linuxwasm2go/p132.Fn13947
func Fn13947(*base.Module, int64, int64) int64
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p34.Fn14051
func Fn14051(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn14159 github.com/goccy/linuxwasm2go/p117.Fn14159
func Fn14159(*base.Module, int64, int64)
//go:linkname Fn14225 github.com/goccy/linuxwasm2go/p72.Fn14225
func Fn14225(*base.Module, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p136.Fn14309
func Fn14309(*base.Module, int64, int32)
//go:linkname Fn15018 github.com/goccy/linuxwasm2go/p115.Fn15018
func Fn15018(*base.Module, int64, int32)
//go:linkname Fn15021 github.com/goccy/linuxwasm2go/p125.Fn15021
func Fn15021(*base.Module, int64)
//go:linkname Fn15023 github.com/goccy/linuxwasm2go/p134.Fn15023
func Fn15023(*base.Module, int64, int32)
//go:linkname Fn15024 github.com/goccy/linuxwasm2go/p132.Fn15024
func Fn15024(*base.Module, int64)
//go:linkname Fn15054 github.com/goccy/linuxwasm2go/p123.Fn15054
func Fn15054(*base.Module, int32, int64, int64)
//go:linkname Fn15057 github.com/goccy/linuxwasm2go/p138.Fn15057
func Fn15057(*base.Module, int32, int64)
//go:linkname Fn15255 github.com/goccy/linuxwasm2go/p128.Fn15255
func Fn15255(*base.Module, int64, int64, int64)
//go:linkname Fn15286 github.com/goccy/linuxwasm2go/p91.Fn15286
func Fn15286(*base.Module, int64, int32) int32
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15322 github.com/goccy/linuxwasm2go/p102.Fn15322
func Fn15322(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p101.Fn15778
func Fn15778(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15802 github.com/goccy/linuxwasm2go/p69.Fn15802
func Fn15802(*base.Module, int64)
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p86.Fn15871
func Fn15871(*base.Module, int64, int32) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15930 github.com/goccy/linuxwasm2go/p126.Fn15930
func Fn15930(*base.Module, int64, int32, int64) int32
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p126.Fn15932
func Fn15932(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15954 github.com/goccy/linuxwasm2go/p128.Fn15954
func Fn15954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15957 github.com/goccy/linuxwasm2go/p82.Fn15957
func Fn15957(*base.Module, int64) int32
//go:linkname Fn15970 github.com/goccy/linuxwasm2go/p109.Fn15970
func Fn15970(*base.Module, int64, int32) int32
//go:linkname Fn16056 github.com/goccy/linuxwasm2go/p78.Fn16056
func Fn16056(*base.Module, int64, int64, int64) int32
//go:linkname Fn16086 github.com/goccy/linuxwasm2go/p115.Fn16086
func Fn16086(*base.Module, int64)
//go:linkname Fn16087 github.com/goccy/linuxwasm2go/p99.Fn16087
func Fn16087(*base.Module, int64)
//go:linkname Fn16088 github.com/goccy/linuxwasm2go/p121.Fn16088
func Fn16088(*base.Module, int64, int32)
//go:linkname Fn16153 github.com/goccy/linuxwasm2go/p121.Fn16153
func Fn16153(*base.Module, int64)
//go:linkname Fn16160 github.com/goccy/linuxwasm2go/p136.Fn16160
func Fn16160(*base.Module, int64) int64
//go:linkname Fn16205 github.com/goccy/linuxwasm2go/p73.Fn16205
func Fn16205(*base.Module, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16321 github.com/goccy/linuxwasm2go/p99.Fn16321
func Fn16321(*base.Module, int64) int64
//go:linkname Fn16337 github.com/goccy/linuxwasm2go/p91.Fn16337
func Fn16337(*base.Module, int64, int64)
//go:linkname Fn16338 github.com/goccy/linuxwasm2go/p82.Fn16338
func Fn16338(*base.Module, int64, int64) int32
//go:linkname Fn16342 github.com/goccy/linuxwasm2go/p111.Fn16342
func Fn16342(*base.Module, int64, int64, int64) int32
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16345 github.com/goccy/linuxwasm2go/p12.Fn16345
func Fn16345(*base.Module, int64)
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16353 github.com/goccy/linuxwasm2go/p82.Fn16353
func Fn16353(*base.Module, int64, int64, int64) int64
//go:linkname Fn16363 github.com/goccy/linuxwasm2go/p91.Fn16363
func Fn16363(*base.Module, int64, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16436 github.com/goccy/linuxwasm2go/p59.Fn16436
func Fn16436(*base.Module, int64, int64, int64) int32
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16471 github.com/goccy/linuxwasm2go/p115.Fn16471
func Fn16471(*base.Module, int64)
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16526 github.com/goccy/linuxwasm2go/p92.Fn16526
func Fn16526(*base.Module, int32, int32, int64, int32, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
