//go:build !arm64 && (!amd64 || !amd64.v2)

package p4

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p3"
	"unsafe"
)

func Fn15877(m *base.Module, l0 int64, l1 int64) {
	{
		mBase := m.M
		_ = mBase
		var v6 int32
		_ = v6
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
		var v24 int64
		_ = v24
		var v26 int32
		_ = v26
		var v28 int64
		_ = v28
		var v30 int64
		_ = v30
		var v32 int64
		_ = v32
		var v34 int32
		_ = v34
		var v36 int64
		_ = v36
		var v42 int32
		_ = v42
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
		var v80 int64
		_ = v80
		var v82 int32
		_ = v82
		var v84 int64
		_ = v84
		var v86 int64
		_ = v86
		var v90 int64
		_ = v90
		var v92 int32
		_ = v92
		var v94 int64
		_ = v94
		var v96 int64
		_ = v96
		var v98 int64
		_ = v98
		var v100 int32
		_ = v100
		var v102 int64
		_ = v102
		var v104 int32
		_ = v104
		var v111 int32
		_ = v111
		var v113 int64
		_ = v113
		var v115 int32
		_ = v115
		var v117 int64
		_ = v117
		var v119 int64
		_ = v119
		var v123 int64
		_ = v123
		var v125 int32
		_ = v125
		var v127 int64
		_ = v127
		var v129 int64
		_ = v129
		var v133 int64
		_ = v133
		var v135 int32
		_ = v135
		var v137 int64
		_ = v137
		var v139 int64
		_ = v139
		var v141 int64
		_ = v141
		var v143 int32
		_ = v143
		var v145 int64
		_ = v145
		var v149 int32
		_ = v149
		var v154 int64
		_ = v154
		var v157 int32
		_ = v157
		var v159 int64
		_ = v159
		var v161 int64
		_ = v161
		var v164 int64
		_ = v164
		var v165 int32
		_ = v165
		var v170 int32
		_ = v170
		var v172 int64
		_ = v172
		var v175 int64
		_ = v175
		var v177 int64
		_ = v177
		var v181 int64
		_ = v181
		var v183 int32
		_ = v183
		var v185 int64
		_ = v185
		var v187 int64
		_ = v187
		var v191 int64
		_ = v191
		var v193 int32
		_ = v193
		var v195 int64
		_ = v195
		var v202 int32
		_ = v202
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
		if base.Ui32(v6) < base.Ui32(int32(73)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = int32(73)
		} else {
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v11 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v11) {
			v32 = v11
			v34 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v34)
			v36 = v32
		} else {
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
			if base.Ui64(int64(32766)) < base.Ui64(v18) {
				v32 = v20
				v34 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v34)
				v36 = v32
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v24 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v26 = int32(73)
				if base.GuardedLinearMemory {
					if uint64(v24+v20) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v24+v20) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v24+v20))) = uint8(v26)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v28 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v30 = v28 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v30
				v36 = v30
			}
		}
		if l1 == int64(0) {
			v76 = v36
			if base.Ui64(int64(32767)) < base.Ui64(v76) {
				v98 = v76
				v100 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v100)
				v102 = v98
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v80 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v82 = int32(66)
				if base.GuardedLinearMemory {
					if uint64(v80+v76) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v80+v76) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v80+v76))) = uint8(v82)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v84 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v86 = v84 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v86
				if base.Ui64(int64(32766)) < base.Ui64(v84) {
					v98 = v86
					v100 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v100)
					v102 = v98
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v90 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v92 = int32(63)
					if base.GuardedLinearMemory {
						if uint64(v90+v86) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v90+v86) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v90+v86))) = uint8(v92)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v94 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v96 = v94 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v96
					v102 = v96
				}
			}
		} else {
			if base.Ui64(int64(32768)) <= base.Ui64(v36) {
				v42 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v42)
				v72 = v36
				v74 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v74)
				v98 = v72
				v100 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v100)
				v102 = v98
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v44 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v46 = int32(66)
				if base.GuardedLinearMemory {
					if uint64(v44+v36) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v44+v36) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v44+v36))) = uint8(v46)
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
					v98 = v72
					v100 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v100)
					v102 = v98
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v54 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v56 = int32(1)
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
						v98 = v72
						v100 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v100)
						v102 = v98
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v66 = int32(125)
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
						if base.Ui64(int64(32767)) < base.Ui64(v76) {
							v98 = v76
							v100 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v100)
							v102 = v98
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v80 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v82 = int32(66)
							if base.GuardedLinearMemory {
								if uint64(v80+v76) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v80+v76) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v80+v76))) = uint8(v82)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v84 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v86 = v84 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v86
							if base.Ui64(int64(32766)) < base.Ui64(v84) {
								v98 = v86
								v100 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v100)
								v102 = v98
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v90 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v92 = int32(63)
								if base.GuardedLinearMemory {
									if uint64(v90+v86) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v90+v86) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v90+v86))) = uint8(v92)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v94 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v96 = v94 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v96
								v102 = v96
							}
						}
					}
				}
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v104 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v104) < base.Ui32(int32(73)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = int32(73)
		} else {
		}
		if base.Ui64(int64(32768)) <= base.Ui64(v102) {
			v111 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v111)
			v141 = v102
			v143 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v143)
			v145 = v141
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v113 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v115 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v113+v102) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v113+v102) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v113+v102))) = uint8(v115)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v117 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v119 = v117 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v119
			if base.Ui64(int64(32767)) <= base.Ui64(v117) {
				v141 = v119
				v143 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v143)
				v145 = v141
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v123 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v125 = int32(73)
				if base.GuardedLinearMemory {
					if uint64(v123+v119) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v123+v119) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v123+v119))) = uint8(v125)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v127 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v129 = v127 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v129
				if base.Ui64(int64(32766)) < base.Ui64(v127) {
					v141 = v129
					v143 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v143)
					v145 = v141
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v133 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v135 = int32(66)
					if base.GuardedLinearMemory {
						if uint64(v133+v129) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v133+v129) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v133+v129))) = uint8(v135)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v137 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v139 = v137 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v139
					v145 = v139
				}
			}
		}
		v149 = base.I32_wrap_i64(l1) + int32(63)
		if l1 != int64(0) {
			if base.Ui64(int64(32768)) <= base.Ui64(v145) {
				v170 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v170)
				v202 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v202)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v154 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v157 = v149 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v154+v145) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v154+v145) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v154+v145))) = uint8(v157)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v159 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v161 = v159 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v161
				v164 = v161
				v165 = int32(0)
				if base.Ui64(v164) < base.Ui64(int64(32768)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v172 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v172+v164) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v172+v164) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v172+v164))) = uint8(v165)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v175 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v177 = v175 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v177
					if base.Ui64(int64(32766)) < base.Ui64(v175) {
						v202 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v202)
						return
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v181 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v183 = int32(83)
						if base.GuardedLinearMemory {
							if uint64(v181+v177) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v181+v177) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v181+v177))) = uint8(v183)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v185 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v187 = v185 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v187
						if base.Ui64(int64(32766)) < base.Ui64(v185) {
							v202 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v202)
							return
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v191 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v193 = int32(27)
							if base.GuardedLinearMemory {
								if uint64(v191+v187) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v191+v187) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v191+v187))) = uint8(v193)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v195 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v195 + int64(1)
							return
						}
					}
				} else {
					v170 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v170)
					v202 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v202)
					return
				}
			}
		} else {
			v164 = v145
			v165 = v149
			if base.Ui64(v164) < base.Ui64(int64(32768)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v172 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v172+v164) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v172+v164) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v172+v164))) = uint8(v165)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v175 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v177 = v175 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v177
				if base.Ui64(int64(32766)) < base.Ui64(v175) {
					v202 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v202)
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v181 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v183 = int32(83)
					if base.GuardedLinearMemory {
						if uint64(v181+v177) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v181+v177) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v181+v177))) = uint8(v183)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v185 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v187 = v185 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v187
					if base.Ui64(int64(32766)) < base.Ui64(v185) {
						v202 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v202)
						return
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v191 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v193 = int32(27)
						if base.GuardedLinearMemory {
							if uint64(v191+v187) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v191+v187) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v191+v187))) = uint8(v193)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v195 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v195 + int64(1)
						return
					}
				}
			} else {
				v170 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v170)
				v202 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v202)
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
func Fn15879(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v3 int32
		_ = v3
		var v4 int32
		_ = v4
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
		var v40 int32
		_ = v40
		var v43 int64
		_ = v43
		var v44 int64
		_ = v44
		var v48 int64
		_ = v48
		var v51 int64
		_ = v51
		var v53 int32
		_ = v53
		var v55 int64
		_ = v55
		var v57 int64
		_ = v57
		var v65 int64
		_ = v65
		var v67 int32
		_ = v67
		var v69 int64
		_ = v69
		var v71 int64
		_ = v71
		var v74 int64
		_ = v74
		var v78 int64
		_ = v78
		var v80 int32
		_ = v80
		var v82 int64
		_ = v82
		var v85 int64
		_ = v85
		var v87 int64
		_ = v87
		var v91 int64
		_ = v91
		var v94 int64
		_ = v94
		var v96 int64
		_ = v96
		var v98 int64
		_ = v98
		var v104 int32
		_ = v104
		var v106 int64
		_ = v106
		var v109 int64
		_ = v109
		var v111 int64
		_ = v111
		var v113 int64
		_ = v113
		var v117 int64
		_ = v117
		var v120 int64
		_ = v120
		var v122 int64
		_ = v122
		var v124 int64
		_ = v124
		var v130 int32
		_ = v130
		var v132 int64
		_ = v132
		var v135 int64
		_ = v135
		var v137 int64
		_ = v137
		var v139 int64
		_ = v139
		var v143 int64
		_ = v143
		var v146 int64
		_ = v146
		var v148 int64
		_ = v148
		var v150 int64
		_ = v150
		var v156 int32
		_ = v156
		var v158 int64
		_ = v158
		var v161 int64
		_ = v161
		var v163 int64
		_ = v163
		var v165 int64
		_ = v165
		var v171 int32
		_ = v171
		var v173 int64
		_ = v173
		var v176 int64
		_ = v176
		var v178 int64
		_ = v178
		var v180 int64
		_ = v180
		var v186 int64
		_ = v186
		var v188 int32
		_ = v188
		var v190 int64
		_ = v190
		var v193 int64
		_ = v193
		var v195 int64
		_ = v195
		var v199 int32
		_ = v199
		var v201 int64
		_ = v201
		var v204 int64
		_ = v204
		var v206 int64
		_ = v206
		var v208 int64
		_ = v208
		var v214 int32
		_ = v214
		var v216 int64
		_ = v216
		var v219 int64
		_ = v219
		var v221 int64
		_ = v221
		var v223 int64
		_ = v223
		var v229 int32
		_ = v229
		var v231 int64
		_ = v231
		var v234 int64
		_ = v234
		var v236 int64
		_ = v236
		var v238 int64
		_ = v238
		var v244 int32
		_ = v244
		var v246 int64
		_ = v246
		var v249 int64
		_ = v249
		var v251 int64
		_ = v251
		var v253 int64
		_ = v253
		var v259 int32
		_ = v259
		var v261 int64
		_ = v261
		var v264 int64
		_ = v264
		var v266 int64
		_ = v266
		var v268 int64
		_ = v268
		var v274 int32
		_ = v274
		var v276 int64
		_ = v276
		var v279 int64
		_ = v279
		var v281 int64
		_ = v281
		var v283 int64
		_ = v283
		var v289 int32
		_ = v289
		var v291 int64
		_ = v291
		var v294 int64
		_ = v294
		var v296 int64
		_ = v296
		var v304 int64
		_ = v304
		var v307 int64
		_ = v307
		var v309 int32
		_ = v309
		var v311 int64
		_ = v311
		var v313 int64
		_ = v313
		var v317 int64
		_ = v317
		var v319 int32
		_ = v319
		var v321 int64
		_ = v321
		var v327 int32
		_ = v327
		var v339 int64
		_ = v339
		var v342 int64
		_ = v342
		var v344 int32
		_ = v344
		var v346 int64
		_ = v346
		var v348 int64
		_ = v348
		var v352 int64
		_ = v352
		var v354 int32
		_ = v354
		var v356 int64
		_ = v356
		var v358 int64
		_ = v358
		var v362 int64
		_ = v362
		var v364 int32
		_ = v364
		var v366 int64
		_ = v366
		var v368 int64
		_ = v368
		var v373 int64
		_ = v373
		var v374 int32
		_ = v374
		var v376 int32
		_ = v376
		var v382 int64
		_ = v382
		var v384 int32
		_ = v384
		var v386 int64
		_ = v386
		var v388 int64
		_ = v388
		var v390 int32
		_ = v390
		var v395 int64
		_ = v395
		var v398 int64
		_ = v398
		var v400 int32
		_ = v400
		var v402 int64
		_ = v402
		var v404 int64
		_ = v404
		var v408 int64
		_ = v408
		var v410 int32
		_ = v410
		var v412 int64
		_ = v412
		var v414 int64
		_ = v414
		var v417 int64
		_ = v417
		var v418 int64
		_ = v418
		var v419 int32
		_ = v419
		var v422 int64
		_ = v422
		var v423 int64
		_ = v423
		var v424 int32
		_ = v424
		var v427 int64
		_ = v427
		var v429 int32
		_ = v429
		var v431 int64
		_ = v431
		var v433 int64
		_ = v433
		var v435 int64
		_ = v435
		var v438 int64
		_ = v438
		var v440 int32
		_ = v440
		var v442 int64
		_ = v442
		var v444 int64
		_ = v444
		var v448 int64
		_ = v448
		var v450 int32
		_ = v450
		var v452 int64
		_ = v452
		var v454 int64
		_ = v454
		var v456 int32
		_ = v456
		var v459 int64
		_ = v459
		var v460 int32
		_ = v460
		var v463 int64
		_ = v463
		var v464 int32
		_ = v464
		var v467 int64
		_ = v467
		var v469 int32
		_ = v469
		var v471 int64
		_ = v471
		var v473 int64
		_ = v473
		var v475 int64
		_ = v475
		var v478 int64
		_ = v478
		var v480 int32
		_ = v480
		var v482 int64
		_ = v482
		var v484 int64
		_ = v484
		var v488 int64
		_ = v488
		var v490 int32
		_ = v490
		var v492 int64
		_ = v492
		var v494 int64
		_ = v494
		var v497 int64
		_ = v497
		var v500 int64
		_ = v500
		var v502 int32
		_ = v502
		var v504 int64
		_ = v504
		var v506 int64
		_ = v506
		var v510 int64
		_ = v510
		var v512 int32
		_ = v512
		var v514 int64
		_ = v514
		var v516 int64
		_ = v516
		var v520 int64
		_ = v520
		var v522 int32
		_ = v522
		var v524 int64
		_ = v524
		var v526 int64
		_ = v526
		var v528 int32
		_ = v528
		var v531 int64
		_ = v531
		var v535 int64
		_ = v535
		var v536 int64
		_ = v536
		var v537 int32
		_ = v537
		var v540 int64
		_ = v540
		var v541 int64
		_ = v541
		var v542 int32
		_ = v542
		var v545 int64
		_ = v545
		var v546 int64
		_ = v546
		var v549 int64
		_ = v549
		var v550 int64
		_ = v550
		var v554 int32
		_ = v554
		var v559 int64
		_ = v559
		var v562 int32
		_ = v562
		var v564 int64
		_ = v564
		var v566 int64
		_ = v566
		var v568 int32
		_ = v568
		var v570 int64
		_ = v570
		var v572 int64
		_ = v572
		var v573 int32
		_ = v573
		var v580 int64
		_ = v580
		var v583 int64
		_ = v583
		var v585 int64
		_ = v585
		var v587 int32
		_ = v587
		var v589 int64
		_ = v589
		var v590 int64
		_ = v590
		var v593 int64
		_ = v593
		var v595 int32
		_ = v595
		var v597 int64
		_ = v597
		var v599 int64
		_ = v599
		var v601 int32
		_ = v601
		var v603 int64
		_ = v603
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
		var v617 int64
		_ = v617
		var v619 int32
		_ = v619
		var v621 int64
		_ = v621
		var v623 int64
		_ = v623
		var v627 int64
		_ = v627
		var v629 int32
		_ = v629
		var v631 int64
		_ = v631
		var v633 int64
		_ = v633
		var v637 int64
		_ = v637
		var v639 int32
		_ = v639
		var v641 int64
		_ = v641
		var v643 int64
		_ = v643
		var v647 int32
		_ = v647
		var v649 int64
		_ = v649
		var v650 int64
		_ = v650
		var v654 int64
		_ = v654
		var v656 int32
		_ = v656
		var v658 int64
		_ = v658
		var v662 int32
		_ = v662
		var v664 int32
		_ = v664
		var v668 int32
		_ = v668
		var v671 int64
		_ = v671
		var v674 int64
		_ = v674
		var v676 int32
		_ = v676
		var v678 int64
		_ = v678
		var v680 int64
		_ = v680
		var v684 int64
		_ = v684
		var v687 int64
		_ = v687
		var v689 int64
		_ = v689
		var v691 int64
		_ = v691
		var v693 int32
		_ = v693
		var v695 int64
		_ = v695
		var v699 int32
		_ = v699
		var v702 int64
		_ = v702
		var v703 int64
		_ = v703
		var v707 int64
		_ = v707
		var v710 int64
		_ = v710
		var v712 int32
		_ = v712
		var v714 int64
		_ = v714
		var v716 int64
		_ = v716
		var v724 int64
		_ = v724
		var v726 int32
		_ = v726
		var v728 int64
		_ = v728
		var v730 int64
		_ = v730
		var v733 int64
		_ = v733
		var v737 int64
		_ = v737
		var v739 int32
		_ = v739
		var v741 int64
		_ = v741
		var v744 int64
		_ = v744
		var v746 int64
		_ = v746
		var v750 int64
		_ = v750
		var v753 int64
		_ = v753
		var v755 int64
		_ = v755
		var v757 int64
		_ = v757
		var v763 int32
		_ = v763
		var v765 int64
		_ = v765
		var v768 int64
		_ = v768
		var v770 int64
		_ = v770
		var v772 int64
		_ = v772
		var v776 int64
		_ = v776
		var v779 int64
		_ = v779
		var v781 int64
		_ = v781
		var v783 int64
		_ = v783
		var v789 int32
		_ = v789
		var v791 int64
		_ = v791
		var v794 int64
		_ = v794
		var v796 int64
		_ = v796
		var v798 int64
		_ = v798
		var v802 int64
		_ = v802
		var v805 int64
		_ = v805
		var v807 int64
		_ = v807
		var v809 int64
		_ = v809
		var v815 int32
		_ = v815
		var v817 int64
		_ = v817
		var v820 int64
		_ = v820
		var v822 int64
		_ = v822
		var v824 int64
		_ = v824
		var v830 int32
		_ = v830
		var v832 int64
		_ = v832
		var v835 int64
		_ = v835
		var v837 int64
		_ = v837
		var v839 int64
		_ = v839
		var v845 int64
		_ = v845
		var v847 int32
		_ = v847
		var v849 int64
		_ = v849
		var v852 int64
		_ = v852
		var v854 int64
		_ = v854
		var v858 int32
		_ = v858
		var v860 int64
		_ = v860
		var v863 int64
		_ = v863
		var v865 int64
		_ = v865
		var v867 int64
		_ = v867
		var v873 int32
		_ = v873
		var v875 int64
		_ = v875
		var v878 int64
		_ = v878
		var v880 int64
		_ = v880
		var v882 int64
		_ = v882
		var v888 int32
		_ = v888
		var v890 int64
		_ = v890
		var v893 int64
		_ = v893
		var v895 int64
		_ = v895
		var v897 int64
		_ = v897
		var v903 int32
		_ = v903
		var v905 int64
		_ = v905
		var v908 int64
		_ = v908
		var v910 int64
		_ = v910
		var v912 int64
		_ = v912
		var v918 int32
		_ = v918
		var v920 int64
		_ = v920
		var v923 int64
		_ = v923
		var v925 int64
		_ = v925
		var v927 int64
		_ = v927
		var v933 int32
		_ = v933
		var v935 int64
		_ = v935
		var v938 int64
		_ = v938
		var v940 int64
		_ = v940
		var v942 int64
		_ = v942
		var v948 int32
		_ = v948
		var v950 int64
		_ = v950
		var v953 int64
		_ = v953
		var v955 int64
		_ = v955
		var v963 int64
		_ = v963
		var v966 int64
		_ = v966
		var v968 int32
		_ = v968
		var v970 int64
		_ = v970
		var v972 int64
		_ = v972
		var v976 int64
		_ = v976
		var v978 int32
		_ = v978
		var v980 int64
		_ = v980
		var v982 int64
		_ = v982
		var v985 int64
		_ = v985
		var v986 int32
		_ = v986
		var v989 int64
		_ = v989
		var v991 int32
		_ = v991
		var v992 int32
		_ = v992
		var v997 int64
		_ = v997
		var v999 int32
		_ = v999
		var v1001 int64
		_ = v1001
		var v1003 int64
		_ = v1003
		var v1005 int32
		_ = v1005
		var v1007 int64
		_ = v1007
		var v1012 int64
		_ = v1012
		var v1015 int32
		_ = v1015
		var v1017 int64
		_ = v1017
		var v1019 int64
		_ = v1019
		var v1023 int32
		_ = v1023
		var v1024 int64
		_ = v1024
		var v1027 int64
		_ = v1027
		var v1030 int64
		_ = v1030
		var v1036 int32
		_ = v1036
		v3 = l2
		v4 = l3
		if base.GuardedLinearMemory {
			if uint64(l1) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 14 || uint64(l1) > memSize-14 {
				goto trapMem
			}
		}
		v8 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1)+13)))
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
		if base.Ui32(v9) < base.Ui32(v4) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v4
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
				*(*uint8)(unsafe.Add(mBase, uint64(v25+v21))) = uint8(v4)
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
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(l1+int64(16)) > memSize-1 {
				goto trapMem
			}
		}
		v40 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1+int64(16)))))
		if v40&int32(1) != 0 {
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l1) > memSize-8 {
					goto trapMem
				}
			}
			v43 = *(*int64)(unsafe.Add(mBase, uint64(l1)))
			v44 = int64(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v48 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(v48) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v51 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v53 = int32(253)
				if base.GuardedLinearMemory {
					if uint64(v51+v48) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v51+v48) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v51+v48))) = uint8(v53)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v55 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v57 = v55 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v57
				if base.Ui64(v55) < base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v65 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v67 = int32(12)
					if base.GuardedLinearMemory {
						if uint64(v65+v57) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v65+v57) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v65+v57))) = uint8(v67)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v69 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v71 = v69 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v71
					v74 = l0 + int64(136)
					if base.Ui64(v69) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v82 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v82+v71) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82+v71) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v82+v71))) = uint8(v43)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v85 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v87 = v85 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v87
						if base.Ui64(v85) <= base.Ui64(int64(32766)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v91 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v94 = int64(base.Ui64(v43) >> (uint(int64(8)) % 64))
							if base.GuardedLinearMemory {
								if uint64(v91+v87) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v91+v87) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v91+v87))) = uint8(v94)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v96 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v98 = v96 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v98
							if base.Ui64(v96) < base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v106 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v109 = int64(base.Ui64(v43) >> (uint(int64(16)) % 64))
								if base.GuardedLinearMemory {
									if uint64(v106+v98) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v106+v98) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v106+v98))) = uint8(v109)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v111 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v113 = v111 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v113
								if base.Ui64(int64(32766)) < base.Ui64(v111) {
									v130 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v130)
									v156 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v156)
									v171 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v171)
									v186 = v74
									v188 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(v186) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v117 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v120 = int64(base.Ui64(v43) >> (uint(int64(24)) % 64))
									if base.GuardedLinearMemory {
										if uint64(v117+v113) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v117+v113) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v117+v113))) = uint8(v120)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v122 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v124 = v122 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v124
									if base.Ui64(v122) < base.Ui64(int64(32767)) {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v132 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v135 = int64(base.Ui64(v43) >> (uint(int64(32)) % 64))
										if base.GuardedLinearMemory {
											if uint64(v132+v124) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132+v124) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v132+v124))) = uint8(v135)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v137 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v139 = v137 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v139
										if base.Ui64(int64(32766)) < base.Ui64(v137) {
											v156 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v156)
											v171 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v171)
											v186 = v74
											v188 = int32(0)
											if base.GuardedLinearMemory {
												if uint64(v186) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v143 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v146 = int64(base.Ui64(v43) >> (uint(int64(40)) % 64))
											if base.GuardedLinearMemory {
												if uint64(v143+v139) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v143+v139) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v143+v139))) = uint8(v146)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v148 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v150 = v148 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v150
											if base.Ui64(v148) < base.Ui64(int64(32767)) {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v158 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v161 = int64(base.Ui64(v43) >> (uint(int64(48)) % 64))
												if base.GuardedLinearMemory {
													if uint64(v158+v150) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v158+v150) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v158+v150))) = uint8(v161)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v163 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v165 = v163 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v165
												if base.Ui64(v163) < base.Ui64(int64(32767)) {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v173 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v176 = int64(base.Ui64(v43) >> (uint(int64(56)) % 64))
													if base.GuardedLinearMemory {
														if uint64(v173+v165) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v173+v165) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v173+v165))) = uint8(v176)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v178 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v180 = v178 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v180
													if base.Ui64(v178) < base.Ui64(int64(32767)) {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v190 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														if base.GuardedLinearMemory {
															if uint64(v190+v180) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v190+v180) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v190+v180))) = uint8(v44)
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
														if base.Ui64(int64(32767)) <= base.Ui64(v193) {
															v199 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v199)
															v214 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v214)
															v229 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v229)
															v244 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v244)
															v259 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v259)
															v274 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v274)
															v289 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v289)
														} else {
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																	goto trapMem
																}
															}
															v201 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
															v204 = int64(0)
															if base.GuardedLinearMemory {
																if uint64(v201+v195) >= m.MaxMem {
																	goto trapMem
																}
															} else {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v201+v195) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v201+v195))) = uint8(v204)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															v206 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
															v208 = v206 + int64(1)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v208
															if base.Ui64(v206) < base.Ui64(int64(32767)) {
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																		goto trapMem
																	}
																}
																v216 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																v219 = int64(0)
																if base.GuardedLinearMemory {
																	if uint64(v216+v208) >= m.MaxMem {
																		goto trapMem
																	}
																} else {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v216+v208) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v216+v208))) = uint8(v219)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																v221 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																v223 = v221 + int64(1)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v223
																if base.Ui64(v221) < base.Ui64(int64(32767)) {
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																			goto trapMem
																		}
																	}
																	v231 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																	v234 = int64(0)
																	if base.GuardedLinearMemory {
																		if uint64(v231+v223) >= m.MaxMem {
																			goto trapMem
																		}
																	} else {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v231+v223) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v231+v223))) = uint8(v234)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	v236 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																	v238 = v236 + int64(1)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v238
																	if base.Ui64(v236) < base.Ui64(int64(32767)) {
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																				goto trapMem
																			}
																		}
																		v246 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																		v249 = int64(0)
																		if base.GuardedLinearMemory {
																			if uint64(v246+v238) >= m.MaxMem {
																				goto trapMem
																			}
																		} else {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v246+v238) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v246+v238))) = uint8(v249)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		v251 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																		v253 = v251 + int64(1)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v253
																		if base.Ui64(v251) < base.Ui64(int64(32767)) {
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																					goto trapMem
																				}
																			}
																			v261 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																			v264 = int64(0)
																			if base.GuardedLinearMemory {
																				if uint64(v261+v253) >= m.MaxMem {
																					goto trapMem
																				}
																			} else {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v261+v253) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v261+v253))) = uint8(v264)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			v266 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																			v268 = v266 + int64(1)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v268
																			if base.Ui64(v266) < base.Ui64(int64(32767)) {
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																						goto trapMem
																					}
																				}
																				v276 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																				v279 = int64(0)
																				if base.GuardedLinearMemory {
																					if uint64(v276+v268) >= m.MaxMem {
																						goto trapMem
																					}
																				} else {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v276+v268) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v276+v268))) = uint8(v279)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				v281 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																				v283 = v281 + int64(1)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v283
																				if base.Ui64(v281) < base.Ui64(int64(32767)) {
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																							goto trapMem
																						}
																					}
																					v291 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																					v294 = int64(0)
																					if base.GuardedLinearMemory {
																						if uint64(v291+v283) >= m.MaxMem {
																							goto trapMem
																						}
																					} else {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v291+v283) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v291+v283))) = uint8(v294)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					v296 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v296 + int64(1)
																				} else {
																					v289 = int32(0)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v289)
																				}
																			} else {
																				v274 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v274)
																				v289 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v289)
																			}
																		} else {
																			v259 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v259)
																			v274 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v274)
																			v289 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v289)
																		}
																	} else {
																		v244 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v244)
																		v259 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v259)
																		v274 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v274)
																		v289 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v289)
																	}
																} else {
																	v229 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v229)
																	v244 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v244)
																	v259 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v259)
																	v274 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v274)
																	v289 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v289)
																}
															} else {
																v214 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v214)
																v229 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v229)
																v244 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v244)
																v259 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v259)
																v274 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v274)
																v289 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v289)
															}
														}
													} else {
														v186 = v74
														v188 = int32(0)
														if base.GuardedLinearMemory {
															if uint64(v186) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
													}
												} else {
													v171 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v171)
													v186 = v74
													v188 = int32(0)
													if base.GuardedLinearMemory {
														if uint64(v186) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
												}
											} else {
												v156 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v156)
												v171 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v171)
												v186 = v74
												v188 = int32(0)
												if base.GuardedLinearMemory {
													if uint64(v186) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
											}
										}
									} else {
										v130 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v130)
										v156 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v156)
										v171 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v171)
										v186 = v74
										v188 = int32(0)
										if base.GuardedLinearMemory {
											if uint64(v186) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
									}
								}
							} else {
								v104 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v104)
								v130 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v130)
								v156 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v156)
								v171 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v171)
								v186 = v74
								v188 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v186) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
							}
						} else {
							v104 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v104)
							v130 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v130)
							v156 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v156)
							v171 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v74) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v74))) = uint8(v171)
							v186 = v74
							v188 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v186) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
						}
					} else {
						v78 = v74
						v80 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v78) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v78) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v78))) = uint8(v80)
						v186 = v78
						v188 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v186) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
					}
				} else {
					v78 = l0 + int64(136)
					v80 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v78) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v78) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v78))) = uint8(v80)
					v186 = v78
					v188 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v186) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
				}
			} else {
				v78 = l0 + int64(136)
				v80 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v78) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v78) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v78))) = uint8(v80)
				v186 = v78
				v188 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v186) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v186))) = uint8(v188)
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v304 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(int64(32767)) < base.Ui64(v304) {
				v327 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v327)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v307 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v309 = int32(253)
				if base.GuardedLinearMemory {
					if uint64(v307+v304) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v307+v304) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v307+v304))) = uint8(v309)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v311 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v313 = v311 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v313
				if base.Ui64(int64(32766)) < base.Ui64(v311) {
					v327 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v327)
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v317 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v319 = int32(78)
					if base.GuardedLinearMemory {
						if uint64(v317+v313) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v317+v313) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v317+v313))) = uint8(v319)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v321 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v321 + int64(1)
				}
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v339 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v339) {
			v373 = v339
			v374 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v374)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			v376 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v376 + int32(1)
			v417 = v373
			v418 = l0 + int64(128)
			v419 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v419)
			v422 = v417
			v423 = v418
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v342 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v344 = int32(253)
			if base.GuardedLinearMemory {
				if uint64(v342+v339) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v342+v339) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v342+v339))) = uint8(v344)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v346 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v348 = v346 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v348
			if base.Ui64(int64(32766)) < base.Ui64(v346) {
				v373 = v348
				v374 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v374)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
						goto trapMem
					}
				}
				v376 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v376 + int32(1)
				v417 = v373
				v418 = l0 + int64(128)
				v419 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v419)
				v422 = v417
				v423 = v418
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v352 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v354 = int32(83)
				if base.GuardedLinearMemory {
					if uint64(v352+v348) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v352+v348) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v352+v348))) = uint8(v354)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v356 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v358 = v356 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v358
				if base.Ui64(int64(32766)) < base.Ui64(v356) {
					v373 = v358
					v374 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v374)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
							goto trapMem
						}
					}
					v376 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v376 + int32(1)
					v417 = v373
					v418 = l0 + int64(128)
					v419 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v419)
					v422 = v417
					v423 = v418
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v362 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v364 = int32(4)
					if base.GuardedLinearMemory {
						if uint64(v362+v358) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v362+v358) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v362+v358))) = uint8(v364)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v366 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v368 = v366 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v368
					if base.Ui64(v366) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v382 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v384 = int32(64)
						if base.GuardedLinearMemory {
							if uint64(v382+v368) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v382+v368) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v382+v368))) = uint8(v384)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v386 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v388 = v386 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v388
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
								goto trapMem
							}
						}
						v390 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v390 + int32(1)
						v395 = l0 + int64(128)
						if base.Ui64(int64(32766)) < base.Ui64(v386) {
							v417 = v388
							v418 = v395
							v419 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v419)
							v422 = v417
							v423 = v418
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v398 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v400 = int32(32)
							if base.GuardedLinearMemory {
								if uint64(v398+v388) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v398+v388) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v398+v388))) = uint8(v400)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v402 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v404 = v402 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v404
							if base.Ui64(int64(32766)) < base.Ui64(v402) {
								v417 = v404
								v418 = v395
								v419 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v419)
								v422 = v417
								v423 = v418
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v408 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v410 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v408+v404) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v408+v404) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v408+v404))) = uint8(v410)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v412 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v414 = v412 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v414
								v422 = v414
								v423 = v395
							}
						}
					} else {
						v373 = v368
						v374 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v374)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
								goto trapMem
							}
						}
						v376 = *(*int32)(unsafe.Add(mBase, uint64(l0)+128))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 132 || uint64(l0) > memSize-132 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(l0)+128)) = v376 + int32(1)
						v417 = v373
						v418 = l0 + int64(128)
						v419 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v419)
						v422 = v417
						v423 = v418
					}
				}
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
				goto trapMem
			}
		}
		v424 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
		if v424 != 0 {
			if base.Ui64(int64(32767)) < base.Ui64(v422) {
				v456 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v456)
				v459 = v422
				v460 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v460)
				v463 = v459
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v427 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v429 = int32(167)
				if base.GuardedLinearMemory {
					if uint64(v427+v422) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v427+v422) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v427+v422))) = uint8(v429)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v431 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v433 = v431 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v433
				v435 = v433
				if base.Ui64(int64(32767)) < base.Ui64(v435) {
					v459 = v435
					v460 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v460)
					v463 = v459
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v438 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v440 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v438+v435) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v438+v435) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v438+v435))) = uint8(v440)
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
					if base.Ui64(int64(32766)) < base.Ui64(v442) {
						v459 = v444
						v460 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v460)
						v463 = v459
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v448 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v450 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v448+v444) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v448+v444) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v448+v444))) = uint8(v450)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v452 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v454 = v452 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v454
						v463 = v454
					}
				}
			}
		} else {
			v435 = v422
			if base.Ui64(int64(32767)) < base.Ui64(v435) {
				v459 = v435
				v460 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v460)
				v463 = v459
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v438 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v440 = int32(32)
				if base.GuardedLinearMemory {
					if uint64(v438+v435) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v438+v435) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v438+v435))) = uint8(v440)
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
				if base.Ui64(int64(32766)) < base.Ui64(v442) {
					v459 = v444
					v460 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v460)
					v463 = v459
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v448 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v450 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v448+v444) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v448+v444) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v448+v444))) = uint8(v450)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v452 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v454 = v452 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v454
					v463 = v454
				}
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
				goto trapMem
			}
		}
		v464 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
		if v464 != 0 {
			if base.Ui64(int64(32767)) < base.Ui64(v463) {
				v528 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v528)
				v531 = v463
				v535 = v531
				v536 = l0 + int64(136)
				v537 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v536) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v536) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v536))) = uint8(v537)
				v540 = v535
				v541 = v536
				v542 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v541) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
				v545 = v540
				v546 = v541
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v467 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v469 = int32(167)
				if base.GuardedLinearMemory {
					if uint64(v467+v463) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v467+v463) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v467+v463))) = uint8(v469)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v471 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v473 = v471 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v473
				v475 = v473
				if base.Ui64(int64(32767)) < base.Ui64(v475) {
					v531 = v475
					v535 = v531
					v536 = l0 + int64(136)
					v537 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v536) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v536) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v536))) = uint8(v537)
					v540 = v535
					v541 = v536
					v542 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v541) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
					v545 = v540
					v546 = v541
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v478 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v480 = int32(40)
					if base.GuardedLinearMemory {
						if uint64(v478+v475) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v478+v475) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v478+v475))) = uint8(v480)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v482 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v484 = v482 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v484
					if base.Ui64(int64(32767)) <= base.Ui64(v482) {
						v531 = v484
						v535 = v531
						v536 = l0 + int64(136)
						v537 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v536) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v536) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v536))) = uint8(v537)
						v540 = v535
						v541 = v536
						v542 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v541) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
						v545 = v540
						v546 = v541
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v488 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v490 = int32(2)
						if base.GuardedLinearMemory {
							if uint64(v488+v484) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v488+v484) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v488+v484))) = uint8(v490)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v492 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v494 = v492 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v494
						v497 = l0 + int64(136)
						if base.Ui64(int64(32767)) <= base.Ui64(v492) {
							v535 = v494
							v536 = v497
							v537 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v536) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v536) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v536))) = uint8(v537)
							v540 = v535
							v541 = v536
							v542 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v541) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
							v545 = v540
							v546 = v541
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v500 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v502 = int32(144)
							if base.GuardedLinearMemory {
								if uint64(v500+v494) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v500+v494) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v500+v494))) = uint8(v502)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v504 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v506 = v504 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v506
							if base.Ui64(int64(32766)) < base.Ui64(v504) {
								v535 = v506
								v536 = v497
								v537 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v536) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v536) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v536))) = uint8(v537)
								v540 = v535
								v541 = v536
								v542 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v541) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
								v545 = v540
								v546 = v541
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v510 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v512 = int32(2)
								if base.GuardedLinearMemory {
									if uint64(v510+v506) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v510+v506) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v510+v506))) = uint8(v512)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v514 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v516 = v514 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v516
								if base.Ui64(int64(32766)) < base.Ui64(v514) {
									v540 = v516
									v541 = v497
									v542 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(v541) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
									v545 = v540
									v546 = v541
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v520 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v522 = int32(65)
									if base.GuardedLinearMemory {
										if uint64(v520+v516) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v520+v516) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v520+v516))) = uint8(v522)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v524 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v526 = v524 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v526
									v545 = v526
									v546 = v497
								}
							}
						}
					}
				}
			}
		} else {
			v475 = v463
			if base.Ui64(int64(32767)) < base.Ui64(v475) {
				v531 = v475
				v535 = v531
				v536 = l0 + int64(136)
				v537 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v536) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v536) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v536))) = uint8(v537)
				v540 = v535
				v541 = v536
				v542 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v541) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
				v545 = v540
				v546 = v541
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v478 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v480 = int32(40)
				if base.GuardedLinearMemory {
					if uint64(v478+v475) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v478+v475) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v478+v475))) = uint8(v480)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v482 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v484 = v482 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v484
				if base.Ui64(int64(32767)) <= base.Ui64(v482) {
					v531 = v484
					v535 = v531
					v536 = l0 + int64(136)
					v537 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v536) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v536) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v536))) = uint8(v537)
					v540 = v535
					v541 = v536
					v542 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v541) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
					v545 = v540
					v546 = v541
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v488 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v490 = int32(2)
					if base.GuardedLinearMemory {
						if uint64(v488+v484) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v488+v484) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v488+v484))) = uint8(v490)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v492 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v494 = v492 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v494
					v497 = l0 + int64(136)
					if base.Ui64(int64(32767)) <= base.Ui64(v492) {
						v535 = v494
						v536 = v497
						v537 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v536) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v536) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v536))) = uint8(v537)
						v540 = v535
						v541 = v536
						v542 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v541) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
						v545 = v540
						v546 = v541
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v500 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v502 = int32(144)
						if base.GuardedLinearMemory {
							if uint64(v500+v494) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v500+v494) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v500+v494))) = uint8(v502)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v504 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v506 = v504 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v506
						if base.Ui64(int64(32766)) < base.Ui64(v504) {
							v535 = v506
							v536 = v497
							v537 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v536) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v536) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v536))) = uint8(v537)
							v540 = v535
							v541 = v536
							v542 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v541) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
							v545 = v540
							v546 = v541
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v510 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v512 = int32(2)
							if base.GuardedLinearMemory {
								if uint64(v510+v506) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v510+v506) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v510+v506))) = uint8(v512)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v514 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v516 = v514 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v516
							if base.Ui64(int64(32766)) < base.Ui64(v514) {
								v540 = v516
								v541 = v497
								v542 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v541) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v541) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v541))) = uint8(v542)
								v545 = v540
								v546 = v541
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v520 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v522 = int32(65)
								if base.GuardedLinearMemory {
									if uint64(v520+v516) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v520+v516) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v520+v516))) = uint8(v522)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v524 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v526 = v524 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v526
								v545 = v526
								v546 = v497
							}
						}
					}
				}
			}
		}
		v549 = int64(134217728)
		v550 = v545
		v554 = int32(0)
		for {
			__steps--
			if __steps < 0 {
				__steps = base.StepsOut(m, __steps)
			}
			if base.Ui64(v550) < base.Ui64(int64(32768)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v559 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v562 = v554 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v559+v550) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v559+v550) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v559+v550))) = uint8(v562)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v564 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v566 = v564 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v566
				v570 = v566
			} else {
				v568 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v546) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v546) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v546))) = uint8(v568)
				v570 = v550
			}
			v572 = int64(base.Ui64(v549) >> (uint(int64(7)) % 64))
			v573 = base.I32_wrap_i64(v572)
			if base.Ui64(int64(16383)) < base.Ui64(v549) {
				v549 = v572
				v550 = v570
				v554 = v573
				continue
			} else {
			}
			if v573&int32(64) != 0 {
				v549 = v572
				v550 = v570
				v554 = v573
				continue
			} else {
				break
			}
			break
		}
		if base.Ui64(v570) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v580 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			if base.GuardedLinearMemory {
				if uint64(v580+v570) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v580+v570) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v580+v570))) = uint8(v573)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v583 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v585 = v583 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v585
			v590 = v585
		} else {
			v587 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v587)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v589 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v590 = v589
		}
		if base.Ui64(v590) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v593 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v595 = int32(114)
			if base.GuardedLinearMemory {
				if uint64(v593+v590) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v593+v590) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v593+v590))) = uint8(v595)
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
			v604 = v599
		} else {
			v601 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v601)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v603 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v604 = v603
		}
		if base.Ui64(int64(32767)) < base.Ui64(v604) {
			v647 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v647)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v649 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v650 = v649
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v607 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v609 = int32(54)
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
			if base.Ui64(int64(32766)) < base.Ui64(v611) {
				v647 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v647)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v649 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v650 = v649
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v617 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v619 = int32(2)
				if base.GuardedLinearMemory {
					if uint64(v617+v613) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v617+v613) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v617+v613))) = uint8(v619)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v621 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v623 = v621 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v623
				if base.Ui64(int64(32767)) <= base.Ui64(v621) {
					v647 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v647)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v649 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v650 = v649
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v627 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v629 = int32(144)
					if base.GuardedLinearMemory {
						if uint64(v627+v623) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v627+v623) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v627+v623))) = uint8(v629)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v631 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v633 = v631 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v633
					if base.Ui64(int64(32767)) <= base.Ui64(v631) {
						v647 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v647)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v649 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v650 = v649
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v637 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v639 = int32(2)
						if base.GuardedLinearMemory {
							if uint64(v637+v633) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v637+v633) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v637+v633))) = uint8(v639)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v641 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v643 = v641 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v643
						v650 = v643
					}
				}
			}
		}
		if base.Ui64(v650) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v654 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v656 = int32(11)
			if base.GuardedLinearMemory {
				if uint64(v654+v650) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v654+v650) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v654+v650))) = uint8(v656)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v658 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v658 + int64(1)
		} else {
			v662 = int32(0)
			if base.GuardedLinearMemory {
				if uint64(v546) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v546) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v546))) = uint8(v662)
		}
		if base.GuardedLinearMemory {
			if uint64(v423) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 4 || uint64(v423) > memSize-4 {
				goto trapMem
			}
		}
		v664 = *(*int32)(unsafe.Add(mBase, uint64(v423)))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 4 || uint64(v423) > memSize-4 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(v423))) = v664 - int32(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v668 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v668) < base.Ui32(v3) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v3
		} else {
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v671 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v671) {
			v691 = v671
			v693 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v693)
			v695 = v691
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v674 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v676 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v674+v671) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v674+v671) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v674+v671))) = uint8(v676)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v678 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v680 = v678 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v680
			if base.Ui64(int64(32766)) < base.Ui64(v678) {
				v691 = v680
				v693 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v693)
				v695 = v691
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v684 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v684+v680) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v684+v680) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v684+v680))) = uint8(v3)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v687 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v689 = v687 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v689
				v695 = v689
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(l1+int64(16)) > memSize-1 {
				goto trapMem
			}
		}
		v699 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l1+int64(16)))))
		if v699&int32(1) != 0 {
			v989 = v695
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l1) > memSize-8 {
					goto trapMem
				}
			}
			v702 = *(*int64)(unsafe.Add(mBase, uint64(l1)))
			v703 = int64(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v707 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(v707) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v710 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v712 = int32(253)
				if base.GuardedLinearMemory {
					if uint64(v710+v707) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v710+v707) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v710+v707))) = uint8(v712)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v714 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v716 = v714 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v716
				if base.Ui64(v714) < base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v724 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v726 = int32(12)
					if base.GuardedLinearMemory {
						if uint64(v724+v716) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v724+v716) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v724+v716))) = uint8(v726)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v728 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v730 = v728 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v730
					v733 = l0 + int64(136)
					if base.Ui64(v728) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v741 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v741+v730) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v741+v730) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v741+v730))) = uint8(v702)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v744 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v746 = v744 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v746
						if base.Ui64(v744) <= base.Ui64(int64(32766)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v750 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v753 = int64(base.Ui64(v702) >> (uint(int64(8)) % 64))
							if base.GuardedLinearMemory {
								if uint64(v750+v746) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v750+v746) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v750+v746))) = uint8(v753)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v755 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v757 = v755 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v757
							if base.Ui64(v755) < base.Ui64(int64(32767)) {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v765 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v768 = int64(base.Ui64(v702) >> (uint(int64(16)) % 64))
								if base.GuardedLinearMemory {
									if uint64(v765+v757) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v765+v757) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v765+v757))) = uint8(v768)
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
									v789 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v789)
									v815 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v815)
									v830 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v830)
									v845 = v733
									v847 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(v845) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v776 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v779 = int64(base.Ui64(v702) >> (uint(int64(24)) % 64))
									if base.GuardedLinearMemory {
										if uint64(v776+v772) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v776+v772) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v776+v772))) = uint8(v779)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v781 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v783 = v781 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v783
									if base.Ui64(v781) < base.Ui64(int64(32767)) {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v791 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v794 = int64(base.Ui64(v702) >> (uint(int64(32)) % 64))
										if base.GuardedLinearMemory {
											if uint64(v791+v783) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v791+v783) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v791+v783))) = uint8(v794)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v796 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v798 = v796 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v798
										if base.Ui64(int64(32766)) < base.Ui64(v796) {
											v815 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v815)
											v830 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v830)
											v845 = v733
											v847 = int32(0)
											if base.GuardedLinearMemory {
												if uint64(v845) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v802 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v805 = int64(base.Ui64(v702) >> (uint(int64(40)) % 64))
											if base.GuardedLinearMemory {
												if uint64(v802+v798) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v802+v798) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v802+v798))) = uint8(v805)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v807 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v809 = v807 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v809
											if base.Ui64(v807) < base.Ui64(int64(32767)) {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v817 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v820 = int64(base.Ui64(v702) >> (uint(int64(48)) % 64))
												if base.GuardedLinearMemory {
													if uint64(v817+v809) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v817+v809) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v817+v809))) = uint8(v820)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v822 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v824 = v822 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v824
												if base.Ui64(v822) < base.Ui64(int64(32767)) {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v832 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v835 = int64(base.Ui64(v702) >> (uint(int64(56)) % 64))
													if base.GuardedLinearMemory {
														if uint64(v832+v824) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v832+v824) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v832+v824))) = uint8(v835)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v837 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v839 = v837 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v839
													if base.Ui64(v837) < base.Ui64(int64(32767)) {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v849 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														if base.GuardedLinearMemory {
															if uint64(v849+v839) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v849+v839) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v849+v839))) = uint8(v703)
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
														if base.Ui64(int64(32767)) <= base.Ui64(v852) {
															v858 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v858)
															v873 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v873)
															v888 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v888)
															v903 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v903)
															v918 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v918)
															v933 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v933)
															v948 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v948)
														} else {
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																	goto trapMem
																}
															}
															v860 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
															v863 = int64(0)
															if base.GuardedLinearMemory {
																if uint64(v860+v854) >= m.MaxMem {
																	goto trapMem
																}
															} else {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v860+v854) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v860+v854))) = uint8(v863)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															v865 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
															v867 = v865 + int64(1)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v867
															if base.Ui64(v865) < base.Ui64(int64(32767)) {
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																		goto trapMem
																	}
																}
																v875 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																v878 = int64(0)
																if base.GuardedLinearMemory {
																	if uint64(v875+v867) >= m.MaxMem {
																		goto trapMem
																	}
																} else {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v875+v867) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v875+v867))) = uint8(v878)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																v880 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																v882 = v880 + int64(1)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v882
																if base.Ui64(v880) < base.Ui64(int64(32767)) {
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																			goto trapMem
																		}
																	}
																	v890 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																	v893 = int64(0)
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
																	if base.Ui64(v895) < base.Ui64(int64(32767)) {
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																				goto trapMem
																			}
																		}
																		v905 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																		v908 = int64(0)
																		if base.GuardedLinearMemory {
																			if uint64(v905+v897) >= m.MaxMem {
																				goto trapMem
																			}
																		} else {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v905+v897) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v905+v897))) = uint8(v908)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		v910 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																		v912 = v910 + int64(1)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v912
																		if base.Ui64(v910) < base.Ui64(int64(32767)) {
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																					goto trapMem
																				}
																			}
																			v920 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																			v923 = int64(0)
																			if base.GuardedLinearMemory {
																				if uint64(v920+v912) >= m.MaxMem {
																					goto trapMem
																				}
																			} else {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v920+v912) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v920+v912))) = uint8(v923)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			v925 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																			v927 = v925 + int64(1)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v927
																			if base.Ui64(v925) < base.Ui64(int64(32767)) {
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																						goto trapMem
																					}
																				}
																				v935 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																				v938 = int64(0)
																				if base.GuardedLinearMemory {
																					if uint64(v935+v927) >= m.MaxMem {
																						goto trapMem
																					}
																				} else {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v935+v927) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v935+v927))) = uint8(v938)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				v940 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																				v942 = v940 + int64(1)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v942
																				if base.Ui64(v940) < base.Ui64(int64(32767)) {
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																							goto trapMem
																						}
																					}
																					v950 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																					v953 = int64(0)
																					if base.GuardedLinearMemory {
																						if uint64(v950+v942) >= m.MaxMem {
																							goto trapMem
																						}
																					} else {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v950+v942) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v950+v942))) = uint8(v953)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					v955 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																							goto trapMem
																						}
																					}
																					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v955 + int64(1)
																				} else {
																					v948 = int32(0)
																					if !base.GuardedLinearMemory {
																						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																							goto trapMem
																						}
																					}
																					*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v948)
																				}
																			} else {
																				v933 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v933)
																				v948 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v948)
																			}
																		} else {
																			v918 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v918)
																			v933 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v933)
																			v948 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v948)
																		}
																	} else {
																		v903 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v903)
																		v918 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v918)
																		v933 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v933)
																		v948 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v948)
																	}
																} else {
																	v888 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v888)
																	v903 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v903)
																	v918 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v918)
																	v933 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v933)
																	v948 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v948)
																}
															} else {
																v873 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v873)
																v888 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v888)
																v903 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v903)
																v918 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v918)
																v933 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v933)
																v948 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v948)
															}
														}
													} else {
														v845 = v733
														v847 = int32(0)
														if base.GuardedLinearMemory {
															if uint64(v845) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
													}
												} else {
													v830 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v830)
													v845 = v733
													v847 = int32(0)
													if base.GuardedLinearMemory {
														if uint64(v845) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
												}
											} else {
												v815 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v815)
												v830 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v830)
												v845 = v733
												v847 = int32(0)
												if base.GuardedLinearMemory {
													if uint64(v845) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
											}
										}
									} else {
										v789 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v789)
										v815 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v815)
										v830 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v830)
										v845 = v733
										v847 = int32(0)
										if base.GuardedLinearMemory {
											if uint64(v845) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
									}
								}
							} else {
								v763 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v763)
								v789 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v789)
								v815 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v815)
								v830 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v830)
								v845 = v733
								v847 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v845) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
							}
						} else {
							v763 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v763)
							v789 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v789)
							v815 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v815)
							v830 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v733) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v733))) = uint8(v830)
							v845 = v733
							v847 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v845) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
						}
					} else {
						v737 = v733
						v739 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v737) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v737) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v737))) = uint8(v739)
						v845 = v737
						v847 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v845) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
					}
				} else {
					v737 = l0 + int64(136)
					v739 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v737) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v737) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v737))) = uint8(v739)
					v845 = v737
					v847 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v845) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
				}
			} else {
				v737 = l0 + int64(136)
				v739 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v737) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v737) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v737))) = uint8(v739)
				v845 = v737
				v847 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v845) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v845) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v845))) = uint8(v847)
			}
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v963 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			if base.Ui64(int64(32767)) < base.Ui64(v963) {
				v985 = v963
				v986 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v986)
				v989 = v985
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v966 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v968 = int32(253)
				if base.GuardedLinearMemory {
					if uint64(v966+v963) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v966+v963) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v966+v963))) = uint8(v968)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v970 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v972 = v970 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v972
				if base.Ui64(int64(32766)) < base.Ui64(v970) {
					v985 = v972
					v986 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v986)
					v989 = v985
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v976 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v978 = int32(78)
					if base.GuardedLinearMemory {
						if uint64(v976+v972) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v976+v972) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v976+v972))) = uint8(v978)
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
					v989 = v982
				}
			}
		}
		v991 = v8 + int32(79)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v992 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v992) < base.Ui32(v991) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v991
		} else {
		}
		if base.Ui64(v989) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v997 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v999 = int32(33)
			if base.GuardedLinearMemory {
				if uint64(v997+v989) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v997+v989) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v997+v989))) = uint8(v999)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v1001 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v1003 = v1001 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1003
			v1007 = v1003
		} else {
			v1005 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1005)
			v1007 = v989
		}
		if base.Ui32(int32(49)) <= base.Ui32(v8) {
			if base.Ui64(int64(32768)) <= base.Ui64(v1007) {
				v1036 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1036)
				m.StepsLeft = __steps
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v1012 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v1015 = v991 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v1012+v1007) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1012+v1007) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v1012+v1007))) = uint8(v1015)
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
				v1023 = int32(base.Ui32(v991) >> (uint(int32(7)) % 32))
				v1024 = v1019
				if base.Ui64(int64(32767)) < base.Ui64(v1024) {
					v1036 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1036)
					m.StepsLeft = __steps
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v1027 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v1027+v1024) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1027+v1024) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v1027+v1024))) = uint8(v1023)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v1030 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1030 + int64(1)
					m.StepsLeft = __steps
					return
				}
			}
		} else {
			v1023 = v991
			v1024 = v1007
			if base.Ui64(int64(32767)) < base.Ui64(v1024) {
				v1036 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v1036)
				m.StepsLeft = __steps
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v1027 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v1027+v1024) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v1027+v1024) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v1027+v1024))) = uint8(v1023)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v1030 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v1030 + int64(1)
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
func Fn15881(m *base.Module, l0 int64, l1 int32, l2 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v9 int64
		_ = v9
		var v11 int64
		_ = v11
		var v15 int32
		_ = v15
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
		var v31 int32
		_ = v31
		var v33 int64
		_ = v33
		var v35 int32
		_ = v35
		var v40 int64
		_ = v40
		var v43 int32
		_ = v43
		var v45 int64
		_ = v45
		var v47 int64
		_ = v47
		var v51 int32
		_ = v51
		var v52 int64
		_ = v52
		var v55 int64
		_ = v55
		var v58 int64
		_ = v58
		var v60 int64
		_ = v60
		var v65 int64
		_ = v65
		var v67 int32
		_ = v67
		var v69 int64
		_ = v69
		var v71 int32
		_ = v71
		var v73 int64
		_ = v73
		var v75 int64
		_ = v75
		var v80 int64
		_ = v80
		var v87 int32
		_ = v87
		var v88 int64
		_ = v88
		var v91 int64
		_ = v91
		var v92 int64
		_ = v92
		var v93 int64
		_ = v93
		var v100 int32
		_ = v100
		var v103 int64
		_ = v103
		var v105 int32
		_ = v105
		var v107 int64
		_ = v107
		var v109 int64
		_ = v109
		var v112 int64
		_ = v112
		var v114 int32
		_ = v114
		var v115 int32
		_ = v115
		var v118 int64
		_ = v118
		var v120 int32
		_ = v120
		var v133 int64
		_ = v133
		var v134 int64
		_ = v134
		var v136 int32
		_ = v136
		var v140 int64
		_ = v140
		var v143 int32
		_ = v143
		var v145 int64
		_ = v145
		var v147 int64
		_ = v147
		var v149 int32
		_ = v149
		var v151 int64
		_ = v151
		var v155 int64
		_ = v155
		var v156 int32
		_ = v156
		var v162 int64
		_ = v162
		var v165 int32
		_ = v165
		var v169 int64
		_ = v169
		var v172 int64
		_ = v172
		var v184 int32
		_ = v184
		var v194 int64
		_ = v194
		var v198 int64
		_ = v198
		var v203 int32
		_ = v203
		var v206 int32
		_ = v206
		var v208 int32
		_ = v208
		var v210 int32
		_ = v210
		var v212 int64
		_ = v212
		var v217 int64
		_ = v217
		var v219 int32
		_ = v219
		var v222 int64
		_ = v222
		var v224 int32
		_ = v224
		var v229 int32
		_ = v229
		var v233 int64
		_ = v233
		var v237 int32
		_ = v237
		var v244 int64
		_ = v244
		var v251 int64
		_ = v251
		var v254 int64
		_ = v254
		var v256 int32
		_ = v256
		var v258 int64
		_ = v258
		var v260 int64
		_ = v260
		var v268 int64
		_ = v268
		var v270 int32
		_ = v270
		var v272 int64
		_ = v272
		var v274 int64
		_ = v274
		var v277 int64
		_ = v277
		var v281 int64
		_ = v281
		var v283 int32
		_ = v283
		var v285 int64
		_ = v285
		var v288 int64
		_ = v288
		var v290 int64
		_ = v290
		var v294 int64
		_ = v294
		var v297 int64
		_ = v297
		var v299 int64
		_ = v299
		var v301 int64
		_ = v301
		var v307 int32
		_ = v307
		var v309 int64
		_ = v309
		var v312 int64
		_ = v312
		var v314 int64
		_ = v314
		var v316 int64
		_ = v316
		var v320 int64
		_ = v320
		var v323 int64
		_ = v323
		var v325 int64
		_ = v325
		var v327 int64
		_ = v327
		var v333 int32
		_ = v333
		var v335 int64
		_ = v335
		var v338 int64
		_ = v338
		var v340 int64
		_ = v340
		var v342 int64
		_ = v342
		var v346 int64
		_ = v346
		var v349 int64
		_ = v349
		var v351 int64
		_ = v351
		var v353 int64
		_ = v353
		var v359 int32
		_ = v359
		var v361 int64
		_ = v361
		var v364 int64
		_ = v364
		var v366 int64
		_ = v366
		var v368 int64
		_ = v368
		var v374 int32
		_ = v374
		var v376 int64
		_ = v376
		var v379 int64
		_ = v379
		var v381 int64
		_ = v381
		var v383 int64
		_ = v383
		var v389 int64
		_ = v389
		var v391 int32
		_ = v391
		var v393 int64
		_ = v393
		var v396 int64
		_ = v396
		var v398 int64
		_ = v398
		var v402 int32
		_ = v402
		var v404 int64
		_ = v404
		var v407 int64
		_ = v407
		var v409 int64
		_ = v409
		var v411 int64
		_ = v411
		var v417 int32
		_ = v417
		var v419 int64
		_ = v419
		var v422 int64
		_ = v422
		var v424 int64
		_ = v424
		var v426 int64
		_ = v426
		var v432 int32
		_ = v432
		var v434 int64
		_ = v434
		var v437 int64
		_ = v437
		var v439 int64
		_ = v439
		var v441 int64
		_ = v441
		var v447 int32
		_ = v447
		var v449 int64
		_ = v449
		var v452 int64
		_ = v452
		var v454 int64
		_ = v454
		var v456 int64
		_ = v456
		var v462 int32
		_ = v462
		var v464 int64
		_ = v464
		var v467 int64
		_ = v467
		var v469 int64
		_ = v469
		var v471 int64
		_ = v471
		var v477 int32
		_ = v477
		var v479 int64
		_ = v479
		var v482 int64
		_ = v482
		var v484 int64
		_ = v484
		var v486 int64
		_ = v486
		var v492 int32
		_ = v492
		var v494 int64
		_ = v494
		var v497 int64
		_ = v497
		var v499 int64
		_ = v499
		var v507 int64
		_ = v507
		var v510 int64
		_ = v510
		var v512 int32
		_ = v512
		var v514 int64
		_ = v514
		var v516 int64
		_ = v516
		var v520 int64
		_ = v520
		var v522 int32
		_ = v522
		var v524 int64
		_ = v524
		var v530 int32
		_ = v530
		v9 = m.G0
		v11 = v9 - int64(16)
		m.G0 = v11
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v15 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v15) < base.Ui32(l1) {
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
		v20 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v20) <= base.Ui64(int64(32767)) {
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
			v33 = v29
		} else {
			v31 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v31)
			v33 = v20
		}
		v35 = int32(8)<<(uint(l2&int32(3))%32) - int32(1)
		if base.Ui32(int32(128)) <= base.Ui32(l1) {
			if base.Ui64(int64(32768)) <= base.Ui64(v33) {
				v65 = v33
				v67 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v67)
				v80 = v65
				if base.GuardedLinearMemory {
					if uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < uint64(_consts[3424]) || uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) > memSize-uint64(_consts[3424]) {
						goto trapMem
					}
				}
				v87 = int32(*(*uint16)(unsafe.Add(mBase, uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64))+uint64(_consts[3425]))))
				v112 = v80
				v114 = v87
				v115 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
				v118 = v112
				v120 = v114
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v40 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v43 = l1 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v40+v33) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v40+v33) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v40+v33))) = uint8(v43)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v45 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v47 = v45 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v47
				v51 = int32(base.Ui32(l1) >> (uint(int32(7)) % 32))
				v52 = v47
				if base.Ui64(int64(32768)) <= base.Ui64(v52) {
					v65 = v52
					v67 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v67)
					v80 = v65
					if base.GuardedLinearMemory {
						if uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < uint64(_consts[3424]) || uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) > memSize-uint64(_consts[3424]) {
							goto trapMem
						}
					}
					v87 = int32(*(*uint16)(unsafe.Add(mBase, uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64))+uint64(_consts[3425]))))
					v112 = v80
					v114 = v87
					v115 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
					v118 = v112
					v120 = v114
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v55 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v55+v52) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v55+v52) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v55+v52))) = uint8(v51)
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
					if base.Ui64(v58) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v69 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v71 = int32(65)
						if base.GuardedLinearMemory {
							if uint64(v69+v60) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v69+v60) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v69+v60))) = uint8(v71)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v73 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v75 = v73 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v75
						if base.Ui64(v73) < base.Ui64(int64(32767)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v88 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							if base.GuardedLinearMemory {
								if uint64(v88+v75) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v88+v75) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v88+v75))) = uint8(v35)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v91 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v92 = int64(1)
							v93 = v91 + v92
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v93
							if base.GuardedLinearMemory {
								if uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(v92)%64)) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < uint64(_consts[3424]) || uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(v92)%64)) > memSize-uint64(_consts[3424]) {
									goto trapMem
								}
							}
							v100 = int32(*(*uint16)(unsafe.Add(mBase, uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(v92)%64))+uint64(_consts[3425]))))
							if base.Ui64(int64(32766)) < base.Ui64(v91) {
								v112 = v93
								v114 = v100
								v115 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
								v118 = v112
								v120 = v114
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v103 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v105 = int32(253)
								if base.GuardedLinearMemory {
									if uint64(v103+v93) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v103+v93) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v103+v93))) = uint8(v105)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v107 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v109 = v107 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v109
								v118 = v109
								v120 = v100
							}
						} else {
							v80 = v75
							if base.GuardedLinearMemory {
								if uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < uint64(_consts[3424]) || uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) > memSize-uint64(_consts[3424]) {
									goto trapMem
								}
							}
							v87 = int32(*(*uint16)(unsafe.Add(mBase, uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64))+uint64(_consts[3425]))))
							v112 = v80
							v114 = v87
							v115 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
							v118 = v112
							v120 = v114
						}
					} else {
						v65 = v60
						v67 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v67)
						v80 = v65
						if base.GuardedLinearMemory {
							if uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < uint64(_consts[3424]) || uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) > memSize-uint64(_consts[3424]) {
								goto trapMem
							}
						}
						v87 = int32(*(*uint16)(unsafe.Add(mBase, uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64))+uint64(_consts[3425]))))
						v112 = v80
						v114 = v87
						v115 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
						v118 = v112
						v120 = v114
					}
				}
			}
		} else {
			v51 = l1
			v52 = v33
			if base.Ui64(int64(32768)) <= base.Ui64(v52) {
				v65 = v52
				v67 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v67)
				v80 = v65
				if base.GuardedLinearMemory {
					if uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < uint64(_consts[3424]) || uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) > memSize-uint64(_consts[3424]) {
						goto trapMem
					}
				}
				v87 = int32(*(*uint16)(unsafe.Add(mBase, uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64))+uint64(_consts[3425]))))
				v112 = v80
				v114 = v87
				v115 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
				v118 = v112
				v120 = v114
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v55 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v55+v52) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v55+v52) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v55+v52))) = uint8(v51)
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
				if base.Ui64(v58) < base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v69 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v71 = int32(65)
					if base.GuardedLinearMemory {
						if uint64(v69+v60) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v69+v60) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v69+v60))) = uint8(v71)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v73 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v75 = v73 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v75
					if base.Ui64(v73) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v88 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v88+v75) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v88+v75) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v88+v75))) = uint8(v35)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v91 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v92 = int64(1)
						v93 = v91 + v92
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v93
						if base.GuardedLinearMemory {
							if uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(v92)%64)) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < uint64(_consts[3424]) || uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(v92)%64)) > memSize-uint64(_consts[3424]) {
								goto trapMem
							}
						}
						v100 = int32(*(*uint16)(unsafe.Add(mBase, uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(v92)%64))+uint64(_consts[3425]))))
						if base.Ui64(int64(32766)) < base.Ui64(v91) {
							v112 = v93
							v114 = v100
							v115 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
							v118 = v112
							v120 = v114
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v103 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v105 = int32(253)
							if base.GuardedLinearMemory {
								if uint64(v103+v93) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v103+v93) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v103+v93))) = uint8(v105)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v107 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v109 = v107 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v109
							v118 = v109
							v120 = v100
						}
					} else {
						v80 = v75
						if base.GuardedLinearMemory {
							if uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < uint64(_consts[3424]) || uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) > memSize-uint64(_consts[3424]) {
								goto trapMem
							}
						}
						v87 = int32(*(*uint16)(unsafe.Add(mBase, uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64))+uint64(_consts[3425]))))
						v112 = v80
						v114 = v87
						v115 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
						v118 = v112
						v120 = v114
					}
				} else {
					v65 = v60
					v67 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v67)
					v80 = v65
					if base.GuardedLinearMemory {
						if uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < uint64(_consts[3424]) || uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64)) > memSize-uint64(_consts[3424]) {
							goto trapMem
						}
					}
					v87 = int32(*(*uint16)(unsafe.Add(mBase, uint64(base.I64_extend_i32_u(l2)&int64(3)<<(uint(int64(1))%64))+uint64(_consts[3425]))))
					v112 = v80
					v114 = v87
					v115 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
					v118 = v112
					v120 = v114
				}
			}
		}
		if base.Ui32(int32(128)) <= base.Ui32(v120&int32(65535)) {
			if base.Ui64(int64(32767)) < base.Ui64(v118) {
				v184 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v184)
			} else {
				v133 = v118
				v134 = base.I64_extend_i32_u(v120) & int64(65535)
				v136 = v120
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if base.Ui64(v133) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v140 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v143 = v136 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v140+v133) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v140+v133) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v140+v133))) = uint8(v143)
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
						v151 = v147
					} else {
						v149 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
						v151 = v133
					}
					v155 = int64(base.Ui64(v134) >> (uint(int64(7)) % 64))
					v156 = base.I32_wrap_i64(v155)
					if base.B2i32(base.Ui64(v134) < base.Ui64(int64(16384))) == int32(0) {
						v133 = v151
						v134 = v155
						v136 = v156
						continue
					} else {
						break
					}
					break
				}
				v162 = v151
				v165 = v156
				if base.Ui64(int64(32767)) < base.Ui64(v162) {
					v184 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v184)
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v169 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v169+v162) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v169+v162) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v169+v162))) = uint8(v165)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v172 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v172 + int64(1)
				}
			}
		} else {
			v162 = v118
			v165 = v120
			if base.Ui64(int64(32767)) < base.Ui64(v162) {
				v184 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v184)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v169 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v169+v162) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v169+v162) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v169+v162))) = uint8(v165)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v172 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v172 + int64(1)
			}
		}
		v194 = int64(-1)
		v198 = v194<<(uint(base.I64_extend_i32_s(v35))%64) ^ v194
		v203 = int32(25)
		v206 = int32(8) << (uint(l2&int32(3)) % 32) << (uint(v203) % 32) >> (uint(v203) % 32)
		v208 = base.B2i32(v206 < int32(0))
		if v206 < int32(0) {
			v244 = v198
		} else {
			v210 = v206 & int32(127)
			if base.GuardedLinearMemory {
				if uint64(v11) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v11)+15)) = uint8(v210)
			v212 = int64(-1)
			v217 = v198 & (v212<<(uint(base.I64_extend_i32_s(v206))%64) ^ v212)
			if v206 < int32(0) {
				v244 = v217
			} else {
				v219 = v210
				v222 = v217
				v224 = v210
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					v229 = v219 << (uint(int32(1)) % 32) & int32(126)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v11)+15)) = uint8(v229)
					v233 = v222<<(uint(base.I64_extend_i32_u(v224))%64) | v222
					v237 = v219 << (uint(int32(26)) % 32) >> (uint(int32(25)) % 32)
					if int32(0) <= v237 {
						v219 = v237
						v222 = v233
						v224 = v229
						continue
					} else {
						break
					}
					break
				}
				v244 = v233
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v251 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v251) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v254 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v256 = int32(253)
			if base.GuardedLinearMemory {
				if uint64(v254+v251) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v254+v251) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v254+v251))) = uint8(v256)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v258 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v260 = v258 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v260
			if base.Ui64(v258) < base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v268 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v270 = int32(12)
				if base.GuardedLinearMemory {
					if uint64(v268+v260) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v268+v260) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v268+v260))) = uint8(v270)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v272 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v274 = v272 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v274
				v277 = l0 + int64(136)
				if base.Ui64(v272) < base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v285 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v285+v274) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v285+v274) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v285+v274))) = uint8(v244)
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
					if base.Ui64(v288) <= base.Ui64(int64(32766)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v294 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v297 = int64(base.Ui64(v244) >> (uint(int64(8)) % 64))
						if base.GuardedLinearMemory {
							if uint64(v294+v290) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v294+v290) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v294+v290))) = uint8(v297)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v299 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v301 = v299 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v301
						if base.Ui64(v299) < base.Ui64(int64(32767)) {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v309 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v312 = int64(base.Ui64(v244) >> (uint(int64(16)) % 64))
							if base.GuardedLinearMemory {
								if uint64(v309+v301) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v309+v301) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v309+v301))) = uint8(v312)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v314 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v316 = v314 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v316
							if base.Ui64(int64(32766)) < base.Ui64(v314) {
								v333 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v333)
								v359 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v359)
								v374 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v374)
								v389 = v277
								v391 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v389) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v320 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v323 = int64(base.Ui64(v244) >> (uint(int64(24)) % 64))
								if base.GuardedLinearMemory {
									if uint64(v320+v316) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v320+v316) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v320+v316))) = uint8(v323)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v325 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v327 = v325 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v327
								if base.Ui64(v325) < base.Ui64(int64(32767)) {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v335 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v338 = int64(base.Ui64(v244) >> (uint(int64(32)) % 64))
									if base.GuardedLinearMemory {
										if uint64(v335+v327) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v335+v327) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v335+v327))) = uint8(v338)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v340 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v342 = v340 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v342
									if base.Ui64(int64(32766)) < base.Ui64(v340) {
										v359 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v359)
										v374 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v374)
										v389 = v277
										v391 = int32(0)
										if base.GuardedLinearMemory {
											if uint64(v389) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v346 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v349 = int64(base.Ui64(v244) >> (uint(int64(40)) % 64))
										if base.GuardedLinearMemory {
											if uint64(v346+v342) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v346+v342) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v346+v342))) = uint8(v349)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v351 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v353 = v351 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v353
										if base.Ui64(v351) < base.Ui64(int64(32767)) {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v361 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v364 = int64(base.Ui64(v244) >> (uint(int64(48)) % 64))
											if base.GuardedLinearMemory {
												if uint64(v361+v353) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v361+v353) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v361+v353))) = uint8(v364)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v366 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v368 = v366 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v368
											if base.Ui64(v366) < base.Ui64(int64(32767)) {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v376 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v379 = int64(base.Ui64(v244) >> (uint(int64(56)) % 64))
												if base.GuardedLinearMemory {
													if uint64(v376+v368) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v376+v368) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v376+v368))) = uint8(v379)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v381 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v383 = v381 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v383
												if base.Ui64(v381) < base.Ui64(int64(32767)) {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v393 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													if base.GuardedLinearMemory {
														if uint64(v393+v383) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v393+v383) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v393+v383))) = uint8(v244)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v396 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v398 = v396 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v398
													if base.Ui64(int64(32767)) <= base.Ui64(v396) {
														v402 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v402)
														v417 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v417)
														v432 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v432)
														v447 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v447)
														v462 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v462)
														v477 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v477)
														v492 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v492)
													} else {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v404 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														v407 = int64(base.Ui64(v244) >> (uint(int64(8)) % 64))
														if base.GuardedLinearMemory {
															if uint64(v404+v398) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v404+v398) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v404+v398))) = uint8(v407)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														v409 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
														v411 = v409 + int64(1)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v411
														if base.Ui64(v409) < base.Ui64(int64(32767)) {
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																	goto trapMem
																}
															}
															v419 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
															v422 = int64(base.Ui64(v244) >> (uint(int64(16)) % 64))
															if base.GuardedLinearMemory {
																if uint64(v419+v411) >= m.MaxMem {
																	goto trapMem
																}
															} else {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v419+v411) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v419+v411))) = uint8(v422)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															v424 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
															v426 = v424 + int64(1)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																	goto trapMem
																}
															}
															*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v426
															if base.Ui64(v424) < base.Ui64(int64(32767)) {
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																		goto trapMem
																	}
																}
																v434 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																v437 = int64(base.Ui64(v244) >> (uint(int64(24)) % 64))
																if base.GuardedLinearMemory {
																	if uint64(v434+v426) >= m.MaxMem {
																		goto trapMem
																	}
																} else {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v434+v426) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v434+v426))) = uint8(v437)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																v439 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																v441 = v439 + int64(1)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																		goto trapMem
																	}
																}
																*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v441
																if base.Ui64(v439) < base.Ui64(int64(32767)) {
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																			goto trapMem
																		}
																	}
																	v449 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																	v452 = int64(base.Ui64(v244) >> (uint(int64(32)) % 64))
																	if base.GuardedLinearMemory {
																		if uint64(v449+v441) >= m.MaxMem {
																			goto trapMem
																		}
																	} else {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v449+v441) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v449+v441))) = uint8(v452)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	v454 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																	v456 = v454 + int64(1)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																			goto trapMem
																		}
																	}
																	*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v456
																	if base.Ui64(v454) < base.Ui64(int64(32767)) {
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																				goto trapMem
																			}
																		}
																		v464 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																		v467 = int64(base.Ui64(v244) >> (uint(int64(40)) % 64))
																		if base.GuardedLinearMemory {
																			if uint64(v464+v456) >= m.MaxMem {
																				goto trapMem
																			}
																		} else {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v464+v456) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v464+v456))) = uint8(v467)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		v469 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																		v471 = v469 + int64(1)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																				goto trapMem
																			}
																		}
																		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v471
																		if base.Ui64(v469) < base.Ui64(int64(32767)) {
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																					goto trapMem
																				}
																			}
																			v479 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																			v482 = int64(base.Ui64(v244) >> (uint(int64(48)) % 64))
																			if base.GuardedLinearMemory {
																				if uint64(v479+v471) >= m.MaxMem {
																					goto trapMem
																				}
																			} else {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v479+v471) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v479+v471))) = uint8(v482)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			v484 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																			v486 = v484 + int64(1)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																					goto trapMem
																				}
																			}
																			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v486
																			if base.Ui64(v484) < base.Ui64(int64(32767)) {
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																						goto trapMem
																					}
																				}
																				v494 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
																				v497 = int64(base.Ui64(v244) >> (uint(int64(56)) % 64))
																				if base.GuardedLinearMemory {
																					if uint64(v494+v486) >= m.MaxMem {
																						goto trapMem
																					}
																				} else {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v494+v486) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v494+v486))) = uint8(v497)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				v499 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																						goto trapMem
																					}
																				}
																				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v499 + int64(1)
																			} else {
																				v492 = int32(0)
																				if !base.GuardedLinearMemory {
																					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																						goto trapMem
																					}
																				}
																				*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v492)
																			}
																		} else {
																			v477 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v477)
																			v492 = int32(0)
																			if !base.GuardedLinearMemory {
																				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																					goto trapMem
																				}
																			}
																			*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v492)
																		}
																	} else {
																		v462 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v462)
																		v477 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v477)
																		v492 = int32(0)
																		if !base.GuardedLinearMemory {
																			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																				goto trapMem
																			}
																		}
																		*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v492)
																	}
																} else {
																	v447 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v447)
																	v462 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v462)
																	v477 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v477)
																	v492 = int32(0)
																	if !base.GuardedLinearMemory {
																		if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																			goto trapMem
																		}
																	}
																	*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v492)
																}
															} else {
																v432 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v432)
																v447 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v447)
																v462 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v462)
																v477 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v477)
																v492 = int32(0)
																if !base.GuardedLinearMemory {
																	if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																		goto trapMem
																	}
																}
																*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v492)
															}
														} else {
															v417 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v417)
															v432 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v432)
															v447 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v447)
															v462 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v462)
															v477 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v477)
															v492 = int32(0)
															if !base.GuardedLinearMemory {
																if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
																	goto trapMem
																}
															}
															*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v492)
														}
													}
												} else {
													v389 = v277
													v391 = int32(0)
													if base.GuardedLinearMemory {
														if uint64(v389) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
												}
											} else {
												v374 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v374)
												v389 = v277
												v391 = int32(0)
												if base.GuardedLinearMemory {
													if uint64(v389) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
											}
										} else {
											v359 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v359)
											v374 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v374)
											v389 = v277
											v391 = int32(0)
											if base.GuardedLinearMemory {
												if uint64(v389) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
										}
									}
								} else {
									v333 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v333)
									v359 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v359)
									v374 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v374)
									v389 = v277
									v391 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(v389) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
								}
							}
						} else {
							v307 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v307)
							v333 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v333)
							v359 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v359)
							v374 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v374)
							v389 = v277
							v391 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v389) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
						}
					} else {
						v307 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v307)
						v333 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v333)
						v359 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v359)
						v374 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v277) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v277))) = uint8(v374)
						v389 = v277
						v391 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v389) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
					}
				} else {
					v281 = v277
					v283 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v281) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v281) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v281))) = uint8(v283)
					v389 = v281
					v391 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v389) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
				}
			} else {
				v281 = l0 + int64(136)
				v283 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v281) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v281) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v281))) = uint8(v283)
				v389 = v281
				v391 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v389) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
			}
		} else {
			v281 = l0 + int64(136)
			v283 = int32(0)
			if base.GuardedLinearMemory {
				if uint64(v281) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v281) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v281))) = uint8(v283)
			v389 = v281
			v391 = int32(0)
			if base.GuardedLinearMemory {
				if uint64(v389) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v389) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v389))) = uint8(v391)
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v507 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v507) {
			v530 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v530)
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v510 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v512 = int32(253)
			if base.GuardedLinearMemory {
				if uint64(v510+v507) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v510+v507) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v510+v507))) = uint8(v512)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v514 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v516 = v514 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v516
			if base.Ui64(int64(32766)) < base.Ui64(v514) {
				v530 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v530)
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v520 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v522 = int32(81)
				if base.GuardedLinearMemory {
					if uint64(v520+v516) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v520+v516) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v520+v516))) = uint8(v522)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v524 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v524 + int64(1)
			}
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
func Fn15884(m *base.Module, l0 int64, l1 int32) {
	{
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
		var v19 int64
		_ = v19
		var v21 int32
		_ = v21
		var v23 int64
		_ = v23
		var v25 int64
		_ = v25
		var v29 int64
		_ = v29
		var v31 int32
		_ = v31
		var v33 int64
		_ = v33
		var v35 int64
		_ = v35
		var v39 int64
		_ = v39
		var v41 int32
		_ = v41
		var v43 int64
		_ = v43
		var v45 int64
		_ = v45
		var v48 int64
		_ = v48
		var v49 int32
		_ = v49
		var v52 int64
		_ = v52
		var v53 int32
		_ = v53
		var v56 int64
		_ = v56
		var v58 int32
		_ = v58
		var v60 int64
		_ = v60
		var v62 int64
		_ = v62
		var v64 int64
		_ = v64
		var v67 int64
		_ = v67
		var v69 int32
		_ = v69
		var v71 int64
		_ = v71
		var v73 int64
		_ = v73
		var v77 int64
		_ = v77
		var v79 int32
		_ = v79
		var v81 int64
		_ = v81
		var v83 int64
		_ = v83
		var v86 int64
		_ = v86
		var v89 int64
		_ = v89
		var v91 int32
		_ = v91
		var v93 int64
		_ = v93
		var v95 int64
		_ = v95
		var v99 int64
		_ = v99
		var v101 int32
		_ = v101
		var v103 int64
		_ = v103
		var v105 int64
		_ = v105
		var v109 int64
		_ = v109
		var v111 int32
		_ = v111
		var v113 int64
		_ = v113
		var v115 int64
		_ = v115
		var v119 int64
		_ = v119
		var v124 int32
		_ = v124
		var v126 int64
		_ = v126
		var v128 int64
		_ = v128
		var v130 int32
		_ = v130
		var v137 int64
		_ = v137
		var v139 int32
		_ = v139
		var v142 int64
		_ = v142
		var v144 int32
		_ = v144
		var v147 int64
		_ = v147
		var v149 int32
		_ = v149
		var v151 int64
		_ = v151
		var v152 int64
		_ = v152
		var v153 int64
		_ = v153
		var v157 int64
		_ = v157
		var v159 int32
		_ = v159
		var v161 int64
		_ = v161
		var v163 int64
		_ = v163
		var v165 int32
		_ = v165
		var v167 int64
		_ = v167
		var v168 int64
		_ = v168
		var v171 int64
		_ = v171
		var v173 int32
		_ = v173
		var v175 int64
		_ = v175
		var v177 int64
		_ = v177
		var v181 int64
		_ = v181
		var v183 int32
		_ = v183
		var v185 int64
		_ = v185
		var v187 int64
		_ = v187
		var v191 int32
		_ = v191
		var v193 int64
		_ = v193
		var v194 int64
		_ = v194
		var v198 int64
		_ = v198
		var v200 int32
		_ = v200
		var v202 int64
		_ = v202
		var v204 int64
		_ = v204
		var v206 int32
		_ = v206
		var v208 int64
		_ = v208
		var v209 int64
		_ = v209
		var v212 int64
		_ = v212
		var v214 int32
		_ = v214
		var v216 int64
		_ = v216
		var v218 int64
		_ = v218
		var v220 int32
		_ = v220
		var v222 int64
		_ = v222
		var v223 int64
		_ = v223
		var v226 int64
		_ = v226
		var v228 int32
		_ = v228
		var v230 int64
		_ = v230
		var v232 int64
		_ = v232
		var v236 int64
		_ = v236
		var v238 int32
		_ = v238
		var v240 int64
		_ = v240
		var v246 int32
		_ = v246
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
		if base.Ui64(int64(32767)) < base.Ui64(v6) {
			v48 = v6
			v49 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v49)
			v52 = v48
		} else {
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
			if base.Ui64(int64(32766)) < base.Ui64(v13) {
				v48 = v15
				v49 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v49)
				v52 = v48
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v19 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v21 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v19+v15) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v19+v15) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v19+v15))) = uint8(v21)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v23 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v25 = v23 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v25
				if base.Ui64(int64(32766)) < base.Ui64(v23) {
					v48 = v25
					v49 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v49)
					v52 = v48
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v29 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v31 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v29+v25) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v29+v25) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v29+v25))) = uint8(v31)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v33 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v35 = v33 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v35
					if base.Ui64(int64(32766)) < base.Ui64(v33) {
						v48 = v35
						v49 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v49)
						v52 = v48
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v39 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v41 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v39+v35) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v39+v35) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v39+v35))) = uint8(v41)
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
						v52 = v45
					}
				}
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
				goto trapMem
			}
		}
		v53 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
		if v53 != 0 {
			if base.Ui64(int64(32767)) < base.Ui64(v52) {
				v130 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v130)
				v137 = l0 + int64(136)
				v139 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v137) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v139)
				v142 = v137
				v144 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v142) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
				v147 = v142
				v149 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v152 = v151
				v153 = v147
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v56 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v58 = int32(167)
				if base.GuardedLinearMemory {
					if uint64(v56+v52) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v56+v52) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v56+v52))) = uint8(v58)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v60 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v62 = v60 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v62
				v64 = v62
				if base.Ui64(int64(32767)) < base.Ui64(v64) {
					v137 = l0 + int64(136)
					v139 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v137) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v139)
					v142 = v137
					v144 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v142) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
					v147 = v142
					v149 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v152 = v151
					v153 = v147
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v67 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v69 = int32(40)
					if base.GuardedLinearMemory {
						if uint64(v67+v64) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v67+v64) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v67+v64))) = uint8(v69)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v71 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v73 = v71 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v73
					if base.Ui64(int64(32767)) <= base.Ui64(v71) {
						v137 = l0 + int64(136)
						v139 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v137) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v139)
						v142 = v137
						v144 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v142) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
						v147 = v142
						v149 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v152 = v151
						v153 = v147
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v77 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v79 = int32(2)
						if base.GuardedLinearMemory {
							if uint64(v77+v73) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v77+v73) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v77+v73))) = uint8(v79)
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
						v86 = l0 + int64(136)
						if base.Ui64(int64(32767)) <= base.Ui64(v81) {
							v137 = v86
							v139 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v137) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v139)
							v142 = v137
							v144 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v142) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
							v147 = v142
							v149 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v152 = v151
							v153 = v147
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v89 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v91 = int32(140)
							if base.GuardedLinearMemory {
								if uint64(v89+v83) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v89+v83) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v89+v83))) = uint8(v91)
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
							if base.Ui64(int64(32766)) < base.Ui64(v93) {
								v137 = v86
								v139 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v137) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v139)
								v142 = v137
								v144 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v142) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
								v147 = v142
								v149 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v152 = v151
								v153 = v147
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v99 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v101 = int32(2)
								if base.GuardedLinearMemory {
									if uint64(v99+v95) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v99+v95) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v99+v95))) = uint8(v101)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v103 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v105 = v103 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v105
								if base.Ui64(int64(32767)) <= base.Ui64(v103) {
									v142 = v86
									v144 = int32(0)
									if base.GuardedLinearMemory {
										if uint64(v142) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
									v147 = v142
									v149 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v152 = v151
									v153 = v147
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v109 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v111 = int32(65)
									if base.GuardedLinearMemory {
										if uint64(v109+v105) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v109+v105) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v109+v105))) = uint8(v111)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v113 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v115 = v113 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v115
									if base.Ui64(int64(32766)) < base.Ui64(v113) {
										v147 = v86
										v149 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v152 = v151
										v153 = v147
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v119 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v124 = (l1 | int32(22)) & int32(31)
										if base.GuardedLinearMemory {
											if uint64(v119+v115) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v119+v115) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v119+v115))) = uint8(v124)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v126 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v128 = v126 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v128
										v152 = v128
										v153 = v86
									}
								}
							}
						}
					}
				}
			}
		} else {
			v64 = v52
			if base.Ui64(int64(32767)) < base.Ui64(v64) {
				v137 = l0 + int64(136)
				v139 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v137) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v139)
				v142 = v137
				v144 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v142) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
				v147 = v142
				v149 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v152 = v151
				v153 = v147
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v67 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v69 = int32(40)
				if base.GuardedLinearMemory {
					if uint64(v67+v64) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v67+v64) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v67+v64))) = uint8(v69)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v71 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v73 = v71 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v73
				if base.Ui64(int64(32767)) <= base.Ui64(v71) {
					v137 = l0 + int64(136)
					v139 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v137) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v139)
					v142 = v137
					v144 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v142) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
					v147 = v142
					v149 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v152 = v151
					v153 = v147
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v77 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v79 = int32(2)
					if base.GuardedLinearMemory {
						if uint64(v77+v73) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v77+v73) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v77+v73))) = uint8(v79)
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
					v86 = l0 + int64(136)
					if base.Ui64(int64(32767)) <= base.Ui64(v81) {
						v137 = v86
						v139 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v137) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v139)
						v142 = v137
						v144 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v142) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
						v147 = v142
						v149 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v152 = v151
						v153 = v147
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v89 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v91 = int32(140)
						if base.GuardedLinearMemory {
							if uint64(v89+v83) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v89+v83) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v89+v83))) = uint8(v91)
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
						if base.Ui64(int64(32766)) < base.Ui64(v93) {
							v137 = v86
							v139 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v137) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v139)
							v142 = v137
							v144 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v142) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
							v147 = v142
							v149 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v152 = v151
							v153 = v147
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v99 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v101 = int32(2)
							if base.GuardedLinearMemory {
								if uint64(v99+v95) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v99+v95) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v99+v95))) = uint8(v101)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v103 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v105 = v103 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v105
							if base.Ui64(int64(32767)) <= base.Ui64(v103) {
								v142 = v86
								v144 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v142) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v142) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v142))) = uint8(v144)
								v147 = v142
								v149 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v152 = v151
								v153 = v147
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v109 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v111 = int32(65)
								if base.GuardedLinearMemory {
									if uint64(v109+v105) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v109+v105) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v109+v105))) = uint8(v111)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v113 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v115 = v113 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v115
								if base.Ui64(int64(32766)) < base.Ui64(v113) {
									v147 = v86
									v149 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v149)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v152 = v151
									v153 = v147
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v119 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v124 = (l1 | int32(22)) & int32(31)
									if base.GuardedLinearMemory {
										if uint64(v119+v115) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v119+v115) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v119+v115))) = uint8(v124)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v126 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v128 = v126 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v128
									v152 = v128
									v153 = v86
								}
							}
						}
					}
				}
			}
		}
		if base.Ui64(v152) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v157 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v159 = int32(118)
			if base.GuardedLinearMemory {
				if uint64(v157+v152) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v157+v152) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v157+v152))) = uint8(v159)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v161 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v163 = v161 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v163
			v168 = v163
		} else {
			v165 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v165)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v167 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v168 = v167
		}
		if base.Ui64(int64(32767)) < base.Ui64(v168) {
			v191 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v191)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v193 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v194 = v193
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v171 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v173 = int32(65)
			if base.GuardedLinearMemory {
				if uint64(v171+v168) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v171+v168) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v171+v168))) = uint8(v173)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v175 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v177 = v175 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v177
			if base.Ui64(int64(32766)) < base.Ui64(v175) {
				v191 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v191)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v193 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v194 = v193
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v181 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v183 = int32(1)
				if base.GuardedLinearMemory {
					if uint64(v181+v177) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v181+v177) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v181+v177))) = uint8(v183)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v185 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v187 = v185 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v187
				v194 = v187
			}
		}
		if base.Ui64(v194) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v198 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v200 = int32(113)
			if base.GuardedLinearMemory {
				if uint64(v198+v194) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v198+v194) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v198+v194))) = uint8(v200)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v202 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v204 = v202 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v204
			v209 = v204
		} else {
			v206 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v206)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v208 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v209 = v208
		}
		if base.Ui64(v209) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v212 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v214 = int32(107)
			if base.GuardedLinearMemory {
				if uint64(v212+v209) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v212+v209) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v212+v209))) = uint8(v214)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v216 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v218 = v216 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v218
			v223 = v218
		} else {
			v220 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v220)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v222 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v223 = v222
		}
		if base.Ui64(int64(32767)) < base.Ui64(v223) {
			v246 = int32(0)
			if base.GuardedLinearMemory {
				if uint64(v153) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v153) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v153))) = uint8(v246)
			return
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v226 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v228 = int32(253)
			if base.GuardedLinearMemory {
				if uint64(v226+v223) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v226+v223) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v226+v223))) = uint8(v228)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v230 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v232 = v230 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v232
			if base.Ui64(int64(32766)) < base.Ui64(v230) {
				v246 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v153) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v153) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v153))) = uint8(v246)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v236 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v238 = int32(17)
				if base.GuardedLinearMemory {
					if uint64(v236+v232) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v236+v232) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v236+v232))) = uint8(v238)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v240 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v240 + int64(1)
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
func Fn15888(m *base.Module, l0 int64, l1 int32, l2 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v10 int32
		_ = v10
		var v13 int64
		_ = v13
		var v16 int64
		_ = v16
		var v18 int32
		_ = v18
		var v20 int64
		_ = v20
		var v22 int64
		_ = v22
		var v24 int32
		_ = v24
		var v26 int64
		_ = v26
		var v33 int32
		_ = v33
		var v35 int64
		_ = v35
		var v36 int64
		_ = v36
		var v43 int64
		_ = v43
		var v46 int32
		_ = v46
		var v48 int64
		_ = v48
		var v50 int64
		_ = v50
		var v52 int32
		_ = v52
		var v54 int64
		_ = v54
		var v58 int64
		_ = v58
		var v59 int32
		_ = v59
		var v63 int32
		_ = v63
		var v65 int64
		_ = v65
		var v76 int64
		_ = v76
		var v82 int32
		_ = v82
		var v84 int64
		_ = v84
		var v87 int64
		_ = v87
		var v89 int64
		_ = v89
		var v93 int64
		_ = v93
		var v95 int32
		_ = v95
		var v97 int64
		_ = v97
		var v99 int64
		_ = v99
		var v106 int64
		_ = v106
		var v112 int32
		_ = v112
		var v114 int64
		_ = v114
		var v116 int32
		_ = v116
		var v119 int32
		_ = v119
		var v120 int32
		_ = v120
		var v122 int64
		_ = v122
		var v124 int64
		_ = v124
		var v131 int64
		_ = v131
		var v142 int64
		_ = v142
		var v144 int64
		_ = v144
		var v146 int32
		_ = v146
		var v148 int64
		_ = v148
		var v150 int64
		_ = v150
		var v155 int64
		_ = v155
		var v156 int64
		_ = v156
		var v159 int64
		_ = v159
		var v161 int32
		_ = v161
		var v163 int64
		_ = v163
		var v165 int64
		_ = v165
		var v170 int64
		_ = v170
		var v171 int64
		_ = v171
		var v173 int64
		_ = v173
		var v176 int32
		_ = v176
		var v181 int64
		_ = v181
		var v182 int64
		_ = v182
		var v184 int64
		_ = v184
		var v191 int64
		_ = v191
		var v192 int64
		_ = v192
		var v195 int32
		_ = v195
		var v199 int64
		_ = v199
		var v202 int32
		_ = v202
		var v204 int64
		_ = v204
		var v206 int64
		_ = v206
		var v208 int32
		_ = v208
		var v210 int64
		_ = v210
		var v212 int64
		_ = v212
		var v213 int32
		_ = v213
		var v220 int64
		_ = v220
		var v223 int64
		_ = v223
		var v225 int64
		_ = v225
		var v229 int64
		_ = v229
		var v235 int64
		_ = v235
		var v237 int64
		_ = v237
		var v239 int32
		_ = v239
		var v241 int64
		_ = v241
		var v243 int64
		_ = v243
		var v249 int64
		_ = v249
		var v250 int64
		_ = v250
		var v253 int64
		_ = v253
		var v255 int32
		_ = v255
		var v257 int64
		_ = v257
		var v259 int64
		_ = v259
		var v261 int64
		_ = v261
		var v262 int64
		_ = v262
		var v264 int32
		_ = v264
		var v266 int64
		_ = v266
		var v267 int64
		_ = v267
		var v269 int32
		_ = v269
		var v272 int32
		_ = v272
		var v274 int64
		_ = v274
		var v275 int64
		_ = v275
		var v278 int32
		_ = v278
		var v284 int64
		_ = v284
		var v287 int32
		_ = v287
		var v292 int64
		_ = v292
		var v295 int32
		_ = v295
		var v297 int64
		_ = v297
		var v299 int64
		_ = v299
		var v301 int32
		_ = v301
		var v303 int64
		_ = v303
		var v304 int32
		_ = v304
		var v306 int32
		_ = v306
		var v310 int64
		_ = v310
		var v311 int32
		_ = v311
		var v314 int64
		_ = v314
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
		var v335 int32
		_ = v335
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v10 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v10) < base.Ui32(l1) {
			goto L1
		} else {
			goto L2
		}
	L1:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = l1
		goto L3
	L2:
		;
		goto L3
	L3:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v13 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v13) <= base.Ui64(int64(32767)) {
			goto L5
		} else {
			goto L6
		}
	L4:
		;
		if base.Ui32(int32(128)) <= base.Ui32(l1) {
			goto L16
		} else {
			goto L17
		}
	L5:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v16 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v18 = int32(32)
		if base.GuardedLinearMemory {
			if uint64(v16+v13) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v16+v13) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v16+v13))) = uint8(v18)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v20 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v22 = v20 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v22
		v26 = v22
		goto L4
	L6:
		;
		goto L7
	L7:
		;
		v24 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v24)
		v26 = v13
		goto L4
	L8:
		;
		v191 = v181
		v192 = v182
		v195 = int32(0)
		goto L41
	L9:
		;
		v176 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v176)
		v181 = v170
		v182 = v171
		v184 = v173
		goto L8
	L10:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v144 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v146 = int32(134)
		if base.GuardedLinearMemory {
			if uint64(v144+v124) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v144+v124) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v144+v124))) = uint8(v146)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v148 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v150 = v148 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v150
		if v119 != 0 {
			goto L37
		} else {
			goto L38
		}
	L11:
		;
		if l2&int32(1) != 0 {
			goto L34
		} else {
			goto L35
		}
	L12:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v114 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v116 = int32(1)
		v119 = l2 & v116
		if v119 != 0 {
			goto L30
		} else {
			goto L31
		}
	L13:
		;
		v112 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v112)
		v131 = v106
		goto L11
	L14:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v84 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v84+v65) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v84+v65) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v84+v65))) = uint8(v63)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v87 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v89 = v87 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v89
		if base.Ui64(int64(32766)) < base.Ui64(v87) {
			v106 = v89
			goto L13
		} else {
			goto L28
		}
	L15:
		;
		v82 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v82)
		v106 = v76
		goto L13
	L16:
		;
		if base.Ui64(int64(32767)) < base.Ui64(v26) {
			v76 = v26
			goto L15
		} else {
			goto L19
		}
	L17:
		;
		v63 = l1
		v65 = v26
		goto L18
	L18:
		;
		if base.Ui64(v65) < base.Ui64(int64(32768)) {
			goto L14
		} else {
			goto L27
		}
	L19:
		;
		v33 = l1
		v35 = v26
		v36 = base.I64_extend_i32_u(l1)
		goto L20
	L20:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		if base.Ui64(v35) <= base.Ui64(int64(32767)) {
			goto L23
		} else {
			goto L24
		}
	L21:
		;
		v63 = v59
		v65 = v54
		goto L18
	L22:
		;
		v58 = int64(base.Ui64(v36) >> (uint(int64(7)) % 64))
		v59 = base.I32_wrap_i64(v58)
		if base.B2i32(base.Ui64(v36) < base.Ui64(int64(16384))) == int32(0) {
			v33 = v59
			v35 = v54
			v36 = v58
			goto L20
		} else {
			goto L26
		}
	L23:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v43 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v46 = v33 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v43+v35) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v43+v35) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v43+v35))) = uint8(v46)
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
		v54 = v50
		goto L22
	L24:
		;
		goto L25
	L25:
		;
		v52 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v52)
		v54 = v35
		goto L22
	L26:
		;
		goto L21
	L27:
		;
		v76 = v65
		goto L15
	L28:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v93 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v95 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v93+v89) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v93+v89) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v93+v89))) = uint8(v95)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v97 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v99 = v97 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v99
		if base.Ui64(v97) < base.Ui64(int64(32767)) {
			goto L12
		} else {
			goto L29
		}
	L29:
		;
		v106 = v99
		goto L13
	L30:
		;
		v120 = v116
		goto L32
	L31:
		;
		v120 = int32(33)
		goto L32
	L32:
		;
		if base.GuardedLinearMemory {
			if uint64(v114+v99) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v114+v99) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v114+v99))) = uint8(v120)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v122 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v124 = v122 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v124
		if base.Ui64(v122) < base.Ui64(int64(32767)) {
			goto L10
		} else {
			goto L33
		}
	L33:
		;
		v131 = v124
		goto L11
	L34:
		;
		v142 = int64(53)
		goto L36
	L35:
		;
		v142 = int64(56)
		goto L36
	L36:
		;
		v170 = v131
		v171 = int64(2) << (uint(v142) % 64)
		v173 = v142
		goto L9
	L37:
		;
		v155 = int64(53)
		goto L39
	L38:
		;
		v155 = int64(56)
		goto L39
	L39:
		;
		v156 = int64(2) << (uint(v155) % 64)
		if base.Ui64(int64(32766)) < base.Ui64(v148) {
			v170 = v150
			v171 = v156
			v173 = v155
			goto L9
		} else {
			goto L40
		}
	L40:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v159 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v161 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v159+v150) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v159+v150) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v159+v150))) = uint8(v161)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v163 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v165 = v163 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v165
		v181 = v165
		v182 = v156
		v184 = v155
		goto L8
	L41:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		if base.Ui64(v191) < base.Ui64(int64(32768)) {
			goto L44
		} else {
			goto L45
		}
	L42:
		;
		if base.Ui64(v210) < base.Ui64(int64(32768)) {
			goto L52
		} else {
			goto L53
		}
	L43:
		;
		v212 = int64(base.Ui64(v192) >> (uint(int64(7)) % 64))
		v213 = base.I32_wrap_i64(v212)
		if base.Ui64(int64(16383)) < base.Ui64(v192) {
			v191 = v210
			v192 = v212
			v195 = v213
			goto L41
		} else {
			goto L47
		}
	L44:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v199 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v202 = v195 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v199+v191) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v199+v191) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v199+v191))) = uint8(v202)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v204 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v206 = v204 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v206
		v210 = v206
		goto L43
	L45:
		;
		goto L46
	L46:
		;
		v208 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v208)
		v210 = v191
		goto L43
	L47:
		;
		if v213&int32(64) != 0 {
			v191 = v210
			v192 = v212
			v195 = v213
			goto L41
		} else {
			goto L48
		}
	L48:
		;
		goto L42
	L49:
		;
		v269 = int32(0)
		v272 = v269
		v274 = v266
		v275 = v267
		v278 = v269
		goto L63
	L50:
		;
		v264 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v264)
		v266 = v261
		v267 = v262
		goto L49
	L51:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v237 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v239 = int32(125)
		if base.GuardedLinearMemory {
			if uint64(v237+v225) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v237+v225) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v237+v225))) = uint8(v239)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v241 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v243 = v241 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v243
		if l2&int32(1) != 0 {
			goto L59
		} else {
			goto L60
		}
	L52:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v220 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v220+v210) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v220+v210) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v220+v210))) = uint8(v213)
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
		if base.Ui64(v223) < base.Ui64(int64(32767)) {
			goto L51
		} else {
			goto L55
		}
	L53:
		;
		v229 = v210
		goto L54
	L54:
		;
		if l2&int32(1) != 0 {
			goto L56
		} else {
			goto L57
		}
	L55:
		;
		v229 = v225
		goto L54
	L56:
		;
		v235 = int64(2044)
		goto L58
	L57:
		;
		v235 = int64(252)
		goto L58
	L58:
		;
		v261 = v229
		v262 = v235 << (uint(v184) % 64)
		goto L50
	L59:
		;
		v249 = int64(2044)
		goto L61
	L60:
		;
		v249 = int64(252)
		goto L61
	L61:
		;
		v250 = v249 << (uint(v184) % 64)
		if base.Ui64(int64(32766)) < base.Ui64(v241) {
			v261 = v243
			v262 = v250
			goto L50
		} else {
			goto L62
		}
	L62:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v253 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v255 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v253+v243) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v253+v243) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v253+v243))) = uint8(v255)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v257 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v259 = v257 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v259
		v266 = v259
		v267 = v250
		goto L49
	L63:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		v284 = v275 >> (uint(int64(7)) % 64)
		if v284 == int64(-1) {
			goto L65
		} else {
			goto L66
		}
	L64:
		;
		if base.Ui64(int64(32768)) <= base.Ui64(v310) {
			goto L77
		} else {
			goto L78
		}
	L65:
		;
		v287 = v272 & int32(255)
		goto L67
	L66:
		;
		v287 = int32(0)
		goto L67
	L67:
		;
		if v287 == int32(0) {
			goto L68
		} else {
			goto L69
		}
	L68:
		;
		if base.Ui64(v274) <= base.Ui64(int64(32767)) {
			goto L72
		} else {
			goto L73
		}
	L69:
		;
		v310 = v274
		v311 = v278
		goto L70
	L70:
		;
		goto L64
	L71:
		;
		v304 = base.I32_wrap_i64(v284)
		v306 = v304 & int32(64)
		if base.Ui64(int64(127)) < base.Ui64(v284) {
			v272 = v306
			v274 = v303
			v275 = v284
			v278 = v304
			goto L63
		} else {
			goto L75
		}
	L72:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v292 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v295 = v278 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v292+v274) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v292+v274) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v292+v274))) = uint8(v295)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v297 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v299 = v297 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v299
		v303 = v299
		goto L71
	L73:
		;
		goto L74
	L74:
		;
		v301 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v301)
		v303 = v274
		goto L71
	L75:
		;
		if v306 != 0 {
			v272 = v306
			v274 = v303
			v275 = v284
			v278 = v304
			goto L63
		} else {
			goto L76
		}
	L76:
		;
		v310 = v303
		v311 = v304
		goto L70
	L77:
		;
		v335 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v335)
		m.StepsLeft = __steps
		return
	L78:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v314 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v317 = v311 & int32(127)
		if base.GuardedLinearMemory {
			if uint64(v314+v310) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v314+v310) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v314+v310))) = uint8(v317)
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
			goto L77
		} else {
			goto L79
		}
	L79:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v325 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v327 = int32(84)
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
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v329 + int64(1)
		m.StepsLeft = __steps
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15889(m *base.Module, l0 int64, l1 int32, l2 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v7 int32
		_ = v7
		var v10 int64
		_ = v10
		var v13 int64
		_ = v13
		var v15 int32
		_ = v15
		var v17 int64
		_ = v17
		var v19 int64
		_ = v19
		var v21 int32
		_ = v21
		var v23 int64
		_ = v23
		var v30 int32
		_ = v30
		var v32 int64
		_ = v32
		var v33 int64
		_ = v33
		var v37 int64
		_ = v37
		var v40 int32
		_ = v40
		var v42 int64
		_ = v42
		var v44 int64
		_ = v44
		var v46 int32
		_ = v46
		var v48 int64
		_ = v48
		var v52 int64
		_ = v52
		var v53 int32
		_ = v53
		var v57 int32
		_ = v57
		var v59 int64
		_ = v59
		var v64 int64
		_ = v64
		var v67 int64
		_ = v67
		var v69 int64
		_ = v69
		var v74 int64
		_ = v74
		var v77 int32
		_ = v77
		var v82 int64
		_ = v82
		var v89 int64
		_ = v89
		var v91 int32
		_ = v91
		var v93 int64
		_ = v93
		var v95 int64
		_ = v95
		var v101 int32
		_ = v101
		var v103 int64
		_ = v103
		var v105 int32
		_ = v105
		var v107 int64
		_ = v107
		var v109 int64
		_ = v109
		var v113 int64
		_ = v113
		var v115 int32
		_ = v115
		var v117 int64
		_ = v117
		var v119 int64
		_ = v119
		var v123 int64
		_ = v123
		var v125 int32
		_ = v125
		var v127 int64
		_ = v127
		var v133 int64
		_ = v133
		var v135 int32
		_ = v135
		var v137 int64
		_ = v137
		var v139 int64
		_ = v139
		var v143 int64
		_ = v143
		var v145 int32
		_ = v145
		var v147 int64
		_ = v147
		var v149 int64
		_ = v149
		var v155 int32
		_ = v155
		var v157 int64
		_ = v157
		var v159 int32
		_ = v159
		var v161 int64
		_ = v161
		var v163 int64
		_ = v163
		var v167 int64
		_ = v167
		var v169 int32
		_ = v169
		var v171 int64
		_ = v171
		var v173 int64
		_ = v173
		var v177 int64
		_ = v177
		var v179 int32
		_ = v179
		var v181 int64
		_ = v181
		var v187 int32
		_ = v187
		var v191 int32
		_ = v191
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v7 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v7) < base.Ui32(l1) {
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
		v10 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v10) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v13 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v15 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v13+v10) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v13+v10) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v13+v10))) = uint8(v15)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v17 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v19 = v17 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v19
			v23 = v19
		} else {
			v21 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v21)
			v23 = v10
		}
		if base.Ui32(int32(128)) <= base.Ui32(l1) {
			if base.Ui64(int64(32767)) < base.Ui64(v23) {
				v74 = v23
				v77 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v77)
				v82 = v74
			} else {
				v30 = l1
				v32 = v23
				v33 = base.I64_extend_i32_u(l1)
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if base.Ui64(v32) <= base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v37 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v40 = v30 | int32(128)
						if base.GuardedLinearMemory {
							if uint64(v37+v32) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v37+v32) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v37+v32))) = uint8(v40)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v42 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v44 = v42 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v44
						v48 = v44
					} else {
						v46 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v46)
						v48 = v32
					}
					v52 = int64(base.Ui64(v33) >> (uint(int64(7)) % 64))
					v53 = base.I32_wrap_i64(v52)
					if base.B2i32(base.Ui64(v33) < base.Ui64(int64(16384))) == int32(0) {
						v30 = v53
						v32 = v48
						v33 = v52
						continue
					} else {
						break
					}
					break
				}
				v57 = v53
				v59 = v48
				if base.Ui64(int64(32767)) < base.Ui64(v59) {
					v74 = v59
					v77 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v77)
					v82 = v74
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v64+v59) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v64+v59) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v64+v59))) = uint8(v57)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v67 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v69 = v67 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v69
					v82 = v69
				}
			}
		} else {
			v57 = l1
			v59 = v23
			if base.Ui64(int64(32767)) < base.Ui64(v59) {
				v74 = v59
				v77 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v77)
				v82 = v74
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v64+v59) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v64+v59) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v64+v59))) = uint8(v57)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v67 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v69 = v67 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v69
				v82 = v69
			}
		}
		if l2&int32(1) != 0 {
			if base.Ui64(v82) <= base.Ui64(int64(32767)) {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v89 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v91 = int32(66)
				if base.GuardedLinearMemory {
					if uint64(v89+v82) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v89+v82) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v89+v82))) = uint8(v91)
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
				if base.Ui64(v93) < base.Ui64(int64(32767)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v103 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v105 = int32(1)
					if base.GuardedLinearMemory {
						if uint64(v103+v95) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v103+v95) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v103+v95))) = uint8(v105)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v107 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v109 = v107 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v109
					if base.Ui64(int64(32766)) < base.Ui64(v107) {
						v191 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v191)
						m.StepsLeft = __steps
						return
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v113 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v115 = int32(134)
						if base.GuardedLinearMemory {
							if uint64(v113+v109) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v113+v109) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v113+v109))) = uint8(v115)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v117 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v119 = v117 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v119
						if base.Ui64(int64(32766)) < base.Ui64(v117) {
							v191 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v191)
							m.StepsLeft = __steps
							return
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v123 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v125 = int32(80)
							if base.GuardedLinearMemory {
								if uint64(v123+v119) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v123+v119) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v123+v119))) = uint8(v125)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v127 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v127 + int64(1)
							m.StepsLeft = __steps
							return
						}
					}
				} else {
					v101 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v101)
					v191 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v191)
					m.StepsLeft = __steps
					return
				}
			} else {
				v101 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v101)
				v191 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v191)
				m.StepsLeft = __steps
				return
			}
		} else {
			if base.Ui64(int64(32767)) < base.Ui64(v82) {
				v155 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v155)
				v187 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v187)
				m.StepsLeft = __steps
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v133 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v135 = int32(167)
				if base.GuardedLinearMemory {
					if uint64(v133+v82) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v133+v82) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v133+v82))) = uint8(v135)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v137 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v139 = v137 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v139
				if base.Ui64(int64(32766)) < base.Ui64(v137) {
					v155 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v155)
					v187 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v187)
					m.StepsLeft = __steps
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v143 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v145 = int32(65)
					if base.GuardedLinearMemory {
						if uint64(v143+v139) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v143+v139) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v143+v139))) = uint8(v145)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v147 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v149 = v147 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v149
					if base.Ui64(v147) < base.Ui64(int64(32767)) {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v157 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v159 = int32(1)
						if base.GuardedLinearMemory {
							if uint64(v157+v149) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v157+v149) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v157+v149))) = uint8(v159)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v161 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v163 = v161 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v163
						if base.Ui64(int64(32766)) < base.Ui64(v161) {
							v187 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v187)
							m.StepsLeft = __steps
							return
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v167 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v169 = int32(116)
							if base.GuardedLinearMemory {
								if uint64(v167+v163) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v167+v163) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v167+v163))) = uint8(v169)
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
							if base.Ui64(int64(32766)) < base.Ui64(v171) {
								v187 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v187)
								m.StepsLeft = __steps
								return
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v177 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v179 = int32(69)
								if base.GuardedLinearMemory {
									if uint64(v177+v173) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v177+v173) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v177+v173))) = uint8(v179)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v181 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v181 + int64(1)
								m.StepsLeft = __steps
								return
							}
						}
					} else {
						v155 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v155)
						v187 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v187)
						m.StepsLeft = __steps
						return
					}
				}
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15901(m *base.Module, l0 int64) {
	{
		mBase := m.M
		_ = mBase
		var v5 int64
		_ = v5
		var v8 int64
		_ = v8
		var v10 int32
		_ = v10
		var v12 int64
		_ = v12
		var v14 int64
		_ = v14
		var v18 int64
		_ = v18
		var v20 int32
		_ = v20
		var v22 int64
		_ = v22
		var v24 int64
		_ = v24
		var v26 int64
		_ = v26
		var v28 int32
		_ = v28
		var v30 int64
		_ = v30
		var v32 int32
		_ = v32
		var v35 int64
		_ = v35
		var v37 int32
		_ = v37
		var v39 int64
		_ = v39
		var v41 int64
		_ = v41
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
		var v56 int64
		_ = v56
		var v58 int32
		_ = v58
		var v60 int64
		_ = v60
		var v62 int64
		_ = v62
		var v64 int64
		_ = v64
		var v66 int32
		_ = v66
		var v68 int64
		_ = v68
		var v70 int32
		_ = v70
		var v73 int64
		_ = v73
		var v75 int32
		_ = v75
		var v77 int64
		_ = v77
		var v79 int64
		_ = v79
		var v81 int64
		_ = v81
		var v84 int64
		_ = v84
		var v86 int32
		_ = v86
		var v88 int64
		_ = v88
		var v90 int64
		_ = v90
		var v94 int64
		_ = v94
		var v96 int32
		_ = v96
		var v98 int64
		_ = v98
		var v100 int64
		_ = v100
		var v103 int64
		_ = v103
		var v106 int64
		_ = v106
		var v108 int32
		_ = v108
		var v110 int64
		_ = v110
		var v112 int64
		_ = v112
		var v116 int64
		_ = v116
		var v118 int32
		_ = v118
		var v120 int64
		_ = v120
		var v122 int64
		_ = v122
		var v124 int32
		_ = v124
		var v126 int64
		_ = v126
		var v130 int64
		_ = v130
		var v132 int64
		_ = v132
		var v133 int32
		_ = v133
		var v135 int64
		_ = v135
		var v137 int64
		_ = v137
		var v138 int32
		_ = v138
		var v145 int64
		_ = v145
		var v147 int32
		_ = v147
		var v149 int64
		_ = v149
		var v151 int64
		_ = v151
		var v155 int64
		_ = v155
		var v157 int32
		_ = v157
		var v159 int64
		_ = v159
		var v161 int64
		_ = v161
		var v165 int32
		_ = v165
		var v167 int64
		_ = v167
		var v168 int64
		_ = v168
		var v172 int64
		_ = v172
		var v174 int32
		_ = v174
		var v176 int64
		_ = v176
		var v178 int64
		_ = v178
		var v180 int32
		_ = v180
		var v182 int64
		_ = v182
		var v183 int64
		_ = v183
		var v186 int64
		_ = v186
		var v188 int32
		_ = v188
		var v190 int64
		_ = v190
		var v192 int64
		_ = v192
		var v194 int32
		_ = v194
		var v196 int64
		_ = v196
		var v197 int64
		_ = v197
		var v200 int64
		_ = v200
		var v202 int32
		_ = v202
		var v204 int64
		_ = v204
		var v206 int64
		_ = v206
		var v210 int64
		_ = v210
		var v212 int32
		_ = v212
		var v214 int64
		_ = v214
		var v216 int64
		_ = v216
		var v220 int64
		_ = v220
		var v222 int32
		_ = v222
		var v224 int64
		_ = v224
		var v226 int64
		_ = v226
		var v230 int64
		_ = v230
		var v232 int32
		_ = v232
		var v234 int64
		_ = v234
		var v240 int32
		_ = v240
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v5 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v5) {
			v26 = v5
			v28 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v28)
			v30 = v26
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v8 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v10 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v8+v5) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v8+v5) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v8+v5))) = uint8(v10)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v12 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v14 = v12 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v14
			if base.Ui64(int64(32766)) < base.Ui64(v12) {
				v26 = v14
				v28 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v28)
				v30 = v26
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v18 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v20 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v18+v14) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v18+v14) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v18+v14))) = uint8(v20)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v22 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v24 = v22 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v24
				v30 = v24
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
				goto trapMem
			}
		}
		v32 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
		if v32 != 0 {
			if base.Ui64(int64(32767)) < base.Ui64(v30) {
				v64 = v30
				v66 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v66)
				v68 = v64
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v35 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v37 = int32(167)
				if base.GuardedLinearMemory {
					if uint64(v35+v30) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v35+v30) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v35+v30))) = uint8(v37)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v39 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v41 = v39 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v41
				v43 = v41
				if base.Ui64(int64(32767)) < base.Ui64(v43) {
					v64 = v43
					v66 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v66)
					v68 = v64
				} else {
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
					if base.Ui64(int64(32766)) < base.Ui64(v50) {
						v64 = v52
						v66 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v66)
						v68 = v64
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v56 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v58 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v56+v52) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v56+v52) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v56+v52))) = uint8(v58)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v60 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v62 = v60 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v62
						v68 = v62
					}
				}
			}
		} else {
			v43 = v30
			if base.Ui64(int64(32767)) < base.Ui64(v43) {
				v64 = v43
				v66 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v66)
				v68 = v64
			} else {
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
				if base.Ui64(int64(32766)) < base.Ui64(v50) {
					v64 = v52
					v66 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v66)
					v68 = v64
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v56 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v58 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v56+v52) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v56+v52) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v56+v52))) = uint8(v58)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v60 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v62 = v60 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v62
					v68 = v62
				}
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
				goto trapMem
			}
		}
		v70 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
		if v70 != 0 {
			if base.Ui64(int64(32767)) < base.Ui64(v68) {
				v124 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v124)
				v126 = v68
				v130 = v126
				v132 = l0 + int64(136)
				v133 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v132) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v132))) = uint8(v133)
				v135 = v130
				v137 = v132
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v73 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v75 = int32(167)
				if base.GuardedLinearMemory {
					if uint64(v73+v68) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v73+v68) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v73+v68))) = uint8(v75)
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
				v81 = v79
				if base.Ui64(int64(32767)) < base.Ui64(v81) {
					v126 = v81
					v130 = v126
					v132 = l0 + int64(136)
					v133 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v132) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v132))) = uint8(v133)
					v135 = v130
					v137 = v132
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v84 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v86 = int32(40)
					if base.GuardedLinearMemory {
						if uint64(v84+v81) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v84+v81) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v84+v81))) = uint8(v86)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v88 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v90 = v88 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v90
					if base.Ui64(int64(32767)) <= base.Ui64(v88) {
						v126 = v90
						v130 = v126
						v132 = l0 + int64(136)
						v133 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v132) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v132))) = uint8(v133)
						v135 = v130
						v137 = v132
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v94 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v96 = int32(2)
						if base.GuardedLinearMemory {
							if uint64(v94+v90) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v94+v90) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v94+v90))) = uint8(v96)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v98 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v100 = v98 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v100
						v103 = l0 + int64(136)
						if base.Ui64(int64(32767)) <= base.Ui64(v98) {
							v130 = v100
							v132 = v103
							v133 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v132) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v132))) = uint8(v133)
							v135 = v130
							v137 = v132
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v106 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v108 = int32(144)
							if base.GuardedLinearMemory {
								if uint64(v106+v100) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v106+v100) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v106+v100))) = uint8(v108)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v110 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v112 = v110 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v112
							if base.Ui64(int64(32767)) <= base.Ui64(v110) {
								v130 = v112
								v132 = v103
								v133 = int32(0)
								if base.GuardedLinearMemory {
									if uint64(v132) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v132))) = uint8(v133)
								v135 = v130
								v137 = v132
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v116 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v118 = int32(2)
								if base.GuardedLinearMemory {
									if uint64(v116+v112) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v116+v112) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v116+v112))) = uint8(v118)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v120 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v122 = v120 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v122
								v135 = v122
								v137 = v103
							}
						}
					}
				}
			}
		} else {
			v81 = v68
			if base.Ui64(int64(32767)) < base.Ui64(v81) {
				v126 = v81
				v130 = v126
				v132 = l0 + int64(136)
				v133 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v132) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v132))) = uint8(v133)
				v135 = v130
				v137 = v132
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v84 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v86 = int32(40)
				if base.GuardedLinearMemory {
					if uint64(v84+v81) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v84+v81) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v84+v81))) = uint8(v86)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v88 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v90 = v88 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v90
				if base.Ui64(int64(32767)) <= base.Ui64(v88) {
					v126 = v90
					v130 = v126
					v132 = l0 + int64(136)
					v133 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v132) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v132))) = uint8(v133)
					v135 = v130
					v137 = v132
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v94 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v96 = int32(2)
					if base.GuardedLinearMemory {
						if uint64(v94+v90) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v94+v90) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v94+v90))) = uint8(v96)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v98 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v100 = v98 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v100
					v103 = l0 + int64(136)
					if base.Ui64(int64(32767)) <= base.Ui64(v98) {
						v130 = v100
						v132 = v103
						v133 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v132) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v132))) = uint8(v133)
						v135 = v130
						v137 = v132
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v106 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v108 = int32(144)
						if base.GuardedLinearMemory {
							if uint64(v106+v100) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v106+v100) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v106+v100))) = uint8(v108)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v110 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v112 = v110 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v112
						if base.Ui64(int64(32767)) <= base.Ui64(v110) {
							v130 = v112
							v132 = v103
							v133 = int32(0)
							if base.GuardedLinearMemory {
								if uint64(v132) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v132))) = uint8(v133)
							v135 = v130
							v137 = v132
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v116 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v118 = int32(2)
							if base.GuardedLinearMemory {
								if uint64(v116+v112) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v116+v112) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v116+v112))) = uint8(v118)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v120 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v122 = v120 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v122
							v135 = v122
							v137 = v103
						}
					}
				}
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v138 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v138) < base.Ui32(int32(14)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = int32(14)
		} else {
		}
		if base.Ui64(int64(32767)) < base.Ui64(v135) {
			v165 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v165)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v167 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v168 = v167
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v145 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v147 = int32(32)
			if base.GuardedLinearMemory {
				if uint64(v145+v135) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v145+v135) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v145+v135))) = uint8(v147)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v149 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v151 = v149 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v151
			if base.Ui64(int64(32766)) < base.Ui64(v149) {
				v165 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v165)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v167 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v168 = v167
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v155 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v157 = int32(14)
				if base.GuardedLinearMemory {
					if uint64(v155+v151) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v155+v151) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v155+v151))) = uint8(v157)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v159 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v161 = v159 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v161
				v168 = v161
			}
		}
		if base.Ui64(v168) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v172 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v174 = int32(167)
			if base.GuardedLinearMemory {
				if uint64(v172+v168) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v172+v168) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v172+v168))) = uint8(v174)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v176 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v178 = v176 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v178
			v183 = v178
		} else {
			v180 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v180)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v182 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v183 = v182
		}
		if base.Ui64(v183) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v186 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v188 = int32(114)
			if base.GuardedLinearMemory {
				if uint64(v186+v183) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v186+v183) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v186+v183))) = uint8(v188)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v190 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v192 = v190 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v192
			v197 = v192
		} else {
			v194 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v194)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v196 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v197 = v196
		}
		if base.Ui64(int64(32767)) < base.Ui64(v197) {
			v240 = int32(0)
			if base.GuardedLinearMemory {
				if uint64(v137) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v240)
			return
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v200 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v202 = int32(54)
			if base.GuardedLinearMemory {
				if uint64(v200+v197) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v200+v197) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v200+v197))) = uint8(v202)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v204 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v206 = v204 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v206
			if base.Ui64(int64(32766)) < base.Ui64(v204) {
				v240 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v137) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v240)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v210 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v212 = int32(2)
				if base.GuardedLinearMemory {
					if uint64(v210+v206) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v210+v206) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v210+v206))) = uint8(v212)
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
				if base.Ui64(int64(32767)) <= base.Ui64(v214) {
					v240 = int32(0)
					if base.GuardedLinearMemory {
						if uint64(v137) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v240)
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v220 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v222 = int32(144)
					if base.GuardedLinearMemory {
						if uint64(v220+v216) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v220+v216) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v220+v216))) = uint8(v222)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v224 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v226 = v224 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v226
					if base.Ui64(int64(32767)) <= base.Ui64(v224) {
						v240 = int32(0)
						if base.GuardedLinearMemory {
							if uint64(v137) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v137) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v137))) = uint8(v240)
						return
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v230 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v232 = int32(2)
						if base.GuardedLinearMemory {
							if uint64(v230+v226) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v230+v226) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v230+v226))) = uint8(v232)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v234 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v234 + int64(1)
						return
					}
				}
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15913(m *base.Module, l0 int64, l1 int32, l2 int32) {
	{
		__steps := m.StepsLeft
		_ = __steps
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		mBase := m.M
		_ = mBase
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
		var v25 int32
		_ = v25
		var v38 int32
		_ = v38
		var v40 int64
		_ = v40
		var v42 int64
		_ = v42
		var v47 int64
		_ = v47
		var v50 int32
		_ = v50
		var v52 int64
		_ = v52
		var v54 int64
		_ = v54
		var v56 int32
		_ = v56
		var v58 int64
		_ = v58
		var v60 int64
		_ = v60
		var v61 int32
		_ = v61
		var v67 int32
		_ = v67
		var v71 int64
		_ = v71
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
		var v90 int32
		_ = v90
		var v95 int32
		_ = v95
		var v96 int32
		_ = v96
		var v102 int64
		_ = v102
		var v105 int64
		_ = v105
		var v107 int32
		_ = v107
		var v109 int64
		_ = v109
		var v111 int64
		_ = v111
		var v115 int64
		_ = v115
		var v117 int32
		_ = v117
		var v119 int64
		_ = v119
		var v121 int64
		_ = v121
		var v125 int64
		_ = v125
		var v127 int32
		_ = v127
		var v129 int64
		_ = v129
		var v131 int64
		_ = v131
		var v135 int64
		_ = v135
		var v137 int32
		_ = v137
		var v139 int64
		_ = v139
		var v141 int64
		_ = v141
		var v143 int64
		_ = v143
		var v147 int64
		_ = v147
		var v149 int32
		_ = v149
		var v151 int64
		_ = v151
		var v153 int64
		_ = v153
		var v157 int64
		_ = v157
		var v159 int32
		_ = v159
		var v161 int64
		_ = v161
		var v163 int64
		_ = v163
		var v167 int64
		_ = v167
		var v169 int32
		_ = v169
		var v171 int64
		_ = v171
		var v173 int64
		_ = v173
		var v177 int64
		_ = v177
		var v179 int32
		_ = v179
		var v181 int64
		_ = v181
		var v183 int64
		_ = v183
		var v187 int64
		_ = v187
		var v189 int32
		_ = v189
		var v191 int64
		_ = v191
		var v193 int64
		_ = v193
		var v197 int64
		_ = v197
		var v199 int32
		_ = v199
		var v201 int64
		_ = v201
		var v203 int64
		_ = v203
		var v207 int64
		_ = v207
		var v209 int32
		_ = v209
		var v211 int64
		_ = v211
		var v213 int64
		_ = v213
		var v217 int64
		_ = v217
		var v219 int32
		_ = v219
		var v221 int64
		_ = v221
		var v227 int32
		_ = v227
		var v231 int32
		_ = v231
		var v235 int32
		_ = v235
		var v239 int32
		_ = v239
		var v243 int32
		_ = v243
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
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
			v14 = int32(66)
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
		v25 = int32(0)
		if base.B2i32(l1&int32(64) == v25)&base.B2i32(base.Ui32(l1&int32(65535)) <= base.Ui32(int32(127))) == v25 {
			v38 = l1
			v40 = base.I64_extend_i32_u(l1) & int64(65535)
			v42 = v22
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				if base.Ui64(v42) < base.Ui64(int64(32768)) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v47 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v50 = v38 | int32(128)
					if base.GuardedLinearMemory {
						if uint64(v47+v42) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v47+v42) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v47+v42))) = uint8(v50)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v52 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v54 = v52 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v54
					v58 = v54
				} else {
					v56 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v56)
					v58 = v42
				}
				v60 = int64(base.Ui64(v40) >> (uint(int64(7)) % 64))
				v61 = base.I32_wrap_i64(v60)
				if base.Ui64(int64(16383)) < base.Ui64(v40) {
					v38 = v61
					v40 = v60
					v42 = v58
					continue
				} else {
				}
				if v61&int32(64) != 0 {
					v38 = v61
					v40 = v60
					v42 = v58
					continue
				} else {
					break
				}
				break
			}
			v67 = v61
			v71 = v58
		} else {
			v67 = l1
			v71 = v22
		}
		if base.Ui64(v71) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v76 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v79 = v67 & int32(127)
			if base.GuardedLinearMemory {
				if uint64(v76+v71) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v76+v71) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v76+v71))) = uint8(v79)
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
			v87 = v71
		}
		if l2&int32(1) != 0 {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			v90 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
			if base.Ui32(int32(12)) <= base.Ui32(v90) {
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = int32(12)
			}
			if base.Ui64(int64(32767)) < base.Ui64(v87) {
				v227 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v227)
				v231 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
				v235 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
				v239 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
				v243 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
				m.StepsLeft = __steps
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v125 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v127 = int32(32)
				if base.GuardedLinearMemory {
					if uint64(v125+v87) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v125+v87) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v125+v87))) = uint8(v127)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v129 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v131 = v129 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v131
				if base.Ui64(int64(32766)) < base.Ui64(v129) {
					v227 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v227)
					v231 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
					v235 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
					v239 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
					v243 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
					m.StepsLeft = __steps
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v135 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v137 = int32(12)
					if base.GuardedLinearMemory {
						if uint64(v135+v131) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v135+v131) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v135+v131))) = uint8(v137)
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
					v143 = v141
					if base.Ui64(int64(32768)) <= base.Ui64(v143) {
						v231 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
						v235 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
						v239 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
						v243 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
						m.StepsLeft = __steps
						return
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v147 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v149 = int32(66)
						if base.GuardedLinearMemory {
							if uint64(v147+v143) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v147+v143) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v147+v143))) = uint8(v149)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v153 = v151 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v153
						if base.Ui64(int64(32767)) <= base.Ui64(v151) {
							v231 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
							v235 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
							v239 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
							v243 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
							m.StepsLeft = __steps
							return
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v157 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v159 = int32(28)
							if base.GuardedLinearMemory {
								if uint64(v157+v153) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v157+v153) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v157+v153))) = uint8(v159)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v161 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v163 = v161 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v163
							if base.Ui64(int64(32766)) < base.Ui64(v161) {
								v235 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
								v239 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
								v243 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
								m.StepsLeft = __steps
								return
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v167 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v169 = int32(136)
								if base.GuardedLinearMemory {
									if uint64(v167+v163) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v167+v163) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v167+v163))) = uint8(v169)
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
								if base.Ui64(int64(32767)) <= base.Ui64(v171) {
									v235 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
									v239 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
									v243 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
									m.StepsLeft = __steps
									return
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v177 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v179 = int32(136)
									if base.GuardedLinearMemory {
										if uint64(v177+v173) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v177+v173) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v177+v173))) = uint8(v179)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v181 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v183 = v181 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v183
									if base.Ui64(int64(32766)) < base.Ui64(v181) {
										v239 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
										v243 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
										m.StepsLeft = __steps
										return
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v187 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v189 = int32(167)
										if base.GuardedLinearMemory {
											if uint64(v187+v183) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v187+v183) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v187+v183))) = uint8(v189)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v191 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v193 = v191 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v193
										if base.Ui64(int64(32767)) <= base.Ui64(v191) {
											v239 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
											v243 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
											m.StepsLeft = __steps
											return
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v197 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v199 = int32(65)
											if base.GuardedLinearMemory {
												if uint64(v197+v193) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v197+v193) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v197+v193))) = uint8(v199)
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
											if base.Ui64(int64(32766)) < base.Ui64(v201) {
												v243 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
												m.StepsLeft = __steps
												return
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v207 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v209 = int32(1)
												if base.GuardedLinearMemory {
													if uint64(v207+v203) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v207+v203) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v207+v203))) = uint8(v209)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v211 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												v213 = v211 + int64(1)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v213
												if base.Ui64(int64(32766)) < base.Ui64(v211) {
													v243 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
													m.StepsLeft = __steps
													return
												} else {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v217 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v219 = int32(113)
													if base.GuardedLinearMemory {
														if uint64(v217+v213) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v217+v213) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v217+v213))) = uint8(v219)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v221 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v221 + int64(1)
													m.StepsLeft = __steps
													return
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 100 || uint64(l0) > memSize-100 {
					goto trapMem
				}
			}
			v95 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+99)))
			if v95 != 0 {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
						goto trapMem
					}
				}
				v96 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
				if base.Ui32(int32(12)) <= base.Ui32(v96) {
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = int32(12)
				}
				if base.Ui64(int64(32767)) < base.Ui64(v87) {
					v227 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v227)
					v231 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
					v235 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
					v239 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
					v243 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
					m.StepsLeft = __steps
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v105 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v107 = int32(32)
					if base.GuardedLinearMemory {
						if uint64(v105+v87) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v105+v87) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v105+v87))) = uint8(v107)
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
					if base.Ui64(int64(32766)) < base.Ui64(v109) {
						v227 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v227)
						v231 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
						v235 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
						v239 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
						v243 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
						m.StepsLeft = __steps
						return
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v115 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v117 = int32(12)
						if base.GuardedLinearMemory {
							if uint64(v115+v111) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v115+v111) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v115+v111))) = uint8(v117)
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
						v143 = v121
						if base.Ui64(int64(32768)) <= base.Ui64(v143) {
							v231 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
							v235 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
							v239 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
							v243 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
							m.StepsLeft = __steps
							return
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v147 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v149 = int32(66)
							if base.GuardedLinearMemory {
								if uint64(v147+v143) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v147+v143) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v147+v143))) = uint8(v149)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
							v153 = v151 + int64(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v153
							if base.Ui64(int64(32767)) <= base.Ui64(v151) {
								v231 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
								v235 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
								v239 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
								v243 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
								m.StepsLeft = __steps
								return
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v157 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v159 = int32(28)
								if base.GuardedLinearMemory {
									if uint64(v157+v153) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v157+v153) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v157+v153))) = uint8(v159)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v161 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v163 = v161 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v163
								if base.Ui64(int64(32766)) < base.Ui64(v161) {
									v235 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
									v239 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
									v243 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
									m.StepsLeft = __steps
									return
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v167 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v169 = int32(136)
									if base.GuardedLinearMemory {
										if uint64(v167+v163) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v167+v163) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v167+v163))) = uint8(v169)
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
									if base.Ui64(int64(32767)) <= base.Ui64(v171) {
										v235 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
										v239 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
										v243 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
										m.StepsLeft = __steps
										return
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v177 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v179 = int32(136)
										if base.GuardedLinearMemory {
											if uint64(v177+v173) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v177+v173) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v177+v173))) = uint8(v179)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										v181 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
										v183 = v181 + int64(1)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
												goto trapMem
											}
										}
										*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v183
										if base.Ui64(int64(32766)) < base.Ui64(v181) {
											v239 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
											v243 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
											m.StepsLeft = __steps
											return
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v187 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v189 = int32(167)
											if base.GuardedLinearMemory {
												if uint64(v187+v183) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v187+v183) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v187+v183))) = uint8(v189)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v191 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v193 = v191 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v193
											if base.Ui64(int64(32767)) <= base.Ui64(v191) {
												v239 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
												v243 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
												m.StepsLeft = __steps
												return
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v197 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v199 = int32(65)
												if base.GuardedLinearMemory {
													if uint64(v197+v193) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v197+v193) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v197+v193))) = uint8(v199)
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
												if base.Ui64(int64(32766)) < base.Ui64(v201) {
													v243 = int32(0)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
													m.StepsLeft = __steps
													return
												} else {
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
															goto trapMem
														}
													}
													v207 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
													v209 = int32(1)
													if base.GuardedLinearMemory {
														if uint64(v207+v203) >= m.MaxMem {
															goto trapMem
														}
													} else {
														if memSize := m.MemSize.Load(); memSize < 1 || uint64(v207+v203) > memSize-1 {
															goto trapMem
														}
													}
													*(*uint8)(unsafe.Add(mBase, uint64(v207+v203))) = uint8(v209)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													v211 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
													v213 = v211 + int64(1)
													if !base.GuardedLinearMemory {
														if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
															goto trapMem
														}
													}
													*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v213
													if base.Ui64(int64(32766)) < base.Ui64(v211) {
														v243 = int32(0)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
														m.StepsLeft = __steps
														return
													} else {
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
																goto trapMem
															}
														}
														v217 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
														v219 = int32(113)
														if base.GuardedLinearMemory {
															if uint64(v217+v213) >= m.MaxMem {
																goto trapMem
															}
														} else {
															if memSize := m.MemSize.Load(); memSize < 1 || uint64(v217+v213) > memSize-1 {
																goto trapMem
															}
														}
														*(*uint8)(unsafe.Add(mBase, uint64(v217+v213))) = uint8(v219)
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														v221 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
														if !base.GuardedLinearMemory {
															if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
																goto trapMem
															}
														}
														*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v221 + int64(1)
														m.StepsLeft = __steps
														return
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				m.StepsLeft = __steps - 1
				Fn15811(m, l0)
				mBase = m.M
				__steps = m.StepsLeft
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v102 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v143 = v102
				if base.Ui64(int64(32768)) <= base.Ui64(v143) {
					v231 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
					v235 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
					v239 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
					v243 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
					m.StepsLeft = __steps
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v147 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					v149 = int32(66)
					if base.GuardedLinearMemory {
						if uint64(v147+v143) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v147+v143) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v147+v143))) = uint8(v149)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v151 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v153 = v151 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v153
					if base.Ui64(int64(32767)) <= base.Ui64(v151) {
						v231 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v231)
						v235 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
						v239 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
						v243 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
						m.StepsLeft = __steps
						return
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v157 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						v159 = int32(28)
						if base.GuardedLinearMemory {
							if uint64(v157+v153) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v157+v153) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v157+v153))) = uint8(v159)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v161 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v163 = v161 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v163
						if base.Ui64(int64(32766)) < base.Ui64(v161) {
							v235 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
							v239 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
							v243 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
							m.StepsLeft = __steps
							return
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
									goto trapMem
								}
							}
							v167 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
							v169 = int32(136)
							if base.GuardedLinearMemory {
								if uint64(v167+v163) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 1 || uint64(v167+v163) > memSize-1 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v167+v163))) = uint8(v169)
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
							if base.Ui64(int64(32767)) <= base.Ui64(v171) {
								v235 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v235)
								v239 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
								v243 = int32(0)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
								m.StepsLeft = __steps
								return
							} else {
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
										goto trapMem
									}
								}
								v177 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
								v179 = int32(136)
								if base.GuardedLinearMemory {
									if uint64(v177+v173) >= m.MaxMem {
										goto trapMem
									}
								} else {
									if memSize := m.MemSize.Load(); memSize < 1 || uint64(v177+v173) > memSize-1 {
										goto trapMem
									}
								}
								*(*uint8)(unsafe.Add(mBase, uint64(v177+v173))) = uint8(v179)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								v181 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
								v183 = v181 + int64(1)
								if !base.GuardedLinearMemory {
									if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
										goto trapMem
									}
								}
								*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v183
								if base.Ui64(int64(32766)) < base.Ui64(v181) {
									v239 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
									v243 = int32(0)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
									m.StepsLeft = __steps
									return
								} else {
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
											goto trapMem
										}
									}
									v187 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
									v189 = int32(167)
									if base.GuardedLinearMemory {
										if uint64(v187+v183) >= m.MaxMem {
											goto trapMem
										}
									} else {
										if memSize := m.MemSize.Load(); memSize < 1 || uint64(v187+v183) > memSize-1 {
											goto trapMem
										}
									}
									*(*uint8)(unsafe.Add(mBase, uint64(v187+v183))) = uint8(v189)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									v191 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
									v193 = v191 + int64(1)
									if !base.GuardedLinearMemory {
										if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
											goto trapMem
										}
									}
									*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v193
									if base.Ui64(int64(32767)) <= base.Ui64(v191) {
										v239 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v239)
										v243 = int32(0)
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
										m.StepsLeft = __steps
										return
									} else {
										if !base.GuardedLinearMemory {
											if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
												goto trapMem
											}
										}
										v197 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
										v199 = int32(65)
										if base.GuardedLinearMemory {
											if uint64(v197+v193) >= m.MaxMem {
												goto trapMem
											}
										} else {
											if memSize := m.MemSize.Load(); memSize < 1 || uint64(v197+v193) > memSize-1 {
												goto trapMem
											}
										}
										*(*uint8)(unsafe.Add(mBase, uint64(v197+v193))) = uint8(v199)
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
										if base.Ui64(int64(32766)) < base.Ui64(v201) {
											v243 = int32(0)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
											m.StepsLeft = __steps
											return
										} else {
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
													goto trapMem
												}
											}
											v207 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
											v209 = int32(1)
											if base.GuardedLinearMemory {
												if uint64(v207+v203) >= m.MaxMem {
													goto trapMem
												}
											} else {
												if memSize := m.MemSize.Load(); memSize < 1 || uint64(v207+v203) > memSize-1 {
													goto trapMem
												}
											}
											*(*uint8)(unsafe.Add(mBase, uint64(v207+v203))) = uint8(v209)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											v211 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
											v213 = v211 + int64(1)
											if !base.GuardedLinearMemory {
												if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
													goto trapMem
												}
											}
											*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v213
											if base.Ui64(int64(32766)) < base.Ui64(v211) {
												v243 = int32(0)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v243)
												m.StepsLeft = __steps
												return
											} else {
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
														goto trapMem
													}
												}
												v217 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
												v219 = int32(113)
												if base.GuardedLinearMemory {
													if uint64(v217+v213) >= m.MaxMem {
														goto trapMem
													}
												} else {
													if memSize := m.MemSize.Load(); memSize < 1 || uint64(v217+v213) > memSize-1 {
														goto trapMem
													}
												}
												*(*uint8)(unsafe.Add(mBase, uint64(v217+v213))) = uint8(v219)
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												v221 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
												if !base.GuardedLinearMemory {
													if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
														goto trapMem
													}
												}
												*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v221 + int64(1)
												m.StepsLeft = __steps
												return
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15914(m *base.Module, l0 int64, l1 int32, l2 int64) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v13 int32
		_ = v13
		var v17 int32
		_ = v17
		var v27 int32
		_ = v27
		var v28 int32
		_ = v28
		var v33 int32
		_ = v33
		var v36 int64
		_ = v36
		var v39 int64
		_ = v39
		var v41 int32
		_ = v41
		var v43 int64
		_ = v43
		var v45 int64
		_ = v45
		var v49 int64
		_ = v49
		var v51 int32
		_ = v51
		var v53 int64
		_ = v53
		var v59 int32
		_ = v59
		var v76 int32
		_ = v76
		var v77 int32
		_ = v77
		var v80 int64
		_ = v80
		var v83 int64
		_ = v83
		var v85 int32
		_ = v85
		var v87 int64
		_ = v87
		var v89 int64
		_ = v89
		var v91 int32
		_ = v91
		var v93 int64
		_ = v93
		var v101 int64
		_ = v101
		var v102 int64
		_ = v102
		var v103 int32
		_ = v103
		var v106 int64
		_ = v106
		var v109 int32
		_ = v109
		var v111 int64
		_ = v111
		var v113 int64
		_ = v113
		var v115 int32
		_ = v115
		var v117 int64
		_ = v117
		var v121 int64
		_ = v121
		var v122 int32
		_ = v122
		var v127 int64
		_ = v127
		var v129 int32
		_ = v129
		var v132 int64
		_ = v132
		var v135 int64
		_ = v135
		var v144 int32
		_ = v144
		var v146 int64
		_ = v146
		var v149 int64
		_ = v149
		var v151 int32
		_ = v151
		var v153 int64
		_ = v153
		var v155 int64
		_ = v155
		var v161 int32
		_ = v161
		var v163 int64
		_ = v163
		var v166 int64
		_ = v166
		var v168 int64
		_ = v168
		var v172 int64
		_ = v172
		var v174 int32
		_ = v174
		var v176 int64
		_ = v176
		var v178 int64
		_ = v178
		var v182 int64
		_ = v182
		var v184 int32
		_ = v184
		var v186 int64
		_ = v186
		var v188 int64
		_ = v188
		var v192 int64
		_ = v192
		var v195 int32
		_ = v195
		var v197 int64
		_ = v197
		var v203 int32
		_ = v203
		var v212 int64
		_ = v212
		var v215 int64
		_ = v215
		var v217 int32
		_ = v217
		var v219 int64
		_ = v219
		var v221 int64
		_ = v221
		var v223 int64
		_ = v223
		var v226 int64
		_ = v226
		var v228 int32
		_ = v228
		var v230 int64
		_ = v230
		var v232 int64
		_ = v232
		var v234 int32
		_ = v234
		var v236 int64
		_ = v236
		var v237 int32
		_ = v237
		var v239 int32
		_ = v239
		var v246 int32
		_ = v246
		var v247 int64
		_ = v247
		var v248 int64
		_ = v248
		var v249 int32
		_ = v249
		var v254 int64
		_ = v254
		var v257 int32
		_ = v257
		var v260 int64
		_ = v260
		var v263 int32
		_ = v263
		var v265 int64
		_ = v265
		var v267 int64
		_ = v267
		var v269 int32
		_ = v269
		var v271 int64
		_ = v271
		var v272 int32
		_ = v272
		var v274 int32
		_ = v274
		var v277 int32
		_ = v277
		var v279 int64
		_ = v279
		var v280 int32
		_ = v280
		var v282 int32
		_ = v282
		var v289 int32
		_ = v289
		var v290 int64
		_ = v290
		var v291 int64
		_ = v291
		var v292 int32
		_ = v292
		var v297 int64
		_ = v297
		var v300 int32
		_ = v300
		var v303 int64
		_ = v303
		var v306 int32
		_ = v306
		var v308 int64
		_ = v308
		var v310 int64
		_ = v310
		var v312 int32
		_ = v312
		var v314 int64
		_ = v314
		var v315 int32
		_ = v315
		var v317 int32
		_ = v317
		var v323 int64
		_ = v323
		var v324 int32
		_ = v324
		var v327 int64
		_ = v327
		var v330 int32
		_ = v330
		var v332 int64
		_ = v332
		var v334 int64
		_ = v334
		var v338 int64
		_ = v338
		var v340 int32
		_ = v340
		var v342 int64
		_ = v342
		var v348 int32
		_ = v348
		var v353 int64
		_ = v353
		var v354 int32
		_ = v354
		var v357 int64
		_ = v357
		var v360 int32
		_ = v360
		var v362 int64
		_ = v362
		var v366 int32
		_ = v366
		var v373 int32
		_ = v373
		var v378 int64
		_ = v378
		var v381 int64
		_ = v381
		var v383 int32
		_ = v383
		var v385 int64
		_ = v385
		var v387 int64
		_ = v387
		var v391 int64
		_ = v391
		var v393 int32
		_ = v393
		var v395 int64
		_ = v395
		var v401 int32
		_ = v401
		if l1&int32(255) != int32(32) {
			goto L5
		} else {
			goto L6
		}
	L1:
		;
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v373 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v373) < base.Ui32(int32(6)) {
			goto L94
		} else {
			goto L95
		}
	L2:
		;
		if base.Ui64(v353) <= base.Ui64(int64(32767)) {
			goto L91
		} else {
			goto L92
		}
	L3:
		;
		v280 = base.I32_wrap_i64(l2)
		v282 = v280 & int32(64)
		if base.B2i32(v282 == int32(0))&base.B2i32(base.Ui64(l2) <= base.Ui64(int64(127))) != 0 {
			v323 = v279
			v324 = v280
			goto L74
		} else {
			goto L75
		}
	L4:
		;
		v277 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v277)
		v279 = v212
		goto L3
	L5:
		;
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 141 || uint64(l0) > memSize-141 {
				goto trapMem
			}
		}
		v13 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+140)))
		if v13 == int32(0) {
			goto L10
		} else {
			goto L11
		}
	L6:
		;
		goto L7
	L7:
		;
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v223 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v223) <= base.Ui64(int64(32767)) {
			goto L58
		} else {
			goto L59
		}
	L8:
		;
		if l2 == int64(0) {
			goto L1
		} else {
			goto L55
		}
	L9:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v146 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v146) <= base.Ui64(int64(32767)) {
			goto L48
		} else {
			goto L49
		}
	L10:
		;
		v33 = l1 & int32(255)
		if v33 == int32(32) {
			goto L14
		} else {
			goto L15
		}
	L11:
		;
		v17 = l1 - int32(36)
		if base.Ui32(int32(63)) < base.Ui32(v17&int32(255)) {
			goto L10
		} else {
			goto L12
		}
	L12:
		;
		v27 = int32(base.Ui32(v17&int32(254))>>(uint(int32(1))%32)) + int32(79)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v28 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v27) <= base.Ui32(v28) {
			goto L9
		} else {
			goto L13
		}
	L13:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v27
		goto L9
	L14:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v36 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v36) {
			goto L17
		} else {
			goto L18
		}
	L15:
		;
		goto L16
	L16:
		;
		if base.Ui32(v33) <= base.Ui32(int32(31)) {
			goto L21
		} else {
			goto L22
		}
	L17:
		;
		v59 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v59)
		goto L8
	L18:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v39 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v41 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v39+v36) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v39+v36) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v39+v36))) = uint8(v41)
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
		if base.Ui64(int64(32766)) < base.Ui64(v43) {
			goto L17
		} else {
			goto L19
		}
	L19:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v49 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v51 = int32(0)
		if base.GuardedLinearMemory {
			if uint64(v49+v45) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v49+v45) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v49+v45))) = uint8(v51)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v53 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v53 + int64(1)
		goto L8
	L20:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v77 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v77) < base.Ui32(v76) {
			goto L26
		} else {
			goto L27
		}
	L21:
		;
		v76 = (l1 + int32(37)) & int32(255)
		goto L20
	L22:
		;
		goto L23
	L23:
		;
		switch l1&int32(255) - int32(33) {
		case 0:
			goto L25
		default:
			goto L24
		case 2:
			v76 = int32(69)
			goto L20
		}
	L24:
		;
		v76 = base.I32_extend8_s(l1) + int32(43)
		goto L20
	L25:
		;
		v76 = int32(12)
		goto L20
	L26:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v76
		goto L28
	L27:
		;
		goto L28
	L28:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v80 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v80) <= base.Ui64(int64(32767)) {
			goto L30
		} else {
			goto L31
		}
	L29:
		;
		if base.Ui32(int32(128)) <= base.Ui32(v76) {
			goto L34
		} else {
			goto L35
		}
	L30:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v83 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v85 = int32(32)
		if base.GuardedLinearMemory {
			if uint64(v83+v80) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v83+v80) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v83+v80))) = uint8(v85)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v87 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v89 = v87 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v89
		v93 = v89
		goto L29
	L31:
		;
		goto L32
	L32:
		;
		v91 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v91)
		v93 = v80
		goto L29
	L33:
		;
		v144 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v144)
		goto L8
	L34:
		;
		if base.Ui64(int64(32767)) < base.Ui64(v93) {
			goto L33
		} else {
			goto L37
		}
	L35:
		;
		v127 = v93
		v129 = v76
		goto L36
	L36:
		;
		if base.Ui64(int64(32767)) < base.Ui64(v127) {
			goto L33
		} else {
			goto L45
		}
	L37:
		;
		v101 = v93
		v102 = base.I64_extend_i32_u(v76)
		v103 = v76
		goto L38
	L38:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		if base.Ui64(v101) <= base.Ui64(int64(32767)) {
			goto L41
		} else {
			goto L42
		}
	L39:
		;
		v127 = v117
		v129 = v122
		goto L36
	L40:
		;
		v121 = int64(base.Ui64(v102) >> (uint(int64(7)) % 64))
		v122 = base.I32_wrap_i64(v121)
		if base.B2i32(base.Ui64(v102) < base.Ui64(int64(16384))) == int32(0) {
			v101 = v117
			v102 = v121
			v103 = v122
			goto L38
		} else {
			goto L44
		}
	L41:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v106 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v109 = v103 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v106+v101) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v106+v101) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v106+v101))) = uint8(v109)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v111 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v113 = v111 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v113
		v117 = v113
		goto L40
	L42:
		;
		goto L43
	L43:
		;
		v115 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v115)
		v117 = v101
		goto L40
	L44:
		;
		goto L39
	L45:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v132 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v132+v127) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v132+v127) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v132+v127))) = uint8(v129)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v135 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v135 + int64(1)
		goto L8
	L46:
		;
		v203 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v203)
		goto L8
	L47:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v163 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v163+v155) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v163+v155) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v163+v155))) = uint8(v27)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v166 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v168 = v166 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v168
		if base.Ui64(int64(32766)) < base.Ui64(v166) {
			goto L46
		} else {
			goto L52
		}
	L48:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v149 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v151 = int32(32)
		if base.GuardedLinearMemory {
			if uint64(v149+v146) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v149+v146) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v149+v146))) = uint8(v151)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v153 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v155 = v153 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v155
		if base.Ui64(v153) < base.Ui64(int64(32767)) {
			goto L47
		} else {
			goto L51
		}
	L49:
		;
		goto L50
	L50:
		;
		v161 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v161)
		goto L46
	L51:
		;
		goto L50
	L52:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v172 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v174 = int32(253)
		if base.GuardedLinearMemory {
			if uint64(v172+v168) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v172+v168) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v172+v168))) = uint8(v174)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v176 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v178 = v176 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v178
		if base.Ui64(int64(32766)) < base.Ui64(v176) {
			goto L46
		} else {
			goto L53
		}
	L53:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v182 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v184 = int32(29)
		if base.GuardedLinearMemory {
			if uint64(v182+v178) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v182+v178) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v182+v178))) = uint8(v184)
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
		if base.Ui64(int64(32766)) < base.Ui64(v186) {
			goto L46
		} else {
			goto L54
		}
	L54:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v192 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v195 = l1 & int32(1)
		if base.GuardedLinearMemory {
			if uint64(v192+v188) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v192+v188) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v192+v188))) = uint8(v195)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v197 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v197 + int64(1)
		goto L8
	L55:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v212 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v212) {
			goto L4
		} else {
			goto L56
		}
	L56:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v215 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v217 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v215+v212) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v215+v212) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v215+v212))) = uint8(v217)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v219 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v221 = v219 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v221
		v279 = v221
		goto L3
	L57:
		;
		v237 = base.I32_wrap_i64(l2)
		v239 = v237 & int32(64)
		if base.B2i32(v239 == int32(0))&base.B2i32(base.Ui64(l2) <= base.Ui64(int64(127))) != 0 {
			v353 = v236
			v354 = v237
			goto L2
		} else {
			goto L61
		}
	L58:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v226 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v228 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v226+v223) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v226+v223) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v226+v223))) = uint8(v228)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v230 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v232 = v230 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v232
		v236 = v232
		goto L57
	L59:
		;
		goto L60
	L60:
		;
		v234 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v234)
		v236 = v223
		goto L57
	L61:
		;
		v246 = v239
		v247 = l2
		v248 = v236
		v249 = v237
		goto L62
	L62:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		v254 = v247 >> (uint(int64(7)) % 64)
		if v254 == int64(-1) {
			goto L64
		} else {
			goto L65
		}
	L63:
		;
		v353 = v271
		v354 = v272
		goto L2
	L64:
		;
		v257 = v246 & int32(255)
		goto L66
	L65:
		;
		v257 = int32(0)
		goto L66
	L66:
		;
		if v257 != 0 {
			v353 = v248
			v354 = v249
			goto L2
		} else {
			goto L67
		}
	L67:
		;
		if base.Ui64(v248) <= base.Ui64(int64(32767)) {
			goto L69
		} else {
			goto L70
		}
	L68:
		;
		v272 = base.I32_wrap_i64(v254)
		v274 = v272 & int32(64)
		if base.Ui64(int64(127)) < base.Ui64(v254) {
			v246 = v274
			v247 = v254
			v248 = v271
			v249 = v272
			goto L62
		} else {
			goto L72
		}
	L69:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v260 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v263 = v249 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v260+v248) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v260+v248) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v260+v248))) = uint8(v263)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v265 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v267 = v265 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v267
		v271 = v267
		goto L68
	L70:
		;
		goto L71
	L71:
		;
		v269 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v269)
		v271 = v248
		goto L68
	L72:
		;
		if v274 != 0 {
			v246 = v274
			v247 = v254
			v248 = v271
			v249 = v272
			goto L62
		} else {
			goto L73
		}
	L73:
		;
		goto L63
	L74:
		;
		if base.Ui64(int64(32768)) <= base.Ui64(v323) {
			goto L88
		} else {
			goto L89
		}
	L75:
		;
		v289 = v282
		v290 = l2
		v291 = v279
		v292 = v280
		goto L76
	L76:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		v297 = v290 >> (uint(int64(7)) % 64)
		if v297 == int64(-1) {
			goto L78
		} else {
			goto L79
		}
	L77:
		;
		v323 = v314
		v324 = v315
		goto L74
	L78:
		;
		v300 = v289 & int32(255)
		goto L80
	L79:
		;
		v300 = int32(0)
		goto L80
	L80:
		;
		if v300 != 0 {
			v323 = v291
			v324 = v292
			goto L74
		} else {
			goto L81
		}
	L81:
		;
		if base.Ui64(v291) <= base.Ui64(int64(32767)) {
			goto L83
		} else {
			goto L84
		}
	L82:
		;
		v315 = base.I32_wrap_i64(v297)
		v317 = v315 & int32(64)
		if base.Ui64(int64(127)) < base.Ui64(v297) {
			v289 = v317
			v290 = v297
			v291 = v314
			v292 = v315
			goto L76
		} else {
			goto L86
		}
	L83:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v303 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v306 = v292 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v303+v291) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v303+v291) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v303+v291))) = uint8(v306)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v308 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v310 = v308 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v310
		v314 = v310
		goto L82
	L84:
		;
		goto L85
	L85:
		;
		v312 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v312)
		v314 = v291
		goto L82
	L86:
		;
		if v317 != 0 {
			v289 = v317
			v290 = v297
			v291 = v314
			v292 = v315
			goto L76
		} else {
			goto L87
		}
	L87:
		;
		goto L77
	L88:
		;
		v348 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v348)
		goto L1
	L89:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v327 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v330 = v324 & int32(127)
		if base.GuardedLinearMemory {
			if uint64(v327+v323) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v327+v323) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v327+v323))) = uint8(v330)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v332 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v334 = v332 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v334
		if base.Ui64(int64(32766)) < base.Ui64(v332) {
			goto L88
		} else {
			goto L90
		}
	L90:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v338 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v340 = int32(124)
		if base.GuardedLinearMemory {
			if uint64(v338+v334) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v338+v334) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v338+v334))) = uint8(v340)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v342 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v342 + int64(1)
		goto L1
	L91:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v357 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v360 = v354 & int32(127)
		if base.GuardedLinearMemory {
			if uint64(v357+v353) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v357+v353) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v357+v353))) = uint8(v360)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v362 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v362 + int64(1)
		goto L1
	L92:
		;
		goto L93
	L93:
		;
		v366 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v366)
		goto L1
	L94:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = int32(6)
		goto L96
	L95:
		;
		goto L96
	L96:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v378 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v378) {
			goto L97
		} else {
			goto L98
		}
	L97:
		;
		v401 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v401)
		m.StepsLeft = __steps
		return
	L98:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v381 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v383 = int32(33)
		if base.GuardedLinearMemory {
			if uint64(v381+v378) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v381+v378) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v381+v378))) = uint8(v383)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v385 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v387 = v385 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v387
		if base.Ui64(int64(32766)) < base.Ui64(v385) {
			goto L97
		} else {
			goto L99
		}
	L99:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v391 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v393 = int32(6)
		if base.GuardedLinearMemory {
			if uint64(v391+v387) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v391+v387) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v391+v387))) = uint8(v393)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v395 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v395 + int64(1)
		m.StepsLeft = __steps
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15915(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v12 int32
		_ = v12
		var v16 int32
		_ = v16
		var v26 int32
		_ = v26
		var v27 int32
		_ = v27
		var v32 int32
		_ = v32
		var v35 int64
		_ = v35
		var v38 int64
		_ = v38
		var v40 int32
		_ = v40
		var v42 int64
		_ = v42
		var v44 int64
		_ = v44
		var v48 int64
		_ = v48
		var v50 int32
		_ = v50
		var v52 int64
		_ = v52
		var v58 int32
		_ = v58
		var v75 int32
		_ = v75
		var v76 int32
		_ = v76
		var v79 int64
		_ = v79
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
		var v100 int64
		_ = v100
		var v101 int64
		_ = v101
		var v102 int32
		_ = v102
		var v105 int64
		_ = v105
		var v108 int32
		_ = v108
		var v110 int64
		_ = v110
		var v112 int64
		_ = v112
		var v114 int32
		_ = v114
		var v116 int64
		_ = v116
		var v120 int64
		_ = v120
		var v121 int32
		_ = v121
		var v126 int64
		_ = v126
		var v128 int32
		_ = v128
		var v131 int64
		_ = v131
		var v134 int64
		_ = v134
		var v143 int32
		_ = v143
		var v145 int64
		_ = v145
		var v148 int64
		_ = v148
		var v150 int32
		_ = v150
		var v152 int64
		_ = v152
		var v154 int64
		_ = v154
		var v160 int32
		_ = v160
		var v162 int64
		_ = v162
		var v165 int64
		_ = v165
		var v167 int64
		_ = v167
		var v171 int64
		_ = v171
		var v173 int32
		_ = v173
		var v175 int64
		_ = v175
		var v177 int64
		_ = v177
		var v181 int64
		_ = v181
		var v183 int32
		_ = v183
		var v185 int64
		_ = v185
		var v187 int64
		_ = v187
		var v191 int64
		_ = v191
		var v194 int32
		_ = v194
		var v196 int64
		_ = v196
		var v202 int32
		_ = v202
		var v212 int32
		_ = v212
		var v216 int32
		_ = v216
		var v226 int32
		_ = v226
		var v227 int32
		_ = v227
		var v232 int32
		_ = v232
		var v235 int64
		_ = v235
		var v238 int64
		_ = v238
		var v240 int32
		_ = v240
		var v242 int64
		_ = v242
		var v244 int64
		_ = v244
		var v248 int64
		_ = v248
		var v250 int32
		_ = v250
		var v252 int64
		_ = v252
		var v258 int32
		_ = v258
		var v275 int32
		_ = v275
		var v276 int32
		_ = v276
		var v279 int64
		_ = v279
		var v282 int64
		_ = v282
		var v284 int32
		_ = v284
		var v286 int64
		_ = v286
		var v288 int64
		_ = v288
		var v290 int32
		_ = v290
		var v292 int64
		_ = v292
		var v300 int64
		_ = v300
		var v301 int64
		_ = v301
		var v302 int32
		_ = v302
		var v305 int64
		_ = v305
		var v308 int32
		_ = v308
		var v310 int64
		_ = v310
		var v312 int64
		_ = v312
		var v314 int32
		_ = v314
		var v316 int64
		_ = v316
		var v320 int64
		_ = v320
		var v321 int32
		_ = v321
		var v326 int64
		_ = v326
		var v328 int32
		_ = v328
		var v331 int64
		_ = v331
		var v334 int64
		_ = v334
		var v343 int32
		_ = v343
		var v345 int64
		_ = v345
		var v348 int64
		_ = v348
		var v350 int32
		_ = v350
		var v352 int64
		_ = v352
		var v354 int64
		_ = v354
		var v360 int32
		_ = v360
		var v362 int64
		_ = v362
		var v365 int64
		_ = v365
		var v367 int64
		_ = v367
		var v371 int64
		_ = v371
		var v373 int32
		_ = v373
		var v375 int64
		_ = v375
		var v377 int64
		_ = v377
		var v381 int64
		_ = v381
		var v383 int32
		_ = v383
		var v385 int64
		_ = v385
		var v387 int64
		_ = v387
		var v391 int64
		_ = v391
		var v394 int32
		_ = v394
		var v396 int64
		_ = v396
		var v402 int32
		_ = v402
		var v410 int32
		_ = v410
		var v413 int64
		_ = v413
		var v416 int64
		_ = v416
		var v418 int32
		_ = v418
		var v420 int64
		_ = v420
		var v422 int64
		_ = v422
		var v426 int64
		_ = v426
		var v429 int64
		_ = v429
		var v431 int64
		_ = v431
		var v435 int64
		_ = v435
		var v437 int32
		_ = v437
		var v439 int64
		_ = v439
		var v445 int32
		_ = v445
		var v450 int32
		_ = v450
		var v453 int64
		_ = v453
		var v456 int32
		_ = v456
		var v458 int64
		_ = v458
		var v460 int32
		_ = v460
		var v462 int64
		_ = v462
		var v464 int64
		_ = v464
		var v468 int64
		_ = v468
		var v471 int64
		_ = v471
		var v473 int64
		_ = v473
		var v477 int64
		_ = v477
		var v479 int32
		_ = v479
		var v481 int64
		_ = v481
		var v487 int32
		_ = v487
		var v491 int64
		_ = v491
		var v496 int64
		_ = v496
		var v498 int32
		_ = v498
		var v500 int64
		_ = v500
		var v502 int64
		_ = v502
		var v504 int32
		_ = v504
		var v506 int64
		_ = v506
		var v507 int32
		_ = v507
		var v509 int32
		_ = v509
		var v516 int32
		_ = v516
		var v517 int32
		_ = v517
		var v520 int64
		_ = v520
		var v521 int64
		_ = v521
		var v527 int64
		_ = v527
		var v530 int32
		_ = v530
		var v533 int64
		_ = v533
		var v536 int32
		_ = v536
		var v538 int64
		_ = v538
		var v540 int64
		_ = v540
		var v542 int32
		_ = v542
		var v544 int64
		_ = v544
		var v545 int32
		_ = v545
		var v547 int32
		_ = v547
		var v552 int32
		_ = v552
		var v556 int64
		_ = v556
		var v560 int32
		_ = v560
		var v562 int64
		_ = v562
		var v565 int32
		_ = v565
		var v567 int64
		_ = v567
		var v569 int64
		_ = v569
		var v573 int64
		_ = v573
		var v575 int32
		_ = v575
		var v577 int64
		_ = v577
		var v579 int64
		_ = v579
		var v587 int64
		_ = v587
		var v591 int64
		_ = v591
		var v593 int32
		_ = v593
		var v595 int64
		_ = v595
		var v597 int64
		_ = v597
		var v605 int64
		_ = v605
		var v607 int32
		_ = v607
		var v615 int64
		_ = v615
		var v617 int32
		_ = v617
		var v624 int64
		_ = v624
		var v626 int32
		_ = v626
		var v628 int64
		_ = v628
		var v630 int64
		_ = v630
		var v634 int64
		_ = v634
		var v636 int32
		_ = v636
		var v638 int64
		_ = v638
		var v644 int32
		_ = v644
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 141 || uint64(l0) > memSize-141 {
				goto trapMem
			}
		}
		v12 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+140)))
		if v12 == int32(0) {
			goto L3
		} else {
			goto L4
		}
	L1:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 141 || uint64(l0) > memSize-141 {
				goto trapMem
			}
		}
		v212 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+140)))
		if v212 == int32(0) {
			goto L50
		} else {
			goto L51
		}
	L2:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v145 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v145) <= base.Ui64(int64(32767)) {
			goto L41
		} else {
			goto L42
		}
	L3:
		;
		v32 = l1 & int32(255)
		if v32 == int32(32) {
			goto L7
		} else {
			goto L8
		}
	L4:
		;
		v16 = l1 - int32(36)
		if base.Ui32(int32(63)) < base.Ui32(v16&int32(255)) {
			goto L3
		} else {
			goto L5
		}
	L5:
		;
		v26 = int32(base.Ui32(v16&int32(254))>>(uint(int32(1))%32)) + int32(79)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v27 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v26) <= base.Ui32(v27) {
			goto L2
		} else {
			goto L6
		}
	L6:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v26
		goto L2
	L7:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v35 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v35) {
			goto L10
		} else {
			goto L11
		}
	L8:
		;
		goto L9
	L9:
		;
		if base.Ui32(v32) <= base.Ui32(int32(31)) {
			goto L14
		} else {
			goto L15
		}
	L10:
		;
		v58 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v58)
		goto L1
	L11:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v38 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v40 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v38+v35) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v38+v35) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v38+v35))) = uint8(v40)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v42 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v44 = v42 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v44
		if base.Ui64(int64(32766)) < base.Ui64(v42) {
			goto L10
		} else {
			goto L12
		}
	L12:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v48 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v50 = int32(0)
		if base.GuardedLinearMemory {
			if uint64(v48+v44) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v48+v44) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v48+v44))) = uint8(v50)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v52 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v52 + int64(1)
		goto L1
	L13:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v76 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v76) < base.Ui32(v75) {
			goto L19
		} else {
			goto L20
		}
	L14:
		;
		v75 = (l1 + int32(37)) & int32(255)
		goto L13
	L15:
		;
		goto L16
	L16:
		;
		switch l1&int32(255) - int32(33) {
		case 0:
			goto L18
		default:
			goto L17
		case 2:
			v75 = int32(69)
			goto L13
		}
	L17:
		;
		v75 = base.I32_extend8_s(l1) + int32(43)
		goto L13
	L18:
		;
		v75 = int32(12)
		goto L13
	L19:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v75
		goto L21
	L20:
		;
		goto L21
	L21:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v79 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v79) <= base.Ui64(int64(32767)) {
			goto L23
		} else {
			goto L24
		}
	L22:
		;
		if base.Ui32(int32(128)) <= base.Ui32(v75) {
			goto L27
		} else {
			goto L28
		}
	L23:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v82 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v84 = int32(32)
		if base.GuardedLinearMemory {
			if uint64(v82+v79) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v82+v79) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v82+v79))) = uint8(v84)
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
		goto L22
	L24:
		;
		goto L25
	L25:
		;
		v90 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v90)
		v92 = v79
		goto L22
	L26:
		;
		v143 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v143)
		goto L1
	L27:
		;
		if base.Ui64(int64(32767)) < base.Ui64(v92) {
			goto L26
		} else {
			goto L30
		}
	L28:
		;
		v126 = v92
		v128 = v75
		goto L29
	L29:
		;
		if base.Ui64(int64(32767)) < base.Ui64(v126) {
			goto L26
		} else {
			goto L38
		}
	L30:
		;
		v100 = v92
		v101 = base.I64_extend_i32_u(v75)
		v102 = v75
		goto L31
	L31:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		if base.Ui64(v100) <= base.Ui64(int64(32767)) {
			goto L34
		} else {
			goto L35
		}
	L32:
		;
		v126 = v116
		v128 = v121
		goto L29
	L33:
		;
		v120 = int64(base.Ui64(v101) >> (uint(int64(7)) % 64))
		v121 = base.I32_wrap_i64(v120)
		if base.B2i32(base.Ui64(v101) < base.Ui64(int64(16384))) == int32(0) {
			v100 = v116
			v101 = v120
			v102 = v121
			goto L31
		} else {
			goto L37
		}
	L34:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v105 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v108 = v102 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v105+v100) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v105+v100) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v105+v100))) = uint8(v108)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v110 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v112 = v110 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v112
		v116 = v112
		goto L33
	L35:
		;
		goto L36
	L36:
		;
		v114 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v114)
		v116 = v100
		goto L33
	L37:
		;
		goto L32
	L38:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v131 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v131+v126) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v131+v126) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v131+v126))) = uint8(v128)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v134 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v134 + int64(1)
		goto L1
	L39:
		;
		v202 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v202)
		goto L1
	L40:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v162 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v162+v154) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v162+v154) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v162+v154))) = uint8(v26)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v165 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v167 = v165 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v167
		if base.Ui64(int64(32766)) < base.Ui64(v165) {
			goto L39
		} else {
			goto L45
		}
	L41:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v148 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v150 = int32(32)
		if base.GuardedLinearMemory {
			if uint64(v148+v145) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v148+v145) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v148+v145))) = uint8(v150)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v152 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v154 = v152 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v154
		if base.Ui64(v152) < base.Ui64(int64(32767)) {
			goto L40
		} else {
			goto L44
		}
	L42:
		;
		goto L43
	L43:
		;
		v160 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v160)
		goto L39
	L44:
		;
		goto L43
	L45:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v171 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v173 = int32(253)
		if base.GuardedLinearMemory {
			if uint64(v171+v167) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v171+v167) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v171+v167))) = uint8(v173)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v175 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v177 = v175 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v177
		if base.Ui64(int64(32766)) < base.Ui64(v175) {
			goto L39
		} else {
			goto L46
		}
	L46:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v181 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v183 = int32(29)
		if base.GuardedLinearMemory {
			if uint64(v181+v177) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v181+v177) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v181+v177))) = uint8(v183)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v185 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v187 = v185 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v187
		if base.Ui64(int64(32766)) < base.Ui64(v185) {
			goto L39
		} else {
			goto L47
		}
	L47:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v191 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v194 = l1 & int32(1)
		if base.GuardedLinearMemory {
			if uint64(v191+v187) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v191+v187) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v191+v187))) = uint8(v194)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v196 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v196 + int64(1)
		goto L1
	L48:
		;
		v410 = l3 & int32(63)
		if v410 == int32(0) {
			goto L95
		} else {
			goto L96
		}
	L49:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v345 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v345) <= base.Ui64(int64(32767)) {
			goto L88
		} else {
			goto L89
		}
	L50:
		;
		v232 = l2 & int32(255)
		if v232 == int32(32) {
			goto L54
		} else {
			goto L55
		}
	L51:
		;
		v216 = l2 - int32(36)
		if base.Ui32(int32(63)) < base.Ui32(v216&int32(255)) {
			goto L50
		} else {
			goto L52
		}
	L52:
		;
		v226 = int32(base.Ui32(v216&int32(254))>>(uint(int32(1))%32)) + int32(79)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v227 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v226) <= base.Ui32(v227) {
			goto L49
		} else {
			goto L53
		}
	L53:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v226
		goto L49
	L54:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v235 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v235) {
			goto L57
		} else {
			goto L58
		}
	L55:
		;
		goto L56
	L56:
		;
		if base.Ui32(v232) <= base.Ui32(int32(31)) {
			goto L61
		} else {
			goto L62
		}
	L57:
		;
		v258 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v258)
		goto L48
	L58:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v238 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v240 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v238+v235) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v238+v235) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v238+v235))) = uint8(v240)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v242 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v244 = v242 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v244
		if base.Ui64(int64(32766)) < base.Ui64(v242) {
			goto L57
		} else {
			goto L59
		}
	L59:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v248 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v250 = int32(0)
		if base.GuardedLinearMemory {
			if uint64(v248+v244) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v248+v244) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v248+v244))) = uint8(v250)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v252 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v252 + int64(1)
		goto L48
	L60:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v276 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v276) < base.Ui32(v275) {
			goto L66
		} else {
			goto L67
		}
	L61:
		;
		v275 = (l2 + int32(37)) & int32(255)
		goto L60
	L62:
		;
		goto L63
	L63:
		;
		switch l2&int32(255) - int32(33) {
		case 0:
			goto L65
		default:
			goto L64
		case 2:
			v275 = int32(69)
			goto L60
		}
	L64:
		;
		v275 = base.I32_extend8_s(l2) + int32(43)
		goto L60
	L65:
		;
		v275 = int32(12)
		goto L60
	L66:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = v275
		goto L68
	L67:
		;
		goto L68
	L68:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v279 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(v279) <= base.Ui64(int64(32767)) {
			goto L70
		} else {
			goto L71
		}
	L69:
		;
		if base.Ui32(int32(128)) <= base.Ui32(v275) {
			goto L74
		} else {
			goto L75
		}
	L70:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v282 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v284 = int32(32)
		if base.GuardedLinearMemory {
			if uint64(v282+v279) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v282+v279) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v282+v279))) = uint8(v284)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v286 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v288 = v286 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v288
		v292 = v288
		goto L69
	L71:
		;
		goto L72
	L72:
		;
		v290 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v290)
		v292 = v279
		goto L69
	L73:
		;
		v343 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v343)
		goto L48
	L74:
		;
		if base.Ui64(int64(32767)) < base.Ui64(v292) {
			goto L73
		} else {
			goto L77
		}
	L75:
		;
		v326 = v292
		v328 = v275
		goto L76
	L76:
		;
		if base.Ui64(int64(32767)) < base.Ui64(v326) {
			goto L73
		} else {
			goto L85
		}
	L77:
		;
		v300 = v292
		v301 = base.I64_extend_i32_u(v275)
		v302 = v275
		goto L78
	L78:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		if base.Ui64(v300) <= base.Ui64(int64(32767)) {
			goto L81
		} else {
			goto L82
		}
	L79:
		;
		v326 = v316
		v328 = v321
		goto L76
	L80:
		;
		v320 = int64(base.Ui64(v301) >> (uint(int64(7)) % 64))
		v321 = base.I32_wrap_i64(v320)
		if base.B2i32(base.Ui64(v301) < base.Ui64(int64(16384))) == int32(0) {
			v300 = v316
			v301 = v320
			v302 = v321
			goto L78
		} else {
			goto L84
		}
	L81:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v305 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v308 = v302 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v305+v300) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v305+v300) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v305+v300))) = uint8(v308)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v310 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v312 = v310 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v312
		v316 = v312
		goto L80
	L82:
		;
		goto L83
	L83:
		;
		v314 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v314)
		v316 = v300
		goto L80
	L84:
		;
		goto L79
	L85:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v331 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v331+v326) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v331+v326) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v331+v326))) = uint8(v328)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v334 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v334 + int64(1)
		goto L48
	L86:
		;
		v402 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v402)
		goto L48
	L87:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v362 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v362+v354) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v362+v354) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v362+v354))) = uint8(v226)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v365 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v367 = v365 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v367
		if base.Ui64(int64(32766)) < base.Ui64(v365) {
			goto L86
		} else {
			goto L92
		}
	L88:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v348 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v350 = int32(32)
		if base.GuardedLinearMemory {
			if uint64(v348+v345) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v348+v345) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v348+v345))) = uint8(v350)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v352 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v354 = v352 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v354
		if base.Ui64(v352) < base.Ui64(int64(32767)) {
			goto L87
		} else {
			goto L91
		}
	L89:
		;
		goto L90
	L90:
		;
		v360 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v360)
		goto L86
	L91:
		;
		goto L90
	L92:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v371 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v373 = int32(253)
		if base.GuardedLinearMemory {
			if uint64(v371+v367) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v371+v367) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v371+v367))) = uint8(v373)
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
		if base.Ui64(int64(32766)) < base.Ui64(v375) {
			goto L86
		} else {
			goto L93
		}
	L93:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v381 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v383 = int32(29)
		if base.GuardedLinearMemory {
			if uint64(v381+v377) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v381+v377) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v381+v377))) = uint8(v383)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v385 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v387 = v385 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v387
		if base.Ui64(int64(32766)) < base.Ui64(v385) {
			goto L86
		} else {
			goto L94
		}
	L94:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v391 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v394 = l2 & int32(1)
		if base.GuardedLinearMemory {
			if uint64(v391+v387) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v391+v387) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v391+v387))) = uint8(v394)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v396 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v396 + int64(1)
		goto L48
	L95:
		;
		v450 = l4 & int32(63)
		if v450 == int32(0) {
			goto L101
		} else {
			goto L102
		}
	L96:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v413 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v413) {
			goto L97
		} else {
			goto L98
		}
	L97:
		;
		v445 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v445)
		goto L95
	L98:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v416 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v418 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v416+v413) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v416+v413) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v416+v413))) = uint8(v418)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v420 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v422 = v420 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v422
		if base.Ui64(int64(32766)) < base.Ui64(v420) {
			goto L97
		} else {
			goto L99
		}
	L99:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v426 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v426+v422) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v426+v422) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v426+v422))) = uint8(v410)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v429 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v431 = v429 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v431
		if base.Ui64(int64(32766)) < base.Ui64(v429) {
			goto L97
		} else {
			goto L100
		}
	L100:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v435 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v437 = int32(134)
		if base.GuardedLinearMemory {
			if uint64(v435+v431) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v435+v431) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v435+v431))) = uint8(v437)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v439 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v439 + int64(1)
		goto L95
	L101:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v491 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if l5 != int64(-1) {
			goto L111
		} else {
			goto L112
		}
	L102:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v453 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32768)) <= base.Ui64(v453) {
			goto L104
		} else {
			goto L105
		}
	L103:
		;
		v487 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v487)
		goto L101
	L104:
		;
		v456 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v456)
		goto L103
	L105:
		;
		goto L106
	L106:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v458 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v460 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v458+v453) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v458+v453) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v458+v453))) = uint8(v460)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v462 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v464 = v462 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v464
		if base.Ui64(int64(32766)) < base.Ui64(v462) {
			goto L103
		} else {
			goto L107
		}
	L107:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v468 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		if base.GuardedLinearMemory {
			if uint64(v468+v464) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v468+v464) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v468+v464))) = uint8(v450)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v471 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v473 = v471 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v473
		if base.Ui64(int64(32766)) < base.Ui64(v471) {
			goto L103
		} else {
			goto L108
		}
	L108:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v477 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v479 = int32(135)
		if base.GuardedLinearMemory {
			if uint64(v477+v473) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v477+v473) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v477+v473))) = uint8(v479)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v481 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v481 + int64(1)
		goto L101
	L109:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v617 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v617) < base.Ui32(int32(6)) {
			goto L137
		} else {
			goto L138
		}
	L110:
		;
		v607 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v607)
		v615 = v605
		goto L109
	L111:
		;
		if base.Ui64(v491) <= base.Ui64(int64(32767)) {
			goto L115
		} else {
			goto L116
		}
	L112:
		;
		v587 = v491
		goto L113
	L113:
		;
		if base.Ui64(int64(32767)) < base.Ui64(v587) {
			v605 = v587
			goto L110
		} else {
			goto L136
		}
	L114:
		;
		v507 = base.I32_wrap_i64(l5)
		v509 = v507 & int32(64)
		if base.B2i32(v509 == int32(0))&base.B2i32(base.Ui64(l5) <= base.Ui64(int64(127))) != 0 {
			v552 = v507
			v556 = v506
			goto L118
		} else {
			goto L119
		}
	L115:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v496 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v498 = int32(66)
		if base.GuardedLinearMemory {
			if uint64(v496+v491) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v496+v491) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v496+v491))) = uint8(v498)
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
		v506 = v502
		goto L114
	L116:
		;
		goto L117
	L117:
		;
		v504 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v504)
		v506 = v491
		goto L114
	L118:
		;
		if base.Ui64(int64(32768)) <= base.Ui64(v556) {
			goto L132
		} else {
			goto L133
		}
	L119:
		;
		v516 = v509
		v517 = v507
		v520 = l5
		v521 = v506
		goto L120
	L120:
		;
		__steps--
		if __steps < 0 {
			__steps = base.StepsOut(m, __steps)
		}
		v527 = v520 >> (uint(int64(7)) % 64)
		if v527 == int64(-1) {
			goto L122
		} else {
			goto L123
		}
	L121:
		;
		v552 = v545
		v556 = v544
		goto L118
	L122:
		;
		v530 = v516 & int32(255)
		goto L124
	L123:
		;
		v530 = int32(0)
		goto L124
	L124:
		;
		if v530 != 0 {
			v552 = v517
			v556 = v521
			goto L118
		} else {
			goto L125
		}
	L125:
		;
		if base.Ui64(v521) <= base.Ui64(int64(32767)) {
			goto L127
		} else {
			goto L128
		}
	L126:
		;
		v545 = base.I32_wrap_i64(v527)
		v547 = v545 & int32(64)
		if base.Ui64(int64(127)) < base.Ui64(v527) {
			v516 = v547
			v517 = v545
			v520 = v527
			v521 = v544
			goto L120
		} else {
			goto L130
		}
	L127:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v533 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v536 = v517 | int32(128)
		if base.GuardedLinearMemory {
			if uint64(v533+v521) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v533+v521) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v533+v521))) = uint8(v536)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v538 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v540 = v538 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v540
		v544 = v540
		goto L126
	L128:
		;
		goto L129
	L129:
		;
		v542 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v542)
		v544 = v521
		goto L126
	L130:
		;
		if v547 != 0 {
			v516 = v547
			v517 = v545
			v520 = v527
			v521 = v544
			goto L120
		} else {
			goto L131
		}
	L131:
		;
		goto L121
	L132:
		;
		v560 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v560)
		v605 = v556
		goto L110
	L133:
		;
		goto L134
	L134:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v562 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v565 = v552 & int32(127)
		if base.GuardedLinearMemory {
			if uint64(v562+v556) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v562+v556) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v562+v556))) = uint8(v565)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v567 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v569 = v567 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v569
		if base.Ui64(int64(32766)) < base.Ui64(v567) {
			v605 = v569
			goto L110
		} else {
			goto L135
		}
	L135:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v573 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v575 = int32(131)
		if base.GuardedLinearMemory {
			if uint64(v573+v569) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v573+v569) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v573+v569))) = uint8(v575)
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
		v587 = v579
		goto L113
	L136:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v591 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v593 = int32(124)
		if base.GuardedLinearMemory {
			if uint64(v591+v587) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v591+v587) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v591+v587))) = uint8(v593)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v595 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v597 = v595 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v597
		v615 = v597
		goto L109
	L137:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = int32(6)
		goto L139
	L138:
		;
		goto L139
	L139:
		;
		if base.Ui64(int64(32767)) < base.Ui64(v615) {
			goto L140
		} else {
			goto L141
		}
	L140:
		;
		v644 = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v644)
		m.StepsLeft = __steps
		return
	L141:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v624 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v626 = int32(33)
		if base.GuardedLinearMemory {
			if uint64(v624+v615) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v624+v615) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v624+v615))) = uint8(v626)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v628 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		v630 = v628 + int64(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v630
		if base.Ui64(int64(32766)) < base.Ui64(v628) {
			goto L140
		} else {
			goto L142
		}
	L142:
		;
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
				goto trapMem
			}
		}
		v634 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
		v636 = int32(6)
		if base.GuardedLinearMemory {
			if uint64(v634+v630) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 1 || uint64(v634+v630) > memSize-1 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v634+v630))) = uint8(v636)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v638 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v638 + int64(1)
		m.StepsLeft = __steps
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15919(m *base.Module, l0 int64, l1 int32, l2 int32) {
	{
		mBase := m.M
		_ = mBase
		var v10 int64
		_ = v10
		var v12 int64
		_ = v12
		var v17 int32
		_ = v17
		var v21 int32
		_ = v21
		var v22 int32
		_ = v22
		var v25 int32
		_ = v25
		var v38 int64
		_ = v38
		var v68 int32
		_ = v68
		var v79 int64
		_ = v79
		var v109 int32
		_ = v109
		var v111 int32
		_ = v111
		var v112 int32
		_ = v112
		var v115 int32
		_ = v115
		var v118 int64
		_ = v118
		var v128 int64
		_ = v128
		var v129 int64
		_ = v129
		var v135 int64
		_ = v135
		var v136 int32
		_ = v136
		var v139 int64
		_ = v139
		var v151 int32
		_ = v151
		var v160 int32
		_ = v160
		var v161 int32
		_ = v161
		var v166 int32
		_ = v166
		var v169 int32
		_ = v169
		var v175 int32
		_ = v175
		var v181 int64
		_ = v181
		var v182 int64
		_ = v182
		var v184 int64
		_ = v184
		var v188 int64
		_ = v188
		var v190 int64
		_ = v190
		var v194 int64
		_ = v194
		var v196 int64
		_ = v196
		var v200 int64
		_ = v200
		var v202 int64
		_ = v202
		var v206 int64
		_ = v206
		var v208 int64
		_ = v208
		var v212 int64
		_ = v212
		var v214 int64
		_ = v214
		var v218 int64
		_ = v218
		var v220 int64
		_ = v220
		var v224 int64
		_ = v224
		v10 = m.G0
		v12 = v10 - int64(80)
		m.G0 = v12
		v17 = int32(base.Ui32(l1)>>(uint(int32(22))%32)) & int32(3)
		if base.GuardedLinearMemory {
			if uint64(v12) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12) > memSize-8 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v12)+7)) = uint8(v17)
		v21 = int32(1)
		v22 = int32(base.Ui32(l1)>>(uint(int32(30))%32)) & v21
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 9 || uint64(v12) > memSize-9 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v12)+8)) = uint8(v22)
		v25 = l1 & int32(536870912)
		switch int32(base.Ui32(l1)>>(uint(int32(11))%32))&int32(31) - v21 {
		case 0:
			v109 = int32(base.Ui32(v25) >> (uint(int32(29)) % 32))
			v111 = v109
			v112 = int32(76)
			if l2&int32(1) != 0 {
				v115 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v12) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12))) = uint8(v115)
				v118 = int64(-1)
				if v17 == int32(3) {
					v128 = v118
				} else {
					v128 = v118<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v17)%32)))%64) ^ v118
				}
				v135 = v128
				v136 = v115
				v139 = int64(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(43)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12+int64(43)))) = v139
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(51)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12+int64(51)))) = v139
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(59)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12+int64(59)))) = v139
				v151 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 4 || uint64(v12+int64(67)) > memSize-4 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(v12+int64(67)))) = v151
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 43 || uint64(v12) > memSize-43 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12)+35)) = v139
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 35 || uint64(v12) > memSize-35 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+34)) = uint8(v111)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 34 || uint64(v12) > memSize-34 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+33)) = uint8(v17)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 33 || uint64(v12) > memSize-33 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+32)) = uint8(v136)
				v160 = int32(31)
				v161 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v160
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 32 || uint64(v12) > memSize-32 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+31)) = uint8(v161)
				v166 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v160
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 31 || uint64(v12) > memSize-31 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+30)) = uint8(v166)
				v169 = l1 & v160
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 30 || uint64(v12) > memSize-30 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+29)) = uint8(v169)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 29 || uint64(v12) > memSize-29 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+28)) = uint8(v112)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 28 || uint64(v12) > memSize-28 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(v12)+24)) = v151
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 24 || uint64(v12) > memSize-24 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12)+16)) = v135
				v175 = int32(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 73 || uint64(v12) > memSize-73 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+72)) = uint8(v175)
				v181 = v12 + int64(16)
			} else {
				v129 = int64(-1)
				if v17 != int32(3) {
					v135 = v129
					v136 = v22
					v139 = int64(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(43)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12+int64(43)))) = v139
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(51)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12+int64(51)))) = v139
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(59)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12+int64(59)))) = v139
					v151 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 4 || uint64(v12+int64(67)) > memSize-4 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(v12+int64(67)))) = v151
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(v12) > memSize-43 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12)+35)) = v139
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 35 || uint64(v12) > memSize-35 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+34)) = uint8(v111)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 34 || uint64(v12) > memSize-34 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+33)) = uint8(v17)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 33 || uint64(v12) > memSize-33 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+32)) = uint8(v136)
					v160 = int32(31)
					v161 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v160
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 32 || uint64(v12) > memSize-32 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+31)) = uint8(v161)
					v166 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v160
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 31 || uint64(v12) > memSize-31 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+30)) = uint8(v166)
					v169 = l1 & v160
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 30 || uint64(v12) > memSize-30 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+29)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 29 || uint64(v12) > memSize-29 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+28)) = uint8(v112)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 28 || uint64(v12) > memSize-28 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(v12)+24)) = v151
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 24 || uint64(v12) > memSize-24 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12)+16)) = v135
					v175 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 73 || uint64(v12) > memSize-73 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+72)) = uint8(v175)
					v181 = v12 + int64(16)
				} else {
					if v22 == int32(0) {
						v181 = int64(948248)
					} else {
						v135 = v129
						v136 = v22
						v139 = int64(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(43)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12+int64(43)))) = v139
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(51)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12+int64(51)))) = v139
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(59)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12+int64(59)))) = v139
						v151 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 4 || uint64(v12+int64(67)) > memSize-4 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(v12+int64(67)))) = v151
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 43 || uint64(v12) > memSize-43 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12)+35)) = v139
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 35 || uint64(v12) > memSize-35 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+34)) = uint8(v111)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 34 || uint64(v12) > memSize-34 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+33)) = uint8(v17)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 33 || uint64(v12) > memSize-33 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+32)) = uint8(v136)
						v160 = int32(31)
						v161 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v160
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 32 || uint64(v12) > memSize-32 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+31)) = uint8(v161)
						v166 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v160
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 31 || uint64(v12) > memSize-31 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+30)) = uint8(v166)
						v169 = l1 & v160
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 30 || uint64(v12) > memSize-30 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+29)) = uint8(v169)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 29 || uint64(v12) > memSize-29 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+28)) = uint8(v112)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 28 || uint64(v12) > memSize-28 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(v12)+24)) = v151
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 24 || uint64(v12) > memSize-24 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12)+16)) = v135
						v175 = int32(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 73 || uint64(v12) > memSize-73 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+72)) = uint8(v175)
						v181 = v12 + int64(16)
					}
				}
			}
			if base.GuardedLinearMemory {
				if uint64(v181) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181) > memSize-8 {
					goto trapMem
				}
			}
			v182 = *(*int64)(unsafe.Add(mBase, uint64(v181)))
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0))) = v182
			v184 = int64(56)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v184) > memSize-8 {
					goto trapMem
				}
			}
			v188 = *(*int64)(unsafe.Add(mBase, uint64(v181+v184)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v184) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v184))) = v188
			v190 = int64(48)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v190) > memSize-8 {
					goto trapMem
				}
			}
			v194 = *(*int64)(unsafe.Add(mBase, uint64(v181+v190)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v190) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v190))) = v194
			v196 = int64(40)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v196) > memSize-8 {
					goto trapMem
				}
			}
			v200 = *(*int64)(unsafe.Add(mBase, uint64(v181+v196)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v196) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v196))) = v200
			v202 = int64(32)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v202) > memSize-8 {
					goto trapMem
				}
			}
			v206 = *(*int64)(unsafe.Add(mBase, uint64(v181+v202)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v202) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v202))) = v206
			v208 = int64(24)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v208) > memSize-8 {
					goto trapMem
				}
			}
			v212 = *(*int64)(unsafe.Add(mBase, uint64(v181+v208)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v208) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v208))) = v212
			v214 = int64(16)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v214) > memSize-8 {
					goto trapMem
				}
			}
			v218 = *(*int64)(unsafe.Add(mBase, uint64(v181+v214)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v214) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v214))) = v218
			v220 = int64(8)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v220) > memSize-8 {
					goto trapMem
				}
			}
			v224 = *(*int64)(unsafe.Add(mBase, uint64(v181+v220)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v220) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v220))) = v224
		default:
			v38 = int64(0)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0))) = v38
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v38
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v38
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v38
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v38
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v38
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v38
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v38
		case 4:
			v109 = int32(base.Ui32(v25)>>(uint(int32(29))%32)) | int32(2)
			v111 = v109
			v112 = int32(76)
			if l2&int32(1) != 0 {
				v115 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v12) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12))) = uint8(v115)
				v118 = int64(-1)
				if v17 == int32(3) {
					v128 = v118
				} else {
					v128 = v118<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v17)%32)))%64) ^ v118
				}
				v135 = v128
				v136 = v115
				v139 = int64(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(43)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12+int64(43)))) = v139
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(51)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12+int64(51)))) = v139
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(59)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12+int64(59)))) = v139
				v151 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 4 || uint64(v12+int64(67)) > memSize-4 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(v12+int64(67)))) = v151
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 43 || uint64(v12) > memSize-43 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12)+35)) = v139
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 35 || uint64(v12) > memSize-35 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+34)) = uint8(v111)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 34 || uint64(v12) > memSize-34 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+33)) = uint8(v17)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 33 || uint64(v12) > memSize-33 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+32)) = uint8(v136)
				v160 = int32(31)
				v161 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v160
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 32 || uint64(v12) > memSize-32 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+31)) = uint8(v161)
				v166 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v160
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 31 || uint64(v12) > memSize-31 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+30)) = uint8(v166)
				v169 = l1 & v160
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 30 || uint64(v12) > memSize-30 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+29)) = uint8(v169)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 29 || uint64(v12) > memSize-29 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+28)) = uint8(v112)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 28 || uint64(v12) > memSize-28 {
						goto trapMem
					}
				}
				*(*int32)(unsafe.Add(mBase, uint64(v12)+24)) = v151
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 24 || uint64(v12) > memSize-24 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v12)+16)) = v135
				v175 = int32(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 73 || uint64(v12) > memSize-73 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v12)+72)) = uint8(v175)
				v181 = v12 + int64(16)
			} else {
				v129 = int64(-1)
				if v17 != int32(3) {
					v135 = v129
					v136 = v22
					v139 = int64(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(43)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12+int64(43)))) = v139
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(51)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12+int64(51)))) = v139
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(59)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12+int64(59)))) = v139
					v151 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 4 || uint64(v12+int64(67)) > memSize-4 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(v12+int64(67)))) = v151
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(v12) > memSize-43 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12)+35)) = v139
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 35 || uint64(v12) > memSize-35 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+34)) = uint8(v111)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 34 || uint64(v12) > memSize-34 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+33)) = uint8(v17)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 33 || uint64(v12) > memSize-33 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+32)) = uint8(v136)
					v160 = int32(31)
					v161 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v160
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 32 || uint64(v12) > memSize-32 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+31)) = uint8(v161)
					v166 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v160
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 31 || uint64(v12) > memSize-31 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+30)) = uint8(v166)
					v169 = l1 & v160
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 30 || uint64(v12) > memSize-30 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+29)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 29 || uint64(v12) > memSize-29 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+28)) = uint8(v112)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 28 || uint64(v12) > memSize-28 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(v12)+24)) = v151
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 24 || uint64(v12) > memSize-24 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12)+16)) = v135
					v175 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 73 || uint64(v12) > memSize-73 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+72)) = uint8(v175)
					v181 = v12 + int64(16)
				} else {
					if v22 == int32(0) {
						v181 = int64(948248)
					} else {
						v135 = v129
						v136 = v22
						v139 = int64(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(43)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12+int64(43)))) = v139
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(51)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12+int64(51)))) = v139
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(59)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12+int64(59)))) = v139
						v151 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 4 || uint64(v12+int64(67)) > memSize-4 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(v12+int64(67)))) = v151
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 43 || uint64(v12) > memSize-43 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12)+35)) = v139
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 35 || uint64(v12) > memSize-35 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+34)) = uint8(v111)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 34 || uint64(v12) > memSize-34 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+33)) = uint8(v17)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 33 || uint64(v12) > memSize-33 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+32)) = uint8(v136)
						v160 = int32(31)
						v161 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v160
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 32 || uint64(v12) > memSize-32 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+31)) = uint8(v161)
						v166 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v160
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 31 || uint64(v12) > memSize-31 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+30)) = uint8(v166)
						v169 = l1 & v160
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 30 || uint64(v12) > memSize-30 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+29)) = uint8(v169)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 29 || uint64(v12) > memSize-29 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+28)) = uint8(v112)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 28 || uint64(v12) > memSize-28 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(v12)+24)) = v151
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 24 || uint64(v12) > memSize-24 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12)+16)) = v135
						v175 = int32(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 73 || uint64(v12) > memSize-73 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+72)) = uint8(v175)
						v181 = v12 + int64(16)
					}
				}
			}
			if base.GuardedLinearMemory {
				if uint64(v181) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181) > memSize-8 {
					goto trapMem
				}
			}
			v182 = *(*int64)(unsafe.Add(mBase, uint64(v181)))
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0))) = v182
			v184 = int64(56)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v184) > memSize-8 {
					goto trapMem
				}
			}
			v188 = *(*int64)(unsafe.Add(mBase, uint64(v181+v184)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v184) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v184))) = v188
			v190 = int64(48)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v190) > memSize-8 {
					goto trapMem
				}
			}
			v194 = *(*int64)(unsafe.Add(mBase, uint64(v181+v190)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v190) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v190))) = v194
			v196 = int64(40)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v196) > memSize-8 {
					goto trapMem
				}
			}
			v200 = *(*int64)(unsafe.Add(mBase, uint64(v181+v196)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v196) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v196))) = v200
			v202 = int64(32)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v202) > memSize-8 {
					goto trapMem
				}
			}
			v206 = *(*int64)(unsafe.Add(mBase, uint64(v181+v202)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v202) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v202))) = v206
			v208 = int64(24)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v208) > memSize-8 {
					goto trapMem
				}
			}
			v212 = *(*int64)(unsafe.Add(mBase, uint64(v181+v208)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v208) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v208))) = v212
			v214 = int64(16)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v214) > memSize-8 {
					goto trapMem
				}
			}
			v218 = *(*int64)(unsafe.Add(mBase, uint64(v181+v214)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v214) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v214))) = v218
			v220 = int64(8)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v220) > memSize-8 {
					goto trapMem
				}
			}
			v224 = *(*int64)(unsafe.Add(mBase, uint64(v181+v220)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v220) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v220))) = v224
		case 21:
			v68 = int32(30)
			if (v17<<(uint(v68)%32)+int32(1073741824))>>(uint(v68)%32) < int32(0) {
				v111 = int32(base.Ui32(v25) >> (uint(int32(29)) % 32))
				v112 = int32(77)
				if l2&int32(1) != 0 {
					v115 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v12) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12))) = uint8(v115)
					v118 = int64(-1)
					if v17 == int32(3) {
						v128 = v118
					} else {
						v128 = v118<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v17)%32)))%64) ^ v118
					}
					v135 = v128
					v136 = v115
					v139 = int64(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(43)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12+int64(43)))) = v139
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(51)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12+int64(51)))) = v139
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(59)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12+int64(59)))) = v139
					v151 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 4 || uint64(v12+int64(67)) > memSize-4 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(v12+int64(67)))) = v151
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(v12) > memSize-43 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12)+35)) = v139
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 35 || uint64(v12) > memSize-35 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+34)) = uint8(v111)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 34 || uint64(v12) > memSize-34 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+33)) = uint8(v17)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 33 || uint64(v12) > memSize-33 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+32)) = uint8(v136)
					v160 = int32(31)
					v161 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v160
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 32 || uint64(v12) > memSize-32 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+31)) = uint8(v161)
					v166 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v160
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 31 || uint64(v12) > memSize-31 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+30)) = uint8(v166)
					v169 = l1 & v160
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 30 || uint64(v12) > memSize-30 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+29)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 29 || uint64(v12) > memSize-29 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+28)) = uint8(v112)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 28 || uint64(v12) > memSize-28 {
							goto trapMem
						}
					}
					*(*int32)(unsafe.Add(mBase, uint64(v12)+24)) = v151
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 24 || uint64(v12) > memSize-24 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v12)+16)) = v135
					v175 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 73 || uint64(v12) > memSize-73 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v12)+72)) = uint8(v175)
					v181 = v12 + int64(16)
				} else {
					v129 = int64(-1)
					if v17 != int32(3) {
						v135 = v129
						v136 = v22
						v139 = int64(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(43)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12+int64(43)))) = v139
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(51)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12+int64(51)))) = v139
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(59)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12+int64(59)))) = v139
						v151 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 4 || uint64(v12+int64(67)) > memSize-4 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(v12+int64(67)))) = v151
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 43 || uint64(v12) > memSize-43 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12)+35)) = v139
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 35 || uint64(v12) > memSize-35 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+34)) = uint8(v111)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 34 || uint64(v12) > memSize-34 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+33)) = uint8(v17)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 33 || uint64(v12) > memSize-33 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+32)) = uint8(v136)
						v160 = int32(31)
						v161 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v160
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 32 || uint64(v12) > memSize-32 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+31)) = uint8(v161)
						v166 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v160
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 31 || uint64(v12) > memSize-31 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+30)) = uint8(v166)
						v169 = l1 & v160
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 30 || uint64(v12) > memSize-30 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+29)) = uint8(v169)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 29 || uint64(v12) > memSize-29 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+28)) = uint8(v112)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 28 || uint64(v12) > memSize-28 {
								goto trapMem
							}
						}
						*(*int32)(unsafe.Add(mBase, uint64(v12)+24)) = v151
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 24 || uint64(v12) > memSize-24 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v12)+16)) = v135
						v175 = int32(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 73 || uint64(v12) > memSize-73 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v12)+72)) = uint8(v175)
						v181 = v12 + int64(16)
					} else {
						if v22 == int32(0) {
							v181 = int64(948248)
						} else {
							v135 = v129
							v136 = v22
							v139 = int64(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(43)) > memSize-8 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(v12+int64(43)))) = v139
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(51)) > memSize-8 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(v12+int64(51)))) = v139
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 8 || uint64(v12+int64(59)) > memSize-8 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(v12+int64(59)))) = v139
							v151 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 4 || uint64(v12+int64(67)) > memSize-4 {
									goto trapMem
								}
							}
							*(*int32)(unsafe.Add(mBase, uint64(v12+int64(67)))) = v151
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 43 || uint64(v12) > memSize-43 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(v12)+35)) = v139
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 35 || uint64(v12) > memSize-35 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v12)+34)) = uint8(v111)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 34 || uint64(v12) > memSize-34 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v12)+33)) = uint8(v17)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 33 || uint64(v12) > memSize-33 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v12)+32)) = uint8(v136)
							v160 = int32(31)
							v161 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v160
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 32 || uint64(v12) > memSize-32 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v12)+31)) = uint8(v161)
							v166 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v160
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 31 || uint64(v12) > memSize-31 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v12)+30)) = uint8(v166)
							v169 = l1 & v160
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 30 || uint64(v12) > memSize-30 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v12)+29)) = uint8(v169)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 29 || uint64(v12) > memSize-29 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v12)+28)) = uint8(v112)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 28 || uint64(v12) > memSize-28 {
									goto trapMem
								}
							}
							*(*int32)(unsafe.Add(mBase, uint64(v12)+24)) = v151
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 24 || uint64(v12) > memSize-24 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(v12)+16)) = v135
							v175 = int32(1)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 73 || uint64(v12) > memSize-73 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v12)+72)) = uint8(v175)
							v181 = v12 + int64(16)
						}
					}
				}
				if base.GuardedLinearMemory {
					if uint64(v181) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181) > memSize-8 {
						goto trapMem
					}
				}
				v182 = *(*int64)(unsafe.Add(mBase, uint64(v181)))
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0))) = v182
				v184 = int64(56)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v184) > memSize-8 {
						goto trapMem
					}
				}
				v188 = *(*int64)(unsafe.Add(mBase, uint64(v181+v184)))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v184) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+v184))) = v188
				v190 = int64(48)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v190) > memSize-8 {
						goto trapMem
					}
				}
				v194 = *(*int64)(unsafe.Add(mBase, uint64(v181+v190)))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v190) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+v190))) = v194
				v196 = int64(40)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v196) > memSize-8 {
						goto trapMem
					}
				}
				v200 = *(*int64)(unsafe.Add(mBase, uint64(v181+v196)))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v196) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+v196))) = v200
				v202 = int64(32)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v202) > memSize-8 {
						goto trapMem
					}
				}
				v206 = *(*int64)(unsafe.Add(mBase, uint64(v181+v202)))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v202) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+v202))) = v206
				v208 = int64(24)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v208) > memSize-8 {
						goto trapMem
					}
				}
				v212 = *(*int64)(unsafe.Add(mBase, uint64(v181+v208)))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v208) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+v208))) = v212
				v214 = int64(16)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v214) > memSize-8 {
						goto trapMem
					}
				}
				v218 = *(*int64)(unsafe.Add(mBase, uint64(v181+v214)))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v214) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+v214))) = v218
				v220 = int64(8)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v181+v220) > memSize-8 {
						goto trapMem
					}
				}
				v224 = *(*int64)(unsafe.Add(mBase, uint64(v181+v220)))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v220) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+v220))) = v224
			} else {
				v79 = int64(0)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0))) = v79
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v79
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v79
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v79
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v79
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v79
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v79
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v79
			}
		}
		m.G0 = v12 + int64(80)
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15920(m *base.Module, l0 int64, l1 int32, l2 int32) {
	{
		mBase := m.M
		_ = mBase
		var v4 int64
		_ = v4
		var v9 int64
		_ = v9
		var v11 int64
		_ = v11
		var v31 int32
		_ = v31
		var v37 int32
		_ = v37
		var v38 int32
		_ = v38
		var v43 int32
		_ = v43
		var v48 int32
		_ = v48
		var v53 int32
		_ = v53
		var v58 int32
		_ = v58
		var v63 int32
		_ = v63
		var v67 int32
		_ = v67
		var v73 int32
		_ = v73
		var v77 int32
		_ = v77
		var v79 int64
		_ = v79
		var v89 int64
		_ = v89
		var v96 int32
		_ = v96
		var v103 int64
		_ = v103
		var v133 int64
		_ = v133
		var v163 int32
		_ = v163
		var v168 int32
		_ = v168
		var v171 int32
		_ = v171
		var v175 int32
		_ = v175
		var v178 int32
		_ = v178
		var v180 int64
		_ = v180
		var v190 int64
		_ = v190
		var v193 int64
		_ = v193
		var v194 int32
		_ = v194
		var v199 int32
		_ = v199
		var v200 int32
		_ = v200
		var v202 int32
		_ = v202
		var v207 int32
		_ = v207
		var v210 int32
		_ = v210
		var v213 int32
		_ = v213
		var v214 int32
		_ = v214
		var v219 int32
		_ = v219
		var v221 int32
		_ = v221
		var v225 int32
		_ = v225
		var v228 int32
		_ = v228
		var v231 int32
		_ = v231
		var v238 int32
		_ = v238
		var v241 int32
		_ = v241
		var v248 int32
		_ = v248
		var v251 int32
		_ = v251
		var v258 int32
		_ = v258
		var v261 int32
		_ = v261
		var v268 int32
		_ = v268
		var v276 int32
		_ = v276
		var v281 int32
		_ = v281
		var v282 int32
		_ = v282
		var v284 int32
		_ = v284
		var v288 int32
		_ = v288
		var v293 int32
		_ = v293
		var v295 int32
		_ = v295
		var v304 int32
		_ = v304
		var v306 int32
		_ = v306
		var v315 int32
		_ = v315
		var v317 int32
		_ = v317
		var v326 int32
		_ = v326
		var v328 int32
		_ = v328
		var v337 int32
		_ = v337
		var v346 int32
		_ = v346
		var v350 int64
		_ = v350
		var v352 int32
		_ = v352
		var v354 int64
		_ = v354
		var v358 int64
		_ = v358
		var v360 int64
		_ = v360
		var v364 int64
		_ = v364
		var v366 int64
		_ = v366
		var v370 int64
		_ = v370
		var v372 int64
		_ = v372
		var v376 int64
		_ = v376
		var v378 int64
		_ = v378
		var v382 int64
		_ = v382
		var v388 int64
		_ = v388
		var v395 int64
		_ = v395
		var v401 int64
		_ = v401
		var v407 int64
		_ = v407
		var v413 int64
		_ = v413
		var v419 int64
		_ = v419
		var v425 int64
		_ = v425
		var v427 int64
		_ = v427
		var v429 int32
		_ = v429
		var v433 int64
		_ = v433
		var v434 int64
		_ = v434
		var v436 int64
		_ = v436
		var v440 int64
		_ = v440
		var v442 int64
		_ = v442
		var v446 int64
		_ = v446
		var v448 int64
		_ = v448
		var v452 int64
		_ = v452
		var v454 int64
		_ = v454
		var v458 int64
		_ = v458
		var v460 int64
		_ = v460
		var v464 int64
		_ = v464
		var v466 int64
		_ = v466
		var v470 int64
		_ = v470
		var v472 int64
		_ = v472
		var v476 int64
		_ = v476
		v4 = int64(0)
		v9 = m.G0
		v11 = v9 - int64(144)
		m.G0 = v11
		if base.GuardedLinearMemory {
			if uint64(v11+int64(34)) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(34)) > memSize-8 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(v11+int64(34)))) = v4
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(42)) > memSize-8 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(v11+int64(42)))) = v4
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(50)) > memSize-8 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(v11+int64(50)))) = v4
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(55)) > memSize-8 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(v11+int64(55)))) = v4
		if base.GuardedLinearMemory {
			if uint64(v11) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 34 || uint64(v11) > memSize-34 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(v11)+26)) = v4
		v31 = int32(78)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 21 || uint64(v11) > memSize-21 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v11)+20)) = uint8(v31)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 20 || uint64(v11) > memSize-20 {
				goto trapMem
			}
		}
		*(*int32)(unsafe.Add(mBase, uint64(v11)+16)) = int32(0)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, uint64(v11)+8)) = v4
		v37 = int32(31)
		v38 = l1 & v37
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 22 || uint64(v11) > memSize-22 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v11)+21)) = uint8(v38)
		v43 = int32(base.Ui32(l1)>>(uint(int32(22))%32)) & int32(3)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 72 || uint64(v11) > memSize-72 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v11)+71)) = uint8(v43)
		v48 = int32(base.Ui32(l1)>>(uint(int32(16))%32)) & v37
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 24 || uint64(v11) > memSize-24 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v11)+23)) = uint8(v48)
		v53 = int32(base.Ui32(l1)>>(uint(int32(5))%32)) & v37
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 23 || uint64(v11) > memSize-23 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v11)+22)) = uint8(v53)
		v58 = int32(base.Ui32(l1)>>(uint(int32(30))%32)) & int32(1)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 73 || uint64(v11) > memSize-73 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v11)+72)) = uint8(v58)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 25 || uint64(v11) > memSize-25 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v11)+24)) = uint8(v58)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 26 || uint64(v11) > memSize-26 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v11)+25)) = uint8(v43)
		v63 = l1 & int32(536870912)
		v67 = int32(base.Ui32(l1)>>(uint(int32(12))%32)) & v37
		switch v67 - int32(7) {
		case 0:
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v11)+8)) = int64(-1)
			v73 = int32(base.Ui32(v63) >> (uint(int32(29)) % 32))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 27 || uint64(v11) > memSize-27 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v11)+26)) = uint8(v73)
			if l2&int32(1) != 0 {
				v77 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 25 || uint64(v11) > memSize-25 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v11)+24)) = uint8(v77)
				v79 = int64(-1)
				if v43 == int32(3) {
					v89 = v79
				} else {
					v89 = v79<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v43)%32)))%64) ^ v79
				}
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v11)+8)) = v89
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(56)) > memSize-8 {
						goto trapMem
					}
				}
				v395 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(56))))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(128)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v11+int64(128)))) = v395
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(48)) > memSize-8 {
						goto trapMem
					}
				}
				v401 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(48))))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(120)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v11+int64(120)))) = v401
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(40)) > memSize-8 {
						goto trapMem
					}
				}
				v407 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(40))))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(112)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v11+int64(112)))) = v407
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(32)) > memSize-8 {
						goto trapMem
					}
				}
				v413 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(32))))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(104)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v11+int64(104)))) = v413
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(24)) > memSize-8 {
						goto trapMem
					}
				}
				v419 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(24))))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(96)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v11+int64(96)))) = v419
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(16)) > memSize-8 {
						goto trapMem
					}
				}
				v425 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(16))))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(88)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v11+int64(88)))) = v425
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
						goto trapMem
					}
				}
				v427 = *(*int64)(unsafe.Add(mBase, uint64(v11)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 88 || uint64(v11) > memSize-88 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v11)+80)) = v427
				v429 = int32(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(v11) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v11)+136)) = uint8(v429)
				v433 = v11 + int64(80)
			} else {
				if v43 != int32(3) {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(56)) > memSize-8 {
							goto trapMem
						}
					}
					v395 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(56))))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(128)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v11+int64(128)))) = v395
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(48)) > memSize-8 {
							goto trapMem
						}
					}
					v401 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(48))))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(120)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v11+int64(120)))) = v401
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(40)) > memSize-8 {
							goto trapMem
						}
					}
					v407 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(40))))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(112)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v11+int64(112)))) = v407
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(32)) > memSize-8 {
							goto trapMem
						}
					}
					v413 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(32))))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(104)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v11+int64(104)))) = v413
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(24)) > memSize-8 {
							goto trapMem
						}
					}
					v419 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(24))))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(96)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v11+int64(96)))) = v419
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(16)) > memSize-8 {
							goto trapMem
						}
					}
					v425 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(16))))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(88)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v11+int64(88)))) = v425
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
							goto trapMem
						}
					}
					v427 = *(*int64)(unsafe.Add(mBase, uint64(v11)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 88 || uint64(v11) > memSize-88 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(v11)+80)) = v427
					v429 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(v11) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v11)+136)) = uint8(v429)
					v433 = v11 + int64(80)
				} else {
					if v58 != 0 {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(56)) > memSize-8 {
								goto trapMem
							}
						}
						v395 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(56))))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(128)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v11+int64(128)))) = v395
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(48)) > memSize-8 {
								goto trapMem
							}
						}
						v401 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(48))))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(120)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v11+int64(120)))) = v401
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(40)) > memSize-8 {
								goto trapMem
							}
						}
						v407 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(40))))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(112)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v11+int64(112)))) = v407
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(32)) > memSize-8 {
								goto trapMem
							}
						}
						v413 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(32))))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(104)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v11+int64(104)))) = v413
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(24)) > memSize-8 {
								goto trapMem
							}
						}
						v419 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(24))))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(96)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v11+int64(96)))) = v419
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(16)) > memSize-8 {
								goto trapMem
							}
						}
						v425 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(16))))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(88)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v11+int64(88)))) = v425
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
								goto trapMem
							}
						}
						v427 = *(*int64)(unsafe.Add(mBase, uint64(v11)+8))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 88 || uint64(v11) > memSize-88 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v11)+80)) = v427
						v429 = int32(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(v11) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v11)+136)) = uint8(v429)
						v433 = v11 + int64(80)
					} else {
						v433 = int64(948248)
					}
				}
			}
			if base.GuardedLinearMemory {
				if uint64(v433) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v433) > memSize-8 {
					goto trapMem
				}
			}
			v434 = *(*int64)(unsafe.Add(mBase, uint64(v433)))
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0))) = v434
			v436 = int64(56)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v433+v436) > memSize-8 {
					goto trapMem
				}
			}
			v440 = *(*int64)(unsafe.Add(mBase, uint64(v433+v436)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v436) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v436))) = v440
			v442 = int64(48)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v433+v442) > memSize-8 {
					goto trapMem
				}
			}
			v446 = *(*int64)(unsafe.Add(mBase, uint64(v433+v442)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v442) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v442))) = v446
			v448 = int64(40)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v433+v448) > memSize-8 {
					goto trapMem
				}
			}
			v452 = *(*int64)(unsafe.Add(mBase, uint64(v433+v448)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v448) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v448))) = v452
			v454 = int64(32)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v433+v454) > memSize-8 {
					goto trapMem
				}
			}
			v458 = *(*int64)(unsafe.Add(mBase, uint64(v433+v454)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v454) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v454))) = v458
			v460 = int64(24)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v433+v460) > memSize-8 {
					goto trapMem
				}
			}
			v464 = *(*int64)(unsafe.Add(mBase, uint64(v433+v460)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v460) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v460))) = v464
			v466 = int64(16)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v433+v466) > memSize-8 {
					goto trapMem
				}
			}
			v470 = *(*int64)(unsafe.Add(mBase, uint64(v433+v466)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v466) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v466))) = v470
			v472 = int64(8)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v433+v472) > memSize-8 {
					goto trapMem
				}
			}
			v476 = *(*int64)(unsafe.Add(mBase, uint64(v433+v472)))
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v472) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+v472))) = v476
		default:
			v133 = int64(0)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0))) = v133
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v133
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v133
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v133
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v133
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v133
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v133
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v133
		case 11, 13:
			if v43 != int32(3) {
				v96 = int32(0)
				if base.B2i32(v63 == v96)&base.B2i32(v67 == int32(18)) == v96 {
					v163 = int32(80)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 21 || uint64(v11) > memSize-21 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v11)+20)) = uint8(v163)
					if v63 != 0 {
						v168 = int32(0)
					} else {
						v168 = int32(3)
					}
					if v67 == int32(18) {
						v171 = int32(1)
					} else {
						v171 = v168
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 27 || uint64(v11) > memSize-27 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v11)+26)) = uint8(v171)
					if l2&int32(1) != 0 {
						v175 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 25 || uint64(v11) > memSize-25 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v11)+24)) = uint8(v175)
						v178 = v171 | int32(8)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 27 || uint64(v11) > memSize-27 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v11)+26)) = uint8(v178)
						v180 = int64(-1)
						if base.Ui32(int32(1)) < base.Ui32(v43) {
							v190 = v180
						} else {
							v190 = v180<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(v43)%32)))%64) ^ v180
						}
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v11)+8)) = v190
					} else {
						v193 = v11 + int64(8)
						v194 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 21 || uint64(v193) > memSize-21 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v193)+20)) = uint8(v194)
						v199 = int32(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 18 || uint64(v193) > memSize-18 {
								goto trapMem
							}
						}
						v200 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v193)+17)))
						v202 = v200 & int32(3)
						v207 = int32(-1)
						v210 = int32(int64(v207<<(uint(v202)%32)) ^ int64(v207))
						v213 = int32(int64(int32(base.Ui32(v199)>>(uint(v202)%32))<<(uint(v199)%32)<<(uint(v202)%32)) | int64(v210&v199))
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 17 || uint64(v193) > memSize-17 {
								goto trapMem
							}
						}
						v214 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v193)+16)))
						if v214 == v194 {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 30 || uint64(v193) > memSize-30 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+29)) = uint8(v213)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 22 || uint64(v193) > memSize-22 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+21)) = uint8(v213)
							v219 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 29 || uint64(v193) > memSize-29 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+28)) = uint8(v219)
							v221 = int32(2)
							v225 = int32(1)
							v228 = int32(int64(v210&v221) + int64(int32(base.Ui32(v221)>>(uint(v202)%32))<<(uint(v225)%32)<<(uint(v202)%32)))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 31 || uint64(v193) > memSize-31 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+30)) = uint8(v228)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 23 || uint64(v193) > memSize-23 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+22)) = uint8(v228)
							v231 = int32(3)
							v238 = int32(int64(v210&v231) + int64(int32(base.Ui32(v231)>>(uint(v202)%32))<<(uint(v225)%32)<<(uint(v202)%32)))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 32 || uint64(v193) > memSize-32 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+31)) = uint8(v238)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 24 || uint64(v193) > memSize-24 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+23)) = uint8(v238)
							v241 = int32(4)
							v248 = int32(int64(v210&v241) + int64(int32(base.Ui32(v241)>>(uint(v202)%32))<<(uint(v225)%32)<<(uint(v202)%32)))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 33 || uint64(v193) > memSize-33 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+32)) = uint8(v248)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 25 || uint64(v193) > memSize-25 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+24)) = uint8(v248)
							v251 = int32(5)
							v258 = int32(int64(v210&v251) + int64(int32(base.Ui32(v251)>>(uint(v202)%32))<<(uint(v225)%32)<<(uint(v202)%32)))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 34 || uint64(v193) > memSize-34 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+33)) = uint8(v258)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 26 || uint64(v193) > memSize-26 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+25)) = uint8(v258)
							v261 = int32(6)
							v268 = int32(int64(v210&v261) + int64(int32(base.Ui32(v261)>>(uint(v202)%32))<<(uint(v225)%32)<<(uint(v202)%32)))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 35 || uint64(v193) > memSize-35 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+34)) = uint8(v268)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 27 || uint64(v193) > memSize-27 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+26)) = uint8(v268)
							v276 = int32(int64(int32(base.Ui32(int32(7))>>(uint(v202)%32))<<(uint(v225)%32)<<(uint(v202)%32)) + int64(v210))
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 36 || uint64(v193) > memSize-36 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+35)) = uint8(v276)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 28 || uint64(v193) > memSize-28 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+27)) = uint8(v276)
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 29 || uint64(v193) > memSize-29 {
									goto trapMem
								}
							}
							*(*int64)(unsafe.Add(mBase, uint64(v193)+21)) = int64(1154898448055730689)
							v281 = int32(16)
							v282 = v213 + v281
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 30 || uint64(v193) > memSize-30 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+29)) = uint8(v282)
							v284 = int32(2)
							v288 = int32(1)
							v293 = int32(int64(v210&v284)+int64(int32(base.Ui32(v284)>>(uint(v202)%32))<<(uint(v288)%32)<<(uint(v202)%32))) + v281
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 31 || uint64(v193) > memSize-31 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+30)) = uint8(v293)
							v295 = int32(3)
							v304 = int32(int64(v210&v295)+int64(int32(base.Ui32(v295)>>(uint(v202)%32))<<(uint(v288)%32)<<(uint(v202)%32))) + v281
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 32 || uint64(v193) > memSize-32 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+31)) = uint8(v304)
							v306 = int32(4)
							v315 = int32(int64(v210&v306)+int64(int32(base.Ui32(v306)>>(uint(v202)%32))<<(uint(v288)%32)<<(uint(v202)%32))) + v281
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 33 || uint64(v193) > memSize-33 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+32)) = uint8(v315)
							v317 = int32(5)
							v326 = int32(int64(v210&v317)+int64(int32(base.Ui32(v317)>>(uint(v202)%32))<<(uint(v288)%32)<<(uint(v202)%32))) + v281
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 34 || uint64(v193) > memSize-34 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+33)) = uint8(v326)
							v328 = int32(6)
							v337 = int32(int64(v210&v328)+int64(int32(base.Ui32(v328)>>(uint(v202)%32))<<(uint(v288)%32)<<(uint(v202)%32))) + v281
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 35 || uint64(v193) > memSize-35 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+34)) = uint8(v337)
							v346 = int32(int64(int32(base.Ui32(int32(7))>>(uint(v202)%32))<<(uint(v288)%32)<<(uint(v202)%32))+int64(v210)) + v281
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 36 || uint64(v193) > memSize-36 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v193)+35)) = uint8(v346)
						}
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(v11) > memSize-16 {
							goto trapMem
						}
					}
					v350 = *(*int64)(unsafe.Add(mBase, uint64(v11)+8))
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v350
					v352 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 57 || uint64(l0) > memSize-57 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+56)) = uint8(v352)
					v354 = int64(48)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+int64(56)) > memSize-8 {
							goto trapMem
						}
					}
					v358 = *(*int64)(unsafe.Add(mBase, uint64(v11+int64(56))))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v354) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+v354))) = v358
					v360 = int64(40)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+v354) > memSize-8 {
							goto trapMem
						}
					}
					v364 = *(*int64)(unsafe.Add(mBase, uint64(v11+v354)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v360) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+v360))) = v364
					v366 = int64(32)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+v360) > memSize-8 {
							goto trapMem
						}
					}
					v370 = *(*int64)(unsafe.Add(mBase, uint64(v11+v360)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v366) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+v366))) = v370
					v372 = int64(24)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+v366) > memSize-8 {
							goto trapMem
						}
					}
					v376 = *(*int64)(unsafe.Add(mBase, uint64(v11+v366)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v372) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+v372))) = v376
					v378 = int64(16)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+v372) > memSize-8 {
							goto trapMem
						}
					}
					v382 = *(*int64)(unsafe.Add(mBase, uint64(v11+v372)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+v378) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+v378))) = v382
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(v11+v378) > memSize-8 {
							goto trapMem
						}
					}
					v388 = *(*int64)(unsafe.Add(mBase, uint64(v11+v378)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v388
				} else {
					v103 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v103
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v103
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v103
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v103
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v103
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v103
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v103
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v103
				}
			} else {
				v103 = int64(0)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0))) = v103
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v103
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v103
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v103
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v103
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v103
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v103
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v103
			}
		}
		m.G0 = v11 + int64(144)
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15922(m *base.Module, l0 int64, l1 int32, l2 int32) {
	{
		mBase := m.M
		_ = mBase
		var v21 int64
		_ = v21
		var v23 int64
		_ = v23
		var v28 int32
		_ = v28
		var v30 int32
		_ = v30
		var v34 int32
		_ = v34
		var v39 int64
		_ = v39
		var v69 int32
		_ = v69
		var v73 int32
		_ = v73
		var v82 int32
		_ = v82
		var v83 int32
		_ = v83
		var v84 int32
		_ = v84
		var v86 int32
		_ = v86
		var v88 int32
		_ = v88
		var v90 int32
		_ = v90
		var v93 int64
		_ = v93
		var v125 int32
		_ = v125
		var v133 int32
		_ = v133
		var v142 int32
		_ = v142
		var v144 int32
		_ = v144
		var v145 int32
		_ = v145
		var v146 int32
		_ = v146
		var v147 int32
		_ = v147
		var v148 int32
		_ = v148
		var v151 int32
		_ = v151
		var v152 int32
		_ = v152
		var v153 int32
		_ = v153
		var v156 int32
		_ = v156
		var v157 int32
		_ = v157
		var v160 int32
		_ = v160
		var v163 int32
		_ = v163
		var v166 int32
		_ = v166
		var v169 int32
		_ = v169
		var v172 int32
		_ = v172
		var v173 int32
		_ = v173
		var v177 int32
		_ = v177
		var v180 int32
		_ = v180
		var v181 int32
		_ = v181
		var v183 int32
		_ = v183
		var v185 int64
		_ = v185
		var v195 int64
		_ = v195
		var v197 int64
		_ = v197
		var v233 int32
		_ = v233
		var v235 int64
		_ = v235
		var v245 int64
		_ = v245
		var v248 int64
		_ = v248
		var v249 int32
		_ = v249
		var v250 int64
		_ = v250
		var v254 int32
		_ = v254
		var v260 int32
		_ = v260
		var v264 int32
		_ = v264
		var v284 int32
		_ = v284
		v21 = m.G0
		v23 = v21 - int64(32)
		m.G0 = v23
		v28 = int32(base.Ui32(l1)>>(uint(int32(22))%32)) & int32(3)
		if base.GuardedLinearMemory {
			if uint64(v23) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 24 || uint64(v23) > memSize-24 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v23)+23)) = uint8(v28)
		v30 = int32(1)
		v34 = int32(base.Ui32(l1)>>(uint(int32(30))%32)) & v30
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 25 || uint64(v23) > memSize-25 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v23)+24)) = uint8(v34)
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
				goto trapMem
			}
		}
		*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v34)
		if l1&int32(536870912) != 0 {
			v39 = int64(0)
			if base.GuardedLinearMemory {
				if uint64(l0) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0))) = v39
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v39
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v39
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v39
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v39
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v39
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v39
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v39
		} else {
			v69 = int32(81)
			v73 = int32(base.Ui32(l1)>>(uint(int32(12))%32)) & int32(15)
			switch v73 - int32(3) {
			case 0:
				v82 = v30
				v83 = int32(1)
				v84 = v69
				v86 = int32(base.Ui32(l1) >> (uint(int32(16)) % 32))
				v88 = l1 & int32(2097152)
				v90 = l1 & int32(2048)
				switch v28 - int32(1) {
				case 0:
					v125 = int32(20)
					if v90 != 0 {
						v133 = int32(4)
					} else {
						v133 = int32(0)
					}
					v144 = v86 & int32(15)
					v145 = int32(base.Ui32(l1)>>(uint(v125)%32))&int32(1) | (int32(base.Ui32(v88)>>(uint(v125)%32)) | v133)
					v146 = int32(31)
					v147 = l1 & v146
					v148 = int32(5)
					v151 = int32(base.Ui32(l1)>>(uint(v148)%32)) & v146
					v152 = v145 << (uint(v28) % 32)
					v153 = int32(-1)
					v156 = int32(int64(v153<<(uint(v28)%32)) ^ int64(v153))
					v157 = int32(int64(v152) + int64(v156))
					v160 = int32(int64(v156&int32(6)) + int64(v152))
					v163 = int32(int64(v156&v148) + int64(v152))
					v166 = int32(int64(v156&int32(4)) + int64(v152))
					v169 = int32(int64(v156&int32(3)) + int64(v152))
					v172 = int32(int64(v156&int32(2)) + int64(v152))
					v173 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)) = uint8(v173)
					v177 = int32(int64(v156&v173) + int64(v152))
					if v82 == int32(0) {
						if l2&int32(1) == int32(0) {
							v248 = int64(-1)
							v249 = int32(0)
						} else {
							v233 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v233)
							v235 = int64(-1)
							if v28 == int32(3) {
								v245 = v235
							} else {
								v245 = v235<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v28)%32)))%64) ^ v235
							}
							v248 = v245
							v249 = int32(0)
						}
					} else {
						v180 = int32(1)
						v181 = l2 ^ v180
						v183 = v181 & v180
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v183)
						v185 = int64(-1)
						if base.Ui32(v180) < base.Ui32(v28) {
							v195 = v185
						} else {
							v195 = v185<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(v28)%32)))%64) ^ v185
						}
						v248 = v195
						v249 = v181 & v34
					}
					v250 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 27 || uint64(l0) > memSize-27 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+19)) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 19 || uint64(l0) > memSize-19 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+18)) = uint8(v83)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 18 || uint64(l0) > memSize-18 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+17)) = uint8(v28)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
							goto trapMem
						}
					}
					v254 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(l0) > memSize-17 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+16)) = uint8(v254)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+15)) = uint8(v144)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 15 || uint64(l0) > memSize-15 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+14)) = uint8(v151)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 14 || uint64(l0) > memSize-14 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+13)) = uint8(v147)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(l0) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+12)) = uint8(v84)
					v260 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 12 || uint64(l0) > memSize-12 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+10)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 10 || uint64(l0) > memSize-10 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+8)) = uint16(v249)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v248
					v264 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 57 || uint64(l0) > memSize-57 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+56)) = uint8(v264)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 55 || uint64(l0) > memSize-55 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+53)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 53 || uint64(l0) > memSize-53 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+52)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 52 || uint64(l0) > memSize-52 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+51)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 51 || uint64(l0) > memSize-51 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+50)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 50 || uint64(l0) > memSize-50 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+49)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 49 || uint64(l0) > memSize-49 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+48)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 48 || uint64(l0) > memSize-48 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+47)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 47 || uint64(l0) > memSize-47 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+46)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 46 || uint64(l0) > memSize-46 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+45)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 45 || uint64(l0) > memSize-45 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+44)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 44 || uint64(l0) > memSize-44 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+43)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(l0) > memSize-43 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+42)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 42 || uint64(l0) > memSize-42 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+41)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 41 || uint64(l0) > memSize-41 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+40)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 40 || uint64(l0) > memSize-40 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+39)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 39 || uint64(l0) > memSize-39 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+38)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 38 || uint64(l0) > memSize-38 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+37)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					v284 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 37 || uint64(l0) > memSize-37 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+36)) = uint8(v284)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(27)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(27)))) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(l0+int64(35)) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0+int64(35)))) = uint8(v260)
				case 1:
					if v90 != 0 {
						v142 = int32(2)
					} else {
						v142 = int32(0)
					}
					v144 = v86 & int32(31)
					v145 = int32(base.Ui32(v88)>>(uint(int32(21))%32)) | v142
					v146 = int32(31)
					v147 = l1 & v146
					v148 = int32(5)
					v151 = int32(base.Ui32(l1)>>(uint(v148)%32)) & v146
					v152 = v145 << (uint(v28) % 32)
					v153 = int32(-1)
					v156 = int32(int64(v153<<(uint(v28)%32)) ^ int64(v153))
					v157 = int32(int64(v152) + int64(v156))
					v160 = int32(int64(v156&int32(6)) + int64(v152))
					v163 = int32(int64(v156&v148) + int64(v152))
					v166 = int32(int64(v156&int32(4)) + int64(v152))
					v169 = int32(int64(v156&int32(3)) + int64(v152))
					v172 = int32(int64(v156&int32(2)) + int64(v152))
					v173 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)) = uint8(v173)
					v177 = int32(int64(v156&v173) + int64(v152))
					if v82 == int32(0) {
						if l2&int32(1) == int32(0) {
							v248 = int64(-1)
							v249 = int32(0)
						} else {
							v233 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v233)
							v235 = int64(-1)
							if v28 == int32(3) {
								v245 = v235
							} else {
								v245 = v235<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v28)%32)))%64) ^ v235
							}
							v248 = v245
							v249 = int32(0)
						}
					} else {
						v180 = int32(1)
						v181 = l2 ^ v180
						v183 = v181 & v180
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v183)
						v185 = int64(-1)
						if base.Ui32(v180) < base.Ui32(v28) {
							v195 = v185
						} else {
							v195 = v185<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(v28)%32)))%64) ^ v185
						}
						v248 = v195
						v249 = v181 & v34
					}
					v250 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 27 || uint64(l0) > memSize-27 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+19)) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 19 || uint64(l0) > memSize-19 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+18)) = uint8(v83)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 18 || uint64(l0) > memSize-18 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+17)) = uint8(v28)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
							goto trapMem
						}
					}
					v254 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(l0) > memSize-17 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+16)) = uint8(v254)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+15)) = uint8(v144)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 15 || uint64(l0) > memSize-15 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+14)) = uint8(v151)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 14 || uint64(l0) > memSize-14 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+13)) = uint8(v147)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(l0) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+12)) = uint8(v84)
					v260 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 12 || uint64(l0) > memSize-12 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+10)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 10 || uint64(l0) > memSize-10 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+8)) = uint16(v249)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v248
					v264 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 57 || uint64(l0) > memSize-57 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+56)) = uint8(v264)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 55 || uint64(l0) > memSize-55 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+53)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 53 || uint64(l0) > memSize-53 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+52)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 52 || uint64(l0) > memSize-52 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+51)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 51 || uint64(l0) > memSize-51 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+50)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 50 || uint64(l0) > memSize-50 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+49)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 49 || uint64(l0) > memSize-49 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+48)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 48 || uint64(l0) > memSize-48 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+47)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 47 || uint64(l0) > memSize-47 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+46)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 46 || uint64(l0) > memSize-46 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+45)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 45 || uint64(l0) > memSize-45 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+44)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 44 || uint64(l0) > memSize-44 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+43)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(l0) > memSize-43 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+42)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 42 || uint64(l0) > memSize-42 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+41)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 41 || uint64(l0) > memSize-41 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+40)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 40 || uint64(l0) > memSize-40 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+39)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 39 || uint64(l0) > memSize-39 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+38)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 38 || uint64(l0) > memSize-38 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+37)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					v284 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 37 || uint64(l0) > memSize-37 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+36)) = uint8(v284)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(27)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(27)))) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(l0+int64(35)) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0+int64(35)))) = uint8(v260)
				default:
					v197 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v197
				}
			default:
				v93 = int64(0)
				if base.GuardedLinearMemory {
					if uint64(l0) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0))) = v93
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v93
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v93
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v93
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v93
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v93
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v93
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v93
			case 4:
				v82 = v30
				v83 = int32(2)
				v84 = v69
				v86 = int32(base.Ui32(l1) >> (uint(int32(16)) % 32))
				v88 = l1 & int32(2097152)
				v90 = l1 & int32(2048)
				switch v28 - int32(1) {
				case 0:
					v125 = int32(20)
					if v90 != 0 {
						v133 = int32(4)
					} else {
						v133 = int32(0)
					}
					v144 = v86 & int32(15)
					v145 = int32(base.Ui32(l1)>>(uint(v125)%32))&int32(1) | (int32(base.Ui32(v88)>>(uint(v125)%32)) | v133)
					v146 = int32(31)
					v147 = l1 & v146
					v148 = int32(5)
					v151 = int32(base.Ui32(l1)>>(uint(v148)%32)) & v146
					v152 = v145 << (uint(v28) % 32)
					v153 = int32(-1)
					v156 = int32(int64(v153<<(uint(v28)%32)) ^ int64(v153))
					v157 = int32(int64(v152) + int64(v156))
					v160 = int32(int64(v156&int32(6)) + int64(v152))
					v163 = int32(int64(v156&v148) + int64(v152))
					v166 = int32(int64(v156&int32(4)) + int64(v152))
					v169 = int32(int64(v156&int32(3)) + int64(v152))
					v172 = int32(int64(v156&int32(2)) + int64(v152))
					v173 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)) = uint8(v173)
					v177 = int32(int64(v156&v173) + int64(v152))
					if v82 == int32(0) {
						if l2&int32(1) == int32(0) {
							v248 = int64(-1)
							v249 = int32(0)
						} else {
							v233 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v233)
							v235 = int64(-1)
							if v28 == int32(3) {
								v245 = v235
							} else {
								v245 = v235<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v28)%32)))%64) ^ v235
							}
							v248 = v245
							v249 = int32(0)
						}
					} else {
						v180 = int32(1)
						v181 = l2 ^ v180
						v183 = v181 & v180
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v183)
						v185 = int64(-1)
						if base.Ui32(v180) < base.Ui32(v28) {
							v195 = v185
						} else {
							v195 = v185<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(v28)%32)))%64) ^ v185
						}
						v248 = v195
						v249 = v181 & v34
					}
					v250 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 27 || uint64(l0) > memSize-27 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+19)) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 19 || uint64(l0) > memSize-19 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+18)) = uint8(v83)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 18 || uint64(l0) > memSize-18 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+17)) = uint8(v28)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
							goto trapMem
						}
					}
					v254 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(l0) > memSize-17 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+16)) = uint8(v254)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+15)) = uint8(v144)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 15 || uint64(l0) > memSize-15 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+14)) = uint8(v151)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 14 || uint64(l0) > memSize-14 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+13)) = uint8(v147)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(l0) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+12)) = uint8(v84)
					v260 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 12 || uint64(l0) > memSize-12 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+10)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 10 || uint64(l0) > memSize-10 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+8)) = uint16(v249)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v248
					v264 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 57 || uint64(l0) > memSize-57 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+56)) = uint8(v264)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 55 || uint64(l0) > memSize-55 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+53)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 53 || uint64(l0) > memSize-53 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+52)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 52 || uint64(l0) > memSize-52 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+51)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 51 || uint64(l0) > memSize-51 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+50)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 50 || uint64(l0) > memSize-50 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+49)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 49 || uint64(l0) > memSize-49 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+48)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 48 || uint64(l0) > memSize-48 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+47)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 47 || uint64(l0) > memSize-47 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+46)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 46 || uint64(l0) > memSize-46 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+45)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 45 || uint64(l0) > memSize-45 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+44)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 44 || uint64(l0) > memSize-44 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+43)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(l0) > memSize-43 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+42)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 42 || uint64(l0) > memSize-42 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+41)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 41 || uint64(l0) > memSize-41 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+40)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 40 || uint64(l0) > memSize-40 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+39)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 39 || uint64(l0) > memSize-39 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+38)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 38 || uint64(l0) > memSize-38 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+37)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					v284 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 37 || uint64(l0) > memSize-37 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+36)) = uint8(v284)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(27)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(27)))) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(l0+int64(35)) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0+int64(35)))) = uint8(v260)
				case 1:
					if v90 != 0 {
						v142 = int32(2)
					} else {
						v142 = int32(0)
					}
					v144 = v86 & int32(31)
					v145 = int32(base.Ui32(v88)>>(uint(int32(21))%32)) | v142
					v146 = int32(31)
					v147 = l1 & v146
					v148 = int32(5)
					v151 = int32(base.Ui32(l1)>>(uint(v148)%32)) & v146
					v152 = v145 << (uint(v28) % 32)
					v153 = int32(-1)
					v156 = int32(int64(v153<<(uint(v28)%32)) ^ int64(v153))
					v157 = int32(int64(v152) + int64(v156))
					v160 = int32(int64(v156&int32(6)) + int64(v152))
					v163 = int32(int64(v156&v148) + int64(v152))
					v166 = int32(int64(v156&int32(4)) + int64(v152))
					v169 = int32(int64(v156&int32(3)) + int64(v152))
					v172 = int32(int64(v156&int32(2)) + int64(v152))
					v173 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)) = uint8(v173)
					v177 = int32(int64(v156&v173) + int64(v152))
					if v82 == int32(0) {
						if l2&int32(1) == int32(0) {
							v248 = int64(-1)
							v249 = int32(0)
						} else {
							v233 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v233)
							v235 = int64(-1)
							if v28 == int32(3) {
								v245 = v235
							} else {
								v245 = v235<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v28)%32)))%64) ^ v235
							}
							v248 = v245
							v249 = int32(0)
						}
					} else {
						v180 = int32(1)
						v181 = l2 ^ v180
						v183 = v181 & v180
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v183)
						v185 = int64(-1)
						if base.Ui32(v180) < base.Ui32(v28) {
							v195 = v185
						} else {
							v195 = v185<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(v28)%32)))%64) ^ v185
						}
						v248 = v195
						v249 = v181 & v34
					}
					v250 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 27 || uint64(l0) > memSize-27 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+19)) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 19 || uint64(l0) > memSize-19 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+18)) = uint8(v83)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 18 || uint64(l0) > memSize-18 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+17)) = uint8(v28)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
							goto trapMem
						}
					}
					v254 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(l0) > memSize-17 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+16)) = uint8(v254)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+15)) = uint8(v144)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 15 || uint64(l0) > memSize-15 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+14)) = uint8(v151)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 14 || uint64(l0) > memSize-14 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+13)) = uint8(v147)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(l0) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+12)) = uint8(v84)
					v260 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 12 || uint64(l0) > memSize-12 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+10)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 10 || uint64(l0) > memSize-10 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+8)) = uint16(v249)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v248
					v264 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 57 || uint64(l0) > memSize-57 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+56)) = uint8(v264)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 55 || uint64(l0) > memSize-55 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+53)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 53 || uint64(l0) > memSize-53 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+52)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 52 || uint64(l0) > memSize-52 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+51)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 51 || uint64(l0) > memSize-51 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+50)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 50 || uint64(l0) > memSize-50 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+49)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 49 || uint64(l0) > memSize-49 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+48)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 48 || uint64(l0) > memSize-48 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+47)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 47 || uint64(l0) > memSize-47 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+46)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 46 || uint64(l0) > memSize-46 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+45)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 45 || uint64(l0) > memSize-45 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+44)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 44 || uint64(l0) > memSize-44 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+43)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(l0) > memSize-43 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+42)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 42 || uint64(l0) > memSize-42 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+41)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 41 || uint64(l0) > memSize-41 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+40)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 40 || uint64(l0) > memSize-40 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+39)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 39 || uint64(l0) > memSize-39 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+38)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 38 || uint64(l0) > memSize-38 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+37)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					v284 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 37 || uint64(l0) > memSize-37 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+36)) = uint8(v284)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(27)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(27)))) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(l0+int64(35)) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0+int64(35)))) = uint8(v260)
				default:
					v197 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v197
				}
			case 8:
				v82 = v30
				v83 = int32(0)
				v84 = v69
				v86 = int32(base.Ui32(l1) >> (uint(int32(16)) % 32))
				v88 = l1 & int32(2097152)
				v90 = l1 & int32(2048)
				switch v28 - int32(1) {
				case 0:
					v125 = int32(20)
					if v90 != 0 {
						v133 = int32(4)
					} else {
						v133 = int32(0)
					}
					v144 = v86 & int32(15)
					v145 = int32(base.Ui32(l1)>>(uint(v125)%32))&int32(1) | (int32(base.Ui32(v88)>>(uint(v125)%32)) | v133)
					v146 = int32(31)
					v147 = l1 & v146
					v148 = int32(5)
					v151 = int32(base.Ui32(l1)>>(uint(v148)%32)) & v146
					v152 = v145 << (uint(v28) % 32)
					v153 = int32(-1)
					v156 = int32(int64(v153<<(uint(v28)%32)) ^ int64(v153))
					v157 = int32(int64(v152) + int64(v156))
					v160 = int32(int64(v156&int32(6)) + int64(v152))
					v163 = int32(int64(v156&v148) + int64(v152))
					v166 = int32(int64(v156&int32(4)) + int64(v152))
					v169 = int32(int64(v156&int32(3)) + int64(v152))
					v172 = int32(int64(v156&int32(2)) + int64(v152))
					v173 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)) = uint8(v173)
					v177 = int32(int64(v156&v173) + int64(v152))
					if v82 == int32(0) {
						if l2&int32(1) == int32(0) {
							v248 = int64(-1)
							v249 = int32(0)
						} else {
							v233 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v233)
							v235 = int64(-1)
							if v28 == int32(3) {
								v245 = v235
							} else {
								v245 = v235<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v28)%32)))%64) ^ v235
							}
							v248 = v245
							v249 = int32(0)
						}
					} else {
						v180 = int32(1)
						v181 = l2 ^ v180
						v183 = v181 & v180
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v183)
						v185 = int64(-1)
						if base.Ui32(v180) < base.Ui32(v28) {
							v195 = v185
						} else {
							v195 = v185<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(v28)%32)))%64) ^ v185
						}
						v248 = v195
						v249 = v181 & v34
					}
					v250 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 27 || uint64(l0) > memSize-27 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+19)) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 19 || uint64(l0) > memSize-19 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+18)) = uint8(v83)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 18 || uint64(l0) > memSize-18 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+17)) = uint8(v28)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
							goto trapMem
						}
					}
					v254 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(l0) > memSize-17 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+16)) = uint8(v254)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+15)) = uint8(v144)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 15 || uint64(l0) > memSize-15 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+14)) = uint8(v151)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 14 || uint64(l0) > memSize-14 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+13)) = uint8(v147)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(l0) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+12)) = uint8(v84)
					v260 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 12 || uint64(l0) > memSize-12 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+10)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 10 || uint64(l0) > memSize-10 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+8)) = uint16(v249)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v248
					v264 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 57 || uint64(l0) > memSize-57 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+56)) = uint8(v264)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 55 || uint64(l0) > memSize-55 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+53)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 53 || uint64(l0) > memSize-53 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+52)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 52 || uint64(l0) > memSize-52 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+51)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 51 || uint64(l0) > memSize-51 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+50)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 50 || uint64(l0) > memSize-50 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+49)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 49 || uint64(l0) > memSize-49 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+48)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 48 || uint64(l0) > memSize-48 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+47)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 47 || uint64(l0) > memSize-47 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+46)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 46 || uint64(l0) > memSize-46 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+45)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 45 || uint64(l0) > memSize-45 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+44)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 44 || uint64(l0) > memSize-44 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+43)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(l0) > memSize-43 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+42)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 42 || uint64(l0) > memSize-42 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+41)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 41 || uint64(l0) > memSize-41 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+40)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 40 || uint64(l0) > memSize-40 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+39)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 39 || uint64(l0) > memSize-39 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+38)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 38 || uint64(l0) > memSize-38 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+37)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					v284 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 37 || uint64(l0) > memSize-37 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+36)) = uint8(v284)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(27)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(27)))) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(l0+int64(35)) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0+int64(35)))) = uint8(v260)
				case 1:
					if v90 != 0 {
						v142 = int32(2)
					} else {
						v142 = int32(0)
					}
					v144 = v86 & int32(31)
					v145 = int32(base.Ui32(v88)>>(uint(int32(21))%32)) | v142
					v146 = int32(31)
					v147 = l1 & v146
					v148 = int32(5)
					v151 = int32(base.Ui32(l1)>>(uint(v148)%32)) & v146
					v152 = v145 << (uint(v28) % 32)
					v153 = int32(-1)
					v156 = int32(int64(v153<<(uint(v28)%32)) ^ int64(v153))
					v157 = int32(int64(v152) + int64(v156))
					v160 = int32(int64(v156&int32(6)) + int64(v152))
					v163 = int32(int64(v156&v148) + int64(v152))
					v166 = int32(int64(v156&int32(4)) + int64(v152))
					v169 = int32(int64(v156&int32(3)) + int64(v152))
					v172 = int32(int64(v156&int32(2)) + int64(v152))
					v173 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)) = uint8(v173)
					v177 = int32(int64(v156&v173) + int64(v152))
					if v82 == int32(0) {
						if l2&int32(1) == int32(0) {
							v248 = int64(-1)
							v249 = int32(0)
						} else {
							v233 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v233)
							v235 = int64(-1)
							if v28 == int32(3) {
								v245 = v235
							} else {
								v245 = v235<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v28)%32)))%64) ^ v235
							}
							v248 = v245
							v249 = int32(0)
						}
					} else {
						v180 = int32(1)
						v181 = l2 ^ v180
						v183 = v181 & v180
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v183)
						v185 = int64(-1)
						if base.Ui32(v180) < base.Ui32(v28) {
							v195 = v185
						} else {
							v195 = v185<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(v28)%32)))%64) ^ v185
						}
						v248 = v195
						v249 = v181 & v34
					}
					v250 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 27 || uint64(l0) > memSize-27 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+19)) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 19 || uint64(l0) > memSize-19 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+18)) = uint8(v83)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 18 || uint64(l0) > memSize-18 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+17)) = uint8(v28)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
							goto trapMem
						}
					}
					v254 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(l0) > memSize-17 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+16)) = uint8(v254)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+15)) = uint8(v144)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 15 || uint64(l0) > memSize-15 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+14)) = uint8(v151)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 14 || uint64(l0) > memSize-14 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+13)) = uint8(v147)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(l0) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+12)) = uint8(v84)
					v260 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 12 || uint64(l0) > memSize-12 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+10)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 10 || uint64(l0) > memSize-10 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+8)) = uint16(v249)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v248
					v264 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 57 || uint64(l0) > memSize-57 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+56)) = uint8(v264)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 55 || uint64(l0) > memSize-55 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+53)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 53 || uint64(l0) > memSize-53 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+52)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 52 || uint64(l0) > memSize-52 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+51)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 51 || uint64(l0) > memSize-51 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+50)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 50 || uint64(l0) > memSize-50 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+49)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 49 || uint64(l0) > memSize-49 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+48)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 48 || uint64(l0) > memSize-48 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+47)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 47 || uint64(l0) > memSize-47 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+46)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 46 || uint64(l0) > memSize-46 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+45)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 45 || uint64(l0) > memSize-45 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+44)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 44 || uint64(l0) > memSize-44 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+43)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(l0) > memSize-43 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+42)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 42 || uint64(l0) > memSize-42 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+41)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 41 || uint64(l0) > memSize-41 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+40)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 40 || uint64(l0) > memSize-40 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+39)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 39 || uint64(l0) > memSize-39 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+38)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 38 || uint64(l0) > memSize-38 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+37)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					v284 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 37 || uint64(l0) > memSize-37 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+36)) = uint8(v284)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(27)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(27)))) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(l0+int64(35)) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0+int64(35)))) = uint8(v260)
				default:
					v197 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v197
				}
			case 9, 10:
				v82 = int32(0)
				v83 = base.B2i32(v73 == int32(13))
				v84 = int32(77)
				v86 = int32(base.Ui32(l1) >> (uint(int32(16)) % 32))
				v88 = l1 & int32(2097152)
				v90 = l1 & int32(2048)
				switch v28 - int32(1) {
				case 0:
					v125 = int32(20)
					if v90 != 0 {
						v133 = int32(4)
					} else {
						v133 = int32(0)
					}
					v144 = v86 & int32(15)
					v145 = int32(base.Ui32(l1)>>(uint(v125)%32))&int32(1) | (int32(base.Ui32(v88)>>(uint(v125)%32)) | v133)
					v146 = int32(31)
					v147 = l1 & v146
					v148 = int32(5)
					v151 = int32(base.Ui32(l1)>>(uint(v148)%32)) & v146
					v152 = v145 << (uint(v28) % 32)
					v153 = int32(-1)
					v156 = int32(int64(v153<<(uint(v28)%32)) ^ int64(v153))
					v157 = int32(int64(v152) + int64(v156))
					v160 = int32(int64(v156&int32(6)) + int64(v152))
					v163 = int32(int64(v156&v148) + int64(v152))
					v166 = int32(int64(v156&int32(4)) + int64(v152))
					v169 = int32(int64(v156&int32(3)) + int64(v152))
					v172 = int32(int64(v156&int32(2)) + int64(v152))
					v173 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)) = uint8(v173)
					v177 = int32(int64(v156&v173) + int64(v152))
					if v82 == int32(0) {
						if l2&int32(1) == int32(0) {
							v248 = int64(-1)
							v249 = int32(0)
						} else {
							v233 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v233)
							v235 = int64(-1)
							if v28 == int32(3) {
								v245 = v235
							} else {
								v245 = v235<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v28)%32)))%64) ^ v235
							}
							v248 = v245
							v249 = int32(0)
						}
					} else {
						v180 = int32(1)
						v181 = l2 ^ v180
						v183 = v181 & v180
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v183)
						v185 = int64(-1)
						if base.Ui32(v180) < base.Ui32(v28) {
							v195 = v185
						} else {
							v195 = v185<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(v28)%32)))%64) ^ v185
						}
						v248 = v195
						v249 = v181 & v34
					}
					v250 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 27 || uint64(l0) > memSize-27 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+19)) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 19 || uint64(l0) > memSize-19 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+18)) = uint8(v83)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 18 || uint64(l0) > memSize-18 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+17)) = uint8(v28)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
							goto trapMem
						}
					}
					v254 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(l0) > memSize-17 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+16)) = uint8(v254)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+15)) = uint8(v144)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 15 || uint64(l0) > memSize-15 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+14)) = uint8(v151)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 14 || uint64(l0) > memSize-14 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+13)) = uint8(v147)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(l0) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+12)) = uint8(v84)
					v260 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 12 || uint64(l0) > memSize-12 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+10)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 10 || uint64(l0) > memSize-10 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+8)) = uint16(v249)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v248
					v264 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 57 || uint64(l0) > memSize-57 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+56)) = uint8(v264)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 55 || uint64(l0) > memSize-55 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+53)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 53 || uint64(l0) > memSize-53 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+52)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 52 || uint64(l0) > memSize-52 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+51)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 51 || uint64(l0) > memSize-51 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+50)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 50 || uint64(l0) > memSize-50 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+49)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 49 || uint64(l0) > memSize-49 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+48)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 48 || uint64(l0) > memSize-48 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+47)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 47 || uint64(l0) > memSize-47 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+46)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 46 || uint64(l0) > memSize-46 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+45)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 45 || uint64(l0) > memSize-45 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+44)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 44 || uint64(l0) > memSize-44 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+43)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(l0) > memSize-43 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+42)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 42 || uint64(l0) > memSize-42 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+41)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 41 || uint64(l0) > memSize-41 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+40)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 40 || uint64(l0) > memSize-40 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+39)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 39 || uint64(l0) > memSize-39 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+38)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 38 || uint64(l0) > memSize-38 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+37)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					v284 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 37 || uint64(l0) > memSize-37 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+36)) = uint8(v284)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(27)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(27)))) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(l0+int64(35)) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0+int64(35)))) = uint8(v260)
				case 1:
					if v90 != 0 {
						v142 = int32(2)
					} else {
						v142 = int32(0)
					}
					v144 = v86 & int32(31)
					v145 = int32(base.Ui32(v88)>>(uint(int32(21))%32)) | v142
					v146 = int32(31)
					v147 = l1 & v146
					v148 = int32(5)
					v151 = int32(base.Ui32(l1)>>(uint(v148)%32)) & v146
					v152 = v145 << (uint(v28) % 32)
					v153 = int32(-1)
					v156 = int32(int64(v153<<(uint(v28)%32)) ^ int64(v153))
					v157 = int32(int64(v152) + int64(v156))
					v160 = int32(int64(v156&int32(6)) + int64(v152))
					v163 = int32(int64(v156&v148) + int64(v152))
					v166 = int32(int64(v156&int32(4)) + int64(v152))
					v169 = int32(int64(v156&int32(3)) + int64(v152))
					v172 = int32(int64(v156&int32(2)) + int64(v152))
					v173 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)) = uint8(v173)
					v177 = int32(int64(v156&v173) + int64(v152))
					if v82 == int32(0) {
						if l2&int32(1) == int32(0) {
							v248 = int64(-1)
							v249 = int32(0)
						} else {
							v233 = int32(0)
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
									goto trapMem
								}
							}
							*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v233)
							v235 = int64(-1)
							if v28 == int32(3) {
								v245 = v235
							} else {
								v245 = v235<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(v28)%32)))%64) ^ v235
							}
							v248 = v245
							v249 = int32(0)
						}
					} else {
						v180 = int32(1)
						v181 = l2 ^ v180
						v183 = v181 & v180
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)) = uint8(v183)
						v185 = int64(-1)
						if base.Ui32(v180) < base.Ui32(v28) {
							v195 = v185
						} else {
							v195 = v185<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(v28)%32)))%64) ^ v185
						}
						v248 = v195
						v249 = v181 & v34
					}
					v250 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 27 || uint64(l0) > memSize-27 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+19)) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 19 || uint64(l0) > memSize-19 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+18)) = uint8(v83)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 18 || uint64(l0) > memSize-18 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+17)) = uint8(v28)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(v23) > memSize-17 {
							goto trapMem
						}
					}
					v254 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+16)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 17 || uint64(l0) > memSize-17 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+16)) = uint8(v254)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+15)) = uint8(v144)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 15 || uint64(l0) > memSize-15 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+14)) = uint8(v151)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 14 || uint64(l0) > memSize-14 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+13)) = uint8(v147)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(l0) > memSize-13 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+12)) = uint8(v84)
					v260 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 12 || uint64(l0) > memSize-12 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+10)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 10 || uint64(l0) > memSize-10 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+8)) = uint16(v249)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v248
					v264 = int32(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 57 || uint64(l0) > memSize-57 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+56)) = uint8(v264)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 55 || uint64(l0) > memSize-55 {
							goto trapMem
						}
					}
					*(*uint16)(unsafe.Add(mBase, uint64(l0)+53)) = uint16(v260)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 53 || uint64(l0) > memSize-53 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+52)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 52 || uint64(l0) > memSize-52 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+51)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 51 || uint64(l0) > memSize-51 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+50)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 50 || uint64(l0) > memSize-50 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+49)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 49 || uint64(l0) > memSize-49 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+48)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 48 || uint64(l0) > memSize-48 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+47)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 47 || uint64(l0) > memSize-47 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+46)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 46 || uint64(l0) > memSize-46 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+45)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 45 || uint64(l0) > memSize-45 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+44)) = uint8(v157)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 44 || uint64(l0) > memSize-44 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+43)) = uint8(v160)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 43 || uint64(l0) > memSize-43 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+42)) = uint8(v163)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 42 || uint64(l0) > memSize-42 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+41)) = uint8(v166)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 41 || uint64(l0) > memSize-41 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+40)) = uint8(v169)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 40 || uint64(l0) > memSize-40 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+39)) = uint8(v172)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 39 || uint64(l0) > memSize-39 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+38)) = uint8(v177)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 38 || uint64(l0) > memSize-38 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+37)) = uint8(v152)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 13 || uint64(v23) > memSize-13 {
							goto trapMem
						}
					}
					v284 = int32(*(*uint8)(unsafe.Add(mBase, uint64(v23)+12)))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 37 || uint64(l0) > memSize-37 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+36)) = uint8(v284)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(27)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(27)))) = v250
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(l0+int64(35)) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0+int64(35)))) = uint8(v260)
				default:
					v197 = int64(0)
					if base.GuardedLinearMemory {
						if uint64(l0) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(56)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(56)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(48)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(48)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(40)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(40)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(32)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(32)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(24)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(24)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(16)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(16)))) = v197
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0+int64(8)) > memSize-8 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0+int64(8)))) = v197
				}
			}
		}
		m.G0 = v23 + int64(32)
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) {
	{
		mBase := m.M
		_ = mBase
		var v2 int32
		_ = v2
		var v3 int32
		_ = v3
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
		var v22 int64
		_ = v22
		var v24 int32
		_ = v24
		var v26 int64
		_ = v26
		var v28 int64
		_ = v28
		var v30 int64
		_ = v30
		var v32 int32
		_ = v32
		var v34 int64
		_ = v34
		var v36 int32
		_ = v36
		var v39 int64
		_ = v39
		var v41 int32
		_ = v41
		var v43 int64
		_ = v43
		var v45 int64
		_ = v45
		var v47 int64
		_ = v47
		var v52 int64
		_ = v52
		var v55 int64
		_ = v55
		var v58 int64
		_ = v58
		var v60 int64
		_ = v60
		var v64 int64
		_ = v64
		var v67 int64
		_ = v67
		var v69 int64
		_ = v69
		var v76 int64
		_ = v76
		var v77 int64
		_ = v77
		var v79 int32
		_ = v79
		var v81 int64
		_ = v81
		var v82 int64
		_ = v82
		var v84 int32
		_ = v84
		var v89 int64
		_ = v89
		var v92 int32
		_ = v92
		var v94 int64
		_ = v94
		var v96 int64
		_ = v96
		var v101 int32
		_ = v101
		var v102 int64
		_ = v102
		var v105 int64
		_ = v105
		var v108 int64
		_ = v108
		var v110 int64
		_ = v110
		var v113 int64
		_ = v113
		var v114 int32
		_ = v114
		var v117 int64
		_ = v117
		var v118 int32
		_ = v118
		var v123 int64
		_ = v123
		var v125 int32
		_ = v125
		var v127 int64
		_ = v127
		var v129 int64
		_ = v129
		var v131 int32
		_ = v131
		var v133 int64
		_ = v133
		var v138 int64
		_ = v138
		var v141 int32
		_ = v141
		var v143 int64
		_ = v143
		var v145 int64
		_ = v145
		var v149 int32
		_ = v149
		var v150 int64
		_ = v150
		var v153 int64
		_ = v153
		var v156 int64
		_ = v156
		var v162 int32
		_ = v162
		v2 = l1
		v3 = l2
		if base.GuardedLinearMemory {
			if uint64(l0) >= m.MaxMem {
				goto trapMem
			}
		} else {
			if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
				goto trapMem
			}
		}
		v9 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
		if base.Ui64(int64(32767)) < base.Ui64(v9) {
			v30 = v9
			v32 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v32)
			v34 = v30
		} else {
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
			if base.Ui64(int64(32766)) < base.Ui64(v16) {
				v30 = v18
				v32 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v32)
				v34 = v30
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v22 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v24 = int32(0)
				if base.GuardedLinearMemory {
					if uint64(v22+v18) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v22+v18) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v22+v18))) = uint8(v24)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v26 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v28 = v26 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v28
				v34 = v28
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 138 || uint64(l0) > memSize-138 {
				goto trapMem
			}
		}
		v36 = int32(*(*uint8)(unsafe.Add(mBase, uint64(l0)+137)))
		if v36 != 0 {
			if base.Ui64(int64(32767)) < base.Ui64(v34) {
				v76 = v34
				v77 = base.I64_extend_i32_u(l3) & int64(255) << (uint(int64(3)) % 64)
				v79 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v79)
				v81 = v76
				v82 = v77
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v39 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v41 = int32(167)
				if base.GuardedLinearMemory {
					if uint64(v39+v34) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v39+v34) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v39+v34))) = uint8(v41)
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
				v47 = v45
				v52 = base.I64_extend_i32_u(l3) & int64(255) << (uint(int64(3)) % 64)
				if base.Ui64(int64(32767)) < base.Ui64(v47) {
					v76 = v47
					v77 = v52
					v79 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v79)
					v81 = v76
					v82 = v77
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v55 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v55+v47) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v55+v47) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v55+v47))) = uint8(v2)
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
						v76 = v60
						v77 = v52
						v79 = int32(0)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v79)
						v81 = v76
						v82 = v77
					} else {
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
								goto trapMem
							}
						}
						v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
						if base.GuardedLinearMemory {
							if uint64(v64+v60) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 1 || uint64(v64+v60) > memSize-1 {
								goto trapMem
							}
						}
						*(*uint8)(unsafe.Add(mBase, uint64(v64+v60))) = uint8(v3)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						v67 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
						v69 = v67 + int64(1)
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v69
						v81 = v69
						v82 = v52
					}
				}
			}
		} else {
			v47 = v34
			v52 = base.I64_extend_i32_u(l3) & int64(255) << (uint(int64(3)) % 64)
			if base.Ui64(int64(32767)) < base.Ui64(v47) {
				v76 = v47
				v77 = v52
				v79 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v79)
				v81 = v76
				v82 = v77
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v55 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v55+v47) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v55+v47) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v55+v47))) = uint8(v2)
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
					v76 = v60
					v77 = v52
					v79 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v79)
					v81 = v76
					v82 = v77
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v64 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v64+v60) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v64+v60) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v64+v60))) = uint8(v3)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v67 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v69 = v67 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v69
					v81 = v69
					v82 = v52
				}
			}
		}
		v84 = base.I32_wrap_i64(v82)
		if base.Ui64(int64(128)) <= base.Ui64(v82) {
			if base.Ui64(int64(32767)) < base.Ui64(v81) {
				v113 = v81
				v114 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v114)
				v117 = v113
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v89 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v92 = v84 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v89+v81) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v89+v81) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v89+v81))) = uint8(v92)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v94 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v96 = v94 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v96
				v101 = base.I32_wrap_i64(int64(base.Ui64(v82) >> (uint(int64(7)) % 64)))
				v102 = v96
				if base.Ui64(int64(32767)) < base.Ui64(v102) {
					v113 = v102
					v114 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v114)
					v117 = v113
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v105 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v105+v102) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v105+v102) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v105+v102))) = uint8(v101)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v108 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					v110 = v108 + int64(1)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v110
					v117 = v110
				}
			}
		} else {
			v101 = v84
			v102 = v81
			if base.Ui64(int64(32767)) < base.Ui64(v102) {
				v113 = v102
				v114 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v114)
				v117 = v113
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v105 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v105+v102) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v105+v102) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v105+v102))) = uint8(v101)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v108 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v110 = v108 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v110
				v117 = v110
			}
		}
		if !base.GuardedLinearMemory {
			if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
				goto trapMem
			}
		}
		v118 = *(*int32)(unsafe.Add(mBase, uint64(l0)+132))
		if base.Ui32(v118) < base.Ui32(l4) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 136 || uint64(l0) > memSize-136 {
					goto trapMem
				}
			}
			*(*int32)(unsafe.Add(mBase, uint64(l0)+132)) = l4
		} else {
		}
		if base.Ui64(v117) <= base.Ui64(int64(32767)) {
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
					goto trapMem
				}
			}
			v123 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
			v125 = int32(33)
			if base.GuardedLinearMemory {
				if uint64(v123+v117) >= m.MaxMem {
					goto trapMem
				}
			} else {
				if memSize := m.MemSize.Load(); memSize < 1 || uint64(v123+v117) > memSize-1 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(v123+v117))) = uint8(v125)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			v127 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
			v129 = v127 + int64(1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v129
			v133 = v129
		} else {
			v131 = int32(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
					goto trapMem
				}
			}
			*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v131)
			v133 = v117
		}
		if base.Ui32(int32(128)) <= base.Ui32(l4) {
			if base.Ui64(int64(32768)) <= base.Ui64(v133) {
				v162 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v162)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v138 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				v141 = l4 | int32(128)
				if base.GuardedLinearMemory {
					if uint64(v138+v133) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v138+v133) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v138+v133))) = uint8(v141)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v143 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				v145 = v143 + int64(1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v145
				v149 = int32(base.Ui32(l4) >> (uint(int32(7)) % 32))
				v150 = v145
				if base.Ui64(int64(32767)) < base.Ui64(v150) {
					v162 = int32(0)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v162)
					return
				} else {
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
							goto trapMem
						}
					}
					v153 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
					if base.GuardedLinearMemory {
						if uint64(v153+v150) >= m.MaxMem {
							goto trapMem
						}
					} else {
						if memSize := m.MemSize.Load(); memSize < 1 || uint64(v153+v150) > memSize-1 {
							goto trapMem
						}
					}
					*(*uint8)(unsafe.Add(mBase, uint64(v153+v150))) = uint8(v149)
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					v156 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
							goto trapMem
						}
					}
					*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v156 + int64(1)
					return
				}
			}
		} else {
			v149 = l4
			v150 = v133
			if base.Ui64(int64(32767)) < base.Ui64(v150) {
				v162 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 137 || uint64(l0) > memSize-137 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(l0)+136)) = uint8(v162)
				return
			} else {
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(l0) > memSize-8 {
						goto trapMem
					}
				}
				v153 = *(*int64)(unsafe.Add(mBase, uint64(l0)))
				if base.GuardedLinearMemory {
					if uint64(v153+v150) >= m.MaxMem {
						goto trapMem
					}
				} else {
					if memSize := m.MemSize.Load(); memSize < 1 || uint64(v153+v150) > memSize-1 {
						goto trapMem
					}
				}
				*(*uint8)(unsafe.Add(mBase, uint64(v153+v150))) = uint8(v149)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				v156 = *(*int64)(unsafe.Add(mBase, uint64(l0)+8))
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 16 || uint64(l0) > memSize-16 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(l0)+8)) = v156 + int64(1)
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
func Fn15931(m *base.Module, l0 int64) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v9 int64
		_ = v9
		var v15 int64
		_ = v15
		var v16 int64
		_ = v16
		var v20 int32
		_ = v20
		var v23 int64
		_ = v23
		var v29 int64
		_ = v29
		var v30 int64
		_ = v30
		var v33 int64
		_ = v33
		var v43 int32
		_ = v43
		var v58 int64
		_ = v58
		var v63 int64
		_ = v63
		var v71 int64
		_ = v71
		var v102 int64
		_ = v102
		var v107 int64
		_ = v107
		var v115 int64
		_ = v115
		var v146 int64
		_ = v146
		var v151 int64
		_ = v151
		var v159 int32
		_ = v159
		var v190 int64
		_ = v190
		var v203 int64
		_ = v203
		var v211 int64
		_ = v211
		var v215 int64
		_ = v215
		var v242 int64
		_ = v242
		if !base.GuardedLinearMemory {
			if m.MemSize.Load() < uint64(_consts[3426]) {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, _consts[3427])) = l0
		if !base.GuardedLinearMemory {
			if m.MemSize.Load() < uint64(_consts[3428]) {
				goto trapMem
			}
		}
		v9 = *(*int64)(unsafe.Add(mBase, _consts[3429]))
		if base.Ui64(v9) < base.Ui64(int64(257)) {
			if v9 == int64(0) {
			} else {
				if base.GuardedLinearMemory {
					if uint64(_consts[3428]) >= m.MaxMem {
						goto trapMem
					}
				}
				v15 = int64(2301072)
				v16 = v9
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 2 || uint64(v15) > memSize-2 {
							goto trapMem
						}
					}
					v20 = int32(*(*int16)(unsafe.Add(mBase, uint64(v15))))
					v23 = base.I64_extend_i32_u(v20 & int32(32767))
					if v20 < int32(0) {
						v29 = v23<<(uint(int64(4))%64) + int64(2038920)
						if base.GuardedLinearMemory {
							if uint64(v29) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v29) > memSize-8 {
								goto trapMem
							}
						}
						v30 = *(*int64)(unsafe.Add(mBase, uint64(v29)))
						if v30 == int64(-1) {
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(v29) > memSize-16 {
									goto trapMem
								}
							}
							v33 = *(*int64)(unsafe.Add(mBase, uint64(v29)+8))
							v43 = int32(0)
							if base.GuardedLinearMemory {
								if uint64((int64(base.Ui64(v33)>>(uint(int64(12))%64))+v30)&int64(16383)<<(uint(int64(1))%64)+int64(2301584)) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 2 || uint64((int64(base.Ui64(v33)>>(uint(int64(12))%64))+v30)&int64(16383)<<(uint(int64(1))%64)+int64(2301584)) > memSize-2 {
									goto trapMem
								}
							}
							*(*uint16)(unsafe.Add(mBase, uint64((int64(base.Ui64(v33)>>(uint(int64(12))%64))+v30)&int64(16383)<<(uint(int64(1))%64)+int64(2301584)))) = uint16(v43)
						}
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v29) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v29))) = int64(-1)
					} else {
						if base.GuardedLinearMemory {
							if uint64(v23<<(uint(int64(4))%64)+int64(1776776)) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v23<<(uint(int64(4))%64)+int64(1776776)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v23<<(uint(int64(4))%64)+int64(1776776)))) = int64(-1)
					}
					v58 = v16 - int64(1)
					if v58 != int64(0) {
						v15 = v15 + int64(2)
						v16 = v58
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.GuardedLinearMemory {
				if uint64(_consts[3430]) >= m.MaxMem {
					goto trapMem
				}
			}
			v63 = int64(-262144)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				v71 = int64(-1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v63+int64(2038920)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v63+int64(2038920)))) = v71
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v63+int64(2038936)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v63+int64(2038936)))) = v71
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v63+int64(2038952)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v63+int64(2038952)))) = v71
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v63+int64(2038968)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v63+int64(2038968)))) = v71
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v63+int64(2038984)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v63+int64(2038984)))) = v71
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v63+int64(2039000)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v63+int64(2039000)))) = v71
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v63+int64(2039016)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v63+int64(2039016)))) = v71
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v63+int64(2039032)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v63+int64(2039032)))) = v71
				v102 = v63 + int64(128)
				if v102 != int64(0) {
					v63 = v102
					continue
				} else {
					break
				}
				break
			}
			if base.GuardedLinearMemory {
				if uint64(_consts[3431]) >= m.MaxMem {
					goto trapMem
				}
			}
			v107 = int64(-262144)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				v115 = int64(-1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v107+int64(2301064)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v107+int64(2301064)))) = v115
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v107+int64(2301080)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v107+int64(2301080)))) = v115
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v107+int64(2301096)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v107+int64(2301096)))) = v115
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v107+int64(2301112)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v107+int64(2301112)))) = v115
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v107+int64(2301128)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v107+int64(2301128)))) = v115
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v107+int64(2301144)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v107+int64(2301144)))) = v115
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v107+int64(2301160)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v107+int64(2301160)))) = v115
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v107+int64(2301176)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v107+int64(2301176)))) = v115
				v146 = v107 + int64(128)
				if v146 != int64(0) {
					v107 = v146
					continue
				} else {
					break
				}
				break
			}
			if base.GuardedLinearMemory {
				if uint64(_consts[3432]) >= m.MaxMem {
					goto trapMem
				}
			}
			v151 = int64(-32768)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				v159 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v151+int64(2334352)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v151+int64(2334352)))) = uint16(v159)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v151+int64(2334354)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v151+int64(2334354)))) = uint16(v159)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v151+int64(2334356)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v151+int64(2334356)))) = uint16(v159)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v151+int64(2334358)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v151+int64(2334358)))) = uint16(v159)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v151+int64(2334360)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v151+int64(2334360)))) = uint16(v159)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v151+int64(2334362)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v151+int64(2334362)))) = uint16(v159)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v151+int64(2334364)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v151+int64(2334364)))) = uint16(v159)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v151+int64(2334366)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v151+int64(2334366)))) = uint16(v159)
				v190 = v151 + int64(16)
				if v190 != int64(0) {
					v151 = v190
					continue
				} else {
					break
				}
				break
			}
		}
		if !base.GuardedLinearMemory {
			if m.MemSize.Load() < uint64(_consts[3428]) {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, _consts[3429])) = int64(0)
		if base.GuardedLinearMemory {
			if uint64(_consts[3433]) >= m.MaxMem {
				goto trapMem
			}
		}
		v203 = int64(-16384)
		for {
			__steps--
			if __steps < 0 {
				__steps = base.StepsOut(m, __steps)
			}
			v211 = int64(-1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v203+int64(2383504)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v203+int64(2383504)))) = v211
			v215 = int64(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v203+int64(2383520)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v203+int64(2383520)))) = v215
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v203+int64(2383536)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v203+int64(2383536)))) = v211
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v203+int64(2383552)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v203+int64(2383552)))) = v215
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v203+int64(2383568)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v203+int64(2383568)))) = v211
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v203+int64(2383584)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v203+int64(2383584)))) = v215
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v203+int64(2383600)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v203+int64(2383600)))) = v211
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v203+int64(2383616)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v203+int64(2383616)))) = v215
			v242 = v203 + int64(128)
			if v242 != v215 {
				v203 = v242
				continue
			} else {
				break
			}
			break
		}
		if !base.GuardedLinearMemory {
			if m.MemSize.Load() < uint64(_consts[3434]) {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, _consts[3435])) = int64(-1)
		m.StepsLeft = __steps
		return
	}
	return
