//go:build !(linux || darwin) || !arm64 && !amd64

package p64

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
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p137.Fn422
func Fn422(*base.Module) int32
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn428 github.com/goccy/linuxwasm2go/p133.Fn428
func Fn428(*base.Module, int32, int32)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p114.Fn555
func Fn555(*base.Module, int64)
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p103.Fn728
func Fn728(*base.Module, int64, int32) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn733 github.com/goccy/linuxwasm2go/p130.Fn733
func Fn733(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn744 github.com/goccy/linuxwasm2go/p69.Fn744
func Fn744(*base.Module, int64)
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p133.Fn856
func Fn856(*base.Module, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p100.Fn1080
func Fn1080(*base.Module, int64, int32) int64
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p97.Fn1081
func Fn1081(*base.Module, int64)
//go:linkname Fn1082 github.com/goccy/linuxwasm2go/p105.Fn1082
func Fn1082(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p135.Fn1404
func Fn1404(*base.Module, int64, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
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
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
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
//go:linkname Fn1738 github.com/goccy/linuxwasm2go/p134.Fn1738
func Fn1738(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p134.Fn1739
func Fn1739(*base.Module, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn1775 github.com/goccy/linuxwasm2go/p79.Fn1775
func Fn1775(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1955 github.com/goccy/linuxwasm2go/p129.Fn1955
func Fn1955(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p116.Fn1968
func Fn1968(*base.Module, int64)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2042 github.com/goccy/linuxwasm2go/p11.Fn2042
func Fn2042(*base.Module, int64, int32, int64)
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p110.Fn2558
func Fn2558(*base.Module, int64, int32) int32
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p129.Fn2595
func Fn2595(*base.Module, int32, int64) int32
//go:linkname Fn2629 github.com/goccy/linuxwasm2go/p122.Fn2629
func Fn2629(*base.Module, int64, int32)
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p116.Fn2689
func Fn2689(*base.Module, int64)
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p113.Fn2701
func Fn2701(*base.Module, int64, int64, int64) int32
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2717 github.com/goccy/linuxwasm2go/p95.Fn2717
func Fn2717(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn2746 github.com/goccy/linuxwasm2go/p123.Fn2746
func Fn2746(*base.Module, int64)
//go:linkname Fn2750 github.com/goccy/linuxwasm2go/p114.Fn2750
func Fn2750(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn2753 github.com/goccy/linuxwasm2go/p106.Fn2753
func Fn2753(*base.Module, int64, int32) int64
//go:linkname Fn2754 github.com/goccy/linuxwasm2go/p104.Fn2754
func Fn2754(*base.Module, int64, int64)
//go:linkname Fn2779 github.com/goccy/linuxwasm2go/p80.Fn2779
func Fn2779(*base.Module, int64, int64, int64) int64
//go:linkname Fn2795 github.com/goccy/linuxwasm2go/p110.Fn2795
func Fn2795(*base.Module, int64, int64)
//go:linkname Fn2823 github.com/goccy/linuxwasm2go/p99.Fn2823
func Fn2823(*base.Module, int64, int64, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2828 github.com/goccy/linuxwasm2go/p110.Fn2828
func Fn2828(*base.Module, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2846 github.com/goccy/linuxwasm2go/p116.Fn2846
func Fn2846(*base.Module, int64)
//go:linkname Fn2847 github.com/goccy/linuxwasm2go/p94.Fn2847
func Fn2847(*base.Module, int64, int64, int64) int32
//go:linkname Fn2850 github.com/goccy/linuxwasm2go/p100.Fn2850
func Fn2850(*base.Module, int64, int64, int64)
//go:linkname Fn2893 github.com/goccy/linuxwasm2go/p91.Fn2893
func Fn2893(*base.Module, int64) int32
//go:linkname Fn2898 github.com/goccy/linuxwasm2go/p92.Fn2898
func Fn2898(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn2904 github.com/goccy/linuxwasm2go/p59.Fn2904
func Fn2904(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p56.Fn3098
func Fn3098(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p69.Fn3171
func Fn3171(*base.Module, int64, int64)
//go:linkname Fn3182 github.com/goccy/linuxwasm2go/p128.Fn3182
func Fn3182(*base.Module, int64, int64) int64
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p133.Fn3221
func Fn3221(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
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
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3778 github.com/goccy/linuxwasm2go/p129.Fn3778
func Fn3778(*base.Module, int64, int64, int32) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3853 github.com/goccy/linuxwasm2go/p74.Fn3853
func Fn3853(*base.Module, int64) int32
//go:linkname Fn3920 github.com/goccy/linuxwasm2go/p124.Fn3920
func Fn3920(*base.Module, int64, int64) int32
//go:linkname Fn3921 github.com/goccy/linuxwasm2go/p132.Fn3921
func Fn3921(*base.Module, int64, int32, int64) int64
//go:linkname Fn3989 github.com/goccy/linuxwasm2go/p102.Fn3989
func Fn3989(*base.Module, int32, int64) int64
//go:linkname Fn3990 github.com/goccy/linuxwasm2go/p115.Fn3990
func Fn3990(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4094 github.com/goccy/linuxwasm2go/p132.Fn4094
func Fn4094(*base.Module, int64, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4194 github.com/goccy/linuxwasm2go/p103.Fn4194
func Fn4194(*base.Module, int64, int64) int64
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4338 github.com/goccy/linuxwasm2go/p127.Fn4338
func Fn4338(*base.Module, int64) int64
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4377 github.com/goccy/linuxwasm2go/p113.Fn4377
func Fn4377(*base.Module, int64, int64) int64
//go:linkname Fn4408 github.com/goccy/linuxwasm2go/p126.Fn4408
func Fn4408(*base.Module, int64, int32)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4425 github.com/goccy/linuxwasm2go/p124.Fn4425
func Fn4425(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn4449 github.com/goccy/linuxwasm2go/p133.Fn4449
func Fn4449(*base.Module, int64, int64) int32
//go:linkname Fn4453 github.com/goccy/linuxwasm2go/p133.Fn4453
func Fn4453(*base.Module, int64, int32, int32)
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p71.Fn4464
func Fn4464(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4466 github.com/goccy/linuxwasm2go/p133.Fn4466
func Fn4466(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4490 github.com/goccy/linuxwasm2go/p132.Fn4490
func Fn4490(*base.Module, int32, int64)
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p61.Fn4653
func Fn4653(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4658 github.com/goccy/linuxwasm2go/p93.Fn4658
func Fn4658(*base.Module, int64, int64, int64) int32
//go:linkname Fn4821 github.com/goccy/linuxwasm2go/p134.Fn4821
func Fn4821(*base.Module, int64, int32) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4936 github.com/goccy/linuxwasm2go/p127.Fn4936
func Fn4936(*base.Module, int64, int32) int64
//go:linkname Fn4959 github.com/goccy/linuxwasm2go/p135.Fn4959
func Fn4959(*base.Module, int64, int64) int32
//go:linkname Fn4960 github.com/goccy/linuxwasm2go/p90.Fn4960
func Fn4960(*base.Module, int64, int64, int64) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5008 github.com/goccy/linuxwasm2go/p136.Fn5008
func Fn5008(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p99.Fn5081
func Fn5081(*base.Module, int64)
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p83.Fn5083
func Fn5083(*base.Module, int64)
//go:linkname Fn5085 github.com/goccy/linuxwasm2go/p94.Fn5085
func Fn5085(*base.Module, int64, int64)
//go:linkname Fn5265 github.com/goccy/linuxwasm2go/p116.Fn5265
func Fn5265(*base.Module, int64) int64
//go:linkname Fn5411 github.com/goccy/linuxwasm2go/p125.Fn5411
func Fn5411(*base.Module, int64, int64, int64)
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p95.Fn5618
func Fn5618(*base.Module, int64, int64) int64
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p96.Fn5620
func Fn5620(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5630 github.com/goccy/linuxwasm2go/p101.Fn5630
func Fn5630(*base.Module, int64, int64)
//go:linkname Fn5785 github.com/goccy/linuxwasm2go/p75.Fn5785
func Fn5785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5795 github.com/goccy/linuxwasm2go/p99.Fn5795
func Fn5795(*base.Module, int64, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5796 github.com/goccy/linuxwasm2go/p104.Fn5796
func Fn5796(*base.Module, int64) int32
//go:linkname Fn5805 github.com/goccy/linuxwasm2go/p135.Fn5805
func Fn5805(*base.Module, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p126.Fn5874
func Fn5874(*base.Module, int64, int64)
//go:linkname Fn5891 github.com/goccy/linuxwasm2go/p66.Fn5891
func Fn5891(*base.Module, int64)
//go:linkname Fn5892 github.com/goccy/linuxwasm2go/p103.Fn5892
func Fn5892(*base.Module, int64)
//go:linkname Fn5922 github.com/goccy/linuxwasm2go/p89.Fn5922
func Fn5922(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5923 github.com/goccy/linuxwasm2go/p102.Fn5923
func Fn5923(*base.Module, int64)
//go:linkname Fn5956 github.com/goccy/linuxwasm2go/p120.Fn5956
func Fn5956(*base.Module, int64, int32) int32
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p38.Fn6152
func Fn6152(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn6225 github.com/goccy/linuxwasm2go/p103.Fn6225
func Fn6225(*base.Module, int64, int64, int32, int32, int64)
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p126.Fn6332
func Fn6332(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6508 github.com/goccy/linuxwasm2go/p129.Fn6508
func Fn6508(*base.Module, int64) int32
//go:linkname Fn6510 github.com/goccy/linuxwasm2go/p122.Fn6510
func Fn6510(*base.Module, int64) int32
//go:linkname Fn6787 github.com/goccy/linuxwasm2go/p61.Fn6787
func Fn6787(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6801 github.com/goccy/linuxwasm2go/p76.Fn6801
func Fn6801(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn6807 github.com/goccy/linuxwasm2go/p97.Fn6807
func Fn6807(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn6834 github.com/goccy/linuxwasm2go/p83.Fn6834
func Fn6834(*base.Module, int64, int64) int32
//go:linkname Fn6837 github.com/goccy/linuxwasm2go/p81.Fn6837
func Fn6837(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn6842 github.com/goccy/linuxwasm2go/p89.Fn6842
func Fn6842(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p126.Fn6843
func Fn6843(*base.Module, int64, int32, int64, int64)
//go:linkname Fn6850 github.com/goccy/linuxwasm2go/p128.Fn6850
func Fn6850(*base.Module, int64, int32, int32) int32
//go:linkname Fn6980 github.com/goccy/linuxwasm2go/p88.Fn6980
func Fn6980(*base.Module, int64, int64, int32)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7251 github.com/goccy/linuxwasm2go/p128.Fn7251
func Fn7251(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7255 github.com/goccy/linuxwasm2go/p107.Fn7255
func Fn7255(*base.Module, int64, int64, int32) int64
//go:linkname Fn7259 github.com/goccy/linuxwasm2go/p93.Fn7259
func Fn7259(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7292 github.com/goccy/linuxwasm2go/p137.Fn7292
func Fn7292(*base.Module, int64) int64
//go:linkname Fn7293 github.com/goccy/linuxwasm2go/p136.Fn7293
func Fn7293(*base.Module, int64) int64
//go:linkname Fn7418 github.com/goccy/linuxwasm2go/p86.Fn7418
func Fn7418(*base.Module, int64, int64, int64) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7992 github.com/goccy/linuxwasm2go/p135.Fn7992
func Fn7992(*base.Module, int64, int32, int64) int32
//go:linkname Fn7998 github.com/goccy/linuxwasm2go/p135.Fn7998
func Fn7998(*base.Module, int64) int32
//go:linkname Fn8023 github.com/goccy/linuxwasm2go/p135.Fn8023
func Fn8023(*base.Module, int32, int64) int32
//go:linkname Fn8024 github.com/goccy/linuxwasm2go/p135.Fn8024
func Fn8024(*base.Module, int64)
//go:linkname Fn8036 github.com/goccy/linuxwasm2go/p135.Fn8036
func Fn8036(*base.Module, int64, int64)
//go:linkname Fn8174 github.com/goccy/linuxwasm2go/p22.Fn8174
func Fn8174(*base.Module, int64, int64, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8657 github.com/goccy/linuxwasm2go/p135.Fn8657
func Fn8657(*base.Module, int64) int32
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8697 github.com/goccy/linuxwasm2go/p58.Fn8697
func Fn8697(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8720 github.com/goccy/linuxwasm2go/p122.Fn8720
func Fn8720(*base.Module, int64, int64, int64) int64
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
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p122.Fn8899
func Fn8899(*base.Module, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9448 github.com/goccy/linuxwasm2go/p128.Fn9448
func Fn9448(*base.Module, int64)
//go:linkname Fn9452 github.com/goccy/linuxwasm2go/p113.Fn9452
func Fn9452(*base.Module, int64, int64, int64) int32
//go:linkname Fn9644 github.com/goccy/linuxwasm2go/p124.Fn9644
func Fn9644(*base.Module, int64) int32
//go:linkname Fn9653 github.com/goccy/linuxwasm2go/p137.Fn9653
func Fn9653(*base.Module, int64, int64)
//go:linkname Fn9657 github.com/goccy/linuxwasm2go/p98.Fn9657
func Fn9657(*base.Module, int64, int64, int32) int32
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10033 github.com/goccy/linuxwasm2go/p138.Fn10033
func Fn10033(*base.Module, int64) int64
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p85.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11471 github.com/goccy/linuxwasm2go/p75.Fn11471
func Fn11471(*base.Module, int64, int32, int32)
//go:linkname Fn11472 github.com/goccy/linuxwasm2go/p60.Fn11472
func Fn11472(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11968 github.com/goccy/linuxwasm2go/p91.Fn11968
func Fn11968(*base.Module, int64, int64) int32
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11973 github.com/goccy/linuxwasm2go/p133.Fn11973
func Fn11973(*base.Module, int64) int64
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11984 github.com/goccy/linuxwasm2go/p124.Fn11984
func Fn11984(*base.Module, int64, int64)
//go:linkname Fn12015 github.com/goccy/linuxwasm2go/p138.Fn12015
func Fn12015(*base.Module, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12087 github.com/goccy/linuxwasm2go/p135.Fn12087
func Fn12087(*base.Module, int64, int32) int64
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12244 github.com/goccy/linuxwasm2go/p130.Fn12244
func Fn12244(*base.Module, int64, int64) int32
//go:linkname Fn12247 github.com/goccy/linuxwasm2go/p119.Fn12247
func Fn12247(*base.Module, int64)
//go:linkname Fn12372 github.com/goccy/linuxwasm2go/p88.Fn12372
func Fn12372(*base.Module, int64)
//go:linkname Fn12393 github.com/goccy/linuxwasm2go/p131.Fn12393
func Fn12393(*base.Module, int64, int32) int32
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn12777 github.com/goccy/linuxwasm2go/p121.Fn12777
func Fn12777(*base.Module, int64, int32) int32
//go:linkname Fn12778 github.com/goccy/linuxwasm2go/p91.Fn12778
func Fn12778(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn12779 github.com/goccy/linuxwasm2go/p97.Fn12779
func Fn12779(*base.Module, int64) int64
//go:linkname Fn13057 github.com/goccy/linuxwasm2go/p136.Fn13057
func Fn13057(*base.Module, int64)
//go:linkname Fn13058 github.com/goccy/linuxwasm2go/p136.Fn13058
func Fn13058(*base.Module, int64)
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p131.Fn13248
func Fn13248(*base.Module, int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p124.Fn13249
func Fn13249(*base.Module, int64)
//go:linkname Fn13252 github.com/goccy/linuxwasm2go/p128.Fn13252
func Fn13252(*base.Module, int64, int64) int32
//go:linkname Fn13255 github.com/goccy/linuxwasm2go/p84.Fn13255
func Fn13255(*base.Module, int64, int64, int32) int64
//go:linkname Fn13298 github.com/goccy/linuxwasm2go/p134.Fn13298
func Fn13298(*base.Module, int64)
//go:linkname Fn13300 github.com/goccy/linuxwasm2go/p59.Fn13300
func Fn13300(*base.Module, int64) int32
//go:linkname Fn13341 github.com/goccy/linuxwasm2go/p86.Fn13341
func Fn13341(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14037 github.com/goccy/linuxwasm2go/p106.Fn14037
func Fn14037(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14038 github.com/goccy/linuxwasm2go/p44.Fn14038
func Fn14038(*base.Module, int64, int64, int64, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn14040 github.com/goccy/linuxwasm2go/p126.Fn14040
func Fn14040(*base.Module, int64, int64) int32
//go:linkname Fn14045 github.com/goccy/linuxwasm2go/p99.Fn14045
func Fn14045(*base.Module, int64, int64, int64) int32
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p91.Fn14048
func Fn14048(*base.Module, int64, int64, int32, int32, int32, int64)
//go:linkname Fn14069 github.com/goccy/linuxwasm2go/p134.Fn14069
func Fn14069(*base.Module, int64)
//go:linkname Fn14088 github.com/goccy/linuxwasm2go/p136.Fn14088
func Fn14088(*base.Module, int64, int64, int32) int32
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p101.Fn14101
func Fn14101(*base.Module, int64, int64, int32) int32
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p85.Fn14140
func Fn14140(*base.Module, int64)
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p119.Fn14151
func Fn14151(*base.Module, int64)
//go:linkname Fn14260 github.com/goccy/linuxwasm2go/p48.Fn14260
func Fn14260(*base.Module, int64)
//go:linkname Fn14274 github.com/goccy/linuxwasm2go/p118.Fn14274
func Fn14274(*base.Module, int64)
//go:linkname Fn14972 github.com/goccy/linuxwasm2go/p120.Fn14972
func Fn14972(*base.Module, int64, int64, int64)
//go:linkname Fn14973 github.com/goccy/linuxwasm2go/p91.Fn14973
func Fn14973(*base.Module, int64, int64)
//go:linkname Fn14990 github.com/goccy/linuxwasm2go/p128.Fn14990
func Fn14990(*base.Module, int64, int64)
//go:linkname Fn14999 github.com/goccy/linuxwasm2go/p81.Fn14999
func Fn14999(*base.Module, int64)
//go:linkname Fn15003 github.com/goccy/linuxwasm2go/p126.Fn15003
func Fn15003(*base.Module, int64)
//go:linkname Fn15004 github.com/goccy/linuxwasm2go/p57.Fn15004
func Fn15004(*base.Module, int64, int64, int64) int32
//go:linkname Fn15018 github.com/goccy/linuxwasm2go/p115.Fn15018
func Fn15018(*base.Module, int64, int32)
//go:linkname Fn15020 github.com/goccy/linuxwasm2go/p125.Fn15020
func Fn15020(*base.Module, int64)
//go:linkname Fn15021 github.com/goccy/linuxwasm2go/p125.Fn15021
func Fn15021(*base.Module, int64)
//go:linkname Fn15026 github.com/goccy/linuxwasm2go/p84.Fn15026
func Fn15026(*base.Module, int64)
//go:linkname Fn15027 github.com/goccy/linuxwasm2go/p135.Fn15027
func Fn15027(*base.Module, int64)
//go:linkname Fn15028 github.com/goccy/linuxwasm2go/p118.Fn15028
func Fn15028(*base.Module, int64)
//go:linkname Fn15029 github.com/goccy/linuxwasm2go/p130.Fn15029
func Fn15029(*base.Module, int64)
//go:linkname Fn15040 github.com/goccy/linuxwasm2go/p94.Fn15040
func Fn15040(*base.Module, int64, int64) int32
//go:linkname Fn15042 github.com/goccy/linuxwasm2go/p126.Fn15042
func Fn15042(*base.Module, int64) int32
//go:linkname Fn15054 github.com/goccy/linuxwasm2go/p123.Fn15054
func Fn15054(*base.Module, int32, int64, int64)
//go:linkname Fn15057 github.com/goccy/linuxwasm2go/p138.Fn15057
func Fn15057(*base.Module, int32, int64)
//go:linkname Fn15073 github.com/goccy/linuxwasm2go/p136.Fn15073
func Fn15073(*base.Module, int64)
//go:linkname Fn15522 github.com/goccy/linuxwasm2go/p131.Fn15522
func Fn15522(*base.Module, int64, int32)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p116.Fn15740
func Fn15740(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15743 github.com/goccy/linuxwasm2go/p99.Fn15743
func Fn15743(*base.Module, int64, int32) int64
//go:linkname Fn15750 github.com/goccy/linuxwasm2go/p98.Fn15750
func Fn15750(*base.Module, int64) int64
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p125.Fn15909
func Fn15909(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn16003 github.com/goccy/linuxwasm2go/p19.Fn16003
func Fn16003(*base.Module, int64) int32
//go:linkname Fn16249 github.com/goccy/linuxwasm2go/p118.Fn16249
func Fn16249(*base.Module, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16255 github.com/goccy/linuxwasm2go/p138.Fn16255
func Fn16255(*base.Module, int64)
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16282 github.com/goccy/linuxwasm2go/p136.Fn16282
func Fn16282(*base.Module, int64, int64, int64)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16286 github.com/goccy/linuxwasm2go/p131.Fn16286
func Fn16286(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16387 github.com/goccy/linuxwasm2go/p89.Fn16387
func Fn16387(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16393 github.com/goccy/linuxwasm2go/p116.Fn16393
func Fn16393(*base.Module, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16398 github.com/goccy/linuxwasm2go/p134.Fn16398
func Fn16398(*base.Module, int64, int64, int64) int32
//go:linkname Fn16399 github.com/goccy/linuxwasm2go/p131.Fn16399
func Fn16399(*base.Module, int64, int32) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16461 github.com/goccy/linuxwasm2go/p129.Fn16461
func Fn16461(*base.Module, int64, int64) int64
//go:linkname Fn16466 github.com/goccy/linuxwasm2go/p136.Fn16466
func Fn16466(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn16475 github.com/goccy/linuxwasm2go/p71.Fn16475
func Fn16475(*base.Module, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17804 github.com/goccy/linuxwasm2go/p93.Fn17804
func Fn17804(*base.Module, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17832 github.com/goccy/linuxwasm2go/p33.Fn17832
func Fn17832(*base.Module, int64, int64, int64)
//go:linkname Fn17929 github.com/goccy/linuxwasm2go/p75.Fn17929
func Fn17929(*base.Module, int64)
