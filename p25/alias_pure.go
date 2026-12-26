//go:build !(linux || darwin) || !arm64 && !amd64

package p25

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p68.Fn163
func Fn163(*base.Module) int64
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
//go:linkname Fn165 github.com/goccy/linuxwasm2go/p131.Fn165
func Fn165(*base.Module)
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
//go:linkname Fn256 github.com/goccy/linuxwasm2go/p135.Fn256
func Fn256(*base.Module) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn491 github.com/goccy/linuxwasm2go/p133.Fn491
func Fn491(*base.Module, int64)
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p114.Fn723
func Fn723(*base.Module, int64, int64) int32
//go:linkname Fn916 github.com/goccy/linuxwasm2go/p136.Fn916
func Fn916(*base.Module, int64) int64
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p104.Fn1085
func Fn1085(*base.Module)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p131.Fn1389
func Fn1389(*base.Module, int64, int64, int32)
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p133.Fn1390
func Fn1390(*base.Module, int64, int64)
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
//go:linkname Fn1486 github.com/goccy/linuxwasm2go/p137.Fn1486
func Fn1486(*base.Module, int64) int32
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
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1534 github.com/goccy/linuxwasm2go/p133.Fn1534
func Fn1534(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1538 github.com/goccy/linuxwasm2go/p137.Fn1538
func Fn1538(*base.Module, int64)
//go:linkname Fn1544 github.com/goccy/linuxwasm2go/p137.Fn1544
func Fn1544(*base.Module, int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p123.Fn1562
func Fn1562(*base.Module, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1753 github.com/goccy/linuxwasm2go/p126.Fn1753
func Fn1753(*base.Module)
//go:linkname Fn1755 github.com/goccy/linuxwasm2go/p128.Fn1755
func Fn1755(*base.Module)
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1894 github.com/goccy/linuxwasm2go/p134.Fn1894
func Fn1894(*base.Module, int64, int64, int32)
//go:linkname Fn1901 github.com/goccy/linuxwasm2go/p135.Fn1901
func Fn1901(*base.Module, int64)
//go:linkname Fn1905 github.com/goccy/linuxwasm2go/p134.Fn1905
func Fn1905(*base.Module, int64) int32
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn2344 github.com/goccy/linuxwasm2go/p130.Fn2344
func Fn2344(*base.Module, int64)
//go:linkname Fn2442 github.com/goccy/linuxwasm2go/p61.Fn2442
func Fn2442(*base.Module, int64)
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p107.Fn2825
func Fn2825(*base.Module, int64, int64, int64)
//go:linkname Fn2834 github.com/goccy/linuxwasm2go/p127.Fn2834
func Fn2834(*base.Module, int32)
//go:linkname Fn2864 github.com/goccy/linuxwasm2go/p90.Fn2864
func Fn2864(*base.Module, int64, int32)
//go:linkname Fn2868 github.com/goccy/linuxwasm2go/p35.Fn2868
func Fn2868(*base.Module, int64, int64, int64, int64, int32, int64) int32
//go:linkname Fn2874 github.com/goccy/linuxwasm2go/p88.Fn2874
func Fn2874(*base.Module, int64, int64, int64, int32)
//go:linkname Fn2875 github.com/goccy/linuxwasm2go/p86.Fn2875
func Fn2875(*base.Module, int64, int64, int64, int64, int64, int32) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p79.Fn2876
func Fn2876(*base.Module, int64) int32
//go:linkname Fn2887 github.com/goccy/linuxwasm2go/p46.Fn2887
func Fn2887(*base.Module, int32, int32, int64, int32) int64
//go:linkname Fn2969 github.com/goccy/linuxwasm2go/p137.Fn2969
func Fn2969(*base.Module, int64)
//go:linkname Fn3014 github.com/goccy/linuxwasm2go/p127.Fn3014
func Fn3014(*base.Module, int64, int32, int64)
//go:linkname Fn3016 github.com/goccy/linuxwasm2go/p18.Fn3016
func Fn3016(*base.Module, int64, int32) int32
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p137.Fn3240
func Fn3240(*base.Module)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p138.Fn3404
func Fn3404(*base.Module, int64, int32)
//go:linkname Fn3410 github.com/goccy/linuxwasm2go/p119.Fn3410
func Fn3410(*base.Module, int64, int32, int64, int32, int32, int64) int32
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3719 github.com/goccy/linuxwasm2go/p110.Fn3719
func Fn3719(*base.Module, int64, int32, int64)
//go:linkname Fn3731 github.com/goccy/linuxwasm2go/p92.Fn3731
func Fn3731(*base.Module, int64, int64, int64) int64
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p128.Fn3732
func Fn3732(*base.Module, int64, int64)
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p134.Fn3780
func Fn3780(*base.Module, int64)
//go:linkname Fn4065 github.com/goccy/linuxwasm2go/p138.Fn4065
func Fn4065(*base.Module, int64)
//go:linkname Fn4765 github.com/goccy/linuxwasm2go/p126.Fn4765
func Fn4765(*base.Module, int64, int32)
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p137.Fn4985
func Fn4985(*base.Module, int64)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p99.Fn4996
func Fn4996(*base.Module, int64, int32, int32, int64)
//go:linkname Fn4998 github.com/goccy/linuxwasm2go/p44.Fn4998
func Fn4998(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5014 github.com/goccy/linuxwasm2go/p95.Fn5014
func Fn5014(*base.Module, int64) int32
//go:linkname Fn6471 github.com/goccy/linuxwasm2go/p137.Fn6471
func Fn6471(*base.Module, int64)
//go:linkname Fn6483 github.com/goccy/linuxwasm2go/p89.Fn6483
func Fn6483(*base.Module, int64, int64, int32)
//go:linkname Fn6484 github.com/goccy/linuxwasm2go/p102.Fn6484
func Fn6484(*base.Module, int64)
//go:linkname Fn6489 github.com/goccy/linuxwasm2go/p104.Fn6489
func Fn6489(*base.Module, int64) int32
//go:linkname Fn6496 github.com/goccy/linuxwasm2go/p99.Fn6496
func Fn6496(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6502 github.com/goccy/linuxwasm2go/p90.Fn6502
func Fn6502(*base.Module, int64, int64)
//go:linkname Fn6515 github.com/goccy/linuxwasm2go/p115.Fn6515
func Fn6515(*base.Module, int64, int64) int32
//go:linkname Fn6516 github.com/goccy/linuxwasm2go/p89.Fn6516
func Fn6516(*base.Module, int64, int32)
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p89.Fn6519
func Fn6519(*base.Module, int64, int32) int32
//go:linkname Fn6524 github.com/goccy/linuxwasm2go/p118.Fn6524
func Fn6524(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn6540 github.com/goccy/linuxwasm2go/p90.Fn6540
func Fn6540(*base.Module, int64)
//go:linkname Fn8244 github.com/goccy/linuxwasm2go/p130.Fn8244
func Fn8244(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p132.Fn8263
func Fn8263(*base.Module, int64) int32
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p112.Fn8314
func Fn8314(*base.Module, int64, int32)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8801 github.com/goccy/linuxwasm2go/p103.Fn8801
func Fn8801(*base.Module, int64, int64, int64) int64
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn10032 github.com/goccy/linuxwasm2go/p28.Fn10032
func Fn10032(*base.Module, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10189 github.com/goccy/linuxwasm2go/p47.Fn10189
func Fn10189(*base.Module, int64) int64
//go:linkname Fn10211 github.com/goccy/linuxwasm2go/p98.Fn10211
func Fn10211(*base.Module, int64, int32, int64, int64) int32
//go:linkname Fn10212 github.com/goccy/linuxwasm2go/p127.Fn10212
func Fn10212(*base.Module, int64, int32, int64)
//go:linkname Fn11440 github.com/goccy/linuxwasm2go/p34.Fn11440
func Fn11440(*base.Module, int64, int64, int32, int64, int64, int64, int64) int64
//go:linkname Fn11443 github.com/goccy/linuxwasm2go/p135.Fn11443
func Fn11443(*base.Module, int64, int32)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p136.Fn11456
func Fn11456(*base.Module, int64, int32)
//go:linkname Fn16270 github.com/goccy/linuxwasm2go/p118.Fn16270
func Fn16270(*base.Module, int64, int32)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn17775 github.com/goccy/linuxwasm2go/p28.Fn17775
func Fn17775(*base.Module, int64, int64)
//go:linkname Fn17780 github.com/goccy/linuxwasm2go/p61.Fn17780
func Fn17780(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17781 github.com/goccy/linuxwasm2go/p3.Fn17781
func Fn17781(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn17782 github.com/goccy/linuxwasm2go/p93.Fn17782
func Fn17782(*base.Module, int64, int64, int64)
//go:linkname Fn17804 github.com/goccy/linuxwasm2go/p93.Fn17804
func Fn17804(*base.Module, int64, int64)
//go:linkname Fn17814 github.com/goccy/linuxwasm2go/p59.Fn17814
func Fn17814(*base.Module, int64)
//go:linkname Fn17832 github.com/goccy/linuxwasm2go/p33.Fn17832
func Fn17832(*base.Module, int64, int64, int64)
//go:linkname Fn17929 github.com/goccy/linuxwasm2go/p75.Fn17929
func Fn17929(*base.Module, int64)
//go:linkname Fn17951 github.com/goccy/linuxwasm2go/p97.Fn17951
func Fn17951(*base.Module, int64, int64, int64)
//go:linkname Fn17953 github.com/goccy/linuxwasm2go/p92.Fn17953
func Fn17953(*base.Module, int64, int64, int64, int64)
//go:linkname Fn17997 github.com/goccy/linuxwasm2go/p33.Fn17997
func Fn17997(*base.Module, int64, int32)
//go:linkname Fn17998 github.com/goccy/linuxwasm2go/p51.Fn17998
func Fn17998(*base.Module, int64, int32, int64)
//go:linkname Fn17999 github.com/goccy/linuxwasm2go/p11.Fn17999
func Fn17999(*base.Module, int64, int32)
//go:linkname Fn18001 github.com/goccy/linuxwasm2go/p75.Fn18001
func Fn18001(*base.Module, int64, int64, int64)
//go:linkname Fn18009 github.com/goccy/linuxwasm2go/p46.Fn18009
func Fn18009(*base.Module, int64, int64, int64, int64)
//go:linkname Fn18010 github.com/goccy/linuxwasm2go/p0.Fn18010
func Fn18010(*base.Module, int64, int64, int64, int64, int64, int32)
//go:linkname Fn18011 github.com/goccy/linuxwasm2go/p84.Fn18011
func Fn18011(*base.Module, int64, int64, int64)
//go:linkname Fn18149 github.com/goccy/linuxwasm2go/p97.Fn18149
func Fn18149(*base.Module, int64, int64, int64)
