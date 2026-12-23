//go:build !(linux || darwin) || !arm64 && !amd64

package p5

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
//go:linkname Fn250 github.com/goccy/linuxwasm2go/p114.Fn250
func Fn250(*base.Module, int64) int64
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p87.Fn261
func Fn261(*base.Module, int64, int64)
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p76.Fn272
func Fn272(*base.Module, int64)
//go:linkname Fn277 github.com/goccy/linuxwasm2go/p62.Fn277
func Fn277(*base.Module, int64, int64) int64
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p100.Fn286
func Fn286(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p114.Fn422
func Fn422(*base.Module, int64, int32) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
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
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn591 github.com/goccy/linuxwasm2go/p112.Fn591
func Fn591(*base.Module, int64)
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn678 github.com/goccy/linuxwasm2go/p72.Fn678
func Fn678(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p89.Fn781
func Fn781(*base.Module, int64)
//go:linkname Fn784 github.com/goccy/linuxwasm2go/p21.Fn784
func Fn784(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn798 github.com/goccy/linuxwasm2go/p110.Fn798
func Fn798(*base.Module, int64)
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p110.Fn799
func Fn799(*base.Module, int64)
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p80.Fn867
func Fn867(*base.Module, int64, int32) int64
//go:linkname Fn900 github.com/goccy/linuxwasm2go/p103.Fn900
func Fn900(*base.Module, int64, int32)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p84.Fn1120
func Fn1120(*base.Module, int64, int64)
//go:linkname Fn1166 github.com/goccy/linuxwasm2go/p108.Fn1166
func Fn1166(*base.Module, int64)
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p115.Fn1206
func Fn1206(*base.Module, int64, int64) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p105.Fn1357
func Fn1357(*base.Module, int64) int32
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p96.Fn1358
func Fn1358(*base.Module, int64, int32, int32)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p110.Fn1366
func Fn1366(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p115.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1779 github.com/goccy/linuxwasm2go/p113.Fn1779
func Fn1779(*base.Module, int32)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2018 github.com/goccy/linuxwasm2go/p109.Fn2018
func Fn2018(*base.Module, int64)
//go:linkname Fn2044 github.com/goccy/linuxwasm2go/p51.Fn2044
func Fn2044(*base.Module, int32, int32) int32
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p67.Fn2088
func Fn2088(*base.Module, int64)
//go:linkname Fn2124 github.com/goccy/linuxwasm2go/p34.Fn2124
func Fn2124(*base.Module, int64, int64) int64
//go:linkname Fn2126 github.com/goccy/linuxwasm2go/p75.Fn2126
func Fn2126(*base.Module, int64, int64, int64, int32)
//go:linkname Fn2151 github.com/goccy/linuxwasm2go/p77.Fn2151
func Fn2151(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2152 github.com/goccy/linuxwasm2go/p89.Fn2152
func Fn2152(*base.Module, int64)
//go:linkname Fn2323 github.com/goccy/linuxwasm2go/p45.Fn2323
func Fn2323(*base.Module, int64) int32
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p88.Fn2599
func Fn2599(*base.Module, int64, int64)
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2779 github.com/goccy/linuxwasm2go/p105.Fn2779
func Fn2779(*base.Module, int64, int32, int64)
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2915 github.com/goccy/linuxwasm2go/p97.Fn2915
func Fn2915(*base.Module, int64, int64)
//go:linkname Fn2966 github.com/goccy/linuxwasm2go/p78.Fn2966
func Fn2966(*base.Module, int64, int64)
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p52.Fn2969
func Fn2969(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p79.Fn2971
func Fn2971(*base.Module, int64, int64) int32
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p79.Fn2972
func Fn2972(*base.Module, int64, int64) int32
//go:linkname Fn2975 github.com/goccy/linuxwasm2go/p107.Fn2975
func Fn2975(*base.Module, int64, int64)
//go:linkname Fn3008 github.com/goccy/linuxwasm2go/p30.Fn3008
func Fn3008(*base.Module, int64)
//go:linkname Fn3039 github.com/goccy/linuxwasm2go/p101.Fn3039
func Fn3039(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p43.Fn3052
func Fn3052(*base.Module, int64, int64)
//go:linkname Fn3053 github.com/goccy/linuxwasm2go/p108.Fn3053
func Fn3053(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3127 github.com/goccy/linuxwasm2go/p105.Fn3127
func Fn3127(*base.Module, int64, int64) int32
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p111.Fn3188
func Fn3188(*base.Module, int64, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3254 github.com/goccy/linuxwasm2go/p92.Fn3254
func Fn3254(*base.Module, int64, int64)
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p71.Fn3256
func Fn3256(*base.Module, int64, int32, int32) int64
//go:linkname Fn3257 github.com/goccy/linuxwasm2go/p77.Fn3257
func Fn3257(*base.Module, int64, int32, int32) int64
//go:linkname Fn3259 github.com/goccy/linuxwasm2go/p97.Fn3259
func Fn3259(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3260 github.com/goccy/linuxwasm2go/p76.Fn3260
func Fn3260(*base.Module, int64, int64, int32) int32
//go:linkname Fn3261 github.com/goccy/linuxwasm2go/p84.Fn3261
func Fn3261(*base.Module, int64, int64, int64)
//go:linkname Fn3262 github.com/goccy/linuxwasm2go/p45.Fn3262
func Fn3262(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn3263 github.com/goccy/linuxwasm2go/p88.Fn3263
func Fn3263(*base.Module, int64, int32, int64)
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3279 github.com/goccy/linuxwasm2go/p42.Fn3279
func Fn3279(*base.Module, int64, int64, int64)
//go:linkname Fn3396 github.com/goccy/linuxwasm2go/p83.Fn3396
func Fn3396(*base.Module, int64) int64
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p67.Fn3404
func Fn3404(*base.Module, int64, int64, int32) int32
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p106.Fn3485
func Fn3485(*base.Module, int64, int32, int32)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3488 github.com/goccy/linuxwasm2go/p96.Fn3488
func Fn3488(*base.Module, int64) int64
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p50.Fn3519
func Fn3519(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn3539 github.com/goccy/linuxwasm2go/p106.Fn3539
func Fn3539(*base.Module, int64, int64, int32) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p60.Fn3616
func Fn3616(*base.Module, int64, int64)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3888 github.com/goccy/linuxwasm2go/p114.Fn3888
func Fn3888(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p58.Fn4169
func Fn4169(*base.Module, int64, int64) int64
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p103.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p114.Fn4175
func Fn4175(*base.Module, int32) int32
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4535 github.com/goccy/linuxwasm2go/p105.Fn4535
func Fn4535(*base.Module, int64)
//go:linkname Fn4602 github.com/goccy/linuxwasm2go/p104.Fn4602
func Fn4602(*base.Module, int64, int32) int64
//go:linkname Fn5406 github.com/goccy/linuxwasm2go/p81.Fn5406
func Fn5406(*base.Module, int64, int64) int64
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5421 github.com/goccy/linuxwasm2go/p113.Fn5421
func Fn5421(*base.Module, int64) int64
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn7326 github.com/goccy/linuxwasm2go/p45.Fn7326
func Fn7326(*base.Module, int64)
//go:linkname Fn7429 github.com/goccy/linuxwasm2go/p112.Fn7429
func Fn7429(*base.Module, int64, int32, int32, int64, int32, int64, int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7524 github.com/goccy/linuxwasm2go/p87.Fn7524
func Fn7524(*base.Module, int64, int64) int32
//go:linkname Fn7560 github.com/goccy/linuxwasm2go/p112.Fn7560
func Fn7560(*base.Module, int64)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p110.Fn8314
func Fn8314(*base.Module, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn10264 github.com/goccy/linuxwasm2go/p62.Fn10264
func Fn10264(*base.Module, int64, int64, int32) int64
//go:linkname Fn10282 github.com/goccy/linuxwasm2go/p96.Fn10282
func Fn10282(*base.Module, int64)
//go:linkname Fn10283 github.com/goccy/linuxwasm2go/p59.Fn10283
func Fn10283(*base.Module, int64)
//go:linkname Fn10284 github.com/goccy/linuxwasm2go/p15.Fn10284
func Fn10284(*base.Module, int64) int32
//go:linkname Fn10285 github.com/goccy/linuxwasm2go/p35.Fn10285
func Fn10285(*base.Module, int64) int32
//go:linkname Fn10287 github.com/goccy/linuxwasm2go/p29.Fn10287
func Fn10287(*base.Module, int64, int64, int32, int32, int64) int32
//go:linkname Fn10288 github.com/goccy/linuxwasm2go/p79.Fn10288
func Fn10288(*base.Module, int64, int64, int64) int32
//go:linkname Fn10305 github.com/goccy/linuxwasm2go/p43.Fn10305
func Fn10305(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn10318 github.com/goccy/linuxwasm2go/p92.Fn10318
func Fn10318(*base.Module, int64, int64)
//go:linkname Fn10320 github.com/goccy/linuxwasm2go/p113.Fn10320
func Fn10320(*base.Module, int64, int64)
//go:linkname Fn10321 github.com/goccy/linuxwasm2go/p108.Fn10321
func Fn10321(*base.Module, int64, int64)
//go:linkname Fn10333 github.com/goccy/linuxwasm2go/p110.Fn10333
func Fn10333(*base.Module, int32, int32) int64
//go:linkname Fn10334 github.com/goccy/linuxwasm2go/p112.Fn10334
func Fn10334(*base.Module, int64)
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p105.Fn10337
func Fn10337(*base.Module, int64)
//go:linkname Fn10340 github.com/goccy/linuxwasm2go/p85.Fn10340
func Fn10340(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10345 github.com/goccy/linuxwasm2go/p99.Fn10345
func Fn10345(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn10500 github.com/goccy/linuxwasm2go/p113.Fn10500
func Fn10500(*base.Module, int64) int32
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15776 github.com/goccy/linuxwasm2go/p103.Fn15776
func Fn15776(*base.Module, int64, int32) int32
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p71.Fn15778
func Fn15778(*base.Module, int64, int64)
//go:linkname Fn15779 github.com/goccy/linuxwasm2go/p13.Fn15779
func Fn15779(*base.Module, int64)
//go:linkname Fn15784 github.com/goccy/linuxwasm2go/p78.Fn15784
func Fn15784(*base.Module, int64) int32
//go:linkname Fn15786 github.com/goccy/linuxwasm2go/p3.Fn15786
func Fn15786(*base.Module, int64) int32
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15813 github.com/goccy/linuxwasm2go/p62.Fn15813
func Fn15813(*base.Module, int64, int32)
//go:linkname Fn15824 github.com/goccy/linuxwasm2go/p95.Fn15824
func Fn15824(*base.Module, int64, int64, int64, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15837 github.com/goccy/linuxwasm2go/p79.Fn15837
func Fn15837(*base.Module, int64, int64, int64)
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn16962 github.com/goccy/linuxwasm2go/p55.Fn16962
func Fn16962(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16963 github.com/goccy/linuxwasm2go/p2.Fn16963
func Fn16963(*base.Module, int64, int64, int32)
//go:linkname Fn17046 github.com/goccy/linuxwasm2go/p84.Fn17046
func Fn17046(*base.Module, int64, int64, int64)
//go:linkname Fn17047 github.com/goccy/linuxwasm2go/p68.Fn17047
func Fn17047(*base.Module, int64, int64, int64) int32
//go:linkname Fn17048 github.com/goccy/linuxwasm2go/p74.Fn17048
func Fn17048(*base.Module, int64, int64, int32) int32
//go:linkname Fn17049 github.com/goccy/linuxwasm2go/p83.Fn17049
func Fn17049(*base.Module, int64, int64, int32) int32
//go:linkname Fn17050 github.com/goccy/linuxwasm2go/p105.Fn17050
func Fn17050(*base.Module, int64, int64, int32) int32
//go:linkname Fn17051 github.com/goccy/linuxwasm2go/p89.Fn17051
func Fn17051(*base.Module, int64, int64, int64)
//go:linkname Fn17052 github.com/goccy/linuxwasm2go/p94.Fn17052
func Fn17052(*base.Module, int64, int64, int64)
//go:linkname Fn17053 github.com/goccy/linuxwasm2go/p109.Fn17053
func Fn17053(*base.Module, int64, int64, int64)
//go:linkname Fn17076 github.com/goccy/linuxwasm2go/p78.Fn17076
func Fn17076(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17077 github.com/goccy/linuxwasm2go/p30.Fn17077
func Fn17077(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn17078 github.com/goccy/linuxwasm2go/p51.Fn17078
func Fn17078(*base.Module, int64, int64)
//go:linkname Fn17080 github.com/goccy/linuxwasm2go/p19.Fn17080
func Fn17080(*base.Module, int64, int32)
//go:linkname Fn17081 github.com/goccy/linuxwasm2go/p69.Fn17081
func Fn17081(*base.Module, int64, int32)
//go:linkname Fn17082 github.com/goccy/linuxwasm2go/p31.Fn17082
func Fn17082(*base.Module, int64, int64)
//go:linkname Fn17083 github.com/goccy/linuxwasm2go/p6.Fn17083
func Fn17083(*base.Module, int64, int32)
//go:linkname Fn17108 github.com/goccy/linuxwasm2go/p106.Fn17108
func Fn17108(*base.Module, int64, int32)
