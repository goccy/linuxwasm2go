//go:build !(linux || darwin) || !arm64 && !amd64

package p31

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn250 github.com/goccy/linuxwasm2go/p114.Fn250
func Fn250(*base.Module, int64) int64
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn439 github.com/goccy/linuxwasm2go/p92.Fn439
func Fn439(*base.Module, int64)
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p46.Fn567
func Fn567(*base.Module, int32, int64, int64)
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn594 github.com/goccy/linuxwasm2go/p110.Fn594
func Fn594(*base.Module, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn897 github.com/goccy/linuxwasm2go/p112.Fn897
func Fn897(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1006 github.com/goccy/linuxwasm2go/p80.Fn1006
func Fn1006(*base.Module, int64) int32
//go:linkname Fn1007 github.com/goccy/linuxwasm2go/p91.Fn1007
func Fn1007(*base.Module, int64, int64) int32
//go:linkname Fn1025 github.com/goccy/linuxwasm2go/p29.Fn1025
func Fn1025(*base.Module, int64, int64, int32)
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p48.Fn1044
func Fn1044(*base.Module, int64, int64)
//go:linkname Fn1078 github.com/goccy/linuxwasm2go/p60.Fn1078
func Fn1078(*base.Module, int64, int64, int64)
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p114.Fn1319
func Fn1319(*base.Module, int64)
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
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
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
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
//go:linkname Fn1705 github.com/goccy/linuxwasm2go/p115.Fn1705
func Fn1705(*base.Module, int64) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p115.Fn1721
func Fn1721(*base.Module, int64, int64) int32
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p83.Fn1739
func Fn1739(*base.Module, int64) int64
//go:linkname Fn1745 github.com/goccy/linuxwasm2go/p44.Fn1745
func Fn1745(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1746 github.com/goccy/linuxwasm2go/p99.Fn1746
func Fn1746(*base.Module, int64)
//go:linkname Fn1747 github.com/goccy/linuxwasm2go/p110.Fn1747
func Fn1747(*base.Module, int32) int64
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1776 github.com/goccy/linuxwasm2go/p106.Fn1776
func Fn1776(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p110.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2402 github.com/goccy/linuxwasm2go/p112.Fn2402
func Fn2402(*base.Module, int64)
//go:linkname Fn2480 github.com/goccy/linuxwasm2go/p108.Fn2480
func Fn2480(*base.Module, int64)
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p108.Fn2481
func Fn2481(*base.Module, int64, int32)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2781 github.com/goccy/linuxwasm2go/p103.Fn2781
func Fn2781(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2893 github.com/goccy/linuxwasm2go/p67.Fn2893
func Fn2893(*base.Module, int64, int64, int64, int64, int32, int32) int64
//go:linkname Fn2910 github.com/goccy/linuxwasm2go/p99.Fn2910
func Fn2910(*base.Module, int64, int64)
//go:linkname Fn2915 github.com/goccy/linuxwasm2go/p97.Fn2915
func Fn2915(*base.Module, int64, int64)
//go:linkname Fn2917 github.com/goccy/linuxwasm2go/p64.Fn2917
func Fn2917(*base.Module, int64, int64)
//go:linkname Fn3057 github.com/goccy/linuxwasm2go/p44.Fn3057
func Fn3057(*base.Module, int64) int64
//go:linkname Fn3079 github.com/goccy/linuxwasm2go/p109.Fn3079
func Fn3079(*base.Module, int64)
//go:linkname Fn3107 github.com/goccy/linuxwasm2go/p59.Fn3107
func Fn3107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3111 github.com/goccy/linuxwasm2go/p87.Fn3111
func Fn3111(*base.Module, int64) int32
//go:linkname Fn3112 github.com/goccy/linuxwasm2go/p84.Fn3112
func Fn3112(*base.Module, int64, int32) int32
//go:linkname Fn3113 github.com/goccy/linuxwasm2go/p80.Fn3113
func Fn3113(*base.Module, int64) int32
//go:linkname Fn3115 github.com/goccy/linuxwasm2go/p72.Fn3115
func Fn3115(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn3127 github.com/goccy/linuxwasm2go/p105.Fn3127
func Fn3127(*base.Module, int64, int64) int32
//go:linkname Fn3153 github.com/goccy/linuxwasm2go/p65.Fn3153
func Fn3153(*base.Module, int64, int32, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3169 github.com/goccy/linuxwasm2go/p69.Fn3169
func Fn3169(*base.Module, int64, int32) int32
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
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
//go:linkname Fn3522 github.com/goccy/linuxwasm2go/p89.Fn3522
func Fn3522(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4097 github.com/goccy/linuxwasm2go/p108.Fn4097
func Fn4097(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4187 github.com/goccy/linuxwasm2go/p108.Fn4187
func Fn4187(*base.Module, int32) int64
//go:linkname Fn4297 github.com/goccy/linuxwasm2go/p115.Fn4297
func Fn4297(*base.Module, int64) int64
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p66.Fn4873
func Fn4873(*base.Module, int64)
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p94.Fn4874
func Fn4874(*base.Module, int64, int64, int32) int32
//go:linkname Fn4875 github.com/goccy/linuxwasm2go/p83.Fn4875
func Fn4875(*base.Module, int64, int64, int32) int32
//go:linkname Fn5494 github.com/goccy/linuxwasm2go/p94.Fn5494
func Fn5494(*base.Module, int64, int64, int64) int32
//go:linkname Fn5495 github.com/goccy/linuxwasm2go/p114.Fn5495
func Fn5495(*base.Module, int64, int64)
//go:linkname Fn5584 github.com/goccy/linuxwasm2go/p98.Fn5584
func Fn5584(*base.Module, int64, int32) int32
//go:linkname Fn5607 github.com/goccy/linuxwasm2go/p102.Fn5607
func Fn5607(*base.Module, int64, int64, int32) int32
//go:linkname Fn5615 github.com/goccy/linuxwasm2go/p100.Fn5615
func Fn5615(*base.Module, int64) int32
//go:linkname Fn5616 github.com/goccy/linuxwasm2go/p96.Fn5616
func Fn5616(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5618 github.com/goccy/linuxwasm2go/p99.Fn5618
func Fn5618(*base.Module, int64, int32, int64) int32
//go:linkname Fn5640 github.com/goccy/linuxwasm2go/p111.Fn5640
func Fn5640(*base.Module, int64, int32) int32
//go:linkname Fn5641 github.com/goccy/linuxwasm2go/p28.Fn5641
func Fn5641(*base.Module, int64, int32, int32) int32
//go:linkname Fn5666 github.com/goccy/linuxwasm2go/p39.Fn5666
func Fn5666(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn5697 github.com/goccy/linuxwasm2go/p74.Fn5697
func Fn5697(*base.Module, int64, int64, int64) int32
//go:linkname Fn5709 github.com/goccy/linuxwasm2go/p88.Fn5709
func Fn5709(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn5710 github.com/goccy/linuxwasm2go/p114.Fn5710
func Fn5710(*base.Module, int64, int32) int32
//go:linkname Fn5713 github.com/goccy/linuxwasm2go/p66.Fn5713
func Fn5713(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn5714 github.com/goccy/linuxwasm2go/p84.Fn5714
func Fn5714(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5765 github.com/goccy/linuxwasm2go/p62.Fn5765
func Fn5765(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5773 github.com/goccy/linuxwasm2go/p111.Fn5773
func Fn5773(*base.Module, int64, int64) int32
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5825 github.com/goccy/linuxwasm2go/p61.Fn5825
func Fn5825(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn5838 github.com/goccy/linuxwasm2go/p48.Fn5838
func Fn5838(*base.Module, int64)
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p28.Fn5846
func Fn5846(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p89.Fn5958
func Fn5958(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p107.Fn5962
func Fn5962(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6027 github.com/goccy/linuxwasm2go/p3.Fn6027
func Fn6027(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6035 github.com/goccy/linuxwasm2go/p3.Fn6035
func Fn6035(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6062 github.com/goccy/linuxwasm2go/p92.Fn6062
func Fn6062(*base.Module, int64, int32, int64)
//go:linkname Fn6077 github.com/goccy/linuxwasm2go/p54.Fn6077
func Fn6077(*base.Module, int64, int64) int32
//go:linkname Fn6078 github.com/goccy/linuxwasm2go/p66.Fn6078
func Fn6078(*base.Module, int64, int64) int32
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6116 github.com/goccy/linuxwasm2go/p114.Fn6116
func Fn6116(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6172 github.com/goccy/linuxwasm2go/p54.Fn6172
func Fn6172(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn6178 github.com/goccy/linuxwasm2go/p81.Fn6178
func Fn6178(*base.Module, int64, int32, int32) int64
//go:linkname Fn6196 github.com/goccy/linuxwasm2go/p36.Fn6196
func Fn6196(*base.Module, int64, int64) int32
//go:linkname Fn6211 github.com/goccy/linuxwasm2go/p109.Fn6211
func Fn6211(*base.Module, int64, int32, int32) int64
//go:linkname Fn7278 github.com/goccy/linuxwasm2go/p113.Fn7278
func Fn7278(*base.Module, int64, int64)
//go:linkname Fn7279 github.com/goccy/linuxwasm2go/p101.Fn7279
func Fn7279(*base.Module, int64, int64, int32) int32
//go:linkname Fn7320 github.com/goccy/linuxwasm2go/p63.Fn7320
func Fn7320(*base.Module, int64, int64) int32
//go:linkname Fn7321 github.com/goccy/linuxwasm2go/p102.Fn7321
func Fn7321(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn7322 github.com/goccy/linuxwasm2go/p93.Fn7322
func Fn7322(*base.Module, int64, int32, int64) int32
//go:linkname Fn7524 github.com/goccy/linuxwasm2go/p87.Fn7524
func Fn7524(*base.Module, int64, int64) int32
//go:linkname Fn7755 github.com/goccy/linuxwasm2go/p97.Fn7755
func Fn7755(*base.Module, int64, int32) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p110.Fn8213
func Fn8213(*base.Module, int64)
//go:linkname Fn8240 github.com/goccy/linuxwasm2go/p74.Fn8240
func Fn8240(*base.Module, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8291 github.com/goccy/linuxwasm2go/p112.Fn8291
func Fn8291(*base.Module, int64, int32)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p60.Fn8299
func Fn8299(*base.Module, int64, int64) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8471 github.com/goccy/linuxwasm2go/p98.Fn8471
func Fn8471(*base.Module, int64, int32, int32) int32
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p82.Fn8919
func Fn8919(*base.Module) int32
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9615 github.com/goccy/linuxwasm2go/p114.Fn9615
func Fn9615(*base.Module, int64, int64) int32
//go:linkname Fn9787 github.com/goccy/linuxwasm2go/p113.Fn9787
func Fn9787(*base.Module, int64) int64
//go:linkname Fn9813 github.com/goccy/linuxwasm2go/p83.Fn9813
func Fn9813(*base.Module, int64, int64, int32) int64
//go:linkname Fn11207 github.com/goccy/linuxwasm2go/p68.Fn11207
func Fn11207(*base.Module, int64)
//go:linkname Fn11273 github.com/goccy/linuxwasm2go/p84.Fn11273
func Fn11273(*base.Module, int64, int64) int32
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11499 github.com/goccy/linuxwasm2go/p112.Fn11499
func Fn11499(*base.Module, int64, int64, int64)
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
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
//go:linkname Fn11555 github.com/goccy/linuxwasm2go/p88.Fn11555
func Fn11555(*base.Module, int64, int64) int64
//go:linkname Fn11559 github.com/goccy/linuxwasm2go/p54.Fn11559
func Fn11559(*base.Module, int64, int32) int32
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11569 github.com/goccy/linuxwasm2go/p107.Fn11569
func Fn11569(*base.Module, int64, int32) int64
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11645 github.com/goccy/linuxwasm2go/p52.Fn11645
func Fn11645(*base.Module, int64, int64, int64)
//go:linkname Fn11723 github.com/goccy/linuxwasm2go/p83.Fn11723
func Fn11723(*base.Module, int64, int64, int64)
//go:linkname Fn11764 github.com/goccy/linuxwasm2go/p113.Fn11764
func Fn11764(*base.Module, int64, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn12032 github.com/goccy/linuxwasm2go/p114.Fn12032
func Fn12032(*base.Module) int32
//go:linkname Fn12290 github.com/goccy/linuxwasm2go/p44.Fn12290
func Fn12290(*base.Module, int64, int64) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13462 github.com/goccy/linuxwasm2go/p54.Fn13462
func Fn13462(*base.Module, int64, int64) int64
//go:linkname Fn13487 github.com/goccy/linuxwasm2go/p60.Fn13487
func Fn13487(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13507 github.com/goccy/linuxwasm2go/p110.Fn13507
func Fn13507(*base.Module, int64, int64, int64, int64, int32, int32, int64, int64, int32) int32
//go:linkname Fn13511 github.com/goccy/linuxwasm2go/p103.Fn13511
func Fn13511(*base.Module, int64, int64) int32
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p104.Fn13512
func Fn13512(*base.Module, int64)
//go:linkname Fn13610 github.com/goccy/linuxwasm2go/p65.Fn13610
func Fn13610(*base.Module, int64)
//go:linkname Fn13621 github.com/goccy/linuxwasm2go/p97.Fn13621
func Fn13621(*base.Module, int64)
//go:linkname Fn13631 github.com/goccy/linuxwasm2go/p59.Fn13631
func Fn13631(*base.Module, int64)
//go:linkname Fn13640 github.com/goccy/linuxwasm2go/p113.Fn13640
func Fn13640(*base.Module, int64, int32)
//go:linkname Fn13646 github.com/goccy/linuxwasm2go/p87.Fn13646
func Fn13646(*base.Module, int64, int64, int64) int32
//go:linkname Fn13650 github.com/goccy/linuxwasm2go/p100.Fn13650
func Fn13650(*base.Module, int64)
//go:linkname Fn13651 github.com/goccy/linuxwasm2go/p93.Fn13651
func Fn13651(*base.Module, int64)
//go:linkname Fn13653 github.com/goccy/linuxwasm2go/p16.Fn13653
func Fn13653(*base.Module, int64, int64, int32) int32
//go:linkname Fn13655 github.com/goccy/linuxwasm2go/p81.Fn13655
func Fn13655(*base.Module, int64, int64)
//go:linkname Fn13657 github.com/goccy/linuxwasm2go/p64.Fn13657
func Fn13657(*base.Module, int64, int32)
//go:linkname Fn13658 github.com/goccy/linuxwasm2go/p36.Fn13658
func Fn13658(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13659 github.com/goccy/linuxwasm2go/p76.Fn13659
func Fn13659(*base.Module, int64, int64, int64)
//go:linkname Fn13660 github.com/goccy/linuxwasm2go/p21.Fn13660
func Fn13660(*base.Module, int64, int64)
//go:linkname Fn13677 github.com/goccy/linuxwasm2go/p15.Fn13677
func Fn13677(*base.Module, int64, int64) int32
//go:linkname Fn13696 github.com/goccy/linuxwasm2go/p88.Fn13696
func Fn13696(*base.Module, int64) int32
//go:linkname Fn13697 github.com/goccy/linuxwasm2go/p18.Fn13697
func Fn13697(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn13713 github.com/goccy/linuxwasm2go/p32.Fn13713
func Fn13713(*base.Module, int64, int64, int32) int32
//go:linkname Fn13718 github.com/goccy/linuxwasm2go/p105.Fn13718
func Fn13718(*base.Module, int64, int32, int32)
//go:linkname Fn13722 github.com/goccy/linuxwasm2go/p82.Fn13722
func Fn13722(*base.Module, int64)
//go:linkname Fn13727 github.com/goccy/linuxwasm2go/p92.Fn13727
func Fn13727(*base.Module, int64, int64) int32
//go:linkname Fn13749 github.com/goccy/linuxwasm2go/p57.Fn13749
func Fn13749(*base.Module, int64, int64, int32)
//go:linkname Fn13848 github.com/goccy/linuxwasm2go/p64.Fn13848
func Fn13848(*base.Module, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14068 github.com/goccy/linuxwasm2go/p86.Fn14068
func Fn14068(*base.Module, int64, int32) int64
//go:linkname Fn14107 github.com/goccy/linuxwasm2go/p60.Fn14107
func Fn14107(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn14110 github.com/goccy/linuxwasm2go/p34.Fn14110
func Fn14110(*base.Module, int64) int64
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p114.Fn14119
func Fn14119(*base.Module, int64)
//go:linkname Fn14333 github.com/goccy/linuxwasm2go/p84.Fn14333
func Fn14333(*base.Module, int64)
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15750 github.com/goccy/linuxwasm2go/p101.Fn15750
func Fn15750(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15769 github.com/goccy/linuxwasm2go/p114.Fn15769
func Fn15769(*base.Module, int64, int32)
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p86.Fn15782
func Fn15782(*base.Module, int64) int64
//go:linkname Fn15799 github.com/goccy/linuxwasm2go/p70.Fn15799
func Fn15799(*base.Module, int64, int64)
//go:linkname Fn15800 github.com/goccy/linuxwasm2go/p29.Fn15800
func Fn15800(*base.Module, int64, int64) int32
//go:linkname Fn15801 github.com/goccy/linuxwasm2go/p44.Fn15801
func Fn15801(*base.Module, int64, int64, int32) int64
//go:linkname Fn15802 github.com/goccy/linuxwasm2go/p89.Fn15802
func Fn15802(*base.Module, int64, int64) int64
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p112.Fn15803
func Fn15803(*base.Module, int64, int64) int64
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p89.Fn15804
func Fn15804(*base.Module, int64, int64, int64) int32
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15807 github.com/goccy/linuxwasm2go/p24.Fn15807
func Fn15807(*base.Module, int64)
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15922 github.com/goccy/linuxwasm2go/p108.Fn15922
func Fn15922(*base.Module, int64, int64) int64
//go:linkname Fn15935 github.com/goccy/linuxwasm2go/p109.Fn15935
func Fn15935(*base.Module, int64, int64, int64, int64, int64)
