//go:build !(linux || darwin) || !arm64 && !amd64

package p32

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
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn423 github.com/goccy/linuxwasm2go/p108.Fn423
func Fn423(*base.Module, int64, int32) int32
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p112.Fn427
func Fn427(*base.Module, int64, int64, int32) int32
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
//go:linkname Fn571 github.com/goccy/linuxwasm2go/p107.Fn571
func Fn571(*base.Module, int32, int64, int64, int64)
//go:linkname Fn572 github.com/goccy/linuxwasm2go/p87.Fn572
func Fn572(*base.Module, int32, int64, int64, int64)
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn591 github.com/goccy/linuxwasm2go/p112.Fn591
func Fn591(*base.Module, int64)
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p115.Fn596
func Fn596(*base.Module, int64) int32
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn690 github.com/goccy/linuxwasm2go/p111.Fn690
func Fn690(*base.Module, int32) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn827 github.com/goccy/linuxwasm2go/p68.Fn827
func Fn827(*base.Module, int64) int32
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p92.Fn1207
func Fn1207(*base.Module, int64)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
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
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p107.Fn1340
func Fn1340(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1378 github.com/goccy/linuxwasm2go/p114.Fn1378
func Fn1378(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1556 github.com/goccy/linuxwasm2go/p114.Fn1556
func Fn1556(*base.Module) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1595 github.com/goccy/linuxwasm2go/p54.Fn1595
func Fn1595(*base.Module)
//go:linkname Fn1596 github.com/goccy/linuxwasm2go/p78.Fn1596
func Fn1596(*base.Module)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p105.Fn1597
func Fn1597(*base.Module, int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p110.Fn2099
func Fn2099(*base.Module, int64, int64) int64
//go:linkname Fn2273 github.com/goccy/linuxwasm2go/p81.Fn2273
func Fn2273(*base.Module, int64)
//go:linkname Fn2276 github.com/goccy/linuxwasm2go/p74.Fn2276
func Fn2276(*base.Module, int64, int64) int32
//go:linkname Fn2281 github.com/goccy/linuxwasm2go/p21.Fn2281
func Fn2281(*base.Module, int64, int64, int32)
//go:linkname Fn2282 github.com/goccy/linuxwasm2go/p67.Fn2282
func Fn2282(*base.Module)
//go:linkname Fn2300 github.com/goccy/linuxwasm2go/p21.Fn2300
func Fn2300(*base.Module, int64, int64)
//go:linkname Fn2301 github.com/goccy/linuxwasm2go/p94.Fn2301
func Fn2301(*base.Module, int64, int64, int64) int32
//go:linkname Fn2302 github.com/goccy/linuxwasm2go/p21.Fn2302
func Fn2302(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn2309 github.com/goccy/linuxwasm2go/p89.Fn2309
func Fn2309(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn2310 github.com/goccy/linuxwasm2go/p21.Fn2310
func Fn2310(*base.Module, int64, int64, int64, int64)
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p109.Fn2400
func Fn2400(*base.Module, int64)
//go:linkname Fn2478 github.com/goccy/linuxwasm2go/p114.Fn2478
func Fn2478(*base.Module, int64, int32)
//go:linkname Fn2479 github.com/goccy/linuxwasm2go/p68.Fn2479
func Fn2479(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p63.Fn2487
func Fn2487(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p109.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2756 github.com/goccy/linuxwasm2go/p112.Fn2756
func Fn2756(*base.Module, int64) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p109.Fn3184
func Fn3184(*base.Module, int32, int32, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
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
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3598 github.com/goccy/linuxwasm2go/p80.Fn3598
func Fn3598(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3599 github.com/goccy/linuxwasm2go/p38.Fn3599
func Fn3599(*base.Module, int64, int64, int32) int64
//go:linkname Fn3601 github.com/goccy/linuxwasm2go/p59.Fn3601
func Fn3601(*base.Module, int64, int64)
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3761 github.com/goccy/linuxwasm2go/p115.Fn3761
func Fn3761(*base.Module, int64, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3895 github.com/goccy/linuxwasm2go/p102.Fn3895
func Fn3895(*base.Module, int64, int64, int32) int32
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p103.Fn4183
func Fn4183(*base.Module, int64, int32, int32) int64
//go:linkname Fn4187 github.com/goccy/linuxwasm2go/p108.Fn4187
func Fn4187(*base.Module, int32) int64
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4451 github.com/goccy/linuxwasm2go/p112.Fn4451
func Fn4451(*base.Module, int32)
//go:linkname Fn4532 github.com/goccy/linuxwasm2go/p114.Fn4532
func Fn4532(*base.Module, int64) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4689 github.com/goccy/linuxwasm2go/p42.Fn4689
func Fn4689(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p74.Fn4730
func Fn4730(*base.Module, int64, int32, int64, int32)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p34.Fn4731
func Fn4731(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn4914 github.com/goccy/linuxwasm2go/p84.Fn4914
func Fn4914(*base.Module, int64)
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p98.Fn4921
func Fn4921(*base.Module, int64)
//go:linkname Fn4933 github.com/goccy/linuxwasm2go/p52.Fn4933
func Fn4933(*base.Module, int64, int64) int32
//go:linkname Fn4935 github.com/goccy/linuxwasm2go/p94.Fn4935
func Fn4935(*base.Module, int64, int64)
//go:linkname Fn5040 github.com/goccy/linuxwasm2go/p102.Fn5040
func Fn5040(*base.Module, int64, int64, int64)
//go:linkname Fn5046 github.com/goccy/linuxwasm2go/p102.Fn5046
func Fn5046(*base.Module, int64, int64, int32) int64
//go:linkname Fn5047 github.com/goccy/linuxwasm2go/p82.Fn5047
func Fn5047(*base.Module, int64, int64, int64, int64, int64, int64)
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
//go:linkname Fn5443 github.com/goccy/linuxwasm2go/p66.Fn5443
func Fn5443(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn7406 github.com/goccy/linuxwasm2go/p106.Fn7406
func Fn7406(*base.Module, int64, int64)
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p49.Fn7411
func Fn7411(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7412 github.com/goccy/linuxwasm2go/p101.Fn7412
func Fn7412(*base.Module, int64, int64) int32
//go:linkname Fn7413 github.com/goccy/linuxwasm2go/p91.Fn7413
func Fn7413(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7416 github.com/goccy/linuxwasm2go/p106.Fn7416
func Fn7416(*base.Module, int64)
//go:linkname Fn7434 github.com/goccy/linuxwasm2go/p51.Fn7434
func Fn7434(*base.Module, int64, int64) int32
//go:linkname Fn7437 github.com/goccy/linuxwasm2go/p24.Fn7437
func Fn7437(*base.Module, int64, int64, int64) int32
//go:linkname Fn7441 github.com/goccy/linuxwasm2go/p81.Fn7441
func Fn7441(*base.Module, int64, int64) int32
//go:linkname Fn7455 github.com/goccy/linuxwasm2go/p86.Fn7455
func Fn7455(*base.Module, int64, int64, int32) int32
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p111.Fn7456
func Fn7456(*base.Module, int64) int32
//go:linkname Fn7457 github.com/goccy/linuxwasm2go/p77.Fn7457
func Fn7457(*base.Module, int64, int64) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p77.Fn7459
func Fn7459(*base.Module, int64) int64
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p40.Fn7462
func Fn7462(*base.Module, int32, int64, int32) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7550 github.com/goccy/linuxwasm2go/p111.Fn7550
func Fn7550(*base.Module, int64)
//go:linkname Fn7551 github.com/goccy/linuxwasm2go/p111.Fn7551
func Fn7551(*base.Module, int64)
//go:linkname Fn7594 github.com/goccy/linuxwasm2go/p112.Fn7594
func Fn7594(*base.Module, int64, int64)
//go:linkname Fn7620 github.com/goccy/linuxwasm2go/p66.Fn7620
func Fn7620(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7623 github.com/goccy/linuxwasm2go/p111.Fn7623
func Fn7623(*base.Module, int64)
//go:linkname Fn7734 github.com/goccy/linuxwasm2go/p9.Fn7734
func Fn7734(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn7736 github.com/goccy/linuxwasm2go/p46.Fn7736
func Fn7736(*base.Module, int64, int64) int32
//go:linkname Fn7775 github.com/goccy/linuxwasm2go/p89.Fn7775
func Fn7775(*base.Module, int32)
//go:linkname Fn7823 github.com/goccy/linuxwasm2go/p81.Fn7823
func Fn7823(*base.Module, int64)
//go:linkname Fn7845 github.com/goccy/linuxwasm2go/p39.Fn7845
func Fn7845(*base.Module, int64, int64) int32
//go:linkname Fn7855 github.com/goccy/linuxwasm2go/p114.Fn7855
func Fn7855(*base.Module, int32, int64)
//go:linkname Fn7857 github.com/goccy/linuxwasm2go/p112.Fn7857
func Fn7857(*base.Module, int32) int32
//go:linkname Fn7871 github.com/goccy/linuxwasm2go/p87.Fn7871
func Fn7871(*base.Module, int64)
//go:linkname Fn8060 github.com/goccy/linuxwasm2go/p100.Fn8060
func Fn8060(*base.Module, int64)
//go:linkname Fn8081 github.com/goccy/linuxwasm2go/p103.Fn8081
func Fn8081(*base.Module, int64) int32
//go:linkname Fn8144 github.com/goccy/linuxwasm2go/p111.Fn8144
func Fn8144(*base.Module, int64)
//go:linkname Fn8217 github.com/goccy/linuxwasm2go/p55.Fn8217
func Fn8217(*base.Module, int64)
//go:linkname Fn8223 github.com/goccy/linuxwasm2go/p107.Fn8223
func Fn8223(*base.Module, int64, int32, int32)
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p82.Fn8256
func Fn8256(*base.Module, int64, int64)
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8273 github.com/goccy/linuxwasm2go/p101.Fn8273
func Fn8273(*base.Module, int64, int64) int64
//go:linkname Fn8283 github.com/goccy/linuxwasm2go/p71.Fn8283
func Fn8283(*base.Module, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p103.Fn8315
func Fn8315(*base.Module, int64, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8318 github.com/goccy/linuxwasm2go/p111.Fn8318
func Fn8318(*base.Module, int64, int64, int64) int64
//go:linkname Fn8328 github.com/goccy/linuxwasm2go/p60.Fn8328
func Fn8328(*base.Module, int64, int64, int32) int32
//go:linkname Fn8369 github.com/goccy/linuxwasm2go/p53.Fn8369
func Fn8369(*base.Module, int64, int64)
//go:linkname Fn8385 github.com/goccy/linuxwasm2go/p111.Fn8385
func Fn8385(*base.Module, int64)
//go:linkname Fn8386 github.com/goccy/linuxwasm2go/p111.Fn8386
func Fn8386(*base.Module, int64, int64)
//go:linkname Fn8390 github.com/goccy/linuxwasm2go/p65.Fn8390
func Fn8390(*base.Module, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8451 github.com/goccy/linuxwasm2go/p99.Fn8451
func Fn8451(*base.Module, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8479 github.com/goccy/linuxwasm2go/p94.Fn8479
func Fn8479(*base.Module, int64, int64) int64
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn8923 github.com/goccy/linuxwasm2go/p112.Fn8923
func Fn8923(*base.Module, int32) int32
//go:linkname Fn9566 github.com/goccy/linuxwasm2go/p100.Fn9566
func Fn9566(*base.Module, int64)
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9592 github.com/goccy/linuxwasm2go/p75.Fn9592
func Fn9592(*base.Module, int64, int64) int64
//go:linkname Fn9598 github.com/goccy/linuxwasm2go/p114.Fn9598
func Fn9598(*base.Module, int64)
//go:linkname Fn9600 github.com/goccy/linuxwasm2go/p109.Fn9600
func Fn9600(*base.Module, int64) int64
//go:linkname Fn9602 github.com/goccy/linuxwasm2go/p113.Fn9602
func Fn9602(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn9609 github.com/goccy/linuxwasm2go/p104.Fn9609
func Fn9609(*base.Module, int64, int64, int64)
//go:linkname Fn9704 github.com/goccy/linuxwasm2go/p107.Fn9704
func Fn9704(*base.Module, int64) int64
//go:linkname Fn11104 github.com/goccy/linuxwasm2go/p83.Fn11104
func Fn11104(*base.Module, int64)
//go:linkname Fn11107 github.com/goccy/linuxwasm2go/p76.Fn11107
func Fn11107(*base.Module, int64, int64, int64)
//go:linkname Fn11182 github.com/goccy/linuxwasm2go/p82.Fn11182
func Fn11182(*base.Module, int64, int32, int32) int32
//go:linkname Fn11183 github.com/goccy/linuxwasm2go/p87.Fn11183
func Fn11183(*base.Module, int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p108.Fn11456
func Fn11456(*base.Module, int64)
//go:linkname Fn11482 github.com/goccy/linuxwasm2go/p78.Fn11482
func Fn11482(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn11491 github.com/goccy/linuxwasm2go/p114.Fn11491
func Fn11491(*base.Module, int64, int32)
//go:linkname Fn11506 github.com/goccy/linuxwasm2go/p109.Fn11506
func Fn11506(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11539 github.com/goccy/linuxwasm2go/p101.Fn11539
func Fn11539(*base.Module, int64, int32, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11560 github.com/goccy/linuxwasm2go/p52.Fn11560
func Fn11560(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11565 github.com/goccy/linuxwasm2go/p58.Fn11565
func Fn11565(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn11567 github.com/goccy/linuxwasm2go/p108.Fn11567
func Fn11567(*base.Module, int64) int32
//go:linkname Fn11593 github.com/goccy/linuxwasm2go/p45.Fn11593
func Fn11593(*base.Module, int64, int64, int32) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p86.Fn11603
func Fn11603(*base.Module, int64, int64) int32
//go:linkname Fn11655 github.com/goccy/linuxwasm2go/p108.Fn11655
func Fn11655(*base.Module, int64, int32) int64
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11664 github.com/goccy/linuxwasm2go/p106.Fn11664
func Fn11664(*base.Module, int32) int64
//go:linkname Fn11665 github.com/goccy/linuxwasm2go/p106.Fn11665
func Fn11665(*base.Module, int32) int64
//go:linkname Fn11720 github.com/goccy/linuxwasm2go/p50.Fn11720
func Fn11720(*base.Module, int64, int64) int32
//go:linkname Fn11723 github.com/goccy/linuxwasm2go/p83.Fn11723
func Fn11723(*base.Module, int64, int64, int64)
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p102.Fn11784
func Fn11784(*base.Module, int64)
//go:linkname Fn11814 github.com/goccy/linuxwasm2go/p76.Fn11814
func Fn11814(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn11817 github.com/goccy/linuxwasm2go/p59.Fn11817
func Fn11817(*base.Module, int64, int32, int64) int32
//go:linkname Fn11818 github.com/goccy/linuxwasm2go/p112.Fn11818
func Fn11818(*base.Module, int64, int32, int64) int32
//go:linkname Fn11819 github.com/goccy/linuxwasm2go/p79.Fn11819
func Fn11819(*base.Module, int64, int32, int64) int32
//go:linkname Fn11821 github.com/goccy/linuxwasm2go/p83.Fn11821
func Fn11821(*base.Module, int64, int64) int32
//go:linkname Fn11824 github.com/goccy/linuxwasm2go/p84.Fn11824
func Fn11824(*base.Module, int64, int64, int64) int32
//go:linkname Fn11834 github.com/goccy/linuxwasm2go/p36.Fn11834
func Fn11834(*base.Module, int64) int32
//go:linkname Fn11838 github.com/goccy/linuxwasm2go/p29.Fn11838
func Fn11838(*base.Module, int64, int32, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11841 github.com/goccy/linuxwasm2go/p65.Fn11841
func Fn11841(*base.Module, int64)
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p103.Fn11882
func Fn11882(*base.Module, int64)
//go:linkname Fn11890 github.com/goccy/linuxwasm2go/p55.Fn11890
func Fn11890(*base.Module, int64)
//go:linkname Fn11893 github.com/goccy/linuxwasm2go/p100.Fn11893
func Fn11893(*base.Module, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11982 github.com/goccy/linuxwasm2go/p58.Fn11982
func Fn11982(*base.Module, int64, int64, int32, int64, int64, int64) int64
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p20.Fn12001
func Fn12001(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn12028 github.com/goccy/linuxwasm2go/p95.Fn12028
func Fn12028(*base.Module, int64, int32, int64) int32
//go:linkname Fn12032 github.com/goccy/linuxwasm2go/p114.Fn12032
func Fn12032(*base.Module) int32
//go:linkname Fn12570 github.com/goccy/linuxwasm2go/p113.Fn12570
func Fn12570(*base.Module, int64, int64, int32) int32
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p89.Fn12671
func Fn12671(*base.Module, int64, int32, int64)
//go:linkname Fn12679 github.com/goccy/linuxwasm2go/p103.Fn12679
func Fn12679(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13020 github.com/goccy/linuxwasm2go/p76.Fn13020
func Fn13020(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn13021 github.com/goccy/linuxwasm2go/p80.Fn13021
func Fn13021(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13022 github.com/goccy/linuxwasm2go/p81.Fn13022
func Fn13022(*base.Module, int64, int32, int64) int64
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13508 github.com/goccy/linuxwasm2go/p85.Fn13508
func Fn13508(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13509 github.com/goccy/linuxwasm2go/p28.Fn13509
func Fn13509(*base.Module, int64, int64, int64, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn13510 github.com/goccy/linuxwasm2go/p42.Fn13510
func Fn13510(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn13511 github.com/goccy/linuxwasm2go/p103.Fn13511
func Fn13511(*base.Module, int64, int64) int32
//go:linkname Fn13516 github.com/goccy/linuxwasm2go/p78.Fn13516
func Fn13516(*base.Module, int64, int64, int64) int32
//go:linkname Fn13696 github.com/goccy/linuxwasm2go/p88.Fn13696
func Fn13696(*base.Module, int64) int32
//go:linkname Fn13702 github.com/goccy/linuxwasm2go/p47.Fn13702
func Fn13702(*base.Module, int64, int32, int64, int32, int32) int32
//go:linkname Fn13704 github.com/goccy/linuxwasm2go/p91.Fn13704
func Fn13704(*base.Module, int64, int32) int32
//go:linkname Fn13716 github.com/goccy/linuxwasm2go/p25.Fn13716
func Fn13716(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn13852 github.com/goccy/linuxwasm2go/p53.Fn13852
func Fn13852(*base.Module, int64, int64, int64) int32
//go:linkname Fn14686 github.com/goccy/linuxwasm2go/p100.Fn14686
func Fn14686(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn14687 github.com/goccy/linuxwasm2go/p100.Fn14687
func Fn14687(*base.Module, int64, int64) int64
//go:linkname Fn14689 github.com/goccy/linuxwasm2go/p76.Fn14689
func Fn14689(*base.Module, int64, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn14713 github.com/goccy/linuxwasm2go/p112.Fn14713
func Fn14713(*base.Module, int64, int64, int32) int64
//go:linkname Fn14714 github.com/goccy/linuxwasm2go/p112.Fn14714
func Fn14714(*base.Module, int64)
//go:linkname Fn14715 github.com/goccy/linuxwasm2go/p113.Fn14715
func Fn14715(*base.Module, int64, int64)
//go:linkname Fn14717 github.com/goccy/linuxwasm2go/p97.Fn14717
func Fn14717(*base.Module, int64)
//go:linkname Fn14718 github.com/goccy/linuxwasm2go/p111.Fn14718
func Fn14718(*base.Module, int64, int64, int32)
//go:linkname Fn14720 github.com/goccy/linuxwasm2go/p106.Fn14720
func Fn14720(*base.Module, int64, int64, int64)
//go:linkname Fn15004 github.com/goccy/linuxwasm2go/p91.Fn15004
func Fn15004(*base.Module, int64, int64, int32)
//go:linkname Fn15249 github.com/goccy/linuxwasm2go/p29.Fn15249
func Fn15249(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15327 github.com/goccy/linuxwasm2go/p105.Fn15327
func Fn15327(*base.Module, int64, int64, int64) int32
//go:linkname Fn15328 github.com/goccy/linuxwasm2go/p42.Fn15328
func Fn15328(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15333 github.com/goccy/linuxwasm2go/p65.Fn15333
func Fn15333(*base.Module, int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p112.Fn15362
func Fn15362(*base.Module, int64, int64)
//go:linkname Fn15367 github.com/goccy/linuxwasm2go/p80.Fn15367
func Fn15367(*base.Module, int64, int32, int64) int32
//go:linkname Fn15368 github.com/goccy/linuxwasm2go/p109.Fn15368
func Fn15368(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15393 github.com/goccy/linuxwasm2go/p77.Fn15393
func Fn15393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15402 github.com/goccy/linuxwasm2go/p97.Fn15402
func Fn15402(*base.Module, int64, int32, int32) int32
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15411 github.com/goccy/linuxwasm2go/p105.Fn15411
func Fn15411(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15420 github.com/goccy/linuxwasm2go/p103.Fn15420
func Fn15420(*base.Module, int64, int64, int64)
//go:linkname Fn15424 github.com/goccy/linuxwasm2go/p96.Fn15424
func Fn15424(*base.Module, int64, int64) int32
//go:linkname Fn15429 github.com/goccy/linuxwasm2go/p99.Fn15429
func Fn15429(*base.Module, int64, int32) int32
//go:linkname Fn15435 github.com/goccy/linuxwasm2go/p95.Fn15435
func Fn15435(*base.Module, int64, int32) int32
//go:linkname Fn15442 github.com/goccy/linuxwasm2go/p103.Fn15442
func Fn15442(*base.Module, int64, int32, int64) int32
//go:linkname Fn15458 github.com/goccy/linuxwasm2go/p110.Fn15458
func Fn15458(*base.Module, int64)
//go:linkname Fn15471 github.com/goccy/linuxwasm2go/p56.Fn15471
func Fn15471(*base.Module, int64, int64, int32) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p106.Fn15725
func Fn15725(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p109.Fn15737
func Fn15737(*base.Module, int64)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15748 github.com/goccy/linuxwasm2go/p108.Fn15748
func Fn15748(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15749 github.com/goccy/linuxwasm2go/p46.Fn15749
func Fn15749(*base.Module, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15754 github.com/goccy/linuxwasm2go/p87.Fn15754
func Fn15754(*base.Module, int64)
//go:linkname Fn15755 github.com/goccy/linuxwasm2go/p114.Fn15755
func Fn15755(*base.Module, int64)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15769 github.com/goccy/linuxwasm2go/p114.Fn15769
func Fn15769(*base.Module, int64, int32)
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15841 github.com/goccy/linuxwasm2go/p111.Fn15841
func Fn15841(*base.Module, int64) int64
//go:linkname Fn15842 github.com/goccy/linuxwasm2go/p112.Fn15842
func Fn15842(*base.Module, int64) int64
//go:linkname Fn15852 github.com/goccy/linuxwasm2go/p79.Fn15852
func Fn15852(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15865 github.com/goccy/linuxwasm2go/p113.Fn15865
func Fn15865(*base.Module, int64, int64) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15898 github.com/goccy/linuxwasm2go/p41.Fn15898
func Fn15898(*base.Module, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
