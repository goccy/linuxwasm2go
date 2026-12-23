//go:build !(linux || darwin) || !arm64 && !amd64

package p10

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p94.Fn217
func Fn217(*base.Module, int64, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p90.Fn219
func Fn219(*base.Module, int64)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn260 github.com/goccy/linuxwasm2go/p80.Fn260
func Fn260(*base.Module, int64)
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p76.Fn272
func Fn272(*base.Module, int64)
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn285 github.com/goccy/linuxwasm2go/p41.Fn285
func Fn285(*base.Module, int64, int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p100.Fn286
func Fn286(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn349 github.com/goccy/linuxwasm2go/p39.Fn349
func Fn349(*base.Module, int64)
//go:linkname Fn352 github.com/goccy/linuxwasm2go/p70.Fn352
func Fn352(*base.Module, int64)
//go:linkname Fn428 github.com/goccy/linuxwasm2go/p112.Fn428
func Fn428(*base.Module, int64, int64, int64) int32
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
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
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p110.Fn597
func Fn597(*base.Module, int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p89.Fn781
func Fn781(*base.Module, int64)
//go:linkname Fn784 github.com/goccy/linuxwasm2go/p21.Fn784
func Fn784(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p80.Fn867
func Fn867(*base.Module, int64, int32) int64
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn873 github.com/goccy/linuxwasm2go/p110.Fn873
func Fn873(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1174 github.com/goccy/linuxwasm2go/p24.Fn1174
func Fn1174(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p109.Fn1239
func Fn1239(*base.Module, int64, int64)
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p114.Fn1319
func Fn1319(*base.Module, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p113.Fn1347
func Fn1347(*base.Module, int64) int32
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p114.Fn1349
func Fn1349(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p105.Fn1357
func Fn1357(*base.Module, int64) int32
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p96.Fn1358
func Fn1358(*base.Module, int64, int32, int32)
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
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p100.Fn1394
func Fn1394(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1574 github.com/goccy/linuxwasm2go/p81.Fn1574
func Fn1574(*base.Module, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1723 github.com/goccy/linuxwasm2go/p112.Fn1723
func Fn1723(*base.Module, int64)
//go:linkname Fn1727 github.com/goccy/linuxwasm2go/p111.Fn1727
func Fn1727(*base.Module, int64) int32
//go:linkname Fn1884 github.com/goccy/linuxwasm2go/p113.Fn1884
func Fn1884(*base.Module, int64)
//go:linkname Fn1897 github.com/goccy/linuxwasm2go/p76.Fn1897
func Fn1897(*base.Module, int64)
//go:linkname Fn2018 github.com/goccy/linuxwasm2go/p109.Fn2018
func Fn2018(*base.Module, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p90.Fn2331
func Fn2331(*base.Module, int64, int32) int32
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p112.Fn2348
func Fn2348(*base.Module, int64) int32
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2610 github.com/goccy/linuxwasm2go/p114.Fn2610
func Fn2610(*base.Module)
//go:linkname Fn2742 github.com/goccy/linuxwasm2go/p113.Fn2742
func Fn2742(*base.Module, int64, int32) int64
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2753 github.com/goccy/linuxwasm2go/p105.Fn2753
func Fn2753(*base.Module, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2866 github.com/goccy/linuxwasm2go/p39.Fn2866
func Fn2866(*base.Module, int64)
//go:linkname Fn2870 github.com/goccy/linuxwasm2go/p97.Fn2870
func Fn2870(*base.Module, int64) int64
//go:linkname Fn2874 github.com/goccy/linuxwasm2go/p114.Fn2874
func Fn2874(*base.Module, int64)
//go:linkname Fn2910 github.com/goccy/linuxwasm2go/p99.Fn2910
func Fn2910(*base.Module, int64, int64)
//go:linkname Fn2912 github.com/goccy/linuxwasm2go/p65.Fn2912
func Fn2912(*base.Module, int64, int64)
//go:linkname Fn2917 github.com/goccy/linuxwasm2go/p64.Fn2917
func Fn2917(*base.Module, int64, int64)
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p37.Fn2948
func Fn2948(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn2965 github.com/goccy/linuxwasm2go/p56.Fn2965
func Fn2965(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3026 github.com/goccy/linuxwasm2go/p104.Fn3026
func Fn3026(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p112.Fn3029
func Fn3029(*base.Module, int64, int64, int64) int64
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p67.Fn3051
func Fn3051(*base.Module, int64)
//go:linkname Fn3055 github.com/goccy/linuxwasm2go/p77.Fn3055
func Fn3055(*base.Module, int64, int64, int64, int64, int64, int64, int64) int32
//go:linkname Fn3057 github.com/goccy/linuxwasm2go/p44.Fn3057
func Fn3057(*base.Module, int64) int64
//go:linkname Fn3109 github.com/goccy/linuxwasm2go/p67.Fn3109
func Fn3109(*base.Module, int64, int64, int64)
//go:linkname Fn3113 github.com/goccy/linuxwasm2go/p80.Fn3113
func Fn3113(*base.Module, int64) int32
//go:linkname Fn3119 github.com/goccy/linuxwasm2go/p97.Fn3119
func Fn3119(*base.Module, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3125 github.com/goccy/linuxwasm2go/p88.Fn3125
func Fn3125(*base.Module, int64, int64) int32
//go:linkname Fn3130 github.com/goccy/linuxwasm2go/p57.Fn3130
func Fn3130(*base.Module, int64, int64) int32
//go:linkname Fn3131 github.com/goccy/linuxwasm2go/p105.Fn3131
func Fn3131(*base.Module, int64, int64, int32) int32
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p109.Fn3189
func Fn3189(*base.Module, int64, int32)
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
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p94.Fn3275
func Fn3275(*base.Module, int64) int64
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3697 github.com/goccy/linuxwasm2go/p71.Fn3697
func Fn3697(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p95.Fn3941
func Fn3941(*base.Module, int32, int64, int64) int64
//go:linkname Fn4084 github.com/goccy/linuxwasm2go/p62.Fn4084
func Fn4084(*base.Module, int64) int64
//go:linkname Fn4102 github.com/goccy/linuxwasm2go/p111.Fn4102
func Fn4102(*base.Module) int32
//go:linkname Fn4121 github.com/goccy/linuxwasm2go/p60.Fn4121
func Fn4121(*base.Module, int64, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p58.Fn4169
func Fn4169(*base.Module, int64, int64) int64
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p103.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4228 github.com/goccy/linuxwasm2go/p105.Fn4228
func Fn4228(*base.Module, int64, int32, int64, int64) int64
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4534 github.com/goccy/linuxwasm2go/p105.Fn4534
func Fn4534(*base.Module, int64)
//go:linkname Fn4535 github.com/goccy/linuxwasm2go/p105.Fn4535
func Fn4535(*base.Module, int64)
//go:linkname Fn4969 github.com/goccy/linuxwasm2go/p60.Fn4969
func Fn4969(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5422 github.com/goccy/linuxwasm2go/p111.Fn5422
func Fn5422(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5424 github.com/goccy/linuxwasm2go/p82.Fn5424
func Fn5424(*base.Module, int64) int32
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn7524 github.com/goccy/linuxwasm2go/p87.Fn7524
func Fn7524(*base.Module, int64, int64) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p112.Fn7548
func Fn7548(*base.Module, int64, int32) int32
//go:linkname Fn7701 github.com/goccy/linuxwasm2go/p114.Fn7701
func Fn7701(*base.Module) int64
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p109.Fn8218
func Fn8218(*base.Module, int32, int64, int64) int64
//go:linkname Fn8219 github.com/goccy/linuxwasm2go/p114.Fn8219
func Fn8219(*base.Module, int32, int64, int64) int64
//go:linkname Fn8258 github.com/goccy/linuxwasm2go/p112.Fn8258
func Fn8258(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8363 github.com/goccy/linuxwasm2go/p57.Fn8363
func Fn8363(*base.Module, int64, int64, int64, int32)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8555 github.com/goccy/linuxwasm2go/p113.Fn8555
func Fn8555(*base.Module, int64)
//go:linkname Fn8571 github.com/goccy/linuxwasm2go/p78.Fn8571
func Fn8571(*base.Module, int64) int32
//go:linkname Fn8572 github.com/goccy/linuxwasm2go/p113.Fn8572
func Fn8572(*base.Module, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8922 github.com/goccy/linuxwasm2go/p82.Fn8922
func Fn8922(*base.Module) int64
//go:linkname Fn9005 github.com/goccy/linuxwasm2go/p26.Fn9005
func Fn9005(*base.Module, int64, int64)
//go:linkname Fn9011 github.com/goccy/linuxwasm2go/p106.Fn9011
func Fn9011(*base.Module, int64)
//go:linkname Fn9013 github.com/goccy/linuxwasm2go/p74.Fn9013
func Fn9013(*base.Module, int64) int32
//go:linkname Fn9015 github.com/goccy/linuxwasm2go/p96.Fn9015
func Fn9015(*base.Module, int64) int64
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p112.Fn9024
func Fn9024(*base.Module, int64)
//go:linkname Fn9025 github.com/goccy/linuxwasm2go/p68.Fn9025
func Fn9025(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9040 github.com/goccy/linuxwasm2go/p111.Fn9040
func Fn9040(*base.Module, int64)
//go:linkname Fn9046 github.com/goccy/linuxwasm2go/p73.Fn9046
func Fn9046(*base.Module, int64, int32) int32
//go:linkname Fn9057 github.com/goccy/linuxwasm2go/p114.Fn9057
func Fn9057(*base.Module, int64)
//go:linkname Fn9082 github.com/goccy/linuxwasm2go/p112.Fn9082
func Fn9082(*base.Module, int64)
//go:linkname Fn9158 github.com/goccy/linuxwasm2go/p97.Fn9158
func Fn9158(*base.Module, int64)
//go:linkname Fn9160 github.com/goccy/linuxwasm2go/p114.Fn9160
func Fn9160(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn9163 github.com/goccy/linuxwasm2go/p85.Fn9163
func Fn9163(*base.Module, int64)
//go:linkname Fn9171 github.com/goccy/linuxwasm2go/p68.Fn9171
func Fn9171(*base.Module, int64)
//go:linkname Fn9174 github.com/goccy/linuxwasm2go/p109.Fn9174
func Fn9174(*base.Module, int64, int64, int32) int32
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p110.Fn9176
func Fn9176(*base.Module, int64, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9180 github.com/goccy/linuxwasm2go/p101.Fn9180
func Fn9180(*base.Module, int64, int64, int64)
//go:linkname Fn9219 github.com/goccy/linuxwasm2go/p112.Fn9219
func Fn9219(*base.Module, int64)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9255 github.com/goccy/linuxwasm2go/p89.Fn9255
func Fn9255(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn9257 github.com/goccy/linuxwasm2go/p91.Fn9257
func Fn9257(*base.Module, int64, int64, int64) int32
//go:linkname Fn9453 github.com/goccy/linuxwasm2go/p95.Fn9453
func Fn9453(*base.Module, int64)
//go:linkname Fn9488 github.com/goccy/linuxwasm2go/p51.Fn9488
func Fn9488(*base.Module, int64, int64, int64) int32
//go:linkname Fn9524 github.com/goccy/linuxwasm2go/p45.Fn9524
func Fn9524(*base.Module, int64, int32, int32) int64
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9568 github.com/goccy/linuxwasm2go/p114.Fn9568
func Fn9568(*base.Module, int64) int64
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9750 github.com/goccy/linuxwasm2go/p110.Fn9750
func Fn9750(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn14686 github.com/goccy/linuxwasm2go/p100.Fn14686
func Fn14686(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn14688 github.com/goccy/linuxwasm2go/p100.Fn14688
func Fn14688(*base.Module, int64, int64, int32) int64
//go:linkname Fn14739 github.com/goccy/linuxwasm2go/p109.Fn14739
func Fn14739(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn15008 github.com/goccy/linuxwasm2go/p91.Fn15008
func Fn15008(*base.Module, int64, int32)
//go:linkname Fn15249 github.com/goccy/linuxwasm2go/p29.Fn15249
func Fn15249(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15326 github.com/goccy/linuxwasm2go/p72.Fn15326
func Fn15326(*base.Module, int64, int64) int32
//go:linkname Fn15328 github.com/goccy/linuxwasm2go/p42.Fn15328
func Fn15328(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15330 github.com/goccy/linuxwasm2go/p58.Fn15330
func Fn15330(*base.Module, int64, int32) int32
//go:linkname Fn15331 github.com/goccy/linuxwasm2go/p76.Fn15331
func Fn15331(*base.Module, int64)
//go:linkname Fn15333 github.com/goccy/linuxwasm2go/p65.Fn15333
func Fn15333(*base.Module, int64)
//go:linkname Fn15339 github.com/goccy/linuxwasm2go/p80.Fn15339
func Fn15339(*base.Module, int64, int64, int64, int32)
//go:linkname Fn15349 github.com/goccy/linuxwasm2go/p32.Fn15349
func Fn15349(*base.Module, int64)
//go:linkname Fn15350 github.com/goccy/linuxwasm2go/p75.Fn15350
func Fn15350(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15356 github.com/goccy/linuxwasm2go/p73.Fn15356
func Fn15356(*base.Module, int64) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p112.Fn15362
func Fn15362(*base.Module, int64, int64)
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15419 github.com/goccy/linuxwasm2go/p104.Fn15419
func Fn15419(*base.Module, int64, int64) int32
//go:linkname Fn15484 github.com/goccy/linuxwasm2go/p72.Fn15484
func Fn15484(*base.Module, int64, int64) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15782 github.com/goccy/linuxwasm2go/p86.Fn15782
func Fn15782(*base.Module, int64) int64
//go:linkname Fn15799 github.com/goccy/linuxwasm2go/p70.Fn15799
func Fn15799(*base.Module, int64, int64)
//go:linkname Fn15800 github.com/goccy/linuxwasm2go/p29.Fn15800
func Fn15800(*base.Module, int64, int64) int32
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p112.Fn15803
func Fn15803(*base.Module, int64, int64) int64
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p89.Fn15804
func Fn15804(*base.Module, int64, int64, int64) int32
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p43.Fn15805
func Fn15805(*base.Module, int64, int64, int32) int64
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15875 github.com/goccy/linuxwasm2go/p111.Fn15875
func Fn15875(*base.Module, int64, int64) int32
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15924 github.com/goccy/linuxwasm2go/p87.Fn15924
func Fn15924(*base.Module, int64, int32) int32
//go:linkname Fn15925 github.com/goccy/linuxwasm2go/p86.Fn15925
func Fn15925(*base.Module, int64, int64, int64) int64
