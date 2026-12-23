//go:build !(linux || darwin) || !arm64 && !amd64

package p115

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p109.Fn163
func Fn163(*base.Module)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p113.Fn164
func Fn164(*base.Module)
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p114.Fn207
func Fn207(*base.Module, int64)
//go:linkname Fn211 github.com/goccy/linuxwasm2go/p34.Fn211
func Fn211(*base.Module, int32)
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p109.Fn213
func Fn213(*base.Module, int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p106.Fn218
func Fn218(*base.Module, int64)
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p112.Fn243
func Fn243(*base.Module) int64
//go:linkname Fn245 github.com/goccy/linuxwasm2go/p21.Fn245
func Fn245(*base.Module, int32)
//go:linkname Fn246 github.com/goccy/linuxwasm2go/p97.Fn246
func Fn246(*base.Module, int32, int64, int64) int64
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn255 github.com/goccy/linuxwasm2go/p110.Fn255
func Fn255(*base.Module, int64, int64, int64) int64
//go:linkname Fn272 github.com/goccy/linuxwasm2go/p76.Fn272
func Fn272(*base.Module, int64)
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p59.Fn279
func Fn279(*base.Module, int64)
//go:linkname Fn308 github.com/goccy/linuxwasm2go/p113.Fn308
func Fn308(*base.Module, int64)
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn351 github.com/goccy/linuxwasm2go/p101.Fn351
func Fn351(*base.Module) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn471 github.com/goccy/linuxwasm2go/p109.Fn471
func Fn471(*base.Module, int64, int32, int32)
//go:linkname Fn555 github.com/goccy/linuxwasm2go/p100.Fn555
func Fn555(*base.Module)
//go:linkname Fn564 github.com/goccy/linuxwasm2go/p107.Fn564
func Fn564(*base.Module, int32, int64, int64) int32
//go:linkname Fn573 github.com/goccy/linuxwasm2go/p107.Fn573
func Fn573(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn574 github.com/goccy/linuxwasm2go/p79.Fn574
func Fn574(*base.Module, int64, int32, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn594 github.com/goccy/linuxwasm2go/p110.Fn594
func Fn594(*base.Module, int64) int32
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p99.Fn595
func Fn595(*base.Module, int64)
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p60.Fn610
func Fn610(*base.Module, int64)
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn688 github.com/goccy/linuxwasm2go/p113.Fn688
func Fn688(*base.Module, int64, int32) int64
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p97.Fn791
func Fn791(*base.Module, int64, int64)
//go:linkname Fn801 github.com/goccy/linuxwasm2go/p106.Fn801
func Fn801(*base.Module, int64, int64) int32
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p110.Fn802
func Fn802(*base.Module, int64, int64) int32
//go:linkname Fn803 github.com/goccy/linuxwasm2go/p111.Fn803
func Fn803(*base.Module, int64, int64, int64) int32
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p92.Fn805
func Fn805(*base.Module, int64, int64, int32) int32
//go:linkname Fn806 github.com/goccy/linuxwasm2go/p105.Fn806
func Fn806(*base.Module, int64, int64) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p109.Fn808
func Fn808(*base.Module, int64, int64, int64) int32
//go:linkname Fn809 github.com/goccy/linuxwasm2go/p108.Fn809
func Fn809(*base.Module, int64, int64) int32
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p112.Fn810
func Fn810(*base.Module, int64, int64) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p100.Fn820
func Fn820(*base.Module, int64)
//go:linkname Fn830 github.com/goccy/linuxwasm2go/p103.Fn830
func Fn830(*base.Module)
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn922 github.com/goccy/linuxwasm2go/p108.Fn922
func Fn922(*base.Module, int64, int64) int32
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p112.Fn945
func Fn945(*base.Module) int32
//go:linkname Fn949 github.com/goccy/linuxwasm2go/p20.Fn949
func Fn949(*base.Module, int32)
//go:linkname Fn994 github.com/goccy/linuxwasm2go/p49.Fn994
func Fn994(*base.Module, int64, int64) int64
//go:linkname Fn1038 github.com/goccy/linuxwasm2go/p68.Fn1038
func Fn1038(*base.Module, int64)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p65.Fn1070
func Fn1070(*base.Module, int64, int32)
//go:linkname Fn1122 github.com/goccy/linuxwasm2go/p88.Fn1122
func Fn1122(*base.Module, int64, int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p108.Fn1187
func Fn1187(*base.Module)
//go:linkname Fn1204 github.com/goccy/linuxwasm2go/p114.Fn1204
func Fn1204(*base.Module, int64)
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
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p104.Fn1231
func Fn1231(*base.Module, int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p111.Fn1238
func Fn1238(*base.Module, int64, int64)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1269 github.com/goccy/linuxwasm2go/p112.Fn1269
func Fn1269(*base.Module, int32) int64
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p60.Fn1301
func Fn1301(*base.Module, int64, int64) int32
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p114.Fn1318
func Fn1318(*base.Module, int64) int32
//go:linkname Fn1319 github.com/goccy/linuxwasm2go/p114.Fn1319
func Fn1319(*base.Module, int64)
//go:linkname Fn1320 github.com/goccy/linuxwasm2go/p114.Fn1320
func Fn1320(*base.Module, int64)
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p45.Fn1322
func Fn1322(*base.Module, int64, int32) int32
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p114.Fn1323
func Fn1323(*base.Module, int64)
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p87.Fn1324
func Fn1324(*base.Module, int64)
//go:linkname Fn1329 github.com/goccy/linuxwasm2go/p114.Fn1329
func Fn1329(*base.Module, int64) int32
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p114.Fn1339
func Fn1339(*base.Module, int64)
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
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
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1430 github.com/goccy/linuxwasm2go/p76.Fn1430
func Fn1430(*base.Module, int64)
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p41.Fn1439
func Fn1439(*base.Module, int64)
//go:linkname Fn1447 github.com/goccy/linuxwasm2go/p108.Fn1447
func Fn1447(*base.Module, int32, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p114.Fn1491
func Fn1491(*base.Module, int32) int64
//go:linkname Fn1499 github.com/goccy/linuxwasm2go/p93.Fn1499
func Fn1499(*base.Module, int64)
//go:linkname Fn1563 github.com/goccy/linuxwasm2go/p114.Fn1563
func Fn1563(*base.Module, int64) int32
//go:linkname Fn1569 github.com/goccy/linuxwasm2go/p56.Fn1569
func Fn1569(*base.Module, int64)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1622 github.com/goccy/linuxwasm2go/p43.Fn1622
func Fn1622(*base.Module)
//go:linkname Fn1641 github.com/goccy/linuxwasm2go/p16.Fn1641
func Fn1641(*base.Module, int64) int32
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p113.Fn1675
func Fn1675(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn1699 github.com/goccy/linuxwasm2go/p110.Fn1699
func Fn1699(*base.Module, int64, int64)
//go:linkname Fn1718 github.com/goccy/linuxwasm2go/p53.Fn1718
func Fn1718(*base.Module, int64, int64, int32) int32
//go:linkname Fn1722 github.com/goccy/linuxwasm2go/p114.Fn1722
func Fn1722(*base.Module, int64, int64)
//go:linkname Fn1742 github.com/goccy/linuxwasm2go/p64.Fn1742
func Fn1742(*base.Module)
//go:linkname Fn1748 github.com/goccy/linuxwasm2go/p112.Fn1748
func Fn1748(*base.Module, int64)
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1784 github.com/goccy/linuxwasm2go/p96.Fn1784
func Fn1784(*base.Module, int64)
//go:linkname Fn1785 github.com/goccy/linuxwasm2go/p101.Fn1785
func Fn1785(*base.Module) int64
//go:linkname Fn1786 github.com/goccy/linuxwasm2go/p99.Fn1786
func Fn1786(*base.Module, int32) int64
//go:linkname Fn1809 github.com/goccy/linuxwasm2go/p36.Fn1809
func Fn1809(*base.Module, int64) int32
//go:linkname Fn1855 github.com/goccy/linuxwasm2go/p78.Fn1855
func Fn1855(*base.Module, int64, int64, int64)
//go:linkname Fn1856 github.com/goccy/linuxwasm2go/p53.Fn1856
func Fn1856(*base.Module, int64, int32, int64)
//go:linkname Fn1857 github.com/goccy/linuxwasm2go/p76.Fn1857
func Fn1857(*base.Module, int64, int64, int32)
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p114.Fn1971
func Fn1971(*base.Module, int32) int64
//go:linkname Fn2138 github.com/goccy/linuxwasm2go/p64.Fn2138
func Fn2138(*base.Module, int64)
//go:linkname Fn2139 github.com/goccy/linuxwasm2go/p98.Fn2139
func Fn2139(*base.Module, int64) int64
//go:linkname Fn2140 github.com/goccy/linuxwasm2go/p102.Fn2140
func Fn2140(*base.Module, int64)
//go:linkname Fn2326 github.com/goccy/linuxwasm2go/p114.Fn2326
func Fn2326(*base.Module, int64)
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p111.Fn2357
func Fn2357(*base.Module, int64)
//go:linkname Fn2402 github.com/goccy/linuxwasm2go/p112.Fn2402
func Fn2402(*base.Module, int64)
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p33.Fn2556
func Fn2556(*base.Module, int64, int32) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p60.Fn2567
func Fn2567(*base.Module, int64, int64, int32)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p109.Fn2595
func Fn2595(*base.Module, int64)
//go:linkname Fn2620 github.com/goccy/linuxwasm2go/p46.Fn2620
func Fn2620(*base.Module, int64, int64, int64)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p82.Fn2628
func Fn2628(*base.Module, int64, int64, int64) int32
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2769 github.com/goccy/linuxwasm2go/p114.Fn2769
func Fn2769(*base.Module, int64) int64
//go:linkname Fn2773 github.com/goccy/linuxwasm2go/p97.Fn2773
func Fn2773(*base.Module, int64) int32
//go:linkname Fn2786 github.com/goccy/linuxwasm2go/p59.Fn2786
func Fn2786(*base.Module, int32) int32
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p48.Fn2852
func Fn2852(*base.Module, int64)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn2909 github.com/goccy/linuxwasm2go/p29.Fn2909
func Fn2909(*base.Module, int32, int64, int32)
//go:linkname Fn2919 github.com/goccy/linuxwasm2go/p114.Fn2919
func Fn2919(*base.Module, int64, int64) int32
//go:linkname Fn2943 github.com/goccy/linuxwasm2go/p98.Fn2943
func Fn2943(*base.Module, int64, int64)
//go:linkname Fn3027 github.com/goccy/linuxwasm2go/p71.Fn3027
func Fn3027(*base.Module, int64, int64, int64) int64
//go:linkname Fn3028 github.com/goccy/linuxwasm2go/p91.Fn3028
func Fn3028(*base.Module, int64, int64, int64) int64
//go:linkname Fn3166 github.com/goccy/linuxwasm2go/p59.Fn3166
func Fn3166(*base.Module, int64, int32, int32)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p21.Fn3176
func Fn3176(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p111.Fn3188
func Fn3188(*base.Module, int64, int32)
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
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p94.Fn3275
func Fn3275(*base.Module, int64) int64
//go:linkname Fn3410 github.com/goccy/linuxwasm2go/p101.Fn3410
func Fn3410(*base.Module, int64, int64)
//go:linkname Fn3710 github.com/goccy/linuxwasm2go/p89.Fn3710
func Fn3710(*base.Module, int64, int64, int64) int64
//go:linkname Fn3740 github.com/goccy/linuxwasm2go/p32.Fn3740
func Fn3740(*base.Module, int64)
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p112.Fn3753
func Fn3753(*base.Module, int64)
//go:linkname Fn3762 github.com/goccy/linuxwasm2go/p93.Fn3762
func Fn3762(*base.Module, int64, int64, int32)
//go:linkname Fn3777 github.com/goccy/linuxwasm2go/p108.Fn3777
func Fn3777(*base.Module, int64, int64) int32
//go:linkname Fn3778 github.com/goccy/linuxwasm2go/p108.Fn3778
func Fn3778(*base.Module, int64, int64) int32
//go:linkname Fn3785 github.com/goccy/linuxwasm2go/p57.Fn3785
func Fn3785(*base.Module, int64, int64, int32) int32
//go:linkname Fn3995 github.com/goccy/linuxwasm2go/p112.Fn3995
func Fn3995(*base.Module, int64, int64, int64) int32
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4018 github.com/goccy/linuxwasm2go/p66.Fn4018
func Fn4018(*base.Module, int64) int64
//go:linkname Fn4027 github.com/goccy/linuxwasm2go/p94.Fn4027
func Fn4027(*base.Module, int64)
//go:linkname Fn4037 github.com/goccy/linuxwasm2go/p73.Fn4037
func Fn4037(*base.Module, int64, int64, int64)
//go:linkname Fn4044 github.com/goccy/linuxwasm2go/p112.Fn4044
func Fn4044(*base.Module, int64, int64) int32
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4062 github.com/goccy/linuxwasm2go/p43.Fn4062
func Fn4062(*base.Module, int64, int64, int64) int64
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p68.Fn4129
func Fn4129(*base.Module, int64, int32) int32
//go:linkname Fn4147 github.com/goccy/linuxwasm2go/p108.Fn4147
func Fn4147(*base.Module, int64, int64) int32
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p52.Fn4151
func Fn4151(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p26.Fn4240
func Fn4240(*base.Module, int64, int32)
//go:linkname Fn4243 github.com/goccy/linuxwasm2go/p72.Fn4243
func Fn4243(*base.Module)
//go:linkname Fn4395 github.com/goccy/linuxwasm2go/p87.Fn4395
func Fn4395(*base.Module, int64, int64, int32)
//go:linkname Fn4443 github.com/goccy/linuxwasm2go/p72.Fn4443
func Fn4443(*base.Module, int64, int32)
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p96.Fn4527
func Fn4527(*base.Module, int64)
//go:linkname Fn4551 github.com/goccy/linuxwasm2go/p93.Fn4551
func Fn4551(*base.Module, int64, int64, int64) int32
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p109.Fn4597
func Fn4597(*base.Module, int64)
//go:linkname Fn4628 github.com/goccy/linuxwasm2go/p75.Fn4628
func Fn4628(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p78.Fn4661
func Fn4661(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4693 github.com/goccy/linuxwasm2go/p65.Fn4693
func Fn4693(*base.Module, int64, int64) int32
//go:linkname Fn4699 github.com/goccy/linuxwasm2go/p112.Fn4699
func Fn4699(*base.Module, int64, int64, int64) int64
//go:linkname Fn4706 github.com/goccy/linuxwasm2go/p45.Fn4706
func Fn4706(*base.Module, int64)
//go:linkname Fn4713 github.com/goccy/linuxwasm2go/p77.Fn4713
func Fn4713(*base.Module, int64, int64, int64) int32
//go:linkname Fn4748 github.com/goccy/linuxwasm2go/p63.Fn4748
func Fn4748(*base.Module, int64)
//go:linkname Fn4749 github.com/goccy/linuxwasm2go/p88.Fn4749
func Fn4749(*base.Module, int64, int64) int64
//go:linkname Fn4753 github.com/goccy/linuxwasm2go/p103.Fn4753
func Fn4753(*base.Module, int64, int64)
//go:linkname Fn4755 github.com/goccy/linuxwasm2go/p88.Fn4755
func Fn4755(*base.Module, int64)
//go:linkname Fn4757 github.com/goccy/linuxwasm2go/p107.Fn4757
func Fn4757(*base.Module, int64) int64
//go:linkname Fn4815 github.com/goccy/linuxwasm2go/p80.Fn4815
func Fn4815(*base.Module, int64, int64, int32) int32
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p66.Fn4873
func Fn4873(*base.Module, int64)
//go:linkname Fn5103 github.com/goccy/linuxwasm2go/p90.Fn5103
func Fn5103(*base.Module, int64, int64)
//go:linkname Fn5282 github.com/goccy/linuxwasm2go/p85.Fn5282
func Fn5282(*base.Module, int64, int64, int64) int32
//go:linkname Fn5285 github.com/goccy/linuxwasm2go/p105.Fn5285
func Fn5285(*base.Module, int64, int64, int64) int64
//go:linkname Fn5356 github.com/goccy/linuxwasm2go/p77.Fn5356
func Fn5356(*base.Module, int64, int64, int32) int64
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p113.Fn5416
func Fn5416(*base.Module, int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p91.Fn5419
func Fn5419(*base.Module, int64)
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p111.Fn5428
func Fn5428(*base.Module, int64, int64, int64) int64
//go:linkname Fn5433 github.com/goccy/linuxwasm2go/p112.Fn5433
func Fn5433(*base.Module, int64)
//go:linkname Fn5442 github.com/goccy/linuxwasm2go/p106.Fn5442
func Fn5442(*base.Module, int64, int64, int64)
//go:linkname Fn5449 github.com/goccy/linuxwasm2go/p107.Fn5449
func Fn5449(*base.Module, int64)
//go:linkname Fn5480 github.com/goccy/linuxwasm2go/p111.Fn5480
func Fn5480(*base.Module, int64, int64, int64) int32
//go:linkname Fn5481 github.com/goccy/linuxwasm2go/p109.Fn5481
func Fn5481(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5503 github.com/goccy/linuxwasm2go/p109.Fn5503
func Fn5503(*base.Module, int64, int64) int32
//go:linkname Fn5546 github.com/goccy/linuxwasm2go/p92.Fn5546
func Fn5546(*base.Module, int64, int64) int32
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p103.Fn5957
func Fn5957(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5979 github.com/goccy/linuxwasm2go/p114.Fn5979
func Fn5979(*base.Module, int64) int32
//go:linkname Fn6141 github.com/goccy/linuxwasm2go/p69.Fn6141
func Fn6141(*base.Module, int64, int32)
//go:linkname Fn6315 github.com/goccy/linuxwasm2go/p58.Fn6315
func Fn6315(*base.Module, int64, int64, int32) int32
//go:linkname Fn6316 github.com/goccy/linuxwasm2go/p24.Fn6316
func Fn6316(*base.Module, int64, int64, int64) int32
//go:linkname Fn6392 github.com/goccy/linuxwasm2go/p75.Fn6392
func Fn6392(*base.Module, int64, int32) int32
//go:linkname Fn6598 github.com/goccy/linuxwasm2go/p104.Fn6598
func Fn6598(*base.Module, int64)
//go:linkname Fn6862 github.com/goccy/linuxwasm2go/p98.Fn6862
func Fn6862(*base.Module, int64, int32, int32) int32
//go:linkname Fn7004 github.com/goccy/linuxwasm2go/p61.Fn7004
func Fn7004(*base.Module, int64, int32) int32
//go:linkname Fn7042 github.com/goccy/linuxwasm2go/p23.Fn7042
func Fn7042(*base.Module, int64, int32) int32
//go:linkname Fn7091 github.com/goccy/linuxwasm2go/p69.Fn7091
func Fn7091(*base.Module, int64, int64, int32) int32
//go:linkname Fn7095 github.com/goccy/linuxwasm2go/p109.Fn7095
func Fn7095(*base.Module, int64, int64) int32
//go:linkname Fn7111 github.com/goccy/linuxwasm2go/p95.Fn7111
func Fn7111(*base.Module, int64, int64) int32
//go:linkname Fn7157 github.com/goccy/linuxwasm2go/p54.Fn7157
func Fn7157(*base.Module, int64) int64
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p72.Fn7265
func Fn7265(*base.Module, int64, int64)
//go:linkname Fn7366 github.com/goccy/linuxwasm2go/p51.Fn7366
func Fn7366(*base.Module, int64, int32, int64) int32
//go:linkname Fn7416 github.com/goccy/linuxwasm2go/p106.Fn7416
func Fn7416(*base.Module, int64)
//go:linkname Fn7457 github.com/goccy/linuxwasm2go/p77.Fn7457
func Fn7457(*base.Module, int64, int64) int32
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7544 github.com/goccy/linuxwasm2go/p112.Fn7544
func Fn7544(*base.Module, int64) int32
//go:linkname Fn7652 github.com/goccy/linuxwasm2go/p47.Fn7652
func Fn7652(*base.Module, int64, int64, int32, int64, int64, int32, int64, int64) int32
//go:linkname Fn7668 github.com/goccy/linuxwasm2go/p89.Fn7668
func Fn7668(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn7719 github.com/goccy/linuxwasm2go/p61.Fn7719
func Fn7719(*base.Module, int64, int32) int32
//go:linkname Fn7758 github.com/goccy/linuxwasm2go/p103.Fn7758
func Fn7758(*base.Module, int64) int32
//go:linkname Fn7759 github.com/goccy/linuxwasm2go/p108.Fn7759
func Fn7759(*base.Module, int64) int32
//go:linkname Fn7808 github.com/goccy/linuxwasm2go/p91.Fn7808
func Fn7808(*base.Module, int64)
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(*base.Module, int64)
//go:linkname Fn7844 github.com/goccy/linuxwasm2go/p75.Fn7844
func Fn7844(*base.Module, int64) int32
//go:linkname Fn7871 github.com/goccy/linuxwasm2go/p87.Fn7871
func Fn7871(*base.Module, int64)
//go:linkname Fn7985 github.com/goccy/linuxwasm2go/p96.Fn7985
func Fn7985(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p42.Fn8247
func Fn8247(*base.Module, int64, int64, int64) int64
//go:linkname Fn8259 github.com/goccy/linuxwasm2go/p112.Fn8259
func Fn8259(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8271 github.com/goccy/linuxwasm2go/p102.Fn8271
func Fn8271(*base.Module, int64, int64) int64
//go:linkname Fn8291 github.com/goccy/linuxwasm2go/p112.Fn8291
func Fn8291(*base.Module, int64, int32)
//go:linkname Fn8307 github.com/goccy/linuxwasm2go/p113.Fn8307
func Fn8307(*base.Module, int64, int64) int32
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p109.Fn8308
func Fn8308(*base.Module, int64, int64, int64)
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p103.Fn8315
func Fn8315(*base.Module, int64, int64) int32
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p103.Fn8366
func Fn8366(*base.Module, int64, int64, int64)
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p108.Fn8468
func Fn8468(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8598 github.com/goccy/linuxwasm2go/p114.Fn8598
func Fn8598(*base.Module, int64) int64
//go:linkname Fn8599 github.com/goccy/linuxwasm2go/p113.Fn8599
func Fn8599(*base.Module, int64) int64
//go:linkname Fn8603 github.com/goccy/linuxwasm2go/p41.Fn8603
func Fn8603(*base.Module, int64, int32)
//go:linkname Fn8612 github.com/goccy/linuxwasm2go/p66.Fn8612
func Fn8612(*base.Module, int64, int64) int64
//go:linkname Fn8716 github.com/goccy/linuxwasm2go/p114.Fn8716
func Fn8716(*base.Module, int64)
//go:linkname Fn8829 github.com/goccy/linuxwasm2go/p100.Fn8829
func Fn8829(*base.Module, int64)
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn9008 github.com/goccy/linuxwasm2go/p68.Fn9008
func Fn9008(*base.Module, int64)
//go:linkname Fn9011 github.com/goccy/linuxwasm2go/p106.Fn9011
func Fn9011(*base.Module, int64)
//go:linkname Fn9027 github.com/goccy/linuxwasm2go/p99.Fn9027
func Fn9027(*base.Module, int64)
//go:linkname Fn9100 github.com/goccy/linuxwasm2go/p37.Fn9100
func Fn9100(*base.Module, int64, int64, int64) int64
//go:linkname Fn9124 github.com/goccy/linuxwasm2go/p68.Fn9124
func Fn9124(*base.Module, int64) int64
//go:linkname Fn9125 github.com/goccy/linuxwasm2go/p93.Fn9125
func Fn9125(*base.Module, int64, int64, int32, int32)
//go:linkname Fn9171 github.com/goccy/linuxwasm2go/p68.Fn9171
func Fn9171(*base.Module, int64)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9218 github.com/goccy/linuxwasm2go/p94.Fn9218
func Fn9218(*base.Module, int64)
//go:linkname Fn9227 github.com/goccy/linuxwasm2go/p54.Fn9227
func Fn9227(*base.Module, int64, int64, int64) int32
//go:linkname Fn9246 github.com/goccy/linuxwasm2go/p110.Fn9246
func Fn9246(*base.Module, int64, int64, int32) int64
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p112.Fn9253
func Fn9253(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9266 github.com/goccy/linuxwasm2go/p114.Fn9266
func Fn9266(*base.Module, int64)
//go:linkname Fn9350 github.com/goccy/linuxwasm2go/p107.Fn9350
func Fn9350(*base.Module, int64)
//go:linkname Fn9374 github.com/goccy/linuxwasm2go/p14.Fn9374
func Fn9374(*base.Module, int64)
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p113.Fn9572
func Fn9572(*base.Module, int64, int64, int64)
//go:linkname Fn9576 github.com/goccy/linuxwasm2go/p114.Fn9576
func Fn9576(*base.Module, int64, int64)
//go:linkname Fn9587 github.com/goccy/linuxwasm2go/p112.Fn9587
func Fn9587(*base.Module, int64) int64
//go:linkname Fn9608 github.com/goccy/linuxwasm2go/p81.Fn9608
func Fn9608(*base.Module)
//go:linkname Fn9681 github.com/goccy/linuxwasm2go/p15.Fn9681
func Fn9681(*base.Module, int64, int32) int32
//go:linkname Fn9699 github.com/goccy/linuxwasm2go/p107.Fn9699
func Fn9699(*base.Module)
//go:linkname Fn9839 github.com/goccy/linuxwasm2go/p57.Fn9839
func Fn9839(*base.Module)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p78.Fn9976
func Fn9976(*base.Module, int64)
//go:linkname Fn10310 github.com/goccy/linuxwasm2go/p87.Fn10310
func Fn10310(*base.Module, int64)
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p23.Fn10335
func Fn10335(*base.Module, int64, int32) int32
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p75.Fn10688
func Fn10688(*base.Module, int64, int64)
//go:linkname Fn10689 github.com/goccy/linuxwasm2go/p86.Fn10689
func Fn10689(*base.Module, int64)
//go:linkname Fn11088 github.com/goccy/linuxwasm2go/p87.Fn11088
func Fn11088(*base.Module, int32)
//go:linkname Fn11270 github.com/goccy/linuxwasm2go/p55.Fn11270
func Fn11270(*base.Module, int64, int32) int32
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p113.Fn11470
func Fn11470(*base.Module, int64)
//go:linkname Fn11480 github.com/goccy/linuxwasm2go/p111.Fn11480
func Fn11480(*base.Module, int64, int32) int64
//go:linkname Fn11512 github.com/goccy/linuxwasm2go/p104.Fn11512
func Fn11512(*base.Module, int64)
//go:linkname Fn11532 github.com/goccy/linuxwasm2go/p68.Fn11532
func Fn11532(*base.Module, int32, int32, int32) int64
//go:linkname Fn11538 github.com/goccy/linuxwasm2go/p112.Fn11538
func Fn11538(*base.Module, int64)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p107.Fn11545
func Fn11545(*base.Module, int64)
//go:linkname Fn11667 github.com/goccy/linuxwasm2go/p82.Fn11667
func Fn11667(*base.Module, int64, int64) int32
//go:linkname Fn11735 github.com/goccy/linuxwasm2go/p86.Fn11735
func Fn11735(*base.Module, int64, int64) int32
//go:linkname Fn11736 github.com/goccy/linuxwasm2go/p101.Fn11736
func Fn11736(*base.Module, int64, int64)
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p35.Fn11772
func Fn11772(*base.Module, int64) int32
//go:linkname Fn11838 github.com/goccy/linuxwasm2go/p29.Fn11838
func Fn11838(*base.Module, int64, int32, int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p39.Fn11840
func Fn11840(*base.Module)
//go:linkname Fn11841 github.com/goccy/linuxwasm2go/p65.Fn11841
func Fn11841(*base.Module, int64)
//go:linkname Fn11900 github.com/goccy/linuxwasm2go/p103.Fn11900
func Fn11900(*base.Module, int64)
//go:linkname Fn11915 github.com/goccy/linuxwasm2go/p55.Fn11915
func Fn11915(*base.Module, int64, int32)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p113.Fn11976
func Fn11976(*base.Module, int64, int64, int32, int32, int64, int32)
//go:linkname Fn11977 github.com/goccy/linuxwasm2go/p114.Fn11977
func Fn11977(*base.Module, int64, int32, int32)
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p110.Fn12521
func Fn12521(*base.Module, int64, int32) int32
//go:linkname Fn12596 github.com/goccy/linuxwasm2go/p103.Fn12596
func Fn12596(*base.Module, int64, int64)
//go:linkname Fn12678 github.com/goccy/linuxwasm2go/p111.Fn12678
func Fn12678(*base.Module, int64, int64, int32)
//go:linkname Fn12732 github.com/goccy/linuxwasm2go/p12.Fn12732
func Fn12732(*base.Module, int64, int64) int32
//go:linkname Fn13556 github.com/goccy/linuxwasm2go/p76.Fn13556
func Fn13556(*base.Module, int64)
//go:linkname Fn13571 github.com/goccy/linuxwasm2go/p80.Fn13571
func Fn13571(*base.Module, int64, int64, int32) int32
//go:linkname Fn13980 github.com/goccy/linuxwasm2go/p67.Fn13980
func Fn13980(*base.Module, int64, int64, int32) int32
//go:linkname Fn14025 github.com/goccy/linuxwasm2go/p71.Fn14025
func Fn14025(*base.Module, int64, int32, int32)
//go:linkname Fn14044 github.com/goccy/linuxwasm2go/p103.Fn14044
func Fn14044(*base.Module, int64, int64) int64
//go:linkname Fn14117 github.com/goccy/linuxwasm2go/p55.Fn14117
func Fn14117(*base.Module, int64, int64, int32) int32
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p114.Fn14119
func Fn14119(*base.Module, int64)
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p112.Fn14246
func Fn14246(*base.Module, int64)
//go:linkname Fn14262 github.com/goccy/linuxwasm2go/p71.Fn14262
func Fn14262(*base.Module, int64, int32) int32
//go:linkname Fn14505 github.com/goccy/linuxwasm2go/p74.Fn14505
func Fn14505(*base.Module, int64, int64) int32
//go:linkname Fn14520 github.com/goccy/linuxwasm2go/p69.Fn14520
func Fn14520(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn14679 github.com/goccy/linuxwasm2go/p108.Fn14679
func Fn14679(*base.Module, int64)
//go:linkname Fn14696 github.com/goccy/linuxwasm2go/p113.Fn14696
func Fn14696(*base.Module, int64, int32) int64
//go:linkname Fn14698 github.com/goccy/linuxwasm2go/p112.Fn14698
func Fn14698(*base.Module, int64, int32) int64
//go:linkname Fn14708 github.com/goccy/linuxwasm2go/p114.Fn14708
func Fn14708(*base.Module, int64) int32
//go:linkname Fn14999 github.com/goccy/linuxwasm2go/p109.Fn14999
func Fn14999(*base.Module, int64) int32
//go:linkname Fn15126 github.com/goccy/linuxwasm2go/p111.Fn15126
func Fn15126(*base.Module, int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p113.Fn15361
func Fn15361(*base.Module, int64, int64)
//go:linkname Fn15397 github.com/goccy/linuxwasm2go/p67.Fn15397
func Fn15397(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15402 github.com/goccy/linuxwasm2go/p97.Fn15402
func Fn15402(*base.Module, int64, int32, int32) int32
//go:linkname Fn15415 github.com/goccy/linuxwasm2go/p36.Fn15415
func Fn15415(*base.Module, int64) int32
//go:linkname Fn15421 github.com/goccy/linuxwasm2go/p62.Fn15421
func Fn15421(*base.Module, int64) int32
//go:linkname Fn15422 github.com/goccy/linuxwasm2go/p91.Fn15422
func Fn15422(*base.Module, int64) int32
//go:linkname Fn15426 github.com/goccy/linuxwasm2go/p89.Fn15426
func Fn15426(*base.Module, int64, int32) int32
//go:linkname Fn15428 github.com/goccy/linuxwasm2go/p54.Fn15428
func Fn15428(*base.Module, int64, int32) int32
//go:linkname Fn15434 github.com/goccy/linuxwasm2go/p87.Fn15434
func Fn15434(*base.Module, int64, int32) int32
//go:linkname Fn15435 github.com/goccy/linuxwasm2go/p95.Fn15435
func Fn15435(*base.Module, int64, int32) int32
//go:linkname Fn15438 github.com/goccy/linuxwasm2go/p68.Fn15438
func Fn15438(*base.Module, int64) int32
//go:linkname Fn15448 github.com/goccy/linuxwasm2go/p109.Fn15448
func Fn15448(*base.Module, int64) int32
//go:linkname Fn15457 github.com/goccy/linuxwasm2go/p84.Fn15457
func Fn15457(*base.Module, int64) int32
//go:linkname Fn15572 github.com/goccy/linuxwasm2go/p102.Fn15572
func Fn15572(*base.Module, int64) int32
//go:linkname Fn15708 github.com/goccy/linuxwasm2go/p103.Fn15708
func Fn15708(*base.Module, int64, int64) int64
//go:linkname Fn15735 github.com/goccy/linuxwasm2go/p113.Fn15735
func Fn15735(*base.Module, int64, int64, int64)
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p87.Fn15752
func Fn15752(*base.Module, int64)
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p108.Fn15753
func Fn15753(*base.Module, int64) int64
//go:linkname Fn15755 github.com/goccy/linuxwasm2go/p114.Fn15755
func Fn15755(*base.Module, int64)
//go:linkname Fn15759 github.com/goccy/linuxwasm2go/p106.Fn15759
func Fn15759(*base.Module, int64) int32
//go:linkname Fn15834 github.com/goccy/linuxwasm2go/p81.Fn15834
func Fn15834(*base.Module, int64, int64)
//go:linkname Fn15835 github.com/goccy/linuxwasm2go/p51.Fn15835
func Fn15835(*base.Module, int64, int64)
//go:linkname Fn15836 github.com/goccy/linuxwasm2go/p109.Fn15836
func Fn15836(*base.Module, int64, int64) int32
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p111.Fn15838
func Fn15838(*base.Module, int64) int64
//go:linkname Fn15845 github.com/goccy/linuxwasm2go/p70.Fn15845
func Fn15845(*base.Module, int64, int64, int64) int64
//go:linkname Fn15850 github.com/goccy/linuxwasm2go/p64.Fn15850
func Fn15850(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15859 github.com/goccy/linuxwasm2go/p113.Fn15859
func Fn15859(*base.Module, int64, int64) int32
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15896 github.com/goccy/linuxwasm2go/p112.Fn15896
func Fn15896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p65.Fn15909
func Fn15909(*base.Module, int64) int64
//go:linkname Fn15911 github.com/goccy/linuxwasm2go/p34.Fn15911
func Fn15911(*base.Module, int64, int64) int64
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p42.Fn15914
func Fn15914(*base.Module, int64, int32)
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p96.Fn15921
func Fn15921(*base.Module, int64, int64) int64
//go:linkname Fn15923 github.com/goccy/linuxwasm2go/p106.Fn15923
func Fn15923(*base.Module, int64, int64) int64
