//go:build !(linux || darwin) || !arm64 && !amd64

package p11

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn103 github.com/goccy/linuxwasm2go/p80.Fn103
func Fn103(*base.Module, int64)
//go:linkname Fn105 github.com/goccy/linuxwasm2go/p103.Fn105
func Fn105(*base.Module, int64) int32
//go:linkname Fn117 github.com/goccy/linuxwasm2go/p78.Fn117
func Fn117(*base.Module, int64, int32)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p100.Fn161
func Fn161(*base.Module)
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
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p110.Fn254
func Fn254(*base.Module, int64, int64, int64) int64
//go:linkname Fn289 github.com/goccy/linuxwasm2go/p5.Fn289
func Fn289(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn319 github.com/goccy/linuxwasm2go/p48.Fn319
func Fn319(*base.Module, int64, int64)
//go:linkname Fn322 github.com/goccy/linuxwasm2go/p103.Fn322
func Fn322(*base.Module, int64, int32, int64, int64)
//go:linkname Fn332 github.com/goccy/linuxwasm2go/p82.Fn332
func Fn332(*base.Module, int32, int32, int32, int64, int64) int32
//go:linkname Fn333 github.com/goccy/linuxwasm2go/p66.Fn333
func Fn333(*base.Module, int32) int32
//go:linkname Fn337 github.com/goccy/linuxwasm2go/p68.Fn337
func Fn337(*base.Module, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p114.Fn350
func Fn350(*base.Module, int64)
//go:linkname Fn353 github.com/goccy/linuxwasm2go/p21.Fn353
func Fn353(*base.Module, int64)
//go:linkname Fn358 github.com/goccy/linuxwasm2go/p114.Fn358
func Fn358(*base.Module, int64, int64)
//go:linkname Fn426 github.com/goccy/linuxwasm2go/p108.Fn426
func Fn426(*base.Module, int32) int32
//go:linkname Fn449 github.com/goccy/linuxwasm2go/p65.Fn449
func Fn449(*base.Module, int64, int64, int64) int32
//go:linkname Fn452 github.com/goccy/linuxwasm2go/p78.Fn452
func Fn452(*base.Module, int32, int64, int64, int32) int32
//go:linkname Fn462 github.com/goccy/linuxwasm2go/p93.Fn462
func Fn462(*base.Module, int64) int32
//go:linkname Fn479 github.com/goccy/linuxwasm2go/p73.Fn479
func Fn479(*base.Module, int32, int32, int64, int64) int32
//go:linkname Fn481 github.com/goccy/linuxwasm2go/p82.Fn481
func Fn481(*base.Module, int32) int32
//go:linkname Fn559 github.com/goccy/linuxwasm2go/p94.Fn559
func Fn559(*base.Module, int64, int32) int32
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p92.Fn563
func Fn563(*base.Module, int64, int64) int32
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
//go:linkname Fn588 github.com/goccy/linuxwasm2go/p115.Fn588
func Fn588(*base.Module, int64) int32
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p64.Fn589
func Fn589(*base.Module, int64, int32) int32
//go:linkname Fn593 github.com/goccy/linuxwasm2go/p98.Fn593
func Fn593(*base.Module, int64, int32) int32
//go:linkname Fn605 github.com/goccy/linuxwasm2go/p34.Fn605
func Fn605(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn617 github.com/goccy/linuxwasm2go/p90.Fn617
func Fn617(*base.Module, int64, int32)
//go:linkname Fn618 github.com/goccy/linuxwasm2go/p98.Fn618
func Fn618(*base.Module, int64, int32) int32
//go:linkname Fn624 github.com/goccy/linuxwasm2go/p75.Fn624
func Fn624(*base.Module, int64) int64
//go:linkname Fn628 github.com/goccy/linuxwasm2go/p66.Fn628
func Fn628(*base.Module, int64, int32)
//go:linkname Fn631 github.com/goccy/linuxwasm2go/p110.Fn631
func Fn631(*base.Module, int64, int32) int64
//go:linkname Fn645 github.com/goccy/linuxwasm2go/p66.Fn645
func Fn645(*base.Module, int64, int64)
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p111.Fn677
func Fn677(*base.Module, int64)
//go:linkname Fn683 github.com/goccy/linuxwasm2go/p114.Fn683
func Fn683(*base.Module, int64) int64
//go:linkname Fn697 github.com/goccy/linuxwasm2go/p106.Fn697
func Fn697(*base.Module, int64, int32, int64) int32
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p95.Fn707
func Fn707(*base.Module, int64, int64, int32) int32
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p104.Fn709
func Fn709(*base.Module)
//go:linkname Fn711 github.com/goccy/linuxwasm2go/p73.Fn711
func Fn711(*base.Module, int64, int64, int64, int32, int32, int32, int64, int64) int64
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p113.Fn756
func Fn756(*base.Module, int64) int64
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p113.Fn757
func Fn757(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn758 github.com/goccy/linuxwasm2go/p96.Fn758
func Fn758(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn759 github.com/goccy/linuxwasm2go/p106.Fn759
func Fn759(*base.Module, int64, int64)
//go:linkname Fn761 github.com/goccy/linuxwasm2go/p108.Fn761
func Fn761(*base.Module, int64, int32)
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p104.Fn763
func Fn763(*base.Module, int64)
//go:linkname Fn766 github.com/goccy/linuxwasm2go/p113.Fn766
func Fn766(*base.Module, int64)
//go:linkname Fn821 github.com/goccy/linuxwasm2go/p97.Fn821
func Fn821(*base.Module, int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p71.Fn825
func Fn825(*base.Module) int64
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p115.Fn855
func Fn855(*base.Module)
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p88.Fn856
func Fn856(*base.Module, int64, int64)
//go:linkname Fn860 github.com/goccy/linuxwasm2go/p93.Fn860
func Fn860(*base.Module, int64, int32) int32
//go:linkname Fn868 github.com/goccy/linuxwasm2go/p104.Fn868
func Fn868(*base.Module, int64)
//go:linkname Fn873 github.com/goccy/linuxwasm2go/p110.Fn873
func Fn873(*base.Module, int64)
//go:linkname Fn889 github.com/goccy/linuxwasm2go/p104.Fn889
func Fn889(*base.Module, int64, int64) int64
//go:linkname Fn894 github.com/goccy/linuxwasm2go/p45.Fn894
func Fn894(*base.Module, int64, int32, int32) int32
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p114.Fn895
func Fn895(*base.Module, int64)
//go:linkname Fn906 github.com/goccy/linuxwasm2go/p82.Fn906
func Fn906(*base.Module, int64, int32) int64
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p46.Fn909
func Fn909(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn919 github.com/goccy/linuxwasm2go/p109.Fn919
func Fn919(*base.Module, int64, int64)
//go:linkname Fn920 github.com/goccy/linuxwasm2go/p97.Fn920
func Fn920(*base.Module, int64, int64)
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p83.Fn921
func Fn921(*base.Module)
//go:linkname Fn923 github.com/goccy/linuxwasm2go/p112.Fn923
func Fn923(*base.Module, int64)
//go:linkname Fn930 github.com/goccy/linuxwasm2go/p115.Fn930
func Fn930(*base.Module, int64, int32) int32
//go:linkname Fn942 github.com/goccy/linuxwasm2go/p28.Fn942
func Fn942(*base.Module, int32)
//go:linkname Fn1000 github.com/goccy/linuxwasm2go/p112.Fn1000
func Fn1000(*base.Module, int64, int64, int64)
//go:linkname Fn1197 github.com/goccy/linuxwasm2go/p114.Fn1197
func Fn1197(*base.Module) int64
//go:linkname Fn1205 github.com/goccy/linuxwasm2go/p84.Fn1205
func Fn1205(*base.Module, int64, int64, int32) int64
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p110.Fn1222
func Fn1222(*base.Module, int64, int64)
//go:linkname Fn1227 github.com/goccy/linuxwasm2go/p104.Fn1227
func Fn1227(*base.Module, int64, int32)
//go:linkname Fn1240 github.com/goccy/linuxwasm2go/p109.Fn1240
func Fn1240(*base.Module, int64, int32)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p113.Fn1241
func Fn1241(*base.Module, int64, int32)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p96.Fn1242
func Fn1242(*base.Module, int64, int64, int32) int64
//go:linkname Fn1266 github.com/goccy/linuxwasm2go/p14.Fn1266
func Fn1266(*base.Module, int64, int64, int64) int32
//go:linkname Fn1267 github.com/goccy/linuxwasm2go/p69.Fn1267
func Fn1267(*base.Module, int32)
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
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p114.Fn1339
func Fn1339(*base.Module, int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p60.Fn1341
func Fn1341(*base.Module, int64, int64, int32) int64
//go:linkname Fn1345 github.com/goccy/linuxwasm2go/p114.Fn1345
func Fn1345(*base.Module, int64)
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p57.Fn1346
func Fn1346(*base.Module, int64, int32) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p113.Fn1347
func Fn1347(*base.Module, int64) int32
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p8.Fn1350
func Fn1350(*base.Module, int64)
//go:linkname Fn1351 github.com/goccy/linuxwasm2go/p114.Fn1351
func Fn1351(*base.Module, int64)
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p114.Fn1356
func Fn1356(*base.Module, int64, int32, int32) int32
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
//go:linkname Fn1370 github.com/goccy/linuxwasm2go/p114.Fn1370
func Fn1370(*base.Module, int64)
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p114.Fn1371
func Fn1371(*base.Module, int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p114.Fn1374
func Fn1374(*base.Module, int64, int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p98.Fn1393
func Fn1393(*base.Module, int64)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p114.Fn1400
func Fn1400(*base.Module, int64, int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p114.Fn1424
func Fn1424(*base.Module, int64, int64)
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p112.Fn1500
func Fn1500(*base.Module, int32) int32
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p70.Fn1591
func Fn1591(*base.Module, int64, int64)
//go:linkname Fn1594 github.com/goccy/linuxwasm2go/p92.Fn1594
func Fn1594(*base.Module)
//go:linkname Fn1629 github.com/goccy/linuxwasm2go/p105.Fn1629
func Fn1629(*base.Module)
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p114.Fn1701
func Fn1701(*base.Module, int32) int64
//go:linkname Fn1705 github.com/goccy/linuxwasm2go/p115.Fn1705
func Fn1705(*base.Module, int64) int64
//go:linkname Fn1770 github.com/goccy/linuxwasm2go/p101.Fn1770
func Fn1770(*base.Module, int64) int64
//go:linkname Fn1788 github.com/goccy/linuxwasm2go/p103.Fn1788
func Fn1788(*base.Module) int64
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p98.Fn1978
func Fn1978(*base.Module) int64
//go:linkname Fn2253 github.com/goccy/linuxwasm2go/p94.Fn2253
func Fn2253(*base.Module, int64)
//go:linkname Fn2327 github.com/goccy/linuxwasm2go/p93.Fn2327
func Fn2327(*base.Module, int64, int32) int32
//go:linkname Fn2328 github.com/goccy/linuxwasm2go/p91.Fn2328
func Fn2328(*base.Module, int64, int32) int32
//go:linkname Fn2329 github.com/goccy/linuxwasm2go/p89.Fn2329
func Fn2329(*base.Module, int64, int32) int32
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p114.Fn2740
func Fn2740(*base.Module, int64)
//go:linkname Fn2744 github.com/goccy/linuxwasm2go/p114.Fn2744
func Fn2744(*base.Module, int64, int64, int32) int64
//go:linkname Fn2770 github.com/goccy/linuxwasm2go/p68.Fn2770
func Fn2770(*base.Module, int64, int32, int64) int64
//go:linkname Fn2810 github.com/goccy/linuxwasm2go/p77.Fn2810
func Fn2810(*base.Module, int64) int32
//go:linkname Fn2865 github.com/goccy/linuxwasm2go/p59.Fn2865
func Fn2865(*base.Module, int64, int32, int64, int32) int64
//go:linkname Fn2867 github.com/goccy/linuxwasm2go/p114.Fn2867
func Fn2867(*base.Module) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p53.Fn2876
func Fn2876(*base.Module, int64, int64)
//go:linkname Fn3197 github.com/goccy/linuxwasm2go/p110.Fn3197
func Fn3197(*base.Module, int64)
//go:linkname Fn3220 github.com/goccy/linuxwasm2go/p39.Fn3220
func Fn3220(*base.Module, int64, int64, int64, int64, int64) int32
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
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p77.Fn3270
func Fn3270(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p61.Fn3274
func Fn3274(*base.Module, int64, int64)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p74.Fn3276
func Fn3276(*base.Module, int64, int64, int32) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p62.Fn3277
func Fn3277(*base.Module, int64, int32, int32) int64
//go:linkname Fn3670 github.com/goccy/linuxwasm2go/p114.Fn3670
func Fn3670(*base.Module, int64, int64, int32) int64
//go:linkname Fn3675 github.com/goccy/linuxwasm2go/p80.Fn3675
func Fn3675(*base.Module, int64, int64) int32
//go:linkname Fn3682 github.com/goccy/linuxwasm2go/p107.Fn3682
func Fn3682(*base.Module, int64, int64) int32
//go:linkname Fn3694 github.com/goccy/linuxwasm2go/p113.Fn3694
func Fn3694(*base.Module, int64, int64, int32) int64
//go:linkname Fn3697 github.com/goccy/linuxwasm2go/p71.Fn3697
func Fn3697(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3702 github.com/goccy/linuxwasm2go/p75.Fn3702
func Fn3702(*base.Module, int64, int64, int64) int64
//go:linkname Fn3703 github.com/goccy/linuxwasm2go/p109.Fn3703
func Fn3703(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p94.Fn3733
func Fn3733(*base.Module, int32, int64) int64
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p103.Fn3735
func Fn3735(*base.Module, int64)
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p110.Fn3742
func Fn3742(*base.Module, int64)
//go:linkname Fn3788 github.com/goccy/linuxwasm2go/p87.Fn3788
func Fn3788(*base.Module, int64) int32
//go:linkname Fn3836 github.com/goccy/linuxwasm2go/p67.Fn3836
func Fn3836(*base.Module, int64, int64, int64) int32
//go:linkname Fn3884 github.com/goccy/linuxwasm2go/p107.Fn3884
func Fn3884(*base.Module, int64) int64
//go:linkname Fn3885 github.com/goccy/linuxwasm2go/p109.Fn3885
func Fn3885(*base.Module, int64)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p91.Fn3887
func Fn3887(*base.Module, int64, int64, int32) int32
//go:linkname Fn3888 github.com/goccy/linuxwasm2go/p114.Fn3888
func Fn3888(*base.Module, int64)
//go:linkname Fn3889 github.com/goccy/linuxwasm2go/p114.Fn3889
func Fn3889(*base.Module, int64)
//go:linkname Fn3896 github.com/goccy/linuxwasm2go/p93.Fn3896
func Fn3896(*base.Module, int32, int64, int32, int64, int64) int32
//go:linkname Fn3908 github.com/goccy/linuxwasm2go/p100.Fn3908
func Fn3908(*base.Module, int64, int64, int32) int64
//go:linkname Fn3909 github.com/goccy/linuxwasm2go/p114.Fn3909
func Fn3909(*base.Module, int64)
//go:linkname Fn3913 github.com/goccy/linuxwasm2go/p96.Fn3913
func Fn3913(*base.Module, int64, int32, int64) int32
//go:linkname Fn3918 github.com/goccy/linuxwasm2go/p87.Fn3918
func Fn3918(*base.Module, int64, int64, int64) int32
//go:linkname Fn3919 github.com/goccy/linuxwasm2go/p109.Fn3919
func Fn3919(*base.Module, int64, int64, int64) int64
//go:linkname Fn3922 github.com/goccy/linuxwasm2go/p112.Fn3922
func Fn3922(*base.Module, int64, int64, int64) int64
//go:linkname Fn3923 github.com/goccy/linuxwasm2go/p109.Fn3923
func Fn3923(*base.Module, int64, int64) int64
//go:linkname Fn3931 github.com/goccy/linuxwasm2go/p109.Fn3931
func Fn3931(*base.Module, int64, int64) int64
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p72.Fn3938
func Fn3938(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p95.Fn3941
func Fn3941(*base.Module, int32, int64, int64) int64
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p74.Fn3948
func Fn3948(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p79.Fn3954
func Fn3954(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3957 github.com/goccy/linuxwasm2go/p70.Fn3957
func Fn3957(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3958 github.com/goccy/linuxwasm2go/p77.Fn3958
func Fn3958(*base.Module, int32, int64) int32
//go:linkname Fn3966 github.com/goccy/linuxwasm2go/p49.Fn3966
func Fn3966(*base.Module, int64) int32
//go:linkname Fn3986 github.com/goccy/linuxwasm2go/p105.Fn3986
func Fn3986(*base.Module, int64, int32, int32)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p114.Fn4014
func Fn4014(*base.Module, int64)
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p96.Fn4015
func Fn4015(*base.Module, int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p103.Fn4016
func Fn4016(*base.Module, int64)
//go:linkname Fn4051 github.com/goccy/linuxwasm2go/p80.Fn4051
func Fn4051(*base.Module, int64, int64) int64
//go:linkname Fn4056 github.com/goccy/linuxwasm2go/p88.Fn4056
func Fn4056(*base.Module, int64, int64)
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p110.Fn4103
func Fn4103(*base.Module, int64) int64
//go:linkname Fn4104 github.com/goccy/linuxwasm2go/p111.Fn4104
func Fn4104(*base.Module, int64)
//go:linkname Fn4105 github.com/goccy/linuxwasm2go/p73.Fn4105
func Fn4105(*base.Module, int64)
//go:linkname Fn4111 github.com/goccy/linuxwasm2go/p101.Fn4111
func Fn4111(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4112 github.com/goccy/linuxwasm2go/p102.Fn4112
func Fn4112(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn4124 github.com/goccy/linuxwasm2go/p112.Fn4124
func Fn4124(*base.Module, int64, int64) int32
//go:linkname Fn4140 github.com/goccy/linuxwasm2go/p110.Fn4140
func Fn4140(*base.Module, int64, int32, int32)
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p52.Fn4151
func Fn4151(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p108.Fn4168
func Fn4168(*base.Module, int64, int64) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p58.Fn4169
func Fn4169(*base.Module, int64, int64) int64
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p103.Fn4171
func Fn4171(*base.Module, int64)
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p114.Fn4175
func Fn4175(*base.Module, int32) int32
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p110.Fn4177
func Fn4177(*base.Module, int32, int64)
//go:linkname Fn4181 github.com/goccy/linuxwasm2go/p112.Fn4181
func Fn4181(*base.Module, int64) int64
//go:linkname Fn4212 github.com/goccy/linuxwasm2go/p99.Fn4212
func Fn4212(*base.Module, int64) int32
//go:linkname Fn4222 github.com/goccy/linuxwasm2go/p108.Fn4222
func Fn4222(*base.Module, int64)
//go:linkname Fn4226 github.com/goccy/linuxwasm2go/p99.Fn4226
func Fn4226(*base.Module, int64) int64
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p77.Fn4229
func Fn4229(*base.Module, int64)
//go:linkname Fn4246 github.com/goccy/linuxwasm2go/p51.Fn4246
func Fn4246(*base.Module, int64, int32) int32
//go:linkname Fn4251 github.com/goccy/linuxwasm2go/p81.Fn4251
func Fn4251(*base.Module, int64) int64
//go:linkname Fn4260 github.com/goccy/linuxwasm2go/p30.Fn4260
func Fn4260(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4276 github.com/goccy/linuxwasm2go/p49.Fn4276
func Fn4276(*base.Module, int64, int64) int32
//go:linkname Fn4337 github.com/goccy/linuxwasm2go/p43.Fn4337
func Fn4337(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4339 github.com/goccy/linuxwasm2go/p94.Fn4339
func Fn4339(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4342 github.com/goccy/linuxwasm2go/p72.Fn4342
func Fn4342(*base.Module, int64, int64, int64) int32
//go:linkname Fn4524 github.com/goccy/linuxwasm2go/p103.Fn4524
func Fn4524(*base.Module, int64, int64) int32
//go:linkname Fn4550 github.com/goccy/linuxwasm2go/p106.Fn4550
func Fn4550(*base.Module, int64, int64, int64) int32
//go:linkname Fn4554 github.com/goccy/linuxwasm2go/p114.Fn4554
func Fn4554(*base.Module, int64, int32) int64
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p77.Fn4556
func Fn4556(*base.Module, int64)
//go:linkname Fn4559 github.com/goccy/linuxwasm2go/p114.Fn4559
func Fn4559(*base.Module, int64, int64) int32
//go:linkname Fn4579 github.com/goccy/linuxwasm2go/p112.Fn4579
func Fn4579(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4580 github.com/goccy/linuxwasm2go/p111.Fn4580
func Fn4580(*base.Module, int64)
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p113.Fn5016
func Fn5016(*base.Module, int64, int64, int64) int32
//go:linkname Fn5017 github.com/goccy/linuxwasm2go/p98.Fn5017
func Fn5017(*base.Module, int64, int64, int64) int32
//go:linkname Fn5026 github.com/goccy/linuxwasm2go/p101.Fn5026
func Fn5026(*base.Module, int64, int64, int64) int32
//go:linkname Fn5246 github.com/goccy/linuxwasm2go/p76.Fn5246
func Fn5246(*base.Module, int64, int64) int64
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p75.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5251 github.com/goccy/linuxwasm2go/p110.Fn5251
func Fn5251(*base.Module, int64, int64) int64
//go:linkname Fn5253 github.com/goccy/linuxwasm2go/p105.Fn5253
func Fn5253(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn5256 github.com/goccy/linuxwasm2go/p104.Fn5256
func Fn5256(*base.Module, int64, int32, int64, int64, int64) int64
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p42.Fn5334
func Fn5334(*base.Module, int64, int64, int64, int64) int64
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
//go:linkname Fn5459 github.com/goccy/linuxwasm2go/p104.Fn5459
func Fn5459(*base.Module, int64, int64, int32, int32, int32, int64, int64, int64) int64
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p111.Fn5491
func Fn5491(*base.Module, int64, int64)
//go:linkname Fn5501 github.com/goccy/linuxwasm2go/p51.Fn5501
func Fn5501(*base.Module, int64, int32, int64) int32
//go:linkname Fn5503 github.com/goccy/linuxwasm2go/p109.Fn5503
func Fn5503(*base.Module, int64, int64) int32
//go:linkname Fn5504 github.com/goccy/linuxwasm2go/p112.Fn5504
func Fn5504(*base.Module, int64, int64)
//go:linkname Fn6863 github.com/goccy/linuxwasm2go/p73.Fn6863
func Fn6863(*base.Module, int64, int64, int32) int64
//go:linkname Fn6870 github.com/goccy/linuxwasm2go/p106.Fn6870
func Fn6870(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6873 github.com/goccy/linuxwasm2go/p105.Fn6873
func Fn6873(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn6874 github.com/goccy/linuxwasm2go/p86.Fn6874
func Fn6874(*base.Module, int64, int64, int32) int64
//go:linkname Fn6890 github.com/goccy/linuxwasm2go/p113.Fn6890
func Fn6890(*base.Module, int64) int32
//go:linkname Fn6911 github.com/goccy/linuxwasm2go/p114.Fn6911
func Fn6911(*base.Module, int64) int64
//go:linkname Fn6912 github.com/goccy/linuxwasm2go/p113.Fn6912
func Fn6912(*base.Module, int64) int64
//go:linkname Fn6913 github.com/goccy/linuxwasm2go/p111.Fn6913
func Fn6913(*base.Module, int64) int64
//go:linkname Fn6928 github.com/goccy/linuxwasm2go/p86.Fn6928
func Fn6928(*base.Module, int64)
//go:linkname Fn6931 github.com/goccy/linuxwasm2go/p103.Fn6931
func Fn6931(*base.Module, int64, int64) int32
//go:linkname Fn6995 github.com/goccy/linuxwasm2go/p79.Fn6995
func Fn6995(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6997 github.com/goccy/linuxwasm2go/p79.Fn6997
func Fn6997(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn7030 github.com/goccy/linuxwasm2go/p83.Fn7030
func Fn7030(*base.Module, int64, int64) int32
//go:linkname Fn7032 github.com/goccy/linuxwasm2go/p75.Fn7032
func Fn7032(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn7040 github.com/goccy/linuxwasm2go/p101.Fn7040
func Fn7040(*base.Module, int64, int64, int32) int64
//go:linkname Fn7057 github.com/goccy/linuxwasm2go/p70.Fn7057
func Fn7057(*base.Module, int64)
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p111.Fn7521
func Fn7521(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7872 github.com/goccy/linuxwasm2go/p90.Fn7872
func Fn7872(*base.Module, int64, int32)
//go:linkname Fn8156 github.com/goccy/linuxwasm2go/p61.Fn8156
func Fn8156(*base.Module, int64) int32
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p113.Fn8210
func Fn8210(*base.Module, int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p112.Fn8211
func Fn8211(*base.Module, int64) int32
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p24.Fn8215
func Fn8215(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8217 github.com/goccy/linuxwasm2go/p55.Fn8217
func Fn8217(*base.Module, int64)
//go:linkname Fn8258 github.com/goccy/linuxwasm2go/p112.Fn8258
func Fn8258(*base.Module, int64, int32, int64, int64, int64)
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p70.Fn8270
func Fn8270(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p100.Fn8312
func Fn8312(*base.Module, int64, int32)
//go:linkname Fn8348 github.com/goccy/linuxwasm2go/p111.Fn8348
func Fn8348(*base.Module, int64, int32, int64) int32
//go:linkname Fn8380 github.com/goccy/linuxwasm2go/p111.Fn8380
func Fn8380(*base.Module, int64) int64
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p91.Fn8917
func Fn8917(*base.Module, int64, int64)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p76.Fn8918
func Fn8918(*base.Module, int64, int64, int64)
//go:linkname Fn9034 github.com/goccy/linuxwasm2go/p52.Fn9034
func Fn9034(*base.Module, int64) int64
//go:linkname Fn9067 github.com/goccy/linuxwasm2go/p75.Fn9067
func Fn9067(*base.Module, int64, int64, int64)
//go:linkname Fn9068 github.com/goccy/linuxwasm2go/p74.Fn9068
func Fn9068(*base.Module, int64) int64
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p109.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9181 github.com/goccy/linuxwasm2go/p105.Fn9181
func Fn9181(*base.Module, int64, int64, int64) int32
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p98.Fn9251
func Fn9251(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9264 github.com/goccy/linuxwasm2go/p102.Fn9264
func Fn9264(*base.Module, int64, int64, int64) int64
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p113.Fn9565
func Fn9565(*base.Module, int64, int64, int64) int32
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p15.Fn9567
func Fn9567(*base.Module, int64) int32
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p30.Fn9570
func Fn9570(*base.Module, int64)
//go:linkname Fn9598 github.com/goccy/linuxwasm2go/p114.Fn9598
func Fn9598(*base.Module, int64)
//go:linkname Fn9643 github.com/goccy/linuxwasm2go/p105.Fn9643
func Fn9643(*base.Module, int64, int64) int32
//go:linkname Fn9644 github.com/goccy/linuxwasm2go/p105.Fn9644
func Fn9644(*base.Module, int64, int64)
//go:linkname Fn9657 github.com/goccy/linuxwasm2go/p92.Fn9657
func Fn9657(*base.Module, int64, int64, int64) int32
//go:linkname Fn9702 github.com/goccy/linuxwasm2go/p53.Fn9702
func Fn9702(*base.Module, int64) int32
//go:linkname Fn11379 github.com/goccy/linuxwasm2go/p114.Fn11379
func Fn11379(*base.Module, int64) int64
//go:linkname Fn11380 github.com/goccy/linuxwasm2go/p97.Fn11380
func Fn11380(*base.Module, int64, int32, int64) int64
//go:linkname Fn11384 github.com/goccy/linuxwasm2go/p101.Fn11384
func Fn11384(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn11387 github.com/goccy/linuxwasm2go/p111.Fn11387
func Fn11387(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p83.Fn11389
func Fn11389(*base.Module, int64, int32, int32, int32, int64, int32) int32
//go:linkname Fn11423 github.com/goccy/linuxwasm2go/p111.Fn11423
func Fn11423(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn11424 github.com/goccy/linuxwasm2go/p114.Fn11424
func Fn11424(*base.Module, int64, int32)
//go:linkname Fn11537 github.com/goccy/linuxwasm2go/p78.Fn11537
func Fn11537(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn15716 github.com/goccy/linuxwasm2go/p106.Fn15716
func Fn15716(*base.Module, int64)
//go:linkname Fn15721 github.com/goccy/linuxwasm2go/p46.Fn15721
func Fn15721(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p61.Fn15724
func Fn15724(*base.Module, int64, int64) int64
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p61.Fn15730
func Fn15730(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15735 github.com/goccy/linuxwasm2go/p113.Fn15735
func Fn15735(*base.Module, int64, int64, int64)
//go:linkname Fn15744 github.com/goccy/linuxwasm2go/p113.Fn15744
func Fn15744(*base.Module, int64, int64, int64)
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
//go:linkname Fn15759 github.com/goccy/linuxwasm2go/p106.Fn15759
func Fn15759(*base.Module, int64) int32
//go:linkname Fn15760 github.com/goccy/linuxwasm2go/p113.Fn15760
func Fn15760(*base.Module, int64)
//go:linkname Fn15762 github.com/goccy/linuxwasm2go/p99.Fn15762
func Fn15762(*base.Module, int64, int64, int64) int64
//go:linkname Fn15769 github.com/goccy/linuxwasm2go/p114.Fn15769
func Fn15769(*base.Module, int64, int32)
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p81.Fn15808
func Fn15808(*base.Module, int64, int64) int64
//go:linkname Fn15826 github.com/goccy/linuxwasm2go/p89.Fn15826
func Fn15826(*base.Module, int64, int64) int64
//go:linkname Fn15832 github.com/goccy/linuxwasm2go/p78.Fn15832
func Fn15832(*base.Module, int64, int64) int32
//go:linkname Fn15855 github.com/goccy/linuxwasm2go/p94.Fn15855
func Fn15855(*base.Module, int64, int64, int64) int64
//go:linkname Fn15858 github.com/goccy/linuxwasm2go/p114.Fn15858
func Fn15858(*base.Module, int64) int64
//go:linkname Fn15860 github.com/goccy/linuxwasm2go/p111.Fn15860
func Fn15860(*base.Module, int64, int64, int64) int32
//go:linkname Fn15861 github.com/goccy/linuxwasm2go/p72.Fn15861
func Fn15861(*base.Module, int64, int32) int64
//go:linkname Fn15863 github.com/goccy/linuxwasm2go/p113.Fn15863
func Fn15863(*base.Module, int64, int32) int64
//go:linkname Fn15868 github.com/goccy/linuxwasm2go/p112.Fn15868
func Fn15868(*base.Module, int64, int64, int64) int32
//go:linkname Fn15888 github.com/goccy/linuxwasm2go/p1.Fn15888
func Fn15888(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15895 github.com/goccy/linuxwasm2go/p113.Fn15895
func Fn15895(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15896 github.com/goccy/linuxwasm2go/p112.Fn15896
func Fn15896(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p113.Fn15897
func Fn15897(*base.Module, int64, int64, int64) int32
