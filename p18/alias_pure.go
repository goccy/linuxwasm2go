//go:build !(linux || darwin) || !arm64 && !amd64

package p18

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn156 github.com/goccy/linuxwasm2go/p114.Fn156
func Fn156(*base.Module, int32) int64
//go:linkname Fn157 github.com/goccy/linuxwasm2go/p113.Fn157
func Fn157(*base.Module, int32, int32)
//go:linkname Fn159 github.com/goccy/linuxwasm2go/p52.Fn159
func Fn159(*base.Module, int64)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn168 github.com/goccy/linuxwasm2go/p114.Fn168
func Fn168(*base.Module)
//go:linkname Fn183 github.com/goccy/linuxwasm2go/p104.Fn183
func Fn183(*base.Module)
//go:linkname Fn189 github.com/goccy/linuxwasm2go/p109.Fn189
func Fn189(*base.Module)
//go:linkname Fn190 github.com/goccy/linuxwasm2go/p75.Fn190
func Fn190(*base.Module)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn225 github.com/goccy/linuxwasm2go/p41.Fn225
func Fn225(*base.Module, int64)
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn247 github.com/goccy/linuxwasm2go/p101.Fn247
func Fn247(*base.Module, int32) int32
//go:linkname Fn248 github.com/goccy/linuxwasm2go/p91.Fn248
func Fn248(*base.Module, int64)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn256 github.com/goccy/linuxwasm2go/p111.Fn256
func Fn256(*base.Module, int64, int64) int64
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p114.Fn278
func Fn278(*base.Module, int64)
//go:linkname Fn283 github.com/goccy/linuxwasm2go/p111.Fn283
func Fn283(*base.Module, int64) int64
//go:linkname Fn310 github.com/goccy/linuxwasm2go/p113.Fn310
func Fn310(*base.Module, int64) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn340 github.com/goccy/linuxwasm2go/p111.Fn340
func Fn340(*base.Module, int32, int32)
//go:linkname Fn358 github.com/goccy/linuxwasm2go/p114.Fn358
func Fn358(*base.Module, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn371 github.com/goccy/linuxwasm2go/p110.Fn371
func Fn371(*base.Module, int32)
//go:linkname Fn430 github.com/goccy/linuxwasm2go/p114.Fn430
func Fn430(*base.Module, int64, int64) int32
//go:linkname Fn432 github.com/goccy/linuxwasm2go/p85.Fn432
func Fn432(*base.Module, int64)
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p70.Fn477
func Fn477(*base.Module, int64, int32) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p46.Fn567
func Fn567(*base.Module, int32, int64, int64)
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn650 github.com/goccy/linuxwasm2go/p83.Fn650
func Fn650(*base.Module, int64, int32, int32) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p104.Fn709
func Fn709(*base.Module)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn906 github.com/goccy/linuxwasm2go/p82.Fn906
func Fn906(*base.Module, int64, int32) int64
//go:linkname Fn920 github.com/goccy/linuxwasm2go/p97.Fn920
func Fn920(*base.Module, int64, int64)
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn929 github.com/goccy/linuxwasm2go/p94.Fn929
func Fn929(*base.Module, int64) int32
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn939 github.com/goccy/linuxwasm2go/p114.Fn939
func Fn939(*base.Module, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1019 github.com/goccy/linuxwasm2go/p62.Fn1019
func Fn1019(*base.Module, int64, int32)
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p95.Fn1123
func Fn1123(*base.Module, int64, int64)
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p114.Fn1319
func Fn1319(*base.Module, int64)
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p45.Fn1322
func Fn1322(*base.Module, int64, int32) int32
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p110.Fn1366
func Fn1366(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1586 github.com/goccy/linuxwasm2go/p96.Fn1586
func Fn1586(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p78.Fn1596
func Fn1596(*base.Module)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p105.Fn1597
func Fn1597(*base.Module, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1702 github.com/goccy/linuxwasm2go/p113.Fn1702
func Fn1702(*base.Module, int32) int64
//go:linkname Fn1705 github.com/goccy/linuxwasm2go/p115.Fn1705
func Fn1705(*base.Module, int64) int64
//go:linkname Fn1717 github.com/goccy/linuxwasm2go/p115.Fn1717
func Fn1717(*base.Module, int64, int64) int32
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p111.Fn1728
func Fn1728(*base.Module, int64) int32
//go:linkname Fn1732 github.com/goccy/linuxwasm2go/p39.Fn1732
func Fn1732(*base.Module, int64, int64, int64) int64
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1744 github.com/goccy/linuxwasm2go/p105.Fn1744
func Fn1744(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1750 github.com/goccy/linuxwasm2go/p87.Fn1750
func Fn1750(*base.Module, int64) int32
//go:linkname Fn1782 github.com/goccy/linuxwasm2go/p104.Fn1782
func Fn1782(*base.Module) int64
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p94.Fn1964
func Fn1964(*base.Module, int64, int32)
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p83.Fn1965
func Fn1965(*base.Module, int64, int64, int32) int32
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn1993 github.com/goccy/linuxwasm2go/p97.Fn1993
func Fn1993(*base.Module, int64, int64)
//go:linkname Fn1994 github.com/goccy/linuxwasm2go/p99.Fn1994
func Fn1994(*base.Module, int64)
//go:linkname Fn2001 github.com/goccy/linuxwasm2go/p107.Fn2001
func Fn2001(*base.Module)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p57.Fn2073
func Fn2073(*base.Module, int32)
//go:linkname Fn2089 github.com/goccy/linuxwasm2go/p107.Fn2089
func Fn2089(*base.Module, int64)
//go:linkname Fn2157 github.com/goccy/linuxwasm2go/p101.Fn2157
func Fn2157(*base.Module, int32) int64
//go:linkname Fn2406 github.com/goccy/linuxwasm2go/p59.Fn2406
func Fn2406(*base.Module, int64, int64) int64
//go:linkname Fn2408 github.com/goccy/linuxwasm2go/p111.Fn2408
func Fn2408(*base.Module, int64)
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p114.Fn2456
func Fn2456(*base.Module, int32)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2769 github.com/goccy/linuxwasm2go/p114.Fn2769
func Fn2769(*base.Module, int64) int64
//go:linkname Fn2786 github.com/goccy/linuxwasm2go/p59.Fn2786
func Fn2786(*base.Module, int32) int32
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2991 github.com/goccy/linuxwasm2go/p111.Fn2991
func Fn2991(*base.Module, int64)
//go:linkname Fn2999 github.com/goccy/linuxwasm2go/p75.Fn2999
func Fn2999(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn3133 github.com/goccy/linuxwasm2go/p114.Fn3133
func Fn3133(*base.Module, int64, int32) int64
//go:linkname Fn3163 github.com/goccy/linuxwasm2go/p107.Fn3163
func Fn3163(*base.Module, int32, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p114.Fn3179
func Fn3179(*base.Module, int32, int32) int64
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p69.Fn3506
func Fn3506(*base.Module, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3710 github.com/goccy/linuxwasm2go/p89.Fn3710
func Fn3710(*base.Module, int64, int64, int64) int64
//go:linkname Fn3711 github.com/goccy/linuxwasm2go/p79.Fn3711
func Fn3711(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p102.Fn4700
func Fn4700(*base.Module, int64, int32) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4833 github.com/goccy/linuxwasm2go/p107.Fn4833
func Fn4833(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5582 github.com/goccy/linuxwasm2go/p111.Fn5582
func Fn5582(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5606 github.com/goccy/linuxwasm2go/p104.Fn5606
func Fn5606(*base.Module, int64, int64, int32) int32
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p70.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5627 github.com/goccy/linuxwasm2go/p3.Fn5627
func Fn5627(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5633 github.com/goccy/linuxwasm2go/p61.Fn5633
func Fn5633(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn5634 github.com/goccy/linuxwasm2go/p3.Fn5634
func Fn5634(*base.Module, int64, int64, int64, int64, int32) int64
//go:linkname Fn5635 github.com/goccy/linuxwasm2go/p85.Fn5635
func Fn5635(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5641 github.com/goccy/linuxwasm2go/p28.Fn5641
func Fn5641(*base.Module, int64, int32, int32) int32
//go:linkname Fn5642 github.com/goccy/linuxwasm2go/p3.Fn5642
func Fn5642(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn5703 github.com/goccy/linuxwasm2go/p68.Fn5703
func Fn5703(*base.Module, int64, int32) int32
//go:linkname Fn5720 github.com/goccy/linuxwasm2go/p107.Fn5720
func Fn5720(*base.Module, int64, int64, int64) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5773 github.com/goccy/linuxwasm2go/p111.Fn5773
func Fn5773(*base.Module, int64, int64) int32
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5779 github.com/goccy/linuxwasm2go/p14.Fn5779
func Fn5779(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn5836 github.com/goccy/linuxwasm2go/p55.Fn5836
func Fn5836(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn5882 github.com/goccy/linuxwasm2go/p75.Fn5882
func Fn5882(*base.Module, int64, int64, int64, int32, int64, int32) int32
//go:linkname Fn5884 github.com/goccy/linuxwasm2go/p93.Fn5884
func Fn5884(*base.Module, int64, int64, int64) int64
//go:linkname Fn5886 github.com/goccy/linuxwasm2go/p71.Fn5886
func Fn5886(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5889 github.com/goccy/linuxwasm2go/p75.Fn5889
func Fn5889(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7802 github.com/goccy/linuxwasm2go/p107.Fn7802
func Fn7802(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p109.Fn7821
func Fn7821(*base.Module, int64) int32
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8249 github.com/goccy/linuxwasm2go/p100.Fn8249
func Fn8249(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8253 github.com/goccy/linuxwasm2go/p105.Fn8253
func Fn8253(*base.Module, int64, int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p107.Fn8254
func Fn8254(*base.Module, int64, int64)
//go:linkname Fn8255 github.com/goccy/linuxwasm2go/p103.Fn8255
func Fn8255(*base.Module, int64, int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8460 github.com/goccy/linuxwasm2go/p114.Fn8460
func Fn8460(*base.Module, int64, int32, int64, int32, int64, int32, int64) int32
//go:linkname Fn8462 github.com/goccy/linuxwasm2go/p105.Fn8462
func Fn8462(*base.Module, int64, int64, int64) int64
//go:linkname Fn8464 github.com/goccy/linuxwasm2go/p111.Fn8464
func Fn8464(*base.Module, int64, int64, int32)
//go:linkname Fn8465 github.com/goccy/linuxwasm2go/p110.Fn8465
func Fn8465(*base.Module, int64, int64) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn10096 github.com/goccy/linuxwasm2go/p70.Fn10096
func Fn10096(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10097 github.com/goccy/linuxwasm2go/p55.Fn10097
func Fn10097(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10098 github.com/goccy/linuxwasm2go/p79.Fn10098
func Fn10098(*base.Module, int64, int32, int64)
//go:linkname Fn11450 github.com/goccy/linuxwasm2go/p59.Fn11450
func Fn11450(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11475 github.com/goccy/linuxwasm2go/p81.Fn11475
func Fn11475(*base.Module, int64, int64)
//go:linkname Fn11482 github.com/goccy/linuxwasm2go/p78.Fn11482
func Fn11482(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn11487 github.com/goccy/linuxwasm2go/p109.Fn11487
func Fn11487(*base.Module, int64)
//go:linkname Fn11490 github.com/goccy/linuxwasm2go/p112.Fn11490
func Fn11490(*base.Module, int64, int32, int32) int32
//go:linkname Fn11499 github.com/goccy/linuxwasm2go/p112.Fn11499
func Fn11499(*base.Module, int64, int64, int64)
//go:linkname Fn11530 github.com/goccy/linuxwasm2go/p109.Fn11530
func Fn11530(*base.Module, int64, int32) int64
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11534 github.com/goccy/linuxwasm2go/p102.Fn11534
func Fn11534(*base.Module, int64, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11541 github.com/goccy/linuxwasm2go/p107.Fn11541
func Fn11541(*base.Module, int64) int32
//go:linkname Fn11542 github.com/goccy/linuxwasm2go/p102.Fn11542
func Fn11542(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11552 github.com/goccy/linuxwasm2go/p81.Fn11552
func Fn11552(*base.Module, int64)
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11584 github.com/goccy/linuxwasm2go/p105.Fn11584
func Fn11584(*base.Module, int64) int32
//go:linkname Fn11592 github.com/goccy/linuxwasm2go/p54.Fn11592
func Fn11592(*base.Module, int64, int64, int32)
//go:linkname Fn11593 github.com/goccy/linuxwasm2go/p45.Fn11593
func Fn11593(*base.Module, int64, int64, int32) int32
//go:linkname Fn11610 github.com/goccy/linuxwasm2go/p52.Fn11610
func Fn11610(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11630 github.com/goccy/linuxwasm2go/p83.Fn11630
func Fn11630(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11631 github.com/goccy/linuxwasm2go/p61.Fn11631
func Fn11631(*base.Module, int64, int64, int64) int32
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p11.Fn11681
func Fn11681(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11682 github.com/goccy/linuxwasm2go/p93.Fn11682
func Fn11682(*base.Module, int64) int32
//go:linkname Fn11744 github.com/goccy/linuxwasm2go/p60.Fn11744
func Fn11744(*base.Module, int64, int64, int64) int32
//go:linkname Fn11745 github.com/goccy/linuxwasm2go/p60.Fn11745
func Fn11745(*base.Module, int64, int32, int64) int32
//go:linkname Fn11764 github.com/goccy/linuxwasm2go/p113.Fn11764
func Fn11764(*base.Module, int64, int64)
//go:linkname Fn11777 github.com/goccy/linuxwasm2go/p35.Fn11777
func Fn11777(*base.Module, int64, int64) int32
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p68.Fn11780
func Fn11780(*base.Module, int64)
//go:linkname Fn11783 github.com/goccy/linuxwasm2go/p99.Fn11783
func Fn11783(*base.Module, int64) int32
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p102.Fn11784
func Fn11784(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn12042 github.com/goccy/linuxwasm2go/p66.Fn12042
func Fn12042(*base.Module, int64, int64, int32) int32
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p113.Fn12056
func Fn12056(*base.Module, int64)
//go:linkname Fn12107 github.com/goccy/linuxwasm2go/p104.Fn12107
func Fn12107(*base.Module, int64) int32
//go:linkname Fn12223 github.com/goccy/linuxwasm2go/p98.Fn12223
func Fn12223(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p94.Fn12292
func Fn12292(*base.Module, int64, int32)
//go:linkname Fn12297 github.com/goccy/linuxwasm2go/p43.Fn12297
func Fn12297(*base.Module, int64, int64) int32
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p86.Fn12300
func Fn12300(*base.Module, int64, int64)
//go:linkname Fn12511 github.com/goccy/linuxwasm2go/p82.Fn12511
func Fn12511(*base.Module, int64, int64) int32
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12676 github.com/goccy/linuxwasm2go/p96.Fn12676
func Fn12676(*base.Module, int64, int32, int64) int32
//go:linkname Fn12681 github.com/goccy/linuxwasm2go/p113.Fn12681
func Fn12681(*base.Module, int64)
//go:linkname Fn12896 github.com/goccy/linuxwasm2go/p81.Fn12896
func Fn12896(*base.Module, int64, int64) int32
//go:linkname Fn12914 github.com/goccy/linuxwasm2go/p93.Fn12914
func Fn12914(*base.Module, int64, int64, int64) int64
//go:linkname Fn12919 github.com/goccy/linuxwasm2go/p107.Fn12919
func Fn12919(*base.Module, int64, int64, int64)
//go:linkname Fn12928 github.com/goccy/linuxwasm2go/p73.Fn12928
func Fn12928(*base.Module, int64)
//go:linkname Fn12942 github.com/goccy/linuxwasm2go/p67.Fn12942
func Fn12942(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12977 github.com/goccy/linuxwasm2go/p58.Fn12977
func Fn12977(*base.Module, int64, int64, int64, int64, int32, int32, int64) int32
//go:linkname Fn12980 github.com/goccy/linuxwasm2go/p77.Fn12980
func Fn12980(*base.Module, int64, int32) int64
//go:linkname Fn12981 github.com/goccy/linuxwasm2go/p94.Fn12981
func Fn12981(*base.Module, int64, int64, int64) int32
//go:linkname Fn13003 github.com/goccy/linuxwasm2go/p66.Fn13003
func Fn13003(*base.Module, int64, int64)
//go:linkname Fn13535 github.com/goccy/linuxwasm2go/p113.Fn13535
func Fn13535(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn13536 github.com/goccy/linuxwasm2go/p72.Fn13536
func Fn13536(*base.Module, int64, int32, int64, int32, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn13538 github.com/goccy/linuxwasm2go/p94.Fn13538
func Fn13538(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn13539 github.com/goccy/linuxwasm2go/p111.Fn13539
func Fn13539(*base.Module, int64)
//go:linkname Fn13556 github.com/goccy/linuxwasm2go/p76.Fn13556
func Fn13556(*base.Module, int64)
//go:linkname Fn13569 github.com/goccy/linuxwasm2go/p109.Fn13569
func Fn13569(*base.Module, int64)
//go:linkname Fn13572 github.com/goccy/linuxwasm2go/p106.Fn13572
func Fn13572(*base.Module, int64, int64)
//go:linkname Fn13579 github.com/goccy/linuxwasm2go/p108.Fn13579
func Fn13579(*base.Module, int64)
//go:linkname Fn13588 github.com/goccy/linuxwasm2go/p101.Fn13588
func Fn13588(*base.Module, int64, int32)
//go:linkname Fn13637 github.com/goccy/linuxwasm2go/p78.Fn13637
func Fn13637(*base.Module, int64)
//go:linkname Fn13639 github.com/goccy/linuxwasm2go/p58.Fn13639
func Fn13639(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn13651 github.com/goccy/linuxwasm2go/p93.Fn13651
func Fn13651(*base.Module, int64)
//go:linkname Fn13677 github.com/goccy/linuxwasm2go/p15.Fn13677
func Fn13677(*base.Module, int64, int64) int32
//go:linkname Fn13696 github.com/goccy/linuxwasm2go/p88.Fn13696
func Fn13696(*base.Module, int64) int32
//go:linkname Fn13712 github.com/goccy/linuxwasm2go/p97.Fn13712
func Fn13712(*base.Module, int64, int32, int64)
//go:linkname Fn13714 github.com/goccy/linuxwasm2go/p79.Fn13714
func Fn13714(*base.Module, int64, int64, int64)
//go:linkname Fn13716 github.com/goccy/linuxwasm2go/p25.Fn13716
func Fn13716(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13748 github.com/goccy/linuxwasm2go/p67.Fn13748
func Fn13748(*base.Module, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn13749 github.com/goccy/linuxwasm2go/p57.Fn13749
func Fn13749(*base.Module, int64, int64, int32)
//go:linkname Fn13757 github.com/goccy/linuxwasm2go/p31.Fn13757
func Fn13757(*base.Module, int64, int64) int32
//go:linkname Fn13778 github.com/goccy/linuxwasm2go/p28.Fn13778
func Fn13778(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p68.Fn15871
func Fn15871(*base.Module, int64, int32, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17093 github.com/goccy/linuxwasm2go/p65.Fn17093
func Fn17093(*base.Module, int64, int64, int64)
//go:linkname Fn17096 github.com/goccy/linuxwasm2go/p80.Fn17096
func Fn17096(*base.Module, int64, int32, int32, int32, int32)
//go:linkname Fn17097 github.com/goccy/linuxwasm2go/p45.Fn17097
func Fn17097(*base.Module, int64, int32)
//go:linkname Fn17099 github.com/goccy/linuxwasm2go/p73.Fn17099
func Fn17099(*base.Module, int64)
//go:linkname Fn17100 github.com/goccy/linuxwasm2go/p36.Fn17100
func Fn17100(*base.Module, int64)
//go:linkname Fn17164 github.com/goccy/linuxwasm2go/p45.Fn17164
func Fn17164(*base.Module, int64, int32)
//go:linkname Fn17217 github.com/goccy/linuxwasm2go/p80.Fn17217
func Fn17217(*base.Module, int64, int32, int32, int32, int32)
