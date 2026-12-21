//go:build !arm64 && (!amd64 || !amd64.v2)

package p100

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn181 github.com/goccy/linuxwasm2go/p37.Fn181
func Fn181(m *base.Module, l0 int64)
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p62.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p101.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p56.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p95.Fn226
func Fn226(m *base.Module, l0 int64)
//go:linkname Fn231 github.com/goccy/linuxwasm2go/p96.Fn231
func Fn231(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p103.Fn237
func Fn237(m *base.Module, l0 int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p16.Fn261
func Fn261(m *base.Module) int32
//go:linkname Fn262 github.com/goccy/linuxwasm2go/p104.Fn262
func Fn262(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p105.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p55.Fn335
func Fn335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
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
//go:linkname Fn507 github.com/goccy/linuxwasm2go/p53.Fn507
func Fn507(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p92.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p93.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn528 github.com/goccy/linuxwasm2go/p101.Fn528
func Fn528(m *base.Module, l0 int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p101.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn607 github.com/goccy/linuxwasm2go/p104.Fn607
func Fn607(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn612 github.com/goccy/linuxwasm2go/p101.Fn612
func Fn612(m *base.Module, l0 int64) int64
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn627 github.com/goccy/linuxwasm2go/p97.Fn627
func Fn627(m *base.Module)
//go:linkname Fn680 github.com/goccy/linuxwasm2go/p95.Fn680
func Fn680(m *base.Module, l0 int64)
//go:linkname Fn703 github.com/goccy/linuxwasm2go/p61.Fn703
func Fn703(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p92.Fn704
func Fn704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn710 github.com/goccy/linuxwasm2go/p104.Fn710
func Fn710(m *base.Module, l0 int64)
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn729 github.com/goccy/linuxwasm2go/p91.Fn729
func Fn729(m *base.Module, l0 int64)
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p94.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn769 github.com/goccy/linuxwasm2go/p98.Fn769
func Fn769(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p41.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p105.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn793 github.com/goccy/linuxwasm2go/p104.Fn793
func Fn793(m *base.Module, l0 int64)
//go:linkname Fn796 github.com/goccy/linuxwasm2go/p104.Fn796
func Fn796(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p98.Fn797
func Fn797(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p61.Fn799
func Fn799(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p76.Fn811
func Fn811(m *base.Module)
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p29.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p102.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn826 github.com/goccy/linuxwasm2go/p102.Fn826
func Fn826(m *base.Module, l0 int64) int64
//go:linkname Fn913 github.com/goccy/linuxwasm2go/p69.Fn913
func Fn913(m *base.Module, l0 int64) int32
//go:linkname Fn970 github.com/goccy/linuxwasm2go/p83.Fn970
func Fn970(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p86.Fn971
func Fn971(m *base.Module, l0 int64) int64
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p81.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p105.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p105.Fn1024
func Fn1024(m *base.Module, l0 int64)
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
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p102.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p105.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p53.Fn1080
func Fn1080(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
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
//go:linkname Fn1116 github.com/goccy/linuxwasm2go/p102.Fn1116
func Fn1116(m *base.Module, l0 int64)
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p104.Fn1120
func Fn1120(m *base.Module, l0 int64) int32
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p30.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1127 github.com/goccy/linuxwasm2go/p103.Fn1127
func Fn1127(m *base.Module) int32
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p93.Fn1128
func Fn1128(m *base.Module)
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
//go:linkname Fn1148 github.com/goccy/linuxwasm2go/p85.Fn1148
func Fn1148(m *base.Module, l0 int64)
//go:linkname Fn1149 github.com/goccy/linuxwasm2go/p104.Fn1149
func Fn1149(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1167 github.com/goccy/linuxwasm2go/p104.Fn1167
func Fn1167(m *base.Module) int32
//go:linkname Fn1168 github.com/goccy/linuxwasm2go/p103.Fn1168
func Fn1168(m *base.Module, l0 int32)
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p79.Fn1183
func Fn1183(m *base.Module, l0 int64)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p55.Fn1185
func Fn1185(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p105.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1201 github.com/goccy/linuxwasm2go/p38.Fn1201
func Fn1201(m *base.Module, l0 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p104.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1213 github.com/goccy/linuxwasm2go/p104.Fn1213
func Fn1213(m *base.Module)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p104.Fn1214
func Fn1214(m *base.Module)
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p104.Fn1215
func Fn1215(m *base.Module) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p105.Fn1225
func Fn1225(m *base.Module) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p84.Fn1229
func Fn1229(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1230 github.com/goccy/linuxwasm2go/p84.Fn1230
func Fn1230(m *base.Module, l0 int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p49.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p89.Fn1241
func Fn1241(m *base.Module, l0 int64) int64
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p104.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p105.Fn1289
func Fn1289(m *base.Module, l0 int64)
//go:linkname Fn1290 github.com/goccy/linuxwasm2go/p89.Fn1290
func Fn1290(m *base.Module, l0 int64)
//go:linkname Fn1292 github.com/goccy/linuxwasm2go/p95.Fn1292
func Fn1292(m *base.Module, l0 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1311 github.com/goccy/linuxwasm2go/p85.Fn1311
func Fn1311(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p104.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p51.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p79.Fn1364
func Fn1364(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p88.Fn1365
func Fn1365(m *base.Module, l0 int64) int32
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p87.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p102.Fn1368
func Fn1368(m *base.Module, l0 int64) int32
//go:linkname Fn1385 github.com/goccy/linuxwasm2go/p101.Fn1385
func Fn1385(m *base.Module, l0 int32) int64
//go:linkname Fn1387 github.com/goccy/linuxwasm2go/p74.Fn1387
func Fn1387(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p86.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1432 github.com/goccy/linuxwasm2go/p90.Fn1432
func Fn1432(m *base.Module, l0 int64)
//go:linkname Fn1441 github.com/goccy/linuxwasm2go/p87.Fn1441
func Fn1441(m *base.Module) int64
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p86.Fn1597
func Fn1597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p76.Fn1598
func Fn1598(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p104.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1670 github.com/goccy/linuxwasm2go/p55.Fn1670
func Fn1670(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1674 github.com/goccy/linuxwasm2go/p78.Fn1674
func Fn1674(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p64.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p75.Fn1763
func Fn1763(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p105.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p102.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1935 github.com/goccy/linuxwasm2go/p10.Fn1935
func Fn1935(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p64.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p55.Fn2009
func Fn2009(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2045 github.com/goccy/linuxwasm2go/p46.Fn2045
func Fn2045(m *base.Module, l0 int64) int32
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p88.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p61.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p104.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p78.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2106 github.com/goccy/linuxwasm2go/p88.Fn2106
func Fn2106(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p104.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2124 github.com/goccy/linuxwasm2go/p64.Fn2124
func Fn2124(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2175 github.com/goccy/linuxwasm2go/p59.Fn2175
func Fn2175(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p104.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p104.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p99.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p49.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p55.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2340 github.com/goccy/linuxwasm2go/p104.Fn2340
func Fn2340(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2379 github.com/goccy/linuxwasm2go/p86.Fn2379
func Fn2379(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2423 github.com/goccy/linuxwasm2go/p26.Fn2423
func Fn2423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2434 github.com/goccy/linuxwasm2go/p62.Fn2434
func Fn2434(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p28.Fn2456
func Fn2456(m *base.Module)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p70.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p61.Fn2500
func Fn2500(m *base.Module, l0 int64)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2659 github.com/goccy/linuxwasm2go/p75.Fn2659
func Fn2659(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p76.Fn2660
func Fn2660(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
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
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p68.Fn2707
func Fn2707(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2805 github.com/goccy/linuxwasm2go/p73.Fn2805
func Fn2805(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2855 github.com/goccy/linuxwasm2go/p65.Fn2855
func Fn2855(m *base.Module) int32
//go:linkname Fn2938 github.com/goccy/linuxwasm2go/p70.Fn2938
func Fn2938(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2957 github.com/goccy/linuxwasm2go/p46.Fn2957
func Fn2957(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2978 github.com/goccy/linuxwasm2go/p85.Fn2978
func Fn2978(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn2991 github.com/goccy/linuxwasm2go/p69.Fn2991
func Fn2991(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p75.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3025 github.com/goccy/linuxwasm2go/p93.Fn3025
func Fn3025(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3041 github.com/goccy/linuxwasm2go/p97.Fn3041
func Fn3041(m *base.Module, l0 int64)
//go:linkname Fn3044 github.com/goccy/linuxwasm2go/p48.Fn3044
func Fn3044(m *base.Module, l0 int64)
//go:linkname Fn3073 github.com/goccy/linuxwasm2go/p94.Fn3073
func Fn3073(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p56.Fn3087
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3207 github.com/goccy/linuxwasm2go/p95.Fn3207
func Fn3207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3208 github.com/goccy/linuxwasm2go/p75.Fn3208
func Fn3208(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p96.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p105.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p92.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p97.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3306 github.com/goccy/linuxwasm2go/p90.Fn3306
func Fn3306(m *base.Module, l0 int64)
//go:linkname Fn3320 github.com/goccy/linuxwasm2go/p82.Fn3320
func Fn3320(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3322 github.com/goccy/linuxwasm2go/p93.Fn3322
func Fn3322(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3332 github.com/goccy/linuxwasm2go/p75.Fn3332
func Fn3332(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p77.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3342 github.com/goccy/linuxwasm2go/p88.Fn3342
func Fn3342(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p42.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p33.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3366 github.com/goccy/linuxwasm2go/p102.Fn3366
func Fn3366(m *base.Module, l0 int64)
//go:linkname Fn3367 github.com/goccy/linuxwasm2go/p104.Fn3367
func Fn3367(m *base.Module, l0 int64)
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p101.Fn3368
func Fn3368(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3369 github.com/goccy/linuxwasm2go/p101.Fn3369
func Fn3369(m *base.Module, l0 int64)
//go:linkname Fn3373 github.com/goccy/linuxwasm2go/p97.Fn3373
func Fn3373(m *base.Module, l0 int64)
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p104.Fn3380
func Fn3380(m *base.Module) int32
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p102.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p86.Fn3404
func Fn3404(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3412 github.com/goccy/linuxwasm2go/p101.Fn3412
func Fn3412(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3413 github.com/goccy/linuxwasm2go/p98.Fn3413
func Fn3413(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3419 github.com/goccy/linuxwasm2go/p105.Fn3419
func Fn3419(m *base.Module, l0 int64)
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p103.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3422 github.com/goccy/linuxwasm2go/p105.Fn3422
func Fn3422(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3426 github.com/goccy/linuxwasm2go/p66.Fn3426
func Fn3426(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p69.Fn3428
func Fn3428(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p99.Fn3505
func Fn3505(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p74.Fn3516
func Fn3516(m *base.Module, l0 int64)
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p86.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3650 github.com/goccy/linuxwasm2go/p32.Fn3650
func Fn3650(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3652 github.com/goccy/linuxwasm2go/p76.Fn3652
func Fn3652(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p66.Fn3653
func Fn3653(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3654 github.com/goccy/linuxwasm2go/p103.Fn3654
func Fn3654(m *base.Module, l0 int64)
//go:linkname Fn3688 github.com/goccy/linuxwasm2go/p102.Fn3688
func Fn3688(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p98.Fn3719
func Fn3719(m *base.Module, l0 int64)
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p73.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3729 github.com/goccy/linuxwasm2go/p81.Fn3729
func Fn3729(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p84.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p70.Fn3735
func Fn3735(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3736 github.com/goccy/linuxwasm2go/p89.Fn3736
func Fn3736(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3737 github.com/goccy/linuxwasm2go/p88.Fn3737
func Fn3737(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p76.Fn3752
func Fn3752(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3771 github.com/goccy/linuxwasm2go/p82.Fn3771
func Fn3771(m *base.Module, l0 int64) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p102.Fn3780
func Fn3780(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p82.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p78.Fn3837
func Fn3837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p103.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3863 github.com/goccy/linuxwasm2go/p102.Fn3863
func Fn3863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p99.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p104.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p97.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p90.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3973 github.com/goccy/linuxwasm2go/p105.Fn3973
func Fn3973(m *base.Module, l0 int64) int32
//go:linkname Fn3979 github.com/goccy/linuxwasm2go/p41.Fn3979
func Fn3979(m *base.Module, l0 int64)
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p70.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p31.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4122 github.com/goccy/linuxwasm2go/p102.Fn4122
func Fn4122(m *base.Module, l0 int64)
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p92.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4141 github.com/goccy/linuxwasm2go/p60.Fn4141
func Fn4141(m *base.Module, l0 int64)
//go:linkname Fn4239 github.com/goccy/linuxwasm2go/p57.Fn4239
func Fn4239(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn4270 github.com/goccy/linuxwasm2go/p72.Fn4270
func Fn4270(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4299 github.com/goccy/linuxwasm2go/p97.Fn4299
func Fn4299(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4301 github.com/goccy/linuxwasm2go/p68.Fn4301
func Fn4301(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4344 github.com/goccy/linuxwasm2go/p69.Fn4344
func Fn4344(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn4385 github.com/goccy/linuxwasm2go/p88.Fn4385
func Fn4385(m *base.Module, l0 int64)
//go:linkname Fn4505 github.com/goccy/linuxwasm2go/p80.Fn4505
func Fn4505(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4506 github.com/goccy/linuxwasm2go/p99.Fn4506
func Fn4506(m *base.Module, l0 int64)
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4511 github.com/goccy/linuxwasm2go/p90.Fn4511
func Fn4511(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4514 github.com/goccy/linuxwasm2go/p99.Fn4514
func Fn4514(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p41.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4606 github.com/goccy/linuxwasm2go/p105.Fn4606
func Fn4606(m *base.Module, l0 int64)
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p80.Fn4661
func Fn4661(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn4688 github.com/goccy/linuxwasm2go/p78.Fn4688
func Fn4688(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p103.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p99.Fn4731
func Fn4731(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4733 github.com/goccy/linuxwasm2go/p104.Fn4733
func Fn4733(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4734 github.com/goccy/linuxwasm2go/p104.Fn4734
func Fn4734(m *base.Module, l0 int64)
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p105.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4737 github.com/goccy/linuxwasm2go/p105.Fn4737
func Fn4737(m *base.Module, l0 int64)
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p102.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p95.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p2.Fn5001
func Fn5001(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5067 github.com/goccy/linuxwasm2go/p47.Fn5067
func Fn5067(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5191 github.com/goccy/linuxwasm2go/p95.Fn5191
func Fn5191(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5365 github.com/goccy/linuxwasm2go/p57.Fn5365
func Fn5365(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p102.Fn5594
func Fn5594(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5732 github.com/goccy/linuxwasm2go/p58.Fn5732
func Fn5732(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5760 github.com/goccy/linuxwasm2go/p67.Fn5760
func Fn5760(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5897 github.com/goccy/linuxwasm2go/p18.Fn5897
func Fn5897(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5951 github.com/goccy/linuxwasm2go/p52.Fn5951
func Fn5951(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn6120 github.com/goccy/linuxwasm2go/p44.Fn6120
func Fn6120(m *base.Module, l0 int64) int32
//go:linkname Fn6145 github.com/goccy/linuxwasm2go/p80.Fn6145
func Fn6145(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6227 github.com/goccy/linuxwasm2go/p77.Fn6227
func Fn6227(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6260 github.com/goccy/linuxwasm2go/p94.Fn6260
func Fn6260(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6428 github.com/goccy/linuxwasm2go/p33.Fn6428
func Fn6428(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6449 github.com/goccy/linuxwasm2go/p57.Fn6449
func Fn6449(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6560 github.com/goccy/linuxwasm2go/p35.Fn6560
func Fn6560(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6666 github.com/goccy/linuxwasm2go/p77.Fn6666
func Fn6666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6675 github.com/goccy/linuxwasm2go/p87.Fn6675
func Fn6675(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6684 github.com/goccy/linuxwasm2go/p102.Fn6684
func Fn6684(m *base.Module, l0 int64) int32
//go:linkname Fn6688 github.com/goccy/linuxwasm2go/p102.Fn6688
func Fn6688(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p102.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p12.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6895 github.com/goccy/linuxwasm2go/p104.Fn6895
func Fn6895(m *base.Module, l0 int64) int32
//go:linkname Fn6914 github.com/goccy/linuxwasm2go/p94.Fn6914
func Fn6914(m *base.Module, l0 int64)
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p95.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn7011 github.com/goccy/linuxwasm2go/p60.Fn7011
func Fn7011(m *base.Module, l0 int64)
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p83.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7130 github.com/goccy/linuxwasm2go/p65.Fn7130
func Fn7130(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7136 github.com/goccy/linuxwasm2go/p94.Fn7136
func Fn7136(m *base.Module, l0 int64)
//go:linkname Fn7188 github.com/goccy/linuxwasm2go/p99.Fn7188
func Fn7188(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7208 github.com/goccy/linuxwasm2go/p104.Fn7208
func Fn7208(m *base.Module, l0 int64)
//go:linkname Fn7210 github.com/goccy/linuxwasm2go/p31.Fn7210
func Fn7210(m *base.Module, l0 int64) int32
//go:linkname Fn7227 github.com/goccy/linuxwasm2go/p55.Fn7227
func Fn7227(m *base.Module, l0 int64)
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p15.Fn7265
func Fn7265(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7360 github.com/goccy/linuxwasm2go/p98.Fn7360
func Fn7360(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7373 github.com/goccy/linuxwasm2go/p48.Fn7373
func Fn7373(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p39.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p39.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7419 github.com/goccy/linuxwasm2go/p75.Fn7419
func Fn7419(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7440 github.com/goccy/linuxwasm2go/p76.Fn7440
func Fn7440(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p99.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7480 github.com/goccy/linuxwasm2go/p95.Fn7480
func Fn7480(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7485 github.com/goccy/linuxwasm2go/p96.Fn7485
func Fn7485(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7501 github.com/goccy/linuxwasm2go/p4.Fn7501
func Fn7501(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7568 github.com/goccy/linuxwasm2go/p104.Fn7568
func Fn7568(m *base.Module, l0 int64)
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p92.Fn7585
func Fn7585(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7600 github.com/goccy/linuxwasm2go/p67.Fn7600
func Fn7600(m *base.Module, l0 int64)
//go:linkname Fn7677 github.com/goccy/linuxwasm2go/p71.Fn7677
func Fn7677(m *base.Module, l0 int64) int32
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p104.Fn7678
func Fn7678(m *base.Module, l0 int64)
//go:linkname Fn7691 github.com/goccy/linuxwasm2go/p94.Fn7691
func Fn7691(m *base.Module, l0 int64) int64
//go:linkname Fn7718 github.com/goccy/linuxwasm2go/p62.Fn7718
func Fn7718(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7768 github.com/goccy/linuxwasm2go/p92.Fn7768
func Fn7768(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7818 github.com/goccy/linuxwasm2go/p98.Fn7818
func Fn7818(m *base.Module, l0 int64)
//go:linkname Fn8067 github.com/goccy/linuxwasm2go/p25.Fn8067
func Fn8067(m *base.Module, l0 int64) int32
//go:linkname Fn8226 github.com/goccy/linuxwasm2go/p92.Fn8226
func Fn8226(m *base.Module, l0 int64)
//go:linkname Fn8227 github.com/goccy/linuxwasm2go/p104.Fn8227
func Fn8227(m *base.Module, l0 int64)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p56.Fn8263
func Fn8263(m *base.Module, l0 int64)
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p99.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p90.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8378 github.com/goccy/linuxwasm2go/p92.Fn8378
func Fn8378(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8441 github.com/goccy/linuxwasm2go/p104.Fn8441
func Fn8441(m *base.Module, l0 int64)
//go:linkname Fn8445 github.com/goccy/linuxwasm2go/p98.Fn8445
func Fn8445(m *base.Module, l0 int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p65.Fn8448
func Fn8448(m *base.Module, l0 int64)
//go:linkname Fn8563 github.com/goccy/linuxwasm2go/p105.Fn8563
func Fn8563(m *base.Module, l0 int64) int32
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p49.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8610 github.com/goccy/linuxwasm2go/p99.Fn8610
func Fn8610(m *base.Module, l0 int64)
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p104.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p14.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p103.Fn8667
func Fn8667(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p103.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p104.Fn8699
func Fn8699(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8774 github.com/goccy/linuxwasm2go/p14.Fn8774
func Fn8774(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8778 github.com/goccy/linuxwasm2go/p41.Fn8778
func Fn8778(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8783 github.com/goccy/linuxwasm2go/p28.Fn8783
func Fn8783(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8795 github.com/goccy/linuxwasm2go/p54.Fn8795
func Fn8795(m *base.Module, l0 int64) int32
//go:linkname Fn8808 github.com/goccy/linuxwasm2go/p74.Fn8808
func Fn8808(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p70.Fn8838
func Fn8838(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8840 github.com/goccy/linuxwasm2go/p104.Fn8840
func Fn8840(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8882 github.com/goccy/linuxwasm2go/p96.Fn8882
func Fn8882(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9065 github.com/goccy/linuxwasm2go/p101.Fn9065
func Fn9065(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9078 github.com/goccy/linuxwasm2go/p73.Fn9078
func Fn9078(m *base.Module, l0 int64) int64
//go:linkname Fn9095 github.com/goccy/linuxwasm2go/p68.Fn9095
func Fn9095(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9296 github.com/goccy/linuxwasm2go/p81.Fn9296
func Fn9296(m *base.Module, l0 int64)
//go:linkname Fn9302 github.com/goccy/linuxwasm2go/p101.Fn9302
func Fn9302(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9307 github.com/goccy/linuxwasm2go/p99.Fn9307
func Fn9307(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn9332 github.com/goccy/linuxwasm2go/p84.Fn9332
func Fn9332(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9348 github.com/goccy/linuxwasm2go/p37.Fn9348
func Fn9348(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9355 github.com/goccy/linuxwasm2go/p81.Fn9355
func Fn9355(m *base.Module, l0 int64) int32
//go:linkname Fn9651 github.com/goccy/linuxwasm2go/p48.Fn9651
func Fn9651(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn9659 github.com/goccy/linuxwasm2go/p101.Fn9659
func Fn9659(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9660 github.com/goccy/linuxwasm2go/p88.Fn9660
func Fn9660(m *base.Module, l0 int64)
//go:linkname Fn9777 github.com/goccy/linuxwasm2go/p70.Fn9777
func Fn9777(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9943 github.com/goccy/linuxwasm2go/p86.Fn9943
func Fn9943(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10144 github.com/goccy/linuxwasm2go/p90.Fn10144
func Fn10144(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10185 github.com/goccy/linuxwasm2go/p97.Fn10185
func Fn10185(m *base.Module, l0 int64)
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p99.Fn10357
func Fn10357(m *base.Module, l0 int64)
//go:linkname Fn10365 github.com/goccy/linuxwasm2go/p76.Fn10365
func Fn10365(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p104.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p81.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p98.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p103.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10443 github.com/goccy/linuxwasm2go/p82.Fn10443
func Fn10443(m *base.Module, l0 int64)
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
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p47.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p45.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p102.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10629 github.com/goccy/linuxwasm2go/p102.Fn10629
func Fn10629(m *base.Module, l0 int64)
//go:linkname Fn10763 github.com/goccy/linuxwasm2go/p102.Fn10763
func Fn10763(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10764 github.com/goccy/linuxwasm2go/p72.Fn10764
func Fn10764(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10779 github.com/goccy/linuxwasm2go/p33.Fn10779
func Fn10779(m *base.Module, l0 int64) int32
//go:linkname Fn10781 github.com/goccy/linuxwasm2go/p93.Fn10781
func Fn10781(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10797 github.com/goccy/linuxwasm2go/p63.Fn10797
func Fn10797(m *base.Module, l0 int64)
//go:linkname Fn10815 github.com/goccy/linuxwasm2go/p97.Fn10815
func Fn10815(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10825 github.com/goccy/linuxwasm2go/p92.Fn10825
func Fn10825(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p96.Fn10837
func Fn10837(m *base.Module, l0 int64)
//go:linkname Fn10851 github.com/goccy/linuxwasm2go/p105.Fn10851
func Fn10851(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10860 github.com/goccy/linuxwasm2go/p87.Fn10860
func Fn10860(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10862 github.com/goccy/linuxwasm2go/p33.Fn10862
func Fn10862(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10872 github.com/goccy/linuxwasm2go/p34.Fn10872
func Fn10872(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10890 github.com/goccy/linuxwasm2go/p52.Fn10890
func Fn10890(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10895 github.com/goccy/linuxwasm2go/p67.Fn10895
func Fn10895(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10929 github.com/goccy/linuxwasm2go/p59.Fn10929
func Fn10929(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10930 github.com/goccy/linuxwasm2go/p15.Fn10930
func Fn10930(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32
//go:linkname Fn10976 github.com/goccy/linuxwasm2go/p105.Fn10976
func Fn10976(m *base.Module) int32
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p62.Fn11389
func Fn11389(m *base.Module, l0 int64) int64
//go:linkname Fn11469 github.com/goccy/linuxwasm2go/p94.Fn11469
func Fn11469(m *base.Module, l0 int64)
//go:linkname Fn11505 github.com/goccy/linuxwasm2go/p42.Fn11505
func Fn11505(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p89.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11508 github.com/goccy/linuxwasm2go/p52.Fn11508
func Fn11508(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p98.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11550 github.com/goccy/linuxwasm2go/p99.Fn11550
func Fn11550(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn11592 github.com/goccy/linuxwasm2go/p73.Fn11592
func Fn11592(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11594 github.com/goccy/linuxwasm2go/p82.Fn11594
func Fn11594(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11595 github.com/goccy/linuxwasm2go/p93.Fn11595
func Fn11595(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn11914 github.com/goccy/linuxwasm2go/p91.Fn11914
func Fn11914(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11938 github.com/goccy/linuxwasm2go/p59.Fn11938
func Fn11938(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p41.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12423 github.com/goccy/linuxwasm2go/p21.Fn12423
func Fn12423(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn12500 github.com/goccy/linuxwasm2go/p49.Fn12500
func Fn12500(m *base.Module, l0 int64)
//go:linkname Fn12501 github.com/goccy/linuxwasm2go/p81.Fn12501
func Fn12501(m *base.Module, l0 int64) int32
//go:linkname Fn12502 github.com/goccy/linuxwasm2go/p17.Fn12502
func Fn12502(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12753 github.com/goccy/linuxwasm2go/p85.Fn12753
func Fn12753(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn12755 github.com/goccy/linuxwasm2go/p90.Fn12755
func Fn12755(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13052 github.com/goccy/linuxwasm2go/p32.Fn13052
func Fn13052(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13097 github.com/goccy/linuxwasm2go/p79.Fn13097
func Fn13097(m *base.Module, l0 int64)
//go:linkname Fn13177 github.com/goccy/linuxwasm2go/p101.Fn13177
func Fn13177(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13206 github.com/goccy/linuxwasm2go/p89.Fn13206
func Fn13206(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p61.Fn13208
func Fn13208(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn13211 github.com/goccy/linuxwasm2go/p97.Fn13211
func Fn13211(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13225 github.com/goccy/linuxwasm2go/p56.Fn13225
func Fn13225(m *base.Module, l0 int64)
//go:linkname Fn13241 github.com/goccy/linuxwasm2go/p94.Fn13241
func Fn13241(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p59.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p88.Fn13249
func Fn13249(m *base.Module, l0 int64)
//go:linkname Fn13255 github.com/goccy/linuxwasm2go/p63.Fn13255
func Fn13255(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13261 github.com/goccy/linuxwasm2go/p89.Fn13261
func Fn13261(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13284 github.com/goccy/linuxwasm2go/p53.Fn13284
func Fn13284(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13293 github.com/goccy/linuxwasm2go/p103.Fn13293
func Fn13293(m *base.Module, l0 int64)
//go:linkname Fn13412 github.com/goccy/linuxwasm2go/p91.Fn13412
func Fn13412(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13421 github.com/goccy/linuxwasm2go/p104.Fn13421
func Fn13421(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13438 github.com/goccy/linuxwasm2go/p103.Fn13438
func Fn13438(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13439 github.com/goccy/linuxwasm2go/p103.Fn13439
func Fn13439(m *base.Module, l0 int64)
//go:linkname Fn13440 github.com/goccy/linuxwasm2go/p104.Fn13440
func Fn13440(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13443 github.com/goccy/linuxwasm2go/p102.Fn13443
func Fn13443(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13493 github.com/goccy/linuxwasm2go/p30.Fn13493
func Fn13493(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13706 github.com/goccy/linuxwasm2go/p66.Fn13706
func Fn13706(m *base.Module, l0 int64) int32
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p105.Fn13925
func Fn13925(m *base.Module, l0 int64) int32
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14126 github.com/goccy/linuxwasm2go/p102.Fn14126
func Fn14126(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14141 github.com/goccy/linuxwasm2go/p97.Fn14141
func Fn14141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p101.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p94.Fn14285
func Fn14285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p33.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14329 github.com/goccy/linuxwasm2go/p94.Fn14329
func Fn14329(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p105.Fn14435
func Fn14435(m *base.Module, l0 int64)
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p44.Fn14437
func Fn14437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p97.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p93.Fn14442
func Fn14442(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p96.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p82.Fn14469
func Fn14469(m *base.Module, l0 int64)
//go:linkname Fn14470 github.com/goccy/linuxwasm2go/p104.Fn14470
func Fn14470(m *base.Module, l0 int64)
//go:linkname Fn14474 github.com/goccy/linuxwasm2go/p97.Fn14474
func Fn14474(m *base.Module, l0 int64) int32
//go:linkname Fn14543 github.com/goccy/linuxwasm2go/p93.Fn14543
func Fn14543(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p74.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p102.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn14610 github.com/goccy/linuxwasm2go/p104.Fn14610
func Fn14610(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14611 github.com/goccy/linuxwasm2go/p39.Fn14611
func Fn14611(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p86.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p13.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14625 github.com/goccy/linuxwasm2go/p84.Fn14625
func Fn14625(m *base.Module, l0 int64)
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p98.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14629 github.com/goccy/linuxwasm2go/p98.Fn14629
func Fn14629(m *base.Module, l0 int64)
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14643 github.com/goccy/linuxwasm2go/p99.Fn14643
func Fn14643(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn15673 github.com/goccy/linuxwasm2go/p51.Fn15673
func Fn15673(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn15674 github.com/goccy/linuxwasm2go/p1.Fn15674
func Fn15674(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p105.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
