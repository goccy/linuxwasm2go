//go:build !arm64 && (!amd64 || !amd64.v2)

package p96

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn200 github.com/goccy/linuxwasm2go/p105.Fn200
func Fn200(m *base.Module, l0 int32)
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p62.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn215 github.com/goccy/linuxwasm2go/p104.Fn215
func Fn215(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p56.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p103.Fn237
func Fn237(m *base.Module, l0 int64) int64
//go:linkname Fn239 github.com/goccy/linuxwasm2go/p4.Fn239
func Fn239(m *base.Module, l0 int64) int32
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p103.Fn254
func Fn254(m *base.Module, l0 int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p16.Fn261
func Fn261(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn276 github.com/goccy/linuxwasm2go/p88.Fn276
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int64) int32
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p105.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn329 github.com/goccy/linuxwasm2go/p75.Fn329
func Fn329(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p55.Fn335
func Fn335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p83.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn391 github.com/goccy/linuxwasm2go/p101.Fn391
func Fn391(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn397 github.com/goccy/linuxwasm2go/p93.Fn397
func Fn397(m *base.Module, l0 int32, l1 int64, l2 int64) int32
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
//go:linkname Fn506 github.com/goccy/linuxwasm2go/p76.Fn506
func Fn506(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn609 github.com/goccy/linuxwasm2go/p102.Fn609
func Fn609(m *base.Module, l0 int32) int64
//go:linkname Fn611 github.com/goccy/linuxwasm2go/p101.Fn611
func Fn611(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn616 github.com/goccy/linuxwasm2go/p97.Fn616
func Fn616(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p92.Fn704
func Fn704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn711 github.com/goccy/linuxwasm2go/p99.Fn711
func Fn711(m *base.Module, l0 int64)
//go:linkname Fn712 github.com/goccy/linuxwasm2go/p100.Fn712
func Fn712(m *base.Module, l0 int64)
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p100.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p92.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn729 github.com/goccy/linuxwasm2go/p91.Fn729
func Fn729(m *base.Module, l0 int64)
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p94.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn772 github.com/goccy/linuxwasm2go/p100.Fn772
func Fn772(m *base.Module, l0 int64)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p100.Fn790
func Fn790(m *base.Module, l0 int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p39.Fn802
func Fn802(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn913 github.com/goccy/linuxwasm2go/p69.Fn913
func Fn913(m *base.Module, l0 int64) int32
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p26.Fn984
func Fn984(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p81.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn1039 github.com/goccy/linuxwasm2go/p95.Fn1039
func Fn1039(m *base.Module, l0 int64)
//go:linkname Fn1045 github.com/goccy/linuxwasm2go/p101.Fn1045
func Fn1045(m *base.Module, l0 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p105.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1090 github.com/goccy/linuxwasm2go/p52.Fn1090
func Fn1090(m *base.Module, l0 int64) int32
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p105.Fn1109
func Fn1109(m *base.Module, l0 int64) int32
//go:linkname Fn1110 github.com/goccy/linuxwasm2go/p105.Fn1110
func Fn1110(m *base.Module, l0 int64)
//go:linkname Fn1111 github.com/goccy/linuxwasm2go/p104.Fn1111
func Fn1111(m *base.Module, l0 int64)
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p105.Fn1112
func Fn1112(m *base.Module, l0 int64)
//go:linkname Fn1113 github.com/goccy/linuxwasm2go/p41.Fn1113
func Fn1113(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p104.Fn1114
func Fn1114(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p82.Fn1115
func Fn1115(m *base.Module, l0 int64)
//go:linkname Fn1119 github.com/goccy/linuxwasm2go/p101.Fn1119
func Fn1119(m *base.Module, l0 int64) int32
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p104.Fn1120
func Fn1120(m *base.Module, l0 int64) int32
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p104.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1137 github.com/goccy/linuxwasm2go/p103.Fn1137
func Fn1137(m *base.Module, l0 int64) int32
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p104.Fn1139
func Fn1139(m *base.Module, l0 int64)
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p72.Fn1143
func Fn1143(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1209 github.com/goccy/linuxwasm2go/p99.Fn1209
func Fn1209(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p49.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1258 github.com/goccy/linuxwasm2go/p56.Fn1258
func Fn1258(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p27.Fn1259
func Fn1259(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1299 github.com/goccy/linuxwasm2go/p88.Fn1299
func Fn1299(m *base.Module, l0 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p105.Fn1322
func Fn1322(m *base.Module, l0 int64) int64
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p74.Fn1326
func Fn1326(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p105.Fn1347
func Fn1347(m *base.Module, l0 int64) int64
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p88.Fn1365
func Fn1365(m *base.Module, l0 int64) int32
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p87.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p76.Fn1376
func Fn1376(m *base.Module, l0 int64) int64
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p56.Fn1383
func Fn1383(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p92.Fn1384
func Fn1384(m *base.Module, l0 int64)
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p82.Fn1388
func Fn1388(m *base.Module, l0 int64) int32
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p82.Fn1400
func Fn1400(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p95.Fn1500
func Fn1500(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p86.Fn1597
func Fn1597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p102.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p104.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p64.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p105.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p78.Fn1862
func Fn1862(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p102.Fn1930
func Fn1930(m *base.Module, l0 int64)
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p105.Fn1986
func Fn1986(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p55.Fn2009
func Fn2009(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2016 github.com/goccy/linuxwasm2go/p69.Fn2016
func Fn2016(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p30.Fn2061
func Fn2061(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p61.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p101.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p104.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p101.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2102 github.com/goccy/linuxwasm2go/p92.Fn2102
func Fn2102(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p105.Fn2112
func Fn2112(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p75.Fn2128
func Fn2128(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2169 github.com/goccy/linuxwasm2go/p40.Fn2169
func Fn2169(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p102.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2264 github.com/goccy/linuxwasm2go/p78.Fn2264
func Fn2264(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p47.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2398 github.com/goccy/linuxwasm2go/p35.Fn2398
func Fn2398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2399 github.com/goccy/linuxwasm2go/p83.Fn2399
func Fn2399(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2436 github.com/goccy/linuxwasm2go/p91.Fn2436
func Fn2436(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p70.Fn2447
func Fn2447(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p105.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p19.Fn2473
func Fn2473(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn2475 github.com/goccy/linuxwasm2go/p65.Fn2475
func Fn2475(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2476 github.com/goccy/linuxwasm2go/p84.Fn2476
func Fn2476(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2477 github.com/goccy/linuxwasm2go/p102.Fn2477
func Fn2477(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p70.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2512 github.com/goccy/linuxwasm2go/p49.Fn2512
func Fn2512(m *base.Module, l0 int64) int32
//go:linkname Fn2524 github.com/goccy/linuxwasm2go/p103.Fn2524
func Fn2524(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p67.Fn2564
func Fn2564(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2604 github.com/goccy/linuxwasm2go/p54.Fn2604
func Fn2604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2612 github.com/goccy/linuxwasm2go/p89.Fn2612
func Fn2612(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2633 github.com/goccy/linuxwasm2go/p94.Fn2633
func Fn2633(m *base.Module)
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
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p89.Fn2704
func Fn2704(m *base.Module, l0 int64) int64
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2794 github.com/goccy/linuxwasm2go/p57.Fn2794
func Fn2794(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2808 github.com/goccy/linuxwasm2go/p74.Fn2808
func Fn2808(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p78.Fn2818
func Fn2818(m *base.Module, l0 int64) int64
//go:linkname Fn2900 github.com/goccy/linuxwasm2go/p64.Fn2900
func Fn2900(m *base.Module, l0 int64)
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p52.Fn2905
func Fn2905(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2907 github.com/goccy/linuxwasm2go/p95.Fn2907
func Fn2907(m *base.Module, l0 int64)
//go:linkname Fn2957 github.com/goccy/linuxwasm2go/p46.Fn2957
func Fn2957(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2990 github.com/goccy/linuxwasm2go/p59.Fn2990
func Fn2990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2994 github.com/goccy/linuxwasm2go/p53.Fn2994
func Fn2994(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3023 github.com/goccy/linuxwasm2go/p74.Fn3023
func Fn3023(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3078 github.com/goccy/linuxwasm2go/p80.Fn3078
func Fn3078(m *base.Module, l0 int64) int32
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p100.Fn3171
func Fn3171(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p85.Fn3186
func Fn3186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p71.Fn3244
func Fn3244(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p63.Fn3246
func Fn3246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p97.Fn3276
func Fn3276(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3341 github.com/goccy/linuxwasm2go/p70.Fn3341
func Fn3341(m *base.Module, l0 int64) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p42.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p104.Fn3380
func Fn3380(m *base.Module) int32
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p102.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p103.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3491 github.com/goccy/linuxwasm2go/p88.Fn3491
func Fn3491(m *base.Module, l0 int64) int32
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p101.Fn3494
func Fn3494(m *base.Module, l0 int64)
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3503 github.com/goccy/linuxwasm2go/p59.Fn3503
func Fn3503(m *base.Module, l0 int64) int64
//go:linkname Fn3504 github.com/goccy/linuxwasm2go/p91.Fn3504
func Fn3504(m *base.Module, l0 int64) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3584 github.com/goccy/linuxwasm2go/p78.Fn3584
func Fn3584(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3601 github.com/goccy/linuxwasm2go/p90.Fn3601
func Fn3601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p40.Fn3614
func Fn3614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p86.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3625 github.com/goccy/linuxwasm2go/p69.Fn3625
func Fn3625(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3674 github.com/goccy/linuxwasm2go/p102.Fn3674
func Fn3674(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3687 github.com/goccy/linuxwasm2go/p75.Fn3687
func Fn3687(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3688 github.com/goccy/linuxwasm2go/p102.Fn3688
func Fn3688(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p105.Fn3829
func Fn3829(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3830 github.com/goccy/linuxwasm2go/p66.Fn3830
func Fn3830(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p69.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p103.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3863 github.com/goccy/linuxwasm2go/p102.Fn3863
func Fn3863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p104.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p97.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3973 github.com/goccy/linuxwasm2go/p105.Fn3973
func Fn3973(m *base.Module, l0 int64) int32
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p70.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p31.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p56.Fn4021
func Fn4021(m *base.Module, l0 int64)
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p63.Fn4071
func Fn4071(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p92.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p75.Fn4151
func Fn4151(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4241 github.com/goccy/linuxwasm2go/p40.Fn4241
func Fn4241(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn4261 github.com/goccy/linuxwasm2go/p98.Fn4261
func Fn4261(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4265 github.com/goccy/linuxwasm2go/p105.Fn4265
func Fn4265(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4267 github.com/goccy/linuxwasm2go/p104.Fn4267
func Fn4267(m *base.Module, l0 int64) int64
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p94.Fn4277
func Fn4277(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4299 github.com/goccy/linuxwasm2go/p97.Fn4299
func Fn4299(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4301 github.com/goccy/linuxwasm2go/p68.Fn4301
func Fn4301(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4336 github.com/goccy/linuxwasm2go/p59.Fn4336
func Fn4336(m *base.Module, l0 int64)
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4601 github.com/goccy/linuxwasm2go/p67.Fn4601
func Fn4601(m *base.Module, l0 int64)
//go:linkname Fn4606 github.com/goccy/linuxwasm2go/p105.Fn4606
func Fn4606(m *base.Module, l0 int64)
//go:linkname Fn4608 github.com/goccy/linuxwasm2go/p104.Fn4608
func Fn4608(m *base.Module, l0 int64)
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p104.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p101.Fn4681
func Fn4681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p76.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p101.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4703 github.com/goccy/linuxwasm2go/p61.Fn4703
func Fn4703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p102.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4754 github.com/goccy/linuxwasm2go/p90.Fn4754
func Fn4754(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4755 github.com/goccy/linuxwasm2go/p104.Fn4755
func Fn4755(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4806 github.com/goccy/linuxwasm2go/p85.Fn4806
func Fn4806(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p95.Fn4812
func Fn4812(m *base.Module, l0 int64)
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p63.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4918 github.com/goccy/linuxwasm2go/p92.Fn4918
func Fn4918(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64)
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p2.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p2.Fn4997
func Fn4997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p48.Fn5094
func Fn5094(m *base.Module, l0 int64)
//go:linkname Fn5145 github.com/goccy/linuxwasm2go/p22.Fn5145
func Fn5145(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p82.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5217 github.com/goccy/linuxwasm2go/p95.Fn5217
func Fn5217(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p50.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p32.Fn5352
func Fn5352(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5355 github.com/goccy/linuxwasm2go/p73.Fn5355
func Fn5355(m *base.Module, l0 int64)
//go:linkname Fn5356 github.com/goccy/linuxwasm2go/p93.Fn5356
func Fn5356(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5385 github.com/goccy/linuxwasm2go/p94.Fn5385
func Fn5385(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p63.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5803 github.com/goccy/linuxwasm2go/p89.Fn5803
func Fn5803(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5911 github.com/goccy/linuxwasm2go/p89.Fn5911
func Fn5911(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5921 github.com/goccy/linuxwasm2go/p71.Fn5921
func Fn5921(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5949 github.com/goccy/linuxwasm2go/p65.Fn5949
func Fn5949(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn5974 github.com/goccy/linuxwasm2go/p67.Fn5974
func Fn5974(m *base.Module, l0 int64)
//go:linkname Fn6022 github.com/goccy/linuxwasm2go/p95.Fn6022
func Fn6022(m *base.Module, l0 int64)
//go:linkname Fn6054 github.com/goccy/linuxwasm2go/p94.Fn6054
func Fn6054(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p40.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6086 github.com/goccy/linuxwasm2go/p56.Fn6086
func Fn6086(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6093 github.com/goccy/linuxwasm2go/p100.Fn6093
func Fn6093(m *base.Module, l0 int64)
//go:linkname Fn6103 github.com/goccy/linuxwasm2go/p90.Fn6103
func Fn6103(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p79.Fn6115
func Fn6115(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6120 github.com/goccy/linuxwasm2go/p44.Fn6120
func Fn6120(m *base.Module, l0 int64) int32
//go:linkname Fn6130 github.com/goccy/linuxwasm2go/p104.Fn6130
func Fn6130(m *base.Module, l0 int64) int64
//go:linkname Fn6140 github.com/goccy/linuxwasm2go/p104.Fn6140
func Fn6140(m *base.Module, l0 int64) int64
//go:linkname Fn6145 github.com/goccy/linuxwasm2go/p80.Fn6145
func Fn6145(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6178 github.com/goccy/linuxwasm2go/p95.Fn6178
func Fn6178(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6184 github.com/goccy/linuxwasm2go/p65.Fn6184
func Fn6184(m *base.Module, l0 int64)
//go:linkname Fn6200 github.com/goccy/linuxwasm2go/p105.Fn6200
func Fn6200(m *base.Module, l0 int64) int32
//go:linkname Fn6227 github.com/goccy/linuxwasm2go/p77.Fn6227
func Fn6227(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6242 github.com/goccy/linuxwasm2go/p70.Fn6242
func Fn6242(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6254 github.com/goccy/linuxwasm2go/p90.Fn6254
func Fn6254(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn6257 github.com/goccy/linuxwasm2go/p48.Fn6257
func Fn6257(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn6260 github.com/goccy/linuxwasm2go/p94.Fn6260
func Fn6260(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6283 github.com/goccy/linuxwasm2go/p21.Fn6283
func Fn6283(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6286 github.com/goccy/linuxwasm2go/p105.Fn6286
func Fn6286(m *base.Module, l0 int64) int32
//go:linkname Fn6298 github.com/goccy/linuxwasm2go/p66.Fn6298
func Fn6298(m *base.Module, l0 int64)
//go:linkname Fn6628 github.com/goccy/linuxwasm2go/p99.Fn6628
func Fn6628(m *base.Module, l0 int64)
//go:linkname Fn6634 github.com/goccy/linuxwasm2go/p72.Fn6634
func Fn6634(m *base.Module, l0 int64) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6664 github.com/goccy/linuxwasm2go/p103.Fn6664
func Fn6664(m *base.Module, l0 int32) int32
//go:linkname Fn6695 github.com/goccy/linuxwasm2go/p101.Fn6695
func Fn6695(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6699 github.com/goccy/linuxwasm2go/p102.Fn6699
func Fn6699(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6710 github.com/goccy/linuxwasm2go/p103.Fn6710
func Fn6710(m *base.Module, l0 int64) int32
//go:linkname Fn6712 github.com/goccy/linuxwasm2go/p103.Fn6712
func Fn6712(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6739 github.com/goccy/linuxwasm2go/p103.Fn6739
func Fn6739(m *base.Module, l0 int32) int32
//go:linkname Fn6826 github.com/goccy/linuxwasm2go/p94.Fn6826
func Fn6826(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p12.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6947 github.com/goccy/linuxwasm2go/p51.Fn6947
func Fn6947(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6996 github.com/goccy/linuxwasm2go/p104.Fn6996
func Fn6996(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn6997 github.com/goccy/linuxwasm2go/p104.Fn6997
func Fn6997(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn7129 github.com/goccy/linuxwasm2go/p94.Fn7129
func Fn7129(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7131 github.com/goccy/linuxwasm2go/p99.Fn7131
func Fn7131(m *base.Module, l0 int64)
//go:linkname Fn7360 github.com/goccy/linuxwasm2go/p98.Fn7360
func Fn7360(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7373 github.com/goccy/linuxwasm2go/p48.Fn7373
func Fn7373(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p91.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p93.Fn7423
func Fn7423(m *base.Module, l0 int64)
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p97.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7454 github.com/goccy/linuxwasm2go/p104.Fn7454
func Fn7454(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p99.Fn7456
func Fn7456(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p99.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p79.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p49.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p27.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p92.Fn7585
func Fn7585(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7587 github.com/goccy/linuxwasm2go/p90.Fn7587
func Fn7587(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p83.Fn7590
func Fn7590(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7707 github.com/goccy/linuxwasm2go/p102.Fn7707
func Fn7707(m *base.Module, l0 int64)
//go:linkname Fn7751 github.com/goccy/linuxwasm2go/p48.Fn7751
func Fn7751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7779 github.com/goccy/linuxwasm2go/p101.Fn7779
func Fn7779(m *base.Module, l0 int64) int32
//go:linkname Fn7792 github.com/goccy/linuxwasm2go/p70.Fn7792
func Fn7792(m *base.Module, l0 int64) int64
//go:linkname Fn7799 github.com/goccy/linuxwasm2go/p65.Fn7799
func Fn7799(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(m *base.Module, l0 int64)
//go:linkname Fn7829 github.com/goccy/linuxwasm2go/p65.Fn7829
func Fn7829(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p102.Fn7830
func Fn7830(m *base.Module, l0 int64)
//go:linkname Fn7831 github.com/goccy/linuxwasm2go/p103.Fn7831
func Fn7831(m *base.Module, l0 int64)
//go:linkname Fn7865 github.com/goccy/linuxwasm2go/p87.Fn7865
func Fn7865(m *base.Module, l0 int32, l1 int32)
//go:linkname Fn7982 github.com/goccy/linuxwasm2go/p87.Fn7982
func Fn7982(m *base.Module, l0 int64) int64
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p70.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8112 github.com/goccy/linuxwasm2go/p105.Fn8112
func Fn8112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8231 github.com/goccy/linuxwasm2go/p76.Fn8231
func Fn8231(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p99.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8327 github.com/goccy/linuxwasm2go/p78.Fn8327
func Fn8327(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p91.Fn8375
func Fn8375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8376 github.com/goccy/linuxwasm2go/p72.Fn8376
func Fn8376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8506 github.com/goccy/linuxwasm2go/p63.Fn8506
func Fn8506(m *base.Module, l0 int64) int32
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p49.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p14.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p104.Fn8699
func Fn8699(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8703 github.com/goccy/linuxwasm2go/p80.Fn8703
func Fn8703(m *base.Module)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8749 github.com/goccy/linuxwasm2go/p100.Fn8749
func Fn8749(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8770 github.com/goccy/linuxwasm2go/p14.Fn8770
func Fn8770(m *base.Module, l0 int64) int32
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p14.Fn8771
func Fn8771(m *base.Module, l0 int64)
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p98.Fn8792
func Fn8792(m *base.Module)
//go:linkname Fn8847 github.com/goccy/linuxwasm2go/p72.Fn8847
func Fn8847(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8876 github.com/goccy/linuxwasm2go/p105.Fn8876
func Fn8876(m *base.Module, l0 int64) int64
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9252 github.com/goccy/linuxwasm2go/p105.Fn9252
func Fn9252(m *base.Module, l0 int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p105.Fn9253
func Fn9253(m *base.Module, l0 int64) int64
//go:linkname Fn9303 github.com/goccy/linuxwasm2go/p89.Fn9303
func Fn9303(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9306 github.com/goccy/linuxwasm2go/p104.Fn9306
func Fn9306(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9320 github.com/goccy/linuxwasm2go/p102.Fn9320
func Fn9320(m *base.Module, l0 int64)
//go:linkname Fn10183 github.com/goccy/linuxwasm2go/p69.Fn10183
func Fn10183(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn10203 github.com/goccy/linuxwasm2go/p97.Fn10203
func Fn10203(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10204 github.com/goccy/linuxwasm2go/p56.Fn10204
func Fn10204(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10269 github.com/goccy/linuxwasm2go/p41.Fn10269
func Fn10269(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10325 github.com/goccy/linuxwasm2go/p25.Fn10325
func Fn10325(m *base.Module, l0 int64) int32
//go:linkname Fn10420 github.com/goccy/linuxwasm2go/p105.Fn10420
func Fn10420(m *base.Module, l0 int64)
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p71.Fn10509
func Fn10509(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p97.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10516 github.com/goccy/linuxwasm2go/p71.Fn10516
func Fn10516(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10519 github.com/goccy/linuxwasm2go/p41.Fn10519
func Fn10519(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p47.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p102.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10622 github.com/goccy/linuxwasm2go/p99.Fn10622
func Fn10622(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10629 github.com/goccy/linuxwasm2go/p102.Fn10629
func Fn10629(m *base.Module, l0 int64)
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p15.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10683 github.com/goccy/linuxwasm2go/p103.Fn10683
func Fn10683(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10758 github.com/goccy/linuxwasm2go/p88.Fn10758
func Fn10758(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10828 github.com/goccy/linuxwasm2go/p103.Fn10828
func Fn10828(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10834 github.com/goccy/linuxwasm2go/p51.Fn10834
func Fn10834(m *base.Module, l0 int64)
//go:linkname Fn10836 github.com/goccy/linuxwasm2go/p104.Fn10836
func Fn10836(m *base.Module, l0 int64)
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p103.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10921 github.com/goccy/linuxwasm2go/p105.Fn10921
func Fn10921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10929 github.com/goccy/linuxwasm2go/p59.Fn10929
func Fn10929(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10930 github.com/goccy/linuxwasm2go/p15.Fn10930
func Fn10930(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32
//go:linkname Fn11091 github.com/goccy/linuxwasm2go/p45.Fn11091
func Fn11091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11186 github.com/goccy/linuxwasm2go/p94.Fn11186
func Fn11186(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn11278 github.com/goccy/linuxwasm2go/p73.Fn11278
func Fn11278(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p62.Fn11500
func Fn11500(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p89.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11511 github.com/goccy/linuxwasm2go/p57.Fn11511
func Fn11511(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p101.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11514 github.com/goccy/linuxwasm2go/p71.Fn11514
func Fn11514(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p98.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11550 github.com/goccy/linuxwasm2go/p99.Fn11550
func Fn11550(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn11602 github.com/goccy/linuxwasm2go/p44.Fn11602
func Fn11602(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p104.Fn11603
func Fn11603(m *base.Module, l0 int64)
//go:linkname Fn11796 github.com/goccy/linuxwasm2go/p98.Fn11796
func Fn11796(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12278 github.com/goccy/linuxwasm2go/p85.Fn12278
func Fn12278(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12287 github.com/goccy/linuxwasm2go/p17.Fn12287
func Fn12287(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12318 github.com/goccy/linuxwasm2go/p27.Fn12318
func Fn12318(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12363 github.com/goccy/linuxwasm2go/p104.Fn12363
func Fn12363(m *base.Module, l0 int64)
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p99.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12382 github.com/goccy/linuxwasm2go/p75.Fn12382
func Fn12382(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12502 github.com/goccy/linuxwasm2go/p17.Fn12502
func Fn12502(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12539 github.com/goccy/linuxwasm2go/p42.Fn12539
func Fn12539(m *base.Module, l0 int64)
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p28.Fn12723
func Fn12723(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12741 github.com/goccy/linuxwasm2go/p104.Fn12741
func Fn12741(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12756 github.com/goccy/linuxwasm2go/p77.Fn12756
func Fn12756(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32
//go:linkname Fn12826 github.com/goccy/linuxwasm2go/p71.Fn12826
func Fn12826(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12837 github.com/goccy/linuxwasm2go/p85.Fn12837
func Fn12837(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12838 github.com/goccy/linuxwasm2go/p95.Fn12838
func Fn12838(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12841 github.com/goccy/linuxwasm2go/p60.Fn12841
func Fn12841(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12868 github.com/goccy/linuxwasm2go/p68.Fn12868
func Fn12868(m *base.Module, l0 int64) int32
//go:linkname Fn13211 github.com/goccy/linuxwasm2go/p97.Fn13211
func Fn13211(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13239 github.com/goccy/linuxwasm2go/p85.Fn13239
func Fn13239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13241 github.com/goccy/linuxwasm2go/p94.Fn13241
func Fn13241(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p59.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p102.Fn13248
func Fn13248(m *base.Module, l0 int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p88.Fn13249
func Fn13249(m *base.Module, l0 int64)
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p105.Fn13277
func Fn13277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn13404 github.com/goccy/linuxwasm2go/p99.Fn13404
func Fn13404(m *base.Module, l0 int64)
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13959 github.com/goccy/linuxwasm2go/p64.Fn13959
func Fn13959(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p100.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p102.Fn14105
func Fn14105(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14107 github.com/goccy/linuxwasm2go/p100.Fn14107
func Fn14107(m *base.Module, l0 int64)
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p104.Fn14140
func Fn14140(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p95.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14201 github.com/goccy/linuxwasm2go/p54.Fn14201
func Fn14201(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p67.Fn14207
func Fn14207(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p94.Fn14285
func Fn14285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p33.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p105.Fn14435
func Fn14435(m *base.Module, l0 int64)
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p103.Fn14455
func Fn14455(m *base.Module, l0 int64)
//go:linkname Fn14456 github.com/goccy/linuxwasm2go/p91.Fn14456
func Fn14456(m *base.Module, l0 int64) int64
//go:linkname Fn14457 github.com/goccy/linuxwasm2go/p102.Fn14457
func Fn14457(m *base.Module, l0 int64) int64
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p98.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14466 github.com/goccy/linuxwasm2go/p79.Fn14466
func Fn14466(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p82.Fn14469
func Fn14469(m *base.Module, l0 int64)
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14529 github.com/goccy/linuxwasm2go/p56.Fn14529
func Fn14529(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14535 github.com/goccy/linuxwasm2go/p95.Fn14535
func Fn14535(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p81.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p64.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14560 github.com/goccy/linuxwasm2go/p64.Fn14560
func Fn14560(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p103.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14607 github.com/goccy/linuxwasm2go/p104.Fn14607
func Fn14607(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14609 github.com/goccy/linuxwasm2go/p103.Fn14609
func Fn14609(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14610 github.com/goccy/linuxwasm2go/p104.Fn14610
func Fn14610(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14632 github.com/goccy/linuxwasm2go/p65.Fn14632
func Fn14632(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn15743 github.com/goccy/linuxwasm2go/p51.Fn15743
func Fn15743(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
