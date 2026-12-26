//go:build !(linux || darwin) || !arm64 && !amd64

package p38

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p68.Fn161
func Fn161(*base.Module, int64)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn171 github.com/goccy/linuxwasm2go/p104.Fn171
func Fn171(*base.Module, int64, int64)
//go:linkname Fn193 github.com/goccy/linuxwasm2go/p132.Fn193
func Fn193(*base.Module)
//go:linkname Fn194 github.com/goccy/linuxwasm2go/p112.Fn194
func Fn194(*base.Module)
//go:linkname Fn204 github.com/goccy/linuxwasm2go/p87.Fn204
func Fn204(*base.Module, int32, int64, int64, int32)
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
//go:linkname Fn262 github.com/goccy/linuxwasm2go/p125.Fn262
func Fn262(*base.Module)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p136.Fn333
func Fn333(*base.Module) int32
//go:linkname Fn351 github.com/goccy/linuxwasm2go/p85.Fn351
func Fn351(*base.Module, int64, int64, int32)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn362 github.com/goccy/linuxwasm2go/p102.Fn362
func Fn362(*base.Module, int64)
//go:linkname Fn374 github.com/goccy/linuxwasm2go/p96.Fn374
func Fn374(*base.Module, int64)
//go:linkname Fn387 github.com/goccy/linuxwasm2go/p53.Fn387
func Fn387(*base.Module, int64, int64)
//go:linkname Fn388 github.com/goccy/linuxwasm2go/p123.Fn388
func Fn388(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn454 github.com/goccy/linuxwasm2go/p57.Fn454
func Fn454(*base.Module, int64)
//go:linkname Fn458 github.com/goccy/linuxwasm2go/p29.Fn458
func Fn458(*base.Module, int64)
//go:linkname Fn537 github.com/goccy/linuxwasm2go/p135.Fn537
func Fn537(*base.Module, int64, int64, int64) int32
//go:linkname Fn558 github.com/goccy/linuxwasm2go/p132.Fn558
func Fn558(*base.Module)
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p133.Fn564
func Fn564(*base.Module, int64, int32) int32
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p99.Fn568
func Fn568(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn576 github.com/goccy/linuxwasm2go/p138.Fn576
func Fn576(*base.Module, int64)
//go:linkname Fn577 github.com/goccy/linuxwasm2go/p120.Fn577
func Fn577(*base.Module, int64, int64, int32)
//go:linkname Fn584 github.com/goccy/linuxwasm2go/p133.Fn584
func Fn584(*base.Module, int32, int64, int32)
//go:linkname Fn587 github.com/goccy/linuxwasm2go/p134.Fn587
func Fn587(*base.Module, int32, int32, int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p120.Fn596
func Fn596(*base.Module, int32, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p94.Fn597
func Fn597(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn748 github.com/goccy/linuxwasm2go/p138.Fn748
func Fn748(*base.Module, int64) int32
//go:linkname Fn751 github.com/goccy/linuxwasm2go/p135.Fn751
func Fn751(*base.Module, int64)
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p133.Fn757
func Fn757(*base.Module, int64)
//go:linkname Fn857 github.com/goccy/linuxwasm2go/p129.Fn857
func Fn857(*base.Module, int64, int32, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn941 github.com/goccy/linuxwasm2go/p111.Fn941
func Fn941(*base.Module, int64)
//go:linkname Fn944 github.com/goccy/linuxwasm2go/p35.Fn944
func Fn944(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p101.Fn1027
func Fn1027(*base.Module, int64, int32) int64
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p133.Fn1033
func Fn1033(*base.Module, int64)
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p138.Fn1374
func Fn1374(*base.Module, int64, int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p137.Fn1396
func Fn1396(*base.Module, int64) int64
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p135.Fn1397
func Fn1397(*base.Module, int64, int64)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1407 github.com/goccy/linuxwasm2go/p132.Fn1407
func Fn1407(*base.Module, int64, int64)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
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
//go:linkname Fn1524 github.com/goccy/linuxwasm2go/p137.Fn1524
func Fn1524(*base.Module, int64, int32, int32) int32
//go:linkname Fn1525 github.com/goccy/linuxwasm2go/p127.Fn1525
func Fn1525(*base.Module, int64) int32
//go:linkname Fn1526 github.com/goccy/linuxwasm2go/p118.Fn1526
func Fn1526(*base.Module, int64, int32, int32)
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
//go:linkname Fn1856 github.com/goccy/linuxwasm2go/p129.Fn1856
func Fn1856(*base.Module, int64, int64)
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p132.Fn1874
func Fn1874(*base.Module, int64, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1958 github.com/goccy/linuxwasm2go/p136.Fn1958
func Fn1958(*base.Module, int32)
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1966 github.com/goccy/linuxwasm2go/p137.Fn1966
func Fn1966(*base.Module, int64, int32) int64
//go:linkname Fn2064 github.com/goccy/linuxwasm2go/p136.Fn2064
func Fn2064(*base.Module, int64)
//go:linkname Fn2081 github.com/goccy/linuxwasm2go/p97.Fn2081
func Fn2081(*base.Module, int64)
//go:linkname Fn2212 github.com/goccy/linuxwasm2go/p132.Fn2212
func Fn2212(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2555 github.com/goccy/linuxwasm2go/p111.Fn2555
func Fn2555(*base.Module, int64, int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p111.Fn2557
func Fn2557(*base.Module, int64, int32) int32
//go:linkname Fn2575 github.com/goccy/linuxwasm2go/p135.Fn2575
func Fn2575(*base.Module, int64) int32
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p52.Fn2605
func Fn2605(*base.Module, int32, int32) int32
//go:linkname Fn2631 github.com/goccy/linuxwasm2go/p108.Fn2631
func Fn2631(*base.Module, int32, int32) int64
//go:linkname Fn2632 github.com/goccy/linuxwasm2go/p135.Fn2632
func Fn2632(*base.Module, int64)
//go:linkname Fn2636 github.com/goccy/linuxwasm2go/p134.Fn2636
func Fn2636(*base.Module, int64)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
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
//go:linkname Fn3745 github.com/goccy/linuxwasm2go/p90.Fn3745
func Fn3745(*base.Module, int32)
//go:linkname Fn3893 github.com/goccy/linuxwasm2go/p95.Fn3893
func Fn3893(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3932 github.com/goccy/linuxwasm2go/p130.Fn3932
func Fn3932(*base.Module, int64, int64) int32
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4029 github.com/goccy/linuxwasm2go/p65.Fn4029
func Fn4029(*base.Module, int64, int32, int64) int32
//go:linkname Fn4031 github.com/goccy/linuxwasm2go/p83.Fn4031
func Fn4031(*base.Module, int64, int32, int64) int32
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p131.Fn4410
func Fn4410(*base.Module, int64)
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p134.Fn4417
func Fn4417(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4426 github.com/goccy/linuxwasm2go/p92.Fn4426
func Fn4426(*base.Module, int64, int64) int64
//go:linkname Fn4432 github.com/goccy/linuxwasm2go/p136.Fn4432
func Fn4432(*base.Module, int64, int64) int32
//go:linkname Fn4453 github.com/goccy/linuxwasm2go/p133.Fn4453
func Fn4453(*base.Module, int64, int32, int32)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4482 github.com/goccy/linuxwasm2go/p78.Fn4482
func Fn4482(*base.Module, int64, int64) int64
//go:linkname Fn4484 github.com/goccy/linuxwasm2go/p125.Fn4484
func Fn4484(*base.Module, int64)
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4489 github.com/goccy/linuxwasm2go/p128.Fn4489
func Fn4489(*base.Module, int32)
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4627 github.com/goccy/linuxwasm2go/p133.Fn4627
func Fn4627(*base.Module, int64, int64, int64)
//go:linkname Fn4639 github.com/goccy/linuxwasm2go/p135.Fn4639
func Fn4639(*base.Module, int64, int64, int64)
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4868 github.com/goccy/linuxwasm2go/p127.Fn4868
func Fn4868(*base.Module, int64)
//go:linkname Fn4869 github.com/goccy/linuxwasm2go/p127.Fn4869
func Fn4869(*base.Module, int64)
//go:linkname Fn4928 github.com/goccy/linuxwasm2go/p94.Fn4928
func Fn4928(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4929 github.com/goccy/linuxwasm2go/p109.Fn4929
func Fn4929(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4960 github.com/goccy/linuxwasm2go/p90.Fn4960
func Fn4960(*base.Module, int64, int64, int64) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p130.Fn5821
func Fn5821(*base.Module, int64)
//go:linkname Fn5988 github.com/goccy/linuxwasm2go/p123.Fn5988
func Fn5988(*base.Module, int64) int32
//go:linkname Fn6002 github.com/goccy/linuxwasm2go/p87.Fn6002
func Fn6002(*base.Module, int64, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p134.Fn6146
func Fn6146(*base.Module, int64, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6400 github.com/goccy/linuxwasm2go/p84.Fn6400
func Fn6400(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn6409 github.com/goccy/linuxwasm2go/p114.Fn6409
func Fn6409(*base.Module, int64, int64, int64) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7983 github.com/goccy/linuxwasm2go/p135.Fn7983
func Fn7983(*base.Module, int64, int64) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8912 github.com/goccy/linuxwasm2go/p134.Fn8912
func Fn8912(*base.Module, int64, int64, int32)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10732 github.com/goccy/linuxwasm2go/p82.Fn10732
func Fn10732(*base.Module, int64, int64, int32) int64
//go:linkname Fn10750 github.com/goccy/linuxwasm2go/p118.Fn10750
func Fn10750(*base.Module, int64)
//go:linkname Fn10751 github.com/goccy/linuxwasm2go/p78.Fn10751
func Fn10751(*base.Module, int64)
//go:linkname Fn10752 github.com/goccy/linuxwasm2go/p29.Fn10752
func Fn10752(*base.Module, int64) int32
//go:linkname Fn10753 github.com/goccy/linuxwasm2go/p52.Fn10753
func Fn10753(*base.Module, int64) int32
//go:linkname Fn10755 github.com/goccy/linuxwasm2go/p45.Fn10755
func Fn10755(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn10756 github.com/goccy/linuxwasm2go/p100.Fn10756
func Fn10756(*base.Module, int64, int64, int64) int32
//go:linkname Fn10773 github.com/goccy/linuxwasm2go/p61.Fn10773
func Fn10773(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn10786 github.com/goccy/linuxwasm2go/p114.Fn10786
func Fn10786(*base.Module, int64, int64)
//go:linkname Fn10788 github.com/goccy/linuxwasm2go/p136.Fn10788
func Fn10788(*base.Module, int64, int64)
//go:linkname Fn10789 github.com/goccy/linuxwasm2go/p131.Fn10789
func Fn10789(*base.Module, int64, int64)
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
//go:linkname Fn10813 github.com/goccy/linuxwasm2go/p121.Fn10813
func Fn10813(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn10975 github.com/goccy/linuxwasm2go/p136.Fn10975
func Fn10975(*base.Module, int64) int32
//go:linkname Fn11140 github.com/goccy/linuxwasm2go/p71.Fn11140
func Fn11140(*base.Module, int64, int32, int32, int32)
//go:linkname Fn11145 github.com/goccy/linuxwasm2go/p131.Fn11145
func Fn11145(*base.Module, int64)
//go:linkname Fn11148 github.com/goccy/linuxwasm2go/p134.Fn11148
func Fn11148(*base.Module, int64, int64)
//go:linkname Fn11151 github.com/goccy/linuxwasm2go/p136.Fn11151
func Fn11151(*base.Module, int64, int64) int32
//go:linkname Fn11152 github.com/goccy/linuxwasm2go/p105.Fn11152
func Fn11152(*base.Module, int64, int64) int32
//go:linkname Fn11221 github.com/goccy/linuxwasm2go/p122.Fn11221
func Fn11221(*base.Module, int64, int32, int64) int32
//go:linkname Fn11242 github.com/goccy/linuxwasm2go/p95.Fn11242
func Fn11242(*base.Module, int64, int64, int32, int64, int32, int32, int64, int32) int32
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p135.Fn12018
func Fn12018(*base.Module, int64, int64, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12333 github.com/goccy/linuxwasm2go/p118.Fn12333
func Fn12333(*base.Module, int64, int32, int32) int32
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p116.Fn12335
func Fn12335(*base.Module, int64, int32, int32) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12396 github.com/goccy/linuxwasm2go/p119.Fn12396
func Fn12396(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn12397 github.com/goccy/linuxwasm2go/p109.Fn12397
func Fn12397(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12402 github.com/goccy/linuxwasm2go/p125.Fn12402
func Fn12402(*base.Module, int64)
//go:linkname Fn12412 github.com/goccy/linuxwasm2go/p137.Fn12412
func Fn12412(*base.Module, int64)
//go:linkname Fn12413 github.com/goccy/linuxwasm2go/p122.Fn12413
func Fn12413(*base.Module, int64)
//go:linkname Fn12573 github.com/goccy/linuxwasm2go/p67.Fn12573
func Fn12573(*base.Module, int64, int64) int64
//go:linkname Fn13524 github.com/goccy/linuxwasm2go/p107.Fn13524
func Fn13524(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p92.Fn13525
func Fn13525(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn14219 github.com/goccy/linuxwasm2go/p137.Fn14219
func Fn14219(*base.Module, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14227 github.com/goccy/linuxwasm2go/p31.Fn14227
func Fn14227(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn14228 github.com/goccy/linuxwasm2go/p137.Fn14228
func Fn14228(*base.Module, int64)
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p40.Fn14246
func Fn14246(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14249 github.com/goccy/linuxwasm2go/p81.Fn14249
func Fn14249(*base.Module, int64) int32
//go:linkname Fn14912 github.com/goccy/linuxwasm2go/p49.Fn14912
func Fn14912(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16413 github.com/goccy/linuxwasm2go/p134.Fn16413
func Fn16413(*base.Module, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16436 github.com/goccy/linuxwasm2go/p59.Fn16436
func Fn16436(*base.Module, int64, int64, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17675 github.com/goccy/linuxwasm2go/p138.Fn17675
func Fn17675(*base.Module, int64, int64) int32
//go:linkname Fn17696 github.com/goccy/linuxwasm2go/p45.Fn17696
func Fn17696(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17977 github.com/goccy/linuxwasm2go/p35.Fn17977
func Fn17977(*base.Module, int64)
//go:linkname Fn17979 github.com/goccy/linuxwasm2go/p138.Fn17979
func Fn17979(*base.Module, int64, int64) int32
