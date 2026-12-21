//go:build !arm64 && (!amd64 || !amd64.v2)

package p94

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn202 github.com/goccy/linuxwasm2go/p93.Fn202
func Fn202(m *base.Module, l0 int32) int32
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p101.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p56.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p16.Fn261
func Fn261(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p55.Fn335
func Fn335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p83.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p82.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p105.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p92.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn735 github.com/goccy/linuxwasm2go/p67.Fn735
func Fn735(m *base.Module, l0 int64) int32
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p99.Fn781
func Fn781(m *base.Module, l0 int32) int32
//go:linkname Fn789 github.com/goccy/linuxwasm2go/p100.Fn789
func Fn789(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p100.Fn790
func Fn790(m *base.Module, l0 int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p61.Fn799
func Fn799(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn814 github.com/goccy/linuxwasm2go/p105.Fn814
func Fn814(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn824 github.com/goccy/linuxwasm2go/p66.Fn824
func Fn824(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn872 github.com/goccy/linuxwasm2go/p66.Fn872
func Fn872(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p81.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p105.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p99.Fn1029
func Fn1029(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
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
//go:linkname Fn1039 github.com/goccy/linuxwasm2go/p95.Fn1039
func Fn1039(m *base.Module, l0 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1048 github.com/goccy/linuxwasm2go/p100.Fn1048
func Fn1048(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p105.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p105.Fn1109
func Fn1109(m *base.Module, l0 int64) int32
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
//go:linkname Fn1116 github.com/goccy/linuxwasm2go/p102.Fn1116
func Fn1116(m *base.Module, l0 int64)
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p97.Fn1123
func Fn1123(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p30.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p96.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1134 github.com/goccy/linuxwasm2go/p101.Fn1134
func Fn1134(m *base.Module, l0 int64) int32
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
//go:linkname Fn1142 github.com/goccy/linuxwasm2go/p99.Fn1142
func Fn1142(m *base.Module, l0 int64)
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p72.Fn1143
func Fn1143(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p96.Fn1297
func Fn1297(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p84.Fn1300
func Fn1300(m *base.Module)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p100.Fn1341
func Fn1341(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p102.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p79.Fn1364
func Fn1364(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p88.Fn1365
func Fn1365(m *base.Module, l0 int64) int32
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p87.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1377 github.com/goccy/linuxwasm2go/p102.Fn1377
func Fn1377(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p93.Fn1397
func Fn1397(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p96.Fn1439
func Fn1439(m *base.Module, l0 int64)
//go:linkname Fn1442 github.com/goccy/linuxwasm2go/p104.Fn1442
func Fn1442(m *base.Module) int64
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p86.Fn1597
func Fn1597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p76.Fn1598
func Fn1598(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1600 github.com/goccy/linuxwasm2go/p88.Fn1600
func Fn1600(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1618 github.com/goccy/linuxwasm2go/p104.Fn1618
func Fn1618(m *base.Module) int32
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p104.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p103.Fn1678
func Fn1678(m *base.Module)
//go:linkname Fn1685 github.com/goccy/linuxwasm2go/p72.Fn1685
func Fn1685(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p56.Fn1706
func Fn1706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p55.Fn1728
func Fn1728(m *base.Module, l0 int64) int32
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p105.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p100.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1984 github.com/goccy/linuxwasm2go/p55.Fn1984
func Fn1984(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2034 github.com/goccy/linuxwasm2go/p74.Fn2034
func Fn2034(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p30.Fn2061
func Fn2061(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p88.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p61.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p104.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p62.Fn2092
func Fn2092(m *base.Module, l0 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p43.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p75.Fn2128
func Fn2128(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2132 github.com/goccy/linuxwasm2go/p77.Fn2132
func Fn2132(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2169 github.com/goccy/linuxwasm2go/p40.Fn2169
func Fn2169(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p104.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p31.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2367 github.com/goccy/linuxwasm2go/p60.Fn2367
func Fn2367(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p66.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn2419 github.com/goccy/linuxwasm2go/p47.Fn2419
func Fn2419(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2423 github.com/goccy/linuxwasm2go/p26.Fn2423
func Fn2423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2428 github.com/goccy/linuxwasm2go/p69.Fn2428
func Fn2428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p101.Fn2438
func Fn2438(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p70.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2501 github.com/goccy/linuxwasm2go/p100.Fn2501
func Fn2501(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2502 github.com/goccy/linuxwasm2go/p99.Fn2502
func Fn2502(m *base.Module, l0 int64)
//go:linkname Fn2579 github.com/goccy/linuxwasm2go/p52.Fn2579
func Fn2579(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2618 github.com/goccy/linuxwasm2go/p104.Fn2618
func Fn2618(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn2622 github.com/goccy/linuxwasm2go/p104.Fn2622
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn2625 github.com/goccy/linuxwasm2go/p101.Fn2625
func Fn2625(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p52.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p36.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p69.Fn2695
func Fn2695(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2696 github.com/goccy/linuxwasm2go/p69.Fn2696
func Fn2696(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2703 github.com/goccy/linuxwasm2go/p38.Fn2703
func Fn2703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p89.Fn2704
func Fn2704(m *base.Module, l0 int64) int64
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p90.Fn2706
func Fn2706(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p68.Fn2707
func Fn2707(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2710 github.com/goccy/linuxwasm2go/p60.Fn2710
func Fn2710(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2719 github.com/goccy/linuxwasm2go/p36.Fn2719
func Fn2719(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn2733 github.com/goccy/linuxwasm2go/p99.Fn2733
func Fn2733(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2734 github.com/goccy/linuxwasm2go/p104.Fn2734
func Fn2734(m *base.Module, l0 int64)
//go:linkname Fn2738 github.com/goccy/linuxwasm2go/p102.Fn2738
func Fn2738(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p104.Fn2741
func Fn2741(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2957 github.com/goccy/linuxwasm2go/p46.Fn2957
func Fn2957(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2961 github.com/goccy/linuxwasm2go/p100.Fn2961
func Fn2961(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2962 github.com/goccy/linuxwasm2go/p103.Fn2962
func Fn2962(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2978 github.com/goccy/linuxwasm2go/p85.Fn2978
func Fn2978(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn2979 github.com/goccy/linuxwasm2go/p102.Fn2979
func Fn2979(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3006 github.com/goccy/linuxwasm2go/p65.Fn3006
func Fn3006(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3009 github.com/goccy/linuxwasm2go/p58.Fn3009
func Fn3009(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p75.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3026 github.com/goccy/linuxwasm2go/p84.Fn3026
func Fn3026(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3033 github.com/goccy/linuxwasm2go/p104.Fn3033
func Fn3033(m *base.Module, l0 int64)
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p97.Fn3042
func Fn3042(m *base.Module, l0 int64)
//go:linkname Fn3059 github.com/goccy/linuxwasm2go/p40.Fn3059
func Fn3059(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3064 github.com/goccy/linuxwasm2go/p104.Fn3064
func Fn3064(m *base.Module, l0 int64)
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p56.Fn3087
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3144 github.com/goccy/linuxwasm2go/p93.Fn3144
func Fn3144(m *base.Module, l0 int64)
//go:linkname Fn3145 github.com/goccy/linuxwasm2go/p72.Fn3145
func Fn3145(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p87.Fn3271
func Fn3271(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p96.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3303 github.com/goccy/linuxwasm2go/p69.Fn3303
func Fn3303(m *base.Module, l0 int64) int64
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p90.Fn3311
func Fn3311(m *base.Module, l0 int64)
//go:linkname Fn3320 github.com/goccy/linuxwasm2go/p82.Fn3320
func Fn3320(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3326 github.com/goccy/linuxwasm2go/p103.Fn3326
func Fn3326(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3332 github.com/goccy/linuxwasm2go/p75.Fn3332
func Fn3332(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p4.Fn3334
func Fn3334(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3337 github.com/goccy/linuxwasm2go/p101.Fn3337
func Fn3337(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3351 github.com/goccy/linuxwasm2go/p96.Fn3351
func Fn3351(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p33.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p101.Fn3368
func Fn3368(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3369 github.com/goccy/linuxwasm2go/p101.Fn3369
func Fn3369(m *base.Module, l0 int64)
//go:linkname Fn3372 github.com/goccy/linuxwasm2go/p96.Fn3372
func Fn3372(m *base.Module, l0 int64)
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p104.Fn3380
func Fn3380(m *base.Module) int32
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p90.Fn3392
func Fn3392(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3394 github.com/goccy/linuxwasm2go/p104.Fn3394
func Fn3394(m *base.Module, l0 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p101.Fn3414
func Fn3414(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p103.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3452 github.com/goccy/linuxwasm2go/p62.Fn3452
func Fn3452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3457 github.com/goccy/linuxwasm2go/p93.Fn3457
func Fn3457(m *base.Module, l0 int32) int32
//go:linkname Fn3472 github.com/goccy/linuxwasm2go/p69.Fn3472
func Fn3472(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3667 github.com/goccy/linuxwasm2go/p55.Fn3667
func Fn3667(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p74.Fn3705
func Fn3705(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p84.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p82.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p70.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p31.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p92.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4266 github.com/goccy/linuxwasm2go/p64.Fn4266
func Fn4266(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4336 github.com/goccy/linuxwasm2go/p59.Fn4336
func Fn4336(m *base.Module, l0 int64)
//go:linkname Fn4340 github.com/goccy/linuxwasm2go/p72.Fn4340
func Fn4340(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4342 github.com/goccy/linuxwasm2go/p87.Fn4342
func Fn4342(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4343 github.com/goccy/linuxwasm2go/p85.Fn4343
func Fn4343(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p98.Fn4415
func Fn4415(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4520 github.com/goccy/linuxwasm2go/p73.Fn4520
func Fn4520(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p104.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p102.Fn4677
func Fn4677(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p101.Fn4681
func Fn4681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p76.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p101.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p105.Fn4701
func Fn4701(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p105.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p102.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4764 github.com/goccy/linuxwasm2go/p103.Fn4764
func Fn4764(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4802 github.com/goccy/linuxwasm2go/p98.Fn4802
func Fn4802(m *base.Module, l0 int64)
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p95.Fn4812
func Fn4812(m *base.Module, l0 int64)
//go:linkname Fn4872 github.com/goccy/linuxwasm2go/p92.Fn4872
func Fn4872(m *base.Module, l0 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p62.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4888 github.com/goccy/linuxwasm2go/p80.Fn4888
func Fn4888(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn4897 github.com/goccy/linuxwasm2go/p101.Fn4897
func Fn4897(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4966 github.com/goccy/linuxwasm2go/p104.Fn4966
func Fn4966(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5027 github.com/goccy/linuxwasm2go/p99.Fn5027
func Fn5027(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5193 github.com/goccy/linuxwasm2go/p104.Fn5193
func Fn5193(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn5194 github.com/goccy/linuxwasm2go/p97.Fn5194
func Fn5194(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5279 github.com/goccy/linuxwasm2go/p59.Fn5279
func Fn5279(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5294 github.com/goccy/linuxwasm2go/p2.Fn5294
func Fn5294(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p84.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5386 github.com/goccy/linuxwasm2go/p105.Fn5386
func Fn5386(m *base.Module, l0 int64) int32
//go:linkname Fn5566 github.com/goccy/linuxwasm2go/p72.Fn5566
func Fn5566(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p23.Fn5617
func Fn5617(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn5803 github.com/goccy/linuxwasm2go/p89.Fn5803
func Fn5803(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5882 github.com/goccy/linuxwasm2go/p63.Fn5882
func Fn5882(m *base.Module, l0 int64)
//go:linkname Fn6022 github.com/goccy/linuxwasm2go/p95.Fn6022
func Fn6022(m *base.Module, l0 int64)
//go:linkname Fn6487 github.com/goccy/linuxwasm2go/p74.Fn6487
func Fn6487(m *base.Module, l0 int32) int32
//go:linkname Fn6557 github.com/goccy/linuxwasm2go/p57.Fn6557
func Fn6557(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6667 github.com/goccy/linuxwasm2go/p102.Fn6667
func Fn6667(m *base.Module, l0 int64)
//go:linkname Fn6671 github.com/goccy/linuxwasm2go/p103.Fn6671
func Fn6671(m *base.Module, l0 int64) int32
//go:linkname Fn6676 github.com/goccy/linuxwasm2go/p102.Fn6676
func Fn6676(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6692 github.com/goccy/linuxwasm2go/p101.Fn6692
func Fn6692(m *base.Module, l0 int64)
//go:linkname Fn6704 github.com/goccy/linuxwasm2go/p97.Fn6704
func Fn6704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6706 github.com/goccy/linuxwasm2go/p102.Fn6706
func Fn6706(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6730 github.com/goccy/linuxwasm2go/p102.Fn6730
func Fn6730(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6740 github.com/goccy/linuxwasm2go/p102.Fn6740
func Fn6740(m *base.Module, l0 int64)
//go:linkname Fn6814 github.com/goccy/linuxwasm2go/p68.Fn6814
func Fn6814(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p12.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p95.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn7005 github.com/goccy/linuxwasm2go/p100.Fn7005
func Fn7005(m *base.Module, l0 int64)
//go:linkname Fn7018 github.com/goccy/linuxwasm2go/p105.Fn7018
func Fn7018(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn7130 github.com/goccy/linuxwasm2go/p65.Fn7130
func Fn7130(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7145 github.com/goccy/linuxwasm2go/p86.Fn7145
func Fn7145(m *base.Module, l0 int64) int32
//go:linkname Fn7188 github.com/goccy/linuxwasm2go/p99.Fn7188
func Fn7188(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7208 github.com/goccy/linuxwasm2go/p104.Fn7208
func Fn7208(m *base.Module, l0 int64)
//go:linkname Fn7209 github.com/goccy/linuxwasm2go/p102.Fn7209
func Fn7209(m *base.Module, l0 int64)
//go:linkname Fn7277 github.com/goccy/linuxwasm2go/p104.Fn7277
func Fn7277(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7282 github.com/goccy/linuxwasm2go/p104.Fn7282
func Fn7282(m *base.Module, l0 int64)
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p39.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p39.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7390 github.com/goccy/linuxwasm2go/p96.Fn7390
func Fn7390(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7391 github.com/goccy/linuxwasm2go/p98.Fn7391
func Fn7391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7393 github.com/goccy/linuxwasm2go/p75.Fn7393
func Fn7393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7413 github.com/goccy/linuxwasm2go/p103.Fn7413
func Fn7413(m *base.Module, l0 int64) int64
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p91.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p97.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p101.Fn7451
func Fn7451(m *base.Module, l0 int64) int32
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7454 github.com/goccy/linuxwasm2go/p104.Fn7454
func Fn7454(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7476 github.com/goccy/linuxwasm2go/p47.Fn7476
func Fn7476(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p99.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7500 github.com/goccy/linuxwasm2go/p95.Fn7500
func Fn7500(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p49.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7510 github.com/goccy/linuxwasm2go/p52.Fn7510
func Fn7510(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p101.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p78.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8056 github.com/goccy/linuxwasm2go/p53.Fn8056
func Fn8056(m *base.Module, l0 int64)
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p72.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8134 github.com/goccy/linuxwasm2go/p89.Fn8134
func Fn8134(m *base.Module, l0 int32) int64
//go:linkname Fn8136 github.com/goccy/linuxwasm2go/p101.Fn8136
func Fn8136(m *base.Module, l0 int64)
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p70.Fn8192
func Fn8192(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p85.Fn8211
func Fn8211(m *base.Module, l0 int64)
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p92.Fn8215
func Fn8215(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8227 github.com/goccy/linuxwasm2go/p104.Fn8227
func Fn8227(m *base.Module, l0 int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p89.Fn8254
func Fn8254(m *base.Module, l0 int64)
//go:linkname Fn8262 github.com/goccy/linuxwasm2go/p64.Fn8262
func Fn8262(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8348 github.com/goccy/linuxwasm2go/p103.Fn8348
func Fn8348(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p49.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p104.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8742 github.com/goccy/linuxwasm2go/p85.Fn8742
func Fn8742(m *base.Module, l0 int64)
//go:linkname Fn8784 github.com/goccy/linuxwasm2go/p28.Fn8784
func Fn8784(m *base.Module, l0 int64)
//go:linkname Fn8798 github.com/goccy/linuxwasm2go/p80.Fn8798
func Fn8798(m *base.Module, l0 int64) int32
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p70.Fn8838
func Fn8838(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8846 github.com/goccy/linuxwasm2go/p96.Fn8846
func Fn8846(m *base.Module, l0 int64)
//go:linkname Fn9033 github.com/goccy/linuxwasm2go/p82.Fn9033
func Fn9033(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9056 github.com/goccy/linuxwasm2go/p85.Fn9056
func Fn9056(m *base.Module, l0 int64) int32
//go:linkname Fn9163 github.com/goccy/linuxwasm2go/p18.Fn9163
func Fn9163(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn9270 github.com/goccy/linuxwasm2go/p55.Fn9270
func Fn9270(m *base.Module, l0 int64)
//go:linkname Fn9302 github.com/goccy/linuxwasm2go/p101.Fn9302
func Fn9302(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9319 github.com/goccy/linuxwasm2go/p101.Fn9319
func Fn9319(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn9320 github.com/goccy/linuxwasm2go/p102.Fn9320
func Fn9320(m *base.Module, l0 int64)
//go:linkname Fn9321 github.com/goccy/linuxwasm2go/p21.Fn9321
func Fn9321(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9323 github.com/goccy/linuxwasm2go/p96.Fn9323
func Fn9323(m *base.Module, l0 int64)
//go:linkname Fn9355 github.com/goccy/linuxwasm2go/p81.Fn9355
func Fn9355(m *base.Module, l0 int64) int32
//go:linkname Fn9943 github.com/goccy/linuxwasm2go/p86.Fn9943
func Fn9943(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9954 github.com/goccy/linuxwasm2go/p62.Fn9954
func Fn9954(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9960 github.com/goccy/linuxwasm2go/p91.Fn9960
func Fn9960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p39.Fn10439
func Fn10439(m *base.Module, l0 int64)
//go:linkname Fn10440 github.com/goccy/linuxwasm2go/p63.Fn10440
func Fn10440(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10478 github.com/goccy/linuxwasm2go/p103.Fn10478
func Fn10478(m *base.Module, l0 int64) int32
//go:linkname Fn10500 github.com/goccy/linuxwasm2go/p102.Fn10500
func Fn10500(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p71.Fn10509
func Fn10509(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p93.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10588 github.com/goccy/linuxwasm2go/p35.Fn10588
func Fn10588(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10682 github.com/goccy/linuxwasm2go/p103.Fn10682
func Fn10682(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10684 github.com/goccy/linuxwasm2go/p76.Fn10684
func Fn10684(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10758 github.com/goccy/linuxwasm2go/p88.Fn10758
func Fn10758(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10820 github.com/goccy/linuxwasm2go/p89.Fn10820
func Fn10820(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn10821 github.com/goccy/linuxwasm2go/p80.Fn10821
func Fn10821(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10828 github.com/goccy/linuxwasm2go/p103.Fn10828
func Fn10828(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10836 github.com/goccy/linuxwasm2go/p104.Fn10836
func Fn10836(m *base.Module, l0 int64)
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p96.Fn10837
func Fn10837(m *base.Module, l0 int64)
//go:linkname Fn11207 github.com/goccy/linuxwasm2go/p83.Fn11207
func Fn11207(m *base.Module, l0 int64)
//go:linkname Fn11391 github.com/goccy/linuxwasm2go/p81.Fn11391
func Fn11391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11393 github.com/goccy/linuxwasm2go/p77.Fn11393
func Fn11393(m *base.Module, l0 int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p102.Fn11456
func Fn11456(m *base.Module, l0 int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p103.Fn11457
func Fn11457(m *base.Module, l0 int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p87.Fn11470
func Fn11470(m *base.Module, l0 int64)
//go:linkname Fn11503 github.com/goccy/linuxwasm2go/p97.Fn11503
func Fn11503(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p89.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11518 github.com/goccy/linuxwasm2go/p68.Fn11518
func Fn11518(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn11549 github.com/goccy/linuxwasm2go/p57.Fn11549
func Fn11549(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11738 github.com/goccy/linuxwasm2go/p3.Fn11738
func Fn11738(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11847 github.com/goccy/linuxwasm2go/p70.Fn11847
func Fn11847(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn11901 github.com/goccy/linuxwasm2go/p59.Fn11901
func Fn11901(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64) int32
//go:linkname Fn12287 github.com/goccy/linuxwasm2go/p17.Fn12287
func Fn12287(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12349 github.com/goccy/linuxwasm2go/p69.Fn12349
func Fn12349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int64
//go:linkname Fn12351 github.com/goccy/linuxwasm2go/p87.Fn12351
func Fn12351(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn12352 github.com/goccy/linuxwasm2go/p101.Fn12352
func Fn12352(m *base.Module, l0 int64)
//go:linkname Fn12499 github.com/goccy/linuxwasm2go/p83.Fn12499
func Fn12499(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p64.Fn12552
func Fn12552(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32)
//go:linkname Fn12650 github.com/goccy/linuxwasm2go/p59.Fn12650
func Fn12650(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn12881 github.com/goccy/linuxwasm2go/p50.Fn12881
func Fn12881(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p44.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12906 github.com/goccy/linuxwasm2go/p46.Fn12906
func Fn12906(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p56.Fn13109
func Fn13109(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn13177 github.com/goccy/linuxwasm2go/p101.Fn13177
func Fn13177(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13201 github.com/goccy/linuxwasm2go/p68.Fn13201
func Fn13201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13239 github.com/goccy/linuxwasm2go/p85.Fn13239
func Fn13239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13243 github.com/goccy/linuxwasm2go/p63.Fn13243
func Fn13243(m *base.Module, l0 int64)
//go:linkname Fn13244 github.com/goccy/linuxwasm2go/p102.Fn13244
func Fn13244(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13245 github.com/goccy/linuxwasm2go/p100.Fn13245
func Fn13245(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p59.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13250 github.com/goccy/linuxwasm2go/p98.Fn13250
func Fn13250(m *base.Module, l0 int64)
//go:linkname Fn13256 github.com/goccy/linuxwasm2go/p102.Fn13256
func Fn13256(m *base.Module, l0 int64)
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p105.Fn13277
func Fn13277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn13481 github.com/goccy/linuxwasm2go/p88.Fn13481
func Fn13481(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13733 github.com/goccy/linuxwasm2go/p84.Fn13733
func Fn13733(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p105.Fn13925
func Fn13925(m *base.Module, l0 int64) int32
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13958 github.com/goccy/linuxwasm2go/p96.Fn13958
func Fn13958(m *base.Module, l0 int64)
//go:linkname Fn13959 github.com/goccy/linuxwasm2go/p64.Fn13959
func Fn13959(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13961 github.com/goccy/linuxwasm2go/p89.Fn13961
func Fn13961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p73.Fn13965
func Fn13965(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13972 github.com/goccy/linuxwasm2go/p27.Fn13972
func Fn13972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14056 github.com/goccy/linuxwasm2go/p59.Fn14056
func Fn14056(m *base.Module, l0 int64)
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p102.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14104 github.com/goccy/linuxwasm2go/p102.Fn14104
func Fn14104(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14297 github.com/goccy/linuxwasm2go/p76.Fn14297
func Fn14297(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p105.Fn14435
func Fn14435(m *base.Module, l0 int64)
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p44.Fn14437
func Fn14437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14444 github.com/goccy/linuxwasm2go/p85.Fn14444
func Fn14444(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p98.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p96.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p44.Fn14464
func Fn14464(m *base.Module, l0 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p104.Fn14475
func Fn14475(m *base.Module, l0 int64)
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p48.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p72.Fn14497
func Fn14497(m *base.Module, l0 int64) int64
//go:linkname Fn14518 github.com/goccy/linuxwasm2go/p81.Fn14518
func Fn14518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p40.Fn14519
func Fn14519(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14538 github.com/goccy/linuxwasm2go/p88.Fn14538
func Fn14538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p81.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p74.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p103.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14584 github.com/goccy/linuxwasm2go/p63.Fn14584
func Fn14584(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14593 github.com/goccy/linuxwasm2go/p82.Fn14593
func Fn14593(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14607 github.com/goccy/linuxwasm2go/p104.Fn14607
func Fn14607(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14611 github.com/goccy/linuxwasm2go/p39.Fn14611
func Fn14611(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14632 github.com/goccy/linuxwasm2go/p65.Fn14632
func Fn14632(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p88.Fn14634
func Fn14634(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14637 github.com/goccy/linuxwasm2go/p86.Fn14637
func Fn14637(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14639 github.com/goccy/linuxwasm2go/p65.Fn14639
func Fn14639(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn15673 github.com/goccy/linuxwasm2go/p51.Fn15673
func Fn15673(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
