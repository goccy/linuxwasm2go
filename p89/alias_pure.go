//go:build !arm64 && (!amd64 || !amd64.v2)

package p89

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn204 github.com/goccy/linuxwasm2go/p105.Fn204
func Fn204(m *base.Module, l0 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p62.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p101.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn215 github.com/goccy/linuxwasm2go/p104.Fn215
func Fn215(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p56.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn239 github.com/goccy/linuxwasm2go/p4.Fn239
func Fn239(m *base.Module, l0 int64) int32
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p16.Fn261
func Fn261(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p105.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn294 github.com/goccy/linuxwasm2go/p74.Fn294
func Fn294(m *base.Module, l0 int64) int64
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p99.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p83.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn386 github.com/goccy/linuxwasm2go/p59.Fn386
func Fn386(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn409 github.com/goccy/linuxwasm2go/p81.Fn409
func Fn409(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn419 github.com/goccy/linuxwasm2go/p93.Fn419
func Fn419(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn615 github.com/goccy/linuxwasm2go/p101.Fn615
func Fn615(m *base.Module, l0 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn766 github.com/goccy/linuxwasm2go/p77.Fn766
func Fn766(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p94.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn788 github.com/goccy/linuxwasm2go/p100.Fn788
func Fn788(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p100.Fn790
func Fn790(m *base.Module, l0 int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn793 github.com/goccy/linuxwasm2go/p104.Fn793
func Fn793(m *base.Module, l0 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn852 github.com/goccy/linuxwasm2go/p50.Fn852
func Fn852(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p83.Fn855
func Fn855(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p55.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p105.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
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
//go:linkname Fn1042 github.com/goccy/linuxwasm2go/p100.Fn1042
func Fn1042(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p102.Fn1044
func Fn1044(m *base.Module, l0 int64)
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
//go:linkname Fn1117 github.com/goccy/linuxwasm2go/p100.Fn1117
func Fn1117(m *base.Module, l0 int64) int32
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p97.Fn1123
func Fn1123(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1125 github.com/goccy/linuxwasm2go/p97.Fn1125
func Fn1125(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p104.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p55.Fn1185
func Fn1185(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p104.Fn1215
func Fn1215(m *base.Module) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p105.Fn1225
func Fn1225(m *base.Module) int64
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p49.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1317 github.com/goccy/linuxwasm2go/p86.Fn1317
func Fn1317(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn1325 github.com/goccy/linuxwasm2go/p96.Fn1325
func Fn1325(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p74.Fn1326
func Fn1326(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p100.Fn1341
func Fn1341(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p88.Fn1365
func Fn1365(m *base.Module, l0 int64) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p86.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1496 github.com/goccy/linuxwasm2go/p78.Fn1496
func Fn1496(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p86.Fn1597
func Fn1597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p76.Fn1598
func Fn1598(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p104.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p56.Fn1706
func Fn1706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1801 github.com/goccy/linuxwasm2go/p93.Fn1801
func Fn1801(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1880 github.com/goccy/linuxwasm2go/p102.Fn1880
func Fn1880(m *base.Module, l0 int64) int32
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p62.Fn1968
func Fn1968(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p83.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2026 github.com/goccy/linuxwasm2go/p93.Fn2026
func Fn2026(m *base.Module, l0 int64)
//go:linkname Fn2030 github.com/goccy/linuxwasm2go/p86.Fn2030
func Fn2030(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2033 github.com/goccy/linuxwasm2go/p76.Fn2033
func Fn2033(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p88.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p104.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p31.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p47.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p72.Fn2348
func Fn2348(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p70.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p61.Fn2500
func Fn2500(m *base.Module, l0 int64)
//go:linkname Fn2503 github.com/goccy/linuxwasm2go/p23.Fn2503
func Fn2503(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn2569 github.com/goccy/linuxwasm2go/p42.Fn2569
func Fn2569(m *base.Module, l0 int64) int64
//go:linkname Fn2576 github.com/goccy/linuxwasm2go/p96.Fn2576
func Fn2576(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p100.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p52.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p36.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2690 github.com/goccy/linuxwasm2go/p44.Fn2690
func Fn2690(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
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
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p90.Fn2706
func Fn2706(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2719 github.com/goccy/linuxwasm2go/p36.Fn2719
func Fn2719(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn2736 github.com/goccy/linuxwasm2go/p68.Fn2736
func Fn2736(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2925 github.com/goccy/linuxwasm2go/p63.Fn2925
func Fn2925(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2953 github.com/goccy/linuxwasm2go/p68.Fn2953
func Fn2953(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p94.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p75.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3025 github.com/goccy/linuxwasm2go/p93.Fn3025
func Fn3025(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3026 github.com/goccy/linuxwasm2go/p84.Fn3026
func Fn3026(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p97.Fn3042
func Fn3042(m *base.Module, l0 int64)
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p69.Fn3052
func Fn3052(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3059 github.com/goccy/linuxwasm2go/p40.Fn3059
func Fn3059(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3102 github.com/goccy/linuxwasm2go/p71.Fn3102
func Fn3102(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn3105 github.com/goccy/linuxwasm2go/p104.Fn3105
func Fn3105(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p100.Fn3171
func Fn3171(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p98.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p100.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p104.Fn3178
func Fn3178(m *base.Module, l0 int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p85.Fn3186
func Fn3186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3187 github.com/goccy/linuxwasm2go/p73.Fn3187
func Fn3187(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3198 github.com/goccy/linuxwasm2go/p92.Fn3198
func Fn3198(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3199 github.com/goccy/linuxwasm2go/p104.Fn3199
func Fn3199(m *base.Module, l0 int64)
//go:linkname Fn3201 github.com/goccy/linuxwasm2go/p79.Fn3201
func Fn3201(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn3232 github.com/goccy/linuxwasm2go/p26.Fn3232
func Fn3232(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3233 github.com/goccy/linuxwasm2go/p67.Fn3233
func Fn3233(m *base.Module, l0 int64) int32
//go:linkname Fn3245 github.com/goccy/linuxwasm2go/p71.Fn3245
func Fn3245(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3250 github.com/goccy/linuxwasm2go/p78.Fn3250
func Fn3250(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p96.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3282 github.com/goccy/linuxwasm2go/p85.Fn3282
func Fn3282(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3320 github.com/goccy/linuxwasm2go/p82.Fn3320
func Fn3320(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3322 github.com/goccy/linuxwasm2go/p93.Fn3322
func Fn3322(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p4.Fn3334
func Fn3334(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3337 github.com/goccy/linuxwasm2go/p101.Fn3337
func Fn3337(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3341 github.com/goccy/linuxwasm2go/p70.Fn3341
func Fn3341(m *base.Module, l0 int64) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3394 github.com/goccy/linuxwasm2go/p104.Fn3394
func Fn3394(m *base.Module, l0 int64)
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p91.Fn3398
func Fn3398(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p103.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p48.Fn3429
func Fn3429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3453 github.com/goccy/linuxwasm2go/p104.Fn3453
func Fn3453(m *base.Module, l0 int32) int32
//go:linkname Fn3454 github.com/goccy/linuxwasm2go/p99.Fn3454
func Fn3454(m *base.Module, l0 int32)
//go:linkname Fn3455 github.com/goccy/linuxwasm2go/p100.Fn3455
func Fn3455(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3491 github.com/goccy/linuxwasm2go/p88.Fn3491
func Fn3491(m *base.Module, l0 int64) int32
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p101.Fn3494
func Fn3494(m *base.Module, l0 int64)
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p74.Fn3516
func Fn3516(m *base.Module, l0 int64)
//go:linkname Fn3601 github.com/goccy/linuxwasm2go/p90.Fn3601
func Fn3601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3625 github.com/goccy/linuxwasm2go/p69.Fn3625
func Fn3625(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p84.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p62.Fn3751
func Fn3751(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3784 github.com/goccy/linuxwasm2go/p73.Fn3784
func Fn3784(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3859 github.com/goccy/linuxwasm2go/p105.Fn3859
func Fn3859(m *base.Module, l0 int64)
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p103.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p67.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p104.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn3926 github.com/goccy/linuxwasm2go/p105.Fn3926
func Fn3926(m *base.Module, l0 int64)
//go:linkname Fn3928 github.com/goccy/linuxwasm2go/p104.Fn3928
func Fn3928(m *base.Module, l0 int64)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p105.Fn3948
func Fn3948(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p79.Fn4014
func Fn4014(m *base.Module, l0 int64)
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p33.Fn4087
func Fn4087(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p92.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4520 github.com/goccy/linuxwasm2go/p73.Fn4520
func Fn4520(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4685 github.com/goccy/linuxwasm2go/p90.Fn4685
func Fn4685(m *base.Module, l0 int64)
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p97.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4802 github.com/goccy/linuxwasm2go/p98.Fn4802
func Fn4802(m *base.Module, l0 int64)
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p95.Fn4812
func Fn4812(m *base.Module, l0 int64)
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p36.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn4876 github.com/goccy/linuxwasm2go/p95.Fn4876
func Fn4876(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p22.Fn5035
func Fn5035(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5100 github.com/goccy/linuxwasm2go/p27.Fn5100
func Fn5100(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5102 github.com/goccy/linuxwasm2go/p27.Fn5102
func Fn5102(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn5133 github.com/goccy/linuxwasm2go/p36.Fn5133
func Fn5133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5167 github.com/goccy/linuxwasm2go/p58.Fn5167
func Fn5167(m *base.Module, l0 int64) int32
//go:linkname Fn5193 github.com/goccy/linuxwasm2go/p104.Fn5193
func Fn5193(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn5194 github.com/goccy/linuxwasm2go/p97.Fn5194
func Fn5194(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p93.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p69.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p32.Fn5352
func Fn5352(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5355 github.com/goccy/linuxwasm2go/p73.Fn5355
func Fn5355(m *base.Module, l0 int64)
//go:linkname Fn5356 github.com/goccy/linuxwasm2go/p93.Fn5356
func Fn5356(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5357 github.com/goccy/linuxwasm2go/p98.Fn5357
func Fn5357(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5385 github.com/goccy/linuxwasm2go/p94.Fn5385
func Fn5385(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p63.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p63.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5529 github.com/goccy/linuxwasm2go/p36.Fn5529
func Fn5529(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5926 github.com/goccy/linuxwasm2go/p50.Fn5926
func Fn5926(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5943 github.com/goccy/linuxwasm2go/p72.Fn5943
func Fn5943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p40.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6678 github.com/goccy/linuxwasm2go/p103.Fn6678
func Fn6678(m *base.Module, l0 int64) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p102.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6710 github.com/goccy/linuxwasm2go/p103.Fn6710
func Fn6710(m *base.Module, l0 int64) int32
//go:linkname Fn6711 github.com/goccy/linuxwasm2go/p102.Fn6711
func Fn6711(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn6894 github.com/goccy/linuxwasm2go/p74.Fn6894
func Fn6894(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p83.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7156 github.com/goccy/linuxwasm2go/p80.Fn7156
func Fn7156(m *base.Module, l0 int64)
//go:linkname Fn7370 github.com/goccy/linuxwasm2go/p99.Fn7370
func Fn7370(m *base.Module, l0 int64)
//go:linkname Fn7371 github.com/goccy/linuxwasm2go/p72.Fn7371
func Fn7371(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p39.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p97.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7454 github.com/goccy/linuxwasm2go/p104.Fn7454
func Fn7454(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p104.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p101.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p99.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p79.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p83.Fn7590
func Fn7590(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7677 github.com/goccy/linuxwasm2go/p71.Fn7677
func Fn7677(m *base.Module, l0 int64) int32
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p104.Fn7678
func Fn7678(m *base.Module, l0 int64)
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p100.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn7780 github.com/goccy/linuxwasm2go/p87.Fn7780
func Fn7780(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7805 github.com/goccy/linuxwasm2go/p90.Fn7805
func Fn7805(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8059 github.com/goccy/linuxwasm2go/p77.Fn8059
func Fn8059(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8063 github.com/goccy/linuxwasm2go/p66.Fn8063
func Fn8063(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8112 github.com/goccy/linuxwasm2go/p105.Fn8112
func Fn8112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p92.Fn8215
func Fn8215(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p94.Fn8218
func Fn8218(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8336 github.com/goccy/linuxwasm2go/p99.Fn8336
func Fn8336(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8348 github.com/goccy/linuxwasm2go/p103.Fn8348
func Fn8348(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p49.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p105.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p103.Fn8667
func Fn8667(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8774 github.com/goccy/linuxwasm2go/p14.Fn8774
func Fn8774(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8783 github.com/goccy/linuxwasm2go/p28.Fn8783
func Fn8783(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8847 github.com/goccy/linuxwasm2go/p72.Fn8847
func Fn8847(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9029 github.com/goccy/linuxwasm2go/p85.Fn9029
func Fn9029(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9031 github.com/goccy/linuxwasm2go/p100.Fn9031
func Fn9031(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p68.Fn9055
func Fn9055(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9078 github.com/goccy/linuxwasm2go/p73.Fn9078
func Fn9078(m *base.Module, l0 int64) int64
//go:linkname Fn9097 github.com/goccy/linuxwasm2go/p79.Fn9097
func Fn9097(m *base.Module, l0 int64)
//go:linkname Fn9225 github.com/goccy/linuxwasm2go/p85.Fn9225
func Fn9225(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn9226 github.com/goccy/linuxwasm2go/p63.Fn9226
func Fn9226(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9269 github.com/goccy/linuxwasm2go/p88.Fn9269
func Fn9269(m *base.Module, l0 int64)
//go:linkname Fn9299 github.com/goccy/linuxwasm2go/p74.Fn9299
func Fn9299(m *base.Module, l0 int64)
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
//go:linkname Fn9326 github.com/goccy/linuxwasm2go/p78.Fn9326
func Fn9326(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn9585 github.com/goccy/linuxwasm2go/p73.Fn9585
func Fn9585(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9599 github.com/goccy/linuxwasm2go/p36.Fn9599
func Fn9599(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10420 github.com/goccy/linuxwasm2go/p105.Fn10420
func Fn10420(m *base.Module, l0 int64)
//go:linkname Fn10421 github.com/goccy/linuxwasm2go/p63.Fn10421
func Fn10421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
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
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10532 github.com/goccy/linuxwasm2go/p95.Fn10532
func Fn10532(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10539 github.com/goccy/linuxwasm2go/p103.Fn10539
func Fn10539(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10665 github.com/goccy/linuxwasm2go/p104.Fn10665
func Fn10665(m *base.Module)
//go:linkname Fn10666 github.com/goccy/linuxwasm2go/p104.Fn10666
func Fn10666(m *base.Module, l0 int64) int32
//go:linkname Fn10670 github.com/goccy/linuxwasm2go/p101.Fn10670
func Fn10670(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10685 github.com/goccy/linuxwasm2go/p98.Fn10685
func Fn10685(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10718 github.com/goccy/linuxwasm2go/p104.Fn10718
func Fn10718(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10743 github.com/goccy/linuxwasm2go/p66.Fn10743
func Fn10743(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10746 github.com/goccy/linuxwasm2go/p81.Fn10746
func Fn10746(m *base.Module, l0 int64)
//go:linkname Fn10748 github.com/goccy/linuxwasm2go/p66.Fn10748
func Fn10748(m *base.Module, l0 int64)
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p91.Fn10824
func Fn10824(m *base.Module, l0 int64)
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p73.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10860 github.com/goccy/linuxwasm2go/p87.Fn10860
func Fn10860(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10928 github.com/goccy/linuxwasm2go/p96.Fn10928
func Fn10928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int64) int64
//go:linkname Fn10931 github.com/goccy/linuxwasm2go/p101.Fn10931
func Fn10931(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10983 github.com/goccy/linuxwasm2go/p72.Fn10983
func Fn10983(m *base.Module, l0 int64)
//go:linkname Fn10986 github.com/goccy/linuxwasm2go/p63.Fn10986
func Fn10986(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11203 github.com/goccy/linuxwasm2go/p64.Fn11203
func Fn11203(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11204 github.com/goccy/linuxwasm2go/p69.Fn11204
func Fn11204(m *base.Module, l0 int64) int64
//go:linkname Fn11215 github.com/goccy/linuxwasm2go/p92.Fn11215
func Fn11215(m *base.Module, l0 int64)
//go:linkname Fn11216 github.com/goccy/linuxwasm2go/p103.Fn11216
func Fn11216(m *base.Module, l0 int64)
//go:linkname Fn11218 github.com/goccy/linuxwasm2go/p105.Fn11218
func Fn11218(m *base.Module, l0 int64) int32
//go:linkname Fn11223 github.com/goccy/linuxwasm2go/p98.Fn11223
func Fn11223(m *base.Module, l0 int64)
//go:linkname Fn11393 github.com/goccy/linuxwasm2go/p77.Fn11393
func Fn11393(m *base.Module, l0 int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p102.Fn11456
func Fn11456(m *base.Module, l0 int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p103.Fn11457
func Fn11457(m *base.Module, l0 int64)
//go:linkname Fn11473 github.com/goccy/linuxwasm2go/p44.Fn11473
func Fn11473(m *base.Module, l0 int64)
//go:linkname Fn11474 github.com/goccy/linuxwasm2go/p54.Fn11474
func Fn11474(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p98.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11602 github.com/goccy/linuxwasm2go/p44.Fn11602
func Fn11602(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12274 github.com/goccy/linuxwasm2go/p50.Fn12274
func Fn12274(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p20.Fn12335
func Fn12335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn12338 github.com/goccy/linuxwasm2go/p16.Fn12338
func Fn12338(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn12704 github.com/goccy/linuxwasm2go/p32.Fn12704
func Fn12704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12910 github.com/goccy/linuxwasm2go/p51.Fn12910
func Fn12910(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn13198 github.com/goccy/linuxwasm2go/p84.Fn13198
func Fn13198(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13201 github.com/goccy/linuxwasm2go/p68.Fn13201
func Fn13201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13202 github.com/goccy/linuxwasm2go/p93.Fn13202
func Fn13202(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13203 github.com/goccy/linuxwasm2go/p58.Fn13203
func Fn13203(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn13204 github.com/goccy/linuxwasm2go/p94.Fn13204
func Fn13204(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13205 github.com/goccy/linuxwasm2go/p100.Fn13205
func Fn13205(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13239 github.com/goccy/linuxwasm2go/p85.Fn13239
func Fn13239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13242 github.com/goccy/linuxwasm2go/p94.Fn13242
func Fn13242(m *base.Module, l0 int64)
//go:linkname Fn13243 github.com/goccy/linuxwasm2go/p63.Fn13243
func Fn13243(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p59.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13250 github.com/goccy/linuxwasm2go/p98.Fn13250
func Fn13250(m *base.Module, l0 int64)
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p105.Fn13277
func Fn13277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn13454 github.com/goccy/linuxwasm2go/p61.Fn13454
func Fn13454(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13464 github.com/goccy/linuxwasm2go/p99.Fn13464
func Fn13464(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13472 github.com/goccy/linuxwasm2go/p97.Fn13472
func Fn13472(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13485 github.com/goccy/linuxwasm2go/p41.Fn13485
func Fn13485(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13493 github.com/goccy/linuxwasm2go/p30.Fn13493
func Fn13493(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13516 github.com/goccy/linuxwasm2go/p76.Fn13516
func Fn13516(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13706 github.com/goccy/linuxwasm2go/p66.Fn13706
func Fn13706(m *base.Module, l0 int64) int32
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p73.Fn13965
func Fn13965(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14096 github.com/goccy/linuxwasm2go/p94.Fn14096
func Fn14096(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14141 github.com/goccy/linuxwasm2go/p97.Fn14141
func Fn14141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p95.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14149 github.com/goccy/linuxwasm2go/p82.Fn14149
func Fn14149(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p49.Fn14151
func Fn14151(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14156 github.com/goccy/linuxwasm2go/p82.Fn14156
func Fn14156(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14157 github.com/goccy/linuxwasm2go/p80.Fn14157
func Fn14157(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14158 github.com/goccy/linuxwasm2go/p87.Fn14158
func Fn14158(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14161 github.com/goccy/linuxwasm2go/p62.Fn14161
func Fn14161(m *base.Module, l0 int64) int32
//go:linkname Fn14170 github.com/goccy/linuxwasm2go/p76.Fn14170
func Fn14170(m *base.Module, l0 int64) int32
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p67.Fn14207
func Fn14207(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p33.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p44.Fn14437
func Fn14437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p103.Fn14455
func Fn14455(m *base.Module, l0 int64)
//go:linkname Fn14456 github.com/goccy/linuxwasm2go/p91.Fn14456
func Fn14456(m *base.Module, l0 int64) int64
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p74.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14551 github.com/goccy/linuxwasm2go/p72.Fn14551
func Fn14551(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14552 github.com/goccy/linuxwasm2go/p42.Fn14552
func Fn14552(m *base.Module, l0 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p98.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn15756 github.com/goccy/linuxwasm2go/p63.Fn15756
func Fn15756(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p105.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
