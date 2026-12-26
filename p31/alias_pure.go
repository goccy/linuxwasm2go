//go:build !(linux || darwin) || !arm64 && !amd64

package p31

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p123.Fn164
func Fn164(*base.Module)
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
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p137.Fn264
func Fn264(*base.Module, int64, int64)
//go:linkname Fn298 github.com/goccy/linuxwasm2go/p82.Fn298
func Fn298(*base.Module, int64, int64) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p92.Fn354
func Fn354(*base.Module, int64, int64, int32) int64
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p133.Fn355
func Fn355(*base.Module, int64, int64, int64) int64
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p132.Fn356
func Fn356(*base.Module, int64, int64, int64) int64
//go:linkname Fn357 github.com/goccy/linuxwasm2go/p133.Fn357
func Fn357(*base.Module, int64, int64) int64
//go:linkname Fn424 github.com/goccy/linuxwasm2go/p66.Fn424
func Fn424(*base.Module, int64, int64)
//go:linkname Fn427 github.com/goccy/linuxwasm2go/p126.Fn427
func Fn427(*base.Module, int64, int32, int64, int64)
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p130.Fn477
func Fn477(*base.Module)
//go:linkname Fn577 github.com/goccy/linuxwasm2go/p120.Fn577
func Fn577(*base.Module, int64, int64, int32)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p120.Fn596
func Fn596(*base.Module, int32, int64) int32
//go:linkname Fn598 github.com/goccy/linuxwasm2go/p23.Fn598
func Fn598(*base.Module, int64) int32
//go:linkname Fn603 github.com/goccy/linuxwasm2go/p6.Fn603
func Fn603(*base.Module, int64, int64)
//go:linkname Fn618 github.com/goccy/linuxwasm2go/p89.Fn618
func Fn618(*base.Module, int64, int64)
//go:linkname Fn725 github.com/goccy/linuxwasm2go/p133.Fn725
func Fn725(*base.Module, int64, int64)
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p136.Fn726
func Fn726(*base.Module, int64, int32, int64)
//go:linkname Fn732 github.com/goccy/linuxwasm2go/p109.Fn732
func Fn732(*base.Module, int32, int64, int64, int64)
//go:linkname Fn734 github.com/goccy/linuxwasm2go/p100.Fn734
func Fn734(*base.Module, int64, int32, int64) int32
//go:linkname Fn756 github.com/goccy/linuxwasm2go/p138.Fn756
func Fn756(*base.Module, int64) int32
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p104.Fn810
func Fn810(*base.Module, int64, int32, int32) int32
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p44.Fn1106
func Fn1106(*base.Module, int32)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p99.Fn1393
func Fn1393(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p126.Fn1395
func Fn1395(*base.Module, int64, int32)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p79.Fn1509
func Fn1509(*base.Module, int64, int64, int32) int64
//go:linkname Fn1518 github.com/goccy/linuxwasm2go/p135.Fn1518
func Fn1518(*base.Module, int64)
//go:linkname Fn1532 github.com/goccy/linuxwasm2go/p133.Fn1532
func Fn1532(*base.Module, int64)
//go:linkname Fn1533 github.com/goccy/linuxwasm2go/p133.Fn1533
func Fn1533(*base.Module, int64) int64
//go:linkname Fn1534 github.com/goccy/linuxwasm2go/p133.Fn1534
func Fn1534(*base.Module, int64)
//go:linkname Fn1535 github.com/goccy/linuxwasm2go/p132.Fn1535
func Fn1535(*base.Module, int64)
//go:linkname Fn1536 github.com/goccy/linuxwasm2go/p136.Fn1536
func Fn1536(*base.Module, int64, int64)
//go:linkname Fn1537 github.com/goccy/linuxwasm2go/p137.Fn1537
func Fn1537(*base.Module, int64)
//go:linkname Fn1538 github.com/goccy/linuxwasm2go/p137.Fn1538
func Fn1538(*base.Module, int64)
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
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p128.Fn1797
func Fn1797(*base.Module)
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p133.Fn1873
func Fn1873(*base.Module, int64, int64)
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p26.Fn1875
func Fn1875(*base.Module, int32) int64
//go:linkname Fn1876 github.com/goccy/linuxwasm2go/p137.Fn1876
func Fn1876(*base.Module, int32) int64
//go:linkname Fn1879 github.com/goccy/linuxwasm2go/p138.Fn1879
func Fn1879(*base.Module, int64) int64
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p72.Fn1896
func Fn1896(*base.Module, int64, int64, int32) int32
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p118.Fn1903
func Fn1903(*base.Module, int64) int32
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p104.Fn1917
func Fn1917(*base.Module, int64) int64
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p61.Fn1923
func Fn1923(*base.Module, int64, int64, int64, int32, int64) int32
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p121.Fn1924
func Fn1924(*base.Module, int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p124.Fn1964
func Fn1964(*base.Module) int64
//go:linkname Fn2180 github.com/goccy/linuxwasm2go/p133.Fn2180
func Fn2180(*base.Module, int64)
//go:linkname Fn2185 github.com/goccy/linuxwasm2go/p137.Fn2185
func Fn2185(*base.Module) int32
//go:linkname Fn2820 github.com/goccy/linuxwasm2go/p69.Fn2820
func Fn2820(*base.Module, int64, int64)
//go:linkname Fn2824 github.com/goccy/linuxwasm2go/p132.Fn2824
func Fn2824(*base.Module, int64)
//go:linkname Fn3077 github.com/goccy/linuxwasm2go/p44.Fn3077
func Fn3077(*base.Module, int64, int64, int32) int64
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p66.Fn3084
func Fn3084(*base.Module, int64)
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p72.Fn3108
func Fn3108(*base.Module, int64, int64)
//go:linkname Fn3206 github.com/goccy/linuxwasm2go/p40.Fn3206
func Fn3206(*base.Module, int64, int64, int64, int64, int64)
//go:linkname Fn3208 github.com/goccy/linuxwasm2go/p128.Fn3208
func Fn3208(*base.Module, int64, int64, int64)
//go:linkname Fn3210 github.com/goccy/linuxwasm2go/p133.Fn3210
func Fn3210(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn3211 github.com/goccy/linuxwasm2go/p93.Fn3211
func Fn3211(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn3288 github.com/goccy/linuxwasm2go/p128.Fn3288
func Fn3288(*base.Module, int64, int64)
//go:linkname Fn3289 github.com/goccy/linuxwasm2go/p131.Fn3289
func Fn3289(*base.Module, int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p92.Fn3483
func Fn3483(*base.Module, int64)
//go:linkname Fn3490 github.com/goccy/linuxwasm2go/p97.Fn3490
func Fn3490(*base.Module, int64, int32) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p87.Fn3506
func Fn3506(*base.Module, int64, int32) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p87.Fn3507
func Fn3507(*base.Module, int64, int32) int64
//go:linkname Fn3508 github.com/goccy/linuxwasm2go/p97.Fn3508
func Fn3508(*base.Module, int64, int32, int64) int64
//go:linkname Fn3513 github.com/goccy/linuxwasm2go/p81.Fn3513
func Fn3513(*base.Module, int64, int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p82.Fn3516
func Fn3516(*base.Module, int64, int32, int32) int64
//go:linkname Fn3919 github.com/goccy/linuxwasm2go/p138.Fn3919
func Fn3919(*base.Module, int64, int64, int32) int64
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p96.Fn4963
func Fn4963(*base.Module, int64, int64, int32, int64, int64, int32, int32)
//go:linkname Fn4986 github.com/goccy/linuxwasm2go/p137.Fn4986
func Fn4986(*base.Module, int64)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p137.Fn4988
func Fn4988(*base.Module, int64)
//go:linkname Fn5007 github.com/goccy/linuxwasm2go/p137.Fn5007
func Fn5007(*base.Module, int64)
//go:linkname Fn5010 github.com/goccy/linuxwasm2go/p138.Fn5010
func Fn5010(*base.Module, int64, int32, int64)
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p101.Fn5012
func Fn5012(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn5953 github.com/goccy/linuxwasm2go/p134.Fn5953
func Fn5953(*base.Module, int64, int64) int32
//go:linkname Fn5956 github.com/goccy/linuxwasm2go/p120.Fn5956
func Fn5956(*base.Module, int64, int32) int32
//go:linkname Fn5981 github.com/goccy/linuxwasm2go/p94.Fn5981
func Fn5981(*base.Module, int64, int32, int64, int64, int64, int64, int64, int32, int32) int32
//go:linkname Fn5985 github.com/goccy/linuxwasm2go/p111.Fn5985
func Fn5985(*base.Module, int64, int64, int64) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p126.Fn5990
func Fn5990(*base.Module, int64) int32
//go:linkname Fn5992 github.com/goccy/linuxwasm2go/p126.Fn5992
func Fn5992(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn5993 github.com/goccy/linuxwasm2go/p113.Fn5993
func Fn5993(*base.Module, int64, int32, int64, int64, int64, int32) int32
//go:linkname Fn5994 github.com/goccy/linuxwasm2go/p124.Fn5994
func Fn5994(*base.Module, int64, int32, int64, int64, int32)
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p90.Fn5997
func Fn5997(*base.Module, int64, int32, int64, int64, int64) int32
//go:linkname Fn6072 github.com/goccy/linuxwasm2go/p39.Fn6072
func Fn6072(*base.Module, int64, int64, int32, int64) int32
//go:linkname Fn6110 github.com/goccy/linuxwasm2go/p62.Fn6110
func Fn6110(*base.Module, int64, int64, int64) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p9.Fn6115
func Fn6115(*base.Module, int64, int64, int64, int32) int32
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p9.Fn6119
func Fn6119(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6147 github.com/goccy/linuxwasm2go/p34.Fn6147
func Fn6147(*base.Module, int64, int64, int64, int64, int64) int32
//go:linkname Fn6192 github.com/goccy/linuxwasm2go/p131.Fn6192
func Fn6192(*base.Module, int64, int32, int32)
//go:linkname Fn6206 github.com/goccy/linuxwasm2go/p101.Fn6206
func Fn6206(*base.Module, int64, int32, int64) int32
//go:linkname Fn6247 github.com/goccy/linuxwasm2go/p95.Fn6247
func Fn6247(*base.Module, int64, int64, int32, int64, int32, int32) int32
//go:linkname Fn6248 github.com/goccy/linuxwasm2go/p69.Fn6248
func Fn6248(*base.Module, int64, int64, int64, int64) int64
//go:linkname Fn6249 github.com/goccy/linuxwasm2go/p80.Fn6249
func Fn6249(*base.Module, int64, int32, int32, int64, int32) int64
//go:linkname Fn6308 github.com/goccy/linuxwasm2go/p72.Fn6308
func Fn6308(*base.Module, int64, int64, int64, int32, int32)
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p136.Fn6312
func Fn6312(*base.Module, int64, int32, int32) int32
//go:linkname Fn6314 github.com/goccy/linuxwasm2go/p130.Fn6314
func Fn6314(*base.Module, int64, int64, int32, int32) int64
//go:linkname Fn6329 github.com/goccy/linuxwasm2go/p123.Fn6329
func Fn6329(*base.Module, int64, int64, int32, int32, int32, int64, int64)
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p94.Fn6330
func Fn6330(*base.Module, int64, int32, int32, int32, int64, int64, int32)
//go:linkname Fn6333 github.com/goccy/linuxwasm2go/p111.Fn6333
func Fn6333(*base.Module, int64, int64, int32, int64, int32, int64, int64)
//go:linkname Fn6336 github.com/goccy/linuxwasm2go/p109.Fn6336
func Fn6336(*base.Module, int64, int64, int32, int32)
//go:linkname Fn6337 github.com/goccy/linuxwasm2go/p130.Fn6337
func Fn6337(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6338 github.com/goccy/linuxwasm2go/p127.Fn6338
func Fn6338(*base.Module, int64, int64, int32, int64, int64)
//go:linkname Fn6346 github.com/goccy/linuxwasm2go/p120.Fn6346
func Fn6346(*base.Module, int64, int32, int64) int32
//go:linkname Fn6352 github.com/goccy/linuxwasm2go/p64.Fn6352
func Fn6352(*base.Module, int64) int32
//go:linkname Fn6441 github.com/goccy/linuxwasm2go/p110.Fn6441
func Fn6441(*base.Module, int64, int64)
//go:linkname Fn6472 github.com/goccy/linuxwasm2go/p114.Fn6472
func Fn6472(*base.Module, int64, int32, int32, int32, int32, int32) int64
//go:linkname Fn6473 github.com/goccy/linuxwasm2go/p49.Fn6473
func Fn6473(*base.Module, int64, int64) int32
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p99.Fn6475
func Fn6475(*base.Module, int64) int32
//go:linkname Fn6476 github.com/goccy/linuxwasm2go/p103.Fn6476
func Fn6476(*base.Module, int64)
//go:linkname Fn6477 github.com/goccy/linuxwasm2go/p123.Fn6477
func Fn6477(*base.Module, int64, int32, int32) int32
//go:linkname Fn6478 github.com/goccy/linuxwasm2go/p129.Fn6478
func Fn6478(*base.Module, int64, int32, int32) int32
//go:linkname Fn6482 github.com/goccy/linuxwasm2go/p68.Fn6482
func Fn6482(*base.Module, int64, int64) int32
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p124.Fn6507
func Fn6507(*base.Module, int64, int32)
//go:linkname Fn7961 github.com/goccy/linuxwasm2go/p134.Fn7961
func Fn7961(*base.Module, int64, int64, int32, int32) int32
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p84.Fn8428
func Fn8428(*base.Module, int64, int64, int64, int32, int32) int32
//go:linkname Fn8736 github.com/goccy/linuxwasm2go/p68.Fn8736
func Fn8736(*base.Module, int64, int64, int64) int64
//go:linkname Fn8737 github.com/goccy/linuxwasm2go/p103.Fn8737
func Fn8737(*base.Module, int64, int32) int64
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p123.Fn8740
func Fn8740(*base.Module, int64, int32) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p122.Fn8760
func Fn8760(*base.Module, int64, int32)
//go:linkname Fn8765 github.com/goccy/linuxwasm2go/p132.Fn8765
func Fn8765(*base.Module, int64, int32) int32
//go:linkname Fn8767 github.com/goccy/linuxwasm2go/p136.Fn8767
func Fn8767(*base.Module, int64, int64, int64) int64
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p137.Fn8771
func Fn8771(*base.Module, int64, int32) int32
//go:linkname Fn8772 github.com/goccy/linuxwasm2go/p134.Fn8772
func Fn8772(*base.Module, int64, int64) int32
//go:linkname Fn8809 github.com/goccy/linuxwasm2go/p107.Fn8809
func Fn8809(*base.Module, int32, int64, int64) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p122.Fn8896
func Fn8896(*base.Module, int64, int64, int32)
//go:linkname Fn8908 github.com/goccy/linuxwasm2go/p137.Fn8908
func Fn8908(*base.Module, int64, int32, int64, int32, int64, int32, int64) int32
//go:linkname Fn8910 github.com/goccy/linuxwasm2go/p128.Fn8910
func Fn8910(*base.Module, int64, int64, int64) int64
//go:linkname Fn8912 github.com/goccy/linuxwasm2go/p134.Fn8912
func Fn8912(*base.Module, int64, int64, int32)
//go:linkname Fn8918 github.com/goccy/linuxwasm2go/p121.Fn8918
func Fn8918(*base.Module, int64, int32) int32
//go:linkname Fn11965 github.com/goccy/linuxwasm2go/p138.Fn11965
func Fn11965(*base.Module, int64)
//go:linkname Fn11969 github.com/goccy/linuxwasm2go/p79.Fn11969
func Fn11969(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn11970 github.com/goccy/linuxwasm2go/p128.Fn11970
func Fn11970(*base.Module, int64)
//go:linkname Fn11972 github.com/goccy/linuxwasm2go/p108.Fn11972
func Fn11972(*base.Module, int64)
//go:linkname Fn11975 github.com/goccy/linuxwasm2go/p131.Fn11975
func Fn11975(*base.Module, int64)
//go:linkname Fn11989 github.com/goccy/linuxwasm2go/p136.Fn11989
func Fn11989(*base.Module, int64)
//go:linkname Fn12006 github.com/goccy/linuxwasm2go/p132.Fn12006
func Fn12006(*base.Module, int64)
//go:linkname Fn12009 github.com/goccy/linuxwasm2go/p135.Fn12009
func Fn12009(*base.Module, int64, int32, int32) int32
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p135.Fn12018
func Fn12018(*base.Module, int64, int64, int64)
//go:linkname Fn12025 github.com/goccy/linuxwasm2go/p132.Fn12025
func Fn12025(*base.Module, int64)
//go:linkname Fn12051 github.com/goccy/linuxwasm2go/p88.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int64
//go:linkname Fn12055 github.com/goccy/linuxwasm2go/p101.Fn12055
func Fn12055(*base.Module, int64, int64)
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p99.Fn12056
func Fn12056(*base.Module, int64, int32, int64, int32) int32
//go:linkname Fn12057 github.com/goccy/linuxwasm2go/p135.Fn12057
func Fn12057(*base.Module, int64)
//go:linkname Fn12058 github.com/goccy/linuxwasm2go/p124.Fn12058
func Fn12058(*base.Module, int64, int32, int64)
//go:linkname Fn12060 github.com/goccy/linuxwasm2go/p129.Fn12060
func Fn12060(*base.Module, int64) int32
//go:linkname Fn12061 github.com/goccy/linuxwasm2go/p127.Fn12061
func Fn12061(*base.Module, int64)
//go:linkname Fn12064 github.com/goccy/linuxwasm2go/p130.Fn12064
func Fn12064(*base.Module, int64)
//go:linkname Fn12065 github.com/goccy/linuxwasm2go/p100.Fn12065
func Fn12065(*base.Module, int64, int32)
//go:linkname Fn12073 github.com/goccy/linuxwasm2go/p72.Fn12073
func Fn12073(*base.Module, int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p110.Fn12074
func Fn12074(*base.Module, int64, int64) int64
//go:linkname Fn12078 github.com/goccy/linuxwasm2go/p73.Fn12078
func Fn12078(*base.Module, int64, int32) int32
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p71.Fn12079
func Fn12079(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12081 github.com/goccy/linuxwasm2go/p67.Fn12081
func Fn12081(*base.Module, int64, int32) int64
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p60.Fn12082
func Fn12082(*base.Module, int64, int32) int32
//go:linkname Fn12093 github.com/goccy/linuxwasm2go/p92.Fn12093
func Fn12093(*base.Module, int64, int32, int32, int32) int32
//go:linkname Fn12111 github.com/goccy/linuxwasm2go/p73.Fn12111
func Fn12111(*base.Module, int64, int64, int32)
//go:linkname Fn12112 github.com/goccy/linuxwasm2go/p63.Fn12112
func Fn12112(*base.Module, int64, int64, int32) int32
//go:linkname Fn12129 github.com/goccy/linuxwasm2go/p70.Fn12129
func Fn12129(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn12134 github.com/goccy/linuxwasm2go/p86.Fn12134
func Fn12134(*base.Module, int64, int64, int32, int64, int32) int64
//go:linkname Fn12146 github.com/goccy/linuxwasm2go/p100.Fn12146
func Fn12146(*base.Module, int64, int32, int64, int32, int32, int64, int64) int32
//go:linkname Fn12158 github.com/goccy/linuxwasm2go/p78.Fn12158
func Fn12158(*base.Module, int64, int32, int32, int32, int64) int32
//go:linkname Fn12159 github.com/goccy/linuxwasm2go/p129.Fn12159
func Fn12159(*base.Module, int64, int64)
//go:linkname Fn12160 github.com/goccy/linuxwasm2go/p129.Fn12160
func Fn12160(*base.Module, int64, int64)
//go:linkname Fn12418 github.com/goccy/linuxwasm2go/p116.Fn12418
func Fn12418(*base.Module, int64)
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p111.Fn13200
func Fn13200(*base.Module, int64, int32, int64)
//go:linkname Fn13205 github.com/goccy/linuxwasm2go/p118.Fn13205
func Fn13205(*base.Module, int64, int32, int64) int32
//go:linkname Fn13210 github.com/goccy/linuxwasm2go/p136.Fn13210
func Fn13210(*base.Module, int64)
//go:linkname Fn13457 github.com/goccy/linuxwasm2go/p94.Fn13457
func Fn13457(*base.Module, int64)
//go:linkname Fn13506 github.com/goccy/linuxwasm2go/p77.Fn13506
func Fn13506(*base.Module, int64, int64, int64, int64, int32, int32, int64) int32
//go:linkname Fn13509 github.com/goccy/linuxwasm2go/p98.Fn13509
func Fn13509(*base.Module, int64, int32) int64
//go:linkname Fn13510 github.com/goccy/linuxwasm2go/p117.Fn13510
func Fn13510(*base.Module, int64, int64, int64) int32
//go:linkname Fn14109 github.com/goccy/linuxwasm2go/p131.Fn14109
func Fn14109(*base.Module, int64)
//go:linkname Fn14118 github.com/goccy/linuxwasm2go/p124.Fn14118
func Fn14118(*base.Module, int64, int32)
//go:linkname Fn14136 github.com/goccy/linuxwasm2go/p46.Fn14136
func Fn14136(*base.Module, int64, int64, int64, int32, int64, int64) int32
//go:linkname Fn14144 github.com/goccy/linuxwasm2go/p57.Fn14144
func Fn14144(*base.Module, int64, int64)
//go:linkname Fn14167 github.com/goccy/linuxwasm2go/p99.Fn14167
func Fn14167(*base.Module, int64)
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p115.Fn14181
func Fn14181(*base.Module, int64)
//go:linkname Fn14219 github.com/goccy/linuxwasm2go/p137.Fn14219
func Fn14219(*base.Module, int64)
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p110.Fn14226
func Fn14226(*base.Module, int64) int32
//go:linkname Fn14228 github.com/goccy/linuxwasm2go/p137.Fn14228
func Fn14228(*base.Module, int64)
//go:linkname Fn14242 github.com/goccy/linuxwasm2go/p119.Fn14242
func Fn14242(*base.Module, int64, int32, int64)
//go:linkname Fn14244 github.com/goccy/linuxwasm2go/p101.Fn14244
func Fn14244(*base.Module, int64, int64, int64)
//go:linkname Fn14246 github.com/goccy/linuxwasm2go/p40.Fn14246
func Fn14246(*base.Module, int64, int64, int32, int32, int32) int32
//go:linkname Fn14249 github.com/goccy/linuxwasm2go/p81.Fn14249
func Fn14249(*base.Module, int64) int32
//go:linkname Fn14667 github.com/goccy/linuxwasm2go/p93.Fn14667
func Fn14667(*base.Module, int64, int64)
//go:linkname Fn16153 github.com/goccy/linuxwasm2go/p121.Fn16153
func Fn16153(*base.Module, int64)
//go:linkname Fn16154 github.com/goccy/linuxwasm2go/p97.Fn16154
func Fn16154(*base.Module, int64, int64) int32
//go:linkname Fn16155 github.com/goccy/linuxwasm2go/p95.Fn16155
func Fn16155(*base.Module, int64, int64, int64, int32, int32) int64
//go:linkname Fn16160 github.com/goccy/linuxwasm2go/p136.Fn16160
func Fn16160(*base.Module, int64) int64
//go:linkname Fn16161 github.com/goccy/linuxwasm2go/p134.Fn16161
func Fn16161(*base.Module, int64)
//go:linkname Fn16196 github.com/goccy/linuxwasm2go/p137.Fn16196
func Fn16196(*base.Module, int64, int64) int32
//go:linkname Fn16201 github.com/goccy/linuxwasm2go/p116.Fn16201
func Fn16201(*base.Module, int64)
//go:linkname Fn16205 github.com/goccy/linuxwasm2go/p73.Fn16205
func Fn16205(*base.Module, int64, int64) int32
//go:linkname Fn16220 github.com/goccy/linuxwasm2go/p84.Fn16220
func Fn16220(*base.Module, int64, int64, int32, int64, int32, int32, int32, int32) int64
//go:linkname Fn16370 github.com/goccy/linuxwasm2go/p99.Fn16370
func Fn16370(*base.Module, int64, int64) int32
//go:linkname Fn16372 github.com/goccy/linuxwasm2go/p102.Fn16372
func Fn16372(*base.Module, int64, int64)
//go:linkname Fn16373 github.com/goccy/linuxwasm2go/p69.Fn16373
func Fn16373(*base.Module, int64, int64)
//go:linkname Fn16376 github.com/goccy/linuxwasm2go/p133.Fn16376
func Fn16376(*base.Module, int64) int64
//go:linkname Fn16396 github.com/goccy/linuxwasm2go/p137.Fn16396
func Fn16396(*base.Module, int64) int64
//go:linkname Fn16397 github.com/goccy/linuxwasm2go/p136.Fn16397
func Fn16397(*base.Module, int64, int64) int32
//go:linkname Fn16406 github.com/goccy/linuxwasm2go/p66.Fn16406
func Fn16406(*base.Module, int64, int64, int64) int32
//go:linkname Fn16426 github.com/goccy/linuxwasm2go/p7.Fn16426
func Fn16426(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16433 github.com/goccy/linuxwasm2go/p136.Fn16433
func Fn16433(*base.Module, int64, int64, int64, int64) int32
//go:linkname Fn16505 github.com/goccy/linuxwasm2go/p87.Fn16505
func Fn16505(*base.Module, int64, int32, int32) int64
//go:linkname Fn17670 github.com/goccy/linuxwasm2go/p138.Fn17670
func Fn17670(*base.Module, int64, int64, int64)
