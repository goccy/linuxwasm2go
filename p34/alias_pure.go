//go:build !(linux || darwin) || !arm64 && !amd64

package p34

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn200 github.com/goccy/linuxwasm2go/p134.Fn200
func Fn200(*base.Module, int64, int64)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p136.Fn265
func Fn265(*base.Module, int64)
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p134.Fn371
func Fn371(*base.Module, int64)
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn780 github.com/goccy/linuxwasm2go/p111.Fn780
func Fn780(*base.Module, int64, int64)
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p131.Fn1389
func Fn1389(*base.Module, int64, int64, int32)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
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
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1535 github.com/goccy/linuxwasm2go/p132.Fn1535
func Fn1535(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1537 github.com/goccy/linuxwasm2go/p137.Fn1537
func Fn1537(*base.Module, int64)
//go:linkname Fn1539 github.com/goccy/linuxwasm2go/p137.Fn1539
func Fn1539(*base.Module, int64) int64
//go:linkname Fn1542 github.com/goccy/linuxwasm2go/p137.Fn1542
func Fn1542(*base.Module, int64, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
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
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2594 github.com/goccy/linuxwasm2go/p133.Fn2594
func Fn2594(*base.Module, int64, int64)
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2712 github.com/goccy/linuxwasm2go/p57.Fn2712
func Fn2712(*base.Module, int64)
//go:linkname Fn2754 github.com/goccy/linuxwasm2go/p104.Fn2754
func Fn2754(*base.Module, int64, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2904 github.com/goccy/linuxwasm2go/p59.Fn2904
func Fn2904(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p123.Fn3242
func Fn3242(*base.Module, int64)
//go:linkname Fn3333 github.com/goccy/linuxwasm2go/p99.Fn3333
func Fn3333(*base.Module, int64, int64, int64, int32)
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
//go:linkname Fn3621 github.com/goccy/linuxwasm2go/p109.Fn3621
func Fn3621(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3630 github.com/goccy/linuxwasm2go/p80.Fn3630
func Fn3630(*base.Module, int64, int64) int64
//go:linkname Fn3645 github.com/goccy/linuxwasm2go/p101.Fn3645
func Fn3645(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3924 github.com/goccy/linuxwasm2go/p101.Fn3924
func Fn3924(*base.Module, int64, int64) int32
//go:linkname Fn3932 github.com/goccy/linuxwasm2go/p130.Fn3932
func Fn3932(*base.Module, int64, int64) int32
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4223 github.com/goccy/linuxwasm2go/p118.Fn4223
func Fn4223(*base.Module, int32, int64, int64) int64
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5785 github.com/goccy/linuxwasm2go/p75.Fn5785
func Fn5785(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5900 github.com/goccy/linuxwasm2go/p66.Fn5900
func Fn5900(*base.Module, int64, int64, int64) int64
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p128.Fn5924
func Fn5924(*base.Module, int64)
//go:linkname Fn5929 github.com/goccy/linuxwasm2go/p120.Fn5929
func Fn5929(*base.Module, int64) int64
//go:linkname Fn5947 github.com/goccy/linuxwasm2go/p125.Fn5947
func Fn5947(*base.Module, int64, int64, int64)
//go:linkname Fn6148 github.com/goccy/linuxwasm2go/p54.Fn6148
func Fn6148(*base.Module, int64, int64) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p108.Fn7964
func Fn7964(*base.Module, int64, int64) int32
//go:linkname Fn8174 github.com/goccy/linuxwasm2go/p22.Fn8174
func Fn8174(*base.Module, int64, int64, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8695 github.com/goccy/linuxwasm2go/p122.Fn8695
func Fn8695(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8698 github.com/goccy/linuxwasm2go/p131.Fn8698
func Fn8698(*base.Module, int64, int64)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p128.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p129.Fn8700
func Fn8700(*base.Module, int64, int64)
//go:linkname Fn8701 github.com/goccy/linuxwasm2go/p126.Fn8701
func Fn8701(*base.Module, int64, int64)
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8733 github.com/goccy/linuxwasm2go/p121.Fn8733
func Fn8733(*base.Module, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8769 github.com/goccy/linuxwasm2go/p131.Fn8769
func Fn8769(*base.Module, int64, int32)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p99.Fn12001
func Fn12001(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn12002 github.com/goccy/linuxwasm2go/p94.Fn12002
func Fn12002(*base.Module, int64, int64, int64) int32
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12100 github.com/goccy/linuxwasm2go/p99.Fn12100
func Fn12100(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12149 github.com/goccy/linuxwasm2go/p105.Fn12149
func Fn12149(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12240 github.com/goccy/linuxwasm2go/p69.Fn12240
func Fn12240(*base.Module, int64, int64) int32
//go:linkname Fn12334 github.com/goccy/linuxwasm2go/p97.Fn12334
func Fn12334(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12337 github.com/goccy/linuxwasm2go/p78.Fn12337
func Fn12337(*base.Module, int64, int32, int64) int32
//go:linkname Fn12339 github.com/goccy/linuxwasm2go/p100.Fn12339
func Fn12339(*base.Module, int64, int32, int64) int32
//go:linkname Fn12341 github.com/goccy/linuxwasm2go/p105.Fn12341
func Fn12341(*base.Module, int64, int64) int32
//go:linkname Fn12344 github.com/goccy/linuxwasm2go/p105.Fn12344
func Fn12344(*base.Module, int64, int64, int64) int32
//go:linkname Fn12346 github.com/goccy/linuxwasm2go/p136.Fn12346
func Fn12346(*base.Module, int64, int32) int32
//go:linkname Fn12350 github.com/goccy/linuxwasm2go/p111.Fn12350
func Fn12350(*base.Module, int64, int32) int32
//go:linkname Fn12353 github.com/goccy/linuxwasm2go/p111.Fn12353
func Fn12353(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12370 github.com/goccy/linuxwasm2go/p43.Fn12370
func Fn12370(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn12410 github.com/goccy/linuxwasm2go/p74.Fn12410
func Fn12410(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12503 github.com/goccy/linuxwasm2go/p94.Fn12503
func Fn12503(*base.Module, int64, int64, int64) int32
//go:linkname Fn12507 github.com/goccy/linuxwasm2go/p134.Fn12507
func Fn12507(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn12548 github.com/goccy/linuxwasm2go/p117.Fn12548
func Fn12548(*base.Module, int64, int32, int64) int32
//go:linkname Fn14018 github.com/goccy/linuxwasm2go/p63.Fn14018
func Fn14018(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14046 github.com/goccy/linuxwasm2go/p116.Fn14046
func Fn14046(*base.Module, int64, int32) int32
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p137.Fn14475
func Fn14475(*base.Module, int64, int32) int64
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p99.Fn14563
func Fn14563(*base.Module, int64, int32)
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p115.Fn14574
func Fn14574(*base.Module, int64, int64, int32) int32
//go:linkname Fn14575 github.com/goccy/linuxwasm2go/p126.Fn14575
func Fn14575(*base.Module, int64, int64) int64
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p85.Fn14578
func Fn14578(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn14579 github.com/goccy/linuxwasm2go/p72.Fn14579
func Fn14579(*base.Module, int32, int32, int64, int64, int32) int32
//go:linkname Fn14582 github.com/goccy/linuxwasm2go/p89.Fn14582
func Fn14582(*base.Module, int64, int64, int32) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p136.Fn14601
func Fn14601(*base.Module, int64, int32) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14923 github.com/goccy/linuxwasm2go/p76.Fn14923
func Fn14923(*base.Module, int64, int64) int32
//go:linkname Fn14924 github.com/goccy/linuxwasm2go/p113.Fn14924
func Fn14924(*base.Module, int64, int64)
//go:linkname Fn14926 github.com/goccy/linuxwasm2go/p90.Fn14926
func Fn14926(*base.Module, int64, int64) int32
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16358 github.com/goccy/linuxwasm2go/p114.Fn16358
func Fn16358(*base.Module, int64, int64)
//go:linkname Fn16359 github.com/goccy/linuxwasm2go/p127.Fn16359
func Fn16359(*base.Module, int64, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16473 github.com/goccy/linuxwasm2go/p132.Fn16473
func Fn16473(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
