//go:build !(linux || darwin) || !arm64 && !amd64

package p47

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
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p134.Fn266
func Fn266(*base.Module, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p137.Fn350
func Fn350(*base.Module, int64) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn455 github.com/goccy/linuxwasm2go/p137.Fn455
func Fn455(*base.Module, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p114.Fn555
func Fn555(*base.Module, int64)
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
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
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1525 github.com/goccy/linuxwasm2go/p127.Fn1525
func Fn1525(*base.Module, int64) int32
//go:linkname Fn1526 github.com/goccy/linuxwasm2go/p118.Fn1526
func Fn1526(*base.Module, int64, int32, int32)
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
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p123.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p92.Fn1750
func Fn1750(*base.Module, int64, int32, int32) int32
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1961 github.com/goccy/linuxwasm2go/p127.Fn1961
func Fn1961(*base.Module) int64
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p134.Fn2584
func Fn2584(*base.Module, int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p131.Fn2708
func Fn2708(*base.Module, int64)
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p131.Fn2709
func Fn2709(*base.Module, int64, int32)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2973 github.com/goccy/linuxwasm2go/p137.Fn2973
func Fn2973(*base.Module, int64, int64, int32) int64
//go:linkname Fn3013 github.com/goccy/linuxwasm2go/p126.Fn3013
func Fn3013(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3142 github.com/goccy/linuxwasm2go/p19.Fn3142
func Fn3142(*base.Module, int64, int64)
//go:linkname Fn3147 github.com/goccy/linuxwasm2go/p119.Fn3147
func Fn3147(*base.Module, int64, int64)
//go:linkname Fn3149 github.com/goccy/linuxwasm2go/p84.Fn3149
func Fn3149(*base.Module, int64, int64)
//go:linkname Fn3293 github.com/goccy/linuxwasm2go/p62.Fn3293
func Fn3293(*base.Module, int64) int64
//go:linkname Fn3315 github.com/goccy/linuxwasm2go/p132.Fn3315
func Fn3315(*base.Module, int64)
//go:linkname Fn3343 github.com/goccy/linuxwasm2go/p79.Fn3343
func Fn3343(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3347 github.com/goccy/linuxwasm2go/p109.Fn3347
func Fn3347(*base.Module, int64) int32
//go:linkname Fn3348 github.com/goccy/linuxwasm2go/p105.Fn3348
func Fn3348(*base.Module, int64, int32) int32
//go:linkname Fn3349 github.com/goccy/linuxwasm2go/p101.Fn3349
func Fn3349(*base.Module, int64) int32
//go:linkname Fn3351 github.com/goccy/linuxwasm2go/p93.Fn3351
func Fn3351(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p128.Fn3363
func Fn3363(*base.Module, int64, int64) int32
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
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p125.Fn4177
func Fn4177(*base.Module, int64, int64, int32) int32
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4397 github.com/goccy/linuxwasm2go/p82.Fn4397
func Fn4397(*base.Module, int64) int64
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p131.Fn4410
func Fn4410(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4613 github.com/goccy/linuxwasm2go/p138.Fn4613
func Fn4613(*base.Module, int64) int64
//go:linkname Fn4726 github.com/goccy/linuxwasm2go/p135.Fn4726
func Fn4726(*base.Module, int64, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p100.Fn4882
func Fn4882(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p132.Fn4931
func Fn4931(*base.Module, int64)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5276 github.com/goccy/linuxwasm2go/p105.Fn5276
func Fn5276(*base.Module, int64)
//go:linkname Fn5277 github.com/goccy/linuxwasm2go/p118.Fn5277
func Fn5277(*base.Module, int64, int64)
//go:linkname Fn5283 github.com/goccy/linuxwasm2go/p120.Fn5283
func Fn5283(*base.Module, int64)
//go:linkname Fn5285 github.com/goccy/linuxwasm2go/p103.Fn5285
func Fn5285(*base.Module, int64, int64, int64)
//go:linkname Fn5866 github.com/goccy/linuxwasm2go/p116.Fn5866
func Fn5866(*base.Module, int64, int64, int64) int32
//go:linkname Fn5867 github.com/goccy/linuxwasm2go/p137.Fn5867
func Fn5867(*base.Module, int64, int64)
//go:linkname Fn5956 github.com/goccy/linuxwasm2go/p120.Fn5956
func Fn5956(*base.Module, int64, int32) int32
//go:linkname Fn5979 github.com/goccy/linuxwasm2go/p124.Fn5979
func Fn5979(*base.Module, int64, int64, int32) int32
//go:linkname Fn5988 github.com/goccy/linuxwasm2go/p123.Fn5988
func Fn5988(*base.Module, int64) int32
//go:linkname Fn5989 github.com/goccy/linuxwasm2go/p119.Fn5989
func Fn5989(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5991 github.com/goccy/linuxwasm2go/p121.Fn5991
func Fn5991(*base.Module, int64, int32, int64) int32
//go:linkname Fn6013 github.com/goccy/linuxwasm2go/p134.Fn6013
func Fn6013(*base.Module, int64, int32) int32
//go:linkname Fn6014 github.com/goccy/linuxwasm2go/p43.Fn6014
func Fn6014(*base.Module, int64, int32, int32) int32
//go:linkname Fn6039 github.com/goccy/linuxwasm2go/p57.Fn6039
func Fn6039(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn6040 github.com/goccy/linuxwasm2go/p59.Fn6040
func Fn6040(*base.Module, int64, int64, int64) int32
//go:linkname Fn6070 github.com/goccy/linuxwasm2go/p95.Fn6070
func Fn6070(*base.Module, int64, int64, int64) int32
//go:linkname Fn6082 github.com/goccy/linuxwasm2go/p110.Fn6082
func Fn6082(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn6083 github.com/goccy/linuxwasm2go/p137.Fn6083
func Fn6083(*base.Module, int64, int32) int32
//go:linkname Fn6086 github.com/goccy/linuxwasm2go/p86.Fn6086
func Fn6086(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn6087 github.com/goccy/linuxwasm2go/p106.Fn6087
func Fn6087(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6138 github.com/goccy/linuxwasm2go/p80.Fn6138
func Fn6138(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p134.Fn6146
func Fn6146(*base.Module, int64, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6200 github.com/goccy/linuxwasm2go/p81.Fn6200
func Fn6200(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn6213 github.com/goccy/linuxwasm2go/p67.Fn6213
func Fn6213(*base.Module, int64)
//go:linkname Fn6221 github.com/goccy/linuxwasm2go/p44.Fn6221
func Fn6221(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6337 github.com/goccy/linuxwasm2go/p130.Fn6337
func Fn6337(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6402 github.com/goccy/linuxwasm2go/p9.Fn6402
func Fn6402(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6410 github.com/goccy/linuxwasm2go/p9.Fn6410
func Fn6410(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6437 github.com/goccy/linuxwasm2go/p114.Fn6437
func Fn6437(*base.Module, int64, int32, int64)
//go:linkname Fn6452 github.com/goccy/linuxwasm2go/p73.Fn6452
func Fn6452(*base.Module, int64, int64) int32
//go:linkname Fn6453 github.com/goccy/linuxwasm2go/p85.Fn6453
func Fn6453(*base.Module, int64, int64) int32
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6491 github.com/goccy/linuxwasm2go/p137.Fn6491
func Fn6491(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6547 github.com/goccy/linuxwasm2go/p73.Fn6547
func Fn6547(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6553 github.com/goccy/linuxwasm2go/p102.Fn6553
func Fn6553(*base.Module, int64, int32, int32) int64
//go:linkname Fn6571 github.com/goccy/linuxwasm2go/p53.Fn6571
func Fn6571(*base.Module, int64, int64) int32
//go:linkname Fn6586 github.com/goccy/linuxwasm2go/p132.Fn6586
func Fn6586(*base.Module, int64, int32, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p108.Fn7964
func Fn7964(*base.Module, int64, int64) int32
//go:linkname Fn8197 github.com/goccy/linuxwasm2go/p120.Fn8197
func Fn8197(*base.Module, int64, int32) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8659 github.com/goccy/linuxwasm2go/p133.Fn8659
func Fn8659(*base.Module, int64)
//go:linkname Fn8686 github.com/goccy/linuxwasm2go/p95.Fn8686
func Fn8686(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p51.Fn8919
func Fn8919(*base.Module, int64, int32, int32) int32
//go:linkname Fn9373 github.com/goccy/linuxwasm2go/p104.Fn9373
func Fn9373(*base.Module) int32
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10080 github.com/goccy/linuxwasm2go/p137.Fn10080
func Fn10080(*base.Module, int64, int64) int32
//go:linkname Fn10252 github.com/goccy/linuxwasm2go/p136.Fn10252
func Fn10252(*base.Module, int64) int64
//go:linkname Fn10278 github.com/goccy/linuxwasm2go/p105.Fn10278
func Fn10278(*base.Module, int64, int64, int32) int64
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p135.Fn12018
func Fn12018(*base.Module, int64, int64, int64)
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12078 github.com/goccy/linuxwasm2go/p73.Fn12078
func Fn12078(*base.Module, int64, int32) int32
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12165 github.com/goccy/linuxwasm2go/p64.Fn12165
func Fn12165(*base.Module, int64, int64, int64)
//go:linkname Fn12227 github.com/goccy/linuxwasm2go/p134.Fn12227
func Fn12227(*base.Module, int64, int64) int64
//go:linkname Fn12240 github.com/goccy/linuxwasm2go/p69.Fn12240
func Fn12240(*base.Module, int64, int64) int32
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12338 github.com/goccy/linuxwasm2go/p135.Fn12338
func Fn12338(*base.Module, int64, int32, int64) int32
//go:linkname Fn12339 github.com/goccy/linuxwasm2go/p100.Fn12339
func Fn12339(*base.Module, int64, int32, int64) int32
//go:linkname Fn12341 github.com/goccy/linuxwasm2go/p105.Fn12341
func Fn12341(*base.Module, int64, int64) int32
//go:linkname Fn12344 github.com/goccy/linuxwasm2go/p105.Fn12344
func Fn12344(*base.Module, int64, int64, int64) int32
//go:linkname Fn12360 github.com/goccy/linuxwasm2go/p56.Fn12360
func Fn12360(*base.Module)
//go:linkname Fn12402 github.com/goccy/linuxwasm2go/p125.Fn12402
func Fn12402(*base.Module, int64)
//go:linkname Fn12410 github.com/goccy/linuxwasm2go/p74.Fn12410
func Fn12410(*base.Module, int64)
//go:linkname Fn12413 github.com/goccy/linuxwasm2go/p122.Fn12413
func Fn12413(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn13991 github.com/goccy/linuxwasm2go/p73.Fn13991
func Fn13991(*base.Module, int64, int64) int64
//go:linkname Fn14016 github.com/goccy/linuxwasm2go/p79.Fn14016
func Fn14016(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14036 github.com/goccy/linuxwasm2go/p133.Fn14036
func Fn14036(*base.Module, int64, int64, int64, int64, int32, int32, int64, int64, int32) int32
//go:linkname Fn14040 github.com/goccy/linuxwasm2go/p126.Fn14040
func Fn14040(*base.Module, int64, int64) int32
//go:linkname Fn14041 github.com/goccy/linuxwasm2go/p127.Fn14041
func Fn14041(*base.Module, int64)
//go:linkname Fn14176 github.com/goccy/linuxwasm2go/p109.Fn14176
func Fn14176(*base.Module, int64, int64, int64) int32
//go:linkname Fn14180 github.com/goccy/linuxwasm2go/p122.Fn14180
func Fn14180(*base.Module, int64)
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p115.Fn14181
func Fn14181(*base.Module, int64)
//go:linkname Fn14183 github.com/goccy/linuxwasm2go/p30.Fn14183
func Fn14183(*base.Module, int64, int64, int32) int32
//go:linkname Fn14185 github.com/goccy/linuxwasm2go/p102.Fn14185
func Fn14185(*base.Module, int64, int64)
//go:linkname Fn14187 github.com/goccy/linuxwasm2go/p83.Fn14187
func Fn14187(*base.Module, int64, int32)
//go:linkname Fn14188 github.com/goccy/linuxwasm2go/p53.Fn14188
func Fn14188(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14189 github.com/goccy/linuxwasm2go/p97.Fn14189
func Fn14189(*base.Module, int64, int64, int64)
//go:linkname Fn14190 github.com/goccy/linuxwasm2go/p36.Fn14190
func Fn14190(*base.Module, int64, int64)
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p29.Fn14207
func Fn14207(*base.Module, int64, int64) int32
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14227 github.com/goccy/linuxwasm2go/p31.Fn14227
func Fn14227(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn14248 github.com/goccy/linuxwasm2go/p128.Fn14248
func Fn14248(*base.Module, int64, int32, int32)
//go:linkname Fn14279 github.com/goccy/linuxwasm2go/p76.Fn14279
func Fn14279(*base.Module, int64, int64, int32)
//go:linkname Fn14478 github.com/goccy/linuxwasm2go/p82.Fn14478
func Fn14478(*base.Module, int64, int64, int32, int64, int32)
//go:linkname Fn14483 github.com/goccy/linuxwasm2go/p87.Fn14483
func Fn14483(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn14600 github.com/goccy/linuxwasm2go/p107.Fn14600
func Fn14600(*base.Module, int64, int32) int64
//go:linkname Fn14640 github.com/goccy/linuxwasm2go/p79.Fn14640
func Fn14640(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn14643 github.com/goccy/linuxwasm2go/p56.Fn14643
func Fn14643(*base.Module, int64) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14652 github.com/goccy/linuxwasm2go/p138.Fn14652
func Fn14652(*base.Module, int64)
//go:linkname Fn14867 github.com/goccy/linuxwasm2go/p106.Fn14867
func Fn14867(*base.Module, int64)
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16288 github.com/goccy/linuxwasm2go/p123.Fn16288
func Fn16288(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16307 github.com/goccy/linuxwasm2go/p138.Fn16307
func Fn16307(*base.Module, int64, int32)
//go:linkname Fn16320 github.com/goccy/linuxwasm2go/p108.Fn16320
func Fn16320(*base.Module, int64) int64
//go:linkname Fn16337 github.com/goccy/linuxwasm2go/p91.Fn16337
func Fn16337(*base.Module, int64, int64)
//go:linkname Fn16338 github.com/goccy/linuxwasm2go/p82.Fn16338
func Fn16338(*base.Module, int64, int64) int32
//go:linkname Fn16339 github.com/goccy/linuxwasm2go/p61.Fn16339
func Fn16339(*base.Module, int64, int64, int32) int64
//go:linkname Fn16340 github.com/goccy/linuxwasm2go/p111.Fn16340
func Fn16340(*base.Module, int64, int64) int64
//go:linkname Fn16341 github.com/goccy/linuxwasm2go/p135.Fn16341
func Fn16341(*base.Module, int64, int64) int64
//go:linkname Fn16342 github.com/goccy/linuxwasm2go/p111.Fn16342
func Fn16342(*base.Module, int64, int64, int64) int32
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16345 github.com/goccy/linuxwasm2go/p12.Fn16345
func Fn16345(*base.Module, int64)
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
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
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16403 github.com/goccy/linuxwasm2go/p136.Fn16403
func Fn16403(*base.Module, int64, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16460 github.com/goccy/linuxwasm2go/p131.Fn16460
func Fn16460(*base.Module, int64, int64) int64
//go:linkname Fn16473 github.com/goccy/linuxwasm2go/p132.Fn16473
func Fn16473(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn16478 github.com/goccy/linuxwasm2go/p1.Fn16478
func Fn16478(*base.Module, int64, int64, int64, int64)
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16501 github.com/goccy/linuxwasm2go/p77.Fn16501
func Fn16501(*base.Module, int64, int64, int64) int64
//go:linkname Fn16525 github.com/goccy/linuxwasm2go/p92.Fn16525
func Fn16525(*base.Module, int32, int32, int64, int32, int64) int64
//go:linkname Fn17686 github.com/goccy/linuxwasm2go/p45.Fn17686
func Fn17686(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn17687 github.com/goccy/linuxwasm2go/p16.Fn17687
func Fn17687(*base.Module, int64, int64, int64) int32
//go:linkname Fn17688 github.com/goccy/linuxwasm2go/p40.Fn17688
func Fn17688(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn17689 github.com/goccy/linuxwasm2go/p100.Fn17689
func Fn17689(*base.Module, int64, int64, int64)
//go:linkname Fn17690 github.com/goccy/linuxwasm2go/p39.Fn17690
func Fn17690(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17691 github.com/goccy/linuxwasm2go/p65.Fn17691
func Fn17691(*base.Module, int64, int64)
//go:linkname Fn17692 github.com/goccy/linuxwasm2go/p8.Fn17692
func Fn17692(*base.Module, int64, int64)
//go:linkname Fn17700 github.com/goccy/linuxwasm2go/p38.Fn17700
func Fn17700(*base.Module, int64, int64, int32)
