//go:build !(linux || darwin) || !arm64 && !amd64

package p39

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn167 github.com/goccy/linuxwasm2go/p136.Fn167
func Fn167(*base.Module)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn532 github.com/goccy/linuxwasm2go/p131.Fn532
func Fn532(*base.Module, int64, int32) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn733 github.com/goccy/linuxwasm2go/p130.Fn733
func Fn733(*base.Module, int32, int64, int64, int64) int32
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn842 github.com/goccy/linuxwasm2go/p136.Fn842
func Fn842(*base.Module, int32) int64
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p133.Fn856
func Fn856(*base.Module, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn1039 github.com/goccy/linuxwasm2go/p130.Fn1039
func Fn1039(*base.Module, int64, int64, int32, int64)
//go:linkname Fn1040 github.com/goccy/linuxwasm2go/p129.Fn1040
func Fn1040(*base.Module, int64, int64, int64) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1064 github.com/goccy/linuxwasm2go/p126.Fn1064
func Fn1064(*base.Module, int64, int32)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p100.Fn1080
func Fn1080(*base.Module, int64, int32) int64
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p97.Fn1081
func Fn1081(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1104 github.com/goccy/linuxwasm2go/p125.Fn1104
func Fn1104(*base.Module, int64) int64
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p137.Fn1396
func Fn1396(*base.Module, int64) int64
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p135.Fn1397
func Fn1397(*base.Module, int64, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1538 github.com/goccy/linuxwasm2go/p137.Fn1538
func Fn1538(*base.Module, int64)
//go:linkname Fn1555 github.com/goccy/linuxwasm2go/p53.Fn1555
func Fn1555(*base.Module, int64, int32, int64, int64, int64, int64) int32
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p136.Fn1926
func Fn1926(*base.Module, int64)
//go:linkname Fn2553 github.com/goccy/linuxwasm2go/p115.Fn2553
func Fn2553(*base.Module, int64, int32) int32
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p112.Fn2554
func Fn2554(*base.Module, int64, int32) int32
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p101.Fn2736
func Fn2736(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn2746 github.com/goccy/linuxwasm2go/p123.Fn2746
func Fn2746(*base.Module, int64)
//go:linkname Fn2750 github.com/goccy/linuxwasm2go/p114.Fn2750
func Fn2750(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2864 github.com/goccy/linuxwasm2go/p90.Fn2864
func Fn2864(*base.Module, int64, int32)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3664 github.com/goccy/linuxwasm2go/p128.Fn3664
func Fn3664(*base.Module, int64, int32) int32
//go:linkname Fn3693 github.com/goccy/linuxwasm2go/p113.Fn3693
func Fn3693(*base.Module, int64)
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3883 github.com/goccy/linuxwasm2go/p69.Fn3883
func Fn3883(*base.Module, int64, int32, int32) int64
//go:linkname Fn3924 github.com/goccy/linuxwasm2go/p101.Fn3924
func Fn3924(*base.Module, int64, int64) int32
//go:linkname Fn3932 github.com/goccy/linuxwasm2go/p130.Fn3932
func Fn3932(*base.Module, int64, int64) int32
//go:linkname Fn3955 github.com/goccy/linuxwasm2go/p132.Fn3955
func Fn3955(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4223 github.com/goccy/linuxwasm2go/p118.Fn4223
func Fn4223(*base.Module, int32, int64, int64) int64
//go:linkname Fn4271 github.com/goccy/linuxwasm2go/p117.Fn4271
func Fn4271(*base.Module, int64, int64, int32, int32)
//go:linkname Fn4432 github.com/goccy/linuxwasm2go/p136.Fn4432
func Fn4432(*base.Module, int64, int64) int32
//go:linkname Fn4434 github.com/goccy/linuxwasm2go/p79.Fn4434
func Fn4434(*base.Module, int64, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4486 github.com/goccy/linuxwasm2go/p97.Fn4486
func Fn4486(*base.Module, int32, int32, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4740 github.com/goccy/linuxwasm2go/p125.Fn4740
func Fn4740(*base.Module, int64, int32) int32
//go:linkname Fn4838 github.com/goccy/linuxwasm2go/p109.Fn4838
func Fn4838(*base.Module, int64, int64, int32) int64
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p135.Fn4921
func Fn4921(*base.Module, int64, int64, int32) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5077 github.com/goccy/linuxwasm2go/p136.Fn5077
func Fn5077(*base.Module, int64)
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p99.Fn5081
func Fn5081(*base.Module, int64)
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p83.Fn5083
func Fn5083(*base.Module, int64)
//go:linkname Fn5087 github.com/goccy/linuxwasm2go/p131.Fn5087
func Fn5087(*base.Module, int64)
//go:linkname Fn5091 github.com/goccy/linuxwasm2go/p64.Fn5091
func Fn5091(*base.Module, int64, int64, int32) int32
//go:linkname Fn5092 github.com/goccy/linuxwasm2go/p129.Fn5092
func Fn5092(*base.Module, int64) int64
//go:linkname Fn5101 github.com/goccy/linuxwasm2go/p102.Fn5101
func Fn5101(*base.Module, int64, int64)
//go:linkname Fn5291 github.com/goccy/linuxwasm2go/p101.Fn5291
func Fn5291(*base.Module, int64, int32) int32
//go:linkname Fn5293 github.com/goccy/linuxwasm2go/p92.Fn5293
func Fn5293(*base.Module, int32, int64, int32, int32) int32
//go:linkname Fn5297 github.com/goccy/linuxwasm2go/p80.Fn5297
func Fn5297(*base.Module, int64, int32, int64) int32
//go:linkname Fn5298 github.com/goccy/linuxwasm2go/p75.Fn5298
func Fn5298(*base.Module, int32, int64, int32, int64) int32
//go:linkname Fn5389 github.com/goccy/linuxwasm2go/p127.Fn5389
func Fn5389(*base.Module, int64, int64, int32) int32
//go:linkname Fn5390 github.com/goccy/linuxwasm2go/p110.Fn5390
func Fn5390(*base.Module, int64, int64) int32
//go:linkname Fn5392 github.com/goccy/linuxwasm2go/p87.Fn5392
func Fn5392(*base.Module, int64, int64, int64) int32
//go:linkname Fn5393 github.com/goccy/linuxwasm2go/p136.Fn5393
func Fn5393(*base.Module, int64) int32
//go:linkname Fn5981 github.com/goccy/linuxwasm2go/p94.Fn5981
func Fn5981(*base.Module, int64, int32, int64, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p113.Fn5993
func Fn5993(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6102 github.com/goccy/linuxwasm2go/p79.Fn6102
func Fn6102(*base.Module, int64, int64, int64) int32
//go:linkname Fn6107 github.com/goccy/linuxwasm2go/p9.Fn6107
func Fn6107(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p62.Fn6110
func Fn6110(*base.Module, int64, int64, int64) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p9.Fn6119
func Fn6119(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6120 github.com/goccy/linuxwasm2go/p133.Fn6120
func Fn6120(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p134.Fn6146
func Fn6146(*base.Module, int64, int64) int32
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6246 github.com/goccy/linuxwasm2go/p124.Fn6246
func Fn6246(*base.Module, int64, int64, int64) int32
//go:linkname Fn6248 github.com/goccy/linuxwasm2go/p69.Fn6248
func Fn6248(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn6249 github.com/goccy/linuxwasm2go/p80.Fn6249
func Fn6249(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn6254 github.com/goccy/linuxwasm2go/p117.Fn6254
func Fn6254(*base.Module, int64, int64, int64, int32, int64, int64) int32
//go:linkname Fn6255 github.com/goccy/linuxwasm2go/p100.Fn6255
func Fn6255(*base.Module, int64, int64, int64, int32, int64)
//go:linkname Fn6269 github.com/goccy/linuxwasm2go/p54.Fn6269
func Fn6269(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p136.Fn6312
func Fn6312(*base.Module, int64, int32, int32) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6338 github.com/goccy/linuxwasm2go/p127.Fn6338
func Fn6338(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6401 github.com/goccy/linuxwasm2go/p108.Fn6401
func Fn6401(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6409 github.com/goccy/linuxwasm2go/p114.Fn6409
func Fn6409(*base.Module, int64, int64, int64) int32
//go:linkname Fn6410 github.com/goccy/linuxwasm2go/p9.Fn6410
func Fn6410(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7970 github.com/goccy/linuxwasm2go/p135.Fn7970
func Fn7970(*base.Module, int64, int64, int32) int32
//go:linkname Fn7995 github.com/goccy/linuxwasm2go/p135.Fn7995
func Fn7995(*base.Module, int64, int32) int32
//go:linkname Fn8007 github.com/goccy/linuxwasm2go/p135.Fn8007
func Fn8007(*base.Module, int64) int32
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p129.Fn8247
func Fn8247(*base.Module, int64, int64) int64
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8320 github.com/goccy/linuxwasm2go/p133.Fn8320
func Fn8320(*base.Module, int64)
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p137.Fn8321
func Fn8321(*base.Module, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8731 github.com/goccy/linuxwasm2go/p92.Fn8731
func Fn8731(*base.Module, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p51.Fn8919
func Fn8919(*base.Module, int64, int32, int32) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn10631 github.com/goccy/linuxwasm2go/p110.Fn10631
func Fn10631(*base.Module, int64, int64, int32) int64
//go:linkname Fn10633 github.com/goccy/linuxwasm2go/p50.Fn10633
func Fn10633(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p131.Fn10634
func Fn10634(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10642 github.com/goccy/linuxwasm2go/p116.Fn10642
func Fn10642(*base.Module, int64, int32) int64
//go:linkname Fn10696 github.com/goccy/linuxwasm2go/p103.Fn10696
func Fn10696(*base.Module, int64, int32, int64, int32, int32)
//go:linkname Fn11968 github.com/goccy/linuxwasm2go/p91.Fn11968
func Fn11968(*base.Module, int64, int64) int32
//go:linkname Fn11971 github.com/goccy/linuxwasm2go/p136.Fn11971
func Fn11971(*base.Module, int64, int64) int32
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12062 github.com/goccy/linuxwasm2go/p136.Fn12062
func Fn12062(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12080 github.com/goccy/linuxwasm2go/p126.Fn12080
func Fn12080(*base.Module, int64, int32) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12084 github.com/goccy/linuxwasm2go/p77.Fn12084
func Fn12084(*base.Module, int64, int32, int32, int32) int64
//go:linkname Fn12087 github.com/goccy/linuxwasm2go/p135.Fn12087
func Fn12087(*base.Module, int64, int32) int64
//go:linkname Fn12088 github.com/goccy/linuxwasm2go/p130.Fn12088
func Fn12088(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12241 github.com/goccy/linuxwasm2go/p136.Fn12241
func Fn12241(*base.Module, int64, int64, int64)
//go:linkname Fn12263 github.com/goccy/linuxwasm2go/p127.Fn12263
func Fn12263(*base.Module, int64) int32
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12562 github.com/goccy/linuxwasm2go/p86.Fn12562
func Fn12562(*base.Module, int64, int64, int32) int32
//go:linkname Fn13038 github.com/goccy/linuxwasm2go/p104.Fn13038
func Fn13038(*base.Module, int64, int64) int32
//go:linkname Fn13210 github.com/goccy/linuxwasm2go/p136.Fn13210
func Fn13210(*base.Module, int64)
//go:linkname Fn15195 github.com/goccy/linuxwasm2go/p133.Fn15195
func Fn15195(*base.Module, int64, int64) int32
//go:linkname Fn15274 github.com/goccy/linuxwasm2go/p131.Fn15274
func Fn15274(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn15279 github.com/goccy/linuxwasm2go/p99.Fn15279
func Fn15279(*base.Module, int64, int32, int32, int64, int64)
//go:linkname Fn15740 github.com/goccy/linuxwasm2go/p116.Fn15740
func Fn15740(*base.Module, int32, int64, int32, int64)
//go:linkname Fn15796 github.com/goccy/linuxwasm2go/p90.Fn15796
func Fn15796(*base.Module, int64) int64
//go:linkname Fn15805 github.com/goccy/linuxwasm2go/p19.Fn15805
func Fn15805(*base.Module, int64, int64)
//go:linkname Fn15806 github.com/goccy/linuxwasm2go/p134.Fn15806
func Fn15806(*base.Module, int64)
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16358 github.com/goccy/linuxwasm2go/p114.Fn16358
func Fn16358(*base.Module, int64, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16374 github.com/goccy/linuxwasm2go/p132.Fn16374
func Fn16374(*base.Module, int64, int64) int32
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16486 github.com/goccy/linuxwasm2go/p88.Fn16486
func Fn16486(*base.Module, int64, int64, int64) int32
//go:linkname Fn16487 github.com/goccy/linuxwasm2go/p95.Fn16487
func Fn16487(*base.Module, int64, int64, int32) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17696 github.com/goccy/linuxwasm2go/p45.Fn17696
func Fn17696(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17769 github.com/goccy/linuxwasm2go/p72.Fn17769
func Fn17769(*base.Module, int64, int32, int32) int32
