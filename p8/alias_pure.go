//go:build !(linux || darwin) || !arm64 && !amd64

package p8

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p46.Fn567
func Fn567(*base.Module, int32, int64, int64)
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p79.Fn1353
func Fn1353(*base.Module, int64, int32, int64)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5582 github.com/goccy/linuxwasm2go/p111.Fn5582
func Fn5582(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5585 github.com/goccy/linuxwasm2go/p100.Fn5585
func Fn5585(*base.Module, int64, int32, int64) int64
//go:linkname Fn5586 github.com/goccy/linuxwasm2go/p109.Fn5586
func Fn5586(*base.Module, int64, int32) int64
//go:linkname Fn5587 github.com/goccy/linuxwasm2go/p40.Fn5587
func Fn5587(*base.Module, int64, int32, int32) int64
//go:linkname Fn5591 github.com/goccy/linuxwasm2go/p106.Fn5591
func Fn5591(*base.Module, int64, int32, int64) int32
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p94.Fn5594
func Fn5594(*base.Module, int64, int64, int32) int32
//go:linkname Fn5606 github.com/goccy/linuxwasm2go/p104.Fn5606
func Fn5606(*base.Module, int64, int64, int32) int32
//go:linkname Fn5820 github.com/goccy/linuxwasm2go/p69.Fn5820
func Fn5820(*base.Module, int64, int32, int32) int32
//go:linkname Fn5825 github.com/goccy/linuxwasm2go/p61.Fn5825
func Fn5825(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn5835 github.com/goccy/linuxwasm2go/p37.Fn5835
func Fn5835(*base.Module, int64, int64, int32, int32)
//go:linkname Fn5836 github.com/goccy/linuxwasm2go/p55.Fn5836
func Fn5836(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn5839 github.com/goccy/linuxwasm2go/p77.Fn5839
func Fn5839(*base.Module, int64, int64, int64)
//go:linkname Fn5844 github.com/goccy/linuxwasm2go/p27.Fn5844
func Fn5844(*base.Module, int64, int32) int32
//go:linkname Fn5853 github.com/goccy/linuxwasm2go/p58.Fn5853
func Fn5853(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn5854 github.com/goccy/linuxwasm2go/p38.Fn5854
func Fn5854(*base.Module, int64, int64)
//go:linkname Fn5946 github.com/goccy/linuxwasm2go/p113.Fn5946
func Fn5946(*base.Module, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p107.Fn5962
func Fn5962(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p100.Fn8274
func Fn8274(*base.Module, int64, int64, int64) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11571 github.com/goccy/linuxwasm2go/p111.Fn11571
func Fn11571(*base.Module, int64, int32)
//go:linkname Fn12580 github.com/goccy/linuxwasm2go/p105.Fn12580
func Fn12580(*base.Module, int64, int32) int32
//go:linkname Fn12584 github.com/goccy/linuxwasm2go/p98.Fn12584
func Fn12584(*base.Module, int64, int32, int32, int32)
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p110.Fn12590
func Fn12590(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn12597 github.com/goccy/linuxwasm2go/p107.Fn12597
func Fn12597(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12706 github.com/goccy/linuxwasm2go/p114.Fn12706
func Fn12706(*base.Module, int64, int32) int32
//go:linkname Fn12708 github.com/goccy/linuxwasm2go/p114.Fn12708
func Fn12708(*base.Module, int64, int32)
//go:linkname Fn12896 github.com/goccy/linuxwasm2go/p81.Fn12896
func Fn12896(*base.Module, int64, int64) int32
//go:linkname Fn12926 github.com/goccy/linuxwasm2go/p71.Fn12926
func Fn12926(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn12928 github.com/goccy/linuxwasm2go/p73.Fn12928
func Fn12928(*base.Module, int64)
//go:linkname Fn12950 github.com/goccy/linuxwasm2go/p41.Fn12950
func Fn12950(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn12956 github.com/goccy/linuxwasm2go/p87.Fn12956
func Fn12956(*base.Module, int64, int64, int32)
//go:linkname Fn12960 github.com/goccy/linuxwasm2go/p98.Fn12960
func Fn12960(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p74.Fn12963
func Fn12963(*base.Module, int64, int64)
//go:linkname Fn12973 github.com/goccy/linuxwasm2go/p76.Fn12973
func Fn12973(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn12983 github.com/goccy/linuxwasm2go/p44.Fn12983
func Fn12983(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64, int64) int32
//go:linkname Fn12992 github.com/goccy/linuxwasm2go/p59.Fn12992
func Fn12992(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64, int64, int32) int32
//go:linkname Fn13006 github.com/goccy/linuxwasm2go/p91.Fn13006
func Fn13006(*base.Module, int64, int64, int32, int32, int32, int32, int64, int64, int32) int32
//go:linkname Fn13027 github.com/goccy/linuxwasm2go/p64.Fn13027
func Fn13027(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn13176 github.com/goccy/linuxwasm2go/p56.Fn13176
func Fn13176(*base.Module, int64, int64, int32) int32
//go:linkname Fn14743 github.com/goccy/linuxwasm2go/p81.Fn14743
func Fn14743(*base.Module, int64, int64, int32)
//go:linkname Fn14787 github.com/goccy/linuxwasm2go/p81.Fn14787
func Fn14787(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15238 github.com/goccy/linuxwasm2go/p97.Fn15238
func Fn15238(*base.Module, int64, int32)
//go:linkname Fn15241 github.com/goccy/linuxwasm2go/p87.Fn15241
func Fn15241(*base.Module, int64, int32)
//go:linkname Fn15242 github.com/goccy/linuxwasm2go/p80.Fn15242
func Fn15242(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15251 github.com/goccy/linuxwasm2go/p50.Fn15251
func Fn15251(*base.Module, int64, int64, int64, int32)
//go:linkname Fn15256 github.com/goccy/linuxwasm2go/p64.Fn15256
func Fn15256(*base.Module, int64) int32
//go:linkname Fn15271 github.com/goccy/linuxwasm2go/p65.Fn15271
func Fn15271(*base.Module, int64)
//go:linkname Fn15273 github.com/goccy/linuxwasm2go/p85.Fn15273
func Fn15273(*base.Module, int64, int64) int64
//go:linkname Fn15274 github.com/goccy/linuxwasm2go/p109.Fn15274
func Fn15274(*base.Module, int64)
//go:linkname Fn15276 github.com/goccy/linuxwasm2go/p92.Fn15276
func Fn15276(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn15277 github.com/goccy/linuxwasm2go/p97.Fn15277
func Fn15277(*base.Module, int64, int64) int32
//go:linkname Fn15278 github.com/goccy/linuxwasm2go/p45.Fn15278
func Fn15278(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15283 github.com/goccy/linuxwasm2go/p70.Fn15283
func Fn15283(*base.Module, int64, int64, int64) int32
//go:linkname Fn15335 github.com/goccy/linuxwasm2go/p66.Fn15335
func Fn15335(*base.Module, int64, int32) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15931 github.com/goccy/linuxwasm2go/p108.Fn15931
func Fn15931(*base.Module, int64, int64, int64) int64
//go:linkname Fn15932 github.com/goccy/linuxwasm2go/p106.Fn15932
func Fn15932(*base.Module, int64, int64, int64) int64
//go:linkname Fn17080 github.com/goccy/linuxwasm2go/p19.Fn17080
func Fn17080(*base.Module, int64, int32)
//go:linkname Fn17082 github.com/goccy/linuxwasm2go/p31.Fn17082
func Fn17082(*base.Module, int64, int64)
//go:linkname Fn17083 github.com/goccy/linuxwasm2go/p6.Fn17083
func Fn17083(*base.Module, int64, int32)
