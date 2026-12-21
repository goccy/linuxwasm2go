//go:build !arm64 && (!amd64 || !amd64.v2)

package p40

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p62.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p104.Fn217
func Fn217(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p105.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn287 github.com/goccy/linuxwasm2go/p94.Fn287
func Fn287(m *base.Module) int32
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p99.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn360 github.com/goccy/linuxwasm2go/p103.Fn360
func Fn360(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn372 github.com/goccy/linuxwasm2go/p83.Fn372
func Fn372(m *base.Module, l0 int64)
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn391 github.com/goccy/linuxwasm2go/p101.Fn391
func Fn391(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p100.Fn402
func Fn402(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p105.Fn405
func Fn405(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p98.Fn496
func Fn496(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p101.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p103.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p98.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p82.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p100.Fn505
func Fn505(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p105.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p35.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p64.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn607 github.com/goccy/linuxwasm2go/p104.Fn607
func Fn607(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn614 github.com/goccy/linuxwasm2go/p103.Fn614
func Fn614(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn769 github.com/goccy/linuxwasm2go/p98.Fn769
func Fn769(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p99.Fn781
func Fn781(m *base.Module, l0 int32) int32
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
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p83.Fn855
func Fn855(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn860 github.com/goccy/linuxwasm2go/p46.Fn860
func Fn860(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn872 github.com/goccy/linuxwasm2go/p66.Fn872
func Fn872(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p55.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1012 github.com/goccy/linuxwasm2go/p99.Fn1012
func Fn1012(m *base.Module, l0 int64)
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p105.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1017 github.com/goccy/linuxwasm2go/p88.Fn1017
func Fn1017(m *base.Module, l0 int64)
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p5.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p98.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1036 github.com/goccy/linuxwasm2go/p104.Fn1036
func Fn1036(m *base.Module, l0 int64) int64
//go:linkname Fn1037 github.com/goccy/linuxwasm2go/p102.Fn1037
func Fn1037(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1039 github.com/goccy/linuxwasm2go/p95.Fn1039
func Fn1039(m *base.Module, l0 int64)
//go:linkname Fn1042 github.com/goccy/linuxwasm2go/p100.Fn1042
func Fn1042(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p102.Fn1044
func Fn1044(m *base.Module, l0 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p105.Fn1289
func Fn1289(m *base.Module, l0 int64)
//go:linkname Fn1290 github.com/goccy/linuxwasm2go/p89.Fn1290
func Fn1290(m *base.Module, l0 int64)
//go:linkname Fn1292 github.com/goccy/linuxwasm2go/p95.Fn1292
func Fn1292(m *base.Module, l0 int64)
//go:linkname Fn1298 github.com/goccy/linuxwasm2go/p95.Fn1298
func Fn1298(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1377 github.com/goccy/linuxwasm2go/p102.Fn1377
func Fn1377(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p104.Fn1390
func Fn1390(m *base.Module, l0 int64)
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p103.Fn1396
func Fn1396(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p93.Fn1397
func Fn1397(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p93.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1801 github.com/goccy/linuxwasm2go/p93.Fn1801
func Fn1801(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1861 github.com/goccy/linuxwasm2go/p82.Fn1861
func Fn1861(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1863 github.com/goccy/linuxwasm2go/p82.Fn1863
func Fn1863(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1864 github.com/goccy/linuxwasm2go/p81.Fn1864
func Fn1864(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1969 github.com/goccy/linuxwasm2go/p91.Fn1969
func Fn1969(m *base.Module, l0 int64)
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p100.Fn1973
func Fn1973(m *base.Module, l0 int64) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1984 github.com/goccy/linuxwasm2go/p55.Fn1984
func Fn1984(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p105.Fn1986
func Fn1986(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p86.Fn1988
func Fn1988(m *base.Module, l0 int64)
//go:linkname Fn1993 github.com/goccy/linuxwasm2go/p105.Fn1993
func Fn1993(m *base.Module, l0 int64)
//go:linkname Fn1994 github.com/goccy/linuxwasm2go/p91.Fn1994
func Fn1994(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p59.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn1997 github.com/goccy/linuxwasm2go/p66.Fn1997
func Fn1997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2012 github.com/goccy/linuxwasm2go/p60.Fn2012
func Fn2012(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2019 github.com/goccy/linuxwasm2go/p75.Fn2019
func Fn2019(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p88.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p56.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2106 github.com/goccy/linuxwasm2go/p88.Fn2106
func Fn2106(m *base.Module)
//go:linkname Fn2107 github.com/goccy/linuxwasm2go/p84.Fn2107
func Fn2107(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p62.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2117 github.com/goccy/linuxwasm2go/p69.Fn2117
func Fn2117(m *base.Module, l0 int64)
//go:linkname Fn2118 github.com/goccy/linuxwasm2go/p71.Fn2118
func Fn2118(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p43.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2124 github.com/goccy/linuxwasm2go/p64.Fn2124
func Fn2124(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2163 github.com/goccy/linuxwasm2go/p64.Fn2163
func Fn2163(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn2168 github.com/goccy/linuxwasm2go/p37.Fn2168
func Fn2168(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2234 github.com/goccy/linuxwasm2go/p103.Fn2234
func Fn2234(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p102.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p66.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn2419 github.com/goccy/linuxwasm2go/p47.Fn2419
func Fn2419(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2440 github.com/goccy/linuxwasm2go/p101.Fn2440
func Fn2440(m *base.Module, l0 int64)
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p105.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2493 github.com/goccy/linuxwasm2go/p99.Fn2493
func Fn2493(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p68.Fn2547
func Fn2547(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2548 github.com/goccy/linuxwasm2go/p88.Fn2548
func Fn2548(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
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
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p79.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p62.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2832 github.com/goccy/linuxwasm2go/p90.Fn2832
func Fn2832(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2903 github.com/goccy/linuxwasm2go/p51.Fn2903
func Fn2903(m *base.Module, l0 int64) int32
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p94.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p98.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3000 github.com/goccy/linuxwasm2go/p72.Fn3000
func Fn3000(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn3015 github.com/goccy/linuxwasm2go/p83.Fn3015
func Fn3015(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p75.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3037 github.com/goccy/linuxwasm2go/p90.Fn3037
func Fn3037(m *base.Module, l0 int64)
//go:linkname Fn3040 github.com/goccy/linuxwasm2go/p101.Fn3040
func Fn3040(m *base.Module, l0 int64)
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p97.Fn3042
func Fn3042(m *base.Module, l0 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3112 github.com/goccy/linuxwasm2go/p102.Fn3112
func Fn3112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3117 github.com/goccy/linuxwasm2go/p94.Fn3117
func Fn3117(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3119 github.com/goccy/linuxwasm2go/p89.Fn3119
func Fn3119(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p98.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p100.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p96.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3359 github.com/goccy/linuxwasm2go/p104.Fn3359
func Fn3359(m *base.Module) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p86.Fn3404
func Fn3404(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p61.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3409 github.com/goccy/linuxwasm2go/p104.Fn3409
func Fn3409(m *base.Module, l0 int64) int32
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p101.Fn3414
func Fn3414(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3416 github.com/goccy/linuxwasm2go/p98.Fn3416
func Fn3416(m *base.Module, l0 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3590 github.com/goccy/linuxwasm2go/p73.Fn3590
func Fn3590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3591 github.com/goccy/linuxwasm2go/p74.Fn3591
func Fn3591(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3716 github.com/goccy/linuxwasm2go/p93.Fn3716
func Fn3716(m *base.Module, l0 int64)
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3726 github.com/goccy/linuxwasm2go/p99.Fn3726
func Fn3726(m *base.Module, l0 int64)
//go:linkname Fn3730 github.com/goccy/linuxwasm2go/p91.Fn3730
func Fn3730(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p76.Fn3752
func Fn3752(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3771 github.com/goccy/linuxwasm2go/p82.Fn3771
func Fn3771(m *base.Module, l0 int64) int32
//go:linkname Fn3779 github.com/goccy/linuxwasm2go/p102.Fn3779
func Fn3779(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p103.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3863 github.com/goccy/linuxwasm2go/p102.Fn3863
func Fn3863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3864 github.com/goccy/linuxwasm2go/p103.Fn3864
func Fn3864(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3865 github.com/goccy/linuxwasm2go/p102.Fn3865
func Fn3865(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3868 github.com/goccy/linuxwasm2go/p64.Fn3868
func Fn3868(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p97.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3961 github.com/goccy/linuxwasm2go/p38.Fn3961
func Fn3961(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p70.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p31.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4192 github.com/goccy/linuxwasm2go/p38.Fn4192
func Fn4192(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p39.Fn4328
func Fn4328(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p97.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4872 github.com/goccy/linuxwasm2go/p92.Fn4872
func Fn4872(m *base.Module, l0 int64) int32
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p88.Fn4873
func Fn4873(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p94.Fn4874
func Fn4874(m *base.Module, l0 int64) int32
//go:linkname Fn4875 github.com/goccy/linuxwasm2go/p91.Fn4875
func Fn4875(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4877 github.com/goccy/linuxwasm2go/p87.Fn4877
func Fn4877(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p63.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p55.Fn4985
func Fn4985(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4991 github.com/goccy/linuxwasm2go/p28.Fn4991
func Fn4991(m *base.Module, l0 int64) int32
//go:linkname Fn4994 github.com/goccy/linuxwasm2go/p85.Fn4994
func Fn4994(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p2.Fn4997
func Fn4997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5005 github.com/goccy/linuxwasm2go/p44.Fn5005
func Fn5005(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn5027 github.com/goccy/linuxwasm2go/p99.Fn5027
func Fn5027(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5029 github.com/goccy/linuxwasm2go/p102.Fn5029
func Fn5029(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p80.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p50.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5332 github.com/goccy/linuxwasm2go/p60.Fn5332
func Fn5332(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p84.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p73.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5369 github.com/goccy/linuxwasm2go/p105.Fn5369
func Fn5369(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5386 github.com/goccy/linuxwasm2go/p105.Fn5386
func Fn5386(m *base.Module, l0 int64) int32
//go:linkname Fn5881 github.com/goccy/linuxwasm2go/p47.Fn5881
func Fn5881(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5886 github.com/goccy/linuxwasm2go/p68.Fn5886
func Fn5886(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p92.Fn6519
func Fn6519(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6534 github.com/goccy/linuxwasm2go/p76.Fn6534
func Fn6534(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6666 github.com/goccy/linuxwasm2go/p77.Fn6666
func Fn6666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6670 github.com/goccy/linuxwasm2go/p102.Fn6670
func Fn6670(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p102.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6699 github.com/goccy/linuxwasm2go/p102.Fn6699
func Fn6699(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6713 github.com/goccy/linuxwasm2go/p102.Fn6713
func Fn6713(m *base.Module, l0 int64)
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p102.Fn6717
func Fn6717(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6732 github.com/goccy/linuxwasm2go/p102.Fn6732
func Fn6732(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6947 github.com/goccy/linuxwasm2go/p51.Fn6947
func Fn6947(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p95.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn6999 github.com/goccy/linuxwasm2go/p103.Fn6999
func Fn6999(m *base.Module, l0 int32) int32
//go:linkname Fn7011 github.com/goccy/linuxwasm2go/p60.Fn7011
func Fn7011(m *base.Module, l0 int64)
//go:linkname Fn7012 github.com/goccy/linuxwasm2go/p84.Fn7012
func Fn7012(m *base.Module, l0 int64)
//go:linkname Fn7018 github.com/goccy/linuxwasm2go/p105.Fn7018
func Fn7018(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn7138 github.com/goccy/linuxwasm2go/p35.Fn7138
func Fn7138(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7139 github.com/goccy/linuxwasm2go/p58.Fn7139
func Fn7139(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7145 github.com/goccy/linuxwasm2go/p86.Fn7145
func Fn7145(m *base.Module, l0 int64) int32
//go:linkname Fn7147 github.com/goccy/linuxwasm2go/p90.Fn7147
func Fn7147(m *base.Module, l0 int64)
//go:linkname Fn7185 github.com/goccy/linuxwasm2go/p95.Fn7185
func Fn7185(m *base.Module, l0 int64)
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p39.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7386 github.com/goccy/linuxwasm2go/p92.Fn7386
func Fn7386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7393 github.com/goccy/linuxwasm2go/p75.Fn7393
func Fn7393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7399 github.com/goccy/linuxwasm2go/p34.Fn7399
func Fn7399(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn7402 github.com/goccy/linuxwasm2go/p73.Fn7402
func Fn7402(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7454 github.com/goccy/linuxwasm2go/p104.Fn7454
func Fn7454(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7463 github.com/goccy/linuxwasm2go/p72.Fn7463
func Fn7463(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7587 github.com/goccy/linuxwasm2go/p90.Fn7587
func Fn7587(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7593 github.com/goccy/linuxwasm2go/p90.Fn7593
func Fn7593(m *base.Module, l0 int64) int32
//go:linkname Fn7601 github.com/goccy/linuxwasm2go/p100.Fn7601
func Fn7601(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7705 github.com/goccy/linuxwasm2go/p105.Fn7705
func Fn7705(m *base.Module, l0 int64) int64
//go:linkname Fn7706 github.com/goccy/linuxwasm2go/p104.Fn7706
func Fn7706(m *base.Module, l0 int64) int64
//go:linkname Fn7707 github.com/goccy/linuxwasm2go/p102.Fn7707
func Fn7707(m *base.Module, l0 int64)
//go:linkname Fn7754 github.com/goccy/linuxwasm2go/p98.Fn7754
func Fn7754(m *base.Module, l0 int64)
//go:linkname Fn7756 github.com/goccy/linuxwasm2go/p72.Fn7756
func Fn7756(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7779 github.com/goccy/linuxwasm2go/p101.Fn7779
func Fn7779(m *base.Module, l0 int64) int32
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p104.Fn7810
func Fn7810(m *base.Module, l0 int64)
//go:linkname Fn8661 github.com/goccy/linuxwasm2go/p93.Fn8661
func Fn8661(m *base.Module, l0 int64)
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p14.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p105.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9252 github.com/goccy/linuxwasm2go/p105.Fn9252
func Fn9252(m *base.Module, l0 int64)
//go:linkname Fn9255 github.com/goccy/linuxwasm2go/p105.Fn9255
func Fn9255(m *base.Module, l0 int64)
//go:linkname Fn9269 github.com/goccy/linuxwasm2go/p88.Fn9269
func Fn9269(m *base.Module, l0 int64)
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
//go:linkname Fn9486 github.com/goccy/linuxwasm2go/p104.Fn9486
func Fn9486(m *base.Module, l0 int64) int32
//go:linkname Fn10364 github.com/goccy/linuxwasm2go/p101.Fn10364
func Fn10364(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10422 github.com/goccy/linuxwasm2go/p57.Fn10422
func Fn10422(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10427 github.com/goccy/linuxwasm2go/p104.Fn10427
func Fn10427(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10453 github.com/goccy/linuxwasm2go/p70.Fn10453
func Fn10453(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p65.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p103.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p93.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10513 github.com/goccy/linuxwasm2go/p97.Fn10513
func Fn10513(m *base.Module, l0 int64) int32
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p88.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p80.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p47.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p39.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10539 github.com/goccy/linuxwasm2go/p103.Fn10539
func Fn10539(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10555 github.com/goccy/linuxwasm2go/p96.Fn10555
func Fn10555(m *base.Module, l0 int64) int32
//go:linkname Fn10587 github.com/goccy/linuxwasm2go/p60.Fn10587
func Fn10587(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10599 github.com/goccy/linuxwasm2go/p77.Fn10599
func Fn10599(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10606 github.com/goccy/linuxwasm2go/p101.Fn10606
func Fn10606(m *base.Module, l0 int64)
//go:linkname Fn10607 github.com/goccy/linuxwasm2go/p49.Fn10607
func Fn10607(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10718 github.com/goccy/linuxwasm2go/p104.Fn10718
func Fn10718(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p99.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10976 github.com/goccy/linuxwasm2go/p105.Fn10976
func Fn10976(m *base.Module) int32
//go:linkname Fn10986 github.com/goccy/linuxwasm2go/p63.Fn10986
func Fn10986(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11167 github.com/goccy/linuxwasm2go/p91.Fn11167
func Fn11167(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn11237 github.com/goccy/linuxwasm2go/p86.Fn11237
func Fn11237(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11602 github.com/goccy/linuxwasm2go/p44.Fn11602
func Fn11602(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p104.Fn11603
func Fn11603(m *base.Module, l0 int64)
//go:linkname Fn12234 github.com/goccy/linuxwasm2go/p77.Fn12234
func Fn12234(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12274 github.com/goccy/linuxwasm2go/p50.Fn12274
func Fn12274(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12287 github.com/goccy/linuxwasm2go/p17.Fn12287
func Fn12287(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12306 github.com/goccy/linuxwasm2go/p104.Fn12306
func Fn12306(m *base.Module, l0 int64)
//go:linkname Fn12336 github.com/goccy/linuxwasm2go/p96.Fn12336
func Fn12336(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12355 github.com/goccy/linuxwasm2go/p66.Fn12355
func Fn12355(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12363 github.com/goccy/linuxwasm2go/p104.Fn12363
func Fn12363(m *base.Module, l0 int64)
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p99.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12382 github.com/goccy/linuxwasm2go/p75.Fn12382
func Fn12382(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12531 github.com/goccy/linuxwasm2go/p88.Fn12531
func Fn12531(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p28.Fn12723
func Fn12723(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12868 github.com/goccy/linuxwasm2go/p68.Fn12868
func Fn12868(m *base.Module, l0 int64) int32
//go:linkname Fn13022 github.com/goccy/linuxwasm2go/p42.Fn13022
func Fn13022(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32) int32
//go:linkname Fn13023 github.com/goccy/linuxwasm2go/p60.Fn13023
func Fn13023(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13037 github.com/goccy/linuxwasm2go/p65.Fn13037
func Fn13037(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn13076 github.com/goccy/linuxwasm2go/p67.Fn13076
func Fn13076(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn13096 github.com/goccy/linuxwasm2go/p69.Fn13096
func Fn13096(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13445 github.com/goccy/linuxwasm2go/p97.Fn13445
func Fn13445(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13508 github.com/goccy/linuxwasm2go/p38.Fn13508
func Fn13508(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int32) int64
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14259 github.com/goccy/linuxwasm2go/p29.Fn14259
func Fn14259(m *base.Module, l0 int64) int32
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p98.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14498 github.com/goccy/linuxwasm2go/p71.Fn14498
func Fn14498(m *base.Module, l0 int64) int32
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p103.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p105.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p60.Fn15804
func Fn15804(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15810 github.com/goccy/linuxwasm2go/p67.Fn15810
func Fn15810(m *base.Module, l0 int64)
//go:linkname Fn15811 github.com/goccy/linuxwasm2go/p34.Fn15811
func Fn15811(m *base.Module, l0 int64)
//go:linkname Fn15839 github.com/goccy/linuxwasm2go/p17.Fn15839
func Fn15839(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15874 github.com/goccy/linuxwasm2go/p42.Fn15874
func Fn15874(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15926 github.com/goccy/linuxwasm2go/p73.Fn15926
func Fn15926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32)
