//go:build !arm64 && (!amd64 || !amd64.v2)

package p5

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn199 github.com/goccy/linuxwasm2go/p104.Fn199
func Fn199(m *base.Module) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p62.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p101.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn239 github.com/goccy/linuxwasm2go/p4.Fn239
func Fn239(m *base.Module, l0 int64) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p74.Fn278
func Fn278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p99.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p98.Fn496
func Fn496(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p101.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p103.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn499 github.com/goccy/linuxwasm2go/p44.Fn499
func Fn499(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p98.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p105.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p35.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn559 github.com/goccy/linuxwasm2go/p77.Fn559
func Fn559(m *base.Module, l0 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn629 github.com/goccy/linuxwasm2go/p31.Fn629
func Fn629(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) int64
//go:linkname Fn702 github.com/goccy/linuxwasm2go/p104.Fn702
func Fn702(m *base.Module, l0 int64)
//go:linkname Fn703 github.com/goccy/linuxwasm2go/p61.Fn703
func Fn703(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p104.Fn707
func Fn707(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p99.Fn781
func Fn781(m *base.Module, l0 int32) int32
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p39.Fn802
func Fn802(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn817 github.com/goccy/linuxwasm2go/p104.Fn817
func Fn817(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn885 github.com/goccy/linuxwasm2go/p23.Fn885
func Fn885(m *base.Module)
//go:linkname Fn978 github.com/goccy/linuxwasm2go/p99.Fn978
func Fn978(m *base.Module, l0 int64)
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p99.Fn1029
func Fn1029(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p75.Fn1031
func Fn1031(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p69.Fn1033
func Fn1033(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1035 github.com/goccy/linuxwasm2go/p95.Fn1035
func Fn1035(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1036 github.com/goccy/linuxwasm2go/p104.Fn1036
func Fn1036(m *base.Module, l0 int64) int64
//go:linkname Fn1037 github.com/goccy/linuxwasm2go/p102.Fn1037
func Fn1037(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1068 github.com/goccy/linuxwasm2go/p65.Fn1068
func Fn1068(m *base.Module, l0 int64)
//go:linkname Fn1110 github.com/goccy/linuxwasm2go/p105.Fn1110
func Fn1110(m *base.Module, l0 int64)
//go:linkname Fn1111 github.com/goccy/linuxwasm2go/p104.Fn1111
func Fn1111(m *base.Module, l0 int64)
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p105.Fn1112
func Fn1112(m *base.Module, l0 int64)
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p104.Fn1114
func Fn1114(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p82.Fn1115
func Fn1115(m *base.Module, l0 int64)
//go:linkname Fn1129 github.com/goccy/linuxwasm2go/p104.Fn1129
func Fn1129(m *base.Module, l0 int64)
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p96.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p104.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p104.Fn1139
func Fn1139(m *base.Module, l0 int64)
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1146 github.com/goccy/linuxwasm2go/p78.Fn1146
func Fn1146(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1150 github.com/goccy/linuxwasm2go/p103.Fn1150
func Fn1150(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1213 github.com/goccy/linuxwasm2go/p104.Fn1213
func Fn1213(m *base.Module)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p104.Fn1214
func Fn1214(m *base.Module)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p49.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p47.Fn1239
func Fn1239(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1240 github.com/goccy/linuxwasm2go/p90.Fn1240
func Fn1240(m *base.Module, l0 int64)
//go:linkname Fn1246 github.com/goccy/linuxwasm2go/p105.Fn1246
func Fn1246(m *base.Module, l0 int64) int32
//go:linkname Fn1251 github.com/goccy/linuxwasm2go/p101.Fn1251
func Fn1251(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn1252 github.com/goccy/linuxwasm2go/p104.Fn1252
func Fn1252(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p27.Fn1259
func Fn1259(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p84.Fn1300
func Fn1300(m *base.Module)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p100.Fn1341
func Fn1341(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p76.Fn1376
func Fn1376(m *base.Module, l0 int64) int64
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p56.Fn1383
func Fn1383(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p92.Fn1384
func Fn1384(m *base.Module, l0 int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p90.Fn1393
func Fn1393(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1425 github.com/goccy/linuxwasm2go/p104.Fn1425
func Fn1425(m *base.Module) int64
//go:linkname Fn1429 github.com/goccy/linuxwasm2go/p53.Fn1429
func Fn1429(m *base.Module, l0 int32)
//go:linkname Fn1431 github.com/goccy/linuxwasm2go/p76.Fn1431
func Fn1431(m *base.Module, l0 int64)
//go:linkname Fn1442 github.com/goccy/linuxwasm2go/p104.Fn1442
func Fn1442(m *base.Module) int64
//go:linkname Fn1455 github.com/goccy/linuxwasm2go/p53.Fn1455
func Fn1455(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1600 github.com/goccy/linuxwasm2go/p88.Fn1600
func Fn1600(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1605 github.com/goccy/linuxwasm2go/p89.Fn1605
func Fn1605(m *base.Module, l0 int64)
//go:linkname Fn1606 github.com/goccy/linuxwasm2go/p95.Fn1606
func Fn1606(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1609 github.com/goccy/linuxwasm2go/p72.Fn1609
func Fn1609(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p102.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p105.Fn1620
func Fn1620(m *base.Module) int32
//go:linkname Fn1625 github.com/goccy/linuxwasm2go/p105.Fn1625
func Fn1625(m *base.Module)
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p55.Fn1700
func Fn1700(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p56.Fn1706
func Fn1706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1719 github.com/goccy/linuxwasm2go/p85.Fn1719
func Fn1719(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p86.Fn1721
func Fn1721(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1732 github.com/goccy/linuxwasm2go/p59.Fn1732
func Fn1732(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p100.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p100.Fn1973
func Fn1973(m *base.Module, l0 int64) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p83.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p105.Fn1986
func Fn1986(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2021 github.com/goccy/linuxwasm2go/p95.Fn2021
func Fn2021(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p88.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p104.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p43.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p102.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2309 github.com/goccy/linuxwasm2go/p51.Fn2309
func Fn2309(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p31.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2322 github.com/goccy/linuxwasm2go/p65.Fn2322
func Fn2322(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2323 github.com/goccy/linuxwasm2go/p66.Fn2323
func Fn2323(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p47.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2333 github.com/goccy/linuxwasm2go/p105.Fn2333
func Fn2333(m *base.Module) int32
//go:linkname Fn2335 github.com/goccy/linuxwasm2go/p89.Fn2335
func Fn2335(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p60.Fn2599
func Fn2599(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2634 github.com/goccy/linuxwasm2go/p100.Fn2634
func Fn2634(m *base.Module, l0 int64)
//go:linkname Fn2649 github.com/goccy/linuxwasm2go/p36.Fn2649
func Fn2649(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2651 github.com/goccy/linuxwasm2go/p36.Fn2651
func Fn2651(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2652 github.com/goccy/linuxwasm2go/p96.Fn2652
func Fn2652(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn2653 github.com/goccy/linuxwasm2go/p36.Fn2653
func Fn2653(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2655 github.com/goccy/linuxwasm2go/p98.Fn2655
func Fn2655(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2656 github.com/goccy/linuxwasm2go/p36.Fn2656
func Fn2656(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2662 github.com/goccy/linuxwasm2go/p90.Fn2662
func Fn2662(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2665 github.com/goccy/linuxwasm2go/p103.Fn2665
func Fn2665(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2667 github.com/goccy/linuxwasm2go/p97.Fn2667
func Fn2667(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p52.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p36.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2687 github.com/goccy/linuxwasm2go/p47.Fn2687
func Fn2687(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p69.Fn2695
func Fn2695(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2719 github.com/goccy/linuxwasm2go/p36.Fn2719
func Fn2719(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn2986 github.com/goccy/linuxwasm2go/p65.Fn2986
func Fn2986(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p104.Fn3178
func Fn3178(m *base.Module, l0 int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p97.Fn3276
func Fn3276(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3307 github.com/goccy/linuxwasm2go/p100.Fn3307
func Fn3307(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3332 github.com/goccy/linuxwasm2go/p75.Fn3332
func Fn3332(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p33.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3504 github.com/goccy/linuxwasm2go/p91.Fn3504
func Fn3504(m *base.Module, l0 int64) int64
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p99.Fn3505
func Fn3505(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p66.Fn3509
func Fn3509(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p66.Fn3519
func Fn3519(m *base.Module)
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p69.Fn3531
func Fn3531(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn3545 github.com/goccy/linuxwasm2go/p75.Fn3545
func Fn3545(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3825 github.com/goccy/linuxwasm2go/p97.Fn3825
func Fn3825(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p105.Fn3829
func Fn3829(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p69.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3834 github.com/goccy/linuxwasm2go/p104.Fn3834
func Fn3834(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p103.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3871 github.com/goccy/linuxwasm2go/p86.Fn3871
func Fn3871(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3926 github.com/goccy/linuxwasm2go/p105.Fn3926
func Fn3926(m *base.Module, l0 int64)
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p97.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3944 github.com/goccy/linuxwasm2go/p72.Fn3944
func Fn3944(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p105.Fn3948
func Fn3948(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn4166 github.com/goccy/linuxwasm2go/p97.Fn4166
func Fn4166(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p43.Fn4169
func Fn4169(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn4172 github.com/goccy/linuxwasm2go/p75.Fn4172
func Fn4172(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p101.Fn4672
func Fn4672(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4682 github.com/goccy/linuxwasm2go/p75.Fn4682
func Fn4682(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p76.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4685 github.com/goccy/linuxwasm2go/p90.Fn4685
func Fn4685(m *base.Module, l0 int64)
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p17.Fn4691
func Fn4691(m *base.Module, l0 int64)
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4844 github.com/goccy/linuxwasm2go/p90.Fn4844
func Fn4844(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4872 github.com/goccy/linuxwasm2go/p92.Fn4872
func Fn4872(m *base.Module, l0 int64) int32
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p94.Fn4874
func Fn4874(m *base.Module, l0 int64) int32
//go:linkname Fn4877 github.com/goccy/linuxwasm2go/p87.Fn4877
func Fn4877(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn4878 github.com/goccy/linuxwasm2go/p93.Fn4878
func Fn4878(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p63.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p62.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4888 github.com/goccy/linuxwasm2go/p80.Fn4888
func Fn4888(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn4897 github.com/goccy/linuxwasm2go/p101.Fn4897
func Fn4897(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4913 github.com/goccy/linuxwasm2go/p38.Fn4913
func Fn4913(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn4927 github.com/goccy/linuxwasm2go/p75.Fn4927
func Fn4927(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4966 github.com/goccy/linuxwasm2go/p104.Fn4966
func Fn4966(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p2.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4993 github.com/goccy/linuxwasm2go/p43.Fn4993
func Fn4993(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p2.Fn4997
func Fn4997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4999 github.com/goccy/linuxwasm2go/p83.Fn4999
func Fn4999(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5030 github.com/goccy/linuxwasm2go/p50.Fn5030
func Fn5030(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p22.Fn5035
func Fn5035(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5067 github.com/goccy/linuxwasm2go/p47.Fn5067
func Fn5067(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5070 github.com/goccy/linuxwasm2go/p100.Fn5070
func Fn5070(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5072 github.com/goccy/linuxwasm2go/p74.Fn5072
func Fn5072(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5076 github.com/goccy/linuxwasm2go/p62.Fn5076
func Fn5076(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p54.Fn5081
func Fn5081(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn5089 github.com/goccy/linuxwasm2go/p61.Fn5089
func Fn5089(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p48.Fn5094
func Fn5094(m *base.Module, l0 int64)
//go:linkname Fn5102 github.com/goccy/linuxwasm2go/p27.Fn5102
func Fn5102(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn5113 github.com/goccy/linuxwasm2go/p33.Fn5113
func Fn5113(m *base.Module, l0 int64) int32
//go:linkname Fn5181 github.com/goccy/linuxwasm2go/p104.Fn5181
func Fn5181(m *base.Module, l0 int64)
//go:linkname Fn5185 github.com/goccy/linuxwasm2go/p16.Fn5185
func Fn5185(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5189 github.com/goccy/linuxwasm2go/p51.Fn5189
func Fn5189(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5194 github.com/goccy/linuxwasm2go/p97.Fn5194
func Fn5194(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5211 github.com/goccy/linuxwasm2go/p94.Fn5211
func Fn5211(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p82.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5216 github.com/goccy/linuxwasm2go/p98.Fn5216
func Fn5216(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5224 github.com/goccy/linuxwasm2go/p71.Fn5224
func Fn5224(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5229 github.com/goccy/linuxwasm2go/p61.Fn5229
func Fn5229(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5233 github.com/goccy/linuxwasm2go/p104.Fn5233
func Fn5233(m *base.Module, l0 int64) int32
//go:linkname Fn5320 github.com/goccy/linuxwasm2go/p83.Fn5320
func Fn5320(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p84.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p49.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5370 github.com/goccy/linuxwasm2go/p75.Fn5370
func Fn5370(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5386 github.com/goccy/linuxwasm2go/p105.Fn5386
func Fn5386(m *base.Module, l0 int64) int32
//go:linkname Fn5387 github.com/goccy/linuxwasm2go/p87.Fn5387
func Fn5387(m *base.Module, l0 int64) int32
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p63.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p50.Fn5413
func Fn5413(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6746 github.com/goccy/linuxwasm2go/p68.Fn6746
func Fn6746(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6899 github.com/goccy/linuxwasm2go/p94.Fn6899
func Fn6899(m *base.Module, l0 int64) int32
//go:linkname Fn6900 github.com/goccy/linuxwasm2go/p98.Fn6900
func Fn6900(m *base.Module, l0 int64) int32
//go:linkname Fn7352 github.com/goccy/linuxwasm2go/p22.Fn7352
func Fn7352(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7424 github.com/goccy/linuxwasm2go/p47.Fn7424
func Fn7424(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7425 github.com/goccy/linuxwasm2go/p74.Fn7425
func Fn7425(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p97.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7435 github.com/goccy/linuxwasm2go/p55.Fn7435
func Fn7435(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7438 github.com/goccy/linuxwasm2go/p83.Fn7438
func Fn7438(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7454 github.com/goccy/linuxwasm2go/p104.Fn7454
func Fn7454(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p104.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p101.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p79.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7501 github.com/goccy/linuxwasm2go/p4.Fn7501
func Fn7501(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p49.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7504 github.com/goccy/linuxwasm2go/p96.Fn7504
func Fn7504(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7506 github.com/goccy/linuxwasm2go/p74.Fn7506
func Fn7506(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7507 github.com/goccy/linuxwasm2go/p95.Fn7507
func Fn7507(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7508 github.com/goccy/linuxwasm2go/p94.Fn7508
func Fn7508(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7510 github.com/goccy/linuxwasm2go/p52.Fn7510
func Fn7510(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7511 github.com/goccy/linuxwasm2go/p94.Fn7511
func Fn7511(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p101.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8025 github.com/goccy/linuxwasm2go/p88.Fn8025
func Fn8025(m *base.Module, l0 int64)
//go:linkname Fn8027 github.com/goccy/linuxwasm2go/p60.Fn8027
func Fn8027(m *base.Module, l0 int64)
//go:linkname Fn10626 github.com/goccy/linuxwasm2go/p84.Fn10626
func Fn10626(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10627 github.com/goccy/linuxwasm2go/p76.Fn10627
func Fn10627(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p76.Fn10634
func Fn10634(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10914 github.com/goccy/linuxwasm2go/p69.Fn10914
func Fn10914(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p100.Fn14438
func Fn14438(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14463 github.com/goccy/linuxwasm2go/p99.Fn14463
func Fn14463(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14512 github.com/goccy/linuxwasm2go/p74.Fn14512
func Fn14512(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14542 github.com/goccy/linuxwasm2go/p99.Fn14542
func Fn14542(m *base.Module, l0 int32)
//go:linkname Fn14543 github.com/goccy/linuxwasm2go/p93.Fn14543
func Fn14543(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
