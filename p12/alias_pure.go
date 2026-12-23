//go:build !(linux || darwin) || !arm64 && !amd64

package p12

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn160 github.com/goccy/linuxwasm2go/p96.Fn160
func Fn160(*base.Module) int64
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
//go:linkname Fn162 github.com/goccy/linuxwasm2go/p108.Fn162
func Fn162(*base.Module)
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
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p107.Fn368
func Fn368(*base.Module)
//go:linkname Fn382 github.com/goccy/linuxwasm2go/p110.Fn382
func Fn382(*base.Module, int64)
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p108.Fn1221
func Fn1221(*base.Module, int64, int64, int32)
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
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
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
//go:linkname Fn1585 github.com/goccy/linuxwasm2go/p104.Fn1585
func Fn1585(*base.Module)
//go:linkname Fn1587 github.com/goccy/linuxwasm2go/p105.Fn1587
func Fn1587(*base.Module)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p85.Fn2596
func Fn2596(*base.Module, int64, int64, int64)
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn3165 github.com/goccy/linuxwasm2go/p115.Fn3165
func Fn3165(*base.Module, int64, int32)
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
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3541 github.com/goccy/linuxwasm2go/p111.Fn3541
func Fn3541(*base.Module, int64)
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p114.Fn3806
func Fn3806(*base.Module, int64)
//go:linkname Fn4650 github.com/goccy/linuxwasm2go/p114.Fn4650
func Fn4650(*base.Module, int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p114.Fn4651
func Fn4651(*base.Module, int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4663 github.com/goccy/linuxwasm2go/p46.Fn4663
func Fn4663(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p80.Fn4677
func Fn4677(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn4679 github.com/goccy/linuxwasm2go/p74.Fn4679
func Fn4679(*base.Module, int64) int32
//go:linkname Fn6096 github.com/goccy/linuxwasm2go/p114.Fn6096
func Fn6096(*base.Module, int64)
//go:linkname Fn6108 github.com/goccy/linuxwasm2go/p69.Fn6108
func Fn6108(*base.Module, int64, int64, int32)
//go:linkname Fn6109 github.com/goccy/linuxwasm2go/p81.Fn6109
func Fn6109(*base.Module, int64)
//go:linkname Fn6114 github.com/goccy/linuxwasm2go/p83.Fn6114
func Fn6114(*base.Module, int64) int32
//go:linkname Fn6121 github.com/goccy/linuxwasm2go/p78.Fn6121
func Fn6121(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6127 github.com/goccy/linuxwasm2go/p70.Fn6127
func Fn6127(*base.Module, int64, int64)
//go:linkname Fn6140 github.com/goccy/linuxwasm2go/p93.Fn6140
func Fn6140(*base.Module, int64, int64) int32
//go:linkname Fn6141 github.com/goccy/linuxwasm2go/p69.Fn6141
func Fn6141(*base.Module, int64, int32)
//go:linkname Fn6144 github.com/goccy/linuxwasm2go/p69.Fn6144
func Fn6144(*base.Module, int64, int32) int32
//go:linkname Fn6149 github.com/goccy/linuxwasm2go/p96.Fn6149
func Fn6149(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn6165 github.com/goccy/linuxwasm2go/p70.Fn6165
func Fn6165(*base.Module, int64)
//go:linkname Fn7802 github.com/goccy/linuxwasm2go/p107.Fn7802
func Fn7802(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p109.Fn7821
func Fn7821(*base.Module, int64) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p114.Fn8323
func Fn8323(*base.Module, int64, int32) int32
//go:linkname Fn8361 github.com/goccy/linuxwasm2go/p86.Fn8361
func Fn8361(*base.Module, int32, int64, int64) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p99.Fn8448
func Fn8448(*base.Module, int64, int64, int32)
//go:linkname Fn8473 github.com/goccy/linuxwasm2go/p113.Fn8473
func Fn8473(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9724 github.com/goccy/linuxwasm2go/p31.Fn9724
func Fn9724(*base.Module, int64) int64
//go:linkname Fn9746 github.com/goccy/linuxwasm2go/p77.Fn9746
func Fn9746(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn9747 github.com/goccy/linuxwasm2go/p104.Fn9747
func Fn9747(*base.Module, int64, int32, int64)
//go:linkname Fn10963 github.com/goccy/linuxwasm2go/p20.Fn10963
func Fn10963(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn10966 github.com/goccy/linuxwasm2go/p112.Fn10966
func Fn10966(*base.Module, int64, int32)
//go:linkname Fn10979 github.com/goccy/linuxwasm2go/p113.Fn10979
func Fn10979(*base.Module, int64, int32)
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn11574 github.com/goccy/linuxwasm2go/p72.Fn11574
func Fn11574(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11584 github.com/goccy/linuxwasm2go/p105.Fn11584
func Fn11584(*base.Module, int64) int32
//go:linkname Fn12690 github.com/goccy/linuxwasm2go/p107.Fn12690
func Fn12690(*base.Module, int64, int32, int32, int64, int64, int64, int64, int64, int64)
//go:linkname Fn12702 github.com/goccy/linuxwasm2go/p97.Fn12702
func Fn12702(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12716 github.com/goccy/linuxwasm2go/p73.Fn12716
func Fn12716(*base.Module, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn12719 github.com/goccy/linuxwasm2go/p109.Fn12719
func Fn12719(*base.Module, int64)
//go:linkname Fn12720 github.com/goccy/linuxwasm2go/p102.Fn12720
func Fn12720(*base.Module, int64)
//go:linkname Fn12722 github.com/goccy/linuxwasm2go/p82.Fn12722
func Fn12722(*base.Module, int64) int32
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p105.Fn12723
func Fn12723(*base.Module, int64, int64) int32
//go:linkname Fn12726 github.com/goccy/linuxwasm2go/p64.Fn12726
func Fn12726(*base.Module, int64, int64, int32) int64
//go:linkname Fn12731 github.com/goccy/linuxwasm2go/p63.Fn12731
func Fn12731(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn12769 github.com/goccy/linuxwasm2go/p111.Fn12769
func Fn12769(*base.Module, int64)
//go:linkname Fn12787 github.com/goccy/linuxwasm2go/p107.Fn12787
func Fn12787(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn12804 github.com/goccy/linuxwasm2go/p110.Fn12804
func Fn12804(*base.Module, int64, int64) int32
//go:linkname Fn12808 github.com/goccy/linuxwasm2go/p103.Fn12808
func Fn12808(*base.Module, int64, int32) int64
//go:linkname Fn14347 github.com/goccy/linuxwasm2go/p103.Fn14347
func Fn14347(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn15732 github.com/goccy/linuxwasm2go/p96.Fn15732
func Fn15732(*base.Module, int64, int32)
//go:linkname Fn15746 github.com/goccy/linuxwasm2go/p107.Fn15746
func Fn15746(*base.Module, int64, int64, int64) int32
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p105.Fn15747
func Fn15747(*base.Module, int64, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15845 github.com/goccy/linuxwasm2go/p70.Fn15845
func Fn15845(*base.Module, int64, int64, int64) int64
//go:linkname Fn15846 github.com/goccy/linuxwasm2go/p70.Fn15846
func Fn15846(*base.Module, int64, int64, int64) int64
//go:linkname Fn15849 github.com/goccy/linuxwasm2go/p68.Fn15849
func Fn15849(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17102 github.com/goccy/linuxwasm2go/p65.Fn17102
func Fn17102(*base.Module, int64)
//go:linkname Fn17109 github.com/goccy/linuxwasm2go/p73.Fn17109
func Fn17109(*base.Module, int64, int32)
//go:linkname Fn17113 github.com/goccy/linuxwasm2go/p61.Fn17113
func Fn17113(*base.Module, int64, int32)
//go:linkname Fn17124 github.com/goccy/linuxwasm2go/p35.Fn17124
func Fn17124(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn17147 github.com/goccy/linuxwasm2go/p30.Fn17147
func Fn17147(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17203 github.com/goccy/linuxwasm2go/p66.Fn17203
func Fn17203(*base.Module, int64, int32, int32)
//go:linkname Fn17204 github.com/goccy/linuxwasm2go/p75.Fn17204
func Fn17204(*base.Module, int64, int32, int64)
//go:linkname Fn17205 github.com/goccy/linuxwasm2go/p70.Fn17205
func Fn17205(*base.Module, int64, int32, int32, int32, int32, int64)
