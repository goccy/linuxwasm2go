//go:build !(linux || darwin) || !arm64 && !amd64

package p89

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
//go:linkname Fn172 github.com/goccy/linuxwasm2go/p137.Fn172
func Fn172(*base.Module)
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
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p134.Fn266
func Fn266(*base.Module, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p91.Fn322
func Fn322(*base.Module, int64, int64) int32
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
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
//go:linkname Fn437 github.com/goccy/linuxwasm2go/p104.Fn437
func Fn437(*base.Module, int32, int32, int32, int64, int64) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn533 github.com/goccy/linuxwasm2go/p131.Fn533
func Fn533(*base.Module, int64, int32) int32
//go:linkname Fn545 github.com/goccy/linuxwasm2go/p40.Fn545
func Fn545(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn552 github.com/goccy/linuxwasm2go/p83.Fn552
func Fn552(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn843 github.com/goccy/linuxwasm2go/p21.Fn843
func Fn843(*base.Module, int64) int64
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p133.Fn856
func Fn856(*base.Module, int64) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn1041 github.com/goccy/linuxwasm2go/p126.Fn1041
func Fn1041(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1061 github.com/goccy/linuxwasm2go/p135.Fn1061
func Fn1061(*base.Module, int64)
//go:linkname Fn1062 github.com/goccy/linuxwasm2go/p132.Fn1062
func Fn1062(*base.Module, int64, int64, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1093 github.com/goccy/linuxwasm2go/p117.Fn1093
func Fn1093(*base.Module, int64) int32
//go:linkname Fn1104 github.com/goccy/linuxwasm2go/p125.Fn1104
func Fn1104(*base.Module, int64) int64
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p67.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1170 github.com/goccy/linuxwasm2go/p101.Fn1170
func Fn1170(*base.Module, int64) int32
//go:linkname Fn1171 github.com/goccy/linuxwasm2go/p113.Fn1171
func Fn1171(*base.Module, int64, int64) int32
//go:linkname Fn1236 github.com/goccy/linuxwasm2go/p32.Fn1236
func Fn1236(*base.Module, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p79.Fn1242
func Fn1242(*base.Module, int64, int64, int64)
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1444 github.com/goccy/linuxwasm2go/p112.Fn1444
func Fn1444(*base.Module, int64, int32, int32)
//go:linkname Fn1450 github.com/goccy/linuxwasm2go/p135.Fn1450
func Fn1450(*base.Module, int64) int64
//go:linkname Fn1451 github.com/goccy/linuxwasm2go/p135.Fn1451
func Fn1451(*base.Module, int64, int64)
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
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1498 github.com/goccy/linuxwasm2go/p137.Fn1498
func Fn1498(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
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
//go:linkname Fn1661 github.com/goccy/linuxwasm2go/p131.Fn1661
func Fn1661(*base.Module, int32, int64, int32, int32) int64
//go:linkname Fn1662 github.com/goccy/linuxwasm2go/p136.Fn1662
func Fn1662(*base.Module, int64, int64, int32)
//go:linkname Fn1667 github.com/goccy/linuxwasm2go/p115.Fn1667
func Fn1667(*base.Module, int64)
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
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
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2042 github.com/goccy/linuxwasm2go/p11.Fn2042
func Fn2042(*base.Module, int64, int32, int64)
//go:linkname Fn2189 github.com/goccy/linuxwasm2go/p120.Fn2189
func Fn2189(*base.Module)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p116.Fn2689
func Fn2689(*base.Module, int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p131.Fn2709
func Fn2709(*base.Module, int64, int32)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2753 github.com/goccy/linuxwasm2go/p106.Fn2753
func Fn2753(*base.Module, int64, int32) int64
//go:linkname Fn2754 github.com/goccy/linuxwasm2go/p104.Fn2754
func Fn2754(*base.Module, int64, int64)
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
//go:linkname Fn2861 github.com/goccy/linuxwasm2go/p105.Fn2861
func Fn2861(*base.Module, int64, int64, int64)
//go:linkname Fn2884 github.com/goccy/linuxwasm2go/p78.Fn2884
func Fn2884(*base.Module, int64)
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p64.Fn2905
func Fn2905(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2911 github.com/goccy/linuxwasm2go/p79.Fn2911
func Fn2911(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p130.Fn3008
func Fn3008(*base.Module, int64, int32, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p133.Fn3176
func Fn3176(*base.Module, int64, int64)
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3482 github.com/goccy/linuxwasm2go/p102.Fn3482
func Fn3482(*base.Module, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3502 github.com/goccy/linuxwasm2go/p109.Fn3502
func Fn3502(*base.Module, int64, int32, int64)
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
//go:linkname Fn3533 github.com/goccy/linuxwasm2go/p71.Fn3533
func Fn3533(*base.Module, int64, int64, int64)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4074 github.com/goccy/linuxwasm2go/p137.Fn4074
func Fn4074(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4170 github.com/goccy/linuxwasm2go/p137.Fn4170
func Fn4170(*base.Module, int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p137.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p101.Fn4179
func Fn4179(*base.Module, int64, int32, int64) int32
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p137.Fn4191
func Fn4191(*base.Module, int64)
//go:linkname Fn4193 github.com/goccy/linuxwasm2go/p110.Fn4193
func Fn4193(*base.Module, int32, int64, int32, int64, int64, int64) int32
//go:linkname Fn4250 github.com/goccy/linuxwasm2go/p97.Fn4250
func Fn4250(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p98.Fn4370
func Fn4370(*base.Module, int64, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4461 github.com/goccy/linuxwasm2go/p93.Fn4461
func Fn4461(*base.Module, int64, int64, int64) int32
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p96.Fn4463
func Fn4463(*base.Module, int64, int64, int64)
//go:linkname Fn4528 github.com/goccy/linuxwasm2go/p123.Fn4528
func Fn4528(*base.Module, int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p127.Fn4531
func Fn4531(*base.Module, int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4705 github.com/goccy/linuxwasm2go/p82.Fn4705
func Fn4705(*base.Module, int64, int64) int32
//go:linkname Fn4743 github.com/goccy/linuxwasm2go/p103.Fn4743
func Fn4743(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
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
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5269 github.com/goccy/linuxwasm2go/p127.Fn5269
func Fn5269(*base.Module, int64, int64, int64)
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5409 github.com/goccy/linuxwasm2go/p95.Fn5409
func Fn5409(*base.Module, int64, int64) int32
//go:linkname Fn5414 github.com/goccy/linuxwasm2go/p69.Fn5414
func Fn5414(*base.Module, int64, int64, int64) int32
//go:linkname Fn6196 github.com/goccy/linuxwasm2go/p63.Fn6196
func Fn6196(*base.Module, int64, int64, int32) int32
//go:linkname Fn6200 github.com/goccy/linuxwasm2go/p81.Fn6200
func Fn6200(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn6208 github.com/goccy/linuxwasm2go/p74.Fn6208
func Fn6208(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn6484 github.com/goccy/linuxwasm2go/p102.Fn6484
func Fn6484(*base.Module, int64)
//go:linkname Fn6549 github.com/goccy/linuxwasm2go/p77.Fn6549
func Fn6549(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6554 github.com/goccy/linuxwasm2go/p123.Fn6554
func Fn6554(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn6564 github.com/goccy/linuxwasm2go/p59.Fn6564
func Fn6564(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6651 github.com/goccy/linuxwasm2go/p93.Fn6651
func Fn6651(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6656 github.com/goccy/linuxwasm2go/p67.Fn6656
func Fn6656(*base.Module, int64, int64, int32) int32
//go:linkname Fn6657 github.com/goccy/linuxwasm2go/p79.Fn6657
func Fn6657(*base.Module, int64, int32)
//go:linkname Fn6935 github.com/goccy/linuxwasm2go/p103.Fn6935
func Fn6935(*base.Module, int64, int32, int64) int32
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p104.Fn7411
func Fn7411(*base.Module, int64, int64) int32
//go:linkname Fn7538 github.com/goccy/linuxwasm2go/p73.Fn7538
func Fn7538(*base.Module, int64) int64
//go:linkname Fn7665 github.com/goccy/linuxwasm2go/p123.Fn7665
func Fn7665(*base.Module, int64, int64, int32) int32
//go:linkname Fn7666 github.com/goccy/linuxwasm2go/p128.Fn7666
func Fn7666(*base.Module, int64, int64)
//go:linkname Fn7667 github.com/goccy/linuxwasm2go/p137.Fn7667
func Fn7667(*base.Module, int64, int32) int64
//go:linkname Fn7668 github.com/goccy/linuxwasm2go/p135.Fn7668
func Fn7668(*base.Module, int64, int32) int64
//go:linkname Fn7689 github.com/goccy/linuxwasm2go/p98.Fn7689
func Fn7689(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7973 github.com/goccy/linuxwasm2go/p117.Fn7973
func Fn7973(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn8014 github.com/goccy/linuxwasm2go/p135.Fn8014
func Fn8014(*base.Module, int64, int32) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p134.Fn8022
func Fn8022(*base.Module, int64, int64)
//go:linkname Fn8257 github.com/goccy/linuxwasm2go/p94.Fn8257
func Fn8257(*base.Module, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p128.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p129.Fn8700
func Fn8700(*base.Module, int64, int64)
//go:linkname Fn8701 github.com/goccy/linuxwasm2go/p126.Fn8701
func Fn8701(*base.Module, int64, int64)
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8717 github.com/goccy/linuxwasm2go/p91.Fn8717
func Fn8717(*base.Module, int64, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8721 github.com/goccy/linuxwasm2go/p76.Fn8721
func Fn8721(*base.Module, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8743 github.com/goccy/linuxwasm2go/p100.Fn8743
func Fn8743(*base.Module, int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p100.Fn8744
func Fn8744(*base.Module, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8897 github.com/goccy/linuxwasm2go/p126.Fn8897
func Fn8897(*base.Module, int64) int64
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p123.Fn8917
func Fn8917(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9633 github.com/goccy/linuxwasm2go/p112.Fn9633
func Fn9633(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9665 github.com/goccy/linuxwasm2go/p123.Fn9665
func Fn9665(*base.Module, int64, int64) int32
//go:linkname Fn9680 github.com/goccy/linuxwasm2go/p128.Fn9680
func Fn9680(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn9681 github.com/goccy/linuxwasm2go/p115.Fn9681
func Fn9681(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn10030 github.com/goccy/linuxwasm2go/p137.Fn10030
func Fn10030(*base.Module, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p55.Fn10335
func Fn10335(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn10341 github.com/goccy/linuxwasm2go/p87.Fn10341
func Fn10341(*base.Module, int64, int64) int32
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p93.Fn10439
func Fn10439(*base.Module, int64, int32, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10449 github.com/goccy/linuxwasm2go/p133.Fn10449
func Fn10449(*base.Module, int64, int64)
//go:linkname Fn10714 github.com/goccy/linuxwasm2go/p96.Fn10714
func Fn10714(*base.Module, int64, int64) int32
//go:linkname Fn10715 github.com/goccy/linuxwasm2go/p95.Fn10715
func Fn10715(*base.Module, int64, int64, int64, int32)
//go:linkname Fn10716 github.com/goccy/linuxwasm2go/p97.Fn10716
func Fn10716(*base.Module, int64, int64)
//go:linkname Fn11691 github.com/goccy/linuxwasm2go/p133.Fn11691
func Fn11691(*base.Module, int64) int32
//go:linkname Fn11695 github.com/goccy/linuxwasm2go/p125.Fn11695
func Fn11695(*base.Module, int64, int64, int32) int32
//go:linkname Fn11701 github.com/goccy/linuxwasm2go/p88.Fn11701
func Fn11701(*base.Module, int64) int32
//go:linkname Fn11702 github.com/goccy/linuxwasm2go/p124.Fn11702
func Fn11702(*base.Module, int64) int32
//go:linkname Fn11713 github.com/goccy/linuxwasm2go/p118.Fn11713
func Fn11713(*base.Module, int64, int32, int64) int32
//go:linkname Fn11717 github.com/goccy/linuxwasm2go/p126.Fn11717
func Fn11717(*base.Module, int64, int64) int32
//go:linkname Fn11718 github.com/goccy/linuxwasm2go/p131.Fn11718
func Fn11718(*base.Module, int64, int64, int32) int32
//go:linkname Fn11719 github.com/goccy/linuxwasm2go/p78.Fn11719
func Fn11719(*base.Module, int64, int64) int32
//go:linkname Fn11793 github.com/goccy/linuxwasm2go/p62.Fn11793
func Fn11793(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn11809 github.com/goccy/linuxwasm2go/p130.Fn11809
func Fn11809(*base.Module, int64)
//go:linkname Fn11849 github.com/goccy/linuxwasm2go/p42.Fn11849
func Fn11849(*base.Module, int64) int32
//go:linkname Fn11888 github.com/goccy/linuxwasm2go/p73.Fn11888
func Fn11888(*base.Module, int64, int64, int64)
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11978 github.com/goccy/linuxwasm2go/p29.Fn11978
func Fn11978(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12080 github.com/goccy/linuxwasm2go/p126.Fn12080
func Fn12080(*base.Module, int64, int32) int64
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12123 github.com/goccy/linuxwasm2go/p123.Fn12123
func Fn12123(*base.Module, int64) int64
//go:linkname Fn12146 github.com/goccy/linuxwasm2go/p100.Fn12146
func Fn12146(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn12147 github.com/goccy/linuxwasm2go/p137.Fn12147
func Fn12147(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12224 github.com/goccy/linuxwasm2go/p136.Fn12224
func Fn12224(*base.Module, int64) int32
//go:linkname Fn12229 github.com/goccy/linuxwasm2go/p134.Fn12229
func Fn12229(*base.Module, int64, int32) int64
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12270 github.com/goccy/linuxwasm2go/p103.Fn12270
func Fn12270(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p51.Fn12292
func Fn12292(*base.Module, int64) int32
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn12785 github.com/goccy/linuxwasm2go/p137.Fn12785
func Fn12785(*base.Module, int64, int32, int64) int32
//go:linkname Fn12856 github.com/goccy/linuxwasm2go/p100.Fn12856
func Fn12856(*base.Module, int64, int32, int32) int32
//go:linkname Fn13072 github.com/goccy/linuxwasm2go/p117.Fn13072
func Fn13072(*base.Module, int64)
//go:linkname Fn13101 github.com/goccy/linuxwasm2go/p94.Fn13101
func Fn13101(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13102 github.com/goccy/linuxwasm2go/p131.Fn13102
func Fn13102(*base.Module, int64, int64) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13944 github.com/goccy/linuxwasm2go/p102.Fn13944
func Fn13944(*base.Module, int64, int64, int32)
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p137.Fn14475
func Fn14475(*base.Module, int64, int32) int64
//go:linkname Fn14561 github.com/goccy/linuxwasm2go/p78.Fn14561
func Fn14561(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p99.Fn14563
func Fn14563(*base.Module, int64, int32)
//go:linkname Fn14575 github.com/goccy/linuxwasm2go/p126.Fn14575
func Fn14575(*base.Module, int64, int64) int64
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p85.Fn14578
func Fn14578(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p136.Fn14601
func Fn14601(*base.Module, int64, int32) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15056 github.com/goccy/linuxwasm2go/p76.Fn15056
func Fn15056(*base.Module, int64, int64) int32
//go:linkname Fn15224 github.com/goccy/linuxwasm2go/p97.Fn15224
func Fn15224(*base.Module, int64, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn15279 github.com/goccy/linuxwasm2go/p99.Fn15279
func Fn15279(*base.Module, int64, int32, int32, int64, int64)
//go:linkname Fn15286 github.com/goccy/linuxwasm2go/p91.Fn15286
func Fn15286(*base.Module, int64, int32) int32
//go:linkname Fn15292 github.com/goccy/linuxwasm2go/p49.Fn15292
func Fn15292(*base.Module, int64)
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15774 github.com/goccy/linuxwasm2go/p119.Fn15774
func Fn15774(*base.Module, int64, int32)
//go:linkname Fn15787 github.com/goccy/linuxwasm2go/p69.Fn15787
func Fn15787(*base.Module, int64, int64, int64, int32)
//go:linkname Fn15789 github.com/goccy/linuxwasm2go/p87.Fn15789
func Fn15789(*base.Module, int64)
//go:linkname Fn15825 github.com/goccy/linuxwasm2go/p81.Fn15825
func Fn15825(*base.Module, int64)
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn16099 github.com/goccy/linuxwasm2go/p127.Fn16099
func Fn16099(*base.Module, int64, int64) int32
//go:linkname Fn16101 github.com/goccy/linuxwasm2go/p83.Fn16101
func Fn16101(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn16163 github.com/goccy/linuxwasm2go/p111.Fn16163
func Fn16163(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn16190 github.com/goccy/linuxwasm2go/p132.Fn16190
func Fn16190(*base.Module, int64, int64, int64)
//go:linkname Fn16205 github.com/goccy/linuxwasm2go/p73.Fn16205
func Fn16205(*base.Module, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16260 github.com/goccy/linuxwasm2go/p132.Fn16260
func Fn16260(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16314 github.com/goccy/linuxwasm2go/p126.Fn16314
func Fn16314(*base.Module, int64, int32) int32
//go:linkname Fn16316 github.com/goccy/linuxwasm2go/p92.Fn16316
func Fn16316(*base.Module, int64, int64)
//go:linkname Fn16317 github.com/goccy/linuxwasm2go/p26.Fn16317
func Fn16317(*base.Module, int64)
//go:linkname Fn16348 github.com/goccy/linuxwasm2go/p96.Fn16348
func Fn16348(*base.Module, int64)
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16501 github.com/goccy/linuxwasm2go/p77.Fn16501
func Fn16501(*base.Module, int64, int64, int64) int64
//go:linkname Fn16533 github.com/goccy/linuxwasm2go/p93.Fn16533
func Fn16533(*base.Module, int64, int32, int32) int32
//go:linkname Fn16534 github.com/goccy/linuxwasm2go/p95.Fn16534
func Fn16534(*base.Module, int64, int32, int32) int32
//go:linkname Fn16578 github.com/goccy/linuxwasm2go/p71.Fn16578
func Fn16578(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17973 github.com/goccy/linuxwasm2go/p71.Fn17973
func Fn17973(*base.Module, int64)
