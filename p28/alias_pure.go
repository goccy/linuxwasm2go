//go:build !(linux || darwin) || !arm64 && !amd64

package p28

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn166 github.com/goccy/linuxwasm2go/p132.Fn166
func Fn166(*base.Module)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p117.Fn226
func Fn226(*base.Module, int64, int32)
//go:linkname Fn227 github.com/goccy/linuxwasm2go/p129.Fn227
func Fn227(*base.Module, int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p112.Fn228
func Fn228(*base.Module, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn727 github.com/goccy/linuxwasm2go/p64.Fn727
func Fn727(*base.Module, int32, int64, int64)
//go:linkname Fn968 github.com/goccy/linuxwasm2go/p132.Fn968
func Fn968(*base.Module, int64, int64, int64) int32
//go:linkname Fn1059 github.com/goccy/linuxwasm2go/p138.Fn1059
func Fn1059(*base.Module, int64)
//go:linkname Fn1372 github.com/goccy/linuxwasm2go/p137.Fn1372
func Fn1372(*base.Module, int64)
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p137.Fn1382
func Fn1382(*base.Module, int64)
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
//go:linkname Fn1508 github.com/goccy/linuxwasm2go/p130.Fn1508
func Fn1508(*base.Module, int64)
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p137.Fn1517
func Fn1517(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1568 github.com/goccy/linuxwasm2go/p137.Fn1568
func Fn1568(*base.Module, int64, int64)
//go:linkname Fn1592 github.com/goccy/linuxwasm2go/p138.Fn1592
func Fn1592(*base.Module, int64, int64)
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p137.Fn1724
func Fn1724(*base.Module) int32
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p90.Fn1759
func Fn1759(*base.Module, int64, int64)
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p73.Fn1763
func Fn1763(*base.Module)
//go:linkname Fn1764 github.com/goccy/linuxwasm2go/p99.Fn1764
func Fn1764(*base.Module)
//go:linkname Fn1765 github.com/goccy/linuxwasm2go/p128.Fn1765
func Fn1765(*base.Module, int64)
//go:linkname Fn2552 github.com/goccy/linuxwasm2go/p137.Fn2552
func Fn2552(*base.Module, int64)
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn4613 github.com/goccy/linuxwasm2go/p138.Fn4613
func Fn4613(*base.Module, int64) int64
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p137.Fn5788
func Fn5788(*base.Module, int64)
//go:linkname Fn5791 github.com/goccy/linuxwasm2go/p113.Fn5791
func Fn5791(*base.Module, int64)
//go:linkname Fn5794 github.com/goccy/linuxwasm2go/p134.Fn5794
func Fn5794(*base.Module, int64, int64, int32, int32, int32, int32) int64
//go:linkname Fn5796 github.com/goccy/linuxwasm2go/p104.Fn5796
func Fn5796(*base.Module, int64) int32
//go:linkname Fn5814 github.com/goccy/linuxwasm2go/p129.Fn5814
func Fn5814(*base.Module, int64, int64, int64)
//go:linkname Fn5842 github.com/goccy/linuxwasm2go/p124.Fn5842
func Fn5842(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn5843 github.com/goccy/linuxwasm2go/p131.Fn5843
func Fn5843(*base.Module, int64, int64) int32
//go:linkname Fn5847 github.com/goccy/linuxwasm2go/p137.Fn5847
func Fn5847(*base.Module, int64, int64)
//go:linkname Fn5863 github.com/goccy/linuxwasm2go/p134.Fn5863
func Fn5863(*base.Module, int64, int64)
//go:linkname Fn5866 github.com/goccy/linuxwasm2go/p116.Fn5866
func Fn5866(*base.Module, int64, int64, int64) int32
//go:linkname Fn5867 github.com/goccy/linuxwasm2go/p137.Fn5867
func Fn5867(*base.Module, int64, int64)
//go:linkname Fn5873 github.com/goccy/linuxwasm2go/p69.Fn5873
func Fn5873(*base.Module, int64, int32, int64) int32
//go:linkname Fn5874 github.com/goccy/linuxwasm2go/p126.Fn5874
func Fn5874(*base.Module, int64, int64)
//go:linkname Fn5876 github.com/goccy/linuxwasm2go/p135.Fn5876
func Fn5876(*base.Module, int64, int64)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8753 github.com/goccy/linuxwasm2go/p103.Fn8753
func Fn8753(*base.Module, int64, int64, int64)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8854 github.com/goccy/linuxwasm2go/p35.Fn8854
func Fn8854(*base.Module, int64, int64, int64, int32, int32, int32) int32
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p137.Fn9471
func Fn9471(*base.Module, int64, int64)
//go:linkname Fn10024 github.com/goccy/linuxwasm2go/p105.Fn10024
func Fn10024(*base.Module, int64, int64)
//go:linkname Fn10026 github.com/goccy/linuxwasm2go/p116.Fn10026
func Fn10026(*base.Module, int64)
//go:linkname Fn10028 github.com/goccy/linuxwasm2go/p121.Fn10028
func Fn10028(*base.Module, int64, int64) int32
//go:linkname Fn10035 github.com/goccy/linuxwasm2go/p46.Fn10035
func Fn10035(*base.Module, int64)
//go:linkname Fn10039 github.com/goccy/linuxwasm2go/p124.Fn10039
func Fn10039(*base.Module, int64, int64)
//go:linkname Fn10057 github.com/goccy/linuxwasm2go/p96.Fn10057
func Fn10057(*base.Module, int64, int64) int64
//go:linkname Fn10061 github.com/goccy/linuxwasm2go/p132.Fn10061
func Fn10061(*base.Module, int64)
//go:linkname Fn10064 github.com/goccy/linuxwasm2go/p120.Fn10064
func Fn10064(*base.Module, int64, int64, int64, int64, int64) int64
//go:linkname Fn10074 github.com/goccy/linuxwasm2go/p127.Fn10074
func Fn10074(*base.Module, int64, int64, int64)
//go:linkname Fn10078 github.com/goccy/linuxwasm2go/p136.Fn10078
func Fn10078(*base.Module, int64, int64)
//go:linkname Fn10080 github.com/goccy/linuxwasm2go/p137.Fn10080
func Fn10080(*base.Module, int64, int64) int32
//go:linkname Fn10082 github.com/goccy/linuxwasm2go/p94.Fn10082
func Fn10082(*base.Module, int64, int64) int32
//go:linkname Fn10111 github.com/goccy/linuxwasm2go/p119.Fn10111
func Fn10111(*base.Module, int64, int64, int64) int32
//go:linkname Fn10113 github.com/goccy/linuxwasm2go/p46.Fn10113
func Fn10113(*base.Module, int64)
//go:linkname Fn10120 github.com/goccy/linuxwasm2go/p127.Fn10120
func Fn10120(*base.Module, int64, int32)
//go:linkname Fn10169 github.com/goccy/linuxwasm2go/p130.Fn10169
func Fn10169(*base.Module, int64) int64
//go:linkname Fn10250 github.com/goccy/linuxwasm2go/p136.Fn10250
func Fn10250(*base.Module, int64) int64
//go:linkname Fn10251 github.com/goccy/linuxwasm2go/p133.Fn10251
func Fn10251(*base.Module, int64) int64
//go:linkname Fn10254 github.com/goccy/linuxwasm2go/p133.Fn10254
func Fn10254(*base.Module, int64, int64) int64
//go:linkname Fn11270 github.com/goccy/linuxwasm2go/p98.Fn11270
func Fn11270(*base.Module, int64, int32) int32
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13425 github.com/goccy/linuxwasm2go/p102.Fn13425
func Fn13425(*base.Module, int64, int64) int32
//go:linkname Fn13432 github.com/goccy/linuxwasm2go/p120.Fn13432
func Fn13432(*base.Module, int64, int64)
//go:linkname Fn13442 github.com/goccy/linuxwasm2go/p108.Fn13442
func Fn13442(*base.Module, int64, int64)
//go:linkname Fn13447 github.com/goccy/linuxwasm2go/p112.Fn13447
func Fn13447(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13457 github.com/goccy/linuxwasm2go/p94.Fn13457
func Fn13457(*base.Module, int64)
//go:linkname Fn13489 github.com/goccy/linuxwasm2go/p121.Fn13489
func Fn13489(*base.Module, int64, int64, int64, int32)
//go:linkname Fn13492 github.com/goccy/linuxwasm2go/p95.Fn13492
func Fn13492(*base.Module, int64, int64)
//go:linkname Fn16254 github.com/goccy/linuxwasm2go/p129.Fn16254
func Fn16254(*base.Module, int64)
//go:linkname Fn16274 github.com/goccy/linuxwasm2go/p129.Fn16274
func Fn16274(*base.Module, int64, int64)
//go:linkname Fn16278 github.com/goccy/linuxwasm2go/p133.Fn16278
func Fn16278(*base.Module, int64)
//go:linkname Fn16279 github.com/goccy/linuxwasm2go/p122.Fn16279
func Fn16279(*base.Module, int64) int64
//go:linkname Fn16282 github.com/goccy/linuxwasm2go/p136.Fn16282
func Fn16282(*base.Module, int64, int64, int64)
//go:linkname Fn16284 github.com/goccy/linuxwasm2go/p129.Fn16284
func Fn16284(*base.Module, int64, int64, int64) int32
//go:linkname Fn16285 github.com/goccy/linuxwasm2go/p128.Fn16285
func Fn16285(*base.Module, int64, int64)
//go:linkname Fn16287 github.com/goccy/linuxwasm2go/p64.Fn16287
func Fn16287(*base.Module, int64) int32
//go:linkname Fn16290 github.com/goccy/linuxwasm2go/p108.Fn16290
func Fn16290(*base.Module, int64)
//go:linkname Fn16291 github.com/goccy/linuxwasm2go/p131.Fn16291
func Fn16291(*base.Module, int64) int64
//go:linkname Fn16292 github.com/goccy/linuxwasm2go/p108.Fn16292
func Fn16292(*base.Module, int64)
//go:linkname Fn16293 github.com/goccy/linuxwasm2go/p137.Fn16293
func Fn16293(*base.Module, int64)
//go:linkname Fn16304 github.com/goccy/linuxwasm2go/p72.Fn16304
func Fn16304(*base.Module, int64, int32, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16612 github.com/goccy/linuxwasm2go/p103.Fn16612
func Fn16612(*base.Module, int64, int64, int32, int64)
//go:linkname Fn16615 github.com/goccy/linuxwasm2go/p104.Fn16615
func Fn16615(*base.Module, int64, int64, int64, int32)
//go:linkname Fn17803 github.com/goccy/linuxwasm2go/p59.Fn17803
func Fn17803(*base.Module, int64, int64)
//go:linkname Fn17805 github.com/goccy/linuxwasm2go/p95.Fn17805
func Fn17805(*base.Module, int64, int64)
//go:linkname Fn17949 github.com/goccy/linuxwasm2go/p57.Fn17949
func Fn17949(*base.Module, int64, int64)
//go:linkname Fn18156 github.com/goccy/linuxwasm2go/p52.Fn18156
func Fn18156(*base.Module, int64, int64, int64, int64, int64, int64, int64)
//go:linkname Fn18157 github.com/goccy/linuxwasm2go/p56.Fn18157
func Fn18157(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18158 github.com/goccy/linuxwasm2go/p70.Fn18158
func Fn18158(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18159 github.com/goccy/linuxwasm2go/p74.Fn18159
func Fn18159(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18160 github.com/goccy/linuxwasm2go/p75.Fn18160
func Fn18160(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn18166 github.com/goccy/linuxwasm2go/p135.Fn18166
func Fn18166(*base.Module, int64, int64, int64, int32)
//go:linkname Fn18167 github.com/goccy/linuxwasm2go/p135.Fn18167
func Fn18167(*base.Module, int64, int64, int64, int32)
