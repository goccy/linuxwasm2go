//go:build !(linux || darwin) || !arm64 && !amd64

package p19

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p130.Fn731
func Fn731(*base.Module, int32, int64, int64, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn749 github.com/goccy/linuxwasm2go/p84.Fn749
func Fn749(*base.Module, int64, int32) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p120.Fn753
func Fn753(*base.Module, int64, int32) int32
//go:linkname Fn755 github.com/goccy/linuxwasm2go/p122.Fn755
func Fn755(*base.Module, int64)
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p135.Fn1109
func Fn1109(*base.Module) int32
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p137.Fn1488
func Fn1488(*base.Module, int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p138.Fn1489
func Fn1489(*base.Module, int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p137.Fn1491
func Fn1491(*base.Module, int64)
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p109.Fn1492
func Fn1492(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p120.Fn1561
func Fn1561(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4759 github.com/goccy/linuxwasm2go/p93.Fn4759
func Fn4759(*base.Module, int64, int32)
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn5954 github.com/goccy/linuxwasm2go/p134.Fn5954
func Fn5954(*base.Module, int64, int64, int64, int64)
//go:linkname Fn5957 github.com/goccy/linuxwasm2go/p123.Fn5957
func Fn5957(*base.Module, int64, int32, int64) int64
//go:linkname Fn5958 github.com/goccy/linuxwasm2go/p132.Fn5958
func Fn5958(*base.Module, int64, int32) int64
//go:linkname Fn5959 github.com/goccy/linuxwasm2go/p57.Fn5959
func Fn5959(*base.Module, int64, int32, int32) int64
//go:linkname Fn5963 github.com/goccy/linuxwasm2go/p129.Fn5963
func Fn5963(*base.Module, int64, int32, int64) int32
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p116.Fn5966
func Fn5966(*base.Module, int64, int64, int32) int32
//go:linkname Fn5978 github.com/goccy/linuxwasm2go/p127.Fn5978
func Fn5978(*base.Module, int64, int64, int32) int32
//go:linkname Fn6195 github.com/goccy/linuxwasm2go/p89.Fn6195
func Fn6195(*base.Module, int64, int32, int32) int32
//go:linkname Fn6200 github.com/goccy/linuxwasm2go/p81.Fn6200
func Fn6200(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn6210 github.com/goccy/linuxwasm2go/p54.Fn6210
func Fn6210(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6211 github.com/goccy/linuxwasm2go/p74.Fn6211
func Fn6211(*base.Module, int64, int64, int32, int32, int32, int32, int32, int64) int32
//go:linkname Fn6214 github.com/goccy/linuxwasm2go/p98.Fn6214
func Fn6214(*base.Module, int64, int64, int64)
//go:linkname Fn6219 github.com/goccy/linuxwasm2go/p43.Fn6219
func Fn6219(*base.Module, int64, int32) int32
//go:linkname Fn6228 github.com/goccy/linuxwasm2go/p78.Fn6228
func Fn6228(*base.Module, int64, int32, int32, int64) int32
//go:linkname Fn6229 github.com/goccy/linuxwasm2go/p55.Fn6229
func Fn6229(*base.Module, int64, int64)
//go:linkname Fn6321 github.com/goccy/linuxwasm2go/p136.Fn6321
func Fn6321(*base.Module, int64, int64) int32
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6337 github.com/goccy/linuxwasm2go/p130.Fn6337
func Fn6337(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn8719 github.com/goccy/linuxwasm2go/p125.Fn8719
func Fn8719(*base.Module, int64, int64) int64
//go:linkname Fn8722 github.com/goccy/linuxwasm2go/p122.Fn8722
func Fn8722(*base.Module, int64, int64, int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn15249 github.com/goccy/linuxwasm2go/p135.Fn15249
func Fn15249(*base.Module, int64)
//go:linkname Fn15250 github.com/goccy/linuxwasm2go/p136.Fn15250
func Fn15250(*base.Module, int64, int64)
//go:linkname Fn15278 github.com/goccy/linuxwasm2go/p103.Fn15278
func Fn15278(*base.Module, int64, int64, int32)
//go:linkname Fn15322 github.com/goccy/linuxwasm2go/p102.Fn15322
func Fn15322(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn15516 github.com/goccy/linuxwasm2go/p92.Fn15516
func Fn15516(*base.Module, int64) int32
//go:linkname Fn15742 github.com/goccy/linuxwasm2go/p112.Fn15742
func Fn15742(*base.Module, int64, int32)
//go:linkname Fn15774 github.com/goccy/linuxwasm2go/p119.Fn15774
func Fn15774(*base.Module, int64, int32)
//go:linkname Fn15777 github.com/goccy/linuxwasm2go/p108.Fn15777
func Fn15777(*base.Module, int64, int32)
//go:linkname Fn15778 github.com/goccy/linuxwasm2go/p101.Fn15778
func Fn15778(*base.Module, int64, int32, int32, int32, int64)
//go:linkname Fn15787 github.com/goccy/linuxwasm2go/p69.Fn15787
func Fn15787(*base.Module, int64, int64, int64, int32)
//go:linkname Fn15792 github.com/goccy/linuxwasm2go/p83.Fn15792
func Fn15792(*base.Module, int64) int32
//go:linkname Fn15807 github.com/goccy/linuxwasm2go/p84.Fn15807
func Fn15807(*base.Module, int64)
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p104.Fn15808
func Fn15808(*base.Module, int32, int32, int64, int64, int32) int64
//go:linkname Fn15809 github.com/goccy/linuxwasm2go/p106.Fn15809
func Fn15809(*base.Module, int64, int64) int64
//go:linkname Fn15810 github.com/goccy/linuxwasm2go/p132.Fn15810
func Fn15810(*base.Module, int64)
//go:linkname Fn15812 github.com/goccy/linuxwasm2go/p114.Fn15812
func Fn15812(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn15813 github.com/goccy/linuxwasm2go/p120.Fn15813
func Fn15813(*base.Module, int64, int64) int32
//go:linkname Fn15814 github.com/goccy/linuxwasm2go/p63.Fn15814
func Fn15814(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn15819 github.com/goccy/linuxwasm2go/p91.Fn15819
func Fn15819(*base.Module, int64, int64, int64) int32
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p86.Fn15871
func Fn15871(*base.Module, int64, int32) int32
//go:linkname Fn15897 github.com/goccy/linuxwasm2go/p136.Fn15897
func Fn15897(*base.Module, int64, int64)
//go:linkname Fn15904 github.com/goccy/linuxwasm2go/p132.Fn15904
func Fn15904(*base.Module, int32, int64, int64, int32, int32, int64) int32
//go:linkname Fn15909 github.com/goccy/linuxwasm2go/p125.Fn15909
func Fn15909(*base.Module, int32, int64, int32, int64, int64)
//go:linkname Fn15925 github.com/goccy/linuxwasm2go/p95.Fn15925
func Fn15925(*base.Module, int64, int32, int64)
//go:linkname Fn15933 github.com/goccy/linuxwasm2go/p87.Fn15933
func Fn15933(*base.Module, int64, int32, int32, int64, int32, int32, int64) int64
//go:linkname Fn15947 github.com/goccy/linuxwasm2go/p127.Fn15947
func Fn15947(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn15994 github.com/goccy/linuxwasm2go/p133.Fn15994
func Fn15994(*base.Module, int64)
//go:linkname Fn16000 github.com/goccy/linuxwasm2go/p70.Fn16000
func Fn16000(*base.Module, int64) int32
//go:linkname Fn16004 github.com/goccy/linuxwasm2go/p96.Fn16004
func Fn16004(*base.Module, int64) int32
//go:linkname Fn16268 github.com/goccy/linuxwasm2go/p80.Fn16268
func Fn16268(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16375 github.com/goccy/linuxwasm2go/p100.Fn16375
func Fn16375(*base.Module, int64, int64, int64)
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16447 github.com/goccy/linuxwasm2go/p75.Fn16447
func Fn16447(*base.Module, int64) int64
//go:linkname Fn16449 github.com/goccy/linuxwasm2go/p51.Fn16449
func Fn16449(*base.Module, int64, int64) int64
//go:linkname Fn16452 github.com/goccy/linuxwasm2go/p129.Fn16452
func Fn16452(*base.Module, int64, int32)
//go:linkname Fn16469 github.com/goccy/linuxwasm2go/p130.Fn16469
func Fn16469(*base.Module, int64, int64, int64) int64
//go:linkname Fn16470 github.com/goccy/linuxwasm2go/p129.Fn16470
func Fn16470(*base.Module, int64, int64, int64) int64
