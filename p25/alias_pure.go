//go:build !(linux || darwin) || !arm64 && !amd64

package p25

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
//go:linkname Fn214 github.com/goccy/linuxwasm2go/p114.Fn214
func Fn214(*base.Module, int64, int64) int64
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p87.Fn261
func Fn261(*base.Module, int64, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p108.Fn1226
func Fn1226(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1321 github.com/goccy/linuxwasm2go/p115.Fn1321
func Fn1321(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p110.Fn1364
func Fn1364(*base.Module, int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p110.Fn1365
func Fn1365(*base.Module, int64) int64
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p110.Fn1366
func Fn1366(*base.Module, int64)
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p109.Fn1367
func Fn1367(*base.Module, int64)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1369 github.com/goccy/linuxwasm2go/p114.Fn1369
func Fn1369(*base.Module, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1507 github.com/goccy/linuxwasm2go/p59.Fn1507
func Fn1507(*base.Module, int32, int64)
//go:linkname Fn1510 github.com/goccy/linuxwasm2go/p33.Fn1510
func Fn1510(*base.Module, int32, int64, int64) int32
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1666 github.com/goccy/linuxwasm2go/p72.Fn1666
func Fn1666(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn1684 github.com/goccy/linuxwasm2go/p81.Fn1684
func Fn1684(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1697 github.com/goccy/linuxwasm2go/p111.Fn1697
func Fn1697(*base.Module, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1748 github.com/goccy/linuxwasm2go/p112.Fn1748
func Fn1748(*base.Module, int64)
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p85.Fn1862
func Fn1862(*base.Module, int64, int32, int64)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2525 github.com/goccy/linuxwasm2go/p84.Fn2525
func Fn2525(*base.Module, int64, int32) int64
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p111.Fn2570
func Fn2570(*base.Module, int64) int32
//go:linkname Fn2571 github.com/goccy/linuxwasm2go/p108.Fn2571
func Fn2571(*base.Module, int64)
//go:linkname Fn2586 github.com/goccy/linuxwasm2go/p114.Fn2586
func Fn2586(*base.Module, int64)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p72.Fn2601
func Fn2601(*base.Module, int64)
//go:linkname Fn2782 github.com/goccy/linuxwasm2go/p104.Fn2782
func Fn2782(*base.Module, int64, int32, int64)
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p52.Fn2969
func Fn2969(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p79.Fn2971
func Fn2971(*base.Module, int64, int64) int32
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p79.Fn2972
func Fn2972(*base.Module, int64, int64) int32
//go:linkname Fn2990 github.com/goccy/linuxwasm2go/p33.Fn2990
func Fn2990(*base.Module, int64) int32
//go:linkname Fn2992 github.com/goccy/linuxwasm2go/p30.Fn2992
func Fn2992(*base.Module, int64) int32
//go:linkname Fn3009 github.com/goccy/linuxwasm2go/p100.Fn3009
func Fn3009(*base.Module, int64)
//go:linkname Fn3010 github.com/goccy/linuxwasm2go/p109.Fn3010
func Fn3010(*base.Module, int64)
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p67.Fn3051
func Fn3051(*base.Module, int64)
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p78.Fn3097
func Fn3097(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3153 github.com/goccy/linuxwasm2go/p65.Fn3153
func Fn3153(*base.Module, int64, int32, int32)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p113.Fn3186
func Fn3186(*base.Module, int32, int32) int64
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p111.Fn3188
func Fn3188(*base.Module, int64, int32)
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
//go:linkname Fn3279 github.com/goccy/linuxwasm2go/p42.Fn3279
func Fn3279(*base.Module, int64, int64, int64)
//go:linkname Fn3370 github.com/goccy/linuxwasm2go/p51.Fn3370
func Fn3370(*base.Module, int64, int64)
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p100.Fn3380
func Fn3380(*base.Module, int64)
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p96.Fn3381
func Fn3381(*base.Module, int64) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p87.Fn3382
func Fn3382(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p104.Fn3383
func Fn3383(*base.Module, int64)
//go:linkname Fn3385 github.com/goccy/linuxwasm2go/p58.Fn3385
func Fn3385(*base.Module, int64, int32, int64) int64
//go:linkname Fn3391 github.com/goccy/linuxwasm2go/p61.Fn3391
func Fn3391(*base.Module, int64, int64) int64
//go:linkname Fn3396 github.com/goccy/linuxwasm2go/p83.Fn3396
func Fn3396(*base.Module, int64) int64
//go:linkname Fn3406 github.com/goccy/linuxwasm2go/p80.Fn3406
func Fn3406(*base.Module, int64, int64, int32, int32)
//go:linkname Fn3412 github.com/goccy/linuxwasm2go/p97.Fn3412
func Fn3412(*base.Module, int64, int32)
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p73.Fn3456
func Fn3456(*base.Module, int64, int64)
//go:linkname Fn3481 github.com/goccy/linuxwasm2go/p84.Fn3481
func Fn3481(*base.Module, int64, int64, int32)
//go:linkname Fn3486 github.com/goccy/linuxwasm2go/p108.Fn3486
func Fn3486(*base.Module, int64, int32, int32)
//go:linkname Fn3522 github.com/goccy/linuxwasm2go/p89.Fn3522
func Fn3522(*base.Module, int64, int32)
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3789 github.com/goccy/linuxwasm2go/p108.Fn3789
func Fn3789(*base.Module, int64, int64, int64) int32
//go:linkname Fn3895 github.com/goccy/linuxwasm2go/p102.Fn3895
func Fn3895(*base.Module, int64, int64, int32) int32
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4089 github.com/goccy/linuxwasm2go/p111.Fn4089
func Fn4089(*base.Module, int64, int32)
//go:linkname Fn4097 github.com/goccy/linuxwasm2go/p108.Fn4097
func Fn4097(*base.Module, int64)
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4104 github.com/goccy/linuxwasm2go/p111.Fn4104
func Fn4104(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4111 github.com/goccy/linuxwasm2go/p101.Fn4111
func Fn4111(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4120 github.com/goccy/linuxwasm2go/p99.Fn4120
func Fn4120(*base.Module, int64, int64)
//go:linkname Fn4142 github.com/goccy/linuxwasm2go/p112.Fn4142
func Fn4142(*base.Module, int64, int64, int64)
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p114.Fn4182
func Fn4182(*base.Module, int32) int64
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p111.Fn4230
func Fn4230(*base.Module, int64) int64
//go:linkname Fn4410 github.com/goccy/linuxwasm2go/p112.Fn4410
func Fn4410(*base.Module, int64, int64)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p78.Fn4458
func Fn4458(*base.Module, int64, int64) int32
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p78.Fn4548
func Fn4548(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p113.Fn4672
func Fn4672(*base.Module, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4736 github.com/goccy/linuxwasm2go/p110.Fn4736
func Fn4736(*base.Module, int64, int64)
//go:linkname Fn4737 github.com/goccy/linuxwasm2go/p93.Fn4737
func Fn4737(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6258 github.com/goccy/linuxwasm2go/p79.Fn6258
func Fn6258(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6275 github.com/goccy/linuxwasm2go/p39.Fn6275
func Fn6275(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6542 github.com/goccy/linuxwasm2go/p80.Fn6542
func Fn6542(*base.Module, int64) int32
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p97.Fn6551
func Fn6551(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6557 github.com/goccy/linuxwasm2go/p82.Fn6557
func Fn6557(*base.Module, int64, int32, int64) int32
//go:linkname Fn6635 github.com/goccy/linuxwasm2go/p67.Fn6635
func Fn6635(*base.Module, int64)
//go:linkname Fn6643 github.com/goccy/linuxwasm2go/p66.Fn6643
func Fn6643(*base.Module, int64) int32
//go:linkname Fn6645 github.com/goccy/linuxwasm2go/p71.Fn6645
func Fn6645(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn7183 github.com/goccy/linuxwasm2go/p68.Fn7183
func Fn7183(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7188 github.com/goccy/linuxwasm2go/p35.Fn7188
func Fn7188(*base.Module, int64, int64) int64
//go:linkname Fn7194 github.com/goccy/linuxwasm2go/p87.Fn7194
func Fn7194(*base.Module, int64, int64, int32) int64
//go:linkname Fn7247 github.com/goccy/linuxwasm2go/p77.Fn7247
func Fn7247(*base.Module, int32) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7753 github.com/goccy/linuxwasm2go/p81.Fn7753
func Fn7753(*base.Module, int64, int32) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8437 github.com/goccy/linuxwasm2go/p71.Fn8437
func Fn8437(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8579 github.com/goccy/linuxwasm2go/p84.Fn8579
func Fn8579(*base.Module, int64, int64, int64)
//go:linkname Fn8580 github.com/goccy/linuxwasm2go/p67.Fn8580
func Fn8580(*base.Module, int64)
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11536 github.com/goccy/linuxwasm2go/p80.Fn11536
func Fn11536(*base.Module, int64, int64)
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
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
//go:linkname Fn11565 github.com/goccy/linuxwasm2go/p58.Fn11565
func Fn11565(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11582 github.com/goccy/linuxwasm2go/p68.Fn11582
func Fn11582(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11620 github.com/goccy/linuxwasm2go/p95.Fn11620
func Fn11620(*base.Module, int64, int64, int32)
//go:linkname Fn11707 github.com/goccy/linuxwasm2go/p111.Fn11707
func Fn11707(*base.Module, int64, int64) int64
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11909 github.com/goccy/linuxwasm2go/p96.Fn11909
func Fn11909(*base.Module, int64) int32
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p77.Fn11912
func Fn11912(*base.Module, int64)
//go:linkname Fn11917 github.com/goccy/linuxwasm2go/p91.Fn11917
func Fn11917(*base.Module, int64, int64, int64) int64
//go:linkname Fn11919 github.com/goccy/linuxwasm2go/p37.Fn11919
func Fn11919(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn11924 github.com/goccy/linuxwasm2go/p79.Fn11924
func Fn11924(*base.Module, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn11925 github.com/goccy/linuxwasm2go/p103.Fn11925
func Fn11925(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11928 github.com/goccy/linuxwasm2go/p114.Fn11928
func Fn11928(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn11929 github.com/goccy/linuxwasm2go/p37.Fn11929
func Fn11929(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn13418 github.com/goccy/linuxwasm2go/p109.Fn13418
func Fn13418(*base.Module, int64, int64) int64
//go:linkname Fn13709 github.com/goccy/linuxwasm2go/p96.Fn13709
func Fn13709(*base.Module, int64, int32, int32) int32
//go:linkname Fn13719 github.com/goccy/linuxwasm2go/p61.Fn13719
func Fn13719(*base.Module, int64) int32
//go:linkname Fn13779 github.com/goccy/linuxwasm2go/p113.Fn13779
func Fn13779(*base.Module, int64, int32)
//go:linkname Fn13947 github.com/goccy/linuxwasm2go/p45.Fn13947
func Fn13947(*base.Module, int64, int32, int64) int32
//go:linkname Fn14068 github.com/goccy/linuxwasm2go/p86.Fn14068
func Fn14068(*base.Module, int64, int32) int64
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p21.Fn14105
func Fn14105(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14113 github.com/goccy/linuxwasm2go/p49.Fn14113
func Fn14113(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p114.Fn14119
func Fn14119(*base.Module, int64)
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15749 github.com/goccy/linuxwasm2go/p46.Fn15749
func Fn15749(*base.Module, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15836 github.com/goccy/linuxwasm2go/p109.Fn15836
func Fn15836(*base.Module, int64, int64) int32
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17014 github.com/goccy/linuxwasm2go/p66.Fn17014
func Fn17014(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17015 github.com/goccy/linuxwasm2go/p65.Fn17015
func Fn17015(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17016 github.com/goccy/linuxwasm2go/p67.Fn17016
func Fn17016(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17017 github.com/goccy/linuxwasm2go/p67.Fn17017
func Fn17017(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17020 github.com/goccy/linuxwasm2go/p67.Fn17020
func Fn17020(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn17021 github.com/goccy/linuxwasm2go/p73.Fn17021
func Fn17021(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn17023 github.com/goccy/linuxwasm2go/p77.Fn17023
func Fn17023(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17057 github.com/goccy/linuxwasm2go/p114.Fn17057
func Fn17057(*base.Module, int64, int64, int64)
