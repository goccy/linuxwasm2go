//go:build !(linux || darwin) || !arm64 && !amd64

package p51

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
//go:linkname Fn171 github.com/goccy/linuxwasm2go/p104.Fn171
func Fn171(*base.Module, int64, int64)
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
//go:linkname Fn478 github.com/goccy/linuxwasm2go/p134.Fn478
func Fn478(*base.Module)
//go:linkname Fn480 github.com/goccy/linuxwasm2go/p133.Fn480
func Fn480(*base.Module, int32)
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn762 github.com/goccy/linuxwasm2go/p95.Fn762
func Fn762(*base.Module, int64, int64, int64) int64
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p100.Fn763
func Fn763(*base.Module, int64)
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p79.Fn770
func Fn770(*base.Module, int64)
//go:linkname Fn777 github.com/goccy/linuxwasm2go/p112.Fn777
func Fn777(*base.Module, int64, int32)
//go:linkname Fn778 github.com/goccy/linuxwasm2go/p120.Fn778
func Fn778(*base.Module, int64, int32) int32
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p136.Fn917
func Fn917(*base.Module, int64, int64, int32, int64, int64) int64
//go:linkname Fn919 github.com/goccy/linuxwasm2go/p129.Fn919
func Fn919(*base.Module, int64, int64)
//go:linkname Fn936 github.com/goccy/linuxwasm2go/p124.Fn936
func Fn936(*base.Module, int64, int64)
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1399 github.com/goccy/linuxwasm2go/p127.Fn1399
func Fn1399(*base.Module, int64)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p136.Fn1409
func Fn1409(*base.Module, int64, int32)
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p118.Fn1410
func Fn1410(*base.Module, int64, int64, int32) int64
//go:linkname Fn1444 github.com/goccy/linuxwasm2go/p112.Fn1444
func Fn1444(*base.Module, int64, int32, int32)
//go:linkname Fn1450 github.com/goccy/linuxwasm2go/p135.Fn1450
func Fn1450(*base.Module, int64) int64
//go:linkname Fn1451 github.com/goccy/linuxwasm2go/p135.Fn1451
func Fn1451(*base.Module, int64, int64)
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
//go:linkname Fn1487 github.com/goccy/linuxwasm2go/p137.Fn1487
func Fn1487(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p135.Fn1493
func Fn1493(*base.Module, int64)
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1514 github.com/goccy/linuxwasm2go/p76.Fn1514
func Fn1514(*base.Module, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1524 github.com/goccy/linuxwasm2go/p137.Fn1524
func Fn1524(*base.Module, int64, int32, int32) int32
//go:linkname Fn1530 github.com/goccy/linuxwasm2go/p134.Fn1530
func Fn1530(*base.Module, int64)
//go:linkname Fn1531 github.com/goccy/linuxwasm2go/p136.Fn1531
func Fn1531(*base.Module, int64) int32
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
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p71.Fn1646
func Fn1646(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1963 github.com/goccy/linuxwasm2go/p118.Fn1963
func Fn1963(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p127.Fn1986
func Fn1986(*base.Module, int64)
//go:linkname Fn2172 github.com/goccy/linuxwasm2go/p131.Fn2172
func Fn2172(*base.Module) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p87.Fn2314
func Fn2314(*base.Module, int64)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p109.Fn2695
func Fn2695(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p114.Fn2793
func Fn2793(*base.Module, int64, int64) int32
//go:linkname Fn2800 github.com/goccy/linuxwasm2go/p131.Fn2800
func Fn2800(*base.Module, int64)
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p136.Fn2803
func Fn2803(*base.Module, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p136.Fn2843
func Fn2843(*base.Module, int64)
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p103.Fn2857
func Fn2857(*base.Module, int64, int64, int64) int32
//go:linkname Fn2863 github.com/goccy/linuxwasm2go/p89.Fn2863
func Fn2863(*base.Module, int64) int64
//go:linkname Fn2873 github.com/goccy/linuxwasm2go/p25.Fn2873
func Fn2873(*base.Module, int64, int64)
//go:linkname Fn2874 github.com/goccy/linuxwasm2go/p88.Fn2874
func Fn2874(*base.Module, int64, int64, int64, int32)
//go:linkname Fn3007 github.com/goccy/linuxwasm2go/p123.Fn3007
func Fn3007(*base.Module, int64, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3048 github.com/goccy/linuxwasm2go/p135.Fn3048
func Fn3048(*base.Module, int64) int64
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3124 github.com/goccy/linuxwasm2go/p106.Fn3124
func Fn3124(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn3130 github.com/goccy/linuxwasm2go/p119.Fn3130
func Fn3130(*base.Module, int64, int32, int32, int32, int32, int32) int32
//go:linkname Fn3410 github.com/goccy/linuxwasm2go/p119.Fn3410
func Fn3410(*base.Module, int64, int32, int64, int32, int32, int64) int32
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p97.Fn3494
func Fn3494(*base.Module, int64, int64, int32) int64
//go:linkname Fn3495 github.com/goccy/linuxwasm2go/p96.Fn3495
func Fn3495(*base.Module, int64, int32, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p87.Fn3507
func Fn3507(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p97.Fn3509
func Fn3509(*base.Module, int64, int32, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3518 github.com/goccy/linuxwasm2go/p60.Fn3518
func Fn3518(*base.Module, int64, int64, int64)
//go:linkname Fn3731 github.com/goccy/linuxwasm2go/p92.Fn3731
func Fn3731(*base.Module, int64, int64, int64) int64
//go:linkname Fn3992 github.com/goccy/linuxwasm2go/p126.Fn3992
func Fn3992(*base.Module, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4500 github.com/goccy/linuxwasm2go/p131.Fn4500
func Fn4500(*base.Module, int32) int64
//go:linkname Fn4527 github.com/goccy/linuxwasm2go/p121.Fn4527
func Fn4527(*base.Module, int64) int32
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p95.Fn5065
func Fn5065(*base.Module, int64, int32, int64, int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p50.Fn5066
func Fn5066(*base.Module, int32, int64, int32, int64, int64, int64, int32)
//go:linkname Fn5247 github.com/goccy/linuxwasm2go/p116.Fn5247
func Fn5247(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p104.Fn5248
func Fn5248(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn5250 github.com/goccy/linuxwasm2go/p84.Fn5250
func Fn5250(*base.Module, int64)
//go:linkname Fn5843 github.com/goccy/linuxwasm2go/p131.Fn5843
func Fn5843(*base.Module, int64, int64) int32
//go:linkname Fn6658 github.com/goccy/linuxwasm2go/p113.Fn6658
func Fn6658(*base.Module, int64, int64, int64)
//go:linkname Fn6676 github.com/goccy/linuxwasm2go/p65.Fn6676
func Fn6676(*base.Module, int64, int64, int64) int32
//go:linkname Fn7110 github.com/goccy/linuxwasm2go/p91.Fn7110
func Fn7110(*base.Module, int64)
//go:linkname Fn7112 github.com/goccy/linuxwasm2go/p121.Fn7112
func Fn7112(*base.Module, int64, int32)
//go:linkname Fn7222 github.com/goccy/linuxwasm2go/p60.Fn7222
func Fn7222(*base.Module, int64, int64, int64) int64
//go:linkname Fn7224 github.com/goccy/linuxwasm2go/p79.Fn7224
func Fn7224(*base.Module, int64, int64, int32) int32
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn7962 github.com/goccy/linuxwasm2go/p135.Fn7962
func Fn7962(*base.Module, int32) int32
//go:linkname Fn7980 github.com/goccy/linuxwasm2go/p134.Fn7980
func Fn7980(*base.Module, int64, int64, int64) int32
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p129.Fn8247
func Fn8247(*base.Module, int64, int64) int64
//go:linkname Fn8248 github.com/goccy/linuxwasm2go/p73.Fn8248
func Fn8248(*base.Module, int64, int32, int32, int32, int64) int64
//go:linkname Fn8251 github.com/goccy/linuxwasm2go/p117.Fn8251
func Fn8251(*base.Module, int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8320 github.com/goccy/linuxwasm2go/p133.Fn8320
func Fn8320(*base.Module, int64)
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p137.Fn8321
func Fn8321(*base.Module, int64)
//go:linkname Fn8661 github.com/goccy/linuxwasm2go/p39.Fn8661
func Fn8661(*base.Module, int64, int64, int64, int64)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p128.Fn8699
func Fn8699(*base.Module, int64, int64)
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p129.Fn8700
func Fn8700(*base.Module, int64, int64)
//go:linkname Fn8701 github.com/goccy/linuxwasm2go/p126.Fn8701
func Fn8701(*base.Module, int64, int64)
//go:linkname Fn8702 github.com/goccy/linuxwasm2go/p103.Fn8702
func Fn8702(*base.Module, int64, int64)
//go:linkname Fn8716 github.com/goccy/linuxwasm2go/p46.Fn8716
func Fn8716(*base.Module, int64, int64, int64, int32, int32, int64) int64
//go:linkname Fn8718 github.com/goccy/linuxwasm2go/p135.Fn8718
func Fn8718(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p121.Fn8918
func Fn8918(*base.Module, int64, int32) int32
//go:linkname Fn9371 github.com/goccy/linuxwasm2go/p112.Fn9371
func Fn9371(*base.Module, int64, int64)
//go:linkname Fn9374 github.com/goccy/linuxwasm2go/p103.Fn9374
func Fn9374(*base.Module) int32
//go:linkname Fn9377 github.com/goccy/linuxwasm2go/p135.Fn9377
func Fn9377(*base.Module, int32) int32
//go:linkname Fn9413 github.com/goccy/linuxwasm2go/p112.Fn9413
func Fn9413(*base.Module, int64) int64
//go:linkname Fn9415 github.com/goccy/linuxwasm2go/p136.Fn9415
func Fn9415(*base.Module, int64)
//go:linkname Fn9416 github.com/goccy/linuxwasm2go/p125.Fn9416
func Fn9416(*base.Module, int64)
//go:linkname Fn9417 github.com/goccy/linuxwasm2go/p106.Fn9417
func Fn9417(*base.Module, int64, int64) int64
//go:linkname Fn9418 github.com/goccy/linuxwasm2go/p98.Fn9418
func Fn9418(*base.Module, int64, int64) int64
//go:linkname Fn9421 github.com/goccy/linuxwasm2go/p93.Fn9421
func Fn9421(*base.Module, int64, int64) int64
//go:linkname Fn9426 github.com/goccy/linuxwasm2go/p45.Fn9426
func Fn9426(*base.Module, int64) int32
//go:linkname Fn9470 github.com/goccy/linuxwasm2go/p118.Fn9470
func Fn9470(*base.Module, int64) int64
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p137.Fn9471
func Fn9471(*base.Module, int64, int64)
//go:linkname Fn9472 github.com/goccy/linuxwasm2go/p128.Fn9472
func Fn9472(*base.Module, int64)
//go:linkname Fn9478 github.com/goccy/linuxwasm2go/p115.Fn9478
func Fn9478(*base.Module, int64, int64) int32
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9648 github.com/goccy/linuxwasm2go/p87.Fn9648
func Fn9648(*base.Module, int32, int32, int32, int32, int32, int32) int64
//go:linkname Fn9665 github.com/goccy/linuxwasm2go/p123.Fn9665
func Fn9665(*base.Module, int64, int64) int32
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn9722 github.com/goccy/linuxwasm2go/p138.Fn9722
func Fn9722(*base.Module, int64)
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn11994 github.com/goccy/linuxwasm2go/p102.Fn11994
func Fn11994(*base.Module, int64, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12054 github.com/goccy/linuxwasm2go/p65.Fn12054
func Fn12054(*base.Module, int64, int64) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12059 github.com/goccy/linuxwasm2go/p129.Fn12059
func Fn12059(*base.Module, int64, int32) int64
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12124 github.com/goccy/linuxwasm2go/p59.Fn12124
func Fn12124(*base.Module, int64, int64, int64, int32)
//go:linkname Fn12266 github.com/goccy/linuxwasm2go/p99.Fn12266
func Fn12266(*base.Module, int64, int64)
//go:linkname Fn12276 github.com/goccy/linuxwasm2go/p130.Fn12276
func Fn12276(*base.Module, int64)
//go:linkname Fn12287 github.com/goccy/linuxwasm2go/p75.Fn12287
func Fn12287(*base.Module, int64, int64) int64
//go:linkname Fn12291 github.com/goccy/linuxwasm2go/p125.Fn12291
func Fn12291(*base.Module, int64, int64) int64
//go:linkname Fn12296 github.com/goccy/linuxwasm2go/p122.Fn12296
func Fn12296(*base.Module, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12627 github.com/goccy/linuxwasm2go/p126.Fn12627
func Fn12627(*base.Module, int64) int32
//go:linkname Fn13038 github.com/goccy/linuxwasm2go/p104.Fn13038
func Fn13038(*base.Module, int64, int64) int32
//go:linkname Fn13055 github.com/goccy/linuxwasm2go/p69.Fn13055
func Fn13055(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn13056 github.com/goccy/linuxwasm2go/p50.Fn13056
func Fn13056(*base.Module, int64)
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p126.Fn13208
func Fn13208(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn13951 github.com/goccy/linuxwasm2go/p105.Fn13951
func Fn13951(*base.Module, int64, int64, int64)
//go:linkname Fn14098 github.com/goccy/linuxwasm2go/p104.Fn14098
func Fn14098(*base.Module, int64, int64, int64) int64
//go:linkname Fn14537 github.com/goccy/linuxwasm2go/p134.Fn14537
func Fn14537(*base.Module) int32
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16351 github.com/goccy/linuxwasm2go/p81.Fn16351
func Fn16351(*base.Module, int64, int32)
//go:linkname Fn16354 github.com/goccy/linuxwasm2go/p95.Fn16354
func Fn16354(*base.Module, int64, int32, int64)
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16390 github.com/goccy/linuxwasm2go/p101.Fn16390
func Fn16390(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn16408 github.com/goccy/linuxwasm2go/p136.Fn16408
func Fn16408(*base.Module, int64, int32, int64) int64
//go:linkname Fn16416 github.com/goccy/linuxwasm2go/p132.Fn16416
func Fn16416(*base.Module, int64, int64, int32, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16434 github.com/goccy/linuxwasm2go/p135.Fn16434
func Fn16434(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16435 github.com/goccy/linuxwasm2go/p136.Fn16435
func Fn16435(*base.Module, int64, int64, int64) int32
//go:linkname Fn16456 github.com/goccy/linuxwasm2go/p104.Fn16456
func Fn16456(*base.Module, int64, int64) int64
//go:linkname Fn16473 github.com/goccy/linuxwasm2go/p132.Fn16473
func Fn16473(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17924 github.com/goccy/linuxwasm2go/p34.Fn17924
func Fn17924(*base.Module, int64, int32)
//go:linkname Fn18011 github.com/goccy/linuxwasm2go/p84.Fn18011
func Fn18011(*base.Module, int64, int64, int64)
//go:linkname Fn18032 github.com/goccy/linuxwasm2go/p82.Fn18032
func Fn18032(*base.Module, int64, int64, int64)
//go:linkname Fn18064 github.com/goccy/linuxwasm2go/p86.Fn18064
func Fn18064(*base.Module, int64, int64)
//go:linkname Fn18083 github.com/goccy/linuxwasm2go/p98.Fn18083
func Fn18083(*base.Module, int64, int32, int32)
