//go:build !(linux || darwin) || !arm64 && !amd64

package p4

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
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
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p114.Fn1319
func Fn1319(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1564 github.com/goccy/linuxwasm2go/p66.Fn1564
func Fn1564(*base.Module, int64, int32) int32
//go:linkname Fn1569 github.com/goccy/linuxwasm2go/p56.Fn1569
func Fn1569(*base.Module, int64)
//go:linkname Fn1574 github.com/goccy/linuxwasm2go/p81.Fn1574
func Fn1574(*base.Module, int64)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn11088 github.com/goccy/linuxwasm2go/p87.Fn11088
func Fn11088(*base.Module, int32)
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn14987 github.com/goccy/linuxwasm2go/p108.Fn14987
func Fn14987(*base.Module, int64, int32)
//go:linkname Fn15207 github.com/goccy/linuxwasm2go/p90.Fn15207
func Fn15207(*base.Module, int64, int32)
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15373 github.com/goccy/linuxwasm2go/p103.Fn15373
func Fn15373(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15469 github.com/goccy/linuxwasm2go/p40.Fn15469
func Fn15469(*base.Module, int64) int32
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn17080 github.com/goccy/linuxwasm2go/p19.Fn17080
func Fn17080(*base.Module, int64, int32)
//go:linkname Fn17081 github.com/goccy/linuxwasm2go/p69.Fn17081
func Fn17081(*base.Module, int64, int32)
//go:linkname Fn17082 github.com/goccy/linuxwasm2go/p31.Fn17082
func Fn17082(*base.Module, int64, int64)
//go:linkname Fn17083 github.com/goccy/linuxwasm2go/p6.Fn17083
func Fn17083(*base.Module, int64, int32)
//go:linkname Fn17084 github.com/goccy/linuxwasm2go/p8.Fn17084
func Fn17084(*base.Module, int64, int64, int64)
//go:linkname Fn17087 github.com/goccy/linuxwasm2go/p14.Fn17087
func Fn17087(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn17090 github.com/goccy/linuxwasm2go/p2.Fn17090
func Fn17090(*base.Module, int64, int64)
//go:linkname Fn17092 github.com/goccy/linuxwasm2go/p0.Fn17092
func Fn17092(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn17093 github.com/goccy/linuxwasm2go/p65.Fn17093
func Fn17093(*base.Module, int64, int64, int64)
//go:linkname Fn17095 github.com/goccy/linuxwasm2go/p102.Fn17095
func Fn17095(*base.Module, int64, int32)
//go:linkname Fn17096 github.com/goccy/linuxwasm2go/p80.Fn17096
func Fn17096(*base.Module, int64, int32, int32, int32, int32)
//go:linkname Fn17097 github.com/goccy/linuxwasm2go/p45.Fn17097
func Fn17097(*base.Module, int64, int32)
//go:linkname Fn17108 github.com/goccy/linuxwasm2go/p106.Fn17108
func Fn17108(*base.Module, int64, int32)
//go:linkname Fn17110 github.com/goccy/linuxwasm2go/p102.Fn17110
func Fn17110(*base.Module, int64, int64)
//go:linkname Fn17113 github.com/goccy/linuxwasm2go/p61.Fn17113
func Fn17113(*base.Module, int64, int32)
//go:linkname Fn17122 github.com/goccy/linuxwasm2go/p110.Fn17122
func Fn17122(*base.Module, int64, int32)
//go:linkname Fn17123 github.com/goccy/linuxwasm2go/p102.Fn17123
func Fn17123(*base.Module, int64, int32)
//go:linkname Fn17150 github.com/goccy/linuxwasm2go/p55.Fn17150
func Fn17150(*base.Module, int64, int32)
//go:linkname Fn17164 github.com/goccy/linuxwasm2go/p45.Fn17164
func Fn17164(*base.Module, int64, int32)
//go:linkname Fn17172 github.com/goccy/linuxwasm2go/p60.Fn17172
func Fn17172(*base.Module, int64)
//go:linkname Fn17178 github.com/goccy/linuxwasm2go/p63.Fn17178
func Fn17178(*base.Module, int64, int32, int32)
//go:linkname Fn17179 github.com/goccy/linuxwasm2go/p75.Fn17179
func Fn17179(*base.Module, int64, int32, int32)
//go:linkname Fn17181 github.com/goccy/linuxwasm2go/p90.Fn17181
func Fn17181(*base.Module, int64, int32, int32)
//go:linkname Fn17184 github.com/goccy/linuxwasm2go/p45.Fn17184
func Fn17184(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn17185 github.com/goccy/linuxwasm2go/p86.Fn17185
func Fn17185(*base.Module, int64, float64)
//go:linkname Fn17186 github.com/goccy/linuxwasm2go/p91.Fn17186
func Fn17186(*base.Module, int64, int32, int32)
//go:linkname Fn17187 github.com/goccy/linuxwasm2go/p46.Fn17187
func Fn17187(*base.Module, int64, int32)
//go:linkname Fn17189 github.com/goccy/linuxwasm2go/p42.Fn17189
func Fn17189(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn17190 github.com/goccy/linuxwasm2go/p34.Fn17190
func Fn17190(*base.Module, int64, int64, int64)
//go:linkname Fn17191 github.com/goccy/linuxwasm2go/p65.Fn17191
func Fn17191(*base.Module, int64)
//go:linkname Fn17194 github.com/goccy/linuxwasm2go/p90.Fn17194
func Fn17194(*base.Module, int64)
//go:linkname Fn17197 github.com/goccy/linuxwasm2go/p41.Fn17197
func Fn17197(*base.Module, int64, int32, int32, int32)
//go:linkname Fn17200 github.com/goccy/linuxwasm2go/p104.Fn17200
func Fn17200(*base.Module, int64, int32, int32, int32, int32)
//go:linkname Fn17202 github.com/goccy/linuxwasm2go/p101.Fn17202
func Fn17202(*base.Module, int64)
//go:linkname Fn17217 github.com/goccy/linuxwasm2go/p80.Fn17217
func Fn17217(*base.Module, int64, int32, int32, int32, int32)
