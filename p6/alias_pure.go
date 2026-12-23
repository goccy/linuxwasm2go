//go:build !(linux || darwin) || !arm64 && !amd64

package p6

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
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p87.Fn261
func Fn261(*base.Module, int64, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p112.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p112.Fn266
func Fn266(*base.Module, int64, int64, int32)
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p114.Fn1228
func Fn1228(*base.Module, int64) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p112.Fn1229
func Fn1229(*base.Module, int64, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p114.Fn1356
func Fn1356(*base.Module, int64, int32, int32) int32
//go:linkname Fn1362 github.com/goccy/linuxwasm2go/p111.Fn1362
func Fn1362(*base.Module, int64)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p110.Fn1366
func Fn1366(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p114.Fn1376
func Fn1376(*base.Module, int64)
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
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p109.Fn2400
func Fn2400(*base.Module, int64)
//go:linkname Fn2465 github.com/goccy/linuxwasm2go/p109.Fn2465
func Fn2465(*base.Module, int64) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p10.Fn2467
func Fn2467(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p91.Fn2473
func Fn2473(*base.Module, int64, int64, int64) int32
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2513 github.com/goccy/linuxwasm2go/p104.Fn2513
func Fn2513(*base.Module, int64, int32) int32
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p92.Fn2564
func Fn2564(*base.Module, int64, int64) int32
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p113.Fn2574
func Fn2574(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p113.Fn2614
func Fn2614(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p112.Fn2816
func Fn2816(*base.Module, int64) int64
//go:linkname Fn2967 github.com/goccy/linuxwasm2go/p86.Fn2967
func Fn2967(*base.Module, int64, int64) int32
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p52.Fn2969
func Fn2969(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p79.Fn2971
func Fn2971(*base.Module, int64, int64) int32
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p79.Fn2972
func Fn2972(*base.Module, int64, int64) int32
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p112.Fn3021
func Fn3021(*base.Module, int64)
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p67.Fn3051
func Fn3051(*base.Module, int64)
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p43.Fn3052
func Fn3052(*base.Module, int64, int64)
//go:linkname Fn3053 github.com/goccy/linuxwasm2go/p108.Fn3053
func Fn3053(*base.Module, int64)
//go:linkname Fn3054 github.com/goccy/linuxwasm2go/p25.Fn3054
func Fn3054(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p99.Fn3077
func Fn3077(*base.Module, int64, int64, int64) int64
//go:linkname Fn3078 github.com/goccy/linuxwasm2go/p65.Fn3078
func Fn3078(*base.Module, int64) int32
//go:linkname Fn3120 github.com/goccy/linuxwasm2go/p45.Fn3120
func Fn3120(*base.Module, int64) int64
//go:linkname Fn3121 github.com/goccy/linuxwasm2go/p99.Fn3121
func Fn3121(*base.Module, int64, int64, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn3127 github.com/goccy/linuxwasm2go/p105.Fn3127
func Fn3127(*base.Module, int64, int64) int32
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p111.Fn3188
func Fn3188(*base.Module, int64, int32)
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p109.Fn3189
func Fn3189(*base.Module, int64, int32)
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3396 github.com/goccy/linuxwasm2go/p83.Fn3396
func Fn3396(*base.Module, int64) int64
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p73.Fn3456
func Fn3456(*base.Module, int64, int64)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3632 github.com/goccy/linuxwasm2go/p82.Fn3632
func Fn3632(*base.Module, int64) int32
//go:linkname Fn3634 github.com/goccy/linuxwasm2go/p102.Fn3634
func Fn3634(*base.Module, int64) int32
//go:linkname Fn3636 github.com/goccy/linuxwasm2go/p70.Fn3636
func Fn3636(*base.Module, int64, int64) int32
//go:linkname Fn3697 github.com/goccy/linuxwasm2go/p71.Fn3697
func Fn3697(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4212 github.com/goccy/linuxwasm2go/p99.Fn4212
func Fn4212(*base.Module, int64) int32
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p112.Fn4587
func Fn4587(*base.Module, int64, int64, int32) int32
//go:linkname Fn4596 github.com/goccy/linuxwasm2go/p94.Fn4596
func Fn4596(*base.Module, int64, int32, int32) int32
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p107.Fn4666
func Fn4666(*base.Module, int64)
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p63.Fn4669
func Fn4669(*base.Module, int64, int64, int32) int64
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4898 github.com/goccy/linuxwasm2go/p106.Fn4898
func Fn4898(*base.Module, int64, int64, int64, int64)
//go:linkname Fn4901 github.com/goccy/linuxwasm2go/p47.Fn4901
func Fn4901(*base.Module, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn4904 github.com/goccy/linuxwasm2go/p82.Fn4904
func Fn4904(*base.Module, int64, int64) int32
//go:linkname Fn5584 github.com/goccy/linuxwasm2go/p98.Fn5584
func Fn5584(*base.Module, int64, int32) int32
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p94.Fn5594
func Fn5594(*base.Module, int64, int64, int32) int32
//go:linkname Fn5615 github.com/goccy/linuxwasm2go/p100.Fn5615
func Fn5615(*base.Module, int64) int32
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p91.Fn5620
func Fn5620(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p70.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5629 github.com/goccy/linuxwasm2go/p67.Fn5629
func Fn5629(*base.Module, int64, int32, int64, int64, int32, int64, int32) int32
//go:linkname Fn5631 github.com/goccy/linuxwasm2go/p88.Fn5631
func Fn5631(*base.Module, int64, int32, int64, int64, int32, int32) int64
//go:linkname Fn5640 github.com/goccy/linuxwasm2go/p111.Fn5640
func Fn5640(*base.Module, int64, int32) int32
//go:linkname Fn5657 github.com/goccy/linuxwasm2go/p41.Fn5657
func Fn5657(*base.Module, int64, int64, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn5710 github.com/goccy/linuxwasm2go/p114.Fn5710
func Fn5710(*base.Module, int64, int32) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5737 github.com/goccy/linuxwasm2go/p44.Fn5737
func Fn5737(*base.Module, int64, int64, int64) int32
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p3.Fn5742
func Fn5742(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5744 github.com/goccy/linuxwasm2go/p92.Fn5744
func Fn5744(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5779 github.com/goccy/linuxwasm2go/p14.Fn5779
func Fn5779(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn5811 github.com/goccy/linuxwasm2go/p52.Fn5811
func Fn5811(*base.Module, int64, int64, int64) int32
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p109.Fn5814
func Fn5814(*base.Module, int64, int32) int32
//go:linkname Fn5816 github.com/goccy/linuxwasm2go/p81.Fn5816
func Fn5816(*base.Module, int64, int64)
//go:linkname Fn5820 github.com/goccy/linuxwasm2go/p69.Fn5820
func Fn5820(*base.Module, int64, int32, int32) int32
//go:linkname Fn5825 github.com/goccy/linuxwasm2go/p61.Fn5825
func Fn5825(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn5833 github.com/goccy/linuxwasm2go/p55.Fn5833
func Fn5833(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5838 github.com/goccy/linuxwasm2go/p48.Fn5838
func Fn5838(*base.Module, int64)
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p28.Fn5846
func Fn5846(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn5857 github.com/goccy/linuxwasm2go/p35.Fn5857
func Fn5857(*base.Module, int64) int32
//go:linkname Fn5926 github.com/goccy/linuxwasm2go/p113.Fn5926
func Fn5926(*base.Module, int64)
//go:linkname Fn5930 github.com/goccy/linuxwasm2go/p17.Fn5930
func Fn5930(*base.Module, int64, int64, int64) int32
//go:linkname Fn5934 github.com/goccy/linuxwasm2go/p53.Fn5934
func Fn5934(*base.Module, int64, int64, int32) int32
//go:linkname Fn5939 github.com/goccy/linuxwasm2go/p107.Fn5939
func Fn5939(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p103.Fn5957
func Fn5957(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p89.Fn5958
func Fn5958(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p107.Fn5962
func Fn5962(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn5970 github.com/goccy/linuxwasm2go/p77.Fn5970
func Fn5970(*base.Module, int64, int32) int32
//go:linkname Fn5975 github.com/goccy/linuxwasm2go/p66.Fn5975
func Fn5975(*base.Module, int64, int32) int32
//go:linkname Fn5979 github.com/goccy/linuxwasm2go/p114.Fn5979
func Fn5979(*base.Module, int64) int32
//go:linkname Fn6066 github.com/goccy/linuxwasm2go/p88.Fn6066
func Fn6066(*base.Module, int64, int64)
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6104 github.com/goccy/linuxwasm2go/p106.Fn6104
func Fn6104(*base.Module, int64)
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6117 github.com/goccy/linuxwasm2go/p79.Fn6117
func Fn6117(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6132 github.com/goccy/linuxwasm2go/p101.Fn6132
func Fn6132(*base.Module, int64, int32)
//go:linkname Fn6133 github.com/goccy/linuxwasm2go/p106.Fn6133
func Fn6133(*base.Module, int64) int32
//go:linkname Fn6134 github.com/goccy/linuxwasm2go/p100.Fn6134
func Fn6134(*base.Module, int64, int32) int32
//go:linkname Fn6141 github.com/goccy/linuxwasm2go/p69.Fn6141
func Fn6141(*base.Module, int64, int32)
//go:linkname Fn6160 github.com/goccy/linuxwasm2go/p52.Fn6160
func Fn6160(*base.Module, int64, int32) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7758 github.com/goccy/linuxwasm2go/p103.Fn7758
func Fn7758(*base.Module, int64) int32
//go:linkname Fn7759 github.com/goccy/linuxwasm2go/p108.Fn7759
func Fn7759(*base.Module, int64) int32
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p24.Fn8215
func Fn8215(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p50.Fn8288
func Fn8288(*base.Module, int64, int64, int64) int64
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p82.Fn8289
func Fn8289(*base.Module, int64, int32) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8303 github.com/goccy/linuxwasm2go/p106.Fn8303
func Fn8303(*base.Module, int64, int32) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8370 github.com/goccy/linuxwasm2go/p105.Fn8370
func Fn8370(*base.Module, int64, int64, int64)
//go:linkname Fn8372 github.com/goccy/linuxwasm2go/p81.Fn8372
func Fn8372(*base.Module, int64, int64)
//go:linkname Fn8373 github.com/goccy/linuxwasm2go/p103.Fn8373
func Fn8373(*base.Module, int64, int64, int64)
//go:linkname Fn8374 github.com/goccy/linuxwasm2go/p102.Fn8374
func Fn8374(*base.Module, int64, int64, int64)
//go:linkname Fn8376 github.com/goccy/linuxwasm2go/p57.Fn8376
func Fn8376(*base.Module, int64, int64)
//go:linkname Fn8377 github.com/goccy/linuxwasm2go/p102.Fn8377
func Fn8377(*base.Module, int64, int64, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p89.Fn15804
func Fn15804(*base.Module, int64, int64, int64) int32
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17210 github.com/goccy/linuxwasm2go/p63.Fn17210
func Fn17210(*base.Module, int64, int32, int32)
//go:linkname Fn17211 github.com/goccy/linuxwasm2go/p54.Fn17211
func Fn17211(*base.Module, int64, int32, int32)
//go:linkname Fn17214 github.com/goccy/linuxwasm2go/p41.Fn17214
func Fn17214(*base.Module, int64, int32, int32)
