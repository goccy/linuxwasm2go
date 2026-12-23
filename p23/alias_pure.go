//go:build !(linux || darwin) || !arm64 && !amd64

package p23

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn194 github.com/goccy/linuxwasm2go/p58.Fn194
func Fn194(*base.Module, int64)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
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
//go:linkname Fn336 github.com/goccy/linuxwasm2go/p82.Fn336
func Fn336(*base.Module, int32, int64, int32) int32
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn594 github.com/goccy/linuxwasm2go/p110.Fn594
func Fn594(*base.Module, int64) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn948 github.com/goccy/linuxwasm2go/p39.Fn948
func Fn948(*base.Module, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p114.Fn1228
func Fn1228(*base.Module, int64) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p112.Fn1229
func Fn1229(*base.Module, int64, int64)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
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
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p114.Fn1356
func Fn1356(*base.Module, int64, int32, int32) int32
//go:linkname Fn1362 github.com/goccy/linuxwasm2go/p111.Fn1362
func Fn1362(*base.Module, int64)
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1460 github.com/goccy/linuxwasm2go/p105.Fn1460
func Fn1460(*base.Module)
//go:linkname Fn1464 github.com/goccy/linuxwasm2go/p113.Fn1464
func Fn1464(*base.Module) int64
//go:linkname Fn1469 github.com/goccy/linuxwasm2go/p92.Fn1469
func Fn1469(*base.Module, int64)
//go:linkname Fn1572 github.com/goccy/linuxwasm2go/p114.Fn1572
func Fn1572(*base.Module, int64, int64, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1627 github.com/goccy/linuxwasm2go/p52.Fn1627
func Fn1627(*base.Module, int64)
//go:linkname Fn1667 github.com/goccy/linuxwasm2go/p106.Fn1667
func Fn1667(*base.Module, int64, int64, int64, int64, int32, int64) int64
//go:linkname Fn1669 github.com/goccy/linuxwasm2go/p111.Fn1669
func Fn1669(*base.Module, int32, int64)
//go:linkname Fn1672 github.com/goccy/linuxwasm2go/p112.Fn1672
func Fn1672(*base.Module, int32)
//go:linkname Fn1686 github.com/goccy/linuxwasm2go/p81.Fn1686
func Fn1686(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn1705 github.com/goccy/linuxwasm2go/p115.Fn1705
func Fn1705(*base.Module, int64) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn2403 github.com/goccy/linuxwasm2go/p87.Fn2403
func Fn2403(*base.Module, int32, int32) int64
//go:linkname Fn2404 github.com/goccy/linuxwasm2go/p112.Fn2404
func Fn2404(*base.Module, int64)
//go:linkname Fn2408 github.com/goccy/linuxwasm2go/p111.Fn2408
func Fn2408(*base.Module, int64)
//go:linkname Fn2465 github.com/goccy/linuxwasm2go/p109.Fn2465
func Fn2465(*base.Module, int64) int32
//go:linkname Fn2812 github.com/goccy/linuxwasm2go/p111.Fn2812
func Fn2812(*base.Module, int32) int64
//go:linkname Fn2815 github.com/goccy/linuxwasm2go/p104.Fn2815
func Fn2815(*base.Module, int64)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p71.Fn3256
func Fn3256(*base.Module, int64, int32, int32) int64
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p67.Fn3266
func Fn3266(*base.Module, int64, int32, int32) int64
//go:linkname Fn3267 github.com/goccy/linuxwasm2go/p67.Fn3267
func Fn3267(*base.Module, int64, int32) int64
//go:linkname Fn3268 github.com/goccy/linuxwasm2go/p67.Fn3268
func Fn3268(*base.Module, int64, int32) int64
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p77.Fn3269
func Fn3269(*base.Module, int64, int32, int64) int64
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3649 github.com/goccy/linuxwasm2go/p74.Fn3649
func Fn3649(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3672 github.com/goccy/linuxwasm2go/p109.Fn3672
func Fn3672(*base.Module, int64, int32, int64) int64
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p94.Fn3733
func Fn3733(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3770 github.com/goccy/linuxwasm2go/p47.Fn3770
func Fn3770(*base.Module, int64, int32, int64) int32
//go:linkname Fn3772 github.com/goccy/linuxwasm2go/p63.Fn3772
func Fn3772(*base.Module, int64, int32, int64) int32
//go:linkname Fn3814 github.com/goccy/linuxwasm2go/p80.Fn3814
func Fn3814(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3908 github.com/goccy/linuxwasm2go/p100.Fn3908
func Fn3908(*base.Module, int64, int64, int32) int64
//go:linkname Fn3909 github.com/goccy/linuxwasm2go/p114.Fn3909
func Fn3909(*base.Module, int64)
//go:linkname Fn3918 github.com/goccy/linuxwasm2go/p87.Fn3918
func Fn3918(*base.Module, int64, int64, int64) int32
//go:linkname Fn3922 github.com/goccy/linuxwasm2go/p112.Fn3922
func Fn3922(*base.Module, int64, int64, int64) int64
//go:linkname Fn3923 github.com/goccy/linuxwasm2go/p109.Fn3923
func Fn3923(*base.Module, int64, int64) int64
//go:linkname Fn3931 github.com/goccy/linuxwasm2go/p109.Fn3931
func Fn3931(*base.Module, int64, int64) int64
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p72.Fn3938
func Fn3938(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p79.Fn3954
func Fn3954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3957 github.com/goccy/linuxwasm2go/p70.Fn3957
func Fn3957(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3963 github.com/goccy/linuxwasm2go/p76.Fn3963
func Fn3963(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3966 github.com/goccy/linuxwasm2go/p49.Fn3966
func Fn3966(*base.Module, int64) int32
//go:linkname Fn3972 github.com/goccy/linuxwasm2go/p112.Fn3972
func Fn3972(*base.Module, int64, int64) int64
//go:linkname Fn4010 github.com/goccy/linuxwasm2go/p98.Fn4010
func Fn4010(*base.Module, int64, int64)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p112.Fn4087
func Fn4087(*base.Module, int64)
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4090 github.com/goccy/linuxwasm2go/p111.Fn4090
func Fn4090(*base.Module, int64)
//go:linkname Fn4096 github.com/goccy/linuxwasm2go/p102.Fn4096
func Fn4096(*base.Module, int64, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4119 github.com/goccy/linuxwasm2go/p113.Fn4119
func Fn4119(*base.Module, int64, int64) int32
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4136 github.com/goccy/linuxwasm2go/p110.Fn4136
func Fn4136(*base.Module, int64, int64) int32
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p52.Fn4151
func Fn4151(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4212 github.com/goccy/linuxwasm2go/p99.Fn4212
func Fn4212(*base.Module, int64) int32
//go:linkname Fn4311 github.com/goccy/linuxwasm2go/p110.Fn4311
func Fn4311(*base.Module, int64, int64, int64)
//go:linkname Fn4323 github.com/goccy/linuxwasm2go/p112.Fn4323
func Fn4323(*base.Module, int64, int64, int64)
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4342 github.com/goccy/linuxwasm2go/p72.Fn4342
func Fn4342(*base.Module, int64, int64, int64) int32
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p111.Fn4424
func Fn4424(*base.Module, int64, int32) int32
//go:linkname Fn4594 github.com/goccy/linuxwasm2go/p74.Fn4594
func Fn4594(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p87.Fn4595
func Fn4595(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn4625 github.com/goccy/linuxwasm2go/p70.Fn4625
func Fn4625(*base.Module, int64, int64, int64) int32
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p94.Fn5594
func Fn5594(*base.Module, int64, int64, int32) int32
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p103.Fn5617
func Fn5617(*base.Module, int64) int32
//go:linkname Fn5620 github.com/goccy/linuxwasm2go/p91.Fn5620
func Fn5620(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5704 github.com/goccy/linuxwasm2go/p3.Fn5704
func Fn5704(*base.Module, int64, int64, int64, int32, int64, int32, int64, int32, int32, int32, int32) int64
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p3.Fn5734
func Fn5734(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5871 github.com/goccy/linuxwasm2go/p102.Fn5871
func Fn5871(*base.Module, int64, int64, int64) int32
//go:linkname Fn5878 github.com/goccy/linuxwasm2go/p39.Fn5878
func Fn5878(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5885 github.com/goccy/linuxwasm2go/p48.Fn5885
func Fn5885(*base.Module, int64) int32
//go:linkname Fn5887 github.com/goccy/linuxwasm2go/p76.Fn5887
func Fn5887(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5890 github.com/goccy/linuxwasm2go/p24.Fn5890
func Fn5890(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5893 github.com/goccy/linuxwasm2go/p91.Fn5893
func Fn5893(*base.Module, int64, int64, int64) int32
//go:linkname Fn5905 github.com/goccy/linuxwasm2go/p74.Fn5905
func Fn5905(*base.Module, int64, int64, int32) int32
//go:linkname Fn5955 github.com/goccy/linuxwasm2go/p74.Fn5955
func Fn5955(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn5961 github.com/goccy/linuxwasm2go/p87.Fn5961
func Fn5961(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6062 github.com/goccy/linuxwasm2go/p92.Fn6062
func Fn6062(*base.Module, int64, int32, int64)
//go:linkname Fn6063 github.com/goccy/linuxwasm2go/p84.Fn6063
func Fn6063(*base.Module, int64, int64, int64)
//go:linkname Fn6077 github.com/goccy/linuxwasm2go/p54.Fn6077
func Fn6077(*base.Module, int64, int64) int32
//go:linkname Fn6097 github.com/goccy/linuxwasm2go/p92.Fn6097
func Fn6097(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6100 github.com/goccy/linuxwasm2go/p78.Fn6100
func Fn6100(*base.Module, int64) int32
//go:linkname Fn6133 github.com/goccy/linuxwasm2go/p106.Fn6133
func Fn6133(*base.Module, int64) int32
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p97.Fn6551
func Fn6551(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p47.Fn6879
func Fn6879(*base.Module, int64) int32
//go:linkname Fn6899 github.com/goccy/linuxwasm2go/p114.Fn6899
func Fn6899(*base.Module, int64) int64
//go:linkname Fn6960 github.com/goccy/linuxwasm2go/p104.Fn6960
func Fn6960(*base.Module, int64, int64, int64) int32
//go:linkname Fn6997 github.com/goccy/linuxwasm2go/p79.Fn6997
func Fn6997(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn7040 github.com/goccy/linuxwasm2go/p101.Fn7040
func Fn7040(*base.Module, int64, int64, int32) int64
//go:linkname Fn7043 github.com/goccy/linuxwasm2go/p76.Fn7043
func Fn7043(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn7044 github.com/goccy/linuxwasm2go/p46.Fn7044
func Fn7044(*base.Module, int64, int64) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7541 github.com/goccy/linuxwasm2go/p111.Fn7541
func Fn7541(*base.Module, int64) int32
//go:linkname Fn7543 github.com/goccy/linuxwasm2go/p112.Fn7543
func Fn7543(*base.Module, int64, int64) int32
//go:linkname Fn7547 github.com/goccy/linuxwasm2go/p112.Fn7547
func Fn7547(*base.Module, int64, int64) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7552 github.com/goccy/linuxwasm2go/p112.Fn7552
func Fn7552(*base.Module, int64, int32, int64) int32
//go:linkname Fn7761 github.com/goccy/linuxwasm2go/p101.Fn7761
func Fn7761(*base.Module, int64, int32) int64
//go:linkname Fn7765 github.com/goccy/linuxwasm2go/p115.Fn7765
func Fn7765(*base.Module, int64)
//go:linkname Fn7828 github.com/goccy/linuxwasm2go/p84.Fn7828
func Fn7828(*base.Module, int64)
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p77.Fn7830
func Fn7830(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn7959 github.com/goccy/linuxwasm2go/p41.Fn7959
func Fn7959(*base.Module, int64) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p100.Fn7988
func Fn7988(*base.Module, int64, int32)
//go:linkname Fn7990 github.com/goccy/linuxwasm2go/p108.Fn7990
func Fn7990(*base.Module, int64)
//go:linkname Fn8019 github.com/goccy/linuxwasm2go/p86.Fn8019
func Fn8019(*base.Module, int64, int64, int32)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p60.Fn8020
func Fn8020(*base.Module, int64, int32, int32) int64
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p90.Fn8022
func Fn8022(*base.Module, int64)
//go:linkname Fn8025 github.com/goccy/linuxwasm2go/p78.Fn8025
func Fn8025(*base.Module, int64)
//go:linkname Fn8027 github.com/goccy/linuxwasm2go/p80.Fn8027
func Fn8027(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8041 github.com/goccy/linuxwasm2go/p58.Fn8041
func Fn8041(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn8055 github.com/goccy/linuxwasm2go/p104.Fn8055
func Fn8055(*base.Module, int64)
//go:linkname Fn8059 github.com/goccy/linuxwasm2go/p114.Fn8059
func Fn8059(*base.Module, int64)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p112.Fn8211
func Fn8211(*base.Module, int64) int32
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8281 github.com/goccy/linuxwasm2go/p101.Fn8281
func Fn8281(*base.Module, int64, int64, int32) int32
//go:linkname Fn8285 github.com/goccy/linuxwasm2go/p99.Fn8285
func Fn8285(*base.Module, int64, int64)
//go:linkname Fn8286 github.com/goccy/linuxwasm2go/p112.Fn8286
func Fn8286(*base.Module, int64) int32
//go:linkname Fn8287 github.com/goccy/linuxwasm2go/p100.Fn8287
func Fn8287(*base.Module, int64)
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p105.Fn8292
func Fn8292(*base.Module, int64, int32) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8341 github.com/goccy/linuxwasm2go/p103.Fn8341
func Fn8341(*base.Module, int64, int64, int64) int64
//go:linkname Fn8359 github.com/goccy/linuxwasm2go/p86.Fn8359
func Fn8359(*base.Module, int32, int64, int64) int32
//go:linkname Fn8442 github.com/goccy/linuxwasm2go/p44.Fn8442
func Fn8442(*base.Module, int64, int64) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8464 github.com/goccy/linuxwasm2go/p111.Fn8464
func Fn8464(*base.Module, int64, int64, int32)
//go:linkname Fn8490 github.com/goccy/linuxwasm2go/p88.Fn8490
func Fn8490(*base.Module, int64)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn9566 github.com/goccy/linuxwasm2go/p100.Fn9566
func Fn9566(*base.Module, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn10313 github.com/goccy/linuxwasm2go/p82.Fn10313
func Fn10313(*base.Module, int64)
//go:linkname Fn10393 github.com/goccy/linuxwasm2go/p63.Fn10393
func Fn10393(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn10394 github.com/goccy/linuxwasm2go/p100.Fn10394
func Fn10394(*base.Module, int64, int64, int64, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11499 github.com/goccy/linuxwasm2go/p112.Fn11499
func Fn11499(*base.Module, int64, int64, int64)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11813 github.com/goccy/linuxwasm2go/p96.Fn11813
func Fn11813(*base.Module, int64, int32, int32) int32
//go:linkname Fn11815 github.com/goccy/linuxwasm2go/p94.Fn11815
func Fn11815(*base.Module, int64, int32, int32) int32
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11876 github.com/goccy/linuxwasm2go/p97.Fn11876
func Fn11876(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn11877 github.com/goccy/linuxwasm2go/p87.Fn11877
func Fn11877(*base.Module, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p103.Fn11882
func Fn11882(*base.Module, int64)
//go:linkname Fn11892 github.com/goccy/linuxwasm2go/p113.Fn11892
func Fn11892(*base.Module, int64)
//go:linkname Fn11893 github.com/goccy/linuxwasm2go/p100.Fn11893
func Fn11893(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn12053 github.com/goccy/linuxwasm2go/p49.Fn12053
func Fn12053(*base.Module, int64, int64) int64
//go:linkname Fn12995 github.com/goccy/linuxwasm2go/p86.Fn12995
func Fn12995(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn12996 github.com/goccy/linuxwasm2go/p72.Fn12996
func Fn12996(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn13489 github.com/goccy/linuxwasm2go/p45.Fn13489
func Fn13489(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13517 github.com/goccy/linuxwasm2go/p94.Fn13517
func Fn13517(*base.Module, int64, int32) int32
//go:linkname Fn13689 github.com/goccy/linuxwasm2go/p114.Fn13689
func Fn13689(*base.Module, int64)
//go:linkname Fn13696 github.com/goccy/linuxwasm2go/p88.Fn13696
func Fn13696(*base.Module, int64) int32
//go:linkname Fn13697 github.com/goccy/linuxwasm2go/p18.Fn13697
func Fn13697(*base.Module, int64, int32, int32, int32, int32) int32
//go:linkname Fn13698 github.com/goccy/linuxwasm2go/p114.Fn13698
func Fn13698(*base.Module, int64)
//go:linkname Fn13716 github.com/goccy/linuxwasm2go/p25.Fn13716
func Fn13716(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13719 github.com/goccy/linuxwasm2go/p61.Fn13719
func Fn13719(*base.Module, int64) int32
//go:linkname Fn13945 github.com/goccy/linuxwasm2go/p114.Fn13945
func Fn13945(*base.Module, int64, int32) int64
//go:linkname Fn14032 github.com/goccy/linuxwasm2go/p78.Fn14032
func Fn14032(*base.Module, int64, int32)
//go:linkname Fn14043 github.com/goccy/linuxwasm2go/p93.Fn14043
func Fn14043(*base.Module, int64, int64, int32) int32
//go:linkname Fn14044 github.com/goccy/linuxwasm2go/p103.Fn14044
func Fn14044(*base.Module, int64, int64) int64
//go:linkname Fn14047 github.com/goccy/linuxwasm2go/p66.Fn14047
func Fn14047(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p53.Fn14048
func Fn14048(*base.Module, int32, int32, int64, int64, int32) int32
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p69.Fn14051
func Fn14051(*base.Module, int64, int64, int32) int32
//go:linkname Fn14069 github.com/goccy/linuxwasm2go/p113.Fn14069
func Fn14069(*base.Module, int64, int32) int64
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14378 github.com/goccy/linuxwasm2go/p33.Fn14378
func Fn14378(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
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
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15928 github.com/goccy/linuxwasm2go/p113.Fn15928
func Fn15928(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p93.Fn15933
func Fn15933(*base.Module, int64)
