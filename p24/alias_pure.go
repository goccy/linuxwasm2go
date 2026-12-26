//go:build !(linux || darwin) || !arm64 && !amd64

package p24

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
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
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p135.Fn1493
func Fn1493(*base.Module, int64)
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p137.Fn1519
func Fn1519(*base.Module, int64)
//go:linkname Fn1524 github.com/goccy/linuxwasm2go/p137.Fn1524
func Fn1524(*base.Module, int64, int32, int32) int32
//go:linkname Fn1530 github.com/goccy/linuxwasm2go/p134.Fn1530
func Fn1530(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1762 github.com/goccy/linuxwasm2go/p114.Fn1762
func Fn1762(*base.Module)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3990 github.com/goccy/linuxwasm2go/p115.Fn3990
func Fn3990(*base.Module, int32, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p137.Fn4191
func Fn4191(*base.Module, int64)
//go:linkname Fn4200 github.com/goccy/linuxwasm2go/p108.Fn4200
func Fn4200(*base.Module, int64, int64, int64) int32
//go:linkname Fn4201 github.com/goccy/linuxwasm2go/p132.Fn4201
func Fn4201(*base.Module, int64, int64, int64) int64
//go:linkname Fn4204 github.com/goccy/linuxwasm2go/p135.Fn4204
func Fn4204(*base.Module, int64, int64, int64) int64
//go:linkname Fn4205 github.com/goccy/linuxwasm2go/p132.Fn4205
func Fn4205(*base.Module, int64, int64) int64
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p131.Fn4213
func Fn4213(*base.Module, int64, int64) int64
//go:linkname Fn4220 github.com/goccy/linuxwasm2go/p92.Fn4220
func Fn4220(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4238 github.com/goccy/linuxwasm2go/p100.Fn4238
func Fn4238(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4242 github.com/goccy/linuxwasm2go/p90.Fn4242
func Fn4242(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4254 github.com/goccy/linuxwasm2go/p67.Fn4254
func Fn4254(*base.Module, int64) int32
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p101.Fn4364
func Fn4364(*base.Module, int64, int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p117.Fn4369
func Fn4369(*base.Module, int64, int64)
//go:linkname Fn4416 github.com/goccy/linuxwasm2go/p133.Fn4416
func Fn4416(*base.Module, int64) int64
//go:linkname Fn4417 github.com/goccy/linuxwasm2go/p134.Fn4417
func Fn4417(*base.Module, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4424 github.com/goccy/linuxwasm2go/p123.Fn4424
func Fn4424(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4425 github.com/goccy/linuxwasm2go/p124.Fn4425
func Fn4425(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn4453 github.com/goccy/linuxwasm2go/p133.Fn4453
func Fn4453(*base.Module, int64, int32, int32)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p97.Fn4544
func Fn4544(*base.Module, int64)
//go:linkname Fn4567 github.com/goccy/linuxwasm2go/p102.Fn4567
func Fn4567(*base.Module, int64) int64
//go:linkname Fn4653 github.com/goccy/linuxwasm2go/p61.Fn4653
func Fn4653(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn4655 github.com/goccy/linuxwasm2go/p116.Fn4655
func Fn4655(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn4658 github.com/goccy/linuxwasm2go/p93.Fn4658
func Fn4658(*base.Module, int64, int64, int64) int32
//go:linkname Fn4850 github.com/goccy/linuxwasm2go/p125.Fn4850
func Fn4850(*base.Module, int64, int64) int32
//go:linkname Fn7244 github.com/goccy/linuxwasm2go/p93.Fn7244
func Fn7244(*base.Module, int64, int64, int32) int64
//go:linkname Fn7251 github.com/goccy/linuxwasm2go/p128.Fn7251
func Fn7251(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn7254 github.com/goccy/linuxwasm2go/p128.Fn7254
func Fn7254(*base.Module, int64, int64, int32, int64, int32) int32
//go:linkname Fn7255 github.com/goccy/linuxwasm2go/p107.Fn7255
func Fn7255(*base.Module, int64, int64, int32) int64
//go:linkname Fn7271 github.com/goccy/linuxwasm2go/p136.Fn7271
func Fn7271(*base.Module, int64) int32
//go:linkname Fn7292 github.com/goccy/linuxwasm2go/p137.Fn7292
func Fn7292(*base.Module, int64) int64
//go:linkname Fn7293 github.com/goccy/linuxwasm2go/p136.Fn7293
func Fn7293(*base.Module, int64) int64
//go:linkname Fn7294 github.com/goccy/linuxwasm2go/p134.Fn7294
func Fn7294(*base.Module, int64) int64
//go:linkname Fn7309 github.com/goccy/linuxwasm2go/p108.Fn7309
func Fn7309(*base.Module, int64)
//go:linkname Fn7312 github.com/goccy/linuxwasm2go/p126.Fn7312
func Fn7312(*base.Module, int64, int64) int32
//go:linkname Fn7376 github.com/goccy/linuxwasm2go/p100.Fn7376
func Fn7376(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn7378 github.com/goccy/linuxwasm2go/p100.Fn7378
func Fn7378(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p104.Fn7411
func Fn7411(*base.Module, int64, int64) int32
//go:linkname Fn7413 github.com/goccy/linuxwasm2go/p96.Fn7413
func Fn7413(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p123.Fn7421
func Fn7421(*base.Module, int64, int64, int32) int64
//go:linkname Fn7438 github.com/goccy/linuxwasm2go/p90.Fn7438
func Fn7438(*base.Module, int64)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8657 github.com/goccy/linuxwasm2go/p135.Fn8657
func Fn8657(*base.Module, int64) int32
//go:linkname Fn8755 github.com/goccy/linuxwasm2go/p136.Fn8755
func Fn8755(*base.Module, int64, int64) int32
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p132.Fn8756
func Fn8756(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8796 github.com/goccy/linuxwasm2go/p134.Fn8796
func Fn8796(*base.Module, int64, int32, int64) int32
//go:linkname Fn8921 github.com/goccy/linuxwasm2go/p136.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9553 github.com/goccy/linuxwasm2go/p120.Fn9553
func Fn9553(*base.Module, int32, int32, int32, int32, int64) int32
//go:linkname Fn9633 github.com/goccy/linuxwasm2go/p112.Fn9633
func Fn9633(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9652 github.com/goccy/linuxwasm2go/p135.Fn9652
func Fn9652(*base.Module, int64, int64, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9788 github.com/goccy/linuxwasm2go/p122.Fn9788
func Fn9788(*base.Module, int64, int32) int32
//go:linkname Fn9791 github.com/goccy/linuxwasm2go/p106.Fn9791
func Fn9791(*base.Module, int64, int32)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p135.Fn10052
func Fn10052(*base.Module, int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12103 github.com/goccy/linuxwasm2go/p127.Fn12103
func Fn12103(*base.Module, int64) int32
//go:linkname Fn13219 github.com/goccy/linuxwasm2go/p130.Fn13219
func Fn13219(*base.Module, int64, int32, int32, int64, int64, int64, int64, int64, int64)
//go:linkname Fn13231 github.com/goccy/linuxwasm2go/p119.Fn13231
func Fn13231(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn13245 github.com/goccy/linuxwasm2go/p93.Fn13245
func Fn13245(*base.Module, int64, int32, int32, int32, int32, int64) int32
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p131.Fn13248
func Fn13248(*base.Module, int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p124.Fn13249
func Fn13249(*base.Module, int64)
//go:linkname Fn13251 github.com/goccy/linuxwasm2go/p104.Fn13251
func Fn13251(*base.Module, int64) int32
//go:linkname Fn13252 github.com/goccy/linuxwasm2go/p128.Fn13252
func Fn13252(*base.Module, int64, int64) int32
//go:linkname Fn13255 github.com/goccy/linuxwasm2go/p84.Fn13255
func Fn13255(*base.Module, int64, int64, int32) int64
//go:linkname Fn13260 github.com/goccy/linuxwasm2go/p83.Fn13260
func Fn13260(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn13298 github.com/goccy/linuxwasm2go/p134.Fn13298
func Fn13298(*base.Module, int64)
//go:linkname Fn13316 github.com/goccy/linuxwasm2go/p130.Fn13316
func Fn13316(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn13333 github.com/goccy/linuxwasm2go/p133.Fn13333
func Fn13333(*base.Module, int64, int64) int32
//go:linkname Fn13337 github.com/goccy/linuxwasm2go/p125.Fn13337
func Fn13337(*base.Module, int64, int32) int64
//go:linkname Fn14881 github.com/goccy/linuxwasm2go/p126.Fn14881
func Fn14881(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16383 github.com/goccy/linuxwasm2go/p90.Fn16383
func Fn16383(*base.Module, int64, int64, int64) int64
//go:linkname Fn16384 github.com/goccy/linuxwasm2go/p90.Fn16384
func Fn16384(*base.Module, int64, int64, int64) int64
//go:linkname Fn16387 github.com/goccy/linuxwasm2go/p89.Fn16387
func Fn16387(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17823 github.com/goccy/linuxwasm2go/p84.Fn17823
func Fn17823(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17824 github.com/goccy/linuxwasm2go/p49.Fn17824
func Fn17824(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn17840 github.com/goccy/linuxwasm2go/p66.Fn17840
func Fn17840(*base.Module, int64, int32, int32)
//go:linkname Fn17842 github.com/goccy/linuxwasm2go/p41.Fn17842
func Fn17842(*base.Module, int64, int64, int64, int64, int32, int64, int32, int64) int64
//go:linkname Fn17849 github.com/goccy/linuxwasm2go/p30.Fn17849
func Fn17849(*base.Module, int64, int64, int32, int64, int32)
//go:linkname Fn17850 github.com/goccy/linuxwasm2go/p62.Fn17850
func Fn17850(*base.Module, int64, int32)
//go:linkname Fn17852 github.com/goccy/linuxwasm2go/p25.Fn17852
func Fn17852(*base.Module, int64, int32, int32, int64)
//go:linkname Fn17853 github.com/goccy/linuxwasm2go/p15.Fn17853
func Fn17853(*base.Module, int64, int64, int32, int32, int64)
//go:linkname Fn17854 github.com/goccy/linuxwasm2go/p22.Fn17854
func Fn17854(*base.Module, int64, int64, int32, int32)
//go:linkname Fn17879 github.com/goccy/linuxwasm2go/p82.Fn17879
func Fn17879(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn17907 github.com/goccy/linuxwasm2go/p101.Fn17907
func Fn17907(*base.Module, int64, int32, int32)
//go:linkname Fn17926 github.com/goccy/linuxwasm2go/p70.Fn17926
func Fn17926(*base.Module, int64)
