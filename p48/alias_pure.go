//go:build !(linux || darwin) || !arm64 && !amd64

package p48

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
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p134.Fn266
func Fn266(*base.Module, int64)
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p129.Fn278
func Fn278(*base.Module, int64, int64, int64) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn357 github.com/goccy/linuxwasm2go/p133.Fn357
func Fn357(*base.Module, int64, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p130.Fn724
func Fn724(*base.Module, int32, int64, int64) int32
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn734 github.com/goccy/linuxwasm2go/p100.Fn734
func Fn734(*base.Module, int64, int32, int64) int32
//go:linkname Fn754 github.com/goccy/linuxwasm2go/p133.Fn754
func Fn754(*base.Module, int64) int32
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p134.Fn837
func Fn837(*base.Module, int64)
//go:linkname Fn867 github.com/goccy/linuxwasm2go/p117.Fn867
func Fn867(*base.Module, int64, int64, int32) int32
//go:linkname Fn980 github.com/goccy/linuxwasm2go/p123.Fn980
func Fn980(*base.Module, int64)
//go:linkname Fn985 github.com/goccy/linuxwasm2go/p92.Fn985
func Fn985(*base.Module) int64
//go:linkname Fn987 github.com/goccy/linuxwasm2go/p88.Fn987
func Fn987(*base.Module, int64) int32
//go:linkname Fn1053 github.com/goccy/linuxwasm2go/p126.Fn1053
func Fn1053(*base.Module, int64, int64) int64
//go:linkname Fn1058 github.com/goccy/linuxwasm2go/p63.Fn1058
func Fn1058(*base.Module, int64, int32, int32) int32
//go:linkname Fn1061 github.com/goccy/linuxwasm2go/p135.Fn1061
func Fn1061(*base.Module, int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p64.Fn1073
func Fn1073(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p135.Fn1087
func Fn1087(*base.Module, int64)
//go:linkname Fn1094 github.com/goccy/linuxwasm2go/p138.Fn1094
func Fn1094(*base.Module, int64, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p67.Fn1158
func Fn1158(*base.Module, int64, int64) int64
//go:linkname Fn1170 github.com/goccy/linuxwasm2go/p101.Fn1170
func Fn1170(*base.Module, int64) int32
//go:linkname Fn1171 github.com/goccy/linuxwasm2go/p113.Fn1171
func Fn1171(*base.Module, int64, int64) int32
//go:linkname Fn1189 github.com/goccy/linuxwasm2go/p45.Fn1189
func Fn1189(*base.Module, int64, int64, int32)
//go:linkname Fn1208 github.com/goccy/linuxwasm2go/p66.Fn1208
func Fn1208(*base.Module, int64, int64)
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p79.Fn1242
func Fn1242(*base.Module, int64, int64, int64)
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p105.Fn1373
func Fn1373(*base.Module, int64, int64, int32) int64
//go:linkname Fn1375 github.com/goccy/linuxwasm2go/p114.Fn1375
func Fn1375(*base.Module, int64)
//go:linkname Fn1391 github.com/goccy/linuxwasm2go/p105.Fn1391
func Fn1391(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1394 github.com/goccy/linuxwasm2go/p131.Fn1394
func Fn1394(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p134.Fn1406
func Fn1406(*base.Module, int64, int64)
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
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p135.Fn1493
func Fn1493(*base.Module, int64)
//go:linkname Fn1494 github.com/goccy/linuxwasm2go/p132.Fn1494
func Fn1494(*base.Module, int64) int32
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p131.Fn1500
func Fn1500(*base.Module, int64, int64) int32
//go:linkname Fn1502 github.com/goccy/linuxwasm2go/p131.Fn1502
func Fn1502(*base.Module, int64, int64) int32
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
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1535 github.com/goccy/linuxwasm2go/p132.Fn1535
func Fn1535(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1537 github.com/goccy/linuxwasm2go/p137.Fn1537
func Fn1537(*base.Module, int64)
//go:linkname Fn1538 github.com/goccy/linuxwasm2go/p137.Fn1538
func Fn1538(*base.Module, int64)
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
//go:linkname Fn1899 github.com/goccy/linuxwasm2go/p138.Fn1899
func Fn1899(*base.Module, int64, int64) int32
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p133.Fn1925
func Fn1925(*base.Module, int32) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p127.Fn2628
func Fn2628(*base.Module, int64)
//go:linkname Fn2630 github.com/goccy/linuxwasm2go/p135.Fn2630
func Fn2630(*base.Module, int64)
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p138.Fn2706
func Fn2706(*base.Module, int64, int32)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p88.Fn2707
func Fn2707(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn2715 github.com/goccy/linuxwasm2go/p83.Fn2715
func Fn2715(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2988 github.com/goccy/linuxwasm2go/p135.Fn2988
func Fn2988(*base.Module, int64) int64
//go:linkname Fn3125 github.com/goccy/linuxwasm2go/p87.Fn3125
func Fn3125(*base.Module, int64, int64, int64, int64, int32, int32) int64
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p85.Fn3392
func Fn3392(*base.Module, int64, int32, int32)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p78.Fn3405
func Fn3405(*base.Module, int64, int32, int32)
//go:linkname Fn3408 github.com/goccy/linuxwasm2go/p89.Fn3408
func Fn3408(*base.Module, int64, int32) int32
//go:linkname Fn3415 github.com/goccy/linuxwasm2go/p35.Fn3415
func Fn3415(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn3423 github.com/goccy/linuxwasm2go/p132.Fn3423
func Fn3423(*base.Module, int32, int32, int32) int64
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p87.Fn3507
func Fn3507(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3515 github.com/goccy/linuxwasm2go/p95.Fn3515
func Fn3515(*base.Module, int64, int64, int32) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3761 github.com/goccy/linuxwasm2go/p111.Fn3761
func Fn3761(*base.Module, int64, int32)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p101.Fn3837
func Fn3837(*base.Module, int64, int64, int64, int64)
//go:linkname Fn3838 github.com/goccy/linuxwasm2go/p55.Fn3838
func Fn3838(*base.Module, int64, int64, int32) int64
//go:linkname Fn3840 github.com/goccy/linuxwasm2go/p79.Fn3840
func Fn3840(*base.Module, int64, int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p133.Fn3999
func Fn3999(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p131.Fn4481
func Fn4481(*base.Module, int64, int64) int32
//go:linkname Fn4488 github.com/goccy/linuxwasm2go/p137.Fn4488
func Fn4488(*base.Module, int32) int32
//go:linkname Fn4491 github.com/goccy/linuxwasm2go/p135.Fn4491
func Fn4491(*base.Module, int32, int64)
//go:linkname Fn4496 github.com/goccy/linuxwasm2go/p126.Fn4496
func Fn4496(*base.Module, int64, int32, int32) int64
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5024 github.com/goccy/linuxwasm2go/p59.Fn5024
func Fn5024(*base.Module, int64, int64, int32, int64, int64) int32
//go:linkname Fn5411 github.com/goccy/linuxwasm2go/p125.Fn5411
func Fn5411(*base.Module, int64, int64, int64)
//go:linkname Fn5417 github.com/goccy/linuxwasm2go/p125.Fn5417
func Fn5417(*base.Module, int64, int64, int32) int64
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p103.Fn5418
func Fn5418(*base.Module, int64, int64, int64, int64, int64, int64)
//go:linkname Fn5843 github.com/goccy/linuxwasm2go/p131.Fn5843
func Fn5843(*base.Module, int64, int64) int32
//go:linkname Fn5847 github.com/goccy/linuxwasm2go/p137.Fn5847
func Fn5847(*base.Module, int64, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p126.Fn5874
func Fn5874(*base.Module, int64, int64)
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p129.Fn7830
func Fn7830(*base.Module, int64, int64)
//go:linkname Fn7835 github.com/goccy/linuxwasm2go/p68.Fn7835
func Fn7835(*base.Module, int64, int64, int32, int32, int64, int32, int64) int64
//go:linkname Fn7836 github.com/goccy/linuxwasm2go/p124.Fn7836
func Fn7836(*base.Module, int64, int64) int32
//go:linkname Fn7837 github.com/goccy/linuxwasm2go/p113.Fn7837
func Fn7837(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn7840 github.com/goccy/linuxwasm2go/p129.Fn7840
func Fn7840(*base.Module, int64)
//go:linkname Fn7858 github.com/goccy/linuxwasm2go/p70.Fn7858
func Fn7858(*base.Module, int64, int64) int32
//go:linkname Fn7861 github.com/goccy/linuxwasm2go/p27.Fn7861
func Fn7861(*base.Module, int64, int64, int64) int32
//go:linkname Fn7865 github.com/goccy/linuxwasm2go/p103.Fn7865
func Fn7865(*base.Module, int64, int64) int32
//go:linkname Fn7893 github.com/goccy/linuxwasm2go/p108.Fn7893
func Fn7893(*base.Module, int64, int64, int32) int32
//go:linkname Fn7894 github.com/goccy/linuxwasm2go/p134.Fn7894
func Fn7894(*base.Module, int64) int32
//go:linkname Fn7895 github.com/goccy/linuxwasm2go/p98.Fn7895
func Fn7895(*base.Module, int64, int64) int32
//go:linkname Fn7898 github.com/goccy/linuxwasm2go/p98.Fn7898
func Fn7898(*base.Module, int64) int64
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p57.Fn7901
func Fn7901(*base.Module, int32, int64, int32) int64
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8036 github.com/goccy/linuxwasm2go/p135.Fn8036
func Fn8036(*base.Module, int64, int64)
//go:linkname Fn8062 github.com/goccy/linuxwasm2go/p86.Fn8062
func Fn8062(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn8065 github.com/goccy/linuxwasm2go/p134.Fn8065
func Fn8065(*base.Module, int64)
//go:linkname Fn8265 github.com/goccy/linuxwasm2go/p102.Fn8265
func Fn8265(*base.Module, int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p135.Fn8299
func Fn8299(*base.Module, int32) int32
//go:linkname Fn8313 github.com/goccy/linuxwasm2go/p109.Fn8313
func Fn8313(*base.Module, int64)
//go:linkname Fn8527 github.com/goccy/linuxwasm2go/p126.Fn8527
func Fn8527(*base.Module, int64) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p73.Fn8663
func Fn8663(*base.Module, int64)
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p130.Fn8669
func Fn8669(*base.Module, int64, int32, int32)
//go:linkname Fn8721 github.com/goccy/linuxwasm2go/p76.Fn8721
func Fn8721(*base.Module, int64, int64) int64
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
//go:linkname Fn8739 github.com/goccy/linuxwasm2go/p135.Fn8739
func Fn8739(*base.Module, int64, int32)
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p79.Fn8747
func Fn8747(*base.Module, int64, int64) int32
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8763 github.com/goccy/linuxwasm2go/p126.Fn8763
func Fn8763(*base.Module, int64, int64) int32
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8766 github.com/goccy/linuxwasm2go/p134.Fn8766
func Fn8766(*base.Module, int64, int64, int64) int64
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8833 github.com/goccy/linuxwasm2go/p134.Fn8833
func Fn8833(*base.Module, int64)
//go:linkname Fn8834 github.com/goccy/linuxwasm2go/p134.Fn8834
func Fn8834(*base.Module, int64, int64)
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p85.Fn8838
func Fn8838(*base.Module, int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p116.Fn8927
func Fn8927(*base.Module, int64, int64) int64
//go:linkname Fn9065 github.com/goccy/linuxwasm2go/p118.Fn9065
func Fn9065(*base.Module, int64, int32) int32
//go:linkname Fn9123 github.com/goccy/linuxwasm2go/p137.Fn9123
func Fn9123(*base.Module, int64) int32
//go:linkname Fn9134 github.com/goccy/linuxwasm2go/p86.Fn9134
func Fn9134(*base.Module, int64, int64, int32) int32
//go:linkname Fn9176 github.com/goccy/linuxwasm2go/p136.Fn9176
func Fn9176(*base.Module, int64) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p135.Fn9178
func Fn9178(*base.Module, int64)
//go:linkname Fn9184 github.com/goccy/linuxwasm2go/p121.Fn9184
func Fn9184(*base.Module, int64, int32) int32
//go:linkname Fn9375 github.com/goccy/linuxwasm2go/p104.Fn9375
func Fn9375(*base.Module) int32
//go:linkname Fn9413 github.com/goccy/linuxwasm2go/p112.Fn9413
func Fn9413(*base.Module, int64) int64
//go:linkname Fn9415 github.com/goccy/linuxwasm2go/p136.Fn9415
func Fn9415(*base.Module, int64)
//go:linkname Fn9416 github.com/goccy/linuxwasm2go/p125.Fn9416
func Fn9416(*base.Module, int64)
//go:linkname Fn9425 github.com/goccy/linuxwasm2go/p43.Fn9425
func Fn9425(*base.Module, int64) int32
//go:linkname Fn9426 github.com/goccy/linuxwasm2go/p45.Fn9426
func Fn9426(*base.Module, int64) int32
//go:linkname Fn9427 github.com/goccy/linuxwasm2go/p132.Fn9427
func Fn9427(*base.Module, int64) int32
//go:linkname Fn9436 github.com/goccy/linuxwasm2go/p36.Fn9436
func Fn9436(*base.Module, int64, int64, int64, int64, int64, int32) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p101.Fn9444
func Fn9444(*base.Module, int64)
//go:linkname Fn9446 github.com/goccy/linuxwasm2go/p133.Fn9446
func Fn9446(*base.Module, int64) int64
//go:linkname Fn9634 github.com/goccy/linuxwasm2go/p132.Fn9634
func Fn9634(*base.Module, int64)
//go:linkname Fn9707 github.com/goccy/linuxwasm2go/p121.Fn9707
func Fn9707(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn9709 github.com/goccy/linuxwasm2go/p135.Fn9709
func Fn9709(*base.Module, int64, int32, int64, int64)
//go:linkname Fn10031 github.com/goccy/linuxwasm2go/p122.Fn10031
func Fn10031(*base.Module, int64)
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10110 github.com/goccy/linuxwasm2go/p120.Fn10110
func Fn10110(*base.Module, int64, int64, int64) int32
//go:linkname Fn10114 github.com/goccy/linuxwasm2go/p104.Fn10114
func Fn10114(*base.Module, int64)
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p99.Fn10442
func Fn10442(*base.Module, int64)
//go:linkname Fn10484 github.com/goccy/linuxwasm2go/p129.Fn10484
func Fn10484(*base.Module, int64) int64
//go:linkname Fn11584 github.com/goccy/linuxwasm2go/p104.Fn11584
func Fn11584(*base.Module, int64)
//go:linkname Fn11587 github.com/goccy/linuxwasm2go/p97.Fn11587
func Fn11587(*base.Module, int64, int64, int64)
//go:linkname Fn11675 github.com/goccy/linuxwasm2go/p103.Fn11675
func Fn11675(*base.Module, int64, int32, int32) int32
//go:linkname Fn11676 github.com/goccy/linuxwasm2go/p108.Fn11676
func Fn11676(*base.Module, int64)
//go:linkname Fn11689 github.com/goccy/linuxwasm2go/p68.Fn11689
func Fn11689(*base.Module, int64, int64) int32
//go:linkname Fn11693 github.com/goccy/linuxwasm2go/p76.Fn11693
func Fn11693(*base.Module, int64, int64)
//go:linkname Fn11700 github.com/goccy/linuxwasm2go/p89.Fn11700
func Fn11700(*base.Module, int64)
//go:linkname Fn11714 github.com/goccy/linuxwasm2go/p50.Fn11714
func Fn11714(*base.Module, int64, int64) int32
//go:linkname Fn11715 github.com/goccy/linuxwasm2go/p100.Fn11715
func Fn11715(*base.Module, int64, int64) int64
//go:linkname Fn11716 github.com/goccy/linuxwasm2go/p100.Fn11716
func Fn11716(*base.Module, int64, int64) int32
//go:linkname Fn11720 github.com/goccy/linuxwasm2go/p102.Fn11720
func Fn11720(*base.Module, int64, int64) int32
//go:linkname Fn11721 github.com/goccy/linuxwasm2go/p77.Fn11721
func Fn11721(*base.Module, int64, int64) int32
//go:linkname Fn11729 github.com/goccy/linuxwasm2go/p29.Fn11729
func Fn11729(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn11735 github.com/goccy/linuxwasm2go/p98.Fn11735
func Fn11735(*base.Module, int64, int32, int64) int32
//go:linkname Fn11764 github.com/goccy/linuxwasm2go/p122.Fn11764
func Fn11764(*base.Module, int64, int64) int32
//go:linkname Fn11765 github.com/goccy/linuxwasm2go/p113.Fn11765
func Fn11765(*base.Module, int64) int64
//go:linkname Fn11766 github.com/goccy/linuxwasm2go/p100.Fn11766
func Fn11766(*base.Module, int64, int64) int64
//go:linkname Fn11775 github.com/goccy/linuxwasm2go/p105.Fn11775
func Fn11775(*base.Module, int64, int64) int32
//go:linkname Fn11792 github.com/goccy/linuxwasm2go/p115.Fn11792
func Fn11792(*base.Module, int64, int64) int32
//go:linkname Fn11793 github.com/goccy/linuxwasm2go/p62.Fn11793
func Fn11793(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn11811 github.com/goccy/linuxwasm2go/p132.Fn11811
func Fn11811(*base.Module, int64, int32)
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12088 github.com/goccy/linuxwasm2go/p130.Fn12088
func Fn12088(*base.Module, int64, int32) int64
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p136.Fn12284
func Fn12284(*base.Module, int64, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p138.Fn12552
func Fn12552(*base.Module) int32
//go:linkname Fn12809 github.com/goccy/linuxwasm2go/p62.Fn12809
func Fn12809(*base.Module, int64, int64) int32
//go:linkname Fn13943 github.com/goccy/linuxwasm2go/p62.Fn13943
func Fn13943(*base.Module, int64, int64, int64) int64
//go:linkname Fn14037 github.com/goccy/linuxwasm2go/p106.Fn14037
func Fn14037(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn14038 github.com/goccy/linuxwasm2go/p44.Fn14038
func Fn14038(*base.Module, int64, int64, int64, int64, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn14039 github.com/goccy/linuxwasm2go/p60.Fn14039
func Fn14039(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn14045 github.com/goccy/linuxwasm2go/p99.Fn14045
func Fn14045(*base.Module, int64, int64, int64) int32
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p85.Fn14140
func Fn14140(*base.Module, int64)
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p119.Fn14151
func Fn14151(*base.Module, int64)
//go:linkname Fn14161 github.com/goccy/linuxwasm2go/p78.Fn14161
func Fn14161(*base.Module, int64)
//go:linkname Fn14170 github.com/goccy/linuxwasm2go/p137.Fn14170
func Fn14170(*base.Module, int64, int32)
//go:linkname Fn14243 github.com/goccy/linuxwasm2go/p49.Fn14243
func Fn14243(*base.Module, int64, int64, int32) int32
//go:linkname Fn14252 github.com/goccy/linuxwasm2go/p103.Fn14252
func Fn14252(*base.Module, int64)
//go:linkname Fn14257 github.com/goccy/linuxwasm2go/p114.Fn14257
func Fn14257(*base.Module, int64, int64) int32
//go:linkname Fn14378 github.com/goccy/linuxwasm2go/p83.Fn14378
func Fn14378(*base.Module, int64, int32, int32, int32, int32, int32, int64) int64
//go:linkname Fn14382 github.com/goccy/linuxwasm2go/p72.Fn14382
func Fn14382(*base.Module, int64, int64, int64) int32
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16263 github.com/goccy/linuxwasm2go/p129.Fn16263
func Fn16263(*base.Module, int64, int64) int64
//go:linkname Fn16274 github.com/goccy/linuxwasm2go/p129.Fn16274
func Fn16274(*base.Module, int64, int64)
//go:linkname Fn16275 github.com/goccy/linuxwasm2go/p72.Fn16275
func Fn16275(*base.Module, int64)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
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
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
//go:linkname Fn17804 github.com/goccy/linuxwasm2go/p93.Fn17804
func Fn17804(*base.Module, int64, int64)
