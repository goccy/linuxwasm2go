//go:build !(linux || darwin) || !arm64 && !amd64

package p98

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
//go:linkname Fn199 github.com/goccy/linuxwasm2go/p66.Fn199
func Fn199(*base.Module, int64)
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
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p137.Fn350
func Fn350(*base.Module, int64) int64
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn415 github.com/goccy/linuxwasm2go/p136.Fn415
func Fn415(*base.Module, int64) int64
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn441 github.com/goccy/linuxwasm2go/p103.Fn441
func Fn441(*base.Module, int32, int64, int32) int32
//go:linkname Fn443 github.com/goccy/linuxwasm2go/p113.Fn443
func Fn443(*base.Module, int32, int64, int32)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn531 github.com/goccy/linuxwasm2go/p137.Fn531
func Fn531(*base.Module, int64, int32) int32
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn538 github.com/goccy/linuxwasm2go/p124.Fn538
func Fn538(*base.Module, int64, int64, int32) int32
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
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn751 github.com/goccy/linuxwasm2go/p135.Fn751
func Fn751(*base.Module, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p51.Fn765
func Fn765(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p88.Fn811
func Fn811(*base.Module, int64)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn852 github.com/goccy/linuxwasm2go/p134.Fn852
func Fn852(*base.Module, int64, int32) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p120.Fn981
func Fn981(*base.Module, int64)
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p133.Fn1033
func Fn1033(*base.Module, int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p109.Fn1046
func Fn1046(*base.Module, int32) int32
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1055 github.com/goccy/linuxwasm2go/p133.Fn1055
func Fn1055(*base.Module, int64, int64)
//go:linkname Fn1056 github.com/goccy/linuxwasm2go/p133.Fn1056
func Fn1056(*base.Module, int64, int64)
//go:linkname Fn1057 github.com/goccy/linuxwasm2go/p133.Fn1057
func Fn1057(*base.Module, int64)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p108.Fn1112
func Fn1112(*base.Module, int64)
//go:linkname Fn1166 github.com/goccy/linuxwasm2go/p48.Fn1166
func Fn1166(*base.Module, int64, int64, int32) int32
//go:linkname Fn1175 github.com/goccy/linuxwasm2go/p90.Fn1175
func Fn1175(*base.Module, int64) int32
//go:linkname Fn1179 github.com/goccy/linuxwasm2go/p26.Fn1179
func Fn1179(*base.Module, int32, int64, int64, int32, int64) int32
//go:linkname Fn1286 github.com/goccy/linuxwasm2go/p110.Fn1286
func Fn1286(*base.Module, int64, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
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
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1515 github.com/goccy/linuxwasm2go/p136.Fn1515
func Fn1515(*base.Module, int64) int32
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
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p136.Fn1616
func Fn1616(*base.Module) int32
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn1953 github.com/goccy/linuxwasm2go/p137.Fn1953
func Fn1953(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2197 github.com/goccy/linuxwasm2go/p94.Fn2197
func Fn2197(*base.Module, int64, int64, int64) int32
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p114.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p127.Fn2628
func Fn2628(*base.Module, int64)
//go:linkname Fn2629 github.com/goccy/linuxwasm2go/p122.Fn2629
func Fn2629(*base.Module, int64, int32)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p131.Fn2709
func Fn2709(*base.Module, int64, int32)
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2717 github.com/goccy/linuxwasm2go/p95.Fn2717
func Fn2717(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p126.Fn2741
func Fn2741(*base.Module, int64, int32) int32
//go:linkname Fn2746 github.com/goccy/linuxwasm2go/p123.Fn2746
func Fn2746(*base.Module, int64)
//go:linkname Fn2750 github.com/goccy/linuxwasm2go/p114.Fn2750
func Fn2750(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2799 github.com/goccy/linuxwasm2go/p134.Fn2799
func Fn2799(*base.Module, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2839 github.com/goccy/linuxwasm2go/p138.Fn2839
func Fn2839(*base.Module)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p83.Fn2866
func Fn2866(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn2895 github.com/goccy/linuxwasm2go/p129.Fn2895
func Fn2895(*base.Module, int64) int32
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p128.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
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
//go:linkname Fn3151 github.com/goccy/linuxwasm2go/p137.Fn3151
func Fn3151(*base.Module, int64, int64) int32
//go:linkname Fn3180 github.com/goccy/linuxwasm2go/p54.Fn3180
func Fn3180(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn3181 github.com/goccy/linuxwasm2go/p112.Fn3181
func Fn3181(*base.Module, int64, int64, int32) int32
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p46.Fn3241
func Fn3241(*base.Module, int64)
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p114.Fn3256
func Fn3256(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn3257 github.com/goccy/linuxwasm2go/p137.Fn3257
func Fn3257(*base.Module, int64)
//go:linkname Fn3290 github.com/goccy/linuxwasm2go/p40.Fn3290
func Fn3290(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn3323 github.com/goccy/linuxwasm2go/p85.Fn3323
func Fn3323(*base.Module, int64, int64, int32)
//go:linkname Fn3324 github.com/goccy/linuxwasm2go/p120.Fn3324
func Fn3324(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3354 github.com/goccy/linuxwasm2go/p123.Fn3354
func Fn3354(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3356 github.com/goccy/linuxwasm2go/p63.Fn3356
func Fn3356(*base.Module, int64) int64
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p128.Fn3363
func Fn3363(*base.Module, int64, int64) int32
//go:linkname Fn3364 github.com/goccy/linuxwasm2go/p86.Fn3364
func Fn3364(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p128.Fn3368
func Fn3368(*base.Module, int64, int64, int32) int32
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p85.Fn3392
func Fn3392(*base.Module, int64, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p62.Fn3481
func Fn3481(*base.Module, int64, int32, int32, int32) int64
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
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p97.Fn3499
func Fn3499(*base.Module, int64, int64, int32) int32
//go:linkname Fn3500 github.com/goccy/linuxwasm2go/p106.Fn3500
func Fn3500(*base.Module, int64, int64, int64)
//go:linkname Fn3501 github.com/goccy/linuxwasm2go/p63.Fn3501
func Fn3501(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3621 github.com/goccy/linuxwasm2go/p109.Fn3621
func Fn3621(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3761 github.com/goccy/linuxwasm2go/p111.Fn3761
func Fn3761(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3857 github.com/goccy/linuxwasm2go/p127.Fn3857
func Fn3857(*base.Module, int64)
//go:linkname Fn3993 github.com/goccy/linuxwasm2go/p124.Fn3993
func Fn3993(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn3997 github.com/goccy/linuxwasm2go/p49.Fn3997
func Fn3997(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4008 github.com/goccy/linuxwasm2go/p128.Fn4008
func Fn4008(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4180 github.com/goccy/linuxwasm2go/p74.Fn4180
func Fn4180(*base.Module, int64, int32) int64
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p70.Fn4182
func Fn4182(*base.Module, int64, int64) int32
//go:linkname Fn4188 github.com/goccy/linuxwasm2go/p116.Fn4188
func Fn4188(*base.Module, int64) int32
//go:linkname Fn4189 github.com/goccy/linuxwasm2go/p123.Fn4189
func Fn4189(*base.Module, int64)
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4196 github.com/goccy/linuxwasm2go/p135.Fn4196
func Fn4196(*base.Module, int64, int32, int64) int32
//go:linkname Fn4242 github.com/goccy/linuxwasm2go/p90.Fn4242
func Fn4242(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4251 github.com/goccy/linuxwasm2go/p89.Fn4251
func Fn4251(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn4256 github.com/goccy/linuxwasm2go/p82.Fn4256
func Fn4256(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p128.Fn4277
func Fn4277(*base.Module, int64, int32, int32)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4331 github.com/goccy/linuxwasm2go/p86.Fn4331
func Fn4331(*base.Module, int64) int64
//go:linkname Fn4338 github.com/goccy/linuxwasm2go/p127.Fn4338
func Fn4338(*base.Module, int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4406 github.com/goccy/linuxwasm2go/p120.Fn4406
func Fn4406(*base.Module, int64)
//go:linkname Fn4407 github.com/goccy/linuxwasm2go/p138.Fn4407
func Fn4407(*base.Module, int64)
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p134.Fn4415
func Fn4415(*base.Module) int32
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p117.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn4429 github.com/goccy/linuxwasm2go/p137.Fn4429
func Fn4429(*base.Module, int64)
//go:linkname Fn4455 github.com/goccy/linuxwasm2go/p135.Fn4455
func Fn4455(*base.Module, int64, int64, int64)
//go:linkname Fn4461 github.com/goccy/linuxwasm2go/p93.Fn4461
func Fn4461(*base.Module, int64, int64, int64) int32
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4528 github.com/goccy/linuxwasm2go/p123.Fn4528
func Fn4528(*base.Module, int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p127.Fn4531
func Fn4531(*base.Module, int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p128.Fn4543
func Fn4543(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4545 github.com/goccy/linuxwasm2go/p134.Fn4545
func Fn4545(*base.Module, int64) int64
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4635 github.com/goccy/linuxwasm2go/p130.Fn4635
func Fn4635(*base.Module, int64, int64, int32) int64
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p88.Fn4691
func Fn4691(*base.Module, int64, int64, int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p135.Fn4692
func Fn4692(*base.Module, int64)
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4774 github.com/goccy/linuxwasm2go/p99.Fn4774
func Fn4774(*base.Module, int64, int64) int32
//go:linkname Fn4913 github.com/goccy/linuxwasm2go/p135.Fn4913
func Fn4913(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4914 github.com/goccy/linuxwasm2go/p134.Fn4914
func Fn4914(*base.Module, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p135.Fn4922
func Fn4922(*base.Module, int64, int64, int32) int32
//go:linkname Fn4923 github.com/goccy/linuxwasm2go/p135.Fn4923
func Fn4923(*base.Module, int64, int64, int32) int32
//go:linkname Fn4924 github.com/goccy/linuxwasm2go/p135.Fn4924
func Fn4924(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5175 github.com/goccy/linuxwasm2go/p133.Fn5175
func Fn5175(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p135.Fn5207
func Fn5207(*base.Module, int64)
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p73.Fn5380
func Fn5380(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5381 github.com/goccy/linuxwasm2go/p125.Fn5381
func Fn5381(*base.Module, int64, int64, int64) int64
//go:linkname Fn5382 github.com/goccy/linuxwasm2go/p89.Fn5382
func Fn5382(*base.Module, int64, int64, int64) int32
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p91.Fn5712
func Fn5712(*base.Module, int64)
//go:linkname Fn5778 github.com/goccy/linuxwasm2go/p102.Fn5778
func Fn5778(*base.Module, int64, int64) int64
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn6130 github.com/goccy/linuxwasm2go/p66.Fn6130
func Fn6130(*base.Module, int64, int64)
//go:linkname Fn6210 github.com/goccy/linuxwasm2go/p54.Fn6210
func Fn6210(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p126.Fn6332
func Fn6332(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6339 github.com/goccy/linuxwasm2go/p85.Fn6339
func Fn6339(*base.Module, int64, int32, int64, int32, int64, int64, int64, int64)
//go:linkname Fn6356 github.com/goccy/linuxwasm2go/p79.Fn6356
func Fn6356(*base.Module, int64)
//go:linkname Fn6443 github.com/goccy/linuxwasm2go/p36.Fn6443
func Fn6443(*base.Module, int64, int32) int32
//go:linkname Fn6510 github.com/goccy/linuxwasm2go/p122.Fn6510
func Fn6510(*base.Module, int64) int32
//go:linkname Fn6516 github.com/goccy/linuxwasm2go/p89.Fn6516
func Fn6516(*base.Module, int64, int32)
//go:linkname Fn6806 github.com/goccy/linuxwasm2go/p113.Fn6806
func Fn6806(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p102.Fn6830
func Fn6830(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6831 github.com/goccy/linuxwasm2go/p120.Fn6831
func Fn6831(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn6979 github.com/goccy/linuxwasm2go/p64.Fn6979
func Fn6979(*base.Module, int64, int64, int32) int32
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7266 github.com/goccy/linuxwasm2go/p137.Fn7266
func Fn7266(*base.Module, int64) int32
//go:linkname Fn7268 github.com/goccy/linuxwasm2go/p137.Fn7268
func Fn7268(*base.Module, int64)
//go:linkname Fn7270 github.com/goccy/linuxwasm2go/p137.Fn7270
func Fn7270(*base.Module, int64) int64
//go:linkname Fn7280 github.com/goccy/linuxwasm2go/p137.Fn7280
func Fn7280(*base.Module, int64) int64
//go:linkname Fn7309 github.com/goccy/linuxwasm2go/p108.Fn7309
func Fn7309(*base.Module, int64)
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p37.Fn7423
func Fn7423(*base.Module, int64, int32) int32
//go:linkname Fn7426 github.com/goccy/linuxwasm2go/p138.Fn7426
func Fn7426(*base.Module, int64) int32
//go:linkname Fn7660 github.com/goccy/linuxwasm2go/p115.Fn7660
func Fn7660(*base.Module, int64, int64)
//go:linkname Fn7664 github.com/goccy/linuxwasm2go/p136.Fn7664
func Fn7664(*base.Module, int64, int64)
//go:linkname Fn7681 github.com/goccy/linuxwasm2go/p136.Fn7681
func Fn7681(*base.Module, int64)
//go:linkname Fn7835 github.com/goccy/linuxwasm2go/p68.Fn7835
func Fn7835(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7837 github.com/goccy/linuxwasm2go/p113.Fn7837
func Fn7837(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7858 github.com/goccy/linuxwasm2go/p70.Fn7858
func Fn7858(*base.Module, int64, int64) int32
//go:linkname Fn7859 github.com/goccy/linuxwasm2go/p120.Fn7859
func Fn7859(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7865 github.com/goccy/linuxwasm2go/p103.Fn7865
func Fn7865(*base.Module, int64, int64) int32
//go:linkname Fn7893 github.com/goccy/linuxwasm2go/p108.Fn7893
func Fn7893(*base.Module, int64, int64, int32) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p108.Fn7964
func Fn7964(*base.Module, int64, int64) int32
//go:linkname Fn7966 github.com/goccy/linuxwasm2go/p135.Fn7966
func Fn7966(*base.Module, int64)
//go:linkname Fn8010 github.com/goccy/linuxwasm2go/p136.Fn8010
func Fn8010(*base.Module, int64, int64)
//go:linkname Fn8014 github.com/goccy/linuxwasm2go/p135.Fn8014
func Fn8014(*base.Module, int64, int32) int32
//go:linkname Fn8121 github.com/goccy/linuxwasm2go/p113.Fn8121
func Fn8121(*base.Module, int64, int32, int32) int64
//go:linkname Fn8122 github.com/goccy/linuxwasm2go/p113.Fn8122
func Fn8122(*base.Module, int64, int32, int32) int64
//go:linkname Fn8123 github.com/goccy/linuxwasm2go/p118.Fn8123
func Fn8123(*base.Module, int64, int32, int32) int64
//go:linkname Fn8124 github.com/goccy/linuxwasm2go/p128.Fn8124
func Fn8124(*base.Module, int64)
//go:linkname Fn8244 github.com/goccy/linuxwasm2go/p130.Fn8244
func Fn8244(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn8252 github.com/goccy/linuxwasm2go/p126.Fn8252
func Fn8252(*base.Module, int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p119.Fn8271
func Fn8271(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8406 github.com/goccy/linuxwasm2go/p113.Fn8406
func Fn8406(*base.Module, int64, int32) int32
//go:linkname Fn8606 github.com/goccy/linuxwasm2go/p97.Fn8606
func Fn8606(*base.Module)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8657 github.com/goccy/linuxwasm2go/p135.Fn8657
func Fn8657(*base.Module, int64) int32
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8721 github.com/goccy/linuxwasm2go/p76.Fn8721
func Fn8721(*base.Module, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn9169 github.com/goccy/linuxwasm2go/p137.Fn9169
func Fn9169(*base.Module, int64)
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn9417 github.com/goccy/linuxwasm2go/p106.Fn9417
func Fn9417(*base.Module, int64, int64) int64
//go:linkname Fn9448 github.com/goccy/linuxwasm2go/p128.Fn9448
func Fn9448(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p122.Fn9738
func Fn9738(*base.Module, int64, int64)
//go:linkname Fn9739 github.com/goccy/linuxwasm2go/p86.Fn9739
func Fn9739(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10566 github.com/goccy/linuxwasm2go/p67.Fn10566
func Fn10566(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn10635 github.com/goccy/linuxwasm2go/p93.Fn10635
func Fn10635(*base.Module, int64, int64, int32)
//go:linkname Fn10645 github.com/goccy/linuxwasm2go/p83.Fn10645
func Fn10645(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn11403 github.com/goccy/linuxwasm2go/p107.Fn11403
func Fn11403(*base.Module, int64, int64) int32
//go:linkname Fn11469 github.com/goccy/linuxwasm2go/p64.Fn11469
func Fn11469(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p85.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11471 github.com/goccy/linuxwasm2go/p75.Fn11471
func Fn11471(*base.Module, int64, int32, int32)
//go:linkname Fn11476 github.com/goccy/linuxwasm2go/p83.Fn11476
func Fn11476(*base.Module, int64, int64, int64) int32
//go:linkname Fn11478 github.com/goccy/linuxwasm2go/p71.Fn11478
func Fn11478(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn11689 github.com/goccy/linuxwasm2go/p68.Fn11689
func Fn11689(*base.Module, int64, int64) int32
//go:linkname Fn11788 github.com/goccy/linuxwasm2go/p117.Fn11788
func Fn11788(*base.Module, int64, int32) int32
//go:linkname Fn11793 github.com/goccy/linuxwasm2go/p62.Fn11793
func Fn11793(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn11837 github.com/goccy/linuxwasm2go/p110.Fn11837
func Fn11837(*base.Module, int64)
//go:linkname Fn11883 github.com/goccy/linuxwasm2go/p119.Fn11883
func Fn11883(*base.Module, int64, int32, int64) int64
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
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
//go:linkname Fn12078 github.com/goccy/linuxwasm2go/p73.Fn12078
func Fn12078(*base.Module, int64, int32) int32
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12180 github.com/goccy/linuxwasm2go/p104.Fn12180
func Fn12180(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12182 github.com/goccy/linuxwasm2go/p135.Fn12182
func Fn12182(*base.Module, int64)
//go:linkname Fn12187 github.com/goccy/linuxwasm2go/p103.Fn12187
func Fn12187(*base.Module, int64, int64) int32
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p123.Fn12226
func Fn12226(*base.Module, int64, int64) int64
//go:linkname Fn12241 github.com/goccy/linuxwasm2go/p136.Fn12241
func Fn12241(*base.Module, int64, int64, int64)
//go:linkname Fn12397 github.com/goccy/linuxwasm2go/p109.Fn12397
func Fn12397(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12402 github.com/goccy/linuxwasm2go/p125.Fn12402
func Fn12402(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12426 github.com/goccy/linuxwasm2go/p113.Fn12426
func Fn12426(*base.Module) int64
//go:linkname Fn12427 github.com/goccy/linuxwasm2go/p126.Fn12427
func Fn12427(*base.Module, int64)
//go:linkname Fn12496 github.com/goccy/linuxwasm2go/p136.Fn12496
func Fn12496(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p137.Fn12497
func Fn12497(*base.Module, int64, int32, int32)
//go:linkname Fn12650 github.com/goccy/linuxwasm2go/p111.Fn12650
func Fn12650(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12651 github.com/goccy/linuxwasm2go/p120.Fn12651
func Fn12651(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12652 github.com/goccy/linuxwasm2go/p76.Fn12652
func Fn12652(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12807 github.com/goccy/linuxwasm2go/p137.Fn12807
func Fn12807(*base.Module, int64)
//go:linkname Fn12972 github.com/goccy/linuxwasm2go/p114.Fn12972
func Fn12972(*base.Module, int64, int32, int32) int64
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p100.Fn13118
func Fn13118(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13149 github.com/goccy/linuxwasm2go/p122.Fn13149
func Fn13149(*base.Module, int64) int64
//go:linkname Fn13455 github.com/goccy/linuxwasm2go/p91.Fn13455
func Fn13455(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn13556 github.com/goccy/linuxwasm2go/p84.Fn13556
func Fn13556(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn13939 github.com/goccy/linuxwasm2go/p138.Fn13939
func Fn13939(*base.Module, int64)
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13991 github.com/goccy/linuxwasm2go/p73.Fn13991
func Fn13991(*base.Module, int64, int64) int64
//go:linkname Fn14018 github.com/goccy/linuxwasm2go/p63.Fn14018
func Fn14018(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p47.Fn14455
func Fn14455(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn14470 github.com/goccy/linuxwasm2go/p126.Fn14470
func Fn14470(*base.Module, int64)
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p75.Fn14608
func Fn14608(*base.Module, int64, int32, int64) int32
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14650 github.com/goccy/linuxwasm2go/p74.Fn14650
func Fn14650(*base.Module, int64, int64, int32) int32
//go:linkname Fn14707 github.com/goccy/linuxwasm2go/p120.Fn14707
func Fn14707(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn14709 github.com/goccy/linuxwasm2go/p60.Fn14709
func Fn14709(*base.Module, int64, int64, int64) int32
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p138.Fn15736
func Fn15736(*base.Module, int64) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p138.Fn15737
func Fn15737(*base.Module, int64) int32
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p137.Fn15739
func Fn15739(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15903 github.com/goccy/linuxwasm2go/p101.Fn15903
func Fn15903(*base.Module, int64, int32, int64) int32
//go:linkname Fn15906 github.com/goccy/linuxwasm2go/p127.Fn15906
func Fn15906(*base.Module, int32, int32, int32, int32, int64) int64
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16249 github.com/goccy/linuxwasm2go/p118.Fn16249
func Fn16249(*base.Module, int64, int64) int32
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16341 github.com/goccy/linuxwasm2go/p135.Fn16341
func Fn16341(*base.Module, int64, int64) int64
//go:linkname Fn16367 github.com/goccy/linuxwasm2go/p124.Fn16367
func Fn16367(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16427 github.com/goccy/linuxwasm2go/p67.Fn16427
func Fn16427(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16461 github.com/goccy/linuxwasm2go/p129.Fn16461
func Fn16461(*base.Module, int64, int64) int64
//go:linkname Fn16462 github.com/goccy/linuxwasm2go/p108.Fn16462
func Fn16462(*base.Module, int64, int32) int32
//go:linkname Fn16474 github.com/goccy/linuxwasm2go/p45.Fn16474
func Fn16474(*base.Module, int64)
//go:linkname Fn16476 github.com/goccy/linuxwasm2go/p84.Fn16476
func Fn16476(*base.Module, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17673 github.com/goccy/linuxwasm2go/p93.Fn17673
func Fn17673(*base.Module, int64)
//go:linkname Fn17897 github.com/goccy/linuxwasm2go/p69.Fn17897
func Fn17897(*base.Module, int64, int32)
//go:linkname Fn17978 github.com/goccy/linuxwasm2go/p138.Fn17978
func Fn17978(*base.Module, int64, int64)
