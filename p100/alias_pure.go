//go:build !(linux || darwin) || !arm64 && !amd64

package p100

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
//go:linkname Fn222 github.com/goccy/linuxwasm2go/p132.Fn222
func Fn222(*base.Module, int32)
//go:linkname Fn223 github.com/goccy/linuxwasm2go/p137.Fn223
func Fn223(*base.Module, int64, int64) int64
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p136.Fn265
func Fn265(*base.Module, int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p134.Fn266
func Fn266(*base.Module, int64)
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p78.Fn381
func Fn381(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn437 github.com/goccy/linuxwasm2go/p104.Fn437
func Fn437(*base.Module, int32, int32, int32, int64, int64) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p103.Fn505
func Fn505(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p130.Fn535
func Fn535(*base.Module, int32) int32
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p85.Fn565
func Fn565(*base.Module, int64, int64, int64) int32
//go:linkname Fn604 github.com/goccy/linuxwasm2go/p123.Fn604
func Fn604(*base.Module, int64, int64)
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn735 github.com/goccy/linuxwasm2go/p77.Fn735
func Fn735(*base.Module, int64, int64)
//go:linkname Fn740 github.com/goccy/linuxwasm2go/p102.Fn740
func Fn740(*base.Module, int64, int64, int64) int32
//go:linkname Fn741 github.com/goccy/linuxwasm2go/p77.Fn741
func Fn741(*base.Module, int64)
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p133.Fn791
func Fn791(*base.Module, int64, int32) int64
//go:linkname Fn856 github.com/goccy/linuxwasm2go/p133.Fn856
func Fn856(*base.Module, int64) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p134.Fn971
func Fn971(*base.Module, int64, int64, int64) int32
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p127.Fn1028
func Fn1028(*base.Module, int64)
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p131.Fn1031
func Fn1031(*base.Module, int64, int32, int64) int64
//go:linkname Fn1032 github.com/goccy/linuxwasm2go/p132.Fn1032
func Fn1032(*base.Module, int64, int32, int64)
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p137.Fn1365
func Fn1365(*base.Module) int64
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
//go:linkname Fn1445 github.com/goccy/linuxwasm2go/p76.Fn1445
func Fn1445(*base.Module, int64, int32, int32, int32, int64, int32)
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1490 github.com/goccy/linuxwasm2go/p63.Fn1490
func Fn1490(*base.Module, int64, int32) int32
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p137.Fn1497
func Fn1497(*base.Module, int64) int32
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1513 github.com/goccy/linuxwasm2go/p137.Fn1513
func Fn1513(*base.Module, int64)
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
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
//go:linkname Fn1534 github.com/goccy/linuxwasm2go/p133.Fn1534
func Fn1534(*base.Module, int64)
//go:linkname Fn1535 github.com/goccy/linuxwasm2go/p132.Fn1535
func Fn1535(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1537 github.com/goccy/linuxwasm2go/p137.Fn1537
func Fn1537(*base.Module, int64)
//go:linkname Fn1538 github.com/goccy/linuxwasm2go/p137.Fn1538
func Fn1538(*base.Module, int64)
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1551 github.com/goccy/linuxwasm2go/p86.Fn1551
func Fn1551(*base.Module, int64, int64, int64) int32
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1613 github.com/goccy/linuxwasm2go/p132.Fn1613
func Fn1613(*base.Module, int64, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1877 github.com/goccy/linuxwasm2go/p135.Fn1877
func Fn1877(*base.Module, int64) int64
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1900 github.com/goccy/linuxwasm2go/p138.Fn1900
func Fn1900(*base.Module, int64, int64)
//go:linkname Fn1955 github.com/goccy/linuxwasm2go/p129.Fn1955
func Fn1955(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn1965 github.com/goccy/linuxwasm2go/p122.Fn1965
func Fn1965(*base.Module, int32) int64
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2344 github.com/goccy/linuxwasm2go/p130.Fn2344
func Fn2344(*base.Module, int64)
//go:linkname Fn2442 github.com/goccy/linuxwasm2go/p61.Fn2442
func Fn2442(*base.Module, int64)
//go:linkname Fn2629 github.com/goccy/linuxwasm2go/p122.Fn2629
func Fn2629(*base.Module, int64, int32)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2765 github.com/goccy/linuxwasm2go/p79.Fn2765
func Fn2765(*base.Module, int64) int32
//go:linkname Fn2796 github.com/goccy/linuxwasm2go/p79.Fn2796
func Fn2796(*base.Module, int64, int64, int32)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2830 github.com/goccy/linuxwasm2go/p93.Fn2830
func Fn2830(*base.Module, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2838 github.com/goccy/linuxwasm2go/p122.Fn2838
func Fn2838(*base.Module, int64, int64)
//go:linkname Fn2872 github.com/goccy/linuxwasm2go/p73.Fn2872
func Fn2872(*base.Module, int64, int64) int64
//go:linkname Fn2884 github.com/goccy/linuxwasm2go/p78.Fn2884
func Fn2884(*base.Module, int64)
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p64.Fn2905
func Fn2905(*base.Module, int64, int64, int64, int32, int32, int64, int64) int32
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3128 github.com/goccy/linuxwasm2go/p43.Fn3128
func Fn3128(*base.Module, int64, int64) int32
//go:linkname Fn3190 github.com/goccy/linuxwasm2go/p62.Fn3190
func Fn3190(*base.Module, int64, int64, int64, int64, int32, int64) int64
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3323 github.com/goccy/linuxwasm2go/p85.Fn3323
func Fn3323(*base.Module, int64, int64, int32)
//go:linkname Fn3324 github.com/goccy/linuxwasm2go/p120.Fn3324
func Fn3324(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p134.Fn3383
func Fn3383(*base.Module, int64, int64) int32
//go:linkname Fn3385 github.com/goccy/linuxwasm2go/p131.Fn3385
func Fn3385(*base.Module, int64, int64, int32)
//go:linkname Fn3396 github.com/goccy/linuxwasm2go/p80.Fn3396
func Fn3396(*base.Module, int64, int64, int32) int32
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p72.Fn3398
func Fn3398(*base.Module, int64, int64, int64, int32, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3408 github.com/goccy/linuxwasm2go/p89.Fn3408
func Fn3408(*base.Module, int64, int32) int32
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p134.Fn3451
func Fn3451(*base.Module, int64)
//go:linkname Fn3465 github.com/goccy/linuxwasm2go/p121.Fn3465
func Fn3465(*base.Module, int64, int64, int64, int64, int32) int64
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
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p129.Fn3724
func Fn3724(*base.Module, int64, int32, int32)
//go:linkname Fn3740 github.com/goccy/linuxwasm2go/p61.Fn3740
func Fn3740(*base.Module, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3830 github.com/goccy/linuxwasm2go/p115.Fn3830
func Fn3830(*base.Module, int64, int64, int64) int32
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p132.Fn4163
func Fn4163(*base.Module, int64, int64) int32
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p101.Fn4179
func Fn4179(*base.Module, int64, int32, int64) int32
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p123.Fn4190
func Fn4190(*base.Module, int64, int64, int32) int64
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p137.Fn4191
func Fn4191(*base.Module, int64)
//go:linkname Fn4200 github.com/goccy/linuxwasm2go/p108.Fn4200
func Fn4200(*base.Module, int64, int64, int64) int32
//go:linkname Fn4204 github.com/goccy/linuxwasm2go/p135.Fn4204
func Fn4204(*base.Module, int64, int64, int64) int64
//go:linkname Fn4205 github.com/goccy/linuxwasm2go/p132.Fn4205
func Fn4205(*base.Module, int64, int64) int64
//go:linkname Fn4208 github.com/goccy/linuxwasm2go/p99.Fn4208
func Fn4208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn4213 github.com/goccy/linuxwasm2go/p131.Fn4213
func Fn4213(*base.Module, int64, int64) int64
//go:linkname Fn4216 github.com/goccy/linuxwasm2go/p117.Fn4216
func Fn4216(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn4229 github.com/goccy/linuxwasm2go/p104.Fn4229
func Fn4229(*base.Module, int64, int64, int64, int32, int32, int64) int32
//go:linkname Fn4233 github.com/goccy/linuxwasm2go/p104.Fn4233
func Fn4233(*base.Module, int64, int64, int64, int32, int64) int64
//go:linkname Fn4242 github.com/goccy/linuxwasm2go/p90.Fn4242
func Fn4242(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn4246 github.com/goccy/linuxwasm2go/p119.Fn4246
func Fn4246(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4247 github.com/goccy/linuxwasm2go/p107.Fn4247
func Fn4247(*base.Module, int64, int32, int64) int32
//go:linkname Fn4250 github.com/goccy/linuxwasm2go/p97.Fn4250
func Fn4250(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn4251 github.com/goccy/linuxwasm2go/p89.Fn4251
func Fn4251(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn4254 github.com/goccy/linuxwasm2go/p67.Fn4254
func Fn4254(*base.Module, int64) int32
//go:linkname Fn4256 github.com/goccy/linuxwasm2go/p82.Fn4256
func Fn4256(*base.Module, int32, int64, int32, int64, int32) int32
//go:linkname Fn4325 github.com/goccy/linuxwasm2go/p127.Fn4325
func Fn4325(*base.Module, int64)
//go:linkname Fn4326 github.com/goccy/linuxwasm2go/p136.Fn4326
func Fn4326(*base.Module, int64)
//go:linkname Fn4327 github.com/goccy/linuxwasm2go/p137.Fn4327
func Fn4327(*base.Module, int64)
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p118.Fn4328
func Fn4328(*base.Module, int64) int32
//go:linkname Fn4329 github.com/goccy/linuxwasm2go/p98.Fn4329
func Fn4329(*base.Module, int64)
//go:linkname Fn4331 github.com/goccy/linuxwasm2go/p86.Fn4331
func Fn4331(*base.Module, int64) int64
//go:linkname Fn4341 github.com/goccy/linuxwasm2go/p117.Fn4341
func Fn4341(*base.Module, int64)
//go:linkname Fn4350 github.com/goccy/linuxwasm2go/p94.Fn4350
func Fn4350(*base.Module, int64, int64, int64)
//go:linkname Fn4353 github.com/goccy/linuxwasm2go/p120.Fn4353
func Fn4353(*base.Module, int64, int32)
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p61.Fn4375
func Fn4375(*base.Module, int64, int64, int64) int64
//go:linkname Fn4382 github.com/goccy/linuxwasm2go/p108.Fn4382
func Fn4382(*base.Module, int64)
//go:linkname Fn4408 github.com/goccy/linuxwasm2go/p126.Fn4408
func Fn4408(*base.Module, int64, int32)
//go:linkname Fn4409 github.com/goccy/linuxwasm2go/p125.Fn4409
func Fn4409(*base.Module, int64, int64)
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p94.Fn4418
func Fn4418(*base.Module, int64)
//go:linkname Fn4436 github.com/goccy/linuxwasm2go/p107.Fn4436
func Fn4436(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p131.Fn4537
func Fn4537(*base.Module, int64)
//go:linkname Fn4554 github.com/goccy/linuxwasm2go/p111.Fn4554
func Fn4554(*base.Module, int64)
//go:linkname Fn4555 github.com/goccy/linuxwasm2go/p33.Fn4555
func Fn4555(*base.Module, int64, int32)
//go:linkname Fn4556 github.com/goccy/linuxwasm2go/p120.Fn4556
func Fn4556(*base.Module, int64, int64)
//go:linkname Fn4557 github.com/goccy/linuxwasm2go/p124.Fn4557
func Fn4557(*base.Module, int64)
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p92.Fn4558
func Fn4558(*base.Module)
//go:linkname Fn4658 github.com/goccy/linuxwasm2go/p93.Fn4658
func Fn4658(*base.Module, int64, int64, int64) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4837 github.com/goccy/linuxwasm2go/p89.Fn4837
func Fn4837(*base.Module, int64, int64, int64) int32
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4998 github.com/goccy/linuxwasm2go/p44.Fn4998
func Fn4998(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p130.Fn5001
func Fn5001(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5016 github.com/goccy/linuxwasm2go/p123.Fn5016
func Fn5016(*base.Module, int64, int64, int32) int64
//go:linkname Fn5023 github.com/goccy/linuxwasm2go/p106.Fn5023
func Fn5023(*base.Module, int64, int64, int64)
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p124.Fn5035
func Fn5035(*base.Module, int64, int32) int32
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5269 github.com/goccy/linuxwasm2go/p127.Fn5269
func Fn5269(*base.Module, int64, int64, int64)
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p60.Fn5287
func Fn5287(*base.Module, int64, int32) int32
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p128.Fn5352
func Fn5352(*base.Module, int64, int64)
//go:linkname Fn5370 github.com/goccy/linuxwasm2go/p92.Fn5370
func Fn5370(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn5382 github.com/goccy/linuxwasm2go/p89.Fn5382
func Fn5382(*base.Module, int64, int64, int64) int32
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p60.Fn5706
func Fn5706(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5800 github.com/goccy/linuxwasm2go/p134.Fn5800
func Fn5800(*base.Module, int64, int64, int64) int64
//go:linkname Fn5805 github.com/goccy/linuxwasm2go/p135.Fn5805
func Fn5805(*base.Module, int64)
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p130.Fn5821
func Fn5821(*base.Module, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p126.Fn5874
func Fn5874(*base.Module, int64, int64)
//go:linkname Fn6091 github.com/goccy/linuxwasm2go/p92.Fn6091
func Fn6091(*base.Module, int64, int64) int32
//go:linkname Fn6146 github.com/goccy/linuxwasm2go/p134.Fn6146
func Fn6146(*base.Module, int64, int64) int32
//go:linkname Fn6296 github.com/goccy/linuxwasm2go/p57.Fn6296
func Fn6296(*base.Module, int64, int64, int64, int64)
//go:linkname Fn6314 github.com/goccy/linuxwasm2go/p130.Fn6314
func Fn6314(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6400 github.com/goccy/linuxwasm2go/p84.Fn6400
func Fn6400(*base.Module, int64, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn6402 github.com/goccy/linuxwasm2go/p9.Fn6402
func Fn6402(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p89.Fn6519
func Fn6519(*base.Module, int64, int32) int32
//go:linkname Fn6549 github.com/goccy/linuxwasm2go/p77.Fn6549
func Fn6549(*base.Module, int64, int64, int64, int32) int64
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p130.Fn6551
func Fn6551(*base.Module, int64)
//go:linkname Fn6631 github.com/goccy/linuxwasm2go/p102.Fn6631
func Fn6631(*base.Module, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn6769 github.com/goccy/linuxwasm2go/p96.Fn6769
func Fn6769(*base.Module, int64, int32) int32
//go:linkname Fn6829 github.com/goccy/linuxwasm2go/p127.Fn6829
func Fn6829(*base.Module, int64, int64)
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p102.Fn6830
func Fn6830(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn6834 github.com/goccy/linuxwasm2go/p83.Fn6834
func Fn6834(*base.Module, int64, int64) int32
//go:linkname Fn6937 github.com/goccy/linuxwasm2go/p104.Fn6937
func Fn6937(*base.Module, int64, int32, int32, int64, int32) int32
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p137.Fn7019
func Fn7019(*base.Module, int64, int64, int64, int64)
//go:linkname Fn7046 github.com/goccy/linuxwasm2go/p112.Fn7046
func Fn7046(*base.Module, int64, int64)
//go:linkname Fn7089 github.com/goccy/linuxwasm2go/p87.Fn7089
func Fn7089(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn7152 github.com/goccy/linuxwasm2go/p96.Fn7152
func Fn7152(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7662 github.com/goccy/linuxwasm2go/p137.Fn7662
func Fn7662(*base.Module, int64, int64)
//go:linkname Fn7665 github.com/goccy/linuxwasm2go/p123.Fn7665
func Fn7665(*base.Module, int64, int64, int32) int32
//go:linkname Fn7666 github.com/goccy/linuxwasm2go/p128.Fn7666
func Fn7666(*base.Module, int64, int64)
//go:linkname Fn7667 github.com/goccy/linuxwasm2go/p137.Fn7667
func Fn7667(*base.Module, int64, int32) int64
//go:linkname Fn7668 github.com/goccy/linuxwasm2go/p135.Fn7668
func Fn7668(*base.Module, int64, int32) int64
//go:linkname Fn7670 github.com/goccy/linuxwasm2go/p131.Fn7670
func Fn7670(*base.Module, int64, int64) int32
//go:linkname Fn7671 github.com/goccy/linuxwasm2go/p130.Fn7671
func Fn7671(*base.Module, int64, int64, int32) int64
//go:linkname Fn7733 github.com/goccy/linuxwasm2go/p119.Fn7733
func Fn7733(*base.Module, int64, int64)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8018 github.com/goccy/linuxwasm2go/p135.Fn8018
func Fn8018(*base.Module, int64, int32) int32
//go:linkname Fn8188 github.com/goccy/linuxwasm2go/p14.Fn8188
func Fn8188(*base.Module, int64) int64
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p114.Fn8192
func Fn8192(*base.Module, int64, int64, int64) int32
//go:linkname Fn8194 github.com/goccy/linuxwasm2go/p132.Fn8194
func Fn8194(*base.Module, int64, int64)
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p101.Fn8213
func Fn8213(*base.Module, int32, int32, int64, int64) int64
//go:linkname Fn8431 github.com/goccy/linuxwasm2go/p119.Fn8431
func Fn8431(*base.Module, int64, int32)
//go:linkname Fn8444 github.com/goccy/linuxwasm2go/p92.Fn8444
func Fn8444(*base.Module, int64, int32)
//go:linkname Fn8532 github.com/goccy/linuxwasm2go/p49.Fn8532
func Fn8532(*base.Module, int64, int64) int32
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p136.Fn8656
func Fn8656(*base.Module, int64)
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p132.Fn8664
func Fn8664(*base.Module, int32, int64, int64) int64
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p60.Fn8691
func Fn8691(*base.Module, int64, int64, int64) int64
//go:linkname Fn8696 github.com/goccy/linuxwasm2go/p61.Fn8696
func Fn8696(*base.Module, int64, int64) int64
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8721 github.com/goccy/linuxwasm2go/p76.Fn8721
func Fn8721(*base.Module, int64, int64) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8764 github.com/goccy/linuxwasm2go/p133.Fn8764
func Fn8764(*base.Module, int64) int32
//go:linkname Fn8791 github.com/goccy/linuxwasm2go/p129.Fn8791
func Fn8791(*base.Module, int64, int64) int64
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p125.Fn8792
func Fn8792(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn8828 github.com/goccy/linuxwasm2go/p134.Fn8828
func Fn8828(*base.Module, int64) int64
//go:linkname Fn8906 github.com/goccy/linuxwasm2go/p46.Fn8906
func Fn8906(*base.Module, int64, int32, int32, int64, int32, int64, int64, int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p130.Fn8916
func Fn8916(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn8920 github.com/goccy/linuxwasm2go/p122.Fn8920
func Fn8920(*base.Module, int64, int32) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p113.Fn8926
func Fn8926(*base.Module, int64, int64, int64) int64
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn10037 github.com/goccy/linuxwasm2go/p136.Fn10037
func Fn10037(*base.Module, int64, int64, int64)
//go:linkname Fn10050 github.com/goccy/linuxwasm2go/p136.Fn10050
func Fn10050(*base.Module, int64, int64, int64)
//go:linkname Fn10440 github.com/goccy/linuxwasm2go/p116.Fn10440
func Fn10440(*base.Module, int64) int32
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10631 github.com/goccy/linuxwasm2go/p110.Fn10631
func Fn10631(*base.Module, int64, int64, int32) int64
//go:linkname Fn10633 github.com/goccy/linuxwasm2go/p50.Fn10633
func Fn10633(*base.Module, int64, int64, int64, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p131.Fn10634
func Fn10634(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn10642 github.com/goccy/linuxwasm2go/p116.Fn10642
func Fn10642(*base.Module, int64, int32) int64
//go:linkname Fn10655 github.com/goccy/linuxwasm2go/p98.Fn10655
func Fn10655(*base.Module, int64, int64)
//go:linkname Fn10696 github.com/goccy/linuxwasm2go/p103.Fn10696
func Fn10696(*base.Module, int64, int32, int64, int32, int32)
//go:linkname Fn10808 github.com/goccy/linuxwasm2go/p106.Fn10808
func Fn10808(*base.Module, int64, int32, int32, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn10815 github.com/goccy/linuxwasm2go/p119.Fn10815
func Fn10815(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn11713 github.com/goccy/linuxwasm2go/p118.Fn11713
func Fn11713(*base.Module, int64, int32, int64) int32
//go:linkname Fn11769 github.com/goccy/linuxwasm2go/p83.Fn11769
func Fn11769(*base.Module, int64, int64)
//go:linkname Fn11770 github.com/goccy/linuxwasm2go/p93.Fn11770
func Fn11770(*base.Module, int64, int64) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p73.Fn11772
func Fn11772(*base.Module, int64, int32) int32
//go:linkname Fn11792 github.com/goccy/linuxwasm2go/p115.Fn11792
func Fn11792(*base.Module, int64, int64) int32
//go:linkname Fn11811 github.com/goccy/linuxwasm2go/p132.Fn11811
func Fn11811(*base.Module, int64, int32)
//go:linkname Fn11867 github.com/goccy/linuxwasm2go/p126.Fn11867
func Fn11867(*base.Module, int64) int32
//go:linkname Fn11964 github.com/goccy/linuxwasm2go/p121.Fn11964
func Fn11964(*base.Module, int64, int32)
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12055 github.com/goccy/linuxwasm2go/p101.Fn12055
func Fn12055(*base.Module, int64, int64)
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12090 github.com/goccy/linuxwasm2go/p134.Fn12090
func Fn12090(*base.Module, int64, int32)
//go:linkname Fn12224 github.com/goccy/linuxwasm2go/p136.Fn12224
func Fn12224(*base.Module, int64) int32
//go:linkname Fn12241 github.com/goccy/linuxwasm2go/p136.Fn12241
func Fn12241(*base.Module, int64, int64, int64)
//go:linkname Fn12243 github.com/goccy/linuxwasm2go/p104.Fn12243
func Fn12243(*base.Module, int64, int64, int64)
//go:linkname Fn12264 github.com/goccy/linuxwasm2go/p79.Fn12264
func Fn12264(*base.Module, int64, int64, int64) int32
//go:linkname Fn12265 github.com/goccy/linuxwasm2go/p79.Fn12265
func Fn12265(*base.Module, int64, int32, int64) int32
//go:linkname Fn12319 github.com/goccy/linuxwasm2go/p94.Fn12319
func Fn12319(*base.Module, int64)
//go:linkname Fn12511 github.com/goccy/linuxwasm2go/p58.Fn12511
func Fn12511(*base.Module, int64, int64, int32, int32, int32, int64, int64, int64, int64) int32
//go:linkname Fn12529 github.com/goccy/linuxwasm2go/p103.Fn12529
func Fn12529(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12798 github.com/goccy/linuxwasm2go/p129.Fn12798
func Fn12798(*base.Module, int64)
//go:linkname Fn12974 github.com/goccy/linuxwasm2go/p71.Fn12974
func Fn12974(*base.Module, int64, int32) int64
//go:linkname Fn12978 github.com/goccy/linuxwasm2go/p111.Fn12978
func Fn12978(*base.Module, int64, int64, int32)
//go:linkname Fn12979 github.com/goccy/linuxwasm2go/p112.Fn12979
func Fn12979(*base.Module, int64, int64)
//go:linkname Fn12982 github.com/goccy/linuxwasm2go/p79.Fn12982
func Fn12982(*base.Module, int64) int32
//go:linkname Fn12988 github.com/goccy/linuxwasm2go/p118.Fn12988
func Fn12988(*base.Module, int64, int32)
//go:linkname Fn13104 github.com/goccy/linuxwasm2go/p89.Fn13104
func Fn13104(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p133.Fn13117
func Fn13117(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn13119 github.com/goccy/linuxwasm2go/p73.Fn13119
func Fn13119(*base.Module, int64, int32) int32
//go:linkname Fn13341 github.com/goccy/linuxwasm2go/p86.Fn13341
func Fn13341(*base.Module, int64, int64, int32, int32, int64, int32) int32
//go:linkname Fn13479 github.com/goccy/linuxwasm2go/p59.Fn13479
func Fn13479(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn14025 github.com/goccy/linuxwasm2go/p136.Fn14025
func Fn14025(*base.Module, int64, int64, int64) int32
//go:linkname Fn14063 github.com/goccy/linuxwasm2go/p87.Fn14063
func Fn14063(*base.Module, int64)
//go:linkname Fn14470 github.com/goccy/linuxwasm2go/p126.Fn14470
func Fn14470(*base.Module, int64)
//go:linkname Fn14565 github.com/goccy/linuxwasm2go/p94.Fn14565
func Fn14565(*base.Module, int64, int64, int32)
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p69.Fn14571
func Fn14571(*base.Module, int64, int64, int32, int32, int32) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p66.Fn14645
func Fn14645(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn16246 github.com/goccy/linuxwasm2go/p126.Fn16246
func Fn16246(*base.Module, int64, int64) int64
//go:linkname Fn16249 github.com/goccy/linuxwasm2go/p118.Fn16249
func Fn16249(*base.Module, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16259 github.com/goccy/linuxwasm2go/p65.Fn16259
func Fn16259(*base.Module, int64, int64, int64, int64, int32) int32
//go:linkname Fn16262 github.com/goccy/linuxwasm2go/p80.Fn16262
func Fn16262(*base.Module, int64, int64) int64
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16346 github.com/goccy/linuxwasm2go/p103.Fn16346
func Fn16346(*base.Module, int64, int64) int64
//go:linkname Fn16362 github.com/goccy/linuxwasm2go/p118.Fn16362
func Fn16362(*base.Module, int64, int64, int64, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16379 github.com/goccy/linuxwasm2go/p134.Fn16379
func Fn16379(*base.Module, int64) int64
//go:linkname Fn16380 github.com/goccy/linuxwasm2go/p136.Fn16380
func Fn16380(*base.Module, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16415 github.com/goccy/linuxwasm2go/p23.Fn16415
func Fn16415(*base.Module, int64, int64, int32) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16432 github.com/goccy/linuxwasm2go/p137.Fn16432
func Fn16432(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16459 github.com/goccy/linuxwasm2go/p118.Fn16459
func Fn16459(*base.Module, int64, int64) int64
//go:linkname Fn16462 github.com/goccy/linuxwasm2go/p108.Fn16462
func Fn16462(*base.Module, int64, int32) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17691 github.com/goccy/linuxwasm2go/p65.Fn17691
func Fn17691(*base.Module, int64, int64)
//go:linkname Fn17692 github.com/goccy/linuxwasm2go/p8.Fn17692
func Fn17692(*base.Module, int64, int64)
