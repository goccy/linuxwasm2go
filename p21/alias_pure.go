//go:build !(linux || darwin) || !arm64 && !amd64

package p21

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p132.Fn222
func Fn222(*base.Module, int32)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn350 github.com/goccy/linuxwasm2go/p137.Fn350
func Fn350(*base.Module, int64) int64
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn363 github.com/goccy/linuxwasm2go/p109.Fn363
func Fn363(*base.Module, int64, int64)
//go:linkname Fn366 github.com/goccy/linuxwasm2go/p135.Fn366
func Fn366(*base.Module, int64, int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p135.Fn368
func Fn368(*base.Module, int64, int64, int32)
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1392 github.com/goccy/linuxwasm2go/p133.Fn1392
func Fn1392(*base.Module, int64, int64, int32)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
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
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1738 github.com/goccy/linuxwasm2go/p134.Fn1738
func Fn1738(*base.Module, int64) int32
//go:linkname Fn1739 github.com/goccy/linuxwasm2go/p134.Fn1739
func Fn1739(*base.Module, int64, int32)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1949 github.com/goccy/linuxwasm2go/p124.Fn1949
func Fn1949(*base.Module, int64) int64
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3199 github.com/goccy/linuxwasm2go/p108.Fn3199
func Fn3199(*base.Module, int64, int64) int32
//go:linkname Fn3201 github.com/goccy/linuxwasm2go/p70.Fn3201
func Fn3201(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p100.Fn3203
func Fn3203(*base.Module, int64, int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p100.Fn3204
func Fn3204(*base.Module, int64, int64) int32
//go:linkname Fn3254 github.com/goccy/linuxwasm2go/p135.Fn3254
func Fn3254(*base.Module, int64)
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p84.Fn3287
func Fn3287(*base.Module, int64)
//go:linkname Fn3288 github.com/goccy/linuxwasm2go/p128.Fn3288
func Fn3288(*base.Module, int64, int64)
//go:linkname Fn3289 github.com/goccy/linuxwasm2go/p131.Fn3289
func Fn3289(*base.Module, int64)
//go:linkname Fn3290 github.com/goccy/linuxwasm2go/p40.Fn3290
func Fn3290(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn3313 github.com/goccy/linuxwasm2go/p121.Fn3313
func Fn3313(*base.Module, int64, int64, int64) int64
//go:linkname Fn3314 github.com/goccy/linuxwasm2go/p85.Fn3314
func Fn3314(*base.Module, int64) int32
//go:linkname Fn3356 github.com/goccy/linuxwasm2go/p63.Fn3356
func Fn3356(*base.Module, int64) int64
//go:linkname Fn3357 github.com/goccy/linuxwasm2go/p122.Fn3357
func Fn3357(*base.Module, int64, int64, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p128.Fn3363
func Fn3363(*base.Module, int64, int64) int32
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3427 github.com/goccy/linuxwasm2go/p134.Fn3427
func Fn3427(*base.Module, int64, int32)
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p132.Fn3428
func Fn3428(*base.Module, int64, int32)
//go:linkname Fn3635 github.com/goccy/linuxwasm2go/p105.Fn3635
func Fn3635(*base.Module, int64) int64
//go:linkname Fn3695 github.com/goccy/linuxwasm2go/p94.Fn3695
func Fn3695(*base.Module, int64, int64)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p131.Fn3725
func Fn3725(*base.Module, int64, int32, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p103.Fn3872
func Fn3872(*base.Module, int64) int32
//go:linkname Fn3874 github.com/goccy/linuxwasm2go/p125.Fn3874
func Fn3874(*base.Module, int64) int32
//go:linkname Fn3876 github.com/goccy/linuxwasm2go/p90.Fn3876
func Fn3876(*base.Module, int64, int64) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8172 github.com/goccy/linuxwasm2go/p45.Fn8172
func Fn8172(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn8174 github.com/goccy/linuxwasm2go/p22.Fn8174
func Fn8174(*base.Module, int64, int64, int64)
//go:linkname Fn8177 github.com/goccy/linuxwasm2go/p34.Fn8177
func Fn8177(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn8265 github.com/goccy/linuxwasm2go/p102.Fn8265
func Fn8265(*base.Module, int64)
//go:linkname Fn8304 github.com/goccy/linuxwasm2go/p119.Fn8304
func Fn8304(*base.Module, int64) int32
//go:linkname Fn8306 github.com/goccy/linuxwasm2go/p131.Fn8306
func Fn8306(*base.Module, int64)
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8396 github.com/goccy/linuxwasm2go/p72.Fn8396
func Fn8396(*base.Module, int64, int64, int32, int32)
//go:linkname Fn8411 github.com/goccy/linuxwasm2go/p88.Fn8411
func Fn8411(*base.Module, int64, int32, int64) int64
//go:linkname Fn8420 github.com/goccy/linuxwasm2go/p110.Fn8420
func Fn8420(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8439 github.com/goccy/linuxwasm2go/p54.Fn8439
func Fn8439(*base.Module, int64, int32, int32) int32
//go:linkname Fn8440 github.com/goccy/linuxwasm2go/p77.Fn8440
func Fn8440(*base.Module, int64, int32)
//go:linkname Fn8444 github.com/goccy/linuxwasm2go/p92.Fn8444
func Fn8444(*base.Module, int64, int32)
//go:linkname Fn8446 github.com/goccy/linuxwasm2go/p113.Fn8446
func Fn8446(*base.Module, int64) int32
//go:linkname Fn8447 github.com/goccy/linuxwasm2go/p95.Fn8447
func Fn8447(*base.Module, int64, int64)
//go:linkname Fn8456 github.com/goccy/linuxwasm2go/p117.Fn8456
func Fn8456(*base.Module, int64)
//go:linkname Fn8457 github.com/goccy/linuxwasm2go/p71.Fn8457
func Fn8457(*base.Module, int64, int32)
//go:linkname Fn8460 github.com/goccy/linuxwasm2go/p99.Fn8460
func Fn8460(*base.Module, int64, int64)
//go:linkname Fn8490 github.com/goccy/linuxwasm2go/p93.Fn8490
func Fn8490(*base.Module, int64, int64) int32
//go:linkname Fn8512 github.com/goccy/linuxwasm2go/p134.Fn8512
func Fn8512(*base.Module, int64)
//go:linkname Fn8527 github.com/goccy/linuxwasm2go/p126.Fn8527
func Fn8527(*base.Module, int64) int32
//go:linkname Fn8587 github.com/goccy/linuxwasm2go/p136.Fn8587
func Fn8587(*base.Module, int64, int64)
//go:linkname Fn8933 github.com/goccy/linuxwasm2go/p136.Fn8933
func Fn8933(*base.Module, int64, int32)
//go:linkname Fn8936 github.com/goccy/linuxwasm2go/p92.Fn8936
func Fn8936(*base.Module, int64)
//go:linkname Fn8937 github.com/goccy/linuxwasm2go/p132.Fn8937
func Fn8937(*base.Module, int64, int32, int32)
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn16342 github.com/goccy/linuxwasm2go/p111.Fn16342
func Fn16342(*base.Module, int64, int64, int64) int32
//go:linkname Fn16343 github.com/goccy/linuxwasm2go/p61.Fn16343
func Fn16343(*base.Module, int64, int64, int32) int64
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16485 github.com/goccy/linuxwasm2go/p66.Fn16485
func Fn16485(*base.Module, int64, int64, int64, int32)
//go:linkname Fn16495 github.com/goccy/linuxwasm2go/p97.Fn16495
func Fn16495(*base.Module, int64, int64)
//go:linkname Fn16496 github.com/goccy/linuxwasm2go/p108.Fn16496
func Fn16496(*base.Module, int64, int64)
//go:linkname Fn16525 github.com/goccy/linuxwasm2go/p92.Fn16525
func Fn16525(*base.Module, int32, int32, int64, int32, int64) int64
//go:linkname Fn16526 github.com/goccy/linuxwasm2go/p92.Fn16526
func Fn16526(*base.Module, int32, int32, int64, int32, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17674 github.com/goccy/linuxwasm2go/p71.Fn17674
func Fn17674(*base.Module, int64, int64)
//go:linkname Fn17745 github.com/goccy/linuxwasm2go/p86.Fn17745
func Fn17745(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17746 github.com/goccy/linuxwasm2go/p85.Fn17746
func Fn17746(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17747 github.com/goccy/linuxwasm2go/p87.Fn17747
func Fn17747(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17748 github.com/goccy/linuxwasm2go/p87.Fn17748
func Fn17748(*base.Module, int32, int32, int32, int64) int32
//go:linkname Fn17751 github.com/goccy/linuxwasm2go/p87.Fn17751
func Fn17751(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn17754 github.com/goccy/linuxwasm2go/p99.Fn17754
func Fn17754(*base.Module, int32, int32, int64, int32, int32, int64) int32
//go:linkname Fn17755 github.com/goccy/linuxwasm2go/p81.Fn17755
func Fn17755(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17756 github.com/goccy/linuxwasm2go/p80.Fn17756
func Fn17756(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17757 github.com/goccy/linuxwasm2go/p77.Fn17757
func Fn17757(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17758 github.com/goccy/linuxwasm2go/p79.Fn17758
func Fn17758(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn17761 github.com/goccy/linuxwasm2go/p80.Fn17761
func Fn17761(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn17764 github.com/goccy/linuxwasm2go/p103.Fn17764
func Fn17764(*base.Module, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn17768 github.com/goccy/linuxwasm2go/p101.Fn17768
func Fn17768(*base.Module, int32, int32, int64, int32, int32, int64) int32
//go:linkname Fn17775 github.com/goccy/linuxwasm2go/p28.Fn17775
func Fn17775(*base.Module, int64, int64)
//go:linkname Fn17956 github.com/goccy/linuxwasm2go/p69.Fn17956
func Fn17956(*base.Module, int64)
//go:linkname Fn17962 github.com/goccy/linuxwasm2go/p6.Fn17962
func Fn17962(*base.Module, int64, int64, int64, int32, int32, int64)