trapMem:
	base.Wasm_trap_memory_oob()
	for {
	}
}
func Fn15932(m *base.Module) {
	{
		__steps := m.StepsLeft
		_ = __steps
		mBase := m.M
		_ = mBase
		var v7 int64
		_ = v7
		var v13 int64
		_ = v13
		var v14 int64
		_ = v14
		var v18 int32
		_ = v18
		var v21 int64
		_ = v21
		var v27 int64
		_ = v27
		var v28 int64
		_ = v28
		var v31 int64
		_ = v31
		var v41 int32
		_ = v41
		var v56 int64
		_ = v56
		var v61 int64
		_ = v61
		var v69 int64
		_ = v69
		var v100 int64
		_ = v100
		var v105 int64
		_ = v105
		var v113 int64
		_ = v113
		var v144 int64
		_ = v144
		var v149 int64
		_ = v149
		var v157 int32
		_ = v157
		var v188 int64
		_ = v188
		var v201 int64
		_ = v201
		var v209 int64
		_ = v209
		var v213 int64
		_ = v213
		var v240 int64
		_ = v240
		if !base.GuardedLinearMemory {
			if m.MemSize.Load() < uint64(_consts[3428]) {
				goto trapMem
			}
		}
		v7 = *(*int64)(unsafe.Add(mBase, _consts[3429]))
		if base.Ui64(v7) < base.Ui64(int64(257)) {
			if v7 == int64(0) {
			} else {
				if base.GuardedLinearMemory {
					if uint64(_consts[3428]) >= m.MaxMem {
						goto trapMem
					}
				}
				v13 = int64(2301072)
				v14 = v7
				for {
					__steps--
					if __steps < 0 {
						__steps = base.StepsOut(m, __steps)
					}
					if !base.GuardedLinearMemory {
						if memSize := m.MemSize.Load(); memSize < 2 || uint64(v13) > memSize-2 {
							goto trapMem
						}
					}
					v18 = int32(*(*int16)(unsafe.Add(mBase, uint64(v13))))
					v21 = base.I64_extend_i32_u(v18 & int32(32767))
					if v18 < int32(0) {
						v27 = v21<<(uint(int64(4))%64) + int64(2038920)
						if base.GuardedLinearMemory {
							if uint64(v27) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v27) > memSize-8 {
								goto trapMem
							}
						}
						v28 = *(*int64)(unsafe.Add(mBase, uint64(v27)))
						if v28 == int64(-1) {
						} else {
							if !base.GuardedLinearMemory {
								if memSize := m.MemSize.Load(); memSize < 16 || uint64(v27) > memSize-16 {
									goto trapMem
								}
							}
							v31 = *(*int64)(unsafe.Add(mBase, uint64(v27)+8))
							v41 = int32(0)
							if base.GuardedLinearMemory {
								if uint64((int64(base.Ui64(v31)>>(uint(int64(12))%64))+v28)&int64(16383)<<(uint(int64(1))%64)+int64(2301584)) >= m.MaxMem {
									goto trapMem
								}
							} else {
								if memSize := m.MemSize.Load(); memSize < 2 || uint64((int64(base.Ui64(v31)>>(uint(int64(12))%64))+v28)&int64(16383)<<(uint(int64(1))%64)+int64(2301584)) > memSize-2 {
									goto trapMem
								}
							}
							*(*uint16)(unsafe.Add(mBase, uint64((int64(base.Ui64(v31)>>(uint(int64(12))%64))+v28)&int64(16383)<<(uint(int64(1))%64)+int64(2301584)))) = uint16(v41)
						}
						if !base.GuardedLinearMemory {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v27) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v27))) = int64(-1)
					} else {
						if base.GuardedLinearMemory {
							if uint64(v21<<(uint(int64(4))%64)+int64(1776776)) >= m.MaxMem {
								goto trapMem
							}
						} else {
							if memSize := m.MemSize.Load(); memSize < 8 || uint64(v21<<(uint(int64(4))%64)+int64(1776776)) > memSize-8 {
								goto trapMem
							}
						}
						*(*int64)(unsafe.Add(mBase, uint64(v21<<(uint(int64(4))%64)+int64(1776776)))) = int64(-1)
					}
					v56 = v14 - int64(1)
					if v56 != int64(0) {
						v13 = v13 + int64(2)
						v14 = v56
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.GuardedLinearMemory {
				if uint64(_consts[3430]) >= m.MaxMem {
					goto trapMem
				}
			}
			v61 = int64(-262144)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				v69 = int64(-1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v61+int64(2038920)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v61+int64(2038920)))) = v69
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v61+int64(2038936)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v61+int64(2038936)))) = v69
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v61+int64(2038952)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v61+int64(2038952)))) = v69
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v61+int64(2038968)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v61+int64(2038968)))) = v69
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v61+int64(2038984)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v61+int64(2038984)))) = v69
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v61+int64(2039000)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v61+int64(2039000)))) = v69
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v61+int64(2039016)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v61+int64(2039016)))) = v69
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v61+int64(2039032)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v61+int64(2039032)))) = v69
				v100 = v61 + int64(128)
				if v100 != int64(0) {
					v61 = v100
					continue
				} else {
					break
				}
				break
			}
			if base.GuardedLinearMemory {
				if uint64(_consts[3431]) >= m.MaxMem {
					goto trapMem
				}
			}
			v105 = int64(-262144)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				v113 = int64(-1)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v105+int64(2301064)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v105+int64(2301064)))) = v113
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v105+int64(2301080)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v105+int64(2301080)))) = v113
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v105+int64(2301096)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v105+int64(2301096)))) = v113
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v105+int64(2301112)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v105+int64(2301112)))) = v113
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v105+int64(2301128)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v105+int64(2301128)))) = v113
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v105+int64(2301144)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v105+int64(2301144)))) = v113
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v105+int64(2301160)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v105+int64(2301160)))) = v113
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 8 || uint64(v105+int64(2301176)) > memSize-8 {
						goto trapMem
					}
				}
				*(*int64)(unsafe.Add(mBase, uint64(v105+int64(2301176)))) = v113
				v144 = v105 + int64(128)
				if v144 != int64(0) {
					v105 = v144
					continue
				} else {
					break
				}
				break
			}
			if base.GuardedLinearMemory {
				if uint64(_consts[3432]) >= m.MaxMem {
					goto trapMem
				}
			}
			v149 = int64(-32768)
			for {
				__steps--
				if __steps < 0 {
					__steps = base.StepsOut(m, __steps)
				}
				v157 = int32(0)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v149+int64(2334352)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v149+int64(2334352)))) = uint16(v157)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v149+int64(2334354)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v149+int64(2334354)))) = uint16(v157)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v149+int64(2334356)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v149+int64(2334356)))) = uint16(v157)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v149+int64(2334358)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v149+int64(2334358)))) = uint16(v157)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v149+int64(2334360)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v149+int64(2334360)))) = uint16(v157)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v149+int64(2334362)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v149+int64(2334362)))) = uint16(v157)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v149+int64(2334364)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v149+int64(2334364)))) = uint16(v157)
				if !base.GuardedLinearMemory {
					if memSize := m.MemSize.Load(); memSize < 2 || uint64(v149+int64(2334366)) > memSize-2 {
						goto trapMem
					}
				}
				*(*uint16)(unsafe.Add(mBase, uint64(v149+int64(2334366)))) = uint16(v157)
				v188 = v149 + int64(16)
				if v188 != int64(0) {
					v149 = v188
					continue
				} else {
					break
				}
				break
			}
		}
		if !base.GuardedLinearMemory {
			if m.MemSize.Load() < uint64(_consts[3428]) {
				goto trapMem
			}
		}
		*(*int64)(unsafe.Add(mBase, _consts[3429])) = int64(0)
		if base.GuardedLinearMemory {
			if uint64(_consts[3433]) >= m.MaxMem {
				goto trapMem
			}
		}
		v201 = int64(-16384)
		for {
			__steps--
			if __steps < 0 {
				__steps = base.StepsOut(m, __steps)
			}
			v209 = int64(-1)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v201+int64(2383504)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v201+int64(2383504)))) = v209
			v213 = int64(0)
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v201+int64(2383520)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v201+int64(2383520)))) = v213
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v201+int64(2383536)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v201+int64(2383536)))) = v209
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v201+int64(2383552)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v201+int64(2383552)))) = v213
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v201+int64(2383568)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v201+int64(2383568)))) = v209
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v201+int64(2383584)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v201+int64(2383584)))) = v213
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v201+int64(2383600)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v201+int64(2383600)))) = v209
			if !base.GuardedLinearMemory {
				if memSize := m.MemSize.Load(); memSize < 8 || uint64(v201+int64(2383616)) > memSize-8 {
					goto trapMem
				}
			}
			*(*int64)(unsafe.Add(mBase, uint64(v201+int64(2383616)))) = v213
			v240 = v201 + int64(128)
			if v240 != v213 {
				v201 = v240
				continue
			} else {
				break
			}
			break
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
