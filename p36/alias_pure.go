//go:build !(linux || darwin) || !arm64 && !amd64

package p36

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
//go:linkname Fn253 github.com/goccy/linuxwasm2go/p76.Fn253
func Fn253(*base.Module, int64, int64, int32) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn369 github.com/goccy/linuxwasm2go/p111.Fn369
func Fn369(*base.Module)
//go:linkname Fn434 github.com/goccy/linuxwasm2go/p90.Fn434
func Fn434(*base.Module, int64, int32) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p110.Fn565
func Fn565(*base.Module, int64, int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p112.Fn566
func Fn566(*base.Module, int64, int32, int64)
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
//go:linkname Fn650 github.com/goccy/linuxwasm2go/p83.Fn650
func Fn650(*base.Module, int64, int32, int32) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn798 github.com/goccy/linuxwasm2go/p110.Fn798
func Fn798(*base.Module, int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p111.Fn811
func Fn811(*base.Module, int64, int64, int64) int32
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn944 github.com/goccy/linuxwasm2go/p67.Fn944
func Fn944(*base.Module, int64, int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p92.Fn1207
func Fn1207(*base.Module, int64)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p114.Fn1214
func Fn1214(*base.Module, int64)
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p83.Fn1223
func Fn1223(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p78.Fn1225
func Fn1225(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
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
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p113.Fn1368
func Fn1368(*base.Module, int64, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p109.Fn1700
func Fn1700(*base.Module, int64, int64, int64)
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p111.Fn1716
func Fn1716(*base.Module, int64, int64, int32)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p64.Fn1742
func Fn1742(*base.Module)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p58.Fn1794
func Fn1794(*base.Module, int32)
//go:linkname Fn1795 github.com/goccy/linuxwasm2go/p81.Fn1795
func Fn1795(*base.Module, int64) int32
//go:linkname Fn1803 github.com/goccy/linuxwasm2go/p35.Fn1803
func Fn1803(*base.Module, int32) int32
//go:linkname Fn1808 github.com/goccy/linuxwasm2go/p113.Fn1808
func Fn1808(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p114.Fn1991
func Fn1991(*base.Module) int32
//go:linkname Fn2018 github.com/goccy/linuxwasm2go/p109.Fn2018
func Fn2018(*base.Module, int64)
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p106.Fn2221
func Fn2221(*base.Module, int64)
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p108.Fn2318
func Fn2318(*base.Module, int64)
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p72.Fn2660
func Fn2660(*base.Module, int32) int64
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2845 github.com/goccy/linuxwasm2go/p28.Fn2845
func Fn2845(*base.Module, int64, int64, int32) int64
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p80.Fn3240
func Fn3240(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p45.Fn3242
func Fn3242(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p72.Fn3244
func Fn3244(*base.Module, int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p76.Fn3251
func Fn3251(*base.Module, int64, int32) int64
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p71.Fn3256
func Fn3256(*base.Module, int64, int32, int32) int64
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
//go:linkname Fn3292 github.com/goccy/linuxwasm2go/p40.Fn3292
func Fn3292(*base.Module, int64, int64) int32
//go:linkname Fn3293 github.com/goccy/linuxwasm2go/p55.Fn3293
func Fn3293(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn3294 github.com/goccy/linuxwasm2go/p63.Fn3294
func Fn3294(*base.Module, int64, int64, int64)
//go:linkname Fn3295 github.com/goccy/linuxwasm2go/p74.Fn3295
func Fn3295(*base.Module, int64) int32
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3671 github.com/goccy/linuxwasm2go/p102.Fn3671
func Fn3671(*base.Module, int64, int64) int32
//go:linkname Fn3672 github.com/goccy/linuxwasm2go/p109.Fn3672
func Fn3672(*base.Module, int64, int32, int64) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p81.Fn3732
func Fn3732(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p76.Fn4173
func Fn4173(*base.Module, int32, int32, int32) int32
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p114.Fn4175
func Fn4175(*base.Module, int32) int32
//go:linkname Fn4176 github.com/goccy/linuxwasm2go/p106.Fn4176
func Fn4176(*base.Module, int32)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p110.Fn4177
func Fn4177(*base.Module, int32, int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p112.Fn4178
func Fn4178(*base.Module, int32, int64)
//go:linkname Fn4269 github.com/goccy/linuxwasm2go/p106.Fn4269
func Fn4269(*base.Module, int64)
//go:linkname Fn4427 github.com/goccy/linuxwasm2go/p82.Fn4427
func Fn4427(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4512 github.com/goccy/linuxwasm2go/p88.Fn4512
func Fn4512(*base.Module, int64, int64, int32) int64
//go:linkname Fn4602 github.com/goccy/linuxwasm2go/p104.Fn4602
func Fn4602(*base.Module, int64, int32) int64
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4736 github.com/goccy/linuxwasm2go/p110.Fn4736
func Fn4736(*base.Module, int64, int64)
//go:linkname Fn4800 github.com/goccy/linuxwasm2go/p69.Fn4800
func Fn4800(*base.Module, int32, int64) int64
//go:linkname Fn4801 github.com/goccy/linuxwasm2go/p73.Fn4801
func Fn4801(*base.Module, int64, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn6174 github.com/goccy/linuxwasm2go/p58.Fn6174
func Fn6174(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6176 github.com/goccy/linuxwasm2go/p108.Fn6176
func Fn6176(*base.Module, int64)
//go:linkname Fn6180 github.com/goccy/linuxwasm2go/p88.Fn6180
func Fn6180(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn6841 github.com/goccy/linuxwasm2go/p42.Fn6841
func Fn6841(*base.Module, int64, int64, int64) int64
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p105.Fn7392
func Fn7392(*base.Module, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p54.Fn7806
func Fn7806(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7815 github.com/goccy/linuxwasm2go/p73.Fn7815
func Fn7815(*base.Module, int64, int32)
//go:linkname Fn7816 github.com/goccy/linuxwasm2go/p69.Fn7816
func Fn7816(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7823 github.com/goccy/linuxwasm2go/p81.Fn7823
func Fn7823(*base.Module, int64)
//go:linkname Fn7825 github.com/goccy/linuxwasm2go/p75.Fn7825
func Fn7825(*base.Module, int64)
//go:linkname Fn7857 github.com/goccy/linuxwasm2go/p112.Fn7857
func Fn7857(*base.Module, int32) int32
//go:linkname Fn7870 github.com/goccy/linuxwasm2go/p66.Fn7870
func Fn7870(*base.Module, int64)
//go:linkname Fn7871 github.com/goccy/linuxwasm2go/p87.Fn7871
func Fn7871(*base.Module, int64)
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8245 github.com/goccy/linuxwasm2go/p42.Fn8245
func Fn8245(*base.Module, int64, int64, int64) int64
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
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
//go:linkname Fn8316 github.com/goccy/linuxwasm2go/p110.Fn8316
func Fn8316(*base.Module, int64) int32
//go:linkname Fn8317 github.com/goccy/linuxwasm2go/p109.Fn8317
func Fn8317(*base.Module, int64, int32) int32
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p5.Fn8319
func Fn8319(*base.Module, int64, int64, int64) int64
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p103.Fn8366
func Fn8366(*base.Module, int64, int64, int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8458 github.com/goccy/linuxwasm2go/p29.Fn8458
func Fn8458(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8462 github.com/goccy/linuxwasm2go/p105.Fn8462
func Fn8462(*base.Module, int64, int64, int64) int64
//go:linkname Fn8473 github.com/goccy/linuxwasm2go/p113.Fn8473
func Fn8473(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p82.Fn8919
func Fn8919(*base.Module) int32
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p82.Fn8921
func Fn8921(*base.Module) int32
//go:linkname Fn8923 github.com/goccy/linuxwasm2go/p112.Fn8923
func Fn8923(*base.Module, int32) int32
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn10964 github.com/goccy/linuxwasm2go/p96.Fn10964
func Fn10964(*base.Module, int64)
//go:linkname Fn10965 github.com/goccy/linuxwasm2go/p66.Fn10965
func Fn10965(*base.Module, int64, int64, int32) int32
//go:linkname Fn10969 github.com/goccy/linuxwasm2go/p49.Fn10969
func Fn10969(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn10972 github.com/goccy/linuxwasm2go/p68.Fn10972
func Fn10972(*base.Module, int64, int64) int32
//go:linkname Fn10987 github.com/goccy/linuxwasm2go/p20.Fn10987
func Fn10987(*base.Module, int32) int64
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p114.Fn11448
func Fn11448(*base.Module, int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11540 github.com/goccy/linuxwasm2go/p106.Fn11540
func Fn11540(*base.Module, int64, int32) int64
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
//go:linkname Fn11562 github.com/goccy/linuxwasm2go/p48.Fn11562
func Fn11562(*base.Module, int64, int32) int64
//go:linkname Fn11563 github.com/goccy/linuxwasm2go/p43.Fn11563
func Fn11563(*base.Module, int64, int32) int32
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p86.Fn11603
func Fn11603(*base.Module, int64, int64) int32
//go:linkname Fn11662 github.com/goccy/linuxwasm2go/p112.Fn11662
func Fn11662(*base.Module, int64)
//go:linkname Fn11704 github.com/goccy/linuxwasm2go/p113.Fn11704
func Fn11704(*base.Module, int64) int32
//go:linkname Fn11709 github.com/goccy/linuxwasm2go/p111.Fn11709
func Fn11709(*base.Module, int64, int32) int64
//go:linkname Fn11719 github.com/goccy/linuxwasm2go/p69.Fn11719
func Fn11719(*base.Module, int64, int64, int64) int32
//go:linkname Fn11733 github.com/goccy/linuxwasm2go/p31.Fn11733
func Fn11733(*base.Module, int64) int32
//go:linkname Fn11764 github.com/goccy/linuxwasm2go/p113.Fn11764
func Fn11764(*base.Module, int64, int64)
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11836 github.com/goccy/linuxwasm2go/p79.Fn11836
func Fn11836(*base.Module, int64)
//go:linkname Fn11838 github.com/goccy/linuxwasm2go/p29.Fn11838
func Fn11838(*base.Module, int64, int32, int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p94.Fn11898
func Fn11898(*base.Module, int64)
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p77.Fn11912
func Fn11912(*base.Module, int64)
//go:linkname Fn11917 github.com/goccy/linuxwasm2go/p91.Fn11917
func Fn11917(*base.Module, int64, int64, int64) int64
//go:linkname Fn11919 github.com/goccy/linuxwasm2go/p37.Fn11919
func Fn11919(*base.Module, int64, int64, int64, int32, int32, int32) int64
//go:linkname Fn11929 github.com/goccy/linuxwasm2go/p37.Fn11929
func Fn11929(*base.Module, int64, int64, int32, int32, int32, int64) int32
//go:linkname Fn11984 github.com/goccy/linuxwasm2go/p105.Fn11984
func Fn11984(*base.Module, int32, int64, int32, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p75.Fn12335
func Fn12335(*base.Module, int64, int32, int32) int32
//go:linkname Fn12337 github.com/goccy/linuxwasm2go/p79.Fn12337
func Fn12337(*base.Module, int64, int32, int32) int32
//go:linkname Fn12597 github.com/goccy/linuxwasm2go/p107.Fn12597
func Fn12597(*base.Module, int64, int64, int32, int32, int32, int32)
//go:linkname Fn12681 github.com/goccy/linuxwasm2go/p113.Fn12681
func Fn12681(*base.Module, int64)
//go:linkname Fn12729 github.com/goccy/linuxwasm2go/p51.Fn12729
func Fn12729(*base.Module, int64, int64) int32
//go:linkname Fn12942 github.com/goccy/linuxwasm2go/p67.Fn12942
func Fn12942(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13003 github.com/goccy/linuxwasm2go/p66.Fn13003
func Fn13003(*base.Module, int64, int64)
//go:linkname Fn13012 github.com/goccy/linuxwasm2go/p99.Fn13012
func Fn13012(*base.Module, int64, int64, int64) int64
//go:linkname Fn13013 github.com/goccy/linuxwasm2go/p82.Fn13013
func Fn13013(*base.Module, int64, int32, int64) int32
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p44.Fn13414
func Fn13414(*base.Module, int64, int64, int64) int64
//go:linkname Fn13428 github.com/goccy/linuxwasm2go/p29.Fn13428
func Fn13428(*base.Module, int64, int32, int32, int32, int64, int64) int32
//go:linkname Fn13535 github.com/goccy/linuxwasm2go/p113.Fn13535
func Fn13535(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn13610 github.com/goccy/linuxwasm2go/p65.Fn13610
func Fn13610(*base.Module, int64)
//go:linkname Fn13621 github.com/goccy/linuxwasm2go/p97.Fn13621
func Fn13621(*base.Module, int64)
//go:linkname Fn13639 github.com/goccy/linuxwasm2go/p58.Fn13639
func Fn13639(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn13673 github.com/goccy/linuxwasm2go/p79.Fn13673
func Fn13673(*base.Module, int64, int64)
//go:linkname Fn13694 github.com/goccy/linuxwasm2go/p90.Fn13694
func Fn13694(*base.Module, int64, int32, int32)
//go:linkname Fn13848 github.com/goccy/linuxwasm2go/p64.Fn13848
func Fn13848(*base.Module, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn13868 github.com/goccy/linuxwasm2go/p70.Fn13868
func Fn13868(*base.Module, int64, int64) int32
//go:linkname Fn13909 github.com/goccy/linuxwasm2go/p83.Fn13909
func Fn13909(*base.Module, int32, int32, int64, int32, int64, int64, int64) int64
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p31.Fn13925
func Fn13925(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn13956 github.com/goccy/linuxwasm2go/p110.Fn13956
func Fn13956(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p47.Fn14112
func Fn14112(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn14709 github.com/goccy/linuxwasm2go/p112.Fn14709
func Fn14709(*base.Module, int64, int64, int32) int64
//go:linkname Fn15327 github.com/goccy/linuxwasm2go/p105.Fn15327
func Fn15327(*base.Module, int64, int64, int64) int32
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15402 github.com/goccy/linuxwasm2go/p97.Fn15402
func Fn15402(*base.Module, int64, int32, int32) int32
//go:linkname Fn15403 github.com/goccy/linuxwasm2go/p111.Fn15403
func Fn15403(*base.Module, int64, int32) int32
//go:linkname Fn15424 github.com/goccy/linuxwasm2go/p96.Fn15424
func Fn15424(*base.Module, int64, int64) int32
//go:linkname Fn15435 github.com/goccy/linuxwasm2go/p95.Fn15435
func Fn15435(*base.Module, int64, int32) int32
//go:linkname Fn15442 github.com/goccy/linuxwasm2go/p103.Fn15442
func Fn15442(*base.Module, int64, int32, int64) int32
//go:linkname Fn15451 github.com/goccy/linuxwasm2go/p73.Fn15451
func Fn15451(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15454 github.com/goccy/linuxwasm2go/p64.Fn15454
func Fn15454(*base.Module, int64, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn15498 github.com/goccy/linuxwasm2go/p104.Fn15498
func Fn15498(*base.Module, int64, int64, int32)
//go:linkname Fn15704 github.com/goccy/linuxwasm2go/p80.Fn15704
func Fn15704(*base.Module, int64, int64, int64) int64
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15749 github.com/goccy/linuxwasm2go/p46.Fn15749
func Fn15749(*base.Module, int64) int32
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15754 github.com/goccy/linuxwasm2go/p87.Fn15754
func Fn15754(*base.Module, int64)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p53.Fn15766
func Fn15766(*base.Module, int64, int32, int64) int32
//go:linkname Fn15769 github.com/goccy/linuxwasm2go/p114.Fn15769
func Fn15769(*base.Module, int64, int32)
//go:linkname Fn15815 github.com/goccy/linuxwasm2go/p62.Fn15815
func Fn15815(*base.Module, int64, int64, int64) int64
//go:linkname Fn15827 github.com/goccy/linuxwasm2go/p114.Fn15827
func Fn15827(*base.Module, int64) int32
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15845 github.com/goccy/linuxwasm2go/p70.Fn15845
func Fn15845(*base.Module, int64, int64, int64) int64
//go:linkname Fn15846 github.com/goccy/linuxwasm2go/p70.Fn15846
func Fn15846(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15862 github.com/goccy/linuxwasm2go/p113.Fn15862
func Fn15862(*base.Module, int64, int32) int64
//go:linkname Fn15864 github.com/goccy/linuxwasm2go/p113.Fn15864
func Fn15864(*base.Module, int64, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15918 github.com/goccy/linuxwasm2go/p82.Fn15918
func Fn15918(*base.Module, int64, int64) int64
//go:linkname Fn15928 github.com/goccy/linuxwasm2go/p113.Fn15928
func Fn15928(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15930 github.com/goccy/linuxwasm2go/p102.Fn15930
func Fn15930(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn17009 github.com/goccy/linuxwasm2go/p78.Fn17009
func Fn17009(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn17102 github.com/goccy/linuxwasm2go/p65.Fn17102
func Fn17102(*base.Module, int64)
