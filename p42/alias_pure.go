//go:build !(linux || darwin) || !arm64 && !amd64

package p42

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
//go:linkname Fn199 github.com/goccy/linuxwasm2go/p66.Fn199
func Fn199(*base.Module, int64)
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
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p136.Fn265
func Fn265(*base.Module, int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p134.Fn266
func Fn266(*base.Module, int64)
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
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn1055 github.com/goccy/linuxwasm2go/p133.Fn1055
func Fn1055(*base.Module, int64, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1108 github.com/goccy/linuxwasm2go/p87.Fn1108
func Fn1108(*base.Module, int64, int64)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p108.Fn1112
func Fn1112(*base.Module, int64)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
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
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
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
//go:linkname Fn1551 github.com/goccy/linuxwasm2go/p86.Fn1551
func Fn1551(*base.Module, int64, int64, int64) int32
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p85.Fn1556
func Fn1556(*base.Module, int64, int64)
//go:linkname Fn1557 github.com/goccy/linuxwasm2go/p100.Fn1557
func Fn1557(*base.Module, int64, int64, int64) int32
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1628 github.com/goccy/linuxwasm2go/p128.Fn1628
func Fn1628(*base.Module)
//go:linkname Fn1632 github.com/goccy/linuxwasm2go/p137.Fn1632
func Fn1632(*base.Module) int64
//go:linkname Fn1637 github.com/goccy/linuxwasm2go/p114.Fn1637
func Fn1637(*base.Module, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1795 github.com/goccy/linuxwasm2go/p71.Fn1795
func Fn1795(*base.Module, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1906 github.com/goccy/linuxwasm2go/p134.Fn1906
func Fn1906(*base.Module, int64) int32
//go:linkname Fn1918 github.com/goccy/linuxwasm2go/p29.Fn1918
func Fn1918(*base.Module, int64, int64) int64
//go:linkname Fn1922 github.com/goccy/linuxwasm2go/p128.Fn1922
func Fn1922(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p99.Fn1927
func Fn1927(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1936 github.com/goccy/linuxwasm2go/p136.Fn1936
func Fn1936(*base.Module, int64, int32)
//go:linkname Fn1937 github.com/goccy/linuxwasm2go/p122.Fn1937
func Fn1937(*base.Module, int64, int32, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p107.Fn2221
func Fn2221(*base.Module, int64, int64) int32
//go:linkname Fn2223 github.com/goccy/linuxwasm2go/p105.Fn2223
func Fn2223(*base.Module, int64, int64, int64) int64
//go:linkname Fn2225 github.com/goccy/linuxwasm2go/p79.Fn2225
func Fn2225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn2234 github.com/goccy/linuxwasm2go/p122.Fn2234
func Fn2234(*base.Module, int64) int32
//go:linkname Fn2256 github.com/goccy/linuxwasm2go/p121.Fn2256
func Fn2256(*base.Module, int64)
//go:linkname Fn2260 github.com/goccy/linuxwasm2go/p88.Fn2260
func Fn2260(*base.Module, int64, int64, int64) int32
//go:linkname Fn2261 github.com/goccy/linuxwasm2go/p72.Fn2261
func Fn2261(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn2262 github.com/goccy/linuxwasm2go/p46.Fn2262
func Fn2262(*base.Module, int64, int32, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn2265 github.com/goccy/linuxwasm2go/p102.Fn2265
func Fn2265(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn2266 github.com/goccy/linuxwasm2go/p97.Fn2266
func Fn2266(*base.Module, int64, int32, int32, int64, int64, int64) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p131.Fn2709
func Fn2709(*base.Module, int64, int32)
//go:linkname Fn2713 github.com/goccy/linuxwasm2go/p138.Fn2713
func Fn2713(*base.Module, int64)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2718 github.com/goccy/linuxwasm2go/p138.Fn2718
func Fn2718(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2790 github.com/goccy/linuxwasm2go/p101.Fn2790
func Fn2790(*base.Module, int64, int64, int64)
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p64.Fn2849
func Fn2849(*base.Module, int64, int64, int64)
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
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p103.Fn3178
func Fn3178(*base.Module, int64, int64) int32
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p134.Fn3451
func Fn3451(*base.Module, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4936 github.com/goccy/linuxwasm2go/p127.Fn4936
func Fn4936(*base.Module, int64, int32) int64
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5055 github.com/goccy/linuxwasm2go/p102.Fn5055
func Fn5055(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn5056 github.com/goccy/linuxwasm2go/p88.Fn5056
func Fn5056(*base.Module, int64, int64, int64) int32
//go:linkname Fn5057 github.com/goccy/linuxwasm2go/p103.Fn5057
func Fn5057(*base.Module, int64, int64, int32) int64
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p123.Fn5957
func Fn5957(*base.Module, int64, int32, int64) int64
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p96.Fn6097
func Fn6097(*base.Module, int64, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6128 github.com/goccy/linuxwasm2go/p70.Fn6128
func Fn6128(*base.Module, int64) int32
//go:linkname Fn6129 github.com/goccy/linuxwasm2go/p93.Fn6129
func Fn6129(*base.Module, int64, int32)
//go:linkname Fn6130 github.com/goccy/linuxwasm2go/p66.Fn6130
func Fn6130(*base.Module, int64, int64)
//go:linkname Fn6131 github.com/goccy/linuxwasm2go/p98.Fn6131
func Fn6131(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6287 github.com/goccy/linuxwasm2go/p87.Fn6287
func Fn6287(*base.Module, int64) int32
//go:linkname Fn6290 github.com/goccy/linuxwasm2go/p117.Fn6290
func Fn6290(*base.Module, int64)
//go:linkname Fn6321 github.com/goccy/linuxwasm2go/p136.Fn6321
func Fn6321(*base.Module, int64, int64) int32
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6443 github.com/goccy/linuxwasm2go/p36.Fn6443
func Fn6443(*base.Module, int64, int32) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6477 github.com/goccy/linuxwasm2go/p123.Fn6477
func Fn6477(*base.Module, int64, int32, int32) int32
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p124.Fn6507
func Fn6507(*base.Module, int64, int32)
//go:linkname Fn6509 github.com/goccy/linuxwasm2go/p122.Fn6509
func Fn6509(*base.Module, int64, int32) int32
//go:linkname Fn6681 github.com/goccy/linuxwasm2go/p92.Fn6681
func Fn6681(*base.Module, int64, int64)
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p54.Fn7611
func Fn7611(*base.Module, int64, int64, int32) int32
//go:linkname Fn8036 github.com/goccy/linuxwasm2go/p135.Fn8036
func Fn8036(*base.Module, int64, int64)
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8257 github.com/goccy/linuxwasm2go/p94.Fn8257
func Fn8257(*base.Module, int64, int32)
//go:linkname Fn8267 github.com/goccy/linuxwasm2go/p96.Fn8267
func Fn8267(*base.Module, int64)
//go:linkname Fn8268 github.com/goccy/linuxwasm2go/p92.Fn8268
func Fn8268(*base.Module, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p86.Fn8312
func Fn8312(*base.Module, int64)
//go:linkname Fn8313 github.com/goccy/linuxwasm2go/p109.Fn8313
func Fn8313(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8716 github.com/goccy/linuxwasm2go/p46.Fn8716
func Fn8716(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8817 github.com/goccy/linuxwasm2go/p72.Fn8817
func Fn8817(*base.Module, int64, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9373 github.com/goccy/linuxwasm2go/p104.Fn9373
func Fn9373(*base.Module) int32
//go:linkname Fn9374 github.com/goccy/linuxwasm2go/p103.Fn9374
func Fn9374(*base.Module) int32
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn10577 github.com/goccy/linuxwasm2go/p114.Fn10577
func Fn10577(*base.Module, int64, int64) int32
//go:linkname Fn10612 github.com/goccy/linuxwasm2go/p106.Fn10612
func Fn10612(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn10618 github.com/goccy/linuxwasm2go/p62.Fn10618
func Fn10618(*base.Module, int64, int64, int32, int64)
//go:linkname Fn10631 github.com/goccy/linuxwasm2go/p110.Fn10631
func Fn10631(*base.Module, int64, int64, int32) int64
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p131.Fn10634
func Fn10634(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10635 github.com/goccy/linuxwasm2go/p93.Fn10635
func Fn10635(*base.Module, int64, int64, int32)
//go:linkname Fn10639 github.com/goccy/linuxwasm2go/p30.Fn10639
func Fn10639(*base.Module, int64, int64, int32, int64, int32)
//go:linkname Fn10642 github.com/goccy/linuxwasm2go/p116.Fn10642
func Fn10642(*base.Module, int64, int32) int64
//go:linkname Fn10645 github.com/goccy/linuxwasm2go/p83.Fn10645
func Fn10645(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn10691 github.com/goccy/linuxwasm2go/p132.Fn10691
func Fn10691(*base.Module, int64, int64) int32
//go:linkname Fn10692 github.com/goccy/linuxwasm2go/p112.Fn10692
func Fn10692(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10696 github.com/goccy/linuxwasm2go/p103.Fn10696
func Fn10696(*base.Module, int64, int32, int64, int32, int32)
//go:linkname Fn10697 github.com/goccy/linuxwasm2go/p126.Fn10697
func Fn10697(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn10701 github.com/goccy/linuxwasm2go/p83.Fn10701
func Fn10701(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10712 github.com/goccy/linuxwasm2go/p103.Fn10712
func Fn10712(*base.Module, int64, int64) int64
//go:linkname Fn11689 github.com/goccy/linuxwasm2go/p68.Fn11689
func Fn11689(*base.Module, int64, int64) int32
//go:linkname Fn11702 github.com/goccy/linuxwasm2go/p124.Fn11702
func Fn11702(*base.Module, int64) int32
//go:linkname Fn11714 github.com/goccy/linuxwasm2go/p50.Fn11714
func Fn11714(*base.Module, int64, int64) int32
//go:linkname Fn11716 github.com/goccy/linuxwasm2go/p100.Fn11716
func Fn11716(*base.Module, int64, int64) int32
//go:linkname Fn11717 github.com/goccy/linuxwasm2go/p126.Fn11717
func Fn11717(*base.Module, int64, int64) int32
//go:linkname Fn11718 github.com/goccy/linuxwasm2go/p131.Fn11718
func Fn11718(*base.Module, int64, int64, int32) int32
//go:linkname Fn11719 github.com/goccy/linuxwasm2go/p78.Fn11719
func Fn11719(*base.Module, int64, int64) int32
//go:linkname Fn11775 github.com/goccy/linuxwasm2go/p105.Fn11775
func Fn11775(*base.Module, int64, int64) int32
//go:linkname Fn11864 github.com/goccy/linuxwasm2go/p98.Fn11864
func Fn11864(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p135.Fn11974
func Fn11974(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12054 github.com/goccy/linuxwasm2go/p65.Fn12054
func Fn12054(*base.Module, int64, int64) int32
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12070 github.com/goccy/linuxwasm2go/p131.Fn12070
func Fn12070(*base.Module, int64, int32)
//go:linkname Fn12071 github.com/goccy/linuxwasm2go/p102.Fn12071
func Fn12071(*base.Module, int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12139 github.com/goccy/linuxwasm2go/p117.Fn12139
func Fn12139(*base.Module, int64, int64, int32)
//go:linkname Fn12201 github.com/goccy/linuxwasm2go/p29.Fn12201
func Fn12201(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12202 github.com/goccy/linuxwasm2go/p115.Fn12202
func Fn12202(*base.Module, int64) int32
//go:linkname Fn12204 github.com/goccy/linuxwasm2go/p128.Fn12204
func Fn12204(*base.Module, int64, int64)
//go:linkname Fn12263 github.com/goccy/linuxwasm2go/p127.Fn12263
func Fn12263(*base.Module, int64) int32
//go:linkname Fn12264 github.com/goccy/linuxwasm2go/p79.Fn12264
func Fn12264(*base.Module, int64, int64, int64) int32
//go:linkname Fn12265 github.com/goccy/linuxwasm2go/p79.Fn12265
func Fn12265(*base.Module, int64, int32, int64) int32
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p88.Fn12300
func Fn12300(*base.Module, int64)
//go:linkname Fn12303 github.com/goccy/linuxwasm2go/p122.Fn12303
func Fn12303(*base.Module, int64) int32
//go:linkname Fn12304 github.com/goccy/linuxwasm2go/p125.Fn12304
func Fn12304(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p98.Fn12432
func Fn12432(*base.Module, int64)
//go:linkname Fn12437 github.com/goccy/linuxwasm2go/p113.Fn12437
func Fn12437(*base.Module, int64, int64, int64) int64
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12627 github.com/goccy/linuxwasm2go/p126.Fn12627
func Fn12627(*base.Module, int64) int32
//go:linkname Fn12628 github.com/goccy/linuxwasm2go/p102.Fn12628
func Fn12628(*base.Module, int64, int64) int32
//go:linkname Fn12797 github.com/goccy/linuxwasm2go/p113.Fn12797
func Fn12797(*base.Module, int64, int32, int32)
//go:linkname Fn12798 github.com/goccy/linuxwasm2go/p129.Fn12798
func Fn12798(*base.Module, int64)
//go:linkname Fn12799 github.com/goccy/linuxwasm2go/p126.Fn12799
func Fn12799(*base.Module, int64) int64
//go:linkname Fn12800 github.com/goccy/linuxwasm2go/p136.Fn12800
func Fn12800(*base.Module, int64, int64)
//go:linkname Fn12811 github.com/goccy/linuxwasm2go/p116.Fn12811
func Fn12811(*base.Module, int64, int32)
//go:linkname Fn12816 github.com/goccy/linuxwasm2go/p61.Fn12816
func Fn12816(*base.Module, int64, int64) int32
//go:linkname Fn12978 github.com/goccy/linuxwasm2go/p111.Fn12978
func Fn12978(*base.Module, int64, int64, int32)
//go:linkname Fn13038 github.com/goccy/linuxwasm2go/p104.Fn13038
func Fn13038(*base.Module, int64, int64) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p131.Fn13248
func Fn13248(*base.Module, int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p124.Fn13249
func Fn13249(*base.Module, int64)
//go:linkname Fn13251 github.com/goccy/linuxwasm2go/p104.Fn13251
func Fn13251(*base.Module, int64) int32
//go:linkname Fn13252 github.com/goccy/linuxwasm2go/p128.Fn13252
func Fn13252(*base.Module, int64, int64) int32
//go:linkname Fn13255 github.com/goccy/linuxwasm2go/p84.Fn13255
func Fn13255(*base.Module, int64, int64, int32) int64
//go:linkname Fn13259 github.com/goccy/linuxwasm2go/p84.Fn13259
func Fn13259(*base.Module, int64, int64) int32
//go:linkname Fn13298 github.com/goccy/linuxwasm2go/p134.Fn13298
func Fn13298(*base.Module, int64)
//go:linkname Fn13333 github.com/goccy/linuxwasm2go/p133.Fn13333
func Fn13333(*base.Module, int64, int64) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14060 github.com/goccy/linuxwasm2go/p127.Fn14060
func Fn14060(*base.Module, int64)
//go:linkname Fn14062 github.com/goccy/linuxwasm2go/p123.Fn14062
func Fn14062(*base.Module, int64, int64)
//go:linkname Fn14072 github.com/goccy/linuxwasm2go/p90.Fn14072
func Fn14072(*base.Module, int64, int64, int64) int32
//go:linkname Fn14077 github.com/goccy/linuxwasm2go/p69.Fn14077
func Fn14077(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn14086 github.com/goccy/linuxwasm2go/p97.Fn14086
func Fn14086(*base.Module, int64)
//go:linkname Fn14104 github.com/goccy/linuxwasm2go/p100.Fn14104
func Fn14104(*base.Module, int64)
//go:linkname Fn14122 github.com/goccy/linuxwasm2go/p100.Fn14122
func Fn14122(*base.Module, int64, int32)
//go:linkname Fn14254 github.com/goccy/linuxwasm2go/p40.Fn14254
func Fn14254(*base.Module, int64) int32
//go:linkname Fn14322 github.com/goccy/linuxwasm2go/p86.Fn14322
func Fn14322(*base.Module, int64, int64, int32) int64
//go:linkname Fn14439 github.com/goccy/linuxwasm2go/p104.Fn14439
func Fn14439(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn14534 github.com/goccy/linuxwasm2go/p137.Fn14534
func Fn14534(*base.Module, int64, int32)
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p138.Fn14573
func Fn14573(*base.Module, int64, int64) int32
//go:linkname Fn14577 github.com/goccy/linuxwasm2go/p108.Fn14577
func Fn14577(*base.Module, int64, int64) int32
//go:linkname Fn14697 github.com/goccy/linuxwasm2go/p93.Fn14697
func Fn14697(*base.Module, int64, int32) int64
//go:linkname Fn14917 github.com/goccy/linuxwasm2go/p124.Fn14917
func Fn14917(*base.Module, int64, int64) int32
//go:linkname Fn14929 github.com/goccy/linuxwasm2go/p127.Fn14929
func Fn14929(*base.Module, int64, int64) int32
//go:linkname Fn14935 github.com/goccy/linuxwasm2go/p113.Fn14935
func Fn14935(*base.Module, int64, int64, int32)
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16359 github.com/goccy/linuxwasm2go/p127.Fn16359
func Fn16359(*base.Module, int64, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16388 github.com/goccy/linuxwasm2go/p84.Fn16388
func Fn16388(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn16390 github.com/goccy/linuxwasm2go/p101.Fn16390
func Fn16390(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16465 github.com/goccy/linuxwasm2go/p91.Fn16465
func Fn16465(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16501 github.com/goccy/linuxwasm2go/p77.Fn16501
func Fn16501(*base.Module, int64, int64, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17795 github.com/goccy/linuxwasm2go/p28.Fn17795
func Fn17795(*base.Module, int64, int32, int32, int64)
