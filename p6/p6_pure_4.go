//go:build !arm64 && (!amd64 || !amd64.v2)

package p6

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p5"
	"unsafe"
)

func Fn15797(m *base.Module, l0 int64, l1 int64) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v12 int32
		_ = v12
		var v13 int32
		_ = v13
		var v15 int32
		_ = v15
		var v16 int32
		_ = v16
		var v17 int32
		_ = v17
		var v18 int32
		_ = v18
		var v19 int32
		_ = v19
		var v20 int32
		_ = v20
		var v23 int64
		_ = v23
		var v24 int32
		_ = v24
		var v36 int32
		_ = v36
		var v37 int32
		_ = v37
		var v38 int32
		_ = v38
		var v42 int32
		_ = v42
		var v46 int64
		_ = v46
		var v49 int64
		_ = v49
		var v51 int32
		_ = v51
		var v53 int64
		_ = v53
		var v55 int64
		_ = v55
		var v59 int64
		_ = v59
		var v61 int32
		_ = v61
		var v63 int64
		_ = v63
		var v65 int64
		_ = v65
		var v67 int64
		_ = v67
		var v69 int32
		_ = v69
		var v71 int64
		_ = v71
		var v73 int32
		_ = v73
		var v76 int64
		_ = v76
		var v78 int32
		_ = v78
		var v80 int64
		_ = v80
		var v82 int64
		_ = v82
		var v84 int64
		_ = v84
		var v89 int64
		_ = v89
		var v92 int64
		_ = v92
		var v95 int64
		_ = v95
		var v97 int64
		_ = v97
		var v101 int64
		_ = v101
		var v104 int64
		_ = v104
		var v106 int64
		_ = v106
		var v113 int64
		_ = v113
		var v114 int64
		_ = v114
		var v116 int32
		_ = v116
		var v118 int64
		_ = v118
		var v119 int64
		_ = v119
		var v121 int32
		_ = v121
		var v126 int64
		_ = v126
		var v129 int32
		_ = v129
		var v131 int64
		_ = v131
		var v133 int64
		_ = v133
		var v138 int32
		_ = v138
		var v139 int64
		_ = v139
		var v142 int64
		_ = v142
		var v145 int64
		_ = v145
		var v147 int64
		_ = v147
		var v150 int64
		_ = v150
		var v151 int32
		_ = v151
		var v154 int64
		_ = v154
		var v155 int32
		_ = v155
		var v160 int64
		_ = v160
		var v162 int32
		_ = v162
		var v164 int64
		_ = v164
		var v166 int64
		_ = v166
		var v168 int32
		_ = v168
		var v170 int64
		_ = v170
		var v175 int64
		_ = v175
		var v178 int32
		_ = v178
		var v180 int64
		_ = v180
		var v182 int64
		_ = v182
		var v186 int32
		_ = v186
		var v187 int64
		_ = v187
		var v190 int64
		_ = v190
		var v193 int64
		_ = v193
		var v199 int32
		_ = v199
		var v207 int64
		_ = v207
		var v214 int64
		_ = v214
		var v215 int32
		_ = v215
		var v227 int32
		_ = v227
		var v235 int32
		_ = v235
		var v236 int32
		_ = v236
		var v239 int64
		_ = v239
		var v242 int64
		_ = v242
		var v244 int32
		_ = v244
		var v246 int64
		_ = v246
		var v248 int64
		_ = v248
		var v252 int64
		_ = v252
		var v254 int32
		_ = v254
		var v256 int64
		_ = v256
		var v258 int64
		_ = v258
		var v260 int64
		_ = v260
		var v263 int64
		_ = v263
		var v265 int32
		_ = v265
		var v267 int64
		_ = v267
		var v269 int64
		_ = v269
		var v273 int64
		_ = v273
		var v275 int32
		_ = v275
		var v277 int64
		_ = v277
		var v279 int64
		_ = v279
		var v281 int64
		_ = v281
		var v283 int32
		_ = v283
		var v285 int64
		_ = v285
		var v287 int32
		_ = v287
		var v290 int64
		_ = v290
		var v292 int32
		_ = v292
		var v294 int64
		_ = v294
		var v296 int64
		_ = v296
		var v298 int64
		_ = v298
		var v301 int64
		_ = v301
		var v303 int32
		_ = v303
		var v305 int64
		_ = v305
		var v307 int64
		_ = v307
		var v311 int64
		_ = v311
		var v313 int32
		_ = v313
		var v315 int64
		_ = v315
		var v317 int32
		_ = v317
		var v319 int64
		_ = v319
		var v321 int64
		_ = v321
		var v325 int64
		_ = v325
		var v327 int32
		_ = v327
		var v329 int64
		_ = v329
		var v331 int64
		_ = v331
		var v335 int64
		_ = v335
		var v340 int32
		_ = v340
		var v342 int64
		_ = v342
		var v344 int64
		_ = v344
		var v348 int64
		_ = v348
		var v353 int32
		_ = v353
		var v355 int64
		_ = v355
		var v357 int64
		_ = v357
		var v359 int64
		_ = v359
		var v361 int32
		_ = v361
		var v363 int64
		_ = v363
		var v365 int32
		_ = v365
		var v368 int64
		_ = v368
		var v370 int32
		_ = v370
		var v372 int64
		_ = v372
		var v374 int64
		_ = v374
		var v376 int64
		_ = v376
		var v379 int64
		_ = v379
		var v381 int32
		_ = v381
		var v383 int64
		_ = v383
		var v385 int64
		_ = v385
		var v389 int64
		_ = v389
		var v391 int32
		_ = v391
		var v393 int64
		_ = v393
		var v395 int64
		_ = v395
		var v399 int64
		_ = v399
		var v404 int32
		_ = v404
		var v406 int64
		_ = v406
		var v408 int64
		_ = v408
		var v412 int64
		_ = v412
		var v417 int32
		_ = v417
		var v419 int64
		_ = v419
		var v421 int64
		_ = v421
		var v423 int32
		_ = v423
		var v425 int64
		_ = v425
		var v427 int32
		_ = v427
		var v429 int64
		_ = v429
		var v433 int32
		_ = v433
		var v434 int32
		_ = v434
		var v439 int64
		_ = v439
		var v441 int32
		_ = v441
		var v443 int64
		_ = v443
		var v445 int64
		_ = v445
		var v447 int32
		_ = v447
		var v449 int64
		_ = v449
		var v457 int64
		_ = v457
		var v458 int64
		_ = v458
		var v459 int32
		_ = v459
		var v463 int64
		_ = v463
		var v466 int32
		_ = v466
		var v468 int64
		_ = v468
		var v470 int64
		_ = v470
		var v472 int32
		_ = v472
		var v474 int64
		_ = v474
		var v478 int64
		_ = v478
		var v479 int32
		_ = v479
		var v484 int64
		_ = v484
		var v486 int32
		_ = v486
		var v490 int64
		_ = v490
		var v493 int64
		_ = v493
		var v495 int64
		_ = v495
		var v499 int64
		_ = v499
		var v503 int32
		_ = v503
		var v507 int64
		_ = v507
		var v513 int64
		_ = v513
		var v515 int32
		_ = v515
		var v517 int64
		_ = v517
		var v519 int64
		_ = v519
		var v523 int64
		_ = v523
		var v525 int32
		_ = v525
		var v527 int64
		_ = v527
		var v529 int32
		_ = v529
		var v531 int64
		_ = v531
		var v533 int64
		_ = v533
		var v535 int64
		_ = v535
		var v537 int32
		_ = v537
		var v540 int32
		_ = v540
		var v544 int64
		_ = v544
		var v546 int32
		_ = v546
		var v548 int64
		_ = v548
		var v550 int64
		_ = v550
		var v552 int64
		_ = v552
		var v554 int32
		_ = v554
		var v557 int64
		_ = v557
		var v559 int32
		_ = v559
		var v561 int64
		_ = v561
		var v563 int64
		_ = v563
		var v567 int64
		_ = v567
		var v569 int32
		_ = v569
		var v571 int64
		_ = v571
		var v573 int64
		_ = v573
		var v577 int64
		_ = v577
		var v582 int32
		_ = v582
		var v584 int64
		_ = v584
		var v586 int64
		_ = v586
		var v590 int32
		_ = v590
		var v591 int64
		_ = v591
		var v593 int32
		_ = v593
		var v595 int64
		_ = v595
		var v600 int32
		_ = v600
		var v602 int64
		_ = v602
		var v604 int64
		_ = v604
		var v606 int32
		_ = v606
		var v607 int64
		_ = v607
		var v611 int32
		_ = v611
		var v612 int32
		_ = v612
		var v617 int32
		_ = v617
		var v619 int64
		_ = v619
		var v621 int32
		_ = v621
		var v623 int64
		_ = v623
		var v625 int64
		_ = v625
		var v627 int64
		_ = v627
		var v635 int64
		_ = v635
		var v636 int64
		_ = v636
		var v637 int32
		_ = v637
		var v641 int32
		_ = v641
		var v643 int64
		_ = v643
		var v646 int32
		_ = v646
		var v648 int64
		_ = v648
		var v650 int64
		_ = v650
		var v652 int64
		_ = v652
		var v656 int64
		_ = v656
		var v657 int32
		_ = v657
		var v660 int64
		_ = v660
		var v662 int32
		_ = v662
		var v672 int32
		_ = v672
		var v674 int64
		_ = v674
		var v677 int64
		_ = v677
		var v681 int64
		_ = v681
		var v683 int32
		_ = v683
		var v685 int64
		_ = v685
		var v690 int32
		_ = v690
		var v691 int32
		_ = v691
		var v696 int64
		_ = v696
		var v698 int32
		_ = v698
		var v700 int64
		_ = v700
		var v702 int64
		_ = v702
		var v704 int32
		_ = v704
		var v706 int64
		_ = v706
		var v713 int64
		_ = v713
		var v716 int32
		_ = v716
		var v718 int64
		_ = v718
		var v720 int64
		_ = v720
		var v724 int64
		_ = v724
		var v725 int32
		_ = v725
		var v728 int64
		_ = v728
		var v731 int64
		_ = v731
		var v737 int32
		_ = v737
		var v748 int64
		_ = v748
		var v751 int32
		_ = v751
		var v756 int32
		_ = v756
		var v757 int32
		_ = v757
		var v758 int32
		_ = v758
		var v759 int32
		_ = v759
		var v763 int64
		_ = v763
		var v766 int64
		_ = v766
		var v768 int32
		_ = v768
		var v770 int64
		_ = v770
		var v772 int64
		_ = v772
		var v776 int64
		_ = v776
		var v778 int32
		_ = v778
		var v780 int64
		_ = v780
		var v782 int64
		_ = v782
		var v784 int64
		_ = v784
		var v786 int32
		_ = v786
		var v788 int64
		_ = v788
		var v790 int32
		_ = v790
		var v793 int64
		_ = v793
		var v795 int32
		_ = v795
		var v797 int64
		_ = v797
		var v799 int64
		_ = v799
		var v801 int64
		_ = v801
		var v806 int64
		_ = v806
		var v809 int64
		_ = v809
		var v812 int64
		_ = v812
		var v814 int64
		_ = v814
		var v818 int64
		_ = v818
		var v821 int64
		_ = v821
		var v823 int64
		_ = v823
		var v830 int64
		_ = v830
		var v831 int64
		_ = v831
		var v833 int32
		_ = v833
		var v835 int64
		_ = v835
		var v836 int64
		_ = v836
		var v838 int32
		_ = v838
		var v843 int64
		_ = v843
		var v846 int32
		_ = v846
		var v848 int64
		_ = v848
		var v850 int64
		_ = v850
		var v855 int32
		_ = v855
		var v856 int64
		_ = v856
		var v859 int64
		_ = v859
		var v862 int64
		_ = v862
		var v864 int64
		_ = v864
		var v867 int64
		_ = v867
		var v868 int32
		_ = v868
		var v871 int64
		_ = v871
		var v872 int32
		_ = v872
		var v877 int64
		_ = v877
		var v879 int32
		_ = v879
		var v881 int64
		_ = v881
		var v883 int64
		_ = v883
		var v885 int32
		_ = v885
		var v887 int64
		_ = v887
		var v907 int64
		_ = v907
		var v910 int64
		_ = v910
		var v916 int32
		_ = v916
		var v920 int32
		_ = v920
		var v925 int32
		_ = v925
		var v926 int32
		_ = v926
		var v927 int32
		_ = v927
		var v928 int32
		_ = v928
		var v932 int64
		_ = v932
		var v935 int64
		_ = v935
		var v937 int32
		_ = v937
		var v939 int64
		_ = v939
		var v941 int64
		_ = v941
		var v945 int64
		_ = v945
		var v947 int32
		_ = v947
		var v949 int64
		_ = v949
		var v951 int64
		_ = v951
		var v953 int64
		_ = v953
		var v955 int32
		_ = v955
		var v957 int64
		_ = v957
		var v959 int32
		_ = v959
		var v962 int64
		_ = v962
		var v964 int32
		_ = v964
		var v966 int64
		_ = v966
		var v968 int64
		_ = v968
		var v970 int64
		_ = v970
		var v975 int64
		_ = v975
		var v978 int64
		_ = v978
		var v981 int64
		_ = v981
		var v983 int64
		_ = v983
		var v987 int64
		_ = v987
		var v990 int64
		_ = v990
		var v992 int64
		_ = v992
		var v999 int64
		_ = v999
		var v1000 int64
		_ = v1000
		var v1002 int32
		_ = v1002
		var v1004 int64
		_ = v1004
		var v1005 int64
		_ = v1005
		var v1007 int32
		_ = v1007
		var v1012 int64
		_ = v1012
		var v1015 int32
		_ = v1015
		var v1017 int64
		_ = v1017
		var v1019 int64
		_ = v1019
		var v1024 int32
		_ = v1024
		var v1025 int64
		_ = v1025
		var v1028 int64
		_ = v1028
		var v1031 int64
		_ = v1031
		var v1033 int64
		_ = v1033
		var v1036 int64
		_ = v1036
		var v1037 int32
		_ = v1037
		var v1040 int64
		_ = v1040
		var v1041 int32
		_ = v1041
		var v1046 int64
		_ = v1046
		var v1048 int32
		_ = v1048
		var v1050 int64
		_ = v1050
		var v1052 int64
		_ = v1052
		var v1054 int32
		_ = v1054
		var v1056 int64
		_ = v1056
		var v1076 int64
		_ = v1076
		var v1079 int64
		_ = v1079
		var v1085 int32
		_ = v1085
		if base.GuardedLinearMemory {
			if uint64(l1) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l1) > memSize-8 {
				goto trapMem
			}
		}
		v12 = *(*int32)(unsafe.Add(mBase, uint64(l1)+4))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 4 || uint64(l1) > memSize-4 {
				goto trapMem
			}
		}
		v13 = *(*int32)(unsafe.Add(mBase, uint64(l1)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 20 || uint64(l1) > memSize-20 {
				goto trapMem
			}
		}
		v15 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+19)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 19 || uint64(l1) > memSize-19 {
				goto trapMem
			}
		}
		v16 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+18)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 18 || uint64(l1) > memSize-18 {
				goto trapMem
			}
		}
		v17 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+17)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 17 || uint64(l1) > memSize-17 {
				goto trapMem
			}
		}
		v18 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+16)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l1) > memSize-16 {
				goto trapMem
			}
		}
		v19 = *(*int32)(unsafe.Add(mBase, uint64(l1)+12))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 12 || uint64(l1) > memSize-12 {
				goto trapMem
			}
		}
		v20 = *(*int32)(unsafe.Add(mBase, uint64(l1)+8))
		v23 = int64(0)
		v24 = int32(0)
		for {
			__steps--
			if __steps < 0 {
				__steps = base.StepsOut(m, __steps)
			}
			if int32(base.Ui32(v12|v13)>>(uint(v24)%32))&int32(1) != 0 {
				v36 = int32(41)
				v37 = int32(3)
				v38 = base.I32_wrap_i64(v23)
				v42 = (v38 + int32(37)) & int32(255)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v46 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if base.Ui64(int64(32767)) < base.Ui64(v46) {
					v67 = v46
					v69 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v69)
					v71 = v67
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v49 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v51 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v49+v46) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v49+v46) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v49+v46))) = uint8(v51)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v53 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v55 = v53 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v55
					if base.Ui64(int64(32766)) < base.Ui64(v53) {
						v67 = v55
						v69 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v69)
						v71 = v67
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v59 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v61 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v59+v55) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v59+v55) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v59+v55))) = uint8(v61)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v63 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v65 = v63 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v65
						v71 = v65
					}
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
						goto trapMem
					}
				}
				v73 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
				if v73 != 0 {
					if base.Ui64(int64(32767)) < base.Ui64(v71) {
						v113 = v71
						v114 = base.I64_extend_i32_u(v38) & int64(255) << (uint(int64(3)) % 64)
						v116 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v116)
						v118 = v113
						v119 = v114
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v76 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v78 = int32(167)
						if base.GuardedLinearMemory {
							if uint64(v76+v71) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v76+v71) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v76+v71))) = uint8(v78)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v80 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v82 = v80 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v82
						v84 = v82
						v89 = base.I64_extend_i32_u(v38) & int64(255) << (uint(int64(3)) % 64)
						if base.Ui64(int64(32767)) < base.Ui64(v84) {
							v113 = v84
							v114 = v89
							v116 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v116)
							v118 = v113
							v119 = v114
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v92 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v92+v84) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v92+v84) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v92+v84))) = uint8(v36)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v95 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v97 = v95 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v97
							if base.Ui64(int64(32766)) < base.Ui64(v95) {
								v113 = v97
								v114 = v89
								v116 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v116)
								v118 = v113
								v119 = v114
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v101 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v101+v97) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v101+v97) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v101+v97))) = uint8(v37)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v104 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v106 = v104 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v106
								v118 = v106
								v119 = v89
							}
						}
					}
				} else {
					v84 = v71
					v89 = base.I64_extend_i32_u(v38) & int64(255) << (uint(int64(3)) % 64)
					if base.Ui64(int64(32767)) < base.Ui64(v84) {
						v113 = v84
						v114 = v89
						v116 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v116)
						v118 = v113
						v119 = v114
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v92 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v92+v84) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v92+v84) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v92+v84))) = uint8(v36)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v95 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v97 = v95 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v97
						if base.Ui64(int64(32766)) < base.Ui64(v95) {
							v113 = v97
							v114 = v89
							v116 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v116)
							v118 = v113
							v119 = v114
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v101 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v101+v97) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v101+v97) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v101+v97))) = uint8(v37)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v104 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v106 = v104 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v106
							v118 = v106
							v119 = v89
						}
					}
				}
				v121 = base.I32_wrap_i64(v119)
				if base.Ui64(int64(128)) <= base.Ui64(v119) {
					if base.Ui64(int64(32767)) < base.Ui64(v118) {
						v150 = v118
						v151 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v151)
						v154 = v150
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v126 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v129 = v121 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v126+v118) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v126+v118) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v126+v118))) = uint8(v129)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v131 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v133 = v131 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v133
						v138 = base.I32_wrap_i64(int64(base.Ui64(v119) >> (uint(int64(7)) % 64)))
						v139 = v133
						if base.Ui64(int64(32767)) < base.Ui64(v139) {
							v150 = v139
							v151 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v151)
							v154 = v150
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v142 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v142+v139) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142+v139) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v142+v139))) = uint8(v138)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v145 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v147 = v145 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v147
							v154 = v147
						}
					}
				} else {
					v138 = v121
					v139 = v118
					if base.Ui64(int64(32767)) < base.Ui64(v139) {
						v150 = v139
						v151 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v151)
						v154 = v150
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v142 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v142+v139) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142+v139) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v142+v139))) = uint8(v138)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v145 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v147 = v145 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v147
						v154 = v147
					}
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				v155 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
				if base.Ui32(v155) < base.Ui32(v42) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v42
				} else {
				}
				if base.Ui64(v154) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v160 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v162 = int32(33)
					if base.GuardedLinearMemory {
						if uint64(v160+v154) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v160+v154) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v160+v154))) = uint8(v162)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v164 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v166 = v164 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v166
					v170 = v166
				} else {
					v168 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v168)
					v170 = v154
				}
				if base.Ui32(int32(128)) <= base.Ui32(v42) {
					if base.Ui64(int64(32768)) <= base.Ui64(v170) {
						v199 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v199)
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v175 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v178 = v42 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v175+v170) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v175+v170) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v175+v170))) = uint8(v178)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v180 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v182 = v180 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v182
						v186 = int32(base.Ui32(v42) >> (uint(int32(7)) % 32))
						v187 = v182
						if base.Ui64(int64(32767)) < base.Ui64(v187) {
							v199 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v199)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v190 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v190+v187) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v190+v187) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v190+v187))) = uint8(v186)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v193 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v193 + int64(1)
						}
					}
				} else {
					v186 = v42
					v187 = v170
					if base.Ui64(int64(32767)) < base.Ui64(v187) {
						v199 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v199)
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v190 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v190+v187) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v190+v187) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v190+v187))) = uint8(v186)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v193 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v193 + int64(1)
					}
				}
			} else {
			}
			v207 = v23 + int64(1)
			if v207 != int64(32) {
				v23 = v207
				v24 = v24 + int32(1)
				continue
			} else {
				break
			}
			break
		}
		v214 = int64(0)
		v215 = int32(0)
		for {
			__steps--
			if __steps < 0 {
				__steps = base.StepsOut(m, __steps)
			}
			if int32(base.Ui32(v19|v20)>>(uint(v215)%32))&int32(1) != 0 {
				v227 = base.I32_wrap_i64(v214)
				v235 = v227<<(uint(int32(1))%32) + int32(36)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 141 || uint64(l0) > memSize-141 {
						goto trapMem
					}
				}
				v236 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+140)))
				if v236 == int32(0) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v239 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if base.Ui64(int64(32768)) <= base.Ui64(v239) {
						v359 = v239
						v361 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v361)
						v363 = v359
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v242 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v244 = int32(32)
						if base.GuardedLinearMemory {
							if uint64(v242+v239) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v242+v239) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v242+v239))) = uint8(v244)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v246 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v248 = v246 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v248
						if base.Ui64(int64(32766)) < base.Ui64(v246) {
							v359 = v248
							v361 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v361)
							v363 = v359
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v252 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v254 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v252+v248) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v252+v248) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v252+v248))) = uint8(v254)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v256 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v258 = v256 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v258
							v363 = v258
						}
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
							goto trapMem
						}
					}
					v365 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
					if v365 != 0 {
						if base.Ui64(int64(32767)) < base.Ui64(v363) {
							v423 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v423)
							v425 = v363
							v427 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v427)
							v429 = v425
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v368 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v370 = int32(167)
							if base.GuardedLinearMemory {
								if uint64(v368+v363) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v368+v363) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v368+v363))) = uint8(v370)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v372 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v374 = v372 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v374
							v376 = v374
							if base.Ui64(int64(32767)) < base.Ui64(v376) {
								v425 = v376
								v427 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v427)
								v429 = v425
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v379 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v381 = int32(41)
								if base.GuardedLinearMemory {
									if uint64(v379+v376) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v379+v376) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v379+v376))) = uint8(v381)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v383 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v385 = v383 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v385
								if base.Ui64(int64(32766)) < base.Ui64(v383) {
									v425 = v385
									v427 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v427)
									v429 = v425
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v389 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v391 = int32(3)
									if base.GuardedLinearMemory {
										if uint64(v389+v385) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389+v385) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v389+v385))) = uint8(v391)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v393 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v395 = v393 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v395
									if base.Ui64(int64(32766)) < base.Ui64(v393) {
										v425 = v395
										v427 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v427)
										v429 = v425
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v399 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v404 = v235<<(uint(int32(3))%32) | int32(128)
										if base.GuardedLinearMemory {
											if uint64(v399+v395) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v399+v395) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v399+v395))) = uint8(v404)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v406 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v408 = v406 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v408
										if base.Ui64(int64(32766)) < base.Ui64(v406) {
											v425 = v408
											v427 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v427)
											v429 = v425
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v412 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v417 = int32(base.Ui32(v235&int32(240)) >> (uint(int32(4)) % 32))
											if base.GuardedLinearMemory {
												if uint64(v412+v408) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v412+v408) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v412+v408))) = uint8(v417)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v419 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v421 = v419 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v421
											v429 = v421
										}
									}
								}
							}
						}
					} else {
						v376 = v363
						if base.Ui64(int64(32767)) < base.Ui64(v376) {
							v425 = v376
							v427 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v427)
							v429 = v425
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v379 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v381 = int32(41)
							if base.GuardedLinearMemory {
								if uint64(v379+v376) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v379+v376) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v379+v376))) = uint8(v381)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v383 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v385 = v383 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v385
							if base.Ui64(int64(32766)) < base.Ui64(v383) {
								v425 = v385
								v427 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v427)
								v429 = v425
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v389 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v391 = int32(3)
								if base.GuardedLinearMemory {
									if uint64(v389+v385) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389+v385) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v389+v385))) = uint8(v391)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v393 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v395 = v393 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v395
								if base.Ui64(int64(32766)) < base.Ui64(v393) {
									v425 = v395
									v427 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v427)
									v429 = v425
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v399 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v404 = v235<<(uint(int32(3))%32) | int32(128)
									if base.GuardedLinearMemory {
										if uint64(v399+v395) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v399+v395) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v399+v395))) = uint8(v404)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v406 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v408 = v406 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v408
									if base.Ui64(int64(32766)) < base.Ui64(v406) {
										v425 = v408
										v427 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v427)
										v429 = v425
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v412 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v417 = int32(base.Ui32(v235&int32(240)) >> (uint(int32(4)) % 32))
										if base.GuardedLinearMemory {
											if uint64(v412+v408) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v412+v408) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v412+v408))) = uint8(v417)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v419 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v421 = v419 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v421
										v429 = v421
									}
								}
							}
						}
					}
					v433 = base.I32_extend8_s(v235) + int32(43)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					v434 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
					if base.Ui32(v434) < base.Ui32(v433) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v433
					} else {
					}
					if base.Ui64(v429) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v439 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v441 = int32(33)
						if base.GuardedLinearMemory {
							if uint64(v439+v429) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v439+v429) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v439+v429))) = uint8(v441)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v443 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v445 = v443 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v445
						v449 = v445
					} else {
						v447 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v447)
						v449 = v429
					}
					if base.Ui32(int32(128)) <= base.Ui32(v433) {
						if base.Ui64(int64(32767)) < base.Ui64(v449) {
							v499 = v449
							v503 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v503)
							v507 = v499
						} else {
							v457 = v449
							v458 = base.I64_extend_i32_u(v433)
							v459 = v433
							for {
								__steps--
								if __steps < 0 {
									__steps = base.StepsOut(m, __steps)
								}
								if base.Ui64(v457) <= base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v463 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v466 = v459 | int32(128)
									if base.GuardedLinearMemory {
										if uint64(v463+v457) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v463+v457) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v463+v457))) = uint8(v466)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v468 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v470 = v468 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v470
									v474 = v470
								} else {
									v472 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v472)
									v474 = v457
								}
								v478 = int64(base.Ui64(v458) >> (uint(int64(7)) % 64))
								v479 = base.I32_wrap_i64(v478)
								if base.B2i32(base.Ui64(v458) < base.Ui64(int64(16384))) == int32(0) {
									v457 = v474
									v458 = v478
									v459 = v479
									continue
								} else {
									break
								}
								break
							}
							v484 = v474
							v486 = v479
							if base.Ui64(int64(32767)) < base.Ui64(v484) {
								v499 = v484
								v503 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v503)
								v507 = v499
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v490 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v490+v484) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v490+v484) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v490+v484))) = uint8(v486)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v493 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v495 = v493 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v495
								v507 = v495
							}
						}
					} else {
						v484 = v449
						v486 = v433
						if base.Ui64(int64(32767)) < base.Ui64(v484) {
							v499 = v484
							v503 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v503)
							v507 = v499
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v490 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v490+v484) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v490+v484) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v490+v484))) = uint8(v486)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v493 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v495 = v493 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v495
							v507 = v495
						}
					}
					if base.Ui64(v507) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v513 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v515 = int32(32)
						if base.GuardedLinearMemory {
							if uint64(v513+v507) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v513+v507) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v513+v507))) = uint8(v515)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v517 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v519 = v517 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v519
						if base.Ui64(v517) < base.Ui64(int64(32767)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v527 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v529 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v527+v519) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v527+v519) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v527+v519))) = uint8(v529)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v531 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v533 = v531 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v533
							v535 = v533
						} else {
							v523 = v519
							v525 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v525)
							v535 = v523
						}
					} else {
						v523 = v507
						v525 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v525)
						v535 = v523
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
							goto trapMem
						}
					}
					v537 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
					if v537 != 0 {
						if base.Ui64(int64(32768)) <= base.Ui64(v535) {
							v540 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v540)
							v590 = v235 | int32(1)
							v591 = v535
							v593 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v593)
							v606 = v590
							v607 = v591
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v544 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v546 = int32(167)
							if base.GuardedLinearMemory {
								if uint64(v544+v535) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v544+v535) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v544+v535))) = uint8(v546)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v548 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v550 = v548 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v550
							v552 = v550
							v554 = v235 | int32(1)
							if base.Ui64(int64(32767)) < base.Ui64(v552) {
								v590 = v554
								v591 = v552
								v593 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v593)
								v606 = v590
								v607 = v591
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v557 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v559 = int32(41)
								if base.GuardedLinearMemory {
									if uint64(v557+v552) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v557+v552) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v557+v552))) = uint8(v559)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v561 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v563 = v561 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v563
								if base.Ui64(int64(32766)) < base.Ui64(v561) {
									v590 = v554
									v591 = v563
									v593 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v593)
									v606 = v590
									v607 = v591
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v567 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v569 = int32(3)
									if base.GuardedLinearMemory {
										if uint64(v567+v563) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v567+v563) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v567+v563))) = uint8(v569)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v571 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v573 = v571 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v573
									if base.Ui64(int64(32766)) < base.Ui64(v571) {
										v590 = v554
										v591 = v573
										v593 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v593)
										v606 = v590
										v607 = v591
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v577 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v582 = v554<<(uint(int32(3))%32) | int32(128)
										if base.GuardedLinearMemory {
											if uint64(v577+v573) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v577+v573) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v577+v573))) = uint8(v582)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v584 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v586 = v584 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v586
										if base.Ui64(v584) < base.Ui64(int64(32767)) {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v595 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v600 = int32(base.Ui32(v235&int32(240)) >> (uint(int32(4)) % 32))
											if base.GuardedLinearMemory {
												if uint64(v595+v586) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v595+v586) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v595+v586))) = uint8(v600)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v602 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v604 = v602 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v604
											v606 = v554
											v607 = v604
										} else {
											v590 = v554
											v591 = v586
											v593 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v593)
											v606 = v590
											v607 = v591
										}
									}
								}
							}
						}
					} else {
						v552 = v535
						v554 = v235 | int32(1)
						if base.Ui64(int64(32767)) < base.Ui64(v552) {
							v590 = v554
							v591 = v552
							v593 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v593)
							v606 = v590
							v607 = v591
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v557 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v559 = int32(41)
							if base.GuardedLinearMemory {
								if uint64(v557+v552) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v557+v552) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v557+v552))) = uint8(v559)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v561 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v563 = v561 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v563
							if base.Ui64(int64(32766)) < base.Ui64(v561) {
								v590 = v554
								v591 = v563
								v593 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v593)
								v606 = v590
								v607 = v591
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v567 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v569 = int32(3)
								if base.GuardedLinearMemory {
									if uint64(v567+v563) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v567+v563) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v567+v563))) = uint8(v569)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v571 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v573 = v571 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v573
								if base.Ui64(int64(32766)) < base.Ui64(v571) {
									v590 = v554
									v591 = v573
									v593 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v593)
									v606 = v590
									v607 = v591
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v577 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v582 = v554<<(uint(int32(3))%32) | int32(128)
									if base.GuardedLinearMemory {
										if uint64(v577+v573) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v577+v573) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v577+v573))) = uint8(v582)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v584 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v586 = v584 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v586
									if base.Ui64(v584) < base.Ui64(int64(32767)) {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v595 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v600 = int32(base.Ui32(v235&int32(240)) >> (uint(int32(4)) % 32))
										if base.GuardedLinearMemory {
											if uint64(v595+v586) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v595+v586) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v595+v586))) = uint8(v600)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v602 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v604 = v602 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v604
										v606 = v554
										v607 = v604
									} else {
										v590 = v554
										v591 = v586
										v593 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v593)
										v606 = v590
										v607 = v591
									}
								}
							}
						}
					}
					v611 = base.I32_extend8_s(v606) + int32(43)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					v612 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
					if base.Ui32(v612) < base.Ui32(v611) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v611
					} else {
					}
					if base.Ui64(int64(32768)) <= base.Ui64(v607) {
						v617 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v617)
						v627 = v607
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v619 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v621 = int32(33)
						if base.GuardedLinearMemory {
							if uint64(v619+v607) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v619+v607) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v619+v607))) = uint8(v621)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v623 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v625 = v623 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v625
						v627 = v625
					}
					if base.Ui32(int32(128)) <= base.Ui32(v611) {
						if base.Ui64(int64(32767)) < base.Ui64(v627) {
							v672 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v672)
						} else {
							v635 = v627
							v636 = base.I64_extend_i32_u(v611)
							v637 = v611
							for {
								__steps--
								if __steps < 0 {
									__steps = base.StepsOut(m, __steps)
								}
								if base.Ui64(int64(32768)) <= base.Ui64(v635) {
									v641 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v641)
									v652 = v635
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v643 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v646 = v637 | int32(128)
									if base.GuardedLinearMemory {
										if uint64(v643+v635) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v643+v635) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v643+v635))) = uint8(v646)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v648 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v650 = v648 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v650
									v652 = v650
								}
								v656 = int64(base.Ui64(v636) >> (uint(int64(7)) % 64))
								v657 = base.I32_wrap_i64(v656)
								if base.Ui64(int64(16383)) < base.Ui64(v636) {
									v635 = v652
									v636 = v656
									v637 = v657
									continue
								} else {
									break
								}
								break
							}
							v660 = v652
							v662 = v657
							if base.Ui64(v660) < base.Ui64(int64(32768)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v674 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v674+v660) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v674+v660) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v674+v660))) = uint8(v662)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v677 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v677 + int64(1)
							} else {
								v672 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v672)
							}
						}
					} else {
						v660 = v627
						v662 = v611
						if base.Ui64(v660) < base.Ui64(int64(32768)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v674 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v674+v660) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v674+v660) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v674+v660))) = uint8(v662)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v677 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v677 + int64(1)
						} else {
							v672 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v672)
						}
					}
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v260 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if base.Ui64(int64(32767)) < base.Ui64(v260) {
						v281 = v260
						v283 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v283)
						v285 = v281
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v263 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v265 = int32(32)
						if base.GuardedLinearMemory {
							if uint64(v263+v260) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v263+v260) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v263+v260))) = uint8(v265)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v267 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v269 = v267 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v269
						if base.Ui64(int64(32766)) < base.Ui64(v267) {
							v281 = v269
							v283 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v283)
							v285 = v281
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v273 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v275 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v273+v269) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v273+v269) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v273+v269))) = uint8(v275)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v277 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v279 = v277 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v279
							v285 = v279
						}
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
							goto trapMem
						}
					}
					v287 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
					if v287 != 0 {
						if base.Ui64(int64(32767)) < base.Ui64(v285) {
							v311 = v285
							v313 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v313)
							v681 = v311
							v683 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
							v685 = v681
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v290 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v292 = int32(167)
							if base.GuardedLinearMemory {
								if uint64(v290+v285) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v290+v285) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v290+v285))) = uint8(v292)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v294 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v296 = v294 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v296
							v298 = v296
							if base.Ui64(int64(32767)) < base.Ui64(v298) {
								v311 = v298
								v313 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v313)
								v681 = v311
								v683 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
								v685 = v681
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v301 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v303 = int32(253)
								if base.GuardedLinearMemory {
									if uint64(v301+v298) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v301+v298) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v301+v298))) = uint8(v303)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v305 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v307 = v305 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v307
								if base.Ui64(v305) < base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v315 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v317 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(v315+v307) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v315+v307) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v315+v307))) = uint8(v317)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v319 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v321 = v319 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v321
									if base.Ui64(int64(32766)) < base.Ui64(v319) {
										v681 = v321
										v683 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
										v685 = v681
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v325 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v327 = int32(3)
										if base.GuardedLinearMemory {
											if uint64(v325+v321) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v325+v321) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v325+v321))) = uint8(v327)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v329 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v331 = v329 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v331
										if base.Ui64(int64(32767)) <= base.Ui64(v329) {
											v681 = v331
											v683 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
											v685 = v681
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v335 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v340 = v235<<(uint(int32(3))%32) | int32(128)
											if base.GuardedLinearMemory {
												if uint64(v335+v331) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v335+v331) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v335+v331))) = uint8(v340)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v342 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v344 = v342 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v344
											if base.Ui64(int64(32767)) <= base.Ui64(v342) {
												v681 = v344
												v683 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
												v685 = v681
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v348 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v353 = int32(base.Ui32(v235&int32(240)) >> (uint(int32(4)) % 32))
												if base.GuardedLinearMemory {
													if uint64(v348+v344) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v348+v344) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v348+v344))) = uint8(v353)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v355 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v357 = v355 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v357
												v685 = v357
											}
										}
									}
								} else {
									v311 = v307
									v313 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v313)
									v681 = v311
									v683 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
									v685 = v681
								}
							}
						}
					} else {
						v298 = v285
						if base.Ui64(int64(32767)) < base.Ui64(v298) {
							v311 = v298
							v313 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v313)
							v681 = v311
							v683 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
							v685 = v681
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v301 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v303 = int32(253)
							if base.GuardedLinearMemory {
								if uint64(v301+v298) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v301+v298) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v301+v298))) = uint8(v303)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v305 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v307 = v305 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v307
							if base.Ui64(v305) < base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v315 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v317 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v315+v307) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v315+v307) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v315+v307))) = uint8(v317)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v319 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v321 = v319 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v321
								if base.Ui64(int64(32766)) < base.Ui64(v319) {
									v681 = v321
									v683 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
									v685 = v681
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v325 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v327 = int32(3)
									if base.GuardedLinearMemory {
										if uint64(v325+v321) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v325+v321) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v325+v321))) = uint8(v327)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v329 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v331 = v329 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v331
									if base.Ui64(int64(32767)) <= base.Ui64(v329) {
										v681 = v331
										v683 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
										v685 = v681
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v335 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v340 = v235<<(uint(int32(3))%32) | int32(128)
										if base.GuardedLinearMemory {
											if uint64(v335+v331) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v335+v331) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v335+v331))) = uint8(v340)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v342 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v344 = v342 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v344
										if base.Ui64(int64(32767)) <= base.Ui64(v342) {
											v681 = v344
											v683 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
											v685 = v681
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v348 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v353 = int32(base.Ui32(v235&int32(240)) >> (uint(int32(4)) % 32))
											if base.GuardedLinearMemory {
												if uint64(v348+v344) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v348+v344) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v348+v344))) = uint8(v353)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v355 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v357 = v355 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v357
											v685 = v357
										}
									}
								}
							} else {
								v311 = v307
								v313 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v313)
								v681 = v311
								v683 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v683)
								v685 = v681
							}
						}
					}
					v690 = v227&int32(255) + int32(79)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					v691 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
					if base.Ui32(v691) < base.Ui32(v690) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v690
					} else {
					}
					if base.Ui64(v685) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v696 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v698 = int32(33)
						if base.GuardedLinearMemory {
							if uint64(v696+v685) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v696+v685) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v696+v685))) = uint8(v698)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v700 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v702 = v700 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v702
						v706 = v702
					} else {
						v704 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
						v706 = v685
					}
					if base.Ui32(int32(49)) <= base.Ui32(v227&int32(255)) {
						if base.Ui64(int64(32768)) <= base.Ui64(v706) {
							v737 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v737)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v713 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v716 = v690 | int32(128)
							if base.GuardedLinearMemory {
								if uint64(v713+v706) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v713+v706) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v713+v706))) = uint8(v716)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v718 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v720 = v718 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v720
							v724 = v720
							v725 = int32(base.Ui32(v690) >> (uint(int32(7)) % 32))
							if base.Ui64(int64(32767)) < base.Ui64(v724) {
								v737 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v737)
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v728 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v728+v724) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v728+v724) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v728+v724))) = uint8(v725)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v731 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v731 + int64(1)
							}
						}
					} else {
						v724 = v706
						v725 = v690
						if base.Ui64(int64(32767)) < base.Ui64(v724) {
							v737 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v737)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v728 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v728+v724) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v728+v724) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v728+v724))) = uint8(v725)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v731 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v731 + int64(1)
						}
					}
				}
			} else {
			}
			v748 = v214 + int64(1)
			if v748 != int64(32) {
				v214 = v748
				v215 = v215 + int32(1)
				continue
			} else {
				break
			}
			break
		}
		v751 = int32(1)
		if v18&v751|v17&v751 != 0 {
			v756 = int32(41)
			v757 = int32(3)
			v758 = int32(35)
			v759 = int32(69)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v763 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(int64(32767)) < base.Ui64(v763) {
				v784 = v763
				v786 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v786)
				v788 = v784
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v766 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v768 = int32(32)
				if base.GuardedLinearMemory {
					if uint64(v766+v763) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v766+v763) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v766+v763))) = uint8(v768)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v770 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v772 = v770 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v772
				if base.Ui64(int64(32766)) < base.Ui64(v770) {
					v784 = v772
					v786 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v786)
					v788 = v784
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v776 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v778 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v776+v772) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v776+v772) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v776+v772))) = uint8(v778)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v780 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v782 = v780 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v782
					v788 = v782
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
					goto trapMem
				}
			}
			v790 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
			if v790 != 0 {
				if base.Ui64(int64(32767)) < base.Ui64(v788) {
					v830 = v788
					v831 = base.I64_extend_i32_u(v758) & int64(255) << (uint(int64(3)) % 64)
					v833 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v833)
					v835 = v830
					v836 = v831
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v793 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v795 = int32(167)
					if base.GuardedLinearMemory {
						if uint64(v793+v788) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v793+v788) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v793+v788))) = uint8(v795)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v797 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v799 = v797 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v799
					v801 = v799
					v806 = base.I64_extend_i32_u(v758) & int64(255) << (uint(int64(3)) % 64)
					if base.Ui64(int64(32767)) < base.Ui64(v801) {
						v830 = v801
						v831 = v806
						v833 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v833)
						v835 = v830
						v836 = v831
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v809 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v809+v801) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v809+v801) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v809+v801))) = uint8(v756)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v812 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v814 = v812 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v814
						if base.Ui64(int64(32766)) < base.Ui64(v812) {
							v830 = v814
							v831 = v806
							v833 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v833)
							v835 = v830
							v836 = v831
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v818 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v818+v814) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v818+v814) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v818+v814))) = uint8(v757)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v821 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v823 = v821 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v823
							v835 = v823
							v836 = v806
						}
					}
				}
			} else {
				v801 = v788
				v806 = base.I64_extend_i32_u(v758) & int64(255) << (uint(int64(3)) % 64)
				if base.Ui64(int64(32767)) < base.Ui64(v801) {
					v830 = v801
					v831 = v806
					v833 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v833)
					v835 = v830
					v836 = v831
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v809 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v809+v801) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v809+v801) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v809+v801))) = uint8(v756)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v812 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v814 = v812 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v814
					if base.Ui64(int64(32766)) < base.Ui64(v812) {
						v830 = v814
						v831 = v806
						v833 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v833)
						v835 = v830
						v836 = v831
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v818 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v818+v814) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v818+v814) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v818+v814))) = uint8(v757)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v821 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v823 = v821 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v823
						v835 = v823
						v836 = v806
					}
				}
			}
			v838 = base.I32_wrap_i64(v836)
			if base.Ui64(int64(128)) <= base.Ui64(v836) {
				if base.Ui64(int64(32767)) < base.Ui64(v835) {
					v867 = v835
					v868 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v868)
					v871 = v867
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v843 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v846 = v838 | int32(128)
					if base.GuardedLinearMemory {
						if uint64(v843+v835) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v843+v835) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v843+v835))) = uint8(v846)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v848 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v850 = v848 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v850
					v855 = base.I32_wrap_i64(int64(base.Ui64(v836) >> (uint(int64(7)) % 64)))
					v856 = v850
					if base.Ui64(int64(32767)) < base.Ui64(v856) {
						v867 = v856
						v868 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v868)
						v871 = v867
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v859 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v859+v856) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v859+v856) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v859+v856))) = uint8(v855)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v862 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v864 = v862 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v864
						v871 = v864
					}
				}
			} else {
				v855 = v838
				v856 = v835
				if base.Ui64(int64(32767)) < base.Ui64(v856) {
					v867 = v856
					v868 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v868)
					v871 = v867
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v859 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v859+v856) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v859+v856) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v859+v856))) = uint8(v855)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v862 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v864 = v862 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v864
					v871 = v864
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			v872 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
			if base.Ui32(v872) < base.Ui32(v759) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v759
			} else {
			}
			if base.Ui64(v871) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v877 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v879 = int32(33)
				if base.GuardedLinearMemory {
					if uint64(v877+v871) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v877+v871) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v877+v871))) = uint8(v879)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v881 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v883 = v881 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v883
				v887 = v883
			} else {
				v885 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v885)
				v887 = v871
			}
			if base.Ui64(int64(32767)) < base.Ui64(v887) {
				v916 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v916)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v907 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v907+v887) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v907+v887) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v907+v887))) = uint8(v759)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v910 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v910 + int64(1)
			}
		} else {
		}
		v920 = int32(1)
		if v16&v920|v15&v920 != 0 {
			v925 = int32(53)
			v926 = int32(2)
			v927 = int32(33)
			v928 = int32(12)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v932 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(int64(32767)) < base.Ui64(v932) {
				v953 = v932
				v955 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v955)
				v957 = v953
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v935 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v937 = int32(32)
				if base.GuardedLinearMemory {
					if uint64(v935+v932) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v935+v932) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v935+v932))) = uint8(v937)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v939 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v941 = v939 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v941
				if base.Ui64(int64(32766)) < base.Ui64(v939) {
					v953 = v941
					v955 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v955)
					v957 = v953
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v945 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v947 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v945+v941) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v945+v941) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v945+v941))) = uint8(v947)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v949 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v951 = v949 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v951
					v957 = v951
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
					goto trapMem
				}
			}
			v959 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
			if v959 != 0 {
				if base.Ui64(int64(32767)) < base.Ui64(v957) {
					v999 = v957
					v1000 = base.I64_extend_i32_u(v927) & int64(255) << (uint(int64(3)) % 64)
					v1002 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1002)
					v1004 = v999
					v1005 = v1000
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v962 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v964 = int32(167)
					if base.GuardedLinearMemory {
						if uint64(v962+v957) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v962+v957) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v962+v957))) = uint8(v964)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v966 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v968 = v966 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v968
					v970 = v968
					v975 = base.I64_extend_i32_u(v927) & int64(255) << (uint(int64(3)) % 64)
					if base.Ui64(int64(32767)) < base.Ui64(v970) {
						v999 = v970
						v1000 = v975
						v1002 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1002)
						v1004 = v999
						v1005 = v1000
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v978 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v978+v970) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v978+v970) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v978+v970))) = uint8(v925)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v981 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v983 = v981 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v983
						if base.Ui64(int64(32766)) < base.Ui64(v981) {
							v999 = v983
							v1000 = v975
							v1002 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1002)
							v1004 = v999
							v1005 = v1000
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v987 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v987+v983) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v987+v983) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v987+v983))) = uint8(v926)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v990 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v992 = v990 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v992
							v1004 = v992
							v1005 = v975
						}
					}
				}
			} else {
				v970 = v957
				v975 = base.I64_extend_i32_u(v927) & int64(255) << (uint(int64(3)) % 64)
				if base.Ui64(int64(32767)) < base.Ui64(v970) {
					v999 = v970
					v1000 = v975
					v1002 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1002)
					v1004 = v999
					v1005 = v1000
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v978 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v978+v970) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v978+v970) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v978+v970))) = uint8(v925)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v981 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v983 = v981 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v983
					if base.Ui64(int64(32766)) < base.Ui64(v981) {
						v999 = v983
						v1000 = v975
						v1002 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1002)
						v1004 = v999
						v1005 = v1000
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v987 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v987+v983) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v987+v983) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v987+v983))) = uint8(v926)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v990 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v992 = v990 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v992
						v1004 = v992
						v1005 = v975
					}
				}
			}
			v1007 = base.I32_wrap_i64(v1005)
			if base.Ui64(int64(128)) <= base.Ui64(v1005) {
				if base.Ui64(int64(32767)) < base.Ui64(v1004) {
					v1036 = v1004
					v1037 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1037)
					v1040 = v1036
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v1012 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v1015 = v1007 | int32(128)
					if base.GuardedLinearMemory {
						if uint64(v1012+v1004) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1012+v1004) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v1012+v1004))) = uint8(v1015)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v1017 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v1019 = v1017 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1019
					v1024 = base.I32_wrap_i64(int64(base.Ui64(v1005) >> (uint(int64(7)) % 64)))
					v1025 = v1019
					if base.Ui64(int64(32767)) < base.Ui64(v1025) {
						v1036 = v1025
						v1037 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1037)
						v1040 = v1036
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v1028 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v1028+v1025) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1028+v1025) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v1028+v1025))) = uint8(v1024)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v1031 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v1033 = v1031 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1033
						v1040 = v1033
					}
				}
			} else {
				v1024 = v1007
				v1025 = v1004
				if base.Ui64(int64(32767)) < base.Ui64(v1025) {
					v1036 = v1025
					v1037 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1037)
					v1040 = v1036
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v1028 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v1028+v1025) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1028+v1025) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v1028+v1025))) = uint8(v1024)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v1031 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v1033 = v1031 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1033
					v1040 = v1033
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			v1041 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
			if base.Ui32(v1041) < base.Ui32(v928) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v928
			} else {
			}
			if base.Ui64(v1040) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v1046 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v1048 = int32(33)
				if base.GuardedLinearMemory {
					if uint64(v1046+v1040) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1046+v1040) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v1046+v1040))) = uint8(v1048)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v1050 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v1052 = v1050 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1052
				v1056 = v1052
			} else {
				v1054 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1054)
				v1056 = v1040
			}
			if base.Ui64(int64(32767)) < base.Ui64(v1056) {
				v1085 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1085)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v1076 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v1076+v1056) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1076+v1056) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v1076+v1056))) = uint8(v928)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v1079 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1079 + int64(1)
			}
		} else {
		}
		m.StepsLeft = __steps
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15799(m *base.Module, l0 int64, l1 int64) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v9 int32
		_ = v9
		var v10 int32
		_ = v10
		var v11 int32
		_ = v11
		var v12 int32
		_ = v12
		var v15 int64
		_ = v15
		var v16 int32
		_ = v16
		var v25 int32
		_ = v25
		var v26 int32
		_ = v26
		var v27 int32
		_ = v27
		var v31 int32
		_ = v31
		var v34 int64
		_ = v34
		var v37 int64
		_ = v37
		var v39 int32
		_ = v39
		var v41 int64
		_ = v41
		var v43 int64
		_ = v43
		var v47 int64
		_ = v47
		var v49 int32
		_ = v49
		var v51 int64
		_ = v51
		var v53 int64
		_ = v53
		var v55 int64
		_ = v55
		var v57 int32
		_ = v57
		var v59 int64
		_ = v59
		var v61 int32
		_ = v61
		var v66 int64
		_ = v66
		var v68 int32
		_ = v68
		var v70 int64
		_ = v70
		var v72 int64
		_ = v72
		var v74 int32
		_ = v74
		var v76 int64
		_ = v76
		var v77 int32
		_ = v77
		var v82 int64
		_ = v82
		var v84 int32
		_ = v84
		var v86 int64
		_ = v86
		var v88 int64
		_ = v88
		var v90 int32
		_ = v90
		var v92 int64
		_ = v92
		var v97 int64
		_ = v97
		var v100 int32
		_ = v100
		var v102 int64
		_ = v102
		var v104 int64
		_ = v104
		var v108 int32
		_ = v108
		var v109 int64
		_ = v109
		var v113 int64
		_ = v113
		var v116 int64
		_ = v116
		var v119 int64
		_ = v119
		var v121 int64
		_ = v121
		var v124 int32
		_ = v124
		var v127 int64
		_ = v127
		var v130 int64
		_ = v130
		var v132 int64
		_ = v132
		var v136 int64
		_ = v136
		var v139 int64
		_ = v139
		var v141 int64
		_ = v141
		var v143 int32
		_ = v143
		var v144 int64
		_ = v144
		var v146 int32
		_ = v146
		var v148 int32
		_ = v148
		var v149 int64
		_ = v149
		var v157 int64
		_ = v157
		var v160 int32
		_ = v160
		var v162 int64
		_ = v162
		var v164 int64
		_ = v164
		var v170 int32
		_ = v170
		var v171 int64
		_ = v171
		var v174 int64
		_ = v174
		var v177 int64
		_ = v177
		var v183 int32
		_ = v183
		var v191 int64
		_ = v191
		var v197 int64
		_ = v197
		var v198 int32
		_ = v198
		var v207 int32
		_ = v207
		var v217 int32
		_ = v217
		var v218 int32
		_ = v218
		var v221 int64
		_ = v221
		var v224 int64
		_ = v224
		var v226 int32
		_ = v226
		var v228 int64
		_ = v228
		var v230 int64
		_ = v230
		var v234 int64
		_ = v234
		var v236 int32
		_ = v236
		var v238 int64
		_ = v238
		var v240 int64
		_ = v240
		var v242 int64
		_ = v242
		var v245 int64
		_ = v245
		var v247 int32
		_ = v247
		var v249 int64
		_ = v249
		var v251 int64
		_ = v251
		var v255 int64
		_ = v255
		var v257 int32
		_ = v257
		var v259 int64
		_ = v259
		var v261 int64
		_ = v261
		var v263 int64
		_ = v263
		var v265 int32
		_ = v265
		var v267 int64
		_ = v267
		var v269 int32
		_ = v269
		var v274 int64
		_ = v274
		var v276 int32
		_ = v276
		var v278 int64
		_ = v278
		var v280 int64
		_ = v280
		var v282 int32
		_ = v282
		var v284 int64
		_ = v284
		var v288 int32
		_ = v288
		var v289 int32
		_ = v289
		var v291 int64
		_ = v291
		var v293 int32
		_ = v293
		var v295 int64
		_ = v295
		var v297 int32
		_ = v297
		var v302 int64
		_ = v302
		var v304 int32
		_ = v304
		var v306 int64
		_ = v306
		var v308 int64
		_ = v308
		var v310 int32
		_ = v310
		var v312 int64
		_ = v312
		var v313 int32
		_ = v313
		var v315 int32
		_ = v315
		var v316 int32
		_ = v316
		var v324 int64
		_ = v324
		var v326 int32
		_ = v326
		var v328 int64
		_ = v328
		var v330 int64
		_ = v330
		var v332 int32
		_ = v332
		var v334 int64
		_ = v334
		var v336 int32
		_ = v336
		var v344 int64
		_ = v344
		var v345 int64
		_ = v345
		var v346 int32
		_ = v346
		var v352 int64
		_ = v352
		var v355 int32
		_ = v355
		var v357 int64
		_ = v357
		var v359 int64
		_ = v359
		var v361 int32
		_ = v361
		var v363 int64
		_ = v363
		var v367 int64
		_ = v367
		var v368 int32
		_ = v368
		var v373 int64
		_ = v373
		var v375 int32
		_ = v375
		var v383 int64
		_ = v383
		var v389 int32
		_ = v389
		var v391 int64
		_ = v391
		var v394 int64
		_ = v394
		var v396 int64
		_ = v396
		var v400 int64
		_ = v400
		var v402 int32
		_ = v402
		var v404 int64
		_ = v404
		var v406 int64
		_ = v406
		var v410 int64
		_ = v410
		var v412 int32
		_ = v412
		var v414 int64
		_ = v414
		var v416 int64
		_ = v416
		var v420 int64
		_ = v420
		var v425 int32
		_ = v425
		var v427 int64
		_ = v427
		var v429 int64
		_ = v429
		var v435 int64
		_ = v435
		var v441 int32
		_ = v441
		var v443 int64
		_ = v443
		var v446 int64
		_ = v446
		var v448 int64
		_ = v448
		var v452 int64
		_ = v452
		var v454 int32
		_ = v454
		var v456 int64
		_ = v456
		var v458 int64
		_ = v458
		var v464 int64
		_ = v464
		var v470 int32
		_ = v470
		var v472 int64
		_ = v472
		var v474 int32
		_ = v474
		var v476 int64
		_ = v476
		var v478 int64
		_ = v478
		var v482 int64
		_ = v482
		var v488 int32
		_ = v488
		var v493 int32
		_ = v493
		var v495 int64
		_ = v495
		var v497 int32
		_ = v497
		var v499 int64
		_ = v499
		var v501 int64
		_ = v501
		var v503 int64
		_ = v503
		var v505 int32
		_ = v505
		var v506 int32
		_ = v506
		var v511 int32
		_ = v511
		var v513 int64
		_ = v513
		var v515 int32
		_ = v515
		var v517 int64
		_ = v517
		var v519 int64
		_ = v519
		var v521 int64
		_ = v521
		var v529 int64
		_ = v529
		var v530 int64
		_ = v530
		var v531 int32
		_ = v531
		var v537 int32
		_ = v537
		var v539 int64
		_ = v539
		var v542 int32
		_ = v542
		var v544 int64
		_ = v544
		var v546 int64
		_ = v546
		var v548 int64
		_ = v548
		var v552 int64
		_ = v552
		var v553 int32
		_ = v553
		var v556 int64
		_ = v556
		var v558 int32
		_ = v558
		var v572 int32
		_ = v572
		var v574 int64
		_ = v574
		var v577 int64
		_ = v577
		var v579 int64
		_ = v579
		var v583 int64
		_ = v583
		var v585 int32
		_ = v585
		var v587 int64
		_ = v587
		var v589 int64
		_ = v589
		var v593 int64
		_ = v593
		var v595 int32
		_ = v595
		var v597 int64
		_ = v597
		var v599 int64
		_ = v599
		var v603 int64
		_ = v603
		var v608 int32
		_ = v608
		var v610 int64
		_ = v610
		var v612 int64
		_ = v612
		var v624 int32
		_ = v624
		var v626 int64
		_ = v626
		var v629 int64
		_ = v629
		var v635 int64
		_ = v635
		var v637 int32
		_ = v637
		var v639 int64
		_ = v639
		var v641 int64
		_ = v641
		var v643 int32
		_ = v643
		var v645 int64
		_ = v645
		var v652 int64
		_ = v652
		var v655 int32
		_ = v655
		var v657 int64
		_ = v657
		var v659 int64
		_ = v659
		var v663 int64
		_ = v663
		var v664 int32
		_ = v664
		var v667 int64
		_ = v667
		var v670 int64
		_ = v670
		var v672 int64
		_ = v672
		var v679 int32
		_ = v679
		var v681 int64
		_ = v681
		var v683 int32
		_ = v683
		var v685 int64
		_ = v685
		var v687 int64
		_ = v687
		var v691 int64
		_ = v691
		var v693 int32
		_ = v693
		var v695 int64
		_ = v695
		var v697 int64
		_ = v697
		var v704 int32
		_ = v704
		var v706 int64
		_ = v706
		var v708 int32
		_ = v708
		var v710 int64
		_ = v710
		var v712 int64
		_ = v712
		var v716 int64
		_ = v716
		var v721 int32
		_ = v721
		var v723 int64
		_ = v723
		var v725 int64
		_ = v725
		var v729 int64
		_ = v729
		var v734 int32
		_ = v734
		var v736 int64
		_ = v736
		var v743 int32
		_ = v743
		var v756 int64
		_ = v756
		var v761 int32
		_ = v761
		var v762 int32
		_ = v762
		var v764 int32
		_ = v764
		var v767 int64
		_ = v767
		var v770 int64
		_ = v770
		var v772 int32
		_ = v772
		var v774 int64
		_ = v774
		var v776 int64
		_ = v776
		var v780 int64
		_ = v780
		var v782 int32
		_ = v782
		var v784 int64
		_ = v784
		var v786 int64
		_ = v786
		var v788 int64
		_ = v788
		var v790 int32
		_ = v790
		var v792 int64
		_ = v792
		var v794 int32
		_ = v794
		var v799 int64
		_ = v799
		var v801 int32
		_ = v801
		var v803 int64
		_ = v803
		var v805 int64
		_ = v805
		var v807 int32
		_ = v807
		var v809 int64
		_ = v809
		var v810 int32
		_ = v810
		var v815 int64
		_ = v815
		var v817 int32
		_ = v817
		var v819 int64
		_ = v819
		var v821 int64
		_ = v821
		var v823 int32
		_ = v823
		var v825 int64
		_ = v825
		var v849 int64
		_ = v849
		var v852 int64
		_ = v852
		var v854 int64
		_ = v854
		var v857 int32
		_ = v857
		var v860 int64
		_ = v860
		var v863 int64
		_ = v863
		var v865 int64
		_ = v865
		var v869 int64
		_ = v869
		var v872 int64
		_ = v872
		var v874 int64
		_ = v874
		var v876 int32
		_ = v876
		var v877 int64
		_ = v877
		var v879 int32
		_ = v879
		var v881 int32
		_ = v881
		var v882 int64
		_ = v882
		var v890 int64
		_ = v890
		var v893 int32
		_ = v893
		var v895 int64
		_ = v895
		var v897 int64
		_ = v897
		var v902 int32
		_ = v902
		var v907 int64
		_ = v907
		var v910 int64
		_ = v910
		var v916 int32
		_ = v916
		var v922 int32
		_ = v922
		var v923 int32
		_ = v923
		var v925 int32
		_ = v925
		var v928 int64
		_ = v928
		var v931 int64
		_ = v931
		var v933 int32
		_ = v933
		var v935 int64
		_ = v935
		var v937 int64
		_ = v937
		var v941 int64
		_ = v941
		var v943 int32
		_ = v943
		var v945 int64
		_ = v945
		var v947 int64
		_ = v947
		var v949 int64
		_ = v949
		var v951 int32
		_ = v951
		var v953 int64
		_ = v953
		var v955 int32
		_ = v955
		var v960 int64
		_ = v960
		var v962 int32
		_ = v962
		var v964 int64
		_ = v964
		var v966 int64
		_ = v966
		var v968 int32
		_ = v968
		var v970 int64
		_ = v970
		var v971 int32
		_ = v971
		var v976 int64
		_ = v976
		var v978 int32
		_ = v978
		var v980 int64
		_ = v980
		var v982 int64
		_ = v982
		var v984 int32
		_ = v984
		var v986 int64
		_ = v986
		var v1010 int64
		_ = v1010
		var v1013 int64
		_ = v1013
		var v1015 int64
		_ = v1015
		var v1018 int32
		_ = v1018
		var v1021 int64
		_ = v1021
		var v1024 int64
		_ = v1024
		var v1026 int64
		_ = v1026
		var v1030 int64
		_ = v1030
		var v1033 int64
		_ = v1033
		var v1035 int64
		_ = v1035
		var v1037 int32
		_ = v1037
		var v1038 int64
		_ = v1038
		var v1040 int32
		_ = v1040
		var v1042 int32
		_ = v1042
		var v1043 int64
		_ = v1043
		var v1051 int64
		_ = v1051
		var v1054 int32
		_ = v1054
		var v1056 int64
		_ = v1056
		var v1058 int64
		_ = v1058
		var v1063 int32
		_ = v1063
		var v1068 int64
		_ = v1068
		var v1071 int64
		_ = v1071
		var v1077 int32
		_ = v1077
		if base.GuardedLinearMemory {
			if uint64(l1) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 20 || uint64(l1) > memSize-20 {
				goto trapMem
			}
		}
		v9 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+19)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 18 || uint64(l1) > memSize-18 {
				goto trapMem
			}
		}
		v10 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+17)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l1) > memSize-16 {
				goto trapMem
			}
		}
		v11 = *(*int32)(unsafe.Add(mBase, uint64(l1)+12))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l1) > memSize-8 {
				goto trapMem
			}
		}
		v12 = *(*int32)(unsafe.Add(mBase, uint64(l1)+4))
		v15 = int64(0)
		v16 = int32(0)
		for {
			__steps--
			if __steps < 0 {
				__steps = base.StepsOut(m, __steps)
			}
			if int32(base.Ui32(v12)>>(uint(v16)%32))&int32(1) != 0 {
				v25 = int32(55)
				v26 = int32(3)
				v27 = base.I32_wrap_i64(v15)
				v31 = (v27 + int32(37)) & int32(255)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v34 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if base.Ui64(int64(32767)) < base.Ui64(v34) {
					v55 = v34
					v57 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v57)
					v59 = v55
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v37 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v39 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v37+v34) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v37+v34) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v37+v34))) = uint8(v39)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v41 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v43 = v41 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v43
					if base.Ui64(int64(32766)) < base.Ui64(v41) {
						v55 = v43
						v57 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v57)
						v59 = v55
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v47 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v49 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v47+v43) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v47+v43) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v47+v43))) = uint8(v49)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v51 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v53 = v51 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v53
						v59 = v53
					}
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
						goto trapMem
					}
				}
				v61 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
				if v61 == int32(0) {
					v76 = v59
				} else {
					if base.Ui64(v59) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v66 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v68 = int32(167)
						if base.GuardedLinearMemory {
							if uint64(v66+v59) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v66+v59) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v66+v59))) = uint8(v68)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v70 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v72 = v70 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v72
						v76 = v72
					} else {
						v74 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
						v76 = v59
					}
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				v77 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
				if base.Ui32(v77) < base.Ui32(v31) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v31
				} else {
				}
				if base.Ui64(v76) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v82 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v84 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v82+v76) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82+v76) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v82+v76))) = uint8(v84)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v86 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v88 = v86 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v88
					v92 = v88
				} else {
					v90 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v90)
					v92 = v76
				}
				if base.Ui32(int32(128)) <= base.Ui32(v31) {
					if base.Ui64(int64(32768)) <= base.Ui64(v92) {
						v113 = v92
						v143 = v27 << (uint(int32(3)) % 32)
						v144 = v113
						v146 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v146)
						v148 = v143
						v149 = v144
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v97 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v100 = v31 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v97+v92) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v97+v92) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v97+v92))) = uint8(v100)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v102 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v104 = v102 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v104
						v108 = int32(base.Ui32(v31) >> (uint(int32(7)) % 32))
						v109 = v104
						if base.Ui64(v109) < base.Ui64(int64(32768)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v116 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v116+v109) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v116+v109) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v116+v109))) = uint8(v108)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v119 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v121 = v119 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v121
							v124 = v27 << (uint(int32(3)) % 32)
							if base.Ui64(int64(32766)) < base.Ui64(v119) {
								v143 = v124
								v144 = v121
								v146 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v146)
								v148 = v143
								v149 = v144
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v127 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v127+v121) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v127+v121) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v127+v121))) = uint8(v25)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v130 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v132 = v130 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v132
								if base.Ui64(int64(32766)) < base.Ui64(v130) {
									v143 = v124
									v144 = v132
									v146 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v146)
									v148 = v143
									v149 = v144
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v136 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									if base.GuardedLinearMemory {
										if uint64(v136+v132) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v136+v132) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v136+v132))) = uint8(v26)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v139 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v141 = v139 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v141
									v148 = v124
									v149 = v141
								}
							}
						} else {
							v113 = v109
							v143 = v27 << (uint(int32(3)) % 32)
							v144 = v113
							v146 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v146)
							v148 = v143
							v149 = v144
						}
					}
				} else {
					v108 = v31
					v109 = v92
					if base.Ui64(v109) < base.Ui64(int64(32768)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v116 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v116+v109) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v116+v109) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v116+v109))) = uint8(v108)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v119 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v121 = v119 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v121
						v124 = v27 << (uint(int32(3)) % 32)
						if base.Ui64(int64(32766)) < base.Ui64(v119) {
							v143 = v124
							v144 = v121
							v146 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v146)
							v148 = v143
							v149 = v144
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v127 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v127+v121) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v127+v121) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v127+v121))) = uint8(v25)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v130 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v132 = v130 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v132
							if base.Ui64(int64(32766)) < base.Ui64(v130) {
								v143 = v124
								v144 = v132
								v146 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v146)
								v148 = v143
								v149 = v144
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v136 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v136+v132) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v136+v132) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v136+v132))) = uint8(v26)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v139 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v141 = v139 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v141
								v148 = v124
								v149 = v141
							}
						}
					} else {
						v113 = v109
						v143 = v27 << (uint(int32(3)) % 32)
						v144 = v113
						v146 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v146)
						v148 = v143
						v149 = v144
					}
				}
				if base.Ui32(int32(16)) <= base.Ui32(v27&int32(255)) {
					if base.Ui64(int64(32768)) <= base.Ui64(v149) {
						v183 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v183)
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v157 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v160 = v148 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v157+v149) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v157+v149) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v157+v149))) = uint8(v160)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v162 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v164 = v162 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v164
						v170 = int32(base.Ui32(v27&int32(240)) >> (uint(int32(4)) % 32))
						v171 = v164
						if base.Ui64(int64(32767)) < base.Ui64(v171) {
							v183 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v183)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v174 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v174+v171) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v174+v171) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v174+v171))) = uint8(v170)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v177 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v177 + int64(1)
						}
					}
				} else {
					v170 = v148
					v171 = v149
					if base.Ui64(int64(32767)) < base.Ui64(v171) {
						v183 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v183)
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v174 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v174+v171) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v174+v171) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v174+v171))) = uint8(v170)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v177 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v177 + int64(1)
					}
				}
			} else {
			}
			v191 = v15 + int64(1)
			if v191 != int64(32) {
				v15 = v191
				v16 = v16 + int32(1)
				continue
			} else {
				break
			}
			break
		}
		v197 = int64(0)
		v198 = int32(0)
		for {
			__steps--
			if __steps < 0 {
				__steps = base.StepsOut(m, __steps)
			}
			if int32(base.Ui32(v11)>>(uint(v198)%32))&int32(1) != 0 {
				v207 = base.I32_wrap_i64(v197)
				v217 = v207<<(uint(int32(1))%32) + int32(36)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 141 || uint64(l0) > memSize-141 {
						goto trapMem
					}
				}
				v218 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+140)))
				if v218 == int32(0) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v221 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if base.Ui64(int64(32768)) <= base.Ui64(v221) {
						v291 = v221
						v293 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v293)
						v295 = v291
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v224 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v226 = int32(32)
						if base.GuardedLinearMemory {
							if uint64(v224+v221) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v224+v221) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v224+v221))) = uint8(v226)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v228 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v230 = v228 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v230
						if base.Ui64(int64(32766)) < base.Ui64(v228) {
							v291 = v230
							v293 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v293)
							v295 = v291
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v234 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v236 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v234+v230) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v234+v230) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v234+v230))) = uint8(v236)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v238 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v240 = v238 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v240
							v295 = v240
						}
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
							goto trapMem
						}
					}
					v297 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
					if v297 == int32(0) {
						v312 = v295
					} else {
						if base.Ui64(v295) <= base.Ui64(int64(32767)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v302 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v304 = int32(167)
							if base.GuardedLinearMemory {
								if uint64(v302+v295) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v302+v295) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v302+v295))) = uint8(v304)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v306 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v308 = v306 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v308
							v312 = v308
						} else {
							v310 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v310)
							v312 = v295
						}
					}
					v313 = base.I32_extend8_s(v217)
					v315 = v313 + int32(43)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					v316 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
					if base.Ui32(v315) <= base.Ui32(v316) {
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v315
					}
					if base.Ui64(v312) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v324 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v326 = int32(32)
						if base.GuardedLinearMemory {
							if uint64(v324+v312) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v324+v312) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v324+v312))) = uint8(v326)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v328 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v330 = v328 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v330
						v334 = v330
					} else {
						v332 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v332)
						v334 = v312
					}
					v336 = int32(base.Ui32(v217&int32(240)) >> (uint(int32(4)) % 32))
					if base.Ui32(int32(128)) <= base.Ui32(v315) {
						if base.Ui64(int64(32767)) < base.Ui64(v334) {
							v383 = v334
							v389 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v389)
							v435 = v383
							v441 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
							v464 = v435
							v470 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
							v482 = v464
						} else {
							v344 = v334
							v345 = base.I64_extend_i32_u(v315)
							v346 = v315
							for {
								__steps--
								if __steps < 0 {
									__steps = base.StepsOut(m, __steps)
								}
								if base.Ui64(v344) <= base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v352 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v355 = v346 | int32(128)
									if base.GuardedLinearMemory {
										if uint64(v352+v344) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v352+v344) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v352+v344))) = uint8(v355)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v357 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v359 = v357 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v359
									v363 = v359
								} else {
									v361 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v361)
									v363 = v344
								}
								v367 = int64(base.Ui64(v345) >> (uint(int64(7)) % 64))
								v368 = base.I32_wrap_i64(v367)
								if base.B2i32(base.Ui64(v345) < base.Ui64(int64(16384))) == int32(0) {
									v344 = v363
									v345 = v367
									v346 = v368
									continue
								} else {
									break
								}
								break
							}
							v373 = v363
							v375 = v368
							if base.Ui64(v373) < base.Ui64(int64(32768)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v391 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v391+v373) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v391+v373) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v391+v373))) = uint8(v375)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v394 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v396 = v394 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v396
								if base.Ui64(int64(32766)) < base.Ui64(v394) {
									v435 = v396
									v441 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
									v464 = v435
									v470 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
									v482 = v464
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v400 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v402 = int32(55)
									if base.GuardedLinearMemory {
										if uint64(v400+v396) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v400+v396) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v400+v396))) = uint8(v402)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v404 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v406 = v404 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v406
									if base.Ui64(int64(32766)) < base.Ui64(v404) {
										v435 = v406
										v441 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
										v464 = v435
										v470 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
										v482 = v464
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v410 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v412 = int32(3)
										if base.GuardedLinearMemory {
											if uint64(v410+v406) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v410+v406) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v410+v406))) = uint8(v412)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v414 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v416 = v414 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v416
										if base.Ui64(int64(32766)) < base.Ui64(v414) {
											v435 = v416
											v441 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
											v464 = v435
											v470 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
											v482 = v464
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v420 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v425 = v217<<(uint(int32(3))%32) | int32(128)
											if base.GuardedLinearMemory {
												if uint64(v420+v416) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v420+v416) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v420+v416))) = uint8(v425)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v427 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v429 = v427 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v429
											if base.Ui64(v427) < base.Ui64(int64(32767)) {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v443 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												if base.GuardedLinearMemory {
													if uint64(v443+v429) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v443+v429) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v443+v429))) = uint8(v336)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v446 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v448 = v446 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v448
												if base.Ui64(int64(32766)) < base.Ui64(v446) {
													v464 = v448
													v470 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
													v482 = v464
												} else {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v452 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v454 = int32(32)
													if base.GuardedLinearMemory {
														if uint64(v452+v448) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v452+v448) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v452+v448))) = uint8(v454)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v456 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v458 = v456 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v458
													if base.Ui64(v456) < base.Ui64(int64(32767)) {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v472 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														v474 = int32(0)
														if base.GuardedLinearMemory {
															if uint64(v472+v458) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v472+v458) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v472+v458))) = uint8(v474)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														v476 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
														v478 = v476 + int64(1)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v478
														v482 = v478
													} else {
														v464 = v458
														v470 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
														v482 = v464
													}
												}
											} else {
												v435 = v429
												v441 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
												v464 = v435
												v470 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
												v482 = v464
											}
										}
									}
								}
							} else {
								v383 = v373
								v389 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v389)
								v435 = v383
								v441 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
								v464 = v435
								v470 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
								v482 = v464
							}
						}
					} else {
						v373 = v334
						v375 = v315
						if base.Ui64(v373) < base.Ui64(int64(32768)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v391 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v391+v373) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v391+v373) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v391+v373))) = uint8(v375)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v394 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v396 = v394 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v396
							if base.Ui64(int64(32766)) < base.Ui64(v394) {
								v435 = v396
								v441 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
								v464 = v435
								v470 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
								v482 = v464
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v400 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v402 = int32(55)
								if base.GuardedLinearMemory {
									if uint64(v400+v396) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v400+v396) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v400+v396))) = uint8(v402)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v404 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v406 = v404 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v406
								if base.Ui64(int64(32766)) < base.Ui64(v404) {
									v435 = v406
									v441 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
									v464 = v435
									v470 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
									v482 = v464
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v410 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v412 = int32(3)
									if base.GuardedLinearMemory {
										if uint64(v410+v406) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v410+v406) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v410+v406))) = uint8(v412)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v414 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v416 = v414 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v416
									if base.Ui64(int64(32766)) < base.Ui64(v414) {
										v435 = v416
										v441 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
										v464 = v435
										v470 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
										v482 = v464
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v420 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v425 = v217<<(uint(int32(3))%32) | int32(128)
										if base.GuardedLinearMemory {
											if uint64(v420+v416) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v420+v416) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v420+v416))) = uint8(v425)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v427 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v429 = v427 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v429
										if base.Ui64(v427) < base.Ui64(int64(32767)) {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v443 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											if base.GuardedLinearMemory {
												if uint64(v443+v429) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v443+v429) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v443+v429))) = uint8(v336)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v446 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v448 = v446 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v448
											if base.Ui64(int64(32766)) < base.Ui64(v446) {
												v464 = v448
												v470 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
												v482 = v464
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v452 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v454 = int32(32)
												if base.GuardedLinearMemory {
													if uint64(v452+v448) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v452+v448) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v452+v448))) = uint8(v454)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v456 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v458 = v456 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v458
												if base.Ui64(v456) < base.Ui64(int64(32767)) {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v472 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v474 = int32(0)
													if base.GuardedLinearMemory {
														if uint64(v472+v458) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v472+v458) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v472+v458))) = uint8(v474)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v476 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v478 = v476 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v478
													v482 = v478
												} else {
													v464 = v458
													v470 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
													v482 = v464
												}
											}
										} else {
											v435 = v429
											v441 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
											v464 = v435
											v470 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
											v482 = v464
										}
									}
								}
							}
						} else {
							v383 = v373
							v389 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v389)
							v435 = v383
							v441 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v441)
							v464 = v435
							v470 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v470)
							v482 = v464
						}
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
							goto trapMem
						}
					}
					v488 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
					if v488 == int32(0) {
						v503 = v482
					} else {
						if base.Ui64(int64(32768)) <= base.Ui64(v482) {
							v493 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v493)
							v503 = v482
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v495 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v497 = int32(167)
							if base.GuardedLinearMemory {
								if uint64(v495+v482) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v495+v482) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v495+v482))) = uint8(v497)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v499 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v501 = v499 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v501
							v503 = v501
						}
					}
					v505 = v313 + int32(44)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					v506 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
					if base.Ui32(v506) < base.Ui32(v505) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v505
					} else {
					}
					if base.Ui64(int64(32768)) <= base.Ui64(v503) {
						v511 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v511)
						v521 = v503
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v513 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v515 = int32(32)
						if base.GuardedLinearMemory {
							if uint64(v513+v503) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v513+v503) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v513+v503))) = uint8(v515)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v517 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v519 = v517 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v519
						v521 = v519
					}
					if base.Ui32(int32(128)) <= base.Ui32(v505) {
						if base.Ui64(int64(32767)) < base.Ui64(v521) {
							v572 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v572)
							v624 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
						} else {
							v529 = v521
							v530 = base.I64_extend_i32_u(v505)
							v531 = v505
							for {
								__steps--
								if __steps < 0 {
									__steps = base.StepsOut(m, __steps)
								}
								if base.Ui64(int64(32768)) <= base.Ui64(v529) {
									v537 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v537)
									v548 = v529
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v539 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v542 = v531 | int32(128)
									if base.GuardedLinearMemory {
										if uint64(v539+v529) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v539+v529) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v539+v529))) = uint8(v542)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v544 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v546 = v544 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v546
									v548 = v546
								}
								v552 = int64(base.Ui64(v530) >> (uint(int64(7)) % 64))
								v553 = base.I32_wrap_i64(v552)
								if base.Ui64(int64(16383)) < base.Ui64(v530) {
									v529 = v548
									v530 = v552
									v531 = v553
									continue
								} else {
									break
								}
								break
							}
							v556 = v548
							v558 = v553
							if base.Ui64(v556) < base.Ui64(int64(32768)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v574 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v574+v556) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v574+v556) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v574+v556))) = uint8(v558)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v577 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v579 = v577 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v579
								if base.Ui64(int64(32766)) < base.Ui64(v577) {
									v624 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v583 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v585 = int32(55)
									if base.GuardedLinearMemory {
										if uint64(v583+v579) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v583+v579) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v583+v579))) = uint8(v585)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v587 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v589 = v587 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v589
									if base.Ui64(int64(32766)) < base.Ui64(v587) {
										v624 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v593 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v595 = int32(3)
										if base.GuardedLinearMemory {
											if uint64(v593+v589) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v593+v589) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v593+v589))) = uint8(v595)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v597 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v599 = v597 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v599
										if base.Ui64(int64(32766)) < base.Ui64(v597) {
											v624 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v603 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v608 = v217<<(uint(int32(3))%32) | int32(136)
											if base.GuardedLinearMemory {
												if uint64(v603+v599) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v603+v599) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v603+v599))) = uint8(v608)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v610 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v612 = v610 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v612
											if base.Ui64(v610) < base.Ui64(int64(32767)) {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v626 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												if base.GuardedLinearMemory {
													if uint64(v626+v612) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v626+v612) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v626+v612))) = uint8(v336)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v629 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v629 + int64(1)
											} else {
												v624 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
											}
										}
									}
								}
							} else {
								v572 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v572)
								v624 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
							}
						}
					} else {
						v556 = v521
						v558 = v505
						if base.Ui64(v556) < base.Ui64(int64(32768)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v574 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v574+v556) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v574+v556) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v574+v556))) = uint8(v558)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v577 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v579 = v577 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v579
							if base.Ui64(int64(32766)) < base.Ui64(v577) {
								v624 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v583 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v585 = int32(55)
								if base.GuardedLinearMemory {
									if uint64(v583+v579) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v583+v579) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v583+v579))) = uint8(v585)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v587 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v589 = v587 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v589
								if base.Ui64(int64(32766)) < base.Ui64(v587) {
									v624 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v593 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v595 = int32(3)
									if base.GuardedLinearMemory {
										if uint64(v593+v589) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v593+v589) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v593+v589))) = uint8(v595)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v597 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v599 = v597 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v599
									if base.Ui64(int64(32766)) < base.Ui64(v597) {
										v624 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v603 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v608 = v217<<(uint(int32(3))%32) | int32(136)
										if base.GuardedLinearMemory {
											if uint64(v603+v599) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v603+v599) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v603+v599))) = uint8(v608)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v610 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v612 = v610 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v612
										if base.Ui64(v610) < base.Ui64(int64(32767)) {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v626 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											if base.GuardedLinearMemory {
												if uint64(v626+v612) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v626+v612) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v626+v612))) = uint8(v336)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v629 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v629 + int64(1)
										} else {
											v624 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
										}
									}
								}
							}
						} else {
							v572 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v572)
							v624 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v624)
						}
					}
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v242 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if base.Ui64(int64(32767)) < base.Ui64(v242) {
						v263 = v242
						v265 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v265)
						v267 = v263
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v245 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v247 = int32(32)
						if base.GuardedLinearMemory {
							if uint64(v245+v242) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v245+v242) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v245+v242))) = uint8(v247)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v249 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v251 = v249 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v251
						if base.Ui64(int64(32766)) < base.Ui64(v249) {
							v263 = v251
							v265 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v265)
							v267 = v263
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v255 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v257 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v255+v251) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v255+v251) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v255+v251))) = uint8(v257)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v259 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v261 = v259 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v261
							v267 = v261
						}
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
							goto trapMem
						}
					}
					v269 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
					if v269 == int32(0) {
						v284 = v267
					} else {
						if base.Ui64(v267) <= base.Ui64(int64(32767)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v274 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v276 = int32(167)
							if base.GuardedLinearMemory {
								if uint64(v274+v267) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v274+v267) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v274+v267))) = uint8(v276)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v278 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v280 = v278 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v280
							v284 = v280
						} else {
							v282 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v282)
							v284 = v267
						}
					}
					v288 = v207&int32(255) + int32(79)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					v289 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
					if base.Ui32(v289) < base.Ui32(v288) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v288
					} else {
					}
					if base.Ui64(v284) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v635 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v637 = int32(32)
						if base.GuardedLinearMemory {
							if uint64(v635+v284) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v635+v284) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v635+v284))) = uint8(v637)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v639 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v641 = v639 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v641
						v645 = v641
					} else {
						v643 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v643)
						v645 = v284
					}
					if base.Ui32(int32(49)) <= base.Ui32(v207&int32(255)) {
						if base.Ui64(int64(32768)) <= base.Ui64(v645) {
							v679 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v679)
							v704 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
							v743 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v652 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v655 = v288 | int32(128)
							if base.GuardedLinearMemory {
								if uint64(v652+v645) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v652+v645) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v652+v645))) = uint8(v655)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v657 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v659 = v657 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v659
							v663 = v659
							v664 = int32(base.Ui32(v288) >> (uint(int32(7)) % 32))
							if base.Ui64(int64(32768)) <= base.Ui64(v663) {
								v679 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v679)
								v704 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
								v743 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v667 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v667+v663) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v667+v663) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v667+v663))) = uint8(v664)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v670 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v672 = v670 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v672
								if base.Ui64(v670) < base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v681 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v683 = int32(253)
									if base.GuardedLinearMemory {
										if uint64(v681+v672) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v681+v672) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v681+v672))) = uint8(v683)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v685 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v687 = v685 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v687
									if base.Ui64(int64(32766)) < base.Ui64(v685) {
										v704 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
										v743 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v691 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v693 = int32(11)
										if base.GuardedLinearMemory {
											if uint64(v691+v687) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v691+v687) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v691+v687))) = uint8(v693)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v695 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v697 = v695 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v697
										if base.Ui64(v695) < base.Ui64(int64(32767)) {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v706 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v708 = int32(3)
											if base.GuardedLinearMemory {
												if uint64(v706+v697) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v706+v697) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v706+v697))) = uint8(v708)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v710 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v712 = v710 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v712
											if base.Ui64(int64(32767)) <= base.Ui64(v710) {
												v743 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v716 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v721 = v217<<(uint(int32(3))%32) | int32(128)
												if base.GuardedLinearMemory {
													if uint64(v716+v712) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v716+v712) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v716+v712))) = uint8(v721)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v723 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v725 = v723 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v725
												if base.Ui64(int64(32767)) <= base.Ui64(v723) {
													v743 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
												} else {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v729 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v734 = int32(base.Ui32(v217&int32(240)) >> (uint(int32(4)) % 32))
													if base.GuardedLinearMemory {
														if uint64(v729+v725) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v729+v725) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v729+v725))) = uint8(v734)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v736 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v736 + int64(1)
												}
											}
										} else {
											v704 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
											v743 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
										}
									}
								} else {
									v679 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v679)
									v704 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
									v743 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
								}
							}
						}
					} else {
						v663 = v645
						v664 = v288
						if base.Ui64(int64(32768)) <= base.Ui64(v663) {
							v679 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v679)
							v704 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
							v743 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v667 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v667+v663) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v667+v663) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v667+v663))) = uint8(v664)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v670 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v672 = v670 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v672
							if base.Ui64(v670) < base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v681 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v683 = int32(253)
								if base.GuardedLinearMemory {
									if uint64(v681+v672) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v681+v672) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v681+v672))) = uint8(v683)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v685 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v687 = v685 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v687
								if base.Ui64(int64(32766)) < base.Ui64(v685) {
									v704 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
									v743 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v691 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v693 = int32(11)
									if base.GuardedLinearMemory {
										if uint64(v691+v687) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v691+v687) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v691+v687))) = uint8(v693)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v695 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v697 = v695 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v697
									if base.Ui64(v695) < base.Ui64(int64(32767)) {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v706 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v708 = int32(3)
										if base.GuardedLinearMemory {
											if uint64(v706+v697) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v706+v697) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v706+v697))) = uint8(v708)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v710 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v712 = v710 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v712
										if base.Ui64(int64(32767)) <= base.Ui64(v710) {
											v743 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v716 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v721 = v217<<(uint(int32(3))%32) | int32(128)
											if base.GuardedLinearMemory {
												if uint64(v716+v712) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v716+v712) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v716+v712))) = uint8(v721)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v723 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v725 = v723 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v725
											if base.Ui64(int64(32767)) <= base.Ui64(v723) {
												v743 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v729 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v734 = int32(base.Ui32(v217&int32(240)) >> (uint(int32(4)) % 32))
												if base.GuardedLinearMemory {
													if uint64(v729+v725) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v729+v725) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v729+v725))) = uint8(v734)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v736 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v736 + int64(1)
											}
										}
									} else {
										v704 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
										v743 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
									}
								}
							} else {
								v679 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v679)
								v704 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v704)
								v743 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v743)
							}
						}
					}
				}
			} else {
			}
			v756 = v197 + int64(1)
			if v756 != int64(32) {
				v197 = v756
				v198 = v198 + int32(1)
				continue
			} else {
				break
			}
			break
		}
		if v10&int32(1) != 0 {
			v761 = int32(55)
			v762 = int32(3)
			v764 = int32(69)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v767 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(int64(32767)) < base.Ui64(v767) {
				v788 = v767
				v790 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v790)
				v792 = v788
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v770 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v772 = int32(32)
				if base.GuardedLinearMemory {
					if uint64(v770+v767) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v770+v767) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v770+v767))) = uint8(v772)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v774 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v776 = v774 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v776
				if base.Ui64(int64(32766)) < base.Ui64(v774) {
					v788 = v776
					v790 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v790)
					v792 = v788
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v780 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v782 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v780+v776) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v780+v776) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v780+v776))) = uint8(v782)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v784 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v786 = v784 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v786
					v792 = v786
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
					goto trapMem
				}
			}
			v794 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
			if v794 == int32(0) {
				v809 = v792
			} else {
				if base.Ui64(v792) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v799 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v801 = int32(167)
					if base.GuardedLinearMemory {
						if uint64(v799+v792) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v799+v792) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v799+v792))) = uint8(v801)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v803 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v805 = v803 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v805
					v809 = v805
				} else {
					v807 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v807)
					v809 = v792
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			v810 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
			if base.Ui32(v810) < base.Ui32(v764) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v764
			} else {
			}
			if base.Ui64(v809) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v815 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v817 = int32(32)
				if base.GuardedLinearMemory {
					if uint64(v815+v809) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v815+v809) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v815+v809))) = uint8(v817)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v819 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v821 = v819 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v821
				v825 = v821
			} else {
				v823 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v823)
				v825 = v809
			}
			if base.Ui64(v825) < base.Ui64(int64(32768)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v849 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v849+v825) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v849+v825) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v849+v825))) = uint8(v764)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v852 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v854 = v852 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v854
				v857 = int32(280)
				if base.Ui64(int64(32766)) < base.Ui64(v852) {
					v876 = v857
					v877 = v854
					v879 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v879)
					v881 = v876
					v882 = v877
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v860 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v860+v854) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v860+v854) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v860+v854))) = uint8(v761)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v863 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v865 = v863 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v865
					if base.Ui64(int64(32766)) < base.Ui64(v863) {
						v876 = v857
						v877 = v865
						v879 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v879)
						v881 = v876
						v882 = v877
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v869 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v869+v865) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v869+v865) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v869+v865))) = uint8(v762)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v872 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v874 = v872 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v874
						v881 = v857
						v882 = v874
					}
				}
			} else {
				v876 = int32(280)
				v877 = v825
				v879 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v879)
				v881 = v876
				v882 = v877
			}
			if base.Ui64(int64(32768)) <= base.Ui64(v882) {
				v916 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v916)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v890 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v893 = v881 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v890+v882) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v890+v882) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v890+v882))) = uint8(v893)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v895 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v897 = v895 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v897
				v902 = int32(2)
				if base.Ui64(int64(32767)) < base.Ui64(v897) {
					v916 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v916)
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v907 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v907+v897) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v907+v897) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v907+v897))) = uint8(v902)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v910 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v910 + int64(1)
				}
			}
		} else {
		}
		if v9&int32(1) != 0 {
			v922 = int32(62)
			v923 = int32(2)
			v925 = int32(12)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v928 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(int64(32767)) < base.Ui64(v928) {
				v949 = v928
				v951 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v951)
				v953 = v949
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v931 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v933 = int32(32)
				if base.GuardedLinearMemory {
					if uint64(v931+v928) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v931+v928) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v931+v928))) = uint8(v933)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v935 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v937 = v935 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v937
				if base.Ui64(int64(32766)) < base.Ui64(v935) {
					v949 = v937
					v951 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v951)
					v953 = v949
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v941 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v943 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v941+v937) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v941+v937) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v941+v937))) = uint8(v943)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v945 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v947 = v945 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v947
					v953 = v947
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
					goto trapMem
				}
			}
			v955 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
			if v955 == int32(0) {
				v970 = v953
			} else {
				if base.Ui64(v953) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v960 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v962 = int32(167)
					if base.GuardedLinearMemory {
						if uint64(v960+v953) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v960+v953) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v960+v953))) = uint8(v962)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v964 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v966 = v964 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v966
					v970 = v966
				} else {
					v968 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v968)
					v970 = v953
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			v971 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
			if base.Ui32(v971) < base.Ui32(v925) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v925
			} else {
			}
			if base.Ui64(v970) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v976 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v978 = int32(32)
				if base.GuardedLinearMemory {
					if uint64(v976+v970) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v976+v970) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v976+v970))) = uint8(v978)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v980 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v982 = v980 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v982
				v986 = v982
			} else {
				v984 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v984)
				v986 = v970
			}
			if base.Ui64(v986) < base.Ui64(int64(32768)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v1010 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v1010+v986) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1010+v986) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v1010+v986))) = uint8(v925)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v1013 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v1015 = v1013 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1015
				v1018 = int32(264)
				if base.Ui64(int64(32766)) < base.Ui64(v1013) {
					v1037 = v1018
					v1038 = v1015
					v1040 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1040)
					v1042 = v1037
					v1043 = v1038
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v1021 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v1021+v1015) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1021+v1015) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v1021+v1015))) = uint8(v922)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v1024 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v1026 = v1024 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1026
					if base.Ui64(int64(32766)) < base.Ui64(v1024) {
						v1037 = v1018
						v1038 = v1026
						v1040 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1040)
						v1042 = v1037
						v1043 = v1038
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v1030 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v1030+v1026) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1030+v1026) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v1030+v1026))) = uint8(v923)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v1033 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v1035 = v1033 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1035
						v1042 = v1018
						v1043 = v1035
					}
				}
			} else {
				v1037 = int32(264)
				v1038 = v986
				v1040 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1040)
				v1042 = v1037
				v1043 = v1038
			}
			if base.Ui64(int64(32768)) <= base.Ui64(v1043) {
				v1077 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1077)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v1051 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v1054 = v1042 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v1051+v1043) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1051+v1043) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v1051+v1043))) = uint8(v1054)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v1056 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v1058 = v1056 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1058
				v1063 = int32(2)
				if base.Ui64(int64(32767)) < base.Ui64(v1058) {
					v1077 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1077)
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v1068 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v1068+v1058) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1068+v1058) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v1068+v1058))) = uint8(v1063)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v1071 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1071 + int64(1)
				}
			}
		} else {
		}
		m.StepsLeft = __steps
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15806(m *base.Module, l0 int64, l1 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v6 int32
		_ = v6
		var v9 int64
		_ = v9
		var v12 int64
		_ = v12
		var v14 int32
		_ = v14
		var v16 int64
		_ = v16
		var v18 int64
		_ = v18
		var v20 int32
		_ = v20
		var v22 int64
		_ = v22
		var v29 int32
		_ = v29
		var v30 int64
		_ = v30
		var v31 int64
		_ = v31
		var v35 int64
		_ = v35
		var v38 int32
		_ = v38
		var v40 int64
		_ = v40
		var v42 int64
		_ = v42
		var v44 int32
		_ = v44
		var v46 int64
		_ = v46
		var v50 int64
		_ = v50
		var v51 int32
		_ = v51
		var v55 int32
		_ = v55
		var v56 int64
		_ = v56
		var v61 int64
		_ = v61
		var v64 int64
		_ = v64
		var v73 int32
		_ = v73
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v6 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v6) < base.Ui32(l1) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = l1
		} else {
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v9 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v9) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v12 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v14 = int32(33)
			if base.GuardedLinearMemory {
				if uint64(v12+v9) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v12+v9) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v12+v9))) = uint8(v14)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v16 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v18 = v16 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v18
			v22 = v18
		} else {
			v20 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v20)
			v22 = v9
		}
		if base.Ui32(int32(128)) <= base.Ui32(l1) {
			if base.Ui64(int64(32767)) < base.Ui64(v22) {
				v73 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v73)
				m.StepsLeft = __steps
				return
			} else {
				v29 = l1
				v30 = v22
				v31 = base.I64_extend_i32_u(l1)
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if base.Ui64(v30) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v35 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v38 = v29 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v35+v30) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v35+v30) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v35+v30))) = uint8(v38)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v40 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v42 = v40 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v42
						v46 = v42
					} else {
						v44 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v44)
						v46 = v30
					}
					v50 = int64(base.Ui64(v31) >> (uint(int64(7)) % 64))
					v51 = base.I32_wrap_i64(v50)
					if base.B2i32(base.Ui64(v31) < base.Ui64(int64(16384))) == int32(0) {
						v29 = v51
						v30 = v46
						v31 = v50
						continue
					} else {
						break
					}
					break
				}
				v55 = v51
				v56 = v46
				if base.Ui64(int64(32767)) < base.Ui64(v56) {
					v73 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v73)
					m.StepsLeft = __steps
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v61 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v61+v56) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v61+v56) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v61+v56))) = uint8(v55)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v64 + int64(1)
					m.StepsLeft = __steps
					return
				}
			}
		} else {
			v55 = l1
			v56 = v22
			if base.Ui64(int64(32767)) < base.Ui64(v56) {
				v73 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v73)
				m.StepsLeft = __steps
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v61 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v61+v56) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v61+v56) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v61+v56))) = uint8(v55)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v64 + int64(1)
				m.StepsLeft = __steps
				return
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15809(m *base.Module, l0 int64, l1 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v6 int64
		_ = v6
		var v9 int64
		_ = v9
		var v11 int32
		_ = v11
		var v13 int64
		_ = v13
		var v15 int64
		_ = v15
		var v17 int32
		_ = v17
		var v19 int64
		_ = v19
		var v26 int32
		_ = v26
		var v27 int64
		_ = v27
		var v28 int64
		_ = v28
		var v32 int64
		_ = v32
		var v35 int32
		_ = v35
		var v37 int64
		_ = v37
		var v39 int64
		_ = v39
		var v41 int32
		_ = v41
		var v43 int64
		_ = v43
		var v47 int64
		_ = v47
		var v48 int32
		_ = v48
		var v52 int32
		_ = v52
		var v53 int64
		_ = v53
		var v58 int64
		_ = v58
		var v61 int64
		_ = v61
		var v70 int32
		_ = v70
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v6 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v6) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v9 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v11 = int32(253)
			if base.GuardedLinearMemory {
				if uint64(v9+v6) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v9+v6) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v9+v6))) = uint8(v11)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v13 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v15 = v13 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v15
			v19 = v15
		} else {
			v17 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v17)
			v19 = v6
		}
		if base.Ui32(int32(128)) <= base.Ui32(l1) {
			if base.Ui64(int64(32767)) < base.Ui64(v19) {
				v70 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v70)
				m.StepsLeft = __steps
				return
			} else {
				v26 = l1
				v27 = v19
				v28 = base.I64_extend_i32_u(l1)
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if base.Ui64(v27) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v32 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v35 = v26 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v32+v27) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v32+v27) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v32+v27))) = uint8(v35)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v37 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v39 = v37 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v39
						v43 = v39
					} else {
						v41 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v41)
						v43 = v27
					}
					v47 = int64(base.Ui64(v28) >> (uint(int64(7)) % 64))
					v48 = base.I32_wrap_i64(v47)
					if base.B2i32(base.Ui64(v28) < base.Ui64(int64(16384))) == int32(0) {
						v26 = v48
						v27 = v43
						v28 = v47
						continue
					} else {
						break
					}
					break
				}
				v52 = v48
				v53 = v43
				if base.Ui64(int64(32767)) < base.Ui64(v53) {
					v70 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v70)
					m.StepsLeft = __steps
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v58 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v58+v53) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v58+v53) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v58+v53))) = uint8(v52)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v61 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v61 + int64(1)
					m.StepsLeft = __steps
					return
				}
			}
		} else {
			v52 = l1
			v53 = v19
			if base.Ui64(int64(32767)) < base.Ui64(v53) {
				v70 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v70)
				m.StepsLeft = __steps
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v58 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v58+v53) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v58+v53) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v58+v53))) = uint8(v52)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v61 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v61 + int64(1)
				m.StepsLeft = __steps
				return
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15816(m *base.Module, l0 int64, l1 int32) {
	{
		mBase := m.M
		_ = mBase
		var v8 int32
		_ = v8
		var v9 int32
		_ = v9
		var v12 int64
		_ = v12
		var v15 int64
		_ = v15
		var v17 int32
		_ = v17
		var v19 int64
		_ = v19
		var v21 int64
		_ = v21
		var v23 int32
		_ = v23
		var v25 int64
		_ = v25
		var v32 int64
		_ = v32
		var v35 int32
		_ = v35
		var v37 int64
		_ = v37
		var v39 int64
		_ = v39
		var v43 int64
		_ = v43
		var v44 int32
		_ = v44
		var v47 int64
		_ = v47
		var v50 int64
		_ = v50
		var v56 int32
		_ = v56
		v8 = l1&int32(255) + int32(79)
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v9 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v9) < base.Ui32(v8) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v8
		} else {
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v12 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v12) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v15 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v17 = int32(33)
			if base.GuardedLinearMemory {
				if uint64(v15+v12) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v15+v12) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v15+v12))) = uint8(v17)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v19 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v21 = v19 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v21
			v25 = v21
		} else {
			v23 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v23)
			v25 = v12
		}
		if base.Ui32(int32(49)) <= base.Ui32(l1&int32(255)) {
			if base.Ui64(int64(32768)) <= base.Ui64(v25) {
				v56 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v56)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v32 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v35 = v8 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v32+v25) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v32+v25) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v32+v25))) = uint8(v35)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v37 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v39 = v37 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v39
				v43 = v39
				v44 = int32(base.Ui32(v8) >> (uint(int32(7)) % 32))
				if base.Ui64(int64(32767)) < base.Ui64(v43) {
					v56 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v56)
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v47 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v47+v43) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v47+v43) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v47+v43))) = uint8(v44)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v50 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v50 + int64(1)
					return
				}
			}
		} else {
			v43 = v25
			v44 = v8
			if base.Ui64(int64(32767)) < base.Ui64(v43) {
				v56 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v56)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v47 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v47+v43) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v47+v43) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v47+v43))) = uint8(v44)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v50 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v50 + int64(1)
				return
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15818(m *base.Module, l0 int64, l1 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v6 int64
		_ = v6
		var v9 int64
		_ = v9
		var v11 int32
		_ = v11
		var v13 int64
		_ = v13
		var v15 int64
		_ = v15
		var v17 int32
		_ = v17
		var v19 int64
		_ = v19
		var v21 int32
		_ = v21
		var v29 int32
		_ = v29
		var v30 int64
		_ = v30
		var v31 int64
		_ = v31
		var v32 int32
		_ = v32
		var v35 int64
		_ = v35
		var v38 int32
		_ = v38
		var v41 int64
		_ = v41
		var v44 int32
		_ = v44
		var v46 int64
		_ = v46
		var v48 int64
		_ = v48
		var v50 int32
		_ = v50
		var v52 int64
		_ = v52
		var v53 int32
		_ = v53
		var v55 int32
		_ = v55
		var v59 int32
		_ = v59
		var v60 int64
		_ = v60
		var v65 int64
		_ = v65
		var v68 int32
		_ = v68
		var v70 int64
		_ = v70
		var v74 int32
		_ = v74
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v6 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v6) <= base.Ui64(int64(32767)) {
			goto L2
		} else {
			goto L3
		}
	L1:
		;
		v21 = l1 & int32(64)
		if base.B2i32(v21 == int32(0))&base.B2i32(base.Ui32(l1) <= base.Ui32(int32(127))) != 0 {
			v59 = l1
			v60 = v19
			goto L5
		} else {
			goto L6
		}
	L2:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v9 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v11 = int32(65)
		if base.GuardedLinearMemory {
			if uint64(v9+v6) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v9+v6) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v9+v6))) = uint8(v11)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v13 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v15 = v13 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v15
		v19 = v15
		goto L1
	L3:
		;
		goto L4
	L4:
		;
		v17 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v17)
		v19 = v6
		goto L1
	L5:
		;
		if base.Ui64(v60) <= base.Ui64(int64(32767)) {
			goto L19
		} else {
			goto L20
		}
	L6:
		;
		v29 = l1
		v30 = v19
		v31 = base.I64_extend_i32_s(l1)
		v32 = v21
		goto L7
	L7:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		v35 = v31 >> (uint(int64(7)) % 64)
		if v35 == int64(-1) {
			goto L9
		} else {
			goto L10
		}
	L8:
		;
		v59 = v53
		v60 = v52
		goto L5
	L9:
		;
		v38 = v32
		goto L11
	L10:
		;
		v38 = int32(0)
		goto L11
	L11:
		;
		if v38 != 0 {
			v59 = v29
			v60 = v30
			goto L5
		} else {
			goto L12
		}
	L12:
		;
		if base.Ui64(v30) <= base.Ui64(int64(32767)) {
			goto L14
		} else {
			goto L15
		}
	L13:
		;
		v53 = base.I32_wrap_i64(v35)
		v55 = v53 & int32(64)
		if base.Ui64(int64(127)) < base.Ui64(v35) {
			v29 = v53
			v30 = v52
			v31 = v35
			v32 = v55
			goto L7
		} else {
			goto L17
		}
	L14:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v41 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v44 = v29 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v41+v30) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v41+v30) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v41+v30))) = uint8(v44)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v46 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v48 = v46 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v48
		v52 = v48
		goto L13
	L15:
		;
		goto L16
	L16:
		;
		v50 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v50)
		v52 = v30
		goto L13
	L17:
		;
		if v55 != 0 {
			v29 = v53
			v30 = v52
			v31 = v35
			v32 = v55
			goto L7
		} else {
			goto L18
		}
	L18:
		;
		goto L8
	L19:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v65 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v68 = v59 & int32(127)
		if base.GuardedLinearMemory {
			if uint64(v65+v60) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v65+v60) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v65+v60))) = uint8(v68)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v70 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v70 + int64(1)
		m.StepsLeft = __steps
		return
	L20:
		;
		goto L21
	L21:
		;
		v74 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
		m.StepsLeft = __steps
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15819(m *base.Module, l0 int64, l1 int32) {
	{
		mBase := m.M
		_ = mBase
		var v8 int32
		_ = v8
		var v16 int32
		_ = v16
		var v17 int32
		_ = v17
		var v23 int32
		_ = v23
		var v29 int32
		_ = v29
		var v35 int32
		_ = v35
		var v38 int32
		_ = v38
		var v39 int32
		_ = v39
		var v42 int32
		_ = v42
		var v47 int32
		_ = v47
		var v48 int32
		_ = v48
		var v51 int32
		_ = v51
		var v56 int32
		_ = v56
		var v57 int32
		_ = v57
		var v60 int32
		_ = v60
		if l1&int32(2145443840) != int32(448806912) {
			v8 = int32(0)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 4 || uint64(l0) > memSize-4 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0))) = v8
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 2 || uint64(l0+int64(4)) > memSize-2 {
					goto trapMem
				}
			}
			*(*uint16)(unsafe.Add(mBase, uint64(l0+int64(4)))) = uint16(v8)
			return
		} else {
			v16 = int32(3)
			v17 = int32(base.Ui32(l1)>>(uint(int32(10))%32)) & v16
			if base.B2i32(v17 == v16) != base.B2i32(l1 < int32(0)) {
				v23 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 4 || uint64(l0) > memSize-4 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0))) = v23
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(l0+int64(4)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(l0+int64(4)))) = uint16(v23)
				return
			} else {
				v29 = int32(1)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 6 || uint64(l0) > memSize-6 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+5)) = uint8(v29)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(l0) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+1)) = uint8(v17)
				v35 = int32(base.Ui32(l1)>>(uint(int32(12))%32)) & v29
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(l0) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0))) = uint8(v35)
				v38 = int32(31)
				v39 = l1 & v38
				if v39 == v38 {
					v42 = int32(32)
				} else {
					v42 = v39
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 3 || uint64(l0) > memSize-3 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+2)) = uint8(v42)
				v47 = int32(31)
				v48 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v47
				if v48 == v47 {
					v51 = int32(32)
				} else {
					v51 = v48
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 5 || uint64(l0) > memSize-5 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+4)) = uint8(v51)
				v56 = int32(31)
				v57 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v56
				if v57 == v56 {
					v60 = int32(32)
				} else {
					v60 = v57
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 4 || uint64(l0) > memSize-4 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+3)) = uint8(v60)
				return
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15821(m *base.Module, l0 int64, l1 int64) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v6 int64
		_ = v6
		var v9 int64
		_ = v9
		var v11 int32
		_ = v11
		var v13 int64
		_ = v13
		var v15 int64
		_ = v15
		var v17 int32
		_ = v17
		var v19 int64
		_ = v19
		var v20 int32
		_ = v20
		var v22 int32
		_ = v22
		var v29 int64
		_ = v29
		var v30 int64
		_ = v30
		var v31 int32
		_ = v31
		var v32 int32
		_ = v32
		var v35 int64
		_ = v35
		var v38 int32
		_ = v38
		var v41 int64
		_ = v41
		var v44 int32
		_ = v44
		var v46 int64
		_ = v46
		var v48 int64
		_ = v48
		var v50 int32
		_ = v50
		var v52 int64
		_ = v52
		var v53 int32
		_ = v53
		var v55 int32
		_ = v55
		var v60 int64
		_ = v60
		var v61 int32
		_ = v61
		var v65 int64
		_ = v65
		var v68 int32
		_ = v68
		var v70 int64
		_ = v70
		var v74 int32
		_ = v74
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v6 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v6) <= base.Ui64(int64(32767)) {
			goto L2
		} else {
			goto L3
		}
	L1:
		;
		v20 = base.I32_wrap_i64(l1)
		v22 = v20 & int32(64)
		if base.B2i32(v22 == int32(0))&base.B2i32(base.Ui64(l1) <= base.Ui64(int64(127))) != 0 {
			v60 = v19
			v61 = v20
			goto L5
		} else {
			goto L6
		}
	L2:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v9 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v11 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v9+v6) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v9+v6) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v9+v6))) = uint8(v11)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v13 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v15 = v13 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v15
		v19 = v15
		goto L1
	L3:
		;
		goto L4
	L4:
		;
		v17 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v17)
		v19 = v6
		goto L1
	L5:
		;
		if base.Ui64(v60) <= base.Ui64(int64(32767)) {
			goto L19
		} else {
			goto L20
		}
	L6:
		;
		v29 = l1
		v30 = v19
		v31 = v20
		v32 = v22
		goto L7
	L7:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		v35 = v29 >> (uint(int64(7)) % 64)
		if v35 == int64(-1) {
			goto L9
		} else {
			goto L10
		}
	L8:
		;
		v60 = v52
		v61 = v53
		goto L5
	L9:
		;
		v38 = v32
		goto L11
	L10:
		;
		v38 = int32(0)
		goto L11
	L11:
		;
		if v38 != 0 {
			v60 = v30
			v61 = v31
			goto L5
		} else {
			goto L12
		}
	L12:
		;
		if base.Ui64(v30) <= base.Ui64(int64(32767)) {
			goto L14
		} else {
			goto L15
		}
	L13:
		;
		v53 = base.I32_wrap_i64(v35)
		v55 = v53 & int32(64)
		if base.Ui64(int64(127)) < base.Ui64(v35) {
			v29 = v35
			v30 = v52
			v31 = v53
			v32 = v55
			goto L7
		} else {
			goto L17
		}
	L14:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v41 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v44 = v31 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v41+v30) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v41+v30) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v41+v30))) = uint8(v44)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v46 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v48 = v46 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v48
		v52 = v48
		goto L13
	L15:
		;
		goto L16
	L16:
		;
		v50 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v50)
		v52 = v30
		goto L13
	L17:
		;
		if v55 != 0 {
			v29 = v35
			v30 = v52
			v31 = v53
			v32 = v55
			goto L7
		} else {
			goto L18
		}
	L18:
		;
		goto L8
	L19:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v65 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v68 = v61 & int32(127)
		if base.GuardedLinearMemory {
			if uint64(v65+v60) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v65+v60) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v65+v60))) = uint8(v68)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v70 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v70 + int64(1)
		m.StepsLeft = __steps
		return
	L20:
		;
		goto L21
	L21:
		;
		v74 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
		m.StepsLeft = __steps
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15836(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	{
		__steps := m.StepsLeft
		_ = __steps
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		mBase := m.M
		_ = mBase
		var v8 int64
		_ = v8
		var v10 int64
		_ = v10
		var v22 int32
		_ = v22
		var v23 int32
		_ = v23
		var v26 int32
		_ = v26
		var v29 int32
		_ = v29
		var v31 int32
		_ = v31
		var v35 int32
		_ = v35
		var v44 int64
		_ = v44
		v8 = m.G0
		v10 = v8 - int64(32)
		m.G0 = v10
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 264 || uint64(l0) > memSize-264 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+256)) = l3
		if base.GuardedLinearMemory {
			if uint64(v10) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 24 || uint64(v10) > memSize-24 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(v10)+16)) = l1
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(v10) > memSize-8 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(v10))) = l0
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(v10) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(v10)+8)) = l1 + int64(72)
		m.StepsLeft = __steps - 1
		Fn15674(m, v10+int64(28), v10, base.I32_wrap_i64(l2))
		mBase = m.M
		__steps = m.StepsLeft
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 30 || uint64(v10) > memSize-30 {
				goto trapMem
			}
		}
		v22 = int32(*(*uint16)(unsafe.Add(mBase, uint64(v10)+28)))
		if v22 != 0 {
			v35 = int32(2)
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 31 || uint64(v10) > memSize-31 {
					goto trapMem
				}
			}
			v23 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v10)+30)))
			if v23 != 0 {
				if base.GuardedLinearMemory {
					if uint64(l1) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 84 || uint64(l1) > memSize-84 {
						goto trapMem
					}
				}
				v26 = *(*int32)(unsafe.Add(mBase, uint64(l1)+80))
				if v26 == int32(256) {
					v29 = int32(5)
				} else {
					v29 = int32(3)
				}
				v35 = v29
			} else {
				if base.GuardedLinearMemory {
					if uint64(l1) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 128 || uint64(l1) > memSize-128 {
						goto trapMem
					}
				}
				v31 = *(*int32)(unsafe.Add(mBase, uint64(l1)+124))
				if v31 != 0 {
					v35 = int32(4)
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 264 || uint64(l0) > memSize-264 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+256)) = int64(0)
					v35 = int32(0)
				}
			}
		}
		m.G0 = v10 + int64(32)
		switch v35 & int32(255) {
		case 0:
			v44 = int64(0)
			m.StepsLeft = __steps
			return v44
		default:
			m.StepsLeft = __steps
			return int64(1)
		case 4:
			if base.GuardedLinearMemory {
				if uint64(l1) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 128 || uint64(l1) > memSize-128 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l1)+124)) = int32(0)
			v44 = int64(2)
			m.StepsLeft = __steps
			return v44
		}
	}
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15841(m *base.Module, l0 int64, l1 int32) {
	{
		mBase := m.M
		_ = mBase
		var v8 int32
		_ = v8
		var v9 int32
		_ = v9
		var v12 int64
		_ = v12
		var v15 int64
		_ = v15
		var v17 int32
		_ = v17
		var v19 int64
		_ = v19
		var v21 int64
		_ = v21
		var v25 int64
		_ = v25
		var v28 int64
		_ = v28
		var v34 int32
		_ = v34
		v8 = l1&int32(31) + int32(79)
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v9 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v9) < base.Ui32(v8) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v8
		} else {
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v12 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v12) {
			v34 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v34)
			return
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v15 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v17 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v15+v12) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v15+v12) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v15+v12))) = uint8(v17)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v19 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v21 = v19 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v21
			if base.Ui64(int64(32766)) < base.Ui64(v19) {
				v34 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v34)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v25 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v25+v21) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v25+v21) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v25+v21))) = uint8(v8)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v28 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v28 + int64(1)
				return
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15843(m *base.Module, l0 int64, l1 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v6 int64
		_ = v6
		var v9 int64
		_ = v9
		var v11 int32
		_ = v11
		var v13 int64
		_ = v13
		var v15 int64
		_ = v15
		var v17 int32
		_ = v17
		var v19 int64
		_ = v19
		var v30 int32
		_ = v30
		var v31 int64
		_ = v31
		var v32 int64
		_ = v32
		var v36 int64
		_ = v36
		var v39 int32
		_ = v39
		var v41 int64
		_ = v41
		var v43 int64
		_ = v43
		var v45 int32
		_ = v45
		var v47 int64
		_ = v47
		var v51 int64
		_ = v51
		var v52 int32
		_ = v52
		var v56 int32
		_ = v56
		var v57 int64
		_ = v57
		var v62 int64
		_ = v62
		var v65 int64
		_ = v65
		var v74 int32
		_ = v74
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v6 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v6) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v9 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v11 = int32(253)
			if base.GuardedLinearMemory {
				if uint64(v9+v6) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v9+v6) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v9+v6))) = uint8(v11)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v13 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v15 = v13 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v15
			v19 = v15
		} else {
			v17 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v17)
			v19 = v6
		}
		if base.Ui32(int32(128)) <= base.Ui32(l1&int32(65535)) {
			if base.Ui64(int64(32767)) < base.Ui64(v19) {
				v74 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
				m.StepsLeft = __steps
				return
			} else {
				v30 = l1
				v31 = v19
				v32 = base.I64_extend_i32_u(l1) & int64(65535)
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if base.Ui64(v31) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v36 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v39 = v30 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v36+v31) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v36+v31) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v36+v31))) = uint8(v39)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v41 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v43 = v41 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v43
						v47 = v43
					} else {
						v45 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v45)
						v47 = v31
					}
					v51 = int64(base.Ui64(v32) >> (uint(int64(7)) % 64))
					v52 = base.I32_wrap_i64(v51)
					if base.B2i32(base.Ui64(v32) < base.Ui64(int64(16384))) == int32(0) {
						v30 = v52
						v31 = v47
						v32 = v51
						continue
					} else {
						break
					}
					break
				}
				v56 = v52
				v57 = v47
				if base.Ui64(int64(32767)) < base.Ui64(v57) {
					v74 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
					m.StepsLeft = __steps
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v62 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v62+v57) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v62+v57) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v62+v57))) = uint8(v56)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v65 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v65 + int64(1)
					m.StepsLeft = __steps
					return
				}
			}
		} else {
			v56 = l1
			v57 = v19
			if base.Ui64(int64(32767)) < base.Ui64(v57) {
				v74 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
				m.StepsLeft = __steps
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v62 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v62+v57) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v62+v57) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v62+v57))) = uint8(v56)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v65 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v65 + int64(1)
				m.StepsLeft = __steps
				return
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15844(m *base.Module, l0 int64, l1 int32, l2 int32) {
	{
		mBase := m.M
		_ = mBase
		var v10 int32
		_ = v10
		var v11 int32
		_ = v11
		var v17 int64
		_ = v17
		var v20 int64
		_ = v20
		var v22 int32
		_ = v22
		var v24 int64
		_ = v24
		var v26 int64
		_ = v26
		var v30 int64
		_ = v30
		var v32 int32
		_ = v32
		var v34 int64
		_ = v34
		var v36 int32
		_ = v36
		var v38 int64
		_ = v38
		var v40 int64
		_ = v40
		var v44 int64
		_ = v44
		var v46 int32
		_ = v46
		var v48 int64
		_ = v48
		var v50 int64
		_ = v50
		var v54 int64
		_ = v54
		var v56 int32
		_ = v56
		var v58 int64
		_ = v58
		var v60 int64
		_ = v60
		var v64 int64
		_ = v64
		var v66 int32
		_ = v66
		var v68 int64
		_ = v68
		var v70 int64
		_ = v70
		var v72 int64
		_ = v72
		var v74 int32
		_ = v74
		var v76 int64
		_ = v76
		var v81 int32
		_ = v81
		var v82 int32
		_ = v82
		var v87 int64
		_ = v87
		var v89 int32
		_ = v89
		var v91 int64
		_ = v91
		var v93 int64
		_ = v93
		var v95 int32
		_ = v95
		var v97 int64
		_ = v97
		var v104 int64
		_ = v104
		var v107 int32
		_ = v107
		var v109 int64
		_ = v109
		var v111 int64
		_ = v111
		var v115 int64
		_ = v115
		var v116 int32
		_ = v116
		var v119 int64
		_ = v119
		var v122 int64
		_ = v122
		var v128 int32
		_ = v128
		var v132 int64
		_ = v132
		var v135 int64
		_ = v135
		var v137 int32
		_ = v137
		var v139 int64
		_ = v139
		var v141 int64
		_ = v141
		var v143 int32
		_ = v143
		var v145 int64
		_ = v145
		var v152 int64
		_ = v152
		var v155 int32
		_ = v155
		var v157 int64
		_ = v157
		var v159 int64
		_ = v159
		var v163 int32
		_ = v163
		var v164 int64
		_ = v164
		var v167 int64
		_ = v167
		var v170 int64
		_ = v170
		var v176 int32
		_ = v176
		if l2&int32(1) != 0 {
			v10 = l1&int32(255) + int32(79)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			v11 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
			if base.Ui32(v10) <= base.Ui32(v11) {
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v10
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v132 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(v132) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v135 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v137 = int32(33)
				if base.GuardedLinearMemory {
					if uint64(v135+v132) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v135+v132) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v135+v132))) = uint8(v137)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v139 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v141 = v139 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v141
				v145 = v141
			} else {
				v143 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v143)
				v145 = v132
			}
			if base.Ui32(int32(49)) <= base.Ui32(l1&int32(255)) {
				if base.Ui64(int64(32768)) <= base.Ui64(v145) {
					v176 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v176)
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v152 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v155 = v10 | int32(128)
					if base.GuardedLinearMemory {
						if uint64(v152+v145) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v152+v145) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v152+v145))) = uint8(v155)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v157 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v159 = v157 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v159
					v163 = int32(base.Ui32(v10) >> (uint(int32(7)) % 32))
					v164 = v159
					if base.Ui64(int64(32767)) < base.Ui64(v164) {
						v176 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v176)
						return
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v167 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v167+v164) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v167+v164) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v167+v164))) = uint8(v163)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v170 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v170 + int64(1)
						return
					}
				}
			} else {
				v163 = v10
				v164 = v145
				if base.Ui64(int64(32767)) < base.Ui64(v164) {
					v176 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v176)
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v167 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v167+v164) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v167+v164) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v167+v164))) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v170 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v170 + int64(1)
					return
				}
			}
		} else {
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v17 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(v17) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v20 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v22 = int32(66)
				if base.GuardedLinearMemory {
					if uint64(v20+v17) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v20+v17) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v20+v17))) = uint8(v22)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v24 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v26 = v24 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v26
				if base.Ui64(v24) < base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v34 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v36 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v34+v26) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v34+v26) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v34+v26))) = uint8(v36)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v38 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v40 = v38 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v40
					if base.Ui64(int64(32766)) < base.Ui64(v38) {
						v72 = v40
						v74 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
						v76 = v72
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v44 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v46 = int32(253)
						if base.GuardedLinearMemory {
							if uint64(v44+v40) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v44+v40) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v44+v40))) = uint8(v46)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v48 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v50 = v48 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v50
						if base.Ui64(int64(32766)) < base.Ui64(v48) {
							v72 = v50
							v74 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
							v76 = v72
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v54 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v56 = int32(30)
							if base.GuardedLinearMemory {
								if uint64(v54+v50) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v54+v50) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v54+v50))) = uint8(v56)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v58 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v60 = v58 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v60
							if base.Ui64(int64(32766)) < base.Ui64(v58) {
								v72 = v60
								v74 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
								v76 = v72
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v66 = int32(1)
								if base.GuardedLinearMemory {
									if uint64(v64+v60) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v64+v60) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v64+v60))) = uint8(v66)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v68 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v70 = v68 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v70
								v76 = v70
							}
						}
					}
				} else {
					v30 = v26
					v32 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v32)
					v72 = v30
					v74 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
					v76 = v72
				}
			} else {
				v30 = v17
				v32 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v32)
				v72 = v30
				v74 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
				v76 = v72
			}
			v81 = l1&int32(255) + int32(79)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			v82 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
			if base.Ui32(v82) < base.Ui32(v81) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v81
			} else {
			}
			if base.Ui64(v76) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v87 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v89 = int32(33)
				if base.GuardedLinearMemory {
					if uint64(v87+v76) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v87+v76) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v87+v76))) = uint8(v89)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v91 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v93 = v91 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v93
				v97 = v93
			} else {
				v95 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v95)
				v97 = v76
			}
			if base.Ui32(int32(49)) <= base.Ui32(l1&int32(255)) {
				if base.Ui64(int64(32768)) <= base.Ui64(v97) {
					v128 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v128)
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v104 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v107 = v81 | int32(128)
					if base.GuardedLinearMemory {
						if uint64(v104+v97) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v104+v97) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v104+v97))) = uint8(v107)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v109 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v111 = v109 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v111
					v115 = v111
					v116 = int32(base.Ui32(v81) >> (uint(int32(7)) % 32))
					if base.Ui64(int64(32767)) < base.Ui64(v115) {
						v128 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v128)
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v119 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v119+v115) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v119+v115) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v119+v115))) = uint8(v116)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v122 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v122 + int64(1)
					}
				}
			} else {
				v115 = v97
				v116 = v81
				if base.Ui64(int64(32767)) < base.Ui64(v115) {
					v128 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v128)
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v119 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v119+v115) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v119+v115) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v119+v115))) = uint8(v116)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v122 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v122 + int64(1)
				}
			}
			return
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15846(m *base.Module, l0 int64, l1 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v6 int32
		_ = v6
		var v9 int64
		_ = v9
		var v12 int64
		_ = v12
		var v14 int32
		_ = v14
		var v16 int64
		_ = v16
		var v18 int64
		_ = v18
		var v20 int32
		_ = v20
		var v22 int64
		_ = v22
		var v29 int32
		_ = v29
		var v30 int64
		_ = v30
		var v31 int64
		_ = v31
		var v35 int64
		_ = v35
		var v38 int32
		_ = v38
		var v40 int64
		_ = v40
		var v42 int64
		_ = v42
		var v44 int32
		_ = v44
		var v46 int64
		_ = v46
		var v50 int64
		_ = v50
		var v51 int32
		_ = v51
		var v55 int32
		_ = v55
		var v56 int64
		_ = v56
		var v61 int64
		_ = v61
		var v64 int64
		_ = v64
		var v73 int32
		_ = v73
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v6 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v6) < base.Ui32(l1) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = l1
		} else {
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v9 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v9) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v12 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v14 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v12+v9) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v12+v9) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v12+v9))) = uint8(v14)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v16 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v18 = v16 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v18
			v22 = v18
		} else {
			v20 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v20)
			v22 = v9
		}
		if base.Ui32(int32(128)) <= base.Ui32(l1) {
			if base.Ui64(int64(32767)) < base.Ui64(v22) {
				v73 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v73)
				m.StepsLeft = __steps
				return
			} else {
				v29 = l1
				v30 = v22
				v31 = base.I64_extend_i32_u(l1)
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if base.Ui64(v30) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v35 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v38 = v29 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v35+v30) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v35+v30) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v35+v30))) = uint8(v38)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v40 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v42 = v40 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v42
						v46 = v42
					} else {
						v44 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v44)
						v46 = v30
					}
					v50 = int64(base.Ui64(v31) >> (uint(int64(7)) % 64))
					v51 = base.I32_wrap_i64(v50)
					if base.B2i32(base.Ui64(v31) < base.Ui64(int64(16384))) == int32(0) {
						v29 = v51
						v30 = v46
						v31 = v50
						continue
					} else {
						break
					}
					break
				}
				v55 = v51
				v56 = v46
				if base.Ui64(int64(32767)) < base.Ui64(v56) {
					v73 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v73)
					m.StepsLeft = __steps
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v61 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v61+v56) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v61+v56) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v61+v56))) = uint8(v55)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v64 + int64(1)
					m.StepsLeft = __steps
					return
				}
			}
		} else {
			v55 = l1
			v56 = v22
			if base.Ui64(int64(32767)) < base.Ui64(v56) {
				v73 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v73)
				m.StepsLeft = __steps
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v61 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v61+v56) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v61+v56) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v61+v56))) = uint8(v55)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v64 + int64(1)
				m.StepsLeft = __steps
				return
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15862(m *base.Module, l0 int64, l1 int64, l2 int32) {
	{
		mBase := m.M
		_ = mBase
		var v10 int32
		_ = v10
		var v11 int32
		_ = v11
		var v12 int32
		_ = v12
		var v16 int32
		_ = v16
		var v17 int32
		_ = v17
		var v20 int64
		_ = v20
		var v23 int64
		_ = v23
		var v25 int32
		_ = v25
		var v27 int64
		_ = v27
		var v29 int64
		_ = v29
		var v33 int64
		_ = v33
		var v36 int64
		_ = v36
		var v42 int32
		_ = v42
		var v48 int32
		_ = v48
		var v51 int64
		_ = v51
		var v56 int64
		_ = v56
		var v59 int64
		_ = v59
		var v61 int32
		_ = v61
		var v63 int64
		_ = v63
		var v65 int64
		_ = v65
		var v73 int64
		_ = v73
		var v75 int32
		_ = v75
		var v77 int64
		_ = v77
		var v79 int64
		_ = v79
		var v82 int64
		_ = v82
		var v86 int64
		_ = v86
		var v88 int32
		_ = v88
		var v90 int64
		_ = v90
		var v93 int64
		_ = v93
		var v95 int64
		_ = v95
		var v99 int64
		_ = v99
		var v102 int64
		_ = v102
		var v104 int64
		_ = v104
		var v106 int64
		_ = v106
		var v112 int32
		_ = v112
		var v114 int64
		_ = v114
		var v117 int64
		_ = v117
		var v119 int64
		_ = v119
		var v121 int64
		_ = v121
		var v125 int64
		_ = v125
		var v128 int64
		_ = v128
		var v130 int64
		_ = v130
		var v132 int64
		_ = v132
		var v138 int32
		_ = v138
		var v140 int64
		_ = v140
		var v143 int64
		_ = v143
		var v145 int64
		_ = v145
		var v147 int64
		_ = v147
		var v151 int64
		_ = v151
		var v154 int64
		_ = v154
		var v156 int64
		_ = v156
		var v158 int64
		_ = v158
		var v164 int32
		_ = v164
		var v166 int64
		_ = v166
		var v169 int64
		_ = v169
		var v171 int64
		_ = v171
		var v173 int64
		_ = v173
		var v179 int32
		_ = v179
		var v181 int64
		_ = v181
		var v184 int64
		_ = v184
		var v186 int64
		_ = v186
		var v188 int64
		_ = v188
		var v194 int64
		_ = v194
		var v196 int32
		_ = v196
		var v198 int64
		_ = v198
		var v201 int64
		_ = v201
		var v203 int64
		_ = v203
		var v207 int32
		_ = v207
		var v209 int64
		_ = v209
		var v212 int64
		_ = v212
		var v214 int64
		_ = v214
		var v216 int64
		_ = v216
		var v222 int32
		_ = v222
		var v224 int64
		_ = v224
		var v227 int64
		_ = v227
		var v229 int64
		_ = v229
		var v231 int64
		_ = v231
		var v237 int32
		_ = v237
		var v239 int64
		_ = v239
		var v242 int64
		_ = v242
		var v244 int64
		_ = v244
		var v246 int64
		_ = v246
		var v252 int32
		_ = v252
		var v254 int64
		_ = v254
		var v257 int64
		_ = v257
		var v259 int64
		_ = v259
		var v261 int64
		_ = v261
		var v267 int32
		_ = v267
		var v269 int64
		_ = v269
		var v272 int64
		_ = v272
		var v274 int64
		_ = v274
		var v276 int64
		_ = v276
		var v282 int32
		_ = v282
		var v284 int64
		_ = v284
		var v287 int64
		_ = v287
		var v289 int64
		_ = v289
		var v291 int64
		_ = v291
		var v297 int32
		_ = v297
		var v299 int64
		_ = v299
		var v302 int64
		_ = v302
		var v304 int64
		_ = v304
		var v314 int32
		_ = v314
		var v318 int64
		_ = v318
		var v323 int64
		_ = v323
		var v327 int64
		_ = v327
		var v330 int64
		_ = v330
		var v332 int32
		_ = v332
		var v334 int64
		_ = v334
		var v336 int64
		_ = v336
		var v344 int64
		_ = v344
		var v346 int32
		_ = v346
		var v348 int64
		_ = v348
		var v350 int64
		_ = v350
		var v353 int64
		_ = v353
		var v357 int64
		_ = v357
		var v359 int32
		_ = v359
		var v361 int64
		_ = v361
		var v364 int64
		_ = v364
		var v366 int64
		_ = v366
		var v370 int64
		_ = v370
		var v373 int64
		_ = v373
		var v375 int64
		_ = v375
		var v377 int64
		_ = v377
		var v383 int32
		_ = v383
		var v385 int64
		_ = v385
		var v388 int64
		_ = v388
		var v390 int64
		_ = v390
		var v392 int64
		_ = v392
		var v396 int64
		_ = v396
		var v399 int64
		_ = v399
		var v401 int64
		_ = v401
		var v403 int64
		_ = v403
		var v409 int32
		_ = v409
		var v411 int64
		_ = v411
		var v414 int64
		_ = v414
		var v416 int64
		_ = v416
		var v418 int64
		_ = v418
		var v422 int64
		_ = v422
		var v425 int64
		_ = v425
		var v427 int64
		_ = v427
		var v429 int64
		_ = v429
		var v435 int32
		_ = v435
		var v437 int64
		_ = v437
		var v440 int64
		_ = v440
		var v442 int64
		_ = v442
		var v444 int64
		_ = v444
		var v450 int32
		_ = v450
		var v452 int64
		_ = v452
		var v455 int64
		_ = v455
		var v457 int64
		_ = v457
		var v459 int64
		_ = v459
		var v465 int64
		_ = v465
		var v467 int32
		_ = v467
		var v469 int64
		_ = v469
		var v472 int64
		_ = v472
		var v474 int64
		_ = v474
		var v478 int32
		_ = v478
		var v480 int64
		_ = v480
		var v483 int64
		_ = v483
		var v485 int64
		_ = v485
		var v487 int64
		_ = v487
		var v493 int32
		_ = v493
		var v495 int64
		_ = v495
		var v498 int64
		_ = v498
		var v500 int64
		_ = v500
		var v502 int64
		_ = v502
		var v508 int32
		_ = v508
		var v510 int64
		_ = v510
		var v513 int64
		_ = v513
		var v515 int64
		_ = v515
		var v517 int64
		_ = v517
		var v523 int32
		_ = v523
		var v525 int64
		_ = v525
		var v528 int64
		_ = v528
		var v530 int64
		_ = v530
		var v532 int64
		_ = v532
		var v538 int32
		_ = v538
		var v540 int64
		_ = v540
		var v543 int64
		_ = v543
		var v545 int64
		_ = v545
		var v547 int64
		_ = v547
		var v553 int32
		_ = v553
		var v555 int64
		_ = v555
		var v558 int64
		_ = v558
		var v560 int64
		_ = v560
		var v562 int64
		_ = v562
		var v568 int32
		_ = v568
		var v570 int64
		_ = v570
		var v573 int64
		_ = v573
		var v575 int64
		_ = v575
		var v585 int64
		_ = v585
		var v589 int64
		_ = v589
		var v592 int64
		_ = v592
		var v594 int32
		_ = v594
		var v596 int64
		_ = v596
		var v598 int64
		_ = v598
		var v606 int64
		_ = v606
		var v608 int32
		_ = v608
		var v610 int64
		_ = v610
		var v612 int64
		_ = v612
		var v615 int64
		_ = v615
		var v620 int64
		_ = v620
		var v621 int32
		_ = v621
		var v623 int64
		_ = v623
		var v625 int32
		_ = v625
		var v627 int64
		_ = v627
		var v629 int64
		_ = v629
		var v633 int64
		_ = v633
		var v635 int32
		_ = v635
		var v637 int64
		_ = v637
		var v639 int64
		_ = v639
		var v643 int64
		_ = v643
		var v645 int32
		_ = v645
		var v647 int64
		_ = v647
		var v649 int64
		_ = v649
		var v655 int32
		_ = v655
		var v657 int64
		_ = v657
		var v659 int32
		_ = v659
		var v661 int64
		_ = v661
		var v663 int64
		_ = v663
		var v667 int64
		_ = v667
		var v669 int32
		_ = v669
		var v671 int64
		_ = v671
		var v673 int64
		_ = v673
		var v677 int64
		_ = v677
		var v679 int32
		_ = v679
		var v681 int64
		_ = v681
		var v683 int64
		_ = v683
		var v687 int64
		_ = v687
		var v689 int32
		_ = v689
		var v691 int64
		_ = v691
		var v693 int64
		_ = v693
		var v699 int32
		_ = v699
		var v701 int64
		_ = v701
		var v703 int32
		_ = v703
		var v705 int64
		_ = v705
		var v707 int64
		_ = v707
		var v711 int64
		_ = v711
		var v713 int32
		_ = v713
		var v715 int64
		_ = v715
		var v717 int64
		_ = v717
		var v721 int64
		_ = v721
		var v723 int32
		_ = v723
		var v725 int64
		_ = v725
		var v727 int64
		_ = v727
		var v731 int64
		_ = v731
		var v733 int32
		_ = v733
		var v735 int64
		_ = v735
		var v737 int64
		_ = v737
		var v743 int32
		_ = v743
		var v745 int64
		_ = v745
		var v747 int32
		_ = v747
		var v749 int64
		_ = v749
		var v751 int64
		_ = v751
		var v755 int64
		_ = v755
		var v757 int32
		_ = v757
		var v759 int64
		_ = v759
		var v761 int64
		_ = v761
		var v765 int64
		_ = v765
		var v767 int32
		_ = v767
		var v769 int64
		_ = v769
		var v771 int64
		_ = v771
		var v775 int64
		_ = v775
		var v777 int32
		_ = v777
		var v779 int64
		_ = v779
		var v781 int64
		_ = v781
		var v787 int32
		_ = v787
		var v789 int64
		_ = v789
		var v791 int32
		_ = v791
		var v793 int64
		_ = v793
		if base.GuardedLinearMemory {
			if uint64(l1) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 18 || uint64(l1) > memSize-18 {
				goto trapMem
			}
		}
		v10 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+17)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 17 || uint64(l1) > memSize-17 {
				goto trapMem
			}
		}
		v11 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+16)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 15 || uint64(l1) > memSize-15 {
				goto trapMem
			}
		}
		v12 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+14)))
		v16 = v12&int32(31) + int32(79)
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v17 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v17) < base.Ui32(v16) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v16
		} else {
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v20 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v20) {
			v42 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v42)
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v23 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v25 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v23+v20) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v23+v20) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v23+v20))) = uint8(v25)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v27 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v29 = v27 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v29
			if base.Ui64(int64(32766)) < base.Ui64(v27) {
				v42 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v42)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v33 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v33+v29) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v33+v29) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v33+v29))) = uint8(v16)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v36 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v36 + int64(1)
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(l1+int64(19)) > memSize-1 {
				goto trapMem
			}
		}
		v48 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1+int64(19)))))
		if v48 == int32(1) {
			v51 = int64(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v56 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(v56) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v59 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v61 = int32(253)
				if base.GuardedLinearMemory {
					if uint64(v59+v56) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v59+v56) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v59+v56))) = uint8(v61)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v63 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v65 = v63 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v65
				if base.Ui64(v63) < base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v73 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v75 = int32(12)
					if base.GuardedLinearMemory {
						if uint64(v73+v65) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v73+v65) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v73+v65))) = uint8(v75)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v77 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v79 = v77 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v79
					v82 = l0 + int64(136)
					if base.Ui64(v77) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v90 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v90+v79) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v90+v79) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v90+v79))) = uint8(v51)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v93 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v95 = v93 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v95
						if base.Ui64(v93) <= base.Ui64(int64(32766)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v99 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v102 = int64(0)
							if base.GuardedLinearMemory {
								if uint64(v99+v95) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v99+v95) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v99+v95))) = uint8(v102)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v104 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v106 = v104 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v106
							if base.Ui64(v104) < base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v114 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v117 = int64(0)
								if base.GuardedLinearMemory {
									if uint64(v114+v106) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v114+v106) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v114+v106))) = uint8(v117)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v119 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v121 = v119 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v121
								if base.Ui64(int64(32766)) < base.Ui64(v119) {
									v138 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v138)
									v164 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v164)
									v179 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v179)
									v194 = v82
									v196 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(v194) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v125 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v128 = int64(0)
									if base.GuardedLinearMemory {
										if uint64(v125+v121) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v125+v121) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v125+v121))) = uint8(v128)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v130 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v132 = v130 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v132
									if base.Ui64(v130) < base.Ui64(int64(32767)) {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v140 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v143 = int64(0)
										if base.GuardedLinearMemory {
											if uint64(v140+v132) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v140+v132) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v140+v132))) = uint8(v143)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v145 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v147 = v145 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v147
										if base.Ui64(int64(32766)) < base.Ui64(v145) {
											v164 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v164)
											v179 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v179)
											v194 = v82
											v196 = int32(0)
											if base.GuardedLinearMemory {
												if uint64(v194) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v154 = int64(0)
											if base.GuardedLinearMemory {
												if uint64(v151+v147) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v151+v147) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v151+v147))) = uint8(v154)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v156 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v158 = v156 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v158
											if base.Ui64(v156) < base.Ui64(int64(32767)) {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v166 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v169 = int64(0)
												if base.GuardedLinearMemory {
													if uint64(v166+v158) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v166+v158) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v166+v158))) = uint8(v169)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v171 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v173 = v171 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v173
												if base.Ui64(v171) < base.Ui64(int64(32767)) {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v181 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v184 = int64(0)
													if base.GuardedLinearMemory {
														if uint64(v181+v173) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v181+v173) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v181+v173))) = uint8(v184)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v186 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v188 = v186 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v188
													if base.Ui64(v186) < base.Ui64(int64(32767)) {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v198 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														if base.GuardedLinearMemory {
															if uint64(v198+v188) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v198+v188) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v198+v188))) = uint8(v51)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														v201 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
														v203 = v201 + int64(1)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v203
														if base.Ui64(int64(32767)) <= base.Ui64(v201) {
															v207 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v207)
															v222 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v222)
															v237 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v237)
															v252 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v252)
															v267 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v267)
															v282 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v282)
															v297 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v297)
														} else {
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																	goto trapMem
																}
															}
															v209 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
															v212 = int64(0)
															if base.GuardedLinearMemory {
																if uint64(v209+v203) >= m.MaxMem {
																	goto trapMem
																}
															} else {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v209+v203) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v209+v203))) = uint8(v212)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															v214 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
															v216 = v214 + int64(1)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v216
															if base.Ui64(v214) < base.Ui64(int64(32767)) {
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																		goto trapMem
																	}
																}
																v224 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																v227 = int64(0)
																if base.GuardedLinearMemory {
																	if uint64(v224+v216) >= m.MaxMem {
																		goto trapMem
																	}
																} else {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v224+v216) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v224+v216))) = uint8(v227)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																v229 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																v231 = v229 + int64(1)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v231
																if base.Ui64(v229) < base.Ui64(int64(32767)) {
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																			goto trapMem
																		}
																	}
																	v239 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																	v242 = int64(0)
																	if base.GuardedLinearMemory {
																		if uint64(v239+v231) >= m.MaxMem {
																			goto trapMem
																		}
																	} else {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v239+v231) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v239+v231))) = uint8(v242)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	v244 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																	v246 = v244 + int64(1)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v246
																	if base.Ui64(v244) < base.Ui64(int64(32767)) {
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																				goto trapMem
																			}
																		}
																		v254 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																		v257 = int64(0)
																		if base.GuardedLinearMemory {
																			if uint64(v254+v246) >= m.MaxMem {
																				goto trapMem
																			}
																		} else {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v254+v246) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v254+v246))) = uint8(v257)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		v259 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																		v261 = v259 + int64(1)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v261
																		if base.Ui64(v259) < base.Ui64(int64(32767)) {
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																					goto trapMem
																				}
																			}
																			v269 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																			v272 = int64(0)
																			if base.GuardedLinearMemory {
																				if uint64(v269+v261) >= m.MaxMem {
																					goto trapMem
																				}
																			} else {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v269+v261) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v269+v261))) = uint8(v272)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			v274 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																			v276 = v274 + int64(1)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v276
																			if base.Ui64(v274) < base.Ui64(int64(32767)) {
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																						goto trapMem
																					}
																				}
																				v284 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																				v287 = int64(0)
																				if base.GuardedLinearMemory {
																					if uint64(v284+v276) >= m.MaxMem {
																						goto trapMem
																					}
																				} else {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v284+v276) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v284+v276))) = uint8(v287)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				v289 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																				v291 = v289 + int64(1)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v291
																				if base.Ui64(v289) < base.Ui64(int64(32767)) {
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																							goto trapMem
																						}
																					}
																					v299 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																					v302 = int64(0)
																					if base.GuardedLinearMemory {
																						if uint64(v299+v291) >= m.MaxMem {
																							goto trapMem
																						}
																					} else {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v299+v291) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v299+v291))) = uint8(v302)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					v304 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v304 + int64(1)
																				} else {
																					v297 = int32(0)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v297)
																				}
																			} else {
																				v282 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v282)
																				v297 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v297)
																			}
																		} else {
																			v267 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v267)
																			v282 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v282)
																			v297 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v297)
																		}
																	} else {
																		v252 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v252)
																		v267 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v267)
																		v282 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v282)
																		v297 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v297)
																	}
																} else {
																	v237 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v237)
																	v252 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v252)
																	v267 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v267)
																	v282 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v282)
																	v297 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v297)
																}
															} else {
																v222 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v222)
																v237 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v237)
																v252 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v252)
																v267 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v267)
																v282 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v282)
																v297 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v297)
															}
														}
													} else {
														v194 = v82
														v196 = int32(0)
														if base.GuardedLinearMemory {
															if uint64(v194) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
													}
												} else {
													v179 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v179)
													v194 = v82
													v196 = int32(0)
													if base.GuardedLinearMemory {
														if uint64(v194) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
												}
											} else {
												v164 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v164)
												v179 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v179)
												v194 = v82
												v196 = int32(0)
												if base.GuardedLinearMemory {
													if uint64(v194) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
											}
										}
									} else {
										v138 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v138)
										v164 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v164)
										v179 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v179)
										v194 = v82
										v196 = int32(0)
										if base.GuardedLinearMemory {
											if uint64(v194) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
									}
								}
							} else {
								v112 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v112)
								v138 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v138)
								v164 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v164)
								v179 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v179)
								v194 = v82
								v196 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v194) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
							}
						} else {
							v112 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v112)
							v138 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v138)
							v164 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v164)
							v179 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v82))) = uint8(v179)
							v194 = v82
							v196 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v194) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
						}
					} else {
						v86 = v82
						v88 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v86) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v86) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v86))) = uint8(v88)
						v194 = v86
						v196 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v194) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
					}
				} else {
					v86 = l0 + int64(136)
					v88 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v86) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v86) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v86))) = uint8(v88)
					v194 = v86
					v196 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v194) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
				}
			} else {
				v86 = l0 + int64(136)
				v88 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v86) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v86) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v86))) = uint8(v88)
				v194 = v86
				v196 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v194) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v194) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v194))) = uint8(v196)
			}
			v314 = int32(3)
			if v10&v314 == v314 {
				v318 = int64(948436)
			} else {
				v318 = int64(948596)
			}
			v585 = v318
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v589 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(v589) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v592 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v594 = int32(253)
				if base.GuardedLinearMemory {
					if uint64(v592+v589) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v592+v589) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v592+v589))) = uint8(v594)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v596 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v598 = v596 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v598
				if base.Ui64(v596) < base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v606 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v608 = int32(13)
					if base.GuardedLinearMemory {
						if uint64(v606+v598) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v606+v598) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v606+v598))) = uint8(v608)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v610 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v612 = v610 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v612
					v615 = l0 + int64(136)
					if base.Ui64(v610) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v623 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v585) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v585) > memSize-1 {
								goto trapMem
							}
						}
						v625 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585))))
						if base.GuardedLinearMemory {
							if uint64(v623+v612) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v623+v612) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v623+v612))) = uint8(v625)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v627 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v629 = v627 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v629
						if base.Ui64(int64(32766)) < base.Ui64(v627) {
							v655 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v655)
							v699 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
							v743 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
							v787 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v633 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 2 || uint64(v585) > memSize-2 {
									goto trapMem
								}
							}
							v635 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+1)))
							if base.GuardedLinearMemory {
								if uint64(v633+v629) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v633+v629) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v633+v629))) = uint8(v635)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v637 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v639 = v637 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v639
							if base.Ui64(int64(32766)) < base.Ui64(v637) {
								v655 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v655)
								v699 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
								v743 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
								v787 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v643 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 3 || uint64(v585) > memSize-3 {
										goto trapMem
									}
								}
								v645 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+2)))
								if base.GuardedLinearMemory {
									if uint64(v643+v639) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v643+v639) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v643+v639))) = uint8(v645)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v647 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v649 = v647 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v649
								if base.Ui64(v647) < base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v657 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 4 || uint64(v585) > memSize-4 {
											goto trapMem
										}
									}
									v659 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+3)))
									if base.GuardedLinearMemory {
										if uint64(v657+v649) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v657+v649) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v657+v649))) = uint8(v659)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v661 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v663 = v661 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v663
									if base.Ui64(int64(32766)) < base.Ui64(v661) {
										v699 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
										v743 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
										v787 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v667 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 5 || uint64(v585) > memSize-5 {
												goto trapMem
											}
										}
										v669 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+4)))
										if base.GuardedLinearMemory {
											if uint64(v667+v663) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v667+v663) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v667+v663))) = uint8(v669)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v671 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v673 = v671 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v673
										if base.Ui64(int64(32766)) < base.Ui64(v671) {
											v699 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
											v743 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
											v787 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v677 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 6 || uint64(v585) > memSize-6 {
													goto trapMem
												}
											}
											v679 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+5)))
											if base.GuardedLinearMemory {
												if uint64(v677+v673) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v677+v673) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v677+v673))) = uint8(v679)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v681 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v683 = v681 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v683
											if base.Ui64(int64(32766)) < base.Ui64(v681) {
												v699 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
												v743 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
												v787 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v687 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 7 || uint64(v585) > memSize-7 {
														goto trapMem
													}
												}
												v689 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+6)))
												if base.GuardedLinearMemory {
													if uint64(v687+v683) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v687+v683) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v687+v683))) = uint8(v689)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v691 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v693 = v691 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v693
												if base.Ui64(v691) < base.Ui64(int64(32767)) {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v701 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(v585) > memSize-8 {
															goto trapMem
														}
													}
													v703 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+7)))
													if base.GuardedLinearMemory {
														if uint64(v701+v693) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v701+v693) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v701+v693))) = uint8(v703)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v705 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v707 = v705 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v707
													if base.Ui64(int64(32766)) < base.Ui64(v705) {
														v743 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
														v787 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
													} else {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v711 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 9 || uint64(v585) > memSize-9 {
																goto trapMem
															}
														}
														v713 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+8)))
														if base.GuardedLinearMemory {
															if uint64(v711+v707) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v711+v707) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v711+v707))) = uint8(v713)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														v715 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
														v717 = v715 + int64(1)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v717
														if base.Ui64(int64(32766)) < base.Ui64(v715) {
															v743 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
															v787 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
														} else {
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																	goto trapMem
																}
															}
															v721 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 10 || uint64(v585) > memSize-10 {
																	goto trapMem
																}
															}
															v723 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+9)))
															if base.GuardedLinearMemory {
																if uint64(v721+v717) >= m.MaxMem {
																	goto trapMem
																}
															} else {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v721+v717) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v721+v717))) = uint8(v723)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															v725 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
															v727 = v725 + int64(1)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v727
															if base.Ui64(int64(32766)) < base.Ui64(v725) {
																v743 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
																v787 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
															} else {
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																		goto trapMem
																	}
																}
																v731 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 11 || uint64(v585) > memSize-11 {
																		goto trapMem
																	}
																}
																v733 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+10)))
																if base.GuardedLinearMemory {
																	if uint64(v731+v727) >= m.MaxMem {
																		goto trapMem
																	}
																} else {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v731+v727) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v731+v727))) = uint8(v733)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																v735 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																v737 = v735 + int64(1)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v737
																if base.Ui64(v735) < base.Ui64(int64(32767)) {
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																			goto trapMem
																		}
																	}
																	v745 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 12 || uint64(v585) > memSize-12 {
																			goto trapMem
																		}
																	}
																	v747 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+11)))
																	if base.GuardedLinearMemory {
																		if uint64(v745+v737) >= m.MaxMem {
																			goto trapMem
																		}
																	} else {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v745+v737) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v745+v737))) = uint8(v747)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	v749 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																	v751 = v749 + int64(1)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v751
																	if base.Ui64(int64(32766)) < base.Ui64(v749) {
																		v787 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																	} else {
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																				goto trapMem
																			}
																		}
																		v755 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 13 || uint64(v585) > memSize-13 {
																				goto trapMem
																			}
																		}
																		v757 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+12)))
																		if base.GuardedLinearMemory {
																			if uint64(v755+v751) >= m.MaxMem {
																				goto trapMem
																			}
																		} else {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v755+v751) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v755+v751))) = uint8(v757)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		v759 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																		v761 = v759 + int64(1)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v761
																		if base.Ui64(int64(32766)) < base.Ui64(v759) {
																			v787 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																		} else {
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																					goto trapMem
																				}
																			}
																			v765 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 14 || uint64(v585) > memSize-14 {
																					goto trapMem
																				}
																			}
																			v767 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+13)))
																			if base.GuardedLinearMemory {
																				if uint64(v765+v761) >= m.MaxMem {
																					goto trapMem
																				}
																			} else {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v765+v761) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v765+v761))) = uint8(v767)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			v769 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																			v771 = v769 + int64(1)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v771
																			if base.Ui64(int64(32766)) < base.Ui64(v769) {
																				v787 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																			} else {
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																						goto trapMem
																					}
																				}
																				v775 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 15 || uint64(v585) > memSize-15 {
																						goto trapMem
																					}
																				}
																				v777 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+14)))
																				if base.GuardedLinearMemory {
																					if uint64(v775+v771) >= m.MaxMem {
																						goto trapMem
																					}
																				} else {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v775+v771) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v775+v771))) = uint8(v777)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				v779 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																				v781 = v779 + int64(1)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v781
																				if base.Ui64(v779) < base.Ui64(int64(32767)) {
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																							goto trapMem
																						}
																					}
																					v789 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(v585) > memSize-16 {
																							goto trapMem
																						}
																					}
																					v791 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+15)))
																					if base.GuardedLinearMemory {
																						if uint64(v789+v781) >= m.MaxMem {
																							goto trapMem
																						}
																					} else {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v789+v781) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v789+v781))) = uint8(v791)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					v793 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v793 + int64(1)
																				} else {
																					v787 = int32(0)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																				}
																			}
																		}
																	}
																} else {
																	v743 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
																	v787 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																}
															}
														}
													}
												} else {
													v699 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
													v743 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
													v787 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
												}
											}
										}
									}
								} else {
									v655 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v655)
									v699 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
									v743 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
									v787 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
								}
							}
						}
					} else {
						v620 = v615
						v621 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v620) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v620) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v620))) = uint8(v621)
					}
				} else {
					v620 = l0 + int64(136)
					v621 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v620) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v620) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v620))) = uint8(v621)
				}
			} else {
				v620 = l0 + int64(136)
				v621 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v620) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v620) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v620))) = uint8(v621)
			}
		} else {
			if v11&int32(1) != 0 {
			} else {
				v323 = base.I64_extend_i32_u(l2) * int64(4294967297)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v327 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if base.Ui64(v327) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v330 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v332 = int32(253)
					if base.GuardedLinearMemory {
						if uint64(v330+v327) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v330+v327) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v330+v327))) = uint8(v332)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v334 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v336 = v334 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v336
					if base.Ui64(v334) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v344 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v346 = int32(12)
						if base.GuardedLinearMemory {
							if uint64(v344+v336) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v344+v336) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v344+v336))) = uint8(v346)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v348 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v350 = v348 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v350
						v353 = l0 + int64(136)
						if base.Ui64(v348) < base.Ui64(int64(32767)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v361 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v361+v350) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v361+v350) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v361+v350))) = uint8(v323)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v364 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v366 = v364 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v366
							if base.Ui64(v364) <= base.Ui64(int64(32766)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v370 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v373 = int64(base.Ui64(v323) >> (uint(int64(8)) % 64))
								if base.GuardedLinearMemory {
									if uint64(v370+v366) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v370+v366) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v370+v366))) = uint8(v373)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v375 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v377 = v375 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v377
								if base.Ui64(v375) < base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v385 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v388 = int64(base.Ui64(v323) >> (uint(int64(16)) % 64))
									if base.GuardedLinearMemory {
										if uint64(v385+v377) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v385+v377) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v385+v377))) = uint8(v388)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v390 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v392 = v390 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v392
									if base.Ui64(int64(32766)) < base.Ui64(v390) {
										v409 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v409)
										v435 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v435)
										v450 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v450)
										v465 = v353
										v467 = int32(0)
										if base.GuardedLinearMemory {
											if uint64(v465) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v396 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v399 = int64(base.Ui64(v323) >> (uint(int64(24)) % 64))
										if base.GuardedLinearMemory {
											if uint64(v396+v392) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v396+v392) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v396+v392))) = uint8(v399)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v401 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v403 = v401 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v403
										if base.Ui64(v401) < base.Ui64(int64(32767)) {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v411 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v414 = int64(base.Ui64(v323) >> (uint(int64(32)) % 64))
											if base.GuardedLinearMemory {
												if uint64(v411+v403) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v411+v403) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v411+v403))) = uint8(v414)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v416 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v418 = v416 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v418
											if base.Ui64(int64(32766)) < base.Ui64(v416) {
												v435 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v435)
												v450 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v450)
												v465 = v353
												v467 = int32(0)
												if base.GuardedLinearMemory {
													if uint64(v465) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v422 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v425 = int64(base.Ui64(v323) >> (uint(int64(40)) % 64))
												if base.GuardedLinearMemory {
													if uint64(v422+v418) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v422+v418) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v422+v418))) = uint8(v425)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v427 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v429 = v427 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v429
												if base.Ui64(v427) < base.Ui64(int64(32767)) {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v437 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v440 = int64(base.Ui64(v323) >> (uint(int64(48)) % 64))
													if base.GuardedLinearMemory {
														if uint64(v437+v429) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v437+v429) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v437+v429))) = uint8(v440)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v442 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v444 = v442 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v444
													if base.Ui64(v442) < base.Ui64(int64(32767)) {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v452 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														v455 = int64(base.Ui64(v323) >> (uint(int64(56)) % 64))
														if base.GuardedLinearMemory {
															if uint64(v452+v444) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v452+v444) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v452+v444))) = uint8(v455)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														v457 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
														v459 = v457 + int64(1)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v459
														if base.Ui64(v457) < base.Ui64(int64(32767)) {
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																	goto trapMem
																}
															}
															v469 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
															if base.GuardedLinearMemory {
																if uint64(v469+v459) >= m.MaxMem {
																	goto trapMem
																}
															} else {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v469+v459) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v469+v459))) = uint8(v323)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															v472 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
															v474 = v472 + int64(1)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v474
															if base.Ui64(int64(32767)) <= base.Ui64(v472) {
																v478 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v478)
																v493 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v493)
																v508 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v508)
																v523 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v523)
																v538 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v538)
																v553 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v553)
																v568 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v568)
															} else {
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																		goto trapMem
																	}
																}
																v480 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																v483 = int64(base.Ui64(v323) >> (uint(int64(8)) % 64))
																if base.GuardedLinearMemory {
																	if uint64(v480+v474) >= m.MaxMem {
																		goto trapMem
																	}
																} else {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v480+v474) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v480+v474))) = uint8(v483)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																v485 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																v487 = v485 + int64(1)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v487
																if base.Ui64(v485) < base.Ui64(int64(32767)) {
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																			goto trapMem
																		}
																	}
																	v495 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																	v498 = int64(base.Ui64(v323) >> (uint(int64(16)) % 64))
																	if base.GuardedLinearMemory {
																		if uint64(v495+v487) >= m.MaxMem {
																			goto trapMem
																		}
																	} else {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v495+v487) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v495+v487))) = uint8(v498)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	v500 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																	v502 = v500 + int64(1)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v502
																	if base.Ui64(v500) < base.Ui64(int64(32767)) {
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																				goto trapMem
																			}
																		}
																		v510 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																		v513 = int64(base.Ui64(v323) >> (uint(int64(24)) % 64))
																		if base.GuardedLinearMemory {
																			if uint64(v510+v502) >= m.MaxMem {
																				goto trapMem
																			}
																		} else {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v510+v502) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v510+v502))) = uint8(v513)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		v515 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																		v517 = v515 + int64(1)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v517
																		if base.Ui64(v515) < base.Ui64(int64(32767)) {
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																					goto trapMem
																				}
																			}
																			v525 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																			v528 = int64(base.Ui64(v323) >> (uint(int64(32)) % 64))
																			if base.GuardedLinearMemory {
																				if uint64(v525+v517) >= m.MaxMem {
																					goto trapMem
																				}
																			} else {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v525+v517) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v525+v517))) = uint8(v528)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			v530 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																			v532 = v530 + int64(1)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v532
																			if base.Ui64(v530) < base.Ui64(int64(32767)) {
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																						goto trapMem
																					}
																				}
																				v540 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																				v543 = int64(base.Ui64(v323) >> (uint(int64(40)) % 64))
																				if base.GuardedLinearMemory {
																					if uint64(v540+v532) >= m.MaxMem {
																						goto trapMem
																					}
																				} else {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v540+v532) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v540+v532))) = uint8(v543)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				v545 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																				v547 = v545 + int64(1)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v547
																				if base.Ui64(v545) < base.Ui64(int64(32767)) {
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																							goto trapMem
																						}
																					}
																					v555 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																					v558 = int64(base.Ui64(v323) >> (uint(int64(48)) % 64))
																					if base.GuardedLinearMemory {
																						if uint64(v555+v547) >= m.MaxMem {
																							goto trapMem
																						}
																					} else {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v555+v547) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v555+v547))) = uint8(v558)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					v560 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																					v562 = v560 + int64(1)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v562
																					if base.Ui64(v560) < base.Ui64(int64(32767)) {
																						if !base.GuardedLinearMemory {
																							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																								goto trapMem
																							}
																						}
																						v570 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																						v573 = int64(base.Ui64(v323) >> (uint(int64(56)) % 64))
																						if base.GuardedLinearMemory {
																							if uint64(v570+v562) >= m.MaxMem {
																								goto trapMem
																							}
																						} else {
																							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v570+v562) > memSize-1 {
																								goto trapMem
																							}
																						}
																						*(*uint8)(unsafe.Add(mBase, uint64(v570+v562))) = uint8(v573)
																						if !base.GuardedLinearMemory {
																							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																								goto trapMem
																							}
																						}
																						v575 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																						if !base.GuardedLinearMemory {
																							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																								goto trapMem
																							}
																						}
																						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v575 + int64(1)
																					} else {
																						v568 = int32(0)
																						if !base.GuardedLinearMemory {
																							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																								goto trapMem
																							}
																						}
																						*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v568)
																					}
																				} else {
																					v553 = int32(0)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v553)
																					v568 = int32(0)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v568)
																				}
																			} else {
																				v538 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v538)
																				v553 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v553)
																				v568 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v568)
																			}
																		} else {
																			v523 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v523)
																			v538 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v538)
																			v553 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v553)
																			v568 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v568)
																		}
																	} else {
																		v508 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v508)
																		v523 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v523)
																		v538 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v538)
																		v553 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v553)
																		v568 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v568)
																	}
																} else {
																	v493 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v493)
																	v508 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v508)
																	v523 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v523)
																	v538 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v538)
																	v553 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v553)
																	v568 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v568)
																}
															}
														} else {
															v465 = v353
															v467 = int32(0)
															if base.GuardedLinearMemory {
																if uint64(v465) >= m.MaxMem {
																	goto trapMem
																}
															} else {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
														}
													} else {
														v450 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v450)
														v465 = v353
														v467 = int32(0)
														if base.GuardedLinearMemory {
															if uint64(v465) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
													}
												} else {
													v435 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v435)
													v450 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v450)
													v465 = v353
													v467 = int32(0)
													if base.GuardedLinearMemory {
														if uint64(v465) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
												}
											}
										} else {
											v409 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v409)
											v435 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v435)
											v450 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v450)
											v465 = v353
											v467 = int32(0)
											if base.GuardedLinearMemory {
												if uint64(v465) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
										}
									}
								} else {
									v383 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v383)
									v409 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v409)
									v435 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v435)
									v450 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v450)
									v465 = v353
									v467 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(v465) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
								}
							} else {
								v383 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v383)
								v409 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v409)
								v435 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v435)
								v450 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v353) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v353))) = uint8(v450)
								v465 = v353
								v467 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v465) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
							}
						} else {
							v357 = v353
							v359 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v357) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v357) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v357))) = uint8(v359)
							v465 = v357
							v467 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v465) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
						}
					} else {
						v357 = l0 + int64(136)
						v359 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v357) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v357) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v357))) = uint8(v359)
						v465 = v357
						v467 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v465) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
					}
				} else {
					v357 = l0 + int64(136)
					v359 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v357) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v357) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v357))) = uint8(v359)
					v465 = v357
					v467 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v465) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v465) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v465))) = uint8(v467)
				}
				v585 = int64(948452)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v589 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if base.Ui64(v589) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v592 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v594 = int32(253)
					if base.GuardedLinearMemory {
						if uint64(v592+v589) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v592+v589) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v592+v589))) = uint8(v594)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v596 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v598 = v596 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v598
					if base.Ui64(v596) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v606 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v608 = int32(13)
						if base.GuardedLinearMemory {
							if uint64(v606+v598) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v606+v598) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v606+v598))) = uint8(v608)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v610 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v612 = v610 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v612
						v615 = l0 + int64(136)
						if base.Ui64(v610) < base.Ui64(int64(32767)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v623 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v585) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v585) > memSize-1 {
									goto trapMem
								}
							}
							v625 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585))))
							if base.GuardedLinearMemory {
								if uint64(v623+v612) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v623+v612) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v623+v612))) = uint8(v625)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v627 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v629 = v627 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v629
							if base.Ui64(int64(32766)) < base.Ui64(v627) {
								v655 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v655)
								v699 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
								v743 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
								v787 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v633 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 2 || uint64(v585) > memSize-2 {
										goto trapMem
									}
								}
								v635 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+1)))
								if base.GuardedLinearMemory {
									if uint64(v633+v629) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v633+v629) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v633+v629))) = uint8(v635)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v637 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v639 = v637 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v639
								if base.Ui64(int64(32766)) < base.Ui64(v637) {
									v655 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v655)
									v699 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
									v743 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
									v787 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v643 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 3 || uint64(v585) > memSize-3 {
											goto trapMem
										}
									}
									v645 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+2)))
									if base.GuardedLinearMemory {
										if uint64(v643+v639) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v643+v639) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v643+v639))) = uint8(v645)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v647 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v649 = v647 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v649
									if base.Ui64(v647) < base.Ui64(int64(32767)) {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v657 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 4 || uint64(v585) > memSize-4 {
												goto trapMem
											}
										}
										v659 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+3)))
										if base.GuardedLinearMemory {
											if uint64(v657+v649) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v657+v649) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v657+v649))) = uint8(v659)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v661 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v663 = v661 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v663
										if base.Ui64(int64(32766)) < base.Ui64(v661) {
											v699 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
											v743 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
											v787 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v667 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 5 || uint64(v585) > memSize-5 {
													goto trapMem
												}
											}
											v669 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+4)))
											if base.GuardedLinearMemory {
												if uint64(v667+v663) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v667+v663) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v667+v663))) = uint8(v669)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v671 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v673 = v671 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v673
											if base.Ui64(int64(32766)) < base.Ui64(v671) {
												v699 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
												v743 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
												v787 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v677 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 6 || uint64(v585) > memSize-6 {
														goto trapMem
													}
												}
												v679 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+5)))
												if base.GuardedLinearMemory {
													if uint64(v677+v673) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v677+v673) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v677+v673))) = uint8(v679)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v681 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v683 = v681 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v683
												if base.Ui64(int64(32766)) < base.Ui64(v681) {
													v699 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
													v743 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
													v787 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
												} else {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v687 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 7 || uint64(v585) > memSize-7 {
															goto trapMem
														}
													}
													v689 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+6)))
													if base.GuardedLinearMemory {
														if uint64(v687+v683) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v687+v683) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v687+v683))) = uint8(v689)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v691 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v693 = v691 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v693
													if base.Ui64(v691) < base.Ui64(int64(32767)) {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v701 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(v585) > memSize-8 {
																goto trapMem
															}
														}
														v703 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+7)))
														if base.GuardedLinearMemory {
															if uint64(v701+v693) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v701+v693) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v701+v693))) = uint8(v703)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														v705 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
														v707 = v705 + int64(1)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v707
														if base.Ui64(int64(32766)) < base.Ui64(v705) {
															v743 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
															v787 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
														} else {
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																	goto trapMem
																}
															}
															v711 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 9 || uint64(v585) > memSize-9 {
																	goto trapMem
																}
															}
															v713 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+8)))
															if base.GuardedLinearMemory {
																if uint64(v711+v707) >= m.MaxMem {
																	goto trapMem
																}
															} else {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v711+v707) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v711+v707))) = uint8(v713)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															v715 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
															v717 = v715 + int64(1)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v717
															if base.Ui64(int64(32766)) < base.Ui64(v715) {
																v743 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
																v787 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
															} else {
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																		goto trapMem
																	}
																}
																v721 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 10 || uint64(v585) > memSize-10 {
																		goto trapMem
																	}
																}
																v723 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+9)))
																if base.GuardedLinearMemory {
																	if uint64(v721+v717) >= m.MaxMem {
																		goto trapMem
																	}
																} else {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v721+v717) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v721+v717))) = uint8(v723)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																v725 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																v727 = v725 + int64(1)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v727
																if base.Ui64(int64(32766)) < base.Ui64(v725) {
																	v743 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
																	v787 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																} else {
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																			goto trapMem
																		}
																	}
																	v731 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 11 || uint64(v585) > memSize-11 {
																			goto trapMem
																		}
																	}
																	v733 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+10)))
																	if base.GuardedLinearMemory {
																		if uint64(v731+v727) >= m.MaxMem {
																			goto trapMem
																		}
																	} else {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v731+v727) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v731+v727))) = uint8(v733)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	v735 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																	v737 = v735 + int64(1)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v737
																	if base.Ui64(v735) < base.Ui64(int64(32767)) {
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																				goto trapMem
																			}
																		}
																		v745 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 12 || uint64(v585) > memSize-12 {
																				goto trapMem
																			}
																		}
																		v747 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+11)))
																		if base.GuardedLinearMemory {
																			if uint64(v745+v737) >= m.MaxMem {
																				goto trapMem
																			}
																		} else {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v745+v737) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v745+v737))) = uint8(v747)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		v749 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																		v751 = v749 + int64(1)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v751
																		if base.Ui64(int64(32766)) < base.Ui64(v749) {
																			v787 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																		} else {
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																					goto trapMem
																				}
																			}
																			v755 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 13 || uint64(v585) > memSize-13 {
																					goto trapMem
																				}
																			}
																			v757 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+12)))
																			if base.GuardedLinearMemory {
																				if uint64(v755+v751) >= m.MaxMem {
																					goto trapMem
																				}
																			} else {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v755+v751) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v755+v751))) = uint8(v757)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			v759 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																			v761 = v759 + int64(1)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v761
																			if base.Ui64(int64(32766)) < base.Ui64(v759) {
																				v787 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																			} else {
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																						goto trapMem
																					}
																				}
																				v765 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 14 || uint64(v585) > memSize-14 {
																						goto trapMem
																					}
																				}
																				v767 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+13)))
																				if base.GuardedLinearMemory {
																					if uint64(v765+v761) >= m.MaxMem {
																						goto trapMem
																					}
																				} else {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v765+v761) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v765+v761))) = uint8(v767)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				v769 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																				v771 = v769 + int64(1)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v771
																				if base.Ui64(int64(32766)) < base.Ui64(v769) {
																					v787 = int32(0)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																				} else {
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																							goto trapMem
																						}
																					}
																					v775 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 15 || uint64(v585) > memSize-15 {
																							goto trapMem
																						}
																					}
																					v777 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+14)))
																					if base.GuardedLinearMemory {
																						if uint64(v775+v771) >= m.MaxMem {
																							goto trapMem
																						}
																					} else {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v775+v771) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v775+v771))) = uint8(v777)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					v779 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																					v781 = v779 + int64(1)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v781
																					if base.Ui64(v779) < base.Ui64(int64(32767)) {
																						if !base.GuardedLinearMemory {
																							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																								goto trapMem
																							}
																						}
																						v789 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																						if !base.GuardedLinearMemory {
																							if memSize := m.MemSize.Load(); memSize < 16 || uint64(v585) > memSize-16 {
																								goto trapMem
																							}
																						}
																						v791 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v585)+15)))
																						if base.GuardedLinearMemory {
																							if uint64(v789+v781) >= m.MaxMem {
																								goto trapMem
																							}
																						} else {
																							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v789+v781) > memSize-1 {
																								goto trapMem
																							}
																						}
																						*(*uint8)(unsafe.Add(mBase, uint64(v789+v781))) = uint8(v791)
																						if !base.GuardedLinearMemory {
																							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																								goto trapMem
																							}
																						}
																						v793 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																						if !base.GuardedLinearMemory {
																							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																								goto trapMem
																							}
																						}
																						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v793 + int64(1)
																					} else {
																						v787 = int32(0)
																						if !base.GuardedLinearMemory {
																							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																								goto trapMem
																							}
																						}
																						*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																					}
																				}
																			}
																		}
																	} else {
																		v743 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
																		v787 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
																	}
																}
															}
														}
													} else {
														v699 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
														v743 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
														v787 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
													}
												}
											}
										}
									} else {
										v655 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v655)
										v699 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v699)
										v743 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v743)
										v787 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v615) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v615))) = uint8(v787)
									}
								}
							}
						} else {
							v620 = v615
							v621 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v620) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v620) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v620))) = uint8(v621)
						}
					} else {
						v620 = l0 + int64(136)
						v621 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v620) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v620) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v620))) = uint8(v621)
					}
				} else {
					v620 = l0 + int64(136)
					v621 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v620) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v620) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v620))) = uint8(v621)
				}
			}
		}
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15886(m *base.Module, l0 int64, l1 int32) {
	{
		mBase := m.M
		_ = mBase
		var v8 int32
		_ = v8
		var v9 int32
		_ = v9
		var v12 int64
		_ = v12
		var v15 int64
		_ = v15
		var v17 int32
		_ = v17
		var v19 int64
		_ = v19
		var v21 int64
		_ = v21
		var v23 int32
		_ = v23
		var v25 int64
		_ = v25
		var v32 int64
		_ = v32
		var v35 int32
		_ = v35
		var v37 int64
		_ = v37
		var v39 int64
		_ = v39
		var v43 int64
		_ = v43
		var v44 int32
		_ = v44
		var v47 int64
		_ = v47
		var v50 int64
		_ = v50
		var v56 int32
		_ = v56
		v8 = l1&int32(255) + int32(79)
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v9 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v9) < base.Ui32(v8) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v8
		} else {
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v12 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v12) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v15 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v17 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v15+v12) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v15+v12) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v15+v12))) = uint8(v17)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v19 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v21 = v19 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v21
			v25 = v21
		} else {
			v23 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v23)
			v25 = v12
		}
		if base.Ui32(int32(49)) <= base.Ui32(l1&int32(255)) {
			if base.Ui64(int64(32768)) <= base.Ui64(v25) {
				v56 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v56)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v32 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v35 = v8 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v32+v25) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v32+v25) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v32+v25))) = uint8(v35)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v37 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v39 = v37 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v39
				v43 = v39
				v44 = int32(base.Ui32(v8) >> (uint(int32(7)) % 32))
				if base.Ui64(int64(32767)) < base.Ui64(v43) {
					v56 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v56)
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v47 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v47+v43) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v47+v43) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v47+v43))) = uint8(v44)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v50 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v50 + int64(1)
					return
				}
			}
		} else {
			v43 = v25
			v44 = v8
			if base.Ui64(int64(32767)) < base.Ui64(v43) {
				v56 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v56)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v47 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v47+v43) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v47+v43) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v47+v43))) = uint8(v44)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v50 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v50 + int64(1)
				return
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15908(m *base.Module, l0 int64, l1 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v8 int32
		_ = v8
		var v11 int64
		_ = v11
		var v14 int64
		_ = v14
		var v16 int32
		_ = v16
		var v18 int64
		_ = v18
		var v20 int64
		_ = v20
		var v22 int32
		_ = v22
		var v24 int64
		_ = v24
		var v31 int32
		_ = v31
		var v33 int64
		_ = v33
		var v34 int64
		_ = v34
		var v38 int64
		_ = v38
		var v41 int32
		_ = v41
		var v43 int64
		_ = v43
		var v45 int64
		_ = v45
		var v47 int32
		_ = v47
		var v49 int64
		_ = v49
		var v53 int64
		_ = v53
		var v54 int32
		_ = v54
		var v58 int32
		_ = v58
		var v60 int64
		_ = v60
		var v65 int64
		_ = v65
		var v68 int64
		_ = v68
		var v70 int64
		_ = v70
		var v75 int64
		_ = v75
		var v78 int32
		_ = v78
		var v83 int64
		_ = v83
		var v102 int64
		_ = v102
		var v104 int32
		_ = v104
		var v106 int64
		_ = v106
		var v108 int64
		_ = v108
		var v112 int64
		_ = v112
		var v114 int32
		_ = v114
		var v116 int64
		_ = v116
		var v122 int32
		_ = v122
		var v126 int64
		_ = v126
		var v129 int64
		_ = v129
		var v131 int32
		_ = v131
		var v133 int64
		_ = v133
		var v137 int32
		_ = v137
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v8 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v8) < base.Ui32(l1) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = l1
		} else {
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v11 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v11) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v14 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v16 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v14+v11) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v14+v11) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v14+v11))) = uint8(v16)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v18 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v20 = v18 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v20
			v24 = v20
		} else {
			v22 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v22)
			v24 = v11
		}
		if base.Ui32(int32(128)) <= base.Ui32(l1) {
			if base.Ui64(int64(32767)) < base.Ui64(v24) {
				v75 = v24
				v78 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v78)
				v83 = v75
			} else {
				v31 = l1
				v33 = v24
				v34 = base.I64_extend_i32_u(l1)
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if base.Ui64(v33) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v38 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v41 = v31 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v38+v33) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v38+v33) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v38+v33))) = uint8(v41)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v43 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v45 = v43 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v45
						v49 = v45
					} else {
						v47 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v47)
						v49 = v33
					}
					v53 = int64(base.Ui64(v34) >> (uint(int64(7)) % 64))
					v54 = base.I32_wrap_i64(v53)
					if base.B2i32(base.Ui64(v34) < base.Ui64(int64(16384))) == int32(0) {
						v31 = v54
						v33 = v49
						v34 = v53
						continue
					} else {
						break
					}
					break
				}
				v58 = v54
				v60 = v49
				if base.Ui64(int64(32767)) < base.Ui64(v60) {
					v75 = v60
					v78 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v78)
					v83 = v75
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v65 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v65+v60) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v65+v60) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v65+v60))) = uint8(v58)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v68 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v70 = v68 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v70
					v83 = v70
				}
			}
		} else {
			v58 = l1
			v60 = v24
			if base.Ui64(int64(32767)) < base.Ui64(v60) {
				v75 = v60
				v78 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v78)
				v83 = v75
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v65 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v65+v60) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v65+v60) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v65+v60))) = uint8(v58)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v68 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v70 = v68 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v70
				v83 = v70
			}
		}
		if base.Ui64(int64(32767)) < base.Ui64(v83) {
			v122 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v122)
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v102 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v104 = int32(167)
			if base.GuardedLinearMemory {
				if uint64(v102+v83) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v102+v83) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v102+v83))) = uint8(v104)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v106 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v108 = v106 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v108
			if base.Ui64(int64(32766)) < base.Ui64(v106) {
				v122 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v122)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v112 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v114 = int32(190)
				if base.GuardedLinearMemory {
					if uint64(v112+v108) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v112+v108) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v112+v108))) = uint8(v114)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v116 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v116 + int64(1)
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v126 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v126) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v129 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v131 = int32(187)
			if base.GuardedLinearMemory {
				if uint64(v129+v126) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v129+v126) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v129+v126))) = uint8(v131)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v133 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v133 + int64(1)
			m.StepsLeft = __steps
			return
		} else {
			v137 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v137)
			m.StepsLeft = __steps
			return
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15909(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v9 int64
		_ = v9
		var v11 int64
		_ = v11
		var v16 int32
		_ = v16
		var v21 int32
		_ = v21
		var v22 int64
		_ = v22
		var v30 int32
		_ = v30
		var v40 int32
		_ = v40
		var v43 int64
		_ = v43
		var v46 int64
		_ = v46
		var v48 int32
		_ = v48
		var v50 int64
		_ = v50
		var v52 int64
		_ = v52
		var v54 int32
		_ = v54
		var v56 int64
		_ = v56
		var v66 int32
		_ = v66
		var v68 int64
		_ = v68
		var v69 int64
		_ = v69
		var v76 int64
		_ = v76
		var v79 int32
		_ = v79
		var v81 int64
		_ = v81
		var v83 int64
		_ = v83
		var v85 int32
		_ = v85
		var v87 int64
		_ = v87
		var v91 int64
		_ = v91
		var v92 int32
		_ = v92
		var v170 int32
		_ = v170
		var v172 int64
		_ = v172
		var v180 int64
		_ = v180
		var v183 int64
		_ = v183
		var v185 int64
		_ = v185
		var v189 int64
		_ = v189
		var v191 int32
		_ = v191
		var v193 int64
		_ = v193
		var v195 int64
		_ = v195
		var v219 int64
		_ = v219
		var v221 int32
		_ = v221
		var v223 int64
		_ = v223
		var v225 int64
		_ = v225
		var v233 int64
		_ = v233
		var v239 int32
		_ = v239
		var v247 int64
		_ = v247
		var v253 int32
		_ = v253
		var v261 int64
		_ = v261
		var v274 int32
		_ = v274
		var v275 int64
		_ = v275
		var v276 int64
		_ = v276
		var v283 int64
		_ = v283
		var v286 int32
		_ = v286
		var v288 int64
		_ = v288
		var v290 int64
		_ = v290
		var v292 int32
		_ = v292
		var v294 int64
		_ = v294
		var v296 int64
		_ = v296
		var v297 int32
		_ = v297
		var v304 int64
		_ = v304
		var v307 int64
		_ = v307
		var v309 int64
		_ = v309
		var v313 int64
		_ = v313
		var v315 int32
		_ = v315
		var v317 int64
		_ = v317
		var v319 int64
		_ = v319
		var v323 int64
		_ = v323
		var v325 int32
		_ = v325
		var v327 int64
		_ = v327
		var v329 int64
		_ = v329
		var v333 int64
		_ = v333
		var v335 int32
		_ = v335
		var v337 int64
		_ = v337
		var v339 int64
		_ = v339
		var v341 int64
		_ = v341
		var v343 int32
		_ = v343
		var v345 int64
		_ = v345
		var v347 int32
		_ = v347
		var v348 int32
		_ = v348
		var v354 int32
		_ = v354
		var v355 int32
		_ = v355
		var v358 int64
		_ = v358
		var v365 int64
		_ = v365
		var v367 int64
		_ = v367
		var v374 int32
		_ = v374
		var v375 int32
		_ = v375
		var v380 int64
		_ = v380
		var v382 int32
		_ = v382
		var v384 int64
		_ = v384
		var v386 int64
		_ = v386
		var v388 int32
		_ = v388
		var v390 int64
		_ = v390
		var v401 int32
		_ = v401
		var v402 int64
		_ = v402
		var v403 int64
		_ = v403
		var v410 int64
		_ = v410
		var v413 int32
		_ = v413
		var v415 int64
		_ = v415
		var v417 int64
		_ = v417
		var v419 int32
		_ = v419
		var v421 int64
		_ = v421
		var v425 int64
		_ = v425
		var v426 int32
		_ = v426
		var v434 int32
		_ = v434
		var v435 int64
		_ = v435
		var v443 int64
		_ = v443
		var v446 int64
		_ = v446
		var v448 int64
		_ = v448
		var v452 int64
		_ = v452
		var v454 int32
		_ = v454
		var v456 int64
		_ = v456
		var v458 int64
		_ = v458
		var v468 int64
		_ = v468
		var v474 int32
		_ = v474
		var v476 int64
		_ = v476
		var v479 int64
		_ = v479
		var v481 int64
		_ = v481
		var v485 int64
		_ = v485
		var v487 int32
		_ = v487
		var v489 int64
		_ = v489
		var v491 int64
		_ = v491
		var v495 int64
		_ = v495
		var v497 int32
		_ = v497
		var v499 int64
		_ = v499
		var v501 int64
		_ = v501
		var v505 int64
		_ = v505
		var v507 int32
		_ = v507
		var v509 int64
		_ = v509
		var v511 int64
		_ = v511
		var v515 int64
		_ = v515
		var v517 int32
		_ = v517
		var v519 int64
		_ = v519
		var v521 int64
		_ = v521
		var v525 int64
		_ = v525
		var v527 int32
		_ = v527
		var v529 int64
		_ = v529
		var v531 int64
		_ = v531
		var v539 int64
		_ = v539
		var v545 int32
		_ = v545
		var v553 int64
		_ = v553
		var v565 int32
		_ = v565
		var v566 int64
		_ = v566
		var v567 int64
		_ = v567
		var v574 int64
		_ = v574
		var v577 int32
		_ = v577
		var v579 int64
		_ = v579
		var v581 int64
		_ = v581
		var v583 int32
		_ = v583
		var v585 int64
		_ = v585
		var v587 int64
		_ = v587
		var v588 int32
		_ = v588
		var v595 int64
		_ = v595
		var v598 int64
		_ = v598
		var v600 int64
		_ = v600
		var v602 int32
		_ = v602
		var v604 int64
		_ = v604
		var v607 int64
		_ = v607
		var v609 int32
		_ = v609
		var v611 int64
		_ = v611
		var v613 int64
		_ = v613
		var v615 int32
		_ = v615
		var v617 int64
		_ = v617
		var v622 int64
		_ = v622
		var v624 int32
		_ = v624
		var v626 int64
		_ = v626
		var v628 int64
		_ = v628
		var v630 int32
		_ = v630
		var v632 int64
		_ = v632
		var v634 int64
		_ = v634
		var v638 int64
		_ = v638
		var v640 int32
		_ = v640
		var v642 int64
		_ = v642
		var v644 int64
		_ = v644
		var v648 int64
		_ = v648
		var v650 int32
		_ = v650
		var v652 int64
		_ = v652
		var v654 int64
		_ = v654
		var v658 int64
		_ = v658
		var v660 int32
		_ = v660
		var v662 int64
		_ = v662
		var v664 int64
		_ = v664
		var v668 int64
		_ = v668
		var v670 int32
		_ = v670
		var v672 int64
		_ = v672
		var v678 int32
		_ = v678
		var v682 int32
		_ = v682
		var v690 int32
		_ = v690
		var v699 int32
		_ = v699
		var v702 int64
		_ = v702
		var v705 int64
		_ = v705
		var v707 int32
		_ = v707
		var v709 int64
		_ = v709
		var v711 int64
		_ = v711
		var v713 int32
		_ = v713
		var v715 int64
		_ = v715
		var v725 int32
		_ = v725
		var v727 int64
		_ = v727
		var v728 int64
		_ = v728
		var v735 int64
		_ = v735
		var v738 int32
		_ = v738
		var v740 int64
		_ = v740
		var v742 int64
		_ = v742
		var v744 int32
		_ = v744
		var v746 int64
		_ = v746
		var v750 int64
		_ = v750
		var v751 int32
		_ = v751
		var v754 int64
		_ = v754
		var v757 int64
		_ = v757
		var v759 int32
		_ = v759
		var v761 int64
		_ = v761
		var v763 int64
		_ = v763
		var v767 int64
		_ = v767
		var v769 int32
		_ = v769
		var v771 int64
		_ = v771
		var v773 int64
		_ = v773
		var v775 int64
		_ = v775
		var v777 int32
		_ = v777
		var v779 int64
		_ = v779
		var v781 int32
		_ = v781
		var v784 int64
		_ = v784
		var v786 int32
		_ = v786
		var v788 int64
		_ = v788
		var v790 int64
		_ = v790
		var v792 int64
		_ = v792
		var v795 int64
		_ = v795
		var v797 int32
		_ = v797
		var v799 int64
		_ = v799
		var v801 int64
		_ = v801
		var v805 int64
		_ = v805
		var v807 int32
		_ = v807
		var v809 int64
		_ = v809
		var v811 int64
		_ = v811
		var v815 int64
		_ = v815
		var v817 int32
		_ = v817
		var v819 int64
		_ = v819
		var v821 int64
		_ = v821
		var v829 int32
		_ = v829
		var v831 int64
		_ = v831
		var v839 int64
		_ = v839
		var v842 int64
		_ = v842
		var v844 int64
		_ = v844
		var v848 int64
		_ = v848
		var v850 int32
		_ = v850
		var v852 int64
		_ = v852
		var v855 int64
		_ = v855
		var v857 int32
		_ = v857
		var v859 int64
		_ = v859
		var v874 int64
		_ = v874
		var v878 int64
		_ = v878
		var v880 int32
		_ = v880
		var v882 int64
		_ = v882
		var v884 int64
		_ = v884
		var v892 int64
		_ = v892
		var v898 int32
		_ = v898
		var v906 int64
		_ = v906
		var v912 int32
		_ = v912
		var v920 int64
		_ = v920
		var v933 int32
		_ = v933
		var v934 int64
		_ = v934
		var v935 int64
		_ = v935
		var v942 int64
		_ = v942
		var v945 int32
		_ = v945
		var v947 int64
		_ = v947
		var v949 int64
		_ = v949
		var v951 int32
		_ = v951
		var v953 int64
		_ = v953
		var v955 int64
		_ = v955
		var v956 int32
		_ = v956
		var v963 int64
		_ = v963
		var v966 int64
		_ = v966
		var v968 int64
		_ = v968
		var v972 int64
		_ = v972
		var v974 int32
		_ = v974
		var v976 int64
		_ = v976
		var v978 int64
		_ = v978
		var v982 int64
		_ = v982
		var v984 int32
		_ = v984
		var v986 int64
		_ = v986
		var v988 int64
		_ = v988
		var v992 int64
		_ = v992
		var v994 int32
		_ = v994
		var v996 int64
		_ = v996
		var v998 int64
		_ = v998
		var v1000 int64
		_ = v1000
		var v1002 int32
		_ = v1002
		var v1004 int64
		_ = v1004
		var v1006 int32
		_ = v1006
		var v1007 int32
		_ = v1007
		var v1013 int32
		_ = v1013
		var v1014 int32
		_ = v1014
		var v1017 int64
		_ = v1017
		var v1024 int64
		_ = v1024
		var v1026 int64
		_ = v1026
		var v1033 int32
		_ = v1033
		var v1034 int32
		_ = v1034
		var v1039 int64
		_ = v1039
		var v1041 int32
		_ = v1041
		var v1043 int64
		_ = v1043
		var v1045 int64
		_ = v1045
		var v1047 int32
		_ = v1047
		var v1049 int64
		_ = v1049
		var v1060 int32
		_ = v1060
		var v1061 int64
		_ = v1061
		var v1062 int64
		_ = v1062
		var v1069 int64
		_ = v1069
		var v1072 int32
		_ = v1072
		var v1074 int64
		_ = v1074
		var v1076 int64
		_ = v1076
		var v1078 int32
		_ = v1078
		var v1080 int64
		_ = v1080
		var v1084 int64
		_ = v1084
		var v1085 int32
		_ = v1085
		var v1093 int32
		_ = v1093
		var v1094 int64
		_ = v1094
		var v1102 int64
		_ = v1102
		var v1105 int64
		_ = v1105
		var v1107 int64
		_ = v1107
		var v1111 int64
		_ = v1111
		var v1113 int32
		_ = v1113
		var v1115 int64
		_ = v1115
		var v1117 int64
		_ = v1117
		var v1127 int64
		_ = v1127
		var v1133 int32
		_ = v1133
		var v1135 int64
		_ = v1135
		var v1138 int64
		_ = v1138
		var v1140 int64
		_ = v1140
		var v1144 int64
		_ = v1144
		var v1146 int32
		_ = v1146
		var v1148 int64
		_ = v1148
		var v1150 int64
		_ = v1150
		var v1154 int64
		_ = v1154
		var v1156 int32
		_ = v1156
		var v1158 int64
		_ = v1158
		var v1160 int64
		_ = v1160
		var v1164 int64
		_ = v1164
		var v1166 int32
		_ = v1166
		var v1168 int64
		_ = v1168
		var v1170 int64
		_ = v1170
		var v1174 int64
		_ = v1174
		var v1176 int32
		_ = v1176
		var v1178 int64
		_ = v1178
		var v1180 int64
		_ = v1180
		var v1184 int64
		_ = v1184
		var v1186 int32
		_ = v1186
		var v1188 int64
		_ = v1188
		var v1190 int64
		_ = v1190
		var v1198 int64
		_ = v1198
		var v1204 int32
		_ = v1204
		var v1212 int64
		_ = v1212
		var v1224 int32
		_ = v1224
		var v1225 int64
		_ = v1225
		var v1226 int64
		_ = v1226
		var v1233 int64
		_ = v1233
		var v1236 int32
		_ = v1236
		var v1238 int64
		_ = v1238
		var v1240 int64
		_ = v1240
		var v1242 int32
		_ = v1242
		var v1244 int64
		_ = v1244
		var v1246 int64
		_ = v1246
		var v1247 int32
		_ = v1247
		var v1254 int64
		_ = v1254
		var v1257 int64
		_ = v1257
		var v1259 int64
		_ = v1259
		var v1261 int32
		_ = v1261
		var v1263 int64
		_ = v1263
		var v1266 int64
		_ = v1266
		var v1268 int32
		_ = v1268
		var v1270 int64
		_ = v1270
		var v1272 int64
		_ = v1272
		var v1274 int32
		_ = v1274
		var v1276 int64
		_ = v1276
		var v1281 int64
		_ = v1281
		var v1283 int32
		_ = v1283
		var v1285 int64
		_ = v1285
		var v1287 int64
		_ = v1287
		var v1289 int32
		_ = v1289
		var v1291 int64
		_ = v1291
		var v1293 int64
		_ = v1293
		var v1297 int64
		_ = v1297
		var v1299 int32
		_ = v1299
		var v1301 int64
		_ = v1301
		var v1303 int64
		_ = v1303
		var v1307 int64
		_ = v1307
		var v1309 int32
		_ = v1309
		var v1311 int64
		_ = v1311
		var v1313 int64
		_ = v1313
		var v1317 int64
		_ = v1317
		var v1319 int32
		_ = v1319
		var v1321 int64
		_ = v1321
		var v1323 int64
		_ = v1323
		var v1327 int64
		_ = v1327
		var v1329 int32
		_ = v1329
		var v1331 int64
		_ = v1331
		var v1337 int32
		_ = v1337
		var v1341 int32
		_ = v1341
		var v1345 int64
		_ = v1345
		var v1348 int64
		_ = v1348
		var v1350 int32
		_ = v1350
		var v1352 int64
		_ = v1352
		var v1356 int32
		_ = v1356
		v9 = m.G0
		v11 = v9 - int64(16)
		m.G0 = v11
		v16 = l1 & int32(255)
		v21 = (base.B2i32(v16 != int32(22)) | l2) & int32(1)
		if v21 != 0 {
			v22 = int64(948876)
		} else {
			v22 = int64(947212)
		}
		switch v16 - int32(11) {
		case 0:
			if base.GuardedLinearMemory {
				if uint64(v11) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 12 || uint64(v11) > memSize-12 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(v11)+8)) = l4
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11) > memSize-8 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(v11)+4)) = l3
			if base.GuardedLinearMemory {
				if uint64(v22) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 4 || uint64(v22) > memSize-4 {
					goto trapMem
				}
			}
			v30 = *(*int32)(unsafe.Add(mBase, uint64(v22)))
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			v40 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
			if base.Ui32(v40) < base.Ui32(v30) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v30
			} else {
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v43 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(v43) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v46 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v48 = int32(32)
				if base.GuardedLinearMemory {
					if uint64(v46+v43) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v46+v43) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v46+v43))) = uint8(v48)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v50 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v52 = v50 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v52
				v56 = v52
			} else {
				v54 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v54)
				v56 = v43
			}
			if base.Ui32(v30) < base.Ui32(int32(128)) {
				v170 = v30
				v172 = v56
				if base.Ui64(int64(32768)) <= base.Ui64(v172) {
					v233 = v172
					v239 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
					v247 = v233
					v253 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v253)
					v261 = v247
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v180 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v180+v172) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v180+v172) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v180+v172))) = uint8(v170)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v183 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v185 = v183 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v185
					if base.Ui64(int64(32766)) < base.Ui64(v183) {
						v233 = v185
						v239 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
						v247 = v233
						v253 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v253)
						v261 = v247
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v189 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v191 = int32(167)
						if base.GuardedLinearMemory {
							if uint64(v189+v185) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v189+v185) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v189+v185))) = uint8(v191)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v193 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v195 = v193 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v195
						if base.Ui64(int64(32767)) < base.Ui64(v195) {
							v247 = v195
							v253 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v253)
							v261 = v247
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v219 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v221 = int32(65)
							if base.GuardedLinearMemory {
								if uint64(v219+v195) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v219+v195) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v219+v195))) = uint8(v221)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v223 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v225 = v223 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v225
							v261 = v225
						}
					}
				}
			} else {
				if base.Ui64(int64(32767)) < base.Ui64(v56) {
					v233 = v56
					v239 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
					v247 = v233
					v253 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v253)
					v261 = v247
				} else {
					v66 = v30
					v68 = v56
					v69 = base.I64_extend_i32_u(v30)
					for {
						__steps--
						if __steps < 0 {
							__steps = base.StepsOut(m, __steps)
						}
						if base.Ui64(v68) <= base.Ui64(int64(32767)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v76 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v79 = v66 | int32(128)
							if base.GuardedLinearMemory {
								if uint64(v76+v68) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v76+v68) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v76+v68))) = uint8(v79)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v81 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v83 = v81 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v83
							v87 = v83
						} else {
							v85 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v85)
							v87 = v68
						}
						v91 = int64(base.Ui64(v69) >> (uint(int64(7)) % 64))
						v92 = base.I32_wrap_i64(v91)
						if base.B2i32(base.Ui64(v69) < base.Ui64(int64(16384))) == int32(0) {
							v66 = v92
							v68 = v87
							v69 = v91
							continue
						} else {
							break
						}
						break
					}
					v170 = v92
					v172 = v87
					if base.Ui64(int64(32768)) <= base.Ui64(v172) {
						v233 = v172
						v239 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
						v247 = v233
						v253 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v253)
						v261 = v247
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v180 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v180+v172) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v180+v172) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v180+v172))) = uint8(v170)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v183 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v185 = v183 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v185
						if base.Ui64(int64(32766)) < base.Ui64(v183) {
							v233 = v185
							v239 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
							v247 = v233
							v253 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v253)
							v261 = v247
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v189 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v191 = int32(167)
							if base.GuardedLinearMemory {
								if uint64(v189+v185) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v189+v185) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v189+v185))) = uint8(v191)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v193 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v195 = v193 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v195
							if base.Ui64(int64(32767)) < base.Ui64(v195) {
								v247 = v195
								v253 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v253)
								v261 = v247
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v219 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v221 = int32(65)
								if base.GuardedLinearMemory {
									if uint64(v219+v195) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v219+v195) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v219+v195))) = uint8(v221)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v223 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v225 = v223 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v225
								v261 = v225
							}
						}
					}
				}
			}
			v274 = int32(0)
			v275 = v261
			v276 = int64(16777216)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				if base.Ui64(v275) < base.Ui64(int64(32768)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v283 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v286 = v274 | int32(128)
					if base.GuardedLinearMemory {
						if uint64(v283+v275) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v283+v275) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v283+v275))) = uint8(v286)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v288 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v290 = v288 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v290
					v294 = v290
				} else {
					v292 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v292)
					v294 = v275
				}
				v296 = int64(base.Ui64(v276) >> (uint(int64(7)) % 64))
				v297 = base.I32_wrap_i64(v296)
				if base.Ui64(int64(16383)) < base.Ui64(v276) {
					v274 = v297
					v275 = v294
					v276 = v296
					continue
				} else {
				}
				if v297&int32(64) != 0 {
					v274 = v297
					v275 = v294
					v276 = v296
					continue
				} else {
					break
				}
				break
			}
			if base.Ui64(int64(32768)) <= base.Ui64(v294) {
				v341 = v294
				v343 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v343)
				v345 = v341
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v304 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v304+v294) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v304+v294) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v304+v294))) = uint8(v297)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v307 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v309 = v307 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v309
				if base.Ui64(int64(32766)) < base.Ui64(v307) {
					v341 = v309
					v343 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v343)
					v345 = v341
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v313 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v315 = int32(113)
					if base.GuardedLinearMemory {
						if uint64(v313+v309) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v313+v309) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v313+v309))) = uint8(v315)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v317 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v319 = v317 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v319
					if base.Ui64(int64(32766)) < base.Ui64(v317) {
						v341 = v319
						v343 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v343)
						v345 = v341
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v323 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v325 = int32(4)
						if base.GuardedLinearMemory {
							if uint64(v323+v319) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v323+v319) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v323+v319))) = uint8(v325)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v327 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v329 = v327 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v329
						if base.Ui64(int64(32766)) < base.Ui64(v327) {
							v341 = v329
							v343 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v343)
							v345 = v341
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v333 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v335 = int32(127)
							if base.GuardedLinearMemory {
								if uint64(v333+v329) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v333+v329) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v333+v329))) = uint8(v335)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v337 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v339 = v337 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v339
							v345 = v339
						}
					}
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			v347 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
			v348 = int32(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v347 + v348
			v354 = l2 & v348
			if v354 != 0 {
				v355 = v348
			} else {
				v355 = int32(33)
			}
			if v354 != 0 {
				v358 = int64(9007199254740991)
			} else {
				v358 = int64(72057594037927935)
			}
			if base.GuardedLinearMemory {
				if uint64(v9)+uint64(_consts[4362]) >= m.MaxMem {
					goto trapMem
				}
			}
			v365 = v345
			v367 = int64(0)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 4 || uint64(v11+int64(4)+v367<<(uint(int64(2))%64)) > memSize-4 {
						goto trapMem
					}
				}
				v374 = *(*int32)(unsafe.Add(mBase, uint64(v11+int64(4)+v367<<(uint(int64(2))%64))))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				v375 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
				if base.Ui32(v375) < base.Ui32(v374) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v374
				} else {
				}
				if base.Ui64(v365) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v380 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v382 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v380+v365) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v380+v365) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v380+v365))) = uint8(v382)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v384 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v386 = v384 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v386
					v390 = v386
				} else {
					v388 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v388)
					v390 = v365
				}
				if base.Ui32(int32(128)) <= base.Ui32(v374) {
					if base.Ui64(int64(32767)) < base.Ui64(v390) {
						v468 = v390
						v474 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v474)
						v539 = v468
						v545 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
						v553 = v539
					} else {
						v401 = v374
						v402 = v390
						v403 = base.I64_extend_i32_u(v374)
						for {
							__steps--
							if __steps < 0 {
								__steps = base.StepsOut(m, __steps)
							}
							if base.Ui64(v402) <= base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v410 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v413 = v401 | int32(128)
								if base.GuardedLinearMemory {
									if uint64(v410+v402) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v410+v402) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v410+v402))) = uint8(v413)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v415 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v417 = v415 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v417
								v421 = v417
							} else {
								v419 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v419)
								v421 = v402
							}
							v425 = int64(base.Ui64(v403) >> (uint(int64(7)) % 64))
							v426 = base.I32_wrap_i64(v425)
							if base.B2i32(base.Ui64(v403) < base.Ui64(int64(16384))) == int32(0) {
								v401 = v426
								v402 = v421
								v403 = v425
								continue
							} else {
								break
							}
							break
						}
						v434 = v426
						v435 = v421
						if base.Ui64(int64(32768)) <= base.Ui64(v435) {
							v468 = v435
							v474 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v474)
							v539 = v468
							v545 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
							v553 = v539
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v443 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v443+v435) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v443+v435) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v443+v435))) = uint8(v434)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v446 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v448 = v446 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v448
							if base.Ui64(int64(32766)) < base.Ui64(v446) {
								v468 = v448
								v474 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v474)
								v539 = v468
								v545 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
								v553 = v539
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v452 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v454 = int32(66)
								if base.GuardedLinearMemory {
									if uint64(v452+v448) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v452+v448) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v452+v448))) = uint8(v454)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v456 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v458 = v456 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v458
								if base.Ui64(v456) < base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v476 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									if base.GuardedLinearMemory {
										if uint64(v476+v458) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v476+v458) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v476+v458))) = uint8(v355)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v479 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v481 = v479 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v481
									if base.Ui64(int64(32766)) < base.Ui64(v479) {
										v539 = v481
										v545 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
										v553 = v539
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v485 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v487 = int32(134)
										if base.GuardedLinearMemory {
											if uint64(v485+v481) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v485+v481) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v485+v481))) = uint8(v487)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v489 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v491 = v489 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v491
										if base.Ui64(int64(32766)) < base.Ui64(v489) {
											v539 = v491
											v545 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
											v553 = v539
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v495 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v497 = int32(66)
											if base.GuardedLinearMemory {
												if uint64(v495+v491) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v495+v491) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v495+v491))) = uint8(v497)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v499 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v501 = v499 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v501
											if base.Ui64(int64(32766)) < base.Ui64(v499) {
												v539 = v501
												v545 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
												v553 = v539
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v505 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v507 = int32(1)
												if base.GuardedLinearMemory {
													if uint64(v505+v501) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v505+v501) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v505+v501))) = uint8(v507)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v509 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v511 = v509 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v511
												if base.Ui64(int64(32766)) < base.Ui64(v509) {
													v539 = v511
													v545 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
													v553 = v539
												} else {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v515 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v517 = int32(125)
													if base.GuardedLinearMemory {
														if uint64(v515+v511) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v515+v511) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v515+v511))) = uint8(v517)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v519 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v521 = v519 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v521
													if base.Ui64(int64(32766)) < base.Ui64(v519) {
														v539 = v521
														v545 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
														v553 = v539
													} else {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v525 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														v527 = int32(66)
														if base.GuardedLinearMemory {
															if uint64(v525+v521) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v525+v521) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v525+v521))) = uint8(v527)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														v529 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
														v531 = v529 + int64(1)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v531
														v553 = v531
													}
												}
											}
										}
									}
								} else {
									v468 = v458
									v474 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v474)
									v539 = v468
									v545 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
									v553 = v539
								}
							}
						}
					}
				} else {
					v434 = v374
					v435 = v390
					if base.Ui64(int64(32768)) <= base.Ui64(v435) {
						v468 = v435
						v474 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v474)
						v539 = v468
						v545 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
						v553 = v539
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v443 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v443+v435) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v443+v435) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v443+v435))) = uint8(v434)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v446 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v448 = v446 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v448
						if base.Ui64(int64(32766)) < base.Ui64(v446) {
							v468 = v448
							v474 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v474)
							v539 = v468
							v545 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
							v553 = v539
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v452 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v454 = int32(66)
							if base.GuardedLinearMemory {
								if uint64(v452+v448) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v452+v448) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v452+v448))) = uint8(v454)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v456 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v458 = v456 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v458
							if base.Ui64(v456) < base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v476 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v476+v458) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v476+v458) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v476+v458))) = uint8(v355)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v479 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v481 = v479 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v481
								if base.Ui64(int64(32766)) < base.Ui64(v479) {
									v539 = v481
									v545 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
									v553 = v539
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v485 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v487 = int32(134)
									if base.GuardedLinearMemory {
										if uint64(v485+v481) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v485+v481) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v485+v481))) = uint8(v487)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v489 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v491 = v489 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v491
									if base.Ui64(int64(32766)) < base.Ui64(v489) {
										v539 = v491
										v545 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
										v553 = v539
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v495 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v497 = int32(66)
										if base.GuardedLinearMemory {
											if uint64(v495+v491) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v495+v491) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v495+v491))) = uint8(v497)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v499 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v501 = v499 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v501
										if base.Ui64(int64(32766)) < base.Ui64(v499) {
											v539 = v501
											v545 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
											v553 = v539
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v505 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v507 = int32(1)
											if base.GuardedLinearMemory {
												if uint64(v505+v501) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v505+v501) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v505+v501))) = uint8(v507)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v509 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v511 = v509 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v511
											if base.Ui64(int64(32766)) < base.Ui64(v509) {
												v539 = v511
												v545 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
												v553 = v539
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v515 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v517 = int32(125)
												if base.GuardedLinearMemory {
													if uint64(v515+v511) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v515+v511) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v515+v511))) = uint8(v517)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v519 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v521 = v519 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v521
												if base.Ui64(int64(32766)) < base.Ui64(v519) {
													v539 = v521
													v545 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
													v553 = v539
												} else {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v525 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v527 = int32(66)
													if base.GuardedLinearMemory {
														if uint64(v525+v521) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v525+v521) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v525+v521))) = uint8(v527)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v529 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v531 = v529 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v531
													v553 = v531
												}
											}
										}
									}
								}
							} else {
								v468 = v458
								v474 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v474)
								v539 = v468
								v545 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v545)
								v553 = v539
							}
						}
					}
				}
				v565 = int32(255)
				v566 = v553
				v567 = v358
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if base.Ui64(v566) < base.Ui64(int64(32768)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v574 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v577 = v565 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v574+v566) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v574+v566) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v574+v566))) = uint8(v577)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v579 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v581 = v579 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v581
						v585 = v581
					} else {
						v583 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v583)
						v585 = v566
					}
					v587 = int64(base.Ui64(v567) >> (uint(int64(7)) % 64))
					v588 = base.I32_wrap_i64(v587)
					if base.Ui64(int64(16383)) < base.Ui64(v567) {
						v565 = v588
						v566 = v585
						v567 = v587
						continue
					} else {
					}
					if v588&int32(64) != 0 {
						v565 = v588
						v566 = v585
						v567 = v587
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v585) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v595 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v595+v585) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v595+v585) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v595+v585))) = uint8(v588)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v598 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v600 = v598 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v600
					v604 = v600
				} else {
					v602 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v602)
					v604 = v585
				}
				if base.Ui64(v604) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v607 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v609 = int32(90)
					if base.GuardedLinearMemory {
						if uint64(v607+v604) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v607+v604) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v607+v604))) = uint8(v609)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v611 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v613 = v611 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v613
					v617 = v613
				} else {
					v615 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v615)
					v617 = v604
				}
				if v367 == int64(0) {
					v632 = v617
				} else {
					if base.Ui64(v617) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v622 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v624 = int32(113)
						if base.GuardedLinearMemory {
							if uint64(v622+v617) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v622+v617) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v622+v617))) = uint8(v624)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v626 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v628 = v626 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v628
						v632 = v628
					} else {
						v630 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v630)
						v632 = v617
					}
				}
				v634 = v367 + int64(1)
				if v634 != int64(2) {
					v365 = v632
					v367 = v634
					continue
				} else {
					break
				}
				break
			}
			if base.Ui64(int64(32767)) < base.Ui64(v632) {
				v678 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v678)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v638 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v640 = int32(5)
				if base.GuardedLinearMemory {
					if uint64(v638+v632) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v638+v632) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v638+v632))) = uint8(v640)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v642 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v644 = v642 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v644
				if base.Ui64(int64(32766)) < base.Ui64(v642) {
					v678 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v678)
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v648 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v650 = int32(65)
					if base.GuardedLinearMemory {
						if uint64(v648+v644) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v648+v644) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v648+v644))) = uint8(v650)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v652 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v654 = v652 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v654
					if base.Ui64(int64(32766)) < base.Ui64(v652) {
						v678 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v678)
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v658 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v660 = int32(1)
						if base.GuardedLinearMemory {
							if uint64(v658+v654) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v658+v654) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v658+v654))) = uint8(v660)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v662 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v664 = v662 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v664
						if base.Ui64(int64(32766)) < base.Ui64(v662) {
							v678 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v678)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v668 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v670 = int32(11)
							if base.GuardedLinearMemory {
								if uint64(v668+v664) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v668+v664) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v668+v664))) = uint8(v670)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v672 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v672 + int64(1)
						}
					}
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			v682 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v682 - int32(1)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v1345 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(v1345) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v1348 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v1350 = int32(113)
				if base.GuardedLinearMemory {
					if uint64(v1348+v1345) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1348+v1345) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v1348+v1345))) = uint8(v1350)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v1352 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1352 + int64(1)
			} else {
				v1356 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1356)
			}
		case 1, 11:
			if base.GuardedLinearMemory {
				if uint64(v11) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(v11)+12)) = l3
			if base.GuardedLinearMemory {
				if uint64(v22) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 4 || uint64(v22) > memSize-4 {
					goto trapMem
				}
			}
			v690 = *(*int32)(unsafe.Add(mBase, uint64(v22)))
			if v21&int32(255) != 0 {
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				v699 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
				if base.Ui32(v699) < base.Ui32(v690) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v690
				} else {
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v702 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if base.Ui64(v702) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v705 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v707 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v705+v702) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v705+v702) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v705+v702))) = uint8(v707)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v709 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v711 = v709 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v711
					v715 = v711
				} else {
					v713 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v713)
					v715 = v702
				}
				if base.Ui32(v690) < base.Ui32(int32(128)) {
					v829 = v690
					v831 = v715
					if base.Ui64(int64(32768)) <= base.Ui64(v831) {
						v892 = v831
						v898 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(l0) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
						v906 = v892
						v912 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(l0) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
						v920 = v906
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v839 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v839+v831) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v839+v831) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v839+v831))) = uint8(v829)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v842 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v844 = v842 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v844
						if base.Ui64(int64(32766)) < base.Ui64(v842) {
							v892 = v844
							v898 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
							v906 = v892
							v912 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
							v920 = v906
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v848 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v850 = int32(167)
							if base.GuardedLinearMemory {
								if uint64(v848+v844) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v848+v844) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v848+v844))) = uint8(v850)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v852 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v874 = v852 + int64(1)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v874
							if base.Ui64(int64(32767)) < base.Ui64(v874) {
								v906 = v874
								v912 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(l0) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
								v920 = v906
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v878 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v880 = int32(65)
								if base.GuardedLinearMemory {
									if uint64(v878+v874) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v878+v874) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v878+v874))) = uint8(v880)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v882 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v884 = v882 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v884
								v920 = v884
							}
						}
					}
				} else {
					if base.Ui64(int64(32767)) < base.Ui64(v715) {
						v892 = v715
						v898 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(l0) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
						v906 = v892
						v912 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(l0) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
						v920 = v906
					} else {
						v725 = v690
						v727 = v715
						v728 = base.I64_extend_i32_u(v690)
						for {
							__steps--
							if __steps < 0 {
								__steps = base.StepsOut(m, __steps)
							}
							if base.Ui64(v727) <= base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v735 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v738 = v725 | int32(128)
								if base.GuardedLinearMemory {
									if uint64(v735+v727) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v735+v727) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v735+v727))) = uint8(v738)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v740 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v742 = v740 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v742
								v746 = v742
							} else {
								v744 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v744)
								v746 = v727
							}
							v750 = int64(base.Ui64(v728) >> (uint(int64(7)) % 64))
							v751 = base.I32_wrap_i64(v750)
							if base.B2i32(base.Ui64(v728) < base.Ui64(int64(16384))) == int32(0) {
								v725 = v751
								v727 = v746
								v728 = v750
								continue
							} else {
								break
							}
							break
						}
						v829 = v751
						v831 = v746
						if base.Ui64(int64(32768)) <= base.Ui64(v831) {
							v892 = v831
							v898 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
							v906 = v892
							v912 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
							v920 = v906
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v839 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v839+v831) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v839+v831) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v839+v831))) = uint8(v829)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v842 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v844 = v842 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v844
							if base.Ui64(int64(32766)) < base.Ui64(v842) {
								v892 = v844
								v898 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(l0) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
								v906 = v892
								v912 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(l0) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
								v920 = v906
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v848 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v850 = int32(167)
								if base.GuardedLinearMemory {
									if uint64(v848+v844) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v848+v844) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v848+v844))) = uint8(v850)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v852 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v874 = v852 + int64(1)
								if base.GuardedLinearMemory {
									if uint64(l0) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v874
								if base.Ui64(int64(32767)) < base.Ui64(v874) {
									v906 = v874
									v912 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(l0) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
									v920 = v906
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v878 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v880 = int32(65)
									if base.GuardedLinearMemory {
										if uint64(v878+v874) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v878+v874) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v878+v874))) = uint8(v880)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v882 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v884 = v882 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v884
									v920 = v884
								}
							}
						}
					}
				}
			} else {
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v754 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if base.Ui64(int64(32767)) < base.Ui64(v754) {
					v775 = v754
					v777 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v777)
					v779 = v775
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v757 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v759 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v757+v754) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v757+v754) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v757+v754))) = uint8(v759)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v761 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v763 = v761 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v763
					if base.Ui64(int64(32766)) < base.Ui64(v761) {
						v775 = v763
						v777 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v777)
						v779 = v775
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v767 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v769 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v767+v763) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v767+v763) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v767+v763))) = uint8(v769)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v771 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v773 = v771 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v773
						v779 = v773
					}
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
						goto trapMem
					}
				}
				v781 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
				if v781 != 0 {
					if base.Ui64(int64(32767)) < base.Ui64(v779) {
						v892 = v779
						v898 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(l0) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
						v906 = v892
						v912 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(l0) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
						v920 = v906
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v784 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v786 = int32(167)
						if base.GuardedLinearMemory {
							if uint64(v784+v779) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v784+v779) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v784+v779))) = uint8(v786)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v788 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v790 = v788 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v790
						v792 = v790
						if base.Ui64(int64(32767)) < base.Ui64(v792) {
							v892 = v792
							v898 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
							v906 = v892
							v912 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
							v920 = v906
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v795 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v797 = int32(40)
							if base.GuardedLinearMemory {
								if uint64(v795+v792) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v795+v792) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v795+v792))) = uint8(v797)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v799 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v801 = v799 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v801
							if base.Ui64(int64(32766)) < base.Ui64(v799) {
								v892 = v801
								v898 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(l0) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
								v906 = v892
								v912 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(l0) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
								v920 = v906
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v805 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v807 = int32(2)
								if base.GuardedLinearMemory {
									if uint64(v805+v801) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v805+v801) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v805+v801))) = uint8(v807)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v809 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v811 = v809 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v811
								if base.Ui64(int64(32767)) <= base.Ui64(v809) {
									v906 = v811
									v912 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(l0) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
									v920 = v906
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v815 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v817 = int32(140)
									if base.GuardedLinearMemory {
										if uint64(v815+v811) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v815+v811) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v815+v811))) = uint8(v817)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v819 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v821 = v819 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v821
									if base.Ui64(v819) < base.Ui64(int64(32767)) {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v855 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v857 = int32(2)
										if base.GuardedLinearMemory {
											if uint64(v855+v821) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v855+v821) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v855+v821))) = uint8(v857)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v859 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v874 = v859 + int64(1)
										if base.GuardedLinearMemory {
											if uint64(l0) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v874
										if base.Ui64(int64(32767)) < base.Ui64(v874) {
											v906 = v874
											v912 = int32(0)
											if base.GuardedLinearMemory {
												if uint64(l0) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
											v920 = v906
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v878 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v880 = int32(65)
											if base.GuardedLinearMemory {
												if uint64(v878+v874) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v878+v874) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v878+v874))) = uint8(v880)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v882 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v884 = v882 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v884
											v920 = v884
										}
									} else {
										v906 = v821
										v912 = int32(0)
										if base.GuardedLinearMemory {
											if uint64(l0) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
										v920 = v906
									}
								}
							}
						}
					}
				} else {
					v792 = v779
					if base.Ui64(int64(32767)) < base.Ui64(v792) {
						v892 = v792
						v898 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(l0) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
						v906 = v892
						v912 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(l0) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
						v920 = v906
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v795 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v797 = int32(40)
						if base.GuardedLinearMemory {
							if uint64(v795+v792) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v795+v792) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v795+v792))) = uint8(v797)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v799 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v801 = v799 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v801
						if base.Ui64(int64(32766)) < base.Ui64(v799) {
							v892 = v801
							v898 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v898)
							v906 = v892
							v912 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
							v920 = v906
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v805 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v807 = int32(2)
							if base.GuardedLinearMemory {
								if uint64(v805+v801) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v805+v801) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v805+v801))) = uint8(v807)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v809 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v811 = v809 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v811
							if base.Ui64(int64(32767)) <= base.Ui64(v809) {
								v906 = v811
								v912 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(l0) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
								v920 = v906
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v815 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v817 = int32(140)
								if base.GuardedLinearMemory {
									if uint64(v815+v811) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v815+v811) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v815+v811))) = uint8(v817)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v819 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v821 = v819 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v821
								if base.Ui64(v819) < base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v855 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v857 = int32(2)
									if base.GuardedLinearMemory {
										if uint64(v855+v821) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v855+v821) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v855+v821))) = uint8(v857)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v859 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v874 = v859 + int64(1)
									if base.GuardedLinearMemory {
										if uint64(l0) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v874
									if base.Ui64(int64(32767)) < base.Ui64(v874) {
										v906 = v874
										v912 = int32(0)
										if base.GuardedLinearMemory {
											if uint64(l0) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
										v920 = v906
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v878 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v880 = int32(65)
										if base.GuardedLinearMemory {
											if uint64(v878+v874) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v878+v874) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v878+v874))) = uint8(v880)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v882 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v884 = v882 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v884
										v920 = v884
									}
								} else {
									v906 = v821
									v912 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(l0) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v912)
									v920 = v906
								}
							}
						}
					}
				}
			}
			v933 = int32(0)
			v934 = v920
			v935 = int64(16777216)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				if base.Ui64(v934) < base.Ui64(int64(32768)) {
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v942 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v945 = v933 | int32(128)
					if base.GuardedLinearMemory {
						if uint64(v942+v934) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v942+v934) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v942+v934))) = uint8(v945)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v947 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v949 = v947 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v949
					v953 = v949
				} else {
					v951 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v951)
					v953 = v934
				}
				v955 = int64(base.Ui64(v935) >> (uint(int64(7)) % 64))
				v956 = base.I32_wrap_i64(v955)
				if base.Ui64(int64(16383)) < base.Ui64(v935) {
					v933 = v956
					v934 = v953
					v935 = v955
					continue
				} else {
				}
				if v956&int32(64) != 0 {
					v933 = v956
					v934 = v953
					v935 = v955
					continue
				} else {
					break
				}
				break
			}
			if base.Ui64(int64(32768)) <= base.Ui64(v953) {
				v1000 = v953
				v1002 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1002)
				v1004 = v1000
			} else {
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v963 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v963+v953) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v963+v953) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v963+v953))) = uint8(v956)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v966 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v968 = v966 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v968
				if base.Ui64(int64(32766)) < base.Ui64(v966) {
					v1000 = v968
					v1002 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1002)
					v1004 = v1000
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v972 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v974 = int32(113)
					if base.GuardedLinearMemory {
						if uint64(v972+v968) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v972+v968) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v972+v968))) = uint8(v974)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v976 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v978 = v976 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v978
					if base.Ui64(int64(32766)) < base.Ui64(v976) {
						v1000 = v978
						v1002 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(l0) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1002)
						v1004 = v1000
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v982 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v984 = int32(4)
						if base.GuardedLinearMemory {
							if uint64(v982+v978) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v982+v978) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v982+v978))) = uint8(v984)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v986 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v988 = v986 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v988
						if base.Ui64(int64(32766)) < base.Ui64(v986) {
							v1000 = v988
							v1002 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(l0) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1002)
							v1004 = v1000
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v992 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v994 = int32(127)
							if base.GuardedLinearMemory {
								if uint64(v992+v988) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v992+v988) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v992+v988))) = uint8(v994)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v996 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v998 = v996 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v998
							v1004 = v998
						}
					}
				}
			}
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			v1006 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
			v1007 = int32(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v1006 + v1007
			v1013 = l2 & v1007
			if v1013 != 0 {
				v1014 = v1007
			} else {
				v1014 = int32(33)
			}
			if v1013 != 0 {
				v1017 = int64(9007199254740991)
			} else {
				v1017 = int64(72057594037927935)
			}
			if base.GuardedLinearMemory {
				if uint64(v9)+uint64(_consts[2049]) >= m.MaxMem {
					goto trapMem
				}
			}
			v1024 = v1004
			v1026 = int64(0)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 4 || uint64(v11+int64(12)+v1026<<(uint(int64(2))%64)) > memSize-4 {
						goto trapMem
					}
				}
				v1033 = *(*int32)(unsafe.Add(mBase, uint64(v11+int64(12)+v1026<<(uint(int64(2))%64))))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				v1034 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
				if base.Ui32(v1034) < base.Ui32(v1033) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v1033
				} else {
				}
				if base.Ui64(v1024) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v1039 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v1041 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v1039+v1024) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1039+v1024) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v1039+v1024))) = uint8(v1041)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v1043 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v1045 = v1043 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1045
					v1049 = v1045
				} else {
					v1047 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1047)
					v1049 = v1024
				}
				if base.Ui32(int32(128)) <= base.Ui32(v1033) {
					if base.Ui64(int64(32767)) < base.Ui64(v1049) {
						v1127 = v1049
						v1133 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1133)
						v1198 = v1127
						v1204 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
						v1212 = v1198
					} else {
						v1060 = v1033
						v1061 = v1049
						v1062 = base.I64_extend_i32_u(v1033)
						for {
							__steps--
							if __steps < 0 {
								__steps = base.StepsOut(m, __steps)
							}
							if base.Ui64(v1061) <= base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v1069 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v1072 = v1060 | int32(128)
								if base.GuardedLinearMemory {
									if uint64(v1069+v1061) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1069+v1061) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v1069+v1061))) = uint8(v1072)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v1074 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v1076 = v1074 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1076
								v1080 = v1076
							} else {
								v1078 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1078)
								v1080 = v1061
							}
							v1084 = int64(base.Ui64(v1062) >> (uint(int64(7)) % 64))
							v1085 = base.I32_wrap_i64(v1084)
							if base.B2i32(base.Ui64(v1062) < base.Ui64(int64(16384))) == int32(0) {
								v1060 = v1085
								v1061 = v1080
								v1062 = v1084
								continue
							} else {
								break
							}
							break
						}
						v1093 = v1085
						v1094 = v1080
						if base.Ui64(int64(32768)) <= base.Ui64(v1094) {
							v1127 = v1094
							v1133 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1133)
							v1198 = v1127
							v1204 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
							v1212 = v1198
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v1102 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v1102+v1094) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1102+v1094) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v1102+v1094))) = uint8(v1093)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v1105 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v1107 = v1105 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1107
							if base.Ui64(int64(32766)) < base.Ui64(v1105) {
								v1127 = v1107
								v1133 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1133)
								v1198 = v1127
								v1204 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
								v1212 = v1198
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v1111 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v1113 = int32(66)
								if base.GuardedLinearMemory {
									if uint64(v1111+v1107) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1111+v1107) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v1111+v1107))) = uint8(v1113)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v1115 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v1117 = v1115 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1117
								if base.Ui64(v1115) < base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v1135 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									if base.GuardedLinearMemory {
										if uint64(v1135+v1117) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1135+v1117) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v1135+v1117))) = uint8(v1014)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v1138 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v1140 = v1138 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1140
									if base.Ui64(int64(32766)) < base.Ui64(v1138) {
										v1198 = v1140
										v1204 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
										v1212 = v1198
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v1144 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v1146 = int32(134)
										if base.GuardedLinearMemory {
											if uint64(v1144+v1140) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1144+v1140) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v1144+v1140))) = uint8(v1146)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v1148 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v1150 = v1148 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1150
										if base.Ui64(int64(32766)) < base.Ui64(v1148) {
											v1198 = v1150
											v1204 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
											v1212 = v1198
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v1154 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v1156 = int32(66)
											if base.GuardedLinearMemory {
												if uint64(v1154+v1150) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1154+v1150) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v1154+v1150))) = uint8(v1156)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v1158 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v1160 = v1158 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1160
											if base.Ui64(int64(32766)) < base.Ui64(v1158) {
												v1198 = v1160
												v1204 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
												v1212 = v1198
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v1164 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v1166 = int32(1)
												if base.GuardedLinearMemory {
													if uint64(v1164+v1160) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1164+v1160) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v1164+v1160))) = uint8(v1166)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v1168 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v1170 = v1168 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1170
												if base.Ui64(int64(32766)) < base.Ui64(v1168) {
													v1198 = v1170
													v1204 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
													v1212 = v1198
												} else {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v1174 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v1176 = int32(125)
													if base.GuardedLinearMemory {
														if uint64(v1174+v1170) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1174+v1170) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v1174+v1170))) = uint8(v1176)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v1178 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v1180 = v1178 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1180
													if base.Ui64(int64(32766)) < base.Ui64(v1178) {
														v1198 = v1180
														v1204 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
														v1212 = v1198
													} else {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v1184 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														v1186 = int32(66)
														if base.GuardedLinearMemory {
															if uint64(v1184+v1180) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1184+v1180) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v1184+v1180))) = uint8(v1186)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														v1188 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
														v1190 = v1188 + int64(1)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1190
														v1212 = v1190
													}
												}
											}
										}
									}
								} else {
									v1127 = v1117
									v1133 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1133)
									v1198 = v1127
									v1204 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
									v1212 = v1198
								}
							}
						}
					}
				} else {
					v1093 = v1033
					v1094 = v1049
					if base.Ui64(int64(32768)) <= base.Ui64(v1094) {
						v1127 = v1094
						v1133 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1133)
						v1198 = v1127
						v1204 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
						v1212 = v1198
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v1102 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v1102+v1094) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1102+v1094) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v1102+v1094))) = uint8(v1093)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v1105 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v1107 = v1105 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1107
						if base.Ui64(int64(32766)) < base.Ui64(v1105) {
							v1127 = v1107
							v1133 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1133)
							v1198 = v1127
							v1204 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
							v1212 = v1198
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v1111 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v1113 = int32(66)
							if base.GuardedLinearMemory {
								if uint64(v1111+v1107) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1111+v1107) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v1111+v1107))) = uint8(v1113)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v1115 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v1117 = v1115 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1117
							if base.Ui64(v1115) < base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v1135 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								if base.GuardedLinearMemory {
									if uint64(v1135+v1117) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1135+v1117) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v1135+v1117))) = uint8(v1014)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v1138 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v1140 = v1138 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1140
								if base.Ui64(int64(32766)) < base.Ui64(v1138) {
									v1198 = v1140
									v1204 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
									v1212 = v1198
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v1144 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v1146 = int32(134)
									if base.GuardedLinearMemory {
										if uint64(v1144+v1140) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1144+v1140) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v1144+v1140))) = uint8(v1146)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v1148 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v1150 = v1148 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1150
									if base.Ui64(int64(32766)) < base.Ui64(v1148) {
										v1198 = v1150
										v1204 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
										v1212 = v1198
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v1154 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v1156 = int32(66)
										if base.GuardedLinearMemory {
											if uint64(v1154+v1150) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1154+v1150) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v1154+v1150))) = uint8(v1156)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v1158 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v1160 = v1158 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1160
										if base.Ui64(int64(32766)) < base.Ui64(v1158) {
											v1198 = v1160
											v1204 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
											v1212 = v1198
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v1164 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v1166 = int32(1)
											if base.GuardedLinearMemory {
												if uint64(v1164+v1160) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1164+v1160) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v1164+v1160))) = uint8(v1166)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v1168 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v1170 = v1168 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1170
											if base.Ui64(int64(32766)) < base.Ui64(v1168) {
												v1198 = v1170
												v1204 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
												v1212 = v1198
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v1174 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v1176 = int32(125)
												if base.GuardedLinearMemory {
													if uint64(v1174+v1170) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1174+v1170) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v1174+v1170))) = uint8(v1176)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v1178 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v1180 = v1178 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1180
												if base.Ui64(int64(32766)) < base.Ui64(v1178) {
													v1198 = v1180
													v1204 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
													v1212 = v1198
												} else {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v1184 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v1186 = int32(66)
													if base.GuardedLinearMemory {
														if uint64(v1184+v1180) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1184+v1180) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v1184+v1180))) = uint8(v1186)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v1188 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v1190 = v1188 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1190
													v1212 = v1190
												}
											}
										}
									}
								}
							} else {
								v1127 = v1117
								v1133 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1133)
								v1198 = v1127
								v1204 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1204)
								v1212 = v1198
							}
						}
					}
				}
				v1224 = int32(255)
				v1225 = v1212
				v1226 = v1017
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if base.Ui64(v1225) < base.Ui64(int64(32768)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v1233 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v1236 = v1224 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v1233+v1225) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1233+v1225) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v1233+v1225))) = uint8(v1236)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v1238 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v1240 = v1238 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1240
						v1244 = v1240
					} else {
						v1242 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1242)
						v1244 = v1225
					}
					v1246 = int64(base.Ui64(v1226) >> (uint(int64(7)) % 64))
					v1247 = base.I32_wrap_i64(v1246)
					if base.Ui64(int64(16383)) < base.Ui64(v1226) {
						v1224 = v1247
						v1225 = v1244
						v1226 = v1246
						continue
					} else {
					}
					if v1247&int32(64) != 0 {
						v1224 = v1247
						v1225 = v1244
						v1226 = v1246
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v1244) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v1254 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v1254+v1244) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1254+v1244) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v1254+v1244))) = uint8(v1247)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v1257 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v1259 = v1257 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1259
					v1263 = v1259
				} else {
					v1261 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1261)
					v1263 = v1244
				}
				if base.Ui64(v1263) <= base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v1266 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v1268 = int32(90)
					if base.GuardedLinearMemory {
						if uint64(v1266+v1263) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1266+v1263) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v1266+v1263))) = uint8(v1268)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v1270 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v1272 = v1270 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1272
					v1276 = v1272
				} else {
					v1274 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1274)
					v1276 = v1263
				}
				if v1026 == int64(0) {
					v1291 = v1276
				} else {
					if base.Ui64(v1276) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v1281 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v1283 = int32(113)
						if base.GuardedLinearMemory {
							if uint64(v1281+v1276) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1281+v1276) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v1281+v1276))) = uint8(v1283)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v1285 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v1287 = v1285 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1287
						v1291 = v1287
					} else {
						v1289 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1289)
						v1291 = v1276
					}
				}
				v1293 = v1026 + int64(1)
				if v1293 != int64(1) {
					v1024 = v1291
					v1026 = v1293
					continue
				} else {
					break
				}
				break
			}
			if base.Ui64(int64(32767)) < base.Ui64(v1291) {
				v1337 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1337)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v1297 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v1299 = int32(5)
				if base.GuardedLinearMemory {
					if uint64(v1297+v1291) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1297+v1291) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v1297+v1291))) = uint8(v1299)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v1301 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v1303 = v1301 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1303
				if base.Ui64(int64(32766)) < base.Ui64(v1301) {
					v1337 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1337)
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v1307 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v1309 = int32(65)
					if base.GuardedLinearMemory {
						if uint64(v1307+v1303) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1307+v1303) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v1307+v1303))) = uint8(v1309)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v1311 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v1313 = v1311 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1313
					if base.Ui64(int64(32766)) < base.Ui64(v1311) {
						v1337 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1337)
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v1317 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v1319 = int32(1)
						if base.GuardedLinearMemory {
							if uint64(v1317+v1313) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1317+v1313) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v1317+v1313))) = uint8(v1319)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v1321 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v1323 = v1321 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1323
						if base.Ui64(int64(32766)) < base.Ui64(v1321) {
							v1337 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1337)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v1327 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v1329 = int32(11)
							if base.GuardedLinearMemory {
								if uint64(v1327+v1323) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1327+v1323) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v1327+v1323))) = uint8(v1329)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v1331 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1331 + int64(1)
						}
					}
				}
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			v1341 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v1341 - int32(1)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v1345 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(v1345) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v1348 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v1350 = int32(113)
				if base.GuardedLinearMemory {
					if uint64(v1348+v1345) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1348+v1345) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v1348+v1345))) = uint8(v1350)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v1352 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1352 + int64(1)
			} else {
				v1356 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1356)
			}
		default:
		}
		m.G0 = v11 + int64(16)
		m.StepsLeft = __steps
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15911(m *base.Module, l0 int64) {
	{
		mBase := m.M
		_ = mBase
		var v4 int64
		_ = v4
		var v7 int64
		_ = v7
		var v9 int32
		_ = v9
		var v11 int64
		_ = v11
		var v13 int64
		_ = v13
		var v17 int64
		_ = v17
		var v19 int32
		_ = v19
		var v21 int64
		_ = v21
		var v27 int32
		_ = v27
		var v31 int32
		_ = v31
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v4 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v4) {
			v27 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v27)
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v7 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v9 = int32(4)
			if base.GuardedLinearMemory {
				if uint64(v7+v4) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v7+v4) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v7+v4))) = uint8(v9)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v11 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v13 = v11 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v13
			if base.Ui64(int64(32766)) < base.Ui64(v11) {
				v27 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v27)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v17 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v19 = int32(64)
				if base.GuardedLinearMemory {
					if uint64(v17+v13) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v17+v13) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v17+v13))) = uint8(v19)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v21 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v21 + int64(1)
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
				goto trapMem
			}
		}
		v31 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v31 + int32(1)
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
