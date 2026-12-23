//go:build !(linux || darwin) || !arm64 && !amd64

package p13

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn317 github.com/goccy/linuxwasm2go/p114.Fn317
func Fn317(*base.Module) int32
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn373 github.com/goccy/linuxwasm2go/p108.Fn373
func Fn373(*base.Module, int32)
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn468 github.com/goccy/linuxwasm2go/p110.Fn468
func Fn468(*base.Module, int32, int64, int32)
//go:linkname Fn473 github.com/goccy/linuxwasm2go/p64.Fn473
func Fn473(*base.Module, int64)
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p46.Fn567
func Fn567(*base.Module, int32, int64, int64)
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p79.Fn574
func Fn574(*base.Module, int64, int32, int64) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn901 github.com/goccy/linuxwasm2go/p101.Fn901
func Fn901(*base.Module, int64, int64, int32)
//go:linkname Fn903 github.com/goccy/linuxwasm2go/p107.Fn903
func Fn903(*base.Module, int64, int64, int32)
//go:linkname Fn905 github.com/goccy/linuxwasm2go/p103.Fn905
func Fn905(*base.Module, int64, int64)
//go:linkname Fn912 github.com/goccy/linuxwasm2go/p83.Fn912
func Fn912(*base.Module, int64, int32)
//go:linkname Fn1017 github.com/goccy/linuxwasm2go/p80.Fn1017
func Fn1017(*base.Module, int64, int32)
//go:linkname Fn1067 github.com/goccy/linuxwasm2go/p42.Fn1067
func Fn1067(*base.Module, int64, int64) int32
//go:linkname Fn1173 github.com/goccy/linuxwasm2go/p112.Fn1173
func Fn1173(*base.Module, int32) int32
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p111.Fn1215
func Fn1215(*base.Module, int64)
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p113.Fn1363
func Fn1363(*base.Module, int64) int32
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p109.Fn1367
func Fn1367(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1369 github.com/goccy/linuxwasm2go/p114.Fn1369
func Fn1369(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1448 github.com/goccy/linuxwasm2go/p107.Fn1448
func Fn1448(*base.Module) int32
//go:linkname Fn1460 github.com/goccy/linuxwasm2go/p105.Fn1460
func Fn1460(*base.Module)
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1469 github.com/goccy/linuxwasm2go/p92.Fn1469
func Fn1469(*base.Module, int64)
//go:linkname Fn1586 github.com/goccy/linuxwasm2go/p96.Fn1586
func Fn1586(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1635 github.com/goccy/linuxwasm2go/p55.Fn1635
func Fn1635(*base.Module, int32)
//go:linkname Fn1637 github.com/goccy/linuxwasm2go/p75.Fn1637
func Fn1637(*base.Module)
//go:linkname Fn1638 github.com/goccy/linuxwasm2go/p77.Fn1638
func Fn1638(*base.Module, int64)
//go:linkname Fn1705 github.com/goccy/linuxwasm2go/p115.Fn1705
func Fn1705(*base.Module, int64) int64
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1743 github.com/goccy/linuxwasm2go/p100.Fn1743
func Fn1743(*base.Module, int64, int64, int64) int64
//go:linkname Fn1744 github.com/goccy/linuxwasm2go/p105.Fn1744
func Fn1744(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1754 github.com/goccy/linuxwasm2go/p114.Fn1754
func Fn1754(*base.Module, int64) int64
//go:linkname Fn1755 github.com/goccy/linuxwasm2go/p96.Fn1755
func Fn1755(*base.Module, int64, int64, int32, int32)
//go:linkname Fn1757 github.com/goccy/linuxwasm2go/p74.Fn1757
func Fn1757(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1807 github.com/goccy/linuxwasm2go/p96.Fn1807
func Fn1807(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1931 github.com/goccy/linuxwasm2go/p78.Fn1931
func Fn1931(*base.Module, int64, int64, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p95.Fn2077
func Fn2077(*base.Module, int32, int64) int32
//go:linkname Fn2368 github.com/goccy/linuxwasm2go/p106.Fn2368
func Fn2368(*base.Module, int32, int64) int32
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p99.Fn2401
func Fn2401(*base.Module, int64, int32)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3254 github.com/goccy/linuxwasm2go/p92.Fn3254
func Fn3254(*base.Module, int64, int64)
//go:linkname Fn3264 github.com/goccy/linuxwasm2go/p96.Fn3264
func Fn3264(*base.Module, int64, int64) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p50.Fn3519
func Fn3519(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3547 github.com/goccy/linuxwasm2go/p113.Fn3547
func Fn3547(*base.Module, int64, int32, int32) int32
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p24.Fn8215
func Fn8215(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8249 github.com/goccy/linuxwasm2go/p100.Fn8249
func Fn8249(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8378 github.com/goccy/linuxwasm2go/p112.Fn8378
func Fn8378(*base.Module, int32) int32
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p82.Fn8919
func Fn8919(*base.Module) int32
//go:linkname Fn8963 github.com/goccy/linuxwasm2go/p84.Fn8963
func Fn8963(*base.Module, int64, int64) int64
//go:linkname Fn8964 github.com/goccy/linuxwasm2go/p77.Fn8964
func Fn8964(*base.Module, int64, int64) int64
//go:linkname Fn8967 github.com/goccy/linuxwasm2go/p72.Fn8967
func Fn8967(*base.Module, int64, int64) int64
//go:linkname Fn8968 github.com/goccy/linuxwasm2go/p64.Fn8968
func Fn8968(*base.Module, int64, int64) int32
//go:linkname Fn8970 github.com/goccy/linuxwasm2go/p81.Fn8970
func Fn8970(*base.Module, int64, int64) int32
//go:linkname Fn8993 github.com/goccy/linuxwasm2go/p105.Fn8993
func Fn8993(*base.Module, int64)
//go:linkname Fn8997 github.com/goccy/linuxwasm2go/p91.Fn8997
func Fn8997(*base.Module, int64, int64, int64) int32
//go:linkname Fn8998 github.com/goccy/linuxwasm2go/p82.Fn8998
func Fn8998(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn9015 github.com/goccy/linuxwasm2go/p96.Fn9015
func Fn9015(*base.Module, int64) int64
//go:linkname Fn9016 github.com/goccy/linuxwasm2go/p114.Fn9016
func Fn9016(*base.Module, int64, int64)
//go:linkname Fn9017 github.com/goccy/linuxwasm2go/p105.Fn9017
func Fn9017(*base.Module, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9209 github.com/goccy/linuxwasm2go/p101.Fn9209
func Fn9209(*base.Module, int64, int64) int32
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9366 github.com/goccy/linuxwasm2go/p62.Fn9366
func Fn9366(*base.Module, int64, int32) int32
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn11447 github.com/goccy/linuxwasm2go/p98.Fn11447
func Fn11447(*base.Module, int64, int32)
//go:linkname Fn11450 github.com/goccy/linuxwasm2go/p59.Fn11450
func Fn11450(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11461 github.com/goccy/linuxwasm2go/p110.Fn11461
func Fn11461(*base.Module, int64)
//go:linkname Fn11483 github.com/goccy/linuxwasm2go/p73.Fn11483
func Fn11483(*base.Module, int64, int64, int64) int32
//go:linkname Fn11486 github.com/goccy/linuxwasm2go/p112.Fn11486
func Fn11486(*base.Module, int64, int64) int32
//go:linkname Fn11487 github.com/goccy/linuxwasm2go/p109.Fn11487
func Fn11487(*base.Module, int64)
//go:linkname Fn11488 github.com/goccy/linuxwasm2go/p113.Fn11488
func Fn11488(*base.Module, int64)
//go:linkname Fn11490 github.com/goccy/linuxwasm2go/p112.Fn11490
func Fn11490(*base.Module, int64, int32, int32) int32
//go:linkname Fn11491 github.com/goccy/linuxwasm2go/p114.Fn11491
func Fn11491(*base.Module, int64, int32)
//go:linkname Fn11499 github.com/goccy/linuxwasm2go/p112.Fn11499
func Fn11499(*base.Module, int64, int64, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p79.Fn11546
func Fn11546(*base.Module, int64, int32)
//go:linkname Fn11556 github.com/goccy/linuxwasm2go/p57.Fn11556
func Fn11556(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn11558 github.com/goccy/linuxwasm2go/p82.Fn11558
func Fn11558(*base.Module, int64, int64, int32)
//go:linkname Fn11559 github.com/goccy/linuxwasm2go/p54.Fn11559
func Fn11559(*base.Module, int64, int32) int32
//go:linkname Fn11615 github.com/goccy/linuxwasm2go/p66.Fn11615
func Fn11615(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn11618 github.com/goccy/linuxwasm2go/p65.Fn11618
func Fn11618(*base.Module, int64, int64, int64) int64
//go:linkname Fn11619 github.com/goccy/linuxwasm2go/p37.Fn11619
func Fn11619(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11630 github.com/goccy/linuxwasm2go/p83.Fn11630
func Fn11630(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11632 github.com/goccy/linuxwasm2go/p99.Fn11632
func Fn11632(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11897 github.com/goccy/linuxwasm2go/p99.Fn11897
func Fn11897(*base.Module, int64)
//go:linkname Fn11901 github.com/goccy/linuxwasm2go/p111.Fn11901
func Fn11901(*base.Module, int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn13579 github.com/goccy/linuxwasm2go/p108.Fn13579
func Fn13579(*base.Module, int64)
//go:linkname Fn13588 github.com/goccy/linuxwasm2go/p101.Fn13588
func Fn13588(*base.Module, int64, int32)
//go:linkname Fn13592 github.com/goccy/linuxwasm2go/p79.Fn13592
func Fn13592(*base.Module, int64, int32)
//go:linkname Fn13645 github.com/goccy/linuxwasm2go/p49.Fn13645
func Fn13645(*base.Module, int64, int64, int32) int32
//go:linkname Fn13646 github.com/goccy/linuxwasm2go/p87.Fn13646
func Fn13646(*base.Module, int64, int64, int64) int32
//go:linkname Fn13690 github.com/goccy/linuxwasm2go/p97.Fn13690
func Fn13690(*base.Module, int64, int32)
//go:linkname Fn13696 github.com/goccy/linuxwasm2go/p88.Fn13696
func Fn13696(*base.Module, int64) int32
//go:linkname Fn13697 github.com/goccy/linuxwasm2go/p18.Fn13697
func Fn13697(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn13710 github.com/goccy/linuxwasm2go/p101.Fn13710
func Fn13710(*base.Module, int64, int32)
//go:linkname Fn13718 github.com/goccy/linuxwasm2go/p105.Fn13718
func Fn13718(*base.Module, int64, int32, int32)
//go:linkname Fn13724 github.com/goccy/linuxwasm2go/p24.Fn13724
func Fn13724(*base.Module, int64) int32
//go:linkname Fn13955 github.com/goccy/linuxwasm2go/p92.Fn13955
func Fn13955(*base.Module, int64, int32, int32) int32
//go:linkname Fn13991 github.com/goccy/linuxwasm2go/p67.Fn13991
func Fn13991(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p104.Fn14091
func Fn14091(*base.Module, int64)
//go:linkname Fn14095 github.com/goccy/linuxwasm2go/p61.Fn14095
func Fn14095(*base.Module, int32, int32, int64, int32, int32, int64, int32)
//go:linkname Fn14098 github.com/goccy/linuxwasm2go/p54.Fn14098
func Fn14098(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn14167 github.com/goccy/linuxwasm2go/p72.Fn14167
func Fn14167(*base.Module, int64, int64) int32
//go:linkname Fn14174 github.com/goccy/linuxwasm2go/p98.Fn14174
func Fn14174(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn14176 github.com/goccy/linuxwasm2go/p43.Fn14176
func Fn14176(*base.Module, int64, int64, int64) int32
//go:linkname Fn14177 github.com/goccy/linuxwasm2go/p35.Fn14177
func Fn14177(*base.Module, int64, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn14178 github.com/goccy/linuxwasm2go/p71.Fn14178
func Fn14178(*base.Module, int64, int64)
//go:linkname Fn14179 github.com/goccy/linuxwasm2go/p63.Fn14179
func Fn14179(*base.Module, int64, int32, int32)
//go:linkname Fn14180 github.com/goccy/linuxwasm2go/p75.Fn14180
func Fn14180(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn15711 github.com/goccy/linuxwasm2go/p101.Fn15711
func Fn15711(*base.Module, int64, int64) int32
//go:linkname Fn15717 github.com/goccy/linuxwasm2go/p114.Fn15717
func Fn15717(*base.Module, int64)
//go:linkname Fn15784 github.com/goccy/linuxwasm2go/p78.Fn15784
func Fn15784(*base.Module, int64) int32
//go:linkname Fn15788 github.com/goccy/linuxwasm2go/p75.Fn15788
func Fn15788(*base.Module, int64)
//go:linkname Fn15791 github.com/goccy/linuxwasm2go/p75.Fn15791
func Fn15791(*base.Module, int64, int64, int32)
//go:linkname Fn15792 github.com/goccy/linuxwasm2go/p68.Fn15792
func Fn15792(*base.Module, int64)
//go:linkname Fn15795 github.com/goccy/linuxwasm2go/p34.Fn15795
func Fn15795(*base.Module, int64, int64)
//go:linkname Fn15813 github.com/goccy/linuxwasm2go/p62.Fn15813
func Fn15813(*base.Module, int64, int32)
//go:linkname Fn15817 github.com/goccy/linuxwasm2go/p68.Fn15817
func Fn15817(*base.Module, int64, int32, int32, int64, int32, int64, int32, int32) int64
//go:linkname Fn15818 github.com/goccy/linuxwasm2go/p80.Fn15818
func Fn15818(*base.Module, int64, int32, int32)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn16981 github.com/goccy/linuxwasm2go/p24.Fn16981
func Fn16981(*base.Module, int64, int32, int32) int32
//go:linkname Fn16982 github.com/goccy/linuxwasm2go/p20.Fn16982
func Fn16982(*base.Module, int64, int32, int32, int64, int64, int64, int64, int64, int64)
//go:linkname Fn16983 github.com/goccy/linuxwasm2go/p33.Fn16983
func Fn16983(*base.Module, int64, int32, int32) int32
//go:linkname Fn16984 github.com/goccy/linuxwasm2go/p9.Fn16984
func Fn16984(*base.Module, int64, int32, int32) int32
//go:linkname Fn16985 github.com/goccy/linuxwasm2go/p38.Fn16985
func Fn16985(*base.Module, int64, int32, int32) int32
//go:linkname Fn16986 github.com/goccy/linuxwasm2go/p25.Fn16986
func Fn16986(*base.Module, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn16989 github.com/goccy/linuxwasm2go/p61.Fn16989
func Fn16989(*base.Module, int64, int32) int32
//go:linkname Fn16993 github.com/goccy/linuxwasm2go/p36.Fn16993
func Fn16993(*base.Module, int64, int64, int64, int64, int64, int32, int64)
//go:linkname Fn16994 github.com/goccy/linuxwasm2go/p41.Fn16994
func Fn16994(*base.Module, int64, int64, int64, int64, int64, int32, int64)
//go:linkname Fn16995 github.com/goccy/linuxwasm2go/p21.Fn16995
func Fn16995(*base.Module, int32, int64, int64, int64, int32, int64) int64
//go:linkname Fn17004 github.com/goccy/linuxwasm2go/p78.Fn17004
func Fn17004(*base.Module, int32, int32, int64, int32, int32, int64) int32
