//go:build !(linux || darwin) || !arm64 && !amd64

package p32

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn158 github.com/goccy/linuxwasm2go/p137.Fn158
func Fn158(*base.Module, int32) int64
//go:linkname Fn159 github.com/goccy/linuxwasm2go/p137.Fn159
func Fn159(*base.Module, int32, int32)
//go:linkname Fn161 github.com/goccy/linuxwasm2go/p68.Fn161
func Fn161(*base.Module, int64)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn172 github.com/goccy/linuxwasm2go/p137.Fn172
func Fn172(*base.Module)
//go:linkname Fn187 github.com/goccy/linuxwasm2go/p127.Fn187
func Fn187(*base.Module)
//go:linkname Fn193 github.com/goccy/linuxwasm2go/p132.Fn193
func Fn193(*base.Module)
//go:linkname Fn194 github.com/goccy/linuxwasm2go/p112.Fn194
func Fn194(*base.Module)
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p132.Fn222
func Fn222(*base.Module, int32)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn234 github.com/goccy/linuxwasm2go/p31.Fn234
func Fn234(*base.Module, int64)
//go:linkname Fn256 github.com/goccy/linuxwasm2go/p135.Fn256
func Fn256(*base.Module) int64
//go:linkname Fn260 github.com/goccy/linuxwasm2go/p124.Fn260
func Fn260(*base.Module, int32) int32
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p113.Fn261
func Fn261(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn363 github.com/goccy/linuxwasm2go/p109.Fn363
func Fn363(*base.Module, int64, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn445 github.com/goccy/linuxwasm2go/p134.Fn445
func Fn445(*base.Module, int32, int32)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn537 github.com/goccy/linuxwasm2go/p135.Fn537
func Fn537(*base.Module, int64, int64, int64) int32
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p104.Fn810
func Fn810(*base.Module, int64, int32, int32) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn869 github.com/goccy/linuxwasm2go/p127.Fn869
func Fn869(*base.Module)
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p103.Fn1070
func Fn1070(*base.Module, int64, int32) int64
//go:linkname Fn1084 github.com/goccy/linuxwasm2go/p120.Fn1084
func Fn1084(*base.Module, int64, int64)
//go:linkname Fn1093 github.com/goccy/linuxwasm2go/p117.Fn1093
func Fn1093(*base.Module, int64) int32
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1103 github.com/goccy/linuxwasm2go/p137.Fn1103
func Fn1103(*base.Module, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p82.Fn1183
func Fn1183(*base.Module, int64, int32)
//go:linkname Fn1287 github.com/goccy/linuxwasm2go/p118.Fn1287
func Fn1287(*base.Module, int64, int64)
//go:linkname Fn1487 github.com/goccy/linuxwasm2go/p137.Fn1487
func Fn1487(*base.Module, int64)
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1515 github.com/goccy/linuxwasm2go/p136.Fn1515
func Fn1515(*base.Module, int64) int32
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1534 github.com/goccy/linuxwasm2go/p133.Fn1534
func Fn1534(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1539 github.com/goccy/linuxwasm2go/p137.Fn1539
func Fn1539(*base.Module, int64) int64
//go:linkname Fn1542 github.com/goccy/linuxwasm2go/p137.Fn1542
func Fn1542(*base.Module, int64, int64)
//go:linkname Fn1546 github.com/goccy/linuxwasm2go/p137.Fn1546
func Fn1546(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1754 github.com/goccy/linuxwasm2go/p118.Fn1754
func Fn1754(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1895 github.com/goccy/linuxwasm2go/p138.Fn1895
func Fn1895(*base.Module, int64, int64) int32
//go:linkname Fn1906 github.com/goccy/linuxwasm2go/p134.Fn1906
func Fn1906(*base.Module, int64) int32
//go:linkname Fn1910 github.com/goccy/linuxwasm2go/p56.Fn1910
func Fn1910(*base.Module, int64, int64, int64) int64
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1922 github.com/goccy/linuxwasm2go/p128.Fn1922
func Fn1922(*base.Module, int64, int64, int64, int32)
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p108.Fn1928
func Fn1928(*base.Module, int64) int32
//go:linkname Fn1961 github.com/goccy/linuxwasm2go/p127.Fn1961
func Fn1961(*base.Module) int64
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2158 github.com/goccy/linuxwasm2go/p116.Fn2158
func Fn2158(*base.Module, int64, int32)
//go:linkname Fn2159 github.com/goccy/linuxwasm2go/p104.Fn2159
func Fn2159(*base.Module, int64, int64, int32) int32
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2187 github.com/goccy/linuxwasm2go/p119.Fn2187
func Fn2187(*base.Module, int64, int64)
//go:linkname Fn2188 github.com/goccy/linuxwasm2go/p122.Fn2188
func Fn2188(*base.Module, int64)
//go:linkname Fn2195 github.com/goccy/linuxwasm2go/p130.Fn2195
func Fn2195(*base.Module)
//go:linkname Fn2272 github.com/goccy/linuxwasm2go/p76.Fn2272
func Fn2272(*base.Module, int32)
//go:linkname Fn2315 github.com/goccy/linuxwasm2go/p130.Fn2315
func Fn2315(*base.Module, int64)
//go:linkname Fn2383 github.com/goccy/linuxwasm2go/p123.Fn2383
func Fn2383(*base.Module, int32) int64
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2634 github.com/goccy/linuxwasm2go/p78.Fn2634
func Fn2634(*base.Module, int64, int64) int64
//go:linkname Fn2684 github.com/goccy/linuxwasm2go/p89.Fn2684
func Fn2684(*base.Module, int32)
//go:linkname Fn2776 github.com/goccy/linuxwasm2go/p136.Fn2776
func Fn2776(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2985 github.com/goccy/linuxwasm2go/p128.Fn2985
func Fn2985(*base.Module, int64, int64, int64, int64, int64, int64) int64
//go:linkname Fn3001 github.com/goccy/linuxwasm2go/p136.Fn3001
func Fn3001(*base.Module, int64) int64
//go:linkname Fn3018 github.com/goccy/linuxwasm2go/p78.Fn3018
func Fn3018(*base.Module, int32) int32
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p131.Fn3179
func Fn3179(*base.Module, int64, int64, int64)
//go:linkname Fn3180 github.com/goccy/linuxwasm2go/p54.Fn3180
func Fn3180(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn3206 github.com/goccy/linuxwasm2go/p40.Fn3206
func Fn3206(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3223 github.com/goccy/linuxwasm2go/p135.Fn3223
func Fn3223(*base.Module, int64)
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p114.Fn3256
func Fn3256(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p84.Fn3287
func Fn3287(*base.Module, int64)
//go:linkname Fn3288 github.com/goccy/linuxwasm2go/p128.Fn3288
func Fn3288(*base.Module, int64, int64)
//go:linkname Fn3289 github.com/goccy/linuxwasm2go/p131.Fn3289
func Fn3289(*base.Module, int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p99.Fn3300
func Fn3300(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3304 github.com/goccy/linuxwasm2go/p120.Fn3304
func Fn3304(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3314 github.com/goccy/linuxwasm2go/p85.Fn3314
func Fn3314(*base.Module, int64) int32
//go:linkname Fn3356 github.com/goccy/linuxwasm2go/p63.Fn3356
func Fn3356(*base.Module, int64) int64
//go:linkname Fn3367 github.com/goccy/linuxwasm2go/p76.Fn3367
func Fn3367(*base.Module, int64, int64) int32
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p128.Fn3368
func Fn3368(*base.Module, int64, int64, int32) int32
//go:linkname Fn3370 github.com/goccy/linuxwasm2go/p121.Fn3370
func Fn3370(*base.Module, int64, int64, int64) int64
//go:linkname Fn3371 github.com/goccy/linuxwasm2go/p137.Fn3371
func Fn3371(*base.Module, int64, int32) int64
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p104.Fn3380
func Fn3380(*base.Module, int64, int64) int32
//go:linkname Fn3402 github.com/goccy/linuxwasm2go/p130.Fn3402
func Fn3402(*base.Module, int32, int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3418 github.com/goccy/linuxwasm2go/p137.Fn3418
func Fn3418(*base.Module, int32, int32) int64
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p132.Fn3428
func Fn3428(*base.Module, int64, int32)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p87.Fn3507
func Fn3507(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p102.Fn3619
func Fn3619(*base.Module, int64)
//go:linkname Fn3627 github.com/goccy/linuxwasm2go/p126.Fn3627
func Fn3627(*base.Module, int64, int64, int32) int64
//go:linkname Fn3745 github.com/goccy/linuxwasm2go/p90.Fn3745
func Fn3745(*base.Module, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3855 github.com/goccy/linuxwasm2go/p79.Fn3855
func Fn3855(*base.Module, int64, int64)
//go:linkname Fn3893 github.com/goccy/linuxwasm2go/p95.Fn3893
func Fn3893(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn3949 github.com/goccy/linuxwasm2go/p91.Fn3949
func Fn3949(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4099 github.com/goccy/linuxwasm2go/p66.Fn4099
func Fn4099(*base.Module, int64, int64, int32) int32
//go:linkname Fn4101 github.com/goccy/linuxwasm2go/p119.Fn4101
func Fn4101(*base.Module, int32, int64, int32) int64
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p38.Fn4103
func Fn4103(*base.Module, int64) int32
//go:linkname Fn4107 github.com/goccy/linuxwasm2go/p85.Fn4107
func Fn4107(*base.Module, int64)
//go:linkname Fn4166 github.com/goccy/linuxwasm2go/p130.Fn4166
func Fn4166(*base.Module, int64) int64
//go:linkname Fn4167 github.com/goccy/linuxwasm2go/p128.Fn4167
func Fn4167(*base.Module, int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p112.Fn4169
func Fn4169(*base.Module, int64, int64, int32) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn5178 github.com/goccy/linuxwasm2go/p130.Fn5178
func Fn5178(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn5333 github.com/goccy/linuxwasm2go/p97.Fn5333
func Fn5333(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p135.Fn7988
func Fn7988(*base.Module, int64, int32) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p57.Fn8693
func Fn8693(*base.Module, int64, int64, int64) int64
//go:linkname Fn8695 github.com/goccy/linuxwasm2go/p122.Fn8695
func Fn8695(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p128.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p129.Fn8700
func Fn8700(*base.Module, int64, int64)
//go:linkname Fn8701 github.com/goccy/linuxwasm2go/p126.Fn8701
func Fn8701(*base.Module, int64, int64)
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8910 github.com/goccy/linuxwasm2go/p128.Fn8910
func Fn8910(*base.Module, int64, int64, int64) int64
//go:linkname Fn8912 github.com/goccy/linuxwasm2go/p134.Fn8912
func Fn8912(*base.Module, int64, int64, int32)
//go:linkname Fn8913 github.com/goccy/linuxwasm2go/p133.Fn8913
func Fn8913(*base.Module, int64, int64) int32
//go:linkname Fn9075 github.com/goccy/linuxwasm2go/p35.Fn9075
func Fn9075(*base.Module, int64, int32, int64) int64
//go:linkname Fn9139 github.com/goccy/linuxwasm2go/p91.Fn9139
func Fn9139(*base.Module, int64) int64
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p135.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9372 github.com/goccy/linuxwasm2go/p97.Fn9372
func Fn9372(*base.Module, int64, int64, int64)
//go:linkname Fn9376 github.com/goccy/linuxwasm2go/p104.Fn9376
func Fn9376(*base.Module) int64
//go:linkname Fn10561 github.com/goccy/linuxwasm2go/p91.Fn10561
func Fn10561(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10562 github.com/goccy/linuxwasm2go/p73.Fn10562
func Fn10562(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10563 github.com/goccy/linuxwasm2go/p100.Fn10563
func Fn10563(*base.Module, int64, int32, int64)
//go:linkname Fn11638 github.com/goccy/linuxwasm2go/p73.Fn11638
func Fn11638(*base.Module, int64, int64)
//go:linkname Fn11639 github.com/goccy/linuxwasm2go/p123.Fn11639
func Fn11639(*base.Module, int64, int32) int32
//go:linkname Fn11640 github.com/goccy/linuxwasm2go/p96.Fn11640
func Fn11640(*base.Module, int64, int32) int32
//go:linkname Fn11641 github.com/goccy/linuxwasm2go/p124.Fn11641
func Fn11641(*base.Module, int64) int64
//go:linkname Fn11642 github.com/goccy/linuxwasm2go/p123.Fn11642
func Fn11642(*base.Module, int64, int32) int32
//go:linkname Fn11643 github.com/goccy/linuxwasm2go/p105.Fn11643
func Fn11643(*base.Module, int64, int32, int64) int32
//go:linkname Fn11644 github.com/goccy/linuxwasm2go/p121.Fn11644
func Fn11644(*base.Module, int64, int32)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn11994 github.com/goccy/linuxwasm2go/p102.Fn11994
func Fn11994(*base.Module, int64, int64)
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p99.Fn12001
func Fn12001(*base.Module, int64, int64, int64, int32, int64, int32) int64
//go:linkname Fn12049 github.com/goccy/linuxwasm2go/p132.Fn12049
func Fn12049(*base.Module, int64, int32) int64
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12053 github.com/goccy/linuxwasm2go/p124.Fn12053
func Fn12053(*base.Module, int64, int32) int64
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12060 github.com/goccy/linuxwasm2go/p129.Fn12060
func Fn12060(*base.Module, int64) int32
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12071 github.com/goccy/linuxwasm2go/p102.Fn12071
func Fn12071(*base.Module, int64)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12103 github.com/goccy/linuxwasm2go/p127.Fn12103
func Fn12103(*base.Module, int64) int32
//go:linkname Fn12129 github.com/goccy/linuxwasm2go/p70.Fn12129
func Fn12129(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12149 github.com/goccy/linuxwasm2go/p105.Fn12149
func Fn12149(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12150 github.com/goccy/linuxwasm2go/p80.Fn12150
func Fn12150(*base.Module, int64, int64, int64) int32
//go:linkname Fn12201 github.com/goccy/linuxwasm2go/p29.Fn12201
func Fn12201(*base.Module, int64, int64, int64, int64, int64, int32, int32, int32, int32) int32
//go:linkname Fn12202 github.com/goccy/linuxwasm2go/p115.Fn12202
func Fn12202(*base.Module, int64) int32
//go:linkname Fn12264 github.com/goccy/linuxwasm2go/p79.Fn12264
func Fn12264(*base.Module, int64, int64, int64) int32
//go:linkname Fn12265 github.com/goccy/linuxwasm2go/p79.Fn12265
func Fn12265(*base.Module, int64, int32, int64) int32
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12297 github.com/goccy/linuxwasm2go/p51.Fn12297
func Fn12297(*base.Module, int64, int64) int32
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p88.Fn12300
func Fn12300(*base.Module, int64)
//go:linkname Fn12303 github.com/goccy/linuxwasm2go/p122.Fn12303
func Fn12303(*base.Module, int64) int32
//go:linkname Fn12304 github.com/goccy/linuxwasm2go/p125.Fn12304
func Fn12304(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn12627 github.com/goccy/linuxwasm2go/p126.Fn12627
func Fn12627(*base.Module, int64) int32
//go:linkname Fn12742 github.com/goccy/linuxwasm2go/p120.Fn12742
func Fn12742(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn12811 github.com/goccy/linuxwasm2go/p116.Fn12811
func Fn12811(*base.Module, int64, int32)
//go:linkname Fn12816 github.com/goccy/linuxwasm2go/p61.Fn12816
func Fn12816(*base.Module, int64, int64) int32
//go:linkname Fn12819 github.com/goccy/linuxwasm2go/p107.Fn12819
func Fn12819(*base.Module, int64, int64)
//go:linkname Fn13038 github.com/goccy/linuxwasm2go/p104.Fn13038
func Fn13038(*base.Module, int64, int64) int32
//go:linkname Fn13210 github.com/goccy/linuxwasm2go/p136.Fn13210
func Fn13210(*base.Module, int64)
//go:linkname Fn13425 github.com/goccy/linuxwasm2go/p102.Fn13425
func Fn13425(*base.Module, int64, int64) int32
//go:linkname Fn13443 github.com/goccy/linuxwasm2go/p115.Fn13443
func Fn13443(*base.Module, int64, int64, int64) int64
//go:linkname Fn13448 github.com/goccy/linuxwasm2go/p130.Fn13448
func Fn13448(*base.Module, int64, int64, int64)
//go:linkname Fn13471 github.com/goccy/linuxwasm2go/p87.Fn13471
func Fn13471(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn13532 github.com/goccy/linuxwasm2go/p85.Fn13532
func Fn13532(*base.Module, int64, int64)
//go:linkname Fn14065 github.com/goccy/linuxwasm2go/p136.Fn14065
func Fn14065(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14066 github.com/goccy/linuxwasm2go/p93.Fn14066
func Fn14066(*base.Module, int64, int32, int64, int32, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14068 github.com/goccy/linuxwasm2go/p116.Fn14068
func Fn14068(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn14069 github.com/goccy/linuxwasm2go/p134.Fn14069
func Fn14069(*base.Module, int64)
//go:linkname Fn14086 github.com/goccy/linuxwasm2go/p97.Fn14086
func Fn14086(*base.Module, int64)
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p132.Fn14099
func Fn14099(*base.Module, int64)
//go:linkname Fn14102 github.com/goccy/linuxwasm2go/p128.Fn14102
func Fn14102(*base.Module, int64, int64)
//go:linkname Fn14169 github.com/goccy/linuxwasm2go/p77.Fn14169
func Fn14169(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p29.Fn14207
func Fn14207(*base.Module, int64, int64) int32
//go:linkname Fn14278 github.com/goccy/linuxwasm2go/p88.Fn14278
func Fn14278(*base.Module, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn14279 github.com/goccy/linuxwasm2go/p76.Fn14279
func Fn14279(*base.Module, int64, int64, int32)
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p47.Fn14287
func Fn14287(*base.Module, int64, int64) int32
//go:linkname Fn14308 github.com/goccy/linuxwasm2go/p44.Fn14308
func Fn14308(*base.Module, int64, int64, int64, int32, int64, int64) int64
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16320 github.com/goccy/linuxwasm2go/p108.Fn16320
func Fn16320(*base.Module, int64) int64
//go:linkname Fn16341 github.com/goccy/linuxwasm2go/p135.Fn16341
func Fn16341(*base.Module, int64, int64) int64
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16353 github.com/goccy/linuxwasm2go/p82.Fn16353
func Fn16353(*base.Module, int64, int64, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16409 github.com/goccy/linuxwasm2go/p89.Fn16409
func Fn16409(*base.Module, int64, int32, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17671 github.com/goccy/linuxwasm2go/p137.Fn17671
func Fn17671(*base.Module, int64, int32, int32) int64
//go:linkname Fn18011 github.com/goccy/linuxwasm2go/p84.Fn18011
func Fn18011(*base.Module, int64, int64, int64)
//go:linkname Fn18021 github.com/goccy/linuxwasm2go/p101.Fn18021
func Fn18021(*base.Module, int64, int32, int32, int32, int32)
//go:linkname Fn18022 github.com/goccy/linuxwasm2go/p63.Fn18022
func Fn18022(*base.Module, int64, int32)
//go:linkname Fn18024 github.com/goccy/linuxwasm2go/p93.Fn18024
func Fn18024(*base.Module, int64)
//go:linkname Fn18026 github.com/goccy/linuxwasm2go/p50.Fn18026
func Fn18026(*base.Module, int64)
//go:linkname Fn18029 github.com/goccy/linuxwasm2go/p101.Fn18029
func Fn18029(*base.Module, int64, int32, int32, int32, int32)
//go:linkname Fn18030 github.com/goccy/linuxwasm2go/p63.Fn18030
func Fn18030(*base.Module, int64, int32)
