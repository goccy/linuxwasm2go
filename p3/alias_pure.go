//go:build !(linux || darwin) || !arm64 && !amd64

package p3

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
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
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
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn594 github.com/goccy/linuxwasm2go/p110.Fn594
func Fn594(*base.Module, int64) int32
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p105.Fn765
func Fn765(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p114.Fn1228
func Fn1228(*base.Module, int64) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p112.Fn1229
func Fn1229(*base.Module, int64, int64)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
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
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p113.Fn1363
func Fn1363(*base.Module, int64) int32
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
//go:linkname Fn1607 github.com/goccy/linuxwasm2go/p60.Fn1607
func Fn1607(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1726 github.com/goccy/linuxwasm2go/p94.Fn1726
func Fn1726(*base.Module, int64, int32) int32
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2611 github.com/goccy/linuxwasm2go/p77.Fn2611
func Fn2611(*base.Module, int32)
//go:linkname Fn2622 github.com/goccy/linuxwasm2go/p115.Fn2622
func Fn2622(*base.Module, int64, int64)
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p114.Fn2626
func Fn2626(*base.Module, int64, int64, int64) int64
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p72.Fn2660
func Fn2660(*base.Module, int32) int64
//go:linkname Fn2661 github.com/goccy/linuxwasm2go/p108.Fn2661
func Fn2661(*base.Module, int64)
//go:linkname Fn2662 github.com/goccy/linuxwasm2go/p97.Fn2662
func Fn2662(*base.Module, int64)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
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
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p104.Fn3752
func Fn3752(*base.Module, int64)
//go:linkname Fn3822 github.com/goccy/linuxwasm2go/p109.Fn3822
func Fn3822(*base.Module, int64, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4119 github.com/goccy/linuxwasm2go/p113.Fn4119
func Fn4119(*base.Module, int64, int64) int32
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4140 github.com/goccy/linuxwasm2go/p110.Fn4140
func Fn4140(*base.Module, int64, int32, int32)
//go:linkname Fn4153 github.com/goccy/linuxwasm2go/p110.Fn4153
func Fn4153(*base.Module, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4589 github.com/goccy/linuxwasm2go/p112.Fn4589
func Fn4589(*base.Module, int64, int64, int32) int32
//go:linkname Fn4590 github.com/goccy/linuxwasm2go/p112.Fn4590
func Fn4590(*base.Module, int64, int64, int32) int32
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p114.Fn4653
func Fn4653(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4663 github.com/goccy/linuxwasm2go/p46.Fn4663
func Fn4663(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p114.Fn4675
func Fn4675(*base.Module, int64, int32, int64)
//go:linkname Fn4676 github.com/goccy/linuxwasm2go/p114.Fn4676
func Fn4676(*base.Module, int64, int64, int32) int64
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p114.Fn4683
func Fn4683(*base.Module)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p110.Fn4702
func Fn4702(*base.Module, int64) int32
//go:linkname Fn4982 github.com/goccy/linuxwasm2go/p79.Fn4982
func Fn4982(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4984 github.com/goccy/linuxwasm2go/p105.Fn4984
func Fn4984(*base.Module, int64, int64)
//go:linkname Fn4987 github.com/goccy/linuxwasm2go/p97.Fn4987
func Fn4987(*base.Module, int64, int64, int32) int64
//go:linkname Fn4989 github.com/goccy/linuxwasm2go/p103.Fn4989
func Fn4989(*base.Module, int64, int32, int64) int64
//go:linkname Fn4998 github.com/goccy/linuxwasm2go/p102.Fn4998
func Fn4998(*base.Module, int64, int32, int64)
//go:linkname Fn5002 github.com/goccy/linuxwasm2go/p72.Fn5002
func Fn5002(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5006 github.com/goccy/linuxwasm2go/p79.Fn5006
func Fn5006(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5583 github.com/goccy/linuxwasm2go/p70.Fn5583
func Fn5583(*base.Module, int64, int32, int64) int32
//go:linkname Fn5584 github.com/goccy/linuxwasm2go/p98.Fn5584
func Fn5584(*base.Module, int64, int32) int32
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
//go:linkname Fn5602 github.com/goccy/linuxwasm2go/p59.Fn5602
func Fn5602(*base.Module, int64) int32
//go:linkname Fn5608 github.com/goccy/linuxwasm2go/p94.Fn5608
func Fn5608(*base.Module, int64, int32, int64, int64, int32) int32
//go:linkname Fn5615 github.com/goccy/linuxwasm2go/p100.Fn5615
func Fn5615(*base.Module, int64) int32
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p91.Fn5620
func Fn5620(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5621 github.com/goccy/linuxwasm2go/p101.Fn5621
func Fn5621(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5623 github.com/goccy/linuxwasm2go/p80.Fn5623
func Fn5623(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn5624 github.com/goccy/linuxwasm2go/p70.Fn5624
func Fn5624(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn5633 github.com/goccy/linuxwasm2go/p61.Fn5633
func Fn5633(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn5639 github.com/goccy/linuxwasm2go/p73.Fn5639
func Fn5639(*base.Module, int64, int64, int64) int32
//go:linkname Fn5643 github.com/goccy/linuxwasm2go/p68.Fn5643
func Fn5643(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn5650 github.com/goccy/linuxwasm2go/p82.Fn5650
func Fn5650(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5661 github.com/goccy/linuxwasm2go/p111.Fn5661
func Fn5661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn5665 github.com/goccy/linuxwasm2go/p30.Fn5665
func Fn5665(*base.Module, int64, int32, int32, int64, int32, int32)
//go:linkname Fn5666 github.com/goccy/linuxwasm2go/p39.Fn5666
func Fn5666(*base.Module, int64, int32, int32, int32, int64, int64, int64) int32
//go:linkname Fn5670 github.com/goccy/linuxwasm2go/p77.Fn5670
func Fn5670(*base.Module, int64, int32, int32, int64, int32)
//go:linkname Fn5702 github.com/goccy/linuxwasm2go/p48.Fn5702
func Fn5702(*base.Module, int64, int32) int64
//go:linkname Fn5705 github.com/goccy/linuxwasm2go/p61.Fn5705
func Fn5705(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn5707 github.com/goccy/linuxwasm2go/p74.Fn5707
func Fn5707(*base.Module, int64, int64) int64
//go:linkname Fn5735 github.com/goccy/linuxwasm2go/p31.Fn5735
func Fn5735(*base.Module, int64) int32
//go:linkname Fn5737 github.com/goccy/linuxwasm2go/p44.Fn5737
func Fn5737(*base.Module, int64, int64, int64) int32
//go:linkname Fn5772 github.com/goccy/linuxwasm2go/p108.Fn5772
func Fn5772(*base.Module, int64, int32) int32
//go:linkname Fn5773 github.com/goccy/linuxwasm2go/p111.Fn5773
func Fn5773(*base.Module, int64, int64) int32
//go:linkname Fn5774 github.com/goccy/linuxwasm2go/p57.Fn5774
func Fn5774(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn5779 github.com/goccy/linuxwasm2go/p14.Fn5779
func Fn5779(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn5811 github.com/goccy/linuxwasm2go/p52.Fn5811
func Fn5811(*base.Module, int64, int64, int64) int32
//go:linkname Fn5831 github.com/goccy/linuxwasm2go/p80.Fn5831
func Fn5831(*base.Module, int64, int32, int64) int32
//go:linkname Fn5834 github.com/goccy/linuxwasm2go/p56.Fn5834
func Fn5834(*base.Module, int64)
//go:linkname Fn5838 github.com/goccy/linuxwasm2go/p48.Fn5838
func Fn5838(*base.Module, int64)
//go:linkname Fn5840 github.com/goccy/linuxwasm2go/p8.Fn5840
func Fn5840(*base.Module, int64, int64, int64) int64
//go:linkname Fn5846 github.com/goccy/linuxwasm2go/p28.Fn5846
func Fn5846(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn5864 github.com/goccy/linuxwasm2go/p65.Fn5864
func Fn5864(*base.Module, int64, int64) int32
//go:linkname Fn5926 github.com/goccy/linuxwasm2go/p113.Fn5926
func Fn5926(*base.Module, int64)
//go:linkname Fn5935 github.com/goccy/linuxwasm2go/p106.Fn5935
func Fn5935(*base.Module, int64, int32, int64)
//go:linkname Fn5936 github.com/goccy/linuxwasm2go/p104.Fn5936
func Fn5936(*base.Module, int64, int32, int64) int32
//go:linkname Fn5937 github.com/goccy/linuxwasm2go/p112.Fn5937
func Fn5937(*base.Module, int64, int32, int32) int32
//go:linkname Fn5938 github.com/goccy/linuxwasm2go/p114.Fn5938
func Fn5938(*base.Module, int64, int64, int32) int64
//go:linkname Fn5939 github.com/goccy/linuxwasm2go/p107.Fn5939
func Fn5939(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5945 github.com/goccy/linuxwasm2go/p113.Fn5945
func Fn5945(*base.Module, int64, int64) int64
//go:linkname Fn5946 github.com/goccy/linuxwasm2go/p113.Fn5946
func Fn5946(*base.Module, int64, int64) int32
//go:linkname Fn5949 github.com/goccy/linuxwasm2go/p113.Fn5949
func Fn5949(*base.Module, int64, int64) int32
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p101.Fn5954
func Fn5954(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5956 github.com/goccy/linuxwasm2go/p98.Fn5956
func Fn5956(*base.Module, int64) int32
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
//go:linkname Fn5971 github.com/goccy/linuxwasm2go/p97.Fn5971
func Fn5971(*base.Module, int64, int32, int64) int32
//go:linkname Fn5975 github.com/goccy/linuxwasm2go/p66.Fn5975
func Fn5975(*base.Module, int64, int32) int32
//go:linkname Fn5977 github.com/goccy/linuxwasm2go/p46.Fn5977
func Fn5977(*base.Module, int64) int32
//go:linkname Fn5981 github.com/goccy/linuxwasm2go/p60.Fn5981
func Fn5981(*base.Module, int64)
//go:linkname Fn5986 github.com/goccy/linuxwasm2go/p35.Fn5986
func Fn5986(*base.Module, int64, int64) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p76.Fn5990
func Fn5990(*base.Module, int64, int64) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p77.Fn5993
func Fn5993(*base.Module, int64, int64) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p70.Fn5994
func Fn5994(*base.Module, int64, int64, int32) int32
//go:linkname Fn6025 github.com/goccy/linuxwasm2go/p65.Fn6025
func Fn6025(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn6028 github.com/goccy/linuxwasm2go/p73.Fn6028
func Fn6028(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6034 github.com/goccy/linuxwasm2go/p92.Fn6034
func Fn6034(*base.Module, int64, int64, int64) int32
//go:linkname Fn6037 github.com/goccy/linuxwasm2go/p37.Fn6037
func Fn6037(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn6038 github.com/goccy/linuxwasm2go/p80.Fn6038
func Fn6038(*base.Module, int64, int64, int32) int32
//go:linkname Fn6046 github.com/goccy/linuxwasm2go/p72.Fn6046
func Fn6046(*base.Module, int64, int64, int64, int32)
//go:linkname Fn6062 github.com/goccy/linuxwasm2go/p92.Fn6062
func Fn6062(*base.Module, int64, int32, int64)
//go:linkname Fn6066 github.com/goccy/linuxwasm2go/p88.Fn6066
func Fn6066(*base.Module, int64, int64)
//go:linkname Fn6067 github.com/goccy/linuxwasm2go/p78.Fn6067
func Fn6067(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6078 github.com/goccy/linuxwasm2go/p66.Fn6078
func Fn6078(*base.Module, int64, int64) int32
//go:linkname Fn6080 github.com/goccy/linuxwasm2go/p108.Fn6080
func Fn6080(*base.Module, int64) int32
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6102 github.com/goccy/linuxwasm2go/p101.Fn6102
func Fn6102(*base.Module, int64, int32, int32) int32
//go:linkname Fn6105 github.com/goccy/linuxwasm2go/p103.Fn6105
func Fn6105(*base.Module, int64)
//go:linkname Fn6106 github.com/goccy/linuxwasm2go/p108.Fn6106
func Fn6106(*base.Module, int64)
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p49.Fn6107
func Fn6107(*base.Module, int64, int64) int32
//go:linkname Fn6117 github.com/goccy/linuxwasm2go/p79.Fn6117
func Fn6117(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6122 github.com/goccy/linuxwasm2go/p19.Fn6122
func Fn6122(*base.Module, int64, int64, int32) int32
//go:linkname Fn6132 github.com/goccy/linuxwasm2go/p101.Fn6132
func Fn6132(*base.Module, int64, int32)
//go:linkname Fn6133 github.com/goccy/linuxwasm2go/p106.Fn6133
func Fn6133(*base.Module, int64) int32
//go:linkname Fn6134 github.com/goccy/linuxwasm2go/p100.Fn6134
func Fn6134(*base.Module, int64, int32) int32
//go:linkname Fn6144 github.com/goccy/linuxwasm2go/p69.Fn6144
func Fn6144(*base.Module, int64, int32) int32
//go:linkname Fn6150 github.com/goccy/linuxwasm2go/p36.Fn6150
func Fn6150(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn6153 github.com/goccy/linuxwasm2go/p49.Fn6153
func Fn6153(*base.Module, int64) int32
//go:linkname Fn6155 github.com/goccy/linuxwasm2go/p56.Fn6155
func Fn6155(*base.Module, int64) int32
//go:linkname Fn6158 github.com/goccy/linuxwasm2go/p61.Fn6158
func Fn6158(*base.Module, int64, int64, int64) int32
//go:linkname Fn6159 github.com/goccy/linuxwasm2go/p80.Fn6159
func Fn6159(*base.Module, int64, int64, int64)
//go:linkname Fn6160 github.com/goccy/linuxwasm2go/p52.Fn6160
func Fn6160(*base.Module, int64, int32) int32
//go:linkname Fn7533 github.com/goccy/linuxwasm2go/p95.Fn7533
func Fn7533(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7747 github.com/goccy/linuxwasm2go/p114.Fn7747
func Fn7747(*base.Module, int64) int64
//go:linkname Fn7753 github.com/goccy/linuxwasm2go/p81.Fn7753
func Fn7753(*base.Module, int64, int32) int32
//go:linkname Fn7755 github.com/goccy/linuxwasm2go/p97.Fn7755
func Fn7755(*base.Module, int64, int32) int32
//go:linkname Fn7771 github.com/goccy/linuxwasm2go/p80.Fn7771
func Fn7771(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn7772 github.com/goccy/linuxwasm2go/p88.Fn7772
func Fn7772(*base.Module, int64)
//go:linkname Fn7773 github.com/goccy/linuxwasm2go/p102.Fn7773
func Fn7773(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p91.Fn7964
func Fn7964(*base.Module, int64, int32) int32
//go:linkname Fn7986 github.com/goccy/linuxwasm2go/p64.Fn7986
func Fn7986(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p99.Fn8275
func Fn8275(*base.Module, int64, int64, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p111.Fn8324
func Fn8324(*base.Module, int64, int64) int32
//go:linkname Fn8356 github.com/goccy/linuxwasm2go/p106.Fn8356
func Fn8356(*base.Module, int32, int64, int64) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15749 github.com/goccy/linuxwasm2go/p46.Fn15749
func Fn15749(*base.Module, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15912 github.com/goccy/linuxwasm2go/p91.Fn15912
func Fn15912(*base.Module, int64)
