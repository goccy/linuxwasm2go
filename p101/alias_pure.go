//go:build !arm64 && (!amd64 || !amd64.v2)

package p101

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p92.Fn150
func Fn150(m *base.Module)
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p62.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn239 github.com/goccy/linuxwasm2go/p4.Fn239
func Fn239(m *base.Module, l0 int64) int32
//go:linkname Fn262 github.com/goccy/linuxwasm2go/p104.Fn262
func Fn262(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p50.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p103.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p74.Fn278
func Fn278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p105.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p96.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p70.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn305 github.com/goccy/linuxwasm2go/p103.Fn305
func Fn305(m *base.Module, l0 int32)
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p55.Fn335
func Fn335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p99.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p83.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p71.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p100.Fn402
func Fn402(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p105.Fn405
func Fn405(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p98.Fn496
func Fn496(m *base.Module, l0 int32, l1 int64, l2 int64) int32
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
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p105.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p61.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p105.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p35.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p64.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn551 github.com/goccy/linuxwasm2go/p96.Fn551
func Fn551(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p64.Fn565
func Fn565(m *base.Module, l0 int64)
//go:linkname Fn607 github.com/goccy/linuxwasm2go/p104.Fn607
func Fn607(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p86.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn670 github.com/goccy/linuxwasm2go/p99.Fn670
func Fn670(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn676 github.com/goccy/linuxwasm2go/p90.Fn676
func Fn676(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p102.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p100.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p61.Fn763
func Fn763(m *base.Module, l0 int64) int32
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
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p55.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn917 github.com/goccy/linuxwasm2go/p96.Fn917
func Fn917(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn918 github.com/goccy/linuxwasm2go/p79.Fn918
func Fn918(m *base.Module, l0 int64) int64
//go:linkname Fn944 github.com/goccy/linuxwasm2go/p69.Fn944
func Fn944(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p104.Fn1008
func Fn1008(m *base.Module) int64
//go:linkname Fn1012 github.com/goccy/linuxwasm2go/p99.Fn1012
func Fn1012(m *base.Module, l0 int64)
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p105.Fn1014
func Fn1014(m *base.Module, l0 int64)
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
//go:linkname Fn1047 github.com/goccy/linuxwasm2go/p100.Fn1047
func Fn1047(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p104.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p87.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p97.Fn1123
func Fn1123(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1126 github.com/goccy/linuxwasm2go/p85.Fn1126
func Fn1126(m *base.Module)
//go:linkname Fn1127 github.com/goccy/linuxwasm2go/p103.Fn1127
func Fn1127(m *base.Module) int32
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p93.Fn1128
func Fn1128(m *base.Module)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p60.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p104.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p56.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1137 github.com/goccy/linuxwasm2go/p103.Fn1137
func Fn1137(m *base.Module, l0 int64) int32
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p102.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p104.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1146 github.com/goccy/linuxwasm2go/p78.Fn1146
func Fn1146(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1150 github.com/goccy/linuxwasm2go/p103.Fn1150
func Fn1150(m *base.Module, l0 int64)
//go:linkname Fn1152 github.com/goccy/linuxwasm2go/p62.Fn1152
func Fn1152(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1157 github.com/goccy/linuxwasm2go/p64.Fn1157
func Fn1157(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p104.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p79.Fn1183
func Fn1183(m *base.Module, l0 int64)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p55.Fn1185
func Fn1185(m *base.Module, l0 int32, l1 int64, l2 int64) int32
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
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p104.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p27.Fn1259
func Fn1259(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p98.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p105.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p100.Fn1341
func Fn1341(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p102.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p105.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p103.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p88.Fn1365
func Fn1365(m *base.Module, l0 int64) int32
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p102.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p82.Fn1400
func Fn1400(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p104.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p88.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p93.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p91.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1422 github.com/goccy/linuxwasm2go/p105.Fn1422
func Fn1422(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p71.Fn1454
func Fn1454(m *base.Module, l0 int32)
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p73.Fn1571
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int64) int32
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p99.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1684 github.com/goccy/linuxwasm2go/p96.Fn1684
func Fn1684(m *base.Module, l0 int64)
//go:linkname Fn1685 github.com/goccy/linuxwasm2go/p72.Fn1685
func Fn1685(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1707 github.com/goccy/linuxwasm2go/p97.Fn1707
func Fn1707(m *base.Module, l0 int64)
//go:linkname Fn1801 github.com/goccy/linuxwasm2go/p93.Fn1801
func Fn1801(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p105.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p85.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p83.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1863 github.com/goccy/linuxwasm2go/p82.Fn1863
func Fn1863(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p31.Fn1875
func Fn1875(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn1935 github.com/goccy/linuxwasm2go/p10.Fn1935
func Fn1935(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p100.Fn1971
func Fn1971(m *base.Module, l0 int64) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p79.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1978 github.com/goccy/linuxwasm2go/p103.Fn1978
func Fn1978(m *base.Module, l0 int64) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p83.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1983 github.com/goccy/linuxwasm2go/p84.Fn1983
func Fn1983(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p86.Fn1988
func Fn1988(m *base.Module, l0 int64)
//go:linkname Fn1989 github.com/goccy/linuxwasm2go/p98.Fn1989
func Fn1989(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1993 github.com/goccy/linuxwasm2go/p105.Fn1993
func Fn1993(m *base.Module, l0 int64)
//go:linkname Fn2016 github.com/goccy/linuxwasm2go/p69.Fn2016
func Fn2016(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2019 github.com/goccy/linuxwasm2go/p75.Fn2019
func Fn2019(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn2334 github.com/goccy/linuxwasm2go/p41.Fn2334
func Fn2334(m *base.Module, l0 int64) int32
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p104.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p31.Fn2364
func Fn2364(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2368 github.com/goccy/linuxwasm2go/p98.Fn2368
func Fn2368(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2369 github.com/goccy/linuxwasm2go/p41.Fn2369
func Fn2369(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2379 github.com/goccy/linuxwasm2go/p86.Fn2379
func Fn2379(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2394 github.com/goccy/linuxwasm2go/p98.Fn2394
func Fn2394(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2399 github.com/goccy/linuxwasm2go/p83.Fn2399
func Fn2399(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2423 github.com/goccy/linuxwasm2go/p26.Fn2423
func Fn2423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2428 github.com/goccy/linuxwasm2go/p69.Fn2428
func Fn2428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2463 github.com/goccy/linuxwasm2go/p88.Fn2463
func Fn2463(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2501 github.com/goccy/linuxwasm2go/p100.Fn2501
func Fn2501(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2502 github.com/goccy/linuxwasm2go/p99.Fn2502
func Fn2502(m *base.Module, l0 int64)
//go:linkname Fn2568 github.com/goccy/linuxwasm2go/p89.Fn2568
func Fn2568(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p59.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p16.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p79.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p52.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p36.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p74.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p78.Fn2689
func Fn2689(m *base.Module, l0 int64, l1 int64, l2 int64)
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
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p63.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2827 github.com/goccy/linuxwasm2go/p75.Fn2827
func Fn2827(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p75.Fn2876
func Fn2876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2953 github.com/goccy/linuxwasm2go/p68.Fn2953
func Fn2953(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn2957 github.com/goccy/linuxwasm2go/p46.Fn2957
func Fn2957(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p94.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p98.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p75.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p94.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3026 github.com/goccy/linuxwasm2go/p84.Fn3026
func Fn3026(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p31.Fn3029
func Fn3029(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p99.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3037 github.com/goccy/linuxwasm2go/p90.Fn3037
func Fn3037(m *base.Module, l0 int64)
//go:linkname Fn3041 github.com/goccy/linuxwasm2go/p97.Fn3041
func Fn3041(m *base.Module, l0 int64)
//go:linkname Fn3044 github.com/goccy/linuxwasm2go/p48.Fn3044
func Fn3044(m *base.Module, l0 int64)
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p90.Fn3051
func Fn3051(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3065 github.com/goccy/linuxwasm2go/p93.Fn3065
func Fn3065(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p105.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3115 github.com/goccy/linuxwasm2go/p104.Fn3115
func Fn3115(m *base.Module, l0 int64) int32
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p100.Fn3171
func Fn3171(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p73.Fn3176
func Fn3176(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p91.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p104.Fn3178
func Fn3178(m *base.Module, l0 int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p105.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p85.Fn3186
func Fn3186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p96.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p97.Fn3276
func Fn3276(m *base.Module, l0 int64, l1 int32, l2 int32)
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
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p86.Fn3312
func Fn3312(m *base.Module, l0 int64)
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p4.Fn3334
func Fn3334(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3341 github.com/goccy/linuxwasm2go/p70.Fn3341
func Fn3341(m *base.Module, l0 int64) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p42.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p33.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3372 github.com/goccy/linuxwasm2go/p96.Fn3372
func Fn3372(m *base.Module, l0 int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p67.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3387 github.com/goccy/linuxwasm2go/p90.Fn3387
func Fn3387(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p83.Fn3389
func Fn3389(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3390 github.com/goccy/linuxwasm2go/p97.Fn3390
func Fn3390(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3394 github.com/goccy/linuxwasm2go/p104.Fn3394
func Fn3394(m *base.Module, l0 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p54.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3401 github.com/goccy/linuxwasm2go/p82.Fn3401
func Fn3401(m *base.Module, l0 int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p86.Fn3404
func Fn3404(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p61.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p98.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p72.Fn3451
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3452 github.com/goccy/linuxwasm2go/p62.Fn3452
func Fn3452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p104.Fn3456
func Fn3456(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p94.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3472 github.com/goccy/linuxwasm2go/p69.Fn3472
func Fn3472(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p103.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3504 github.com/goccy/linuxwasm2go/p91.Fn3504
func Fn3504(m *base.Module, l0 int64) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p76.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p104.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3522 github.com/goccy/linuxwasm2go/p50.Fn3522
func Fn3522(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3530 github.com/goccy/linuxwasm2go/p64.Fn3530
func Fn3530(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3588 github.com/goccy/linuxwasm2go/p100.Fn3588
func Fn3588(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3591 github.com/goccy/linuxwasm2go/p74.Fn3591
func Fn3591(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p66.Fn3653
func Fn3653(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3654 github.com/goccy/linuxwasm2go/p103.Fn3654
func Fn3654(m *base.Module, l0 int64)
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p84.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p103.Fn3738
func Fn3738(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3771 github.com/goccy/linuxwasm2go/p82.Fn3771
func Fn3771(m *base.Module, l0 int64) int32
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p72.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3825 github.com/goccy/linuxwasm2go/p97.Fn3825
func Fn3825(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p105.Fn3829
func Fn3829(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3830 github.com/goccy/linuxwasm2go/p66.Fn3830
func Fn3830(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p69.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3834 github.com/goccy/linuxwasm2go/p104.Fn3834
func Fn3834(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p78.Fn3837
func Fn3837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p103.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3863 github.com/goccy/linuxwasm2go/p102.Fn3863
func Fn3863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3899 github.com/goccy/linuxwasm2go/p103.Fn3899
func Fn3899(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3935 github.com/goccy/linuxwasm2go/p60.Fn3935
func Fn3935(m *base.Module, l0 int64) int32
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p71.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p104.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p75.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3973 github.com/goccy/linuxwasm2go/p105.Fn3973
func Fn3973(m *base.Module, l0 int64) int32
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p90.Fn4177
func Fn4177(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p26.Fn4178
func Fn4178(m *base.Module, l0 int64) int32
//go:linkname Fn4184 github.com/goccy/linuxwasm2go/p83.Fn4184
func Fn4184(m *base.Module, l0 int64)
//go:linkname Fn4186 github.com/goccy/linuxwasm2go/p27.Fn4186
func Fn4186(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4199 github.com/goccy/linuxwasm2go/p52.Fn4199
func Fn4199(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4245 github.com/goccy/linuxwasm2go/p77.Fn4245
func Fn4245(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4305 github.com/goccy/linuxwasm2go/p84.Fn4305
func Fn4305(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4311 github.com/goccy/linuxwasm2go/p63.Fn4311
func Fn4311(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4322 github.com/goccy/linuxwasm2go/p93.Fn4322
func Fn4322(m *base.Module, l0 int64) int32
//go:linkname Fn4388 github.com/goccy/linuxwasm2go/p78.Fn4388
func Fn4388(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4415 github.com/goccy/linuxwasm2go/p98.Fn4415
func Fn4415(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p70.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p70.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4601 github.com/goccy/linuxwasm2go/p67.Fn4601
func Fn4601(m *base.Module, l0 int64)
//go:linkname Fn4673 github.com/goccy/linuxwasm2go/p51.Fn4673
func Fn4673(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p104.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p84.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4682 github.com/goccy/linuxwasm2go/p75.Fn4682
func Fn4682(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int64
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p103.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p97.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4703 github.com/goccy/linuxwasm2go/p61.Fn4703
func Fn4703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p97.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4719 github.com/goccy/linuxwasm2go/p95.Fn4719
func Fn4719(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn4733 github.com/goccy/linuxwasm2go/p104.Fn4733
func Fn4733(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4734 github.com/goccy/linuxwasm2go/p104.Fn4734
func Fn4734(m *base.Module, l0 int64)
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p102.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p47.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p95.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4765 github.com/goccy/linuxwasm2go/p78.Fn4765
func Fn4765(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn5032 github.com/goccy/linuxwasm2go/p80.Fn5032
func Fn5032(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p82.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5322 github.com/goccy/linuxwasm2go/p20.Fn5322
func Fn5322(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5350 github.com/goccy/linuxwasm2go/p105.Fn5350
func Fn5350(m *base.Module, l0 int64)
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p68.Fn5380
func Fn5380(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5388 github.com/goccy/linuxwasm2go/p94.Fn5388
func Fn5388(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p67.Fn5418
func Fn5418(m *base.Module, l0 int64)
//go:linkname Fn5636 github.com/goccy/linuxwasm2go/p47.Fn5636
func Fn5636(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5724 github.com/goccy/linuxwasm2go/p104.Fn5724
func Fn5724(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5803 github.com/goccy/linuxwasm2go/p89.Fn5803
func Fn5803(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5881 github.com/goccy/linuxwasm2go/p47.Fn5881
func Fn5881(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5895 github.com/goccy/linuxwasm2go/p24.Fn5895
func Fn5895(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5974 github.com/goccy/linuxwasm2go/p67.Fn5974
func Fn5974(m *base.Module, l0 int64)
//go:linkname Fn5989 github.com/goccy/linuxwasm2go/p75.Fn5989
func Fn5989(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6022 github.com/goccy/linuxwasm2go/p95.Fn6022
func Fn6022(m *base.Module, l0 int64)
//go:linkname Fn6120 github.com/goccy/linuxwasm2go/p44.Fn6120
func Fn6120(m *base.Module, l0 int64) int32
//go:linkname Fn6145 github.com/goccy/linuxwasm2go/p80.Fn6145
func Fn6145(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6227 github.com/goccy/linuxwasm2go/p77.Fn6227
func Fn6227(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6260 github.com/goccy/linuxwasm2go/p94.Fn6260
func Fn6260(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6397 github.com/goccy/linuxwasm2go/p50.Fn6397
func Fn6397(m *base.Module, l0 int64) int64
//go:linkname Fn6399 github.com/goccy/linuxwasm2go/p67.Fn6399
func Fn6399(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn6428 github.com/goccy/linuxwasm2go/p33.Fn6428
func Fn6428(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6449 github.com/goccy/linuxwasm2go/p57.Fn6449
func Fn6449(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6523 github.com/goccy/linuxwasm2go/p73.Fn6523
func Fn6523(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p102.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6694 github.com/goccy/linuxwasm2go/p102.Fn6694
func Fn6694(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p102.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6731 github.com/goccy/linuxwasm2go/p102.Fn6731
func Fn6731(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p104.Fn6760
func Fn6760(m *base.Module, l0 int64)
//go:linkname Fn6915 github.com/goccy/linuxwasm2go/p99.Fn6915
func Fn6915(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6943 github.com/goccy/linuxwasm2go/p98.Fn6943
func Fn6943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6950 github.com/goccy/linuxwasm2go/p88.Fn6950
func Fn6950(m *base.Module, l0 int64)
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p95.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn6957 github.com/goccy/linuxwasm2go/p78.Fn6957
func Fn6957(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6963 github.com/goccy/linuxwasm2go/p100.Fn6963
func Fn6963(m *base.Module, l0 int64) int32
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p83.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7018 github.com/goccy/linuxwasm2go/p105.Fn7018
func Fn7018(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn7127 github.com/goccy/linuxwasm2go/p59.Fn7127
func Fn7127(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn7130 github.com/goccy/linuxwasm2go/p65.Fn7130
func Fn7130(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7145 github.com/goccy/linuxwasm2go/p86.Fn7145
func Fn7145(m *base.Module, l0 int64) int32
//go:linkname Fn7373 github.com/goccy/linuxwasm2go/p48.Fn7373
func Fn7373(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn7390 github.com/goccy/linuxwasm2go/p96.Fn7390
func Fn7390(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7391 github.com/goccy/linuxwasm2go/p98.Fn7391
func Fn7391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p94.Fn7392
func Fn7392(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7393 github.com/goccy/linuxwasm2go/p75.Fn7393
func Fn7393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p102.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p94.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p91.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7422 github.com/goccy/linuxwasm2go/p102.Fn7422
func Fn7422(m *base.Module, l0 int64) int32
//go:linkname Fn7427 github.com/goccy/linuxwasm2go/p103.Fn7427
func Fn7427(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p97.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7430 github.com/goccy/linuxwasm2go/p103.Fn7430
func Fn7430(m *base.Module, l0 int64)
//go:linkname Fn7431 github.com/goccy/linuxwasm2go/p75.Fn7431
func Fn7431(m *base.Module, l0 int64)
//go:linkname Fn7432 github.com/goccy/linuxwasm2go/p72.Fn7432
func Fn7432(m *base.Module, l0 int64) int64
//go:linkname Fn7433 github.com/goccy/linuxwasm2go/p98.Fn7433
func Fn7433(m *base.Module, l0 int64)
//go:linkname Fn7440 github.com/goccy/linuxwasm2go/p76.Fn7440
func Fn7440(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7442 github.com/goccy/linuxwasm2go/p103.Fn7442
func Fn7442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7443 github.com/goccy/linuxwasm2go/p100.Fn7443
func Fn7443(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p91.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p99.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p102.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p99.Fn7456
func Fn7456(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p104.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p97.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p94.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p99.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7480 github.com/goccy/linuxwasm2go/p95.Fn7480
func Fn7480(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7481 github.com/goccy/linuxwasm2go/p102.Fn7481
func Fn7481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p98.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p83.Fn7590
func Fn7590(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p45.Fn7611
func Fn7611(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7691 github.com/goccy/linuxwasm2go/p94.Fn7691
func Fn7691(m *base.Module, l0 int64) int64
//go:linkname Fn7804 github.com/goccy/linuxwasm2go/p87.Fn7804
func Fn7804(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7822 github.com/goccy/linuxwasm2go/p62.Fn7822
func Fn7822(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7828 github.com/goccy/linuxwasm2go/p103.Fn7828
func Fn7828(m *base.Module, l0 int64) int32
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p102.Fn7830
func Fn7830(m *base.Module, l0 int64)
//go:linkname Fn7832 github.com/goccy/linuxwasm2go/p102.Fn7832
func Fn7832(m *base.Module, l0 int64) int32
//go:linkname Fn7833 github.com/goccy/linuxwasm2go/p98.Fn7833
func Fn7833(m *base.Module, l0 int64) int32
//go:linkname Fn7979 github.com/goccy/linuxwasm2go/p39.Fn7979
func Fn7979(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p83.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8112 github.com/goccy/linuxwasm2go/p105.Fn8112
func Fn8112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8153 github.com/goccy/linuxwasm2go/p104.Fn8153
func Fn8153(m *base.Module, l0 int64)
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p87.Fn8213
func Fn8213(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn8214 github.com/goccy/linuxwasm2go/p94.Fn8214
func Fn8214(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p89.Fn8254
func Fn8254(m *base.Module, l0 int64)
//go:linkname Fn8282 github.com/goccy/linuxwasm2go/p102.Fn8282
func Fn8282(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p102.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p105.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p28.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8671 github.com/goccy/linuxwasm2go/p105.Fn8671
func Fn8671(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p95.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p70.Fn8838
func Fn8838(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9050 github.com/goccy/linuxwasm2go/p87.Fn9050
func Fn9050(m *base.Module, l0 int64)
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p71.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9303 github.com/goccy/linuxwasm2go/p89.Fn9303
func Fn9303(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9325 github.com/goccy/linuxwasm2go/p104.Fn9325
func Fn9325(m *base.Module, l0 int64)
//go:linkname Fn9651 github.com/goccy/linuxwasm2go/p48.Fn9651
func Fn9651(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn9660 github.com/goccy/linuxwasm2go/p88.Fn9660
func Fn9660(m *base.Module, l0 int64)
//go:linkname Fn9674 github.com/goccy/linuxwasm2go/p68.Fn9674
func Fn9674(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9737 github.com/goccy/linuxwasm2go/p73.Fn9737
func Fn9737(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn9944 github.com/goccy/linuxwasm2go/p104.Fn9944
func Fn9944(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9962 github.com/goccy/linuxwasm2go/p68.Fn9962
func Fn9962(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9978 github.com/goccy/linuxwasm2go/p58.Fn9978
func Fn9978(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10076 github.com/goccy/linuxwasm2go/p97.Fn10076
func Fn10076(m *base.Module, l0 int32)
//go:linkname Fn10085 github.com/goccy/linuxwasm2go/p81.Fn10085
func Fn10085(m *base.Module, l0 int64)
//go:linkname Fn10209 github.com/goccy/linuxwasm2go/p73.Fn10209
func Fn10209(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10360 github.com/goccy/linuxwasm2go/p93.Fn10360
func Fn10360(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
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
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p99.Fn10477
func Fn10477(m *base.Module, l0 int64)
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
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p66.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10546 github.com/goccy/linuxwasm2go/p68.Fn10546
func Fn10546(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn10576 github.com/goccy/linuxwasm2go/p39.Fn10576
func Fn10576(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10584 github.com/goccy/linuxwasm2go/p96.Fn10584
func Fn10584(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10590 github.com/goccy/linuxwasm2go/p85.Fn10590
func Fn10590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10593 github.com/goccy/linuxwasm2go/p87.Fn10593
func Fn10593(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn10629 github.com/goccy/linuxwasm2go/p102.Fn10629
func Fn10629(m *base.Module, l0 int64)
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p76.Fn10634
func Fn10634(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p15.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p89.Fn10688
func Fn10688(m *base.Module, l0 int64)
//go:linkname Fn10704 github.com/goccy/linuxwasm2go/p73.Fn10704
func Fn10704(m *base.Module, l0 int64) int32
//go:linkname Fn10718 github.com/goccy/linuxwasm2go/p104.Fn10718
func Fn10718(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10758 github.com/goccy/linuxwasm2go/p88.Fn10758
func Fn10758(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10769 github.com/goccy/linuxwasm2go/p77.Fn10769
func Fn10769(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10773 github.com/goccy/linuxwasm2go/p103.Fn10773
func Fn10773(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p43.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10790 github.com/goccy/linuxwasm2go/p43.Fn10790
func Fn10790(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn10817 github.com/goccy/linuxwasm2go/p99.Fn10817
func Fn10817(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p91.Fn10824
func Fn10824(m *base.Module, l0 int64)
//go:linkname Fn10828 github.com/goccy/linuxwasm2go/p103.Fn10828
func Fn10828(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10836 github.com/goccy/linuxwasm2go/p104.Fn10836
func Fn10836(m *base.Module, l0 int64)
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p96.Fn10837
func Fn10837(m *base.Module, l0 int64)
//go:linkname Fn10840 github.com/goccy/linuxwasm2go/p83.Fn10840
func Fn10840(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p73.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10857 github.com/goccy/linuxwasm2go/p74.Fn10857
func Fn10857(m *base.Module, l0 int64)
//go:linkname Fn10895 github.com/goccy/linuxwasm2go/p67.Fn10895
func Fn10895(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p103.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10921 github.com/goccy/linuxwasm2go/p105.Fn10921
func Fn10921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10929 github.com/goccy/linuxwasm2go/p59.Fn10929
func Fn10929(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10930 github.com/goccy/linuxwasm2go/p15.Fn10930
func Fn10930(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32
//go:linkname Fn10980 github.com/goccy/linuxwasm2go/p89.Fn10980
func Fn10980(m *base.Module, l0 int64)
//go:linkname Fn11040 github.com/goccy/linuxwasm2go/p67.Fn11040
func Fn11040(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11043 github.com/goccy/linuxwasm2go/p74.Fn11043
func Fn11043(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11091 github.com/goccy/linuxwasm2go/p45.Fn11091
func Fn11091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11207 github.com/goccy/linuxwasm2go/p83.Fn11207
func Fn11207(m *base.Module, l0 int64)
//go:linkname Fn11211 github.com/goccy/linuxwasm2go/p104.Fn11211
func Fn11211(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p102.Fn11456
func Fn11456(m *base.Module, l0 int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p103.Fn11457
func Fn11457(m *base.Module, l0 int64)
//go:linkname Fn11473 github.com/goccy/linuxwasm2go/p44.Fn11473
func Fn11473(m *base.Module, l0 int64)
//go:linkname Fn11475 github.com/goccy/linuxwasm2go/p102.Fn11475
func Fn11475(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p62.Fn11500
func Fn11500(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11503 github.com/goccy/linuxwasm2go/p97.Fn11503
func Fn11503(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11505 github.com/goccy/linuxwasm2go/p42.Fn11505
func Fn11505(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p89.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11508 github.com/goccy/linuxwasm2go/p52.Fn11508
func Fn11508(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11594 github.com/goccy/linuxwasm2go/p82.Fn11594
func Fn11594(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11598 github.com/goccy/linuxwasm2go/p100.Fn11598
func Fn11598(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11601 github.com/goccy/linuxwasm2go/p102.Fn11601
func Fn11601(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11614 github.com/goccy/linuxwasm2go/p89.Fn11614
func Fn11614(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn11629 github.com/goccy/linuxwasm2go/p92.Fn11629
func Fn11629(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p79.Fn11634
func Fn11634(m *base.Module, l0 int64) int32
//go:linkname Fn11650 github.com/goccy/linuxwasm2go/p83.Fn11650
func Fn11650(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11653 github.com/goccy/linuxwasm2go/p71.Fn11653
func Fn11653(m *base.Module, l0 int32) int32
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p92.Fn11681
func Fn11681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn11741 github.com/goccy/linuxwasm2go/p65.Fn11741
func Fn11741(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11746 github.com/goccy/linuxwasm2go/p60.Fn11746
func Fn11746(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn11770 github.com/goccy/linuxwasm2go/p97.Fn11770
func Fn11770(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11795 github.com/goccy/linuxwasm2go/p83.Fn11795
func Fn11795(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11938 github.com/goccy/linuxwasm2go/p59.Fn11938
func Fn11938(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12321 github.com/goccy/linuxwasm2go/p78.Fn12321
func Fn12321(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12322 github.com/goccy/linuxwasm2go/p26.Fn12322
func Fn12322(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32
//go:linkname Fn12363 github.com/goccy/linuxwasm2go/p104.Fn12363
func Fn12363(m *base.Module, l0 int64)
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p99.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12447 github.com/goccy/linuxwasm2go/p50.Fn12447
func Fn12447(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p44.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13017 github.com/goccy/linuxwasm2go/p103.Fn13017
func Fn13017(m *base.Module, l0 int64)
//go:linkname Fn13085 github.com/goccy/linuxwasm2go/p38.Fn13085
func Fn13085(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13097 github.com/goccy/linuxwasm2go/p79.Fn13097
func Fn13097(m *base.Module, l0 int64)
//go:linkname Fn13098 github.com/goccy/linuxwasm2go/p100.Fn13098
func Fn13098(m *base.Module, l0 int64)
//go:linkname Fn13218 github.com/goccy/linuxwasm2go/p97.Fn13218
func Fn13218(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13239 github.com/goccy/linuxwasm2go/p85.Fn13239
func Fn13239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13242 github.com/goccy/linuxwasm2go/p94.Fn13242
func Fn13242(m *base.Module, l0 int64)
//go:linkname Fn13243 github.com/goccy/linuxwasm2go/p63.Fn13243
func Fn13243(m *base.Module, l0 int64)
//go:linkname Fn13250 github.com/goccy/linuxwasm2go/p98.Fn13250
func Fn13250(m *base.Module, l0 int64)
//go:linkname Fn13274 github.com/goccy/linuxwasm2go/p92.Fn13274
func Fn13274(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p105.Fn13277
func Fn13277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn13293 github.com/goccy/linuxwasm2go/p103.Fn13293
func Fn13293(m *base.Module, l0 int64)
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p105.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p86.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p103.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p102.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p74.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p100.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p95.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p94.Fn14119
func Fn14119(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p61.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p96.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14143 github.com/goccy/linuxwasm2go/p94.Fn14143
func Fn14143(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p94.Fn14285
func Fn14285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p58.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14288 github.com/goccy/linuxwasm2go/p85.Fn14288
func Fn14288(m *base.Module, l0 int64)
//go:linkname Fn14313 github.com/goccy/linuxwasm2go/p84.Fn14313
func Fn14313(m *base.Module, l0 int64)
//go:linkname Fn14388 github.com/goccy/linuxwasm2go/p50.Fn14388
func Fn14388(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p104.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p56.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p93.Fn14442
func Fn14442(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p56.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p87.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14456 github.com/goccy/linuxwasm2go/p91.Fn14456
func Fn14456(m *base.Module, l0 int64) int64
//go:linkname Fn14459 github.com/goccy/linuxwasm2go/p104.Fn14459
func Fn14459(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p96.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p82.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p99.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p48.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14496 github.com/goccy/linuxwasm2go/p79.Fn14496
func Fn14496(m *base.Module, l0 int64) int64
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p72.Fn14497
func Fn14497(m *base.Module, l0 int64) int64
//go:linkname Fn14517 github.com/goccy/linuxwasm2go/p103.Fn14517
func Fn14517(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14518 github.com/goccy/linuxwasm2go/p81.Fn14518
func Fn14518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p40.Fn14519
func Fn14519(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p75.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14527 github.com/goccy/linuxwasm2go/p57.Fn14527
func Fn14527(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14538 github.com/goccy/linuxwasm2go/p88.Fn14538
func Fn14538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14543 github.com/goccy/linuxwasm2go/p93.Fn14543
func Fn14543(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p77.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p74.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p47.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14552 github.com/goccy/linuxwasm2go/p42.Fn14552
func Fn14552(m *base.Module, l0 int64) int64
//go:linkname Fn14555 github.com/goccy/linuxwasm2go/p102.Fn14555
func Fn14555(m *base.Module, l0 int64) int64
//go:linkname Fn14556 github.com/goccy/linuxwasm2go/p104.Fn14556
func Fn14556(m *base.Module, l0 int64) int64
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p59.Fn14563
func Fn14563(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p86.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p104.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p103.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p104.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p103.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14590 github.com/goccy/linuxwasm2go/p20.Fn14590
func Fn14590(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14591 github.com/goccy/linuxwasm2go/p100.Fn14591
func Fn14591(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p2.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14602 github.com/goccy/linuxwasm2go/p45.Fn14602
func Fn14602(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn14607 github.com/goccy/linuxwasm2go/p104.Fn14607
func Fn14607(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p104.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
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
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p76.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn15673 github.com/goccy/linuxwasm2go/p51.Fn15673
func Fn15673(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
