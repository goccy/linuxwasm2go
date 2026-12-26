//go:build (linux || darwin) && arm64

#include "textflag.h"
#include "funcdata.h"

#define Fn16480 github·com∕goccy∕linuxwasm2go∕p47·Fn16480
#define Fn16483 github·com∕goccy∕linuxwasm2go∕p49·Fn16483
#define Fn16484 github·com∕goccy∕linuxwasm2go∕p114·Fn16484
#define Fn16485 github·com∕goccy∕linuxwasm2go∕p66·Fn16485
#define Fn16486 github·com∕goccy∕linuxwasm2go∕p88·Fn16486
#define Fn16487 github·com∕goccy∕linuxwasm2go∕p95·Fn16487
#define Fn16488 github·com∕goccy∕linuxwasm2go∕p105·Fn16488
#define Fn16489 github·com∕goccy∕linuxwasm2go∕p127·Fn16489
#define Fn16494 github·com∕goccy∕linuxwasm2go∕p68·Fn16494
#define Fn16499 github·com∕goccy∕linuxwasm2go∕p134·Fn16499
#define Fn16500 github·com∕goccy∕linuxwasm2go∕p117·Fn16500
#define Fn16501 github·com∕goccy∕linuxwasm2go∕p77·Fn16501
#define Fn16512 github·com∕goccy∕linuxwasm2go∕p32·Fn16512
#define Fn16514 github·com∕goccy∕linuxwasm2go∕p9·Fn16514
#define Fn16516 github·com∕goccy∕linuxwasm2go∕p95·Fn16516
#define Fn16522 github·com∕goccy∕linuxwasm2go∕p42·Fn16522
#define Fn16525 github·com∕goccy∕linuxwasm2go∕p92·Fn16525
#define Fn16526 github·com∕goccy∕linuxwasm2go∕p92·Fn16526
#define Fn16530 github·com∕goccy∕linuxwasm2go∕p88·Fn16530
#define Fn16531 github·com∕goccy∕linuxwasm2go∕p89·Fn16531
#define Fn16532 github·com∕goccy∕linuxwasm2go∕p93·Fn16532
#define Fn16533 github·com∕goccy∕linuxwasm2go∕p93·Fn16533
#define Fn16534 github·com∕goccy∕linuxwasm2go∕p95·Fn16534
#define Fn16535 github·com∕goccy∕linuxwasm2go∕p95·Fn16535
#define Fn16536 github·com∕goccy∕linuxwasm2go∕p85·Fn16536
#define Fn16537 github·com∕goccy∕linuxwasm2go∕p86·Fn16537
#define Fn16538 github·com∕goccy∕linuxwasm2go∕p87·Fn16538
#define Fn16539 github·com∕goccy∕linuxwasm2go∕p88·Fn16539
#define Fn16545 github·com∕goccy∕linuxwasm2go∕p93·Fn16545
#define Fn16546 github·com∕goccy∕linuxwasm2go∕p101·Fn16546
#define Fn16551 github·com∕goccy∕linuxwasm2go∕p75·Fn16551
#define Fn16552 github·com∕goccy∕linuxwasm2go∕p100·Fn16552
#define Fn16553 github·com∕goccy∕linuxwasm2go∕p51·Fn16553
#define Fn16554 github·com∕goccy∕linuxwasm2go∕p89·Fn16554
#define Fn16555 github·com∕goccy∕linuxwasm2go∕p63·Fn16555
#define Fn16556 github·com∕goccy∕linuxwasm2go∕p118·Fn16556
#define Fn16557 github·com∕goccy∕linuxwasm2go∕p116·Fn16557
#define Fn16558 github·com∕goccy∕linuxwasm2go∕p112·Fn16558
#define Fn16559 github·com∕goccy∕linuxwasm2go∕p109·Fn16559
#define Fn16567 github·com∕goccy∕linuxwasm2go∕p86·Fn16567
#define Fn16568 github·com∕goccy∕linuxwasm2go∕p94·Fn16568
#define Fn16579 github·com∕goccy∕linuxwasm2go∕p94·Fn16579
#define Fn16580 github·com∕goccy∕linuxwasm2go∕p98·Fn16580

// gcasmABI0Keep: asm references forcing ABI0 wrappers for the
// pure-Go fallback fns, so cross-chunk direct CALLs link.
TEXT ·gcasmABI0Keep(SB), NOSPLIT, $0-0
JMP ·Fn16518(SB)

// Cross-chunk trampolines: local ABI0 entry points the fallback
// bodies' Go calls bind to; each tail-jumps to the remote fn's spelled
// symbol (no //go:linkname pull of an asm-referenced symbol).
TEXT ·Fn16480(SB), NOSPLIT, $0-44
JMP Fn16480(SB)

TEXT ·Fn16483(SB), NOSPLIT, $0-52
JMP Fn16483(SB)

TEXT ·Fn16484(SB), NOSPLIT, $0-40
JMP Fn16484(SB)

TEXT ·Fn16485(SB), NOSPLIT, $0-36
JMP Fn16485(SB)

TEXT ·Fn16486(SB), NOSPLIT, $0-36
JMP Fn16486(SB)

TEXT ·Fn16487(SB), NOSPLIT, $0-36
JMP Fn16487(SB)

TEXT ·Fn16488(SB), NOSPLIT, $0-36
JMP Fn16488(SB)

TEXT ·Fn16489(SB), NOSPLIT, $0-36
JMP Fn16489(SB)

TEXT ·Fn16494(SB), NOSPLIT, $0-36
JMP Fn16494(SB)

TEXT ·Fn16499(SB), NOSPLIT, $0-28
JMP Fn16499(SB)

TEXT ·Fn16500(SB), NOSPLIT, $0-52
JMP Fn16500(SB)

TEXT ·Fn16501(SB), NOSPLIT, $0-40
JMP Fn16501(SB)

TEXT ·Fn16512(SB), NOSPLIT, $0-48
JMP Fn16512(SB)

TEXT ·Fn16514(SB), NOSPLIT, $0-48
JMP Fn16514(SB)

TEXT ·Fn16516(SB), NOSPLIT, $0-44
JMP Fn16516(SB)

TEXT ·Fn16522(SB), NOSPLIT, $0-44
JMP Fn16522(SB)

TEXT ·Fn16525(SB), NOSPLIT, $0-48
JMP Fn16525(SB)

TEXT ·Fn16526(SB), NOSPLIT, $0-44
JMP Fn16526(SB)

TEXT ·Fn16530(SB), NOSPLIT, $0-40
JMP Fn16530(SB)

TEXT ·Fn16531(SB), NOSPLIT, $0-40
JMP Fn16531(SB)

TEXT ·Fn16532(SB), NOSPLIT, $0-28
JMP Fn16532(SB)

TEXT ·Fn16533(SB), NOSPLIT, $0-28
JMP Fn16533(SB)

TEXT ·Fn16534(SB), NOSPLIT, $0-28
JMP Fn16534(SB)

TEXT ·Fn16535(SB), NOSPLIT, $0-28
JMP Fn16535(SB)

TEXT ·Fn16536(SB), NOSPLIT, $0-40
JMP Fn16536(SB)

TEXT ·Fn16537(SB), NOSPLIT, $0-40
JMP Fn16537(SB)

TEXT ·Fn16538(SB), NOSPLIT, $0-40
JMP Fn16538(SB)

TEXT ·Fn16539(SB), NOSPLIT, $0-40
JMP Fn16539(SB)

TEXT ·Fn16545(SB), NOSPLIT, $0-52
JMP Fn16545(SB)

TEXT ·Fn16546(SB), NOSPLIT, $0-40
JMP Fn16546(SB)

TEXT ·Fn16551(SB), NOSPLIT, $0-36
JMP Fn16551(SB)

TEXT ·Fn16552(SB), NOSPLIT, $0-52
JMP Fn16552(SB)

TEXT ·Fn16553(SB), NOSPLIT, $0-48
JMP Fn16553(SB)

TEXT ·Fn16554(SB), NOSPLIT, $0-56
JMP Fn16554(SB)

TEXT ·Fn16555(SB), NOSPLIT, $0-48
JMP Fn16555(SB)

TEXT ·Fn16556(SB), NOSPLIT, $0-36
JMP Fn16556(SB)

TEXT ·Fn16557(SB), NOSPLIT, $0-40
JMP Fn16557(SB)

TEXT ·Fn16558(SB), NOSPLIT, $0-36
JMP Fn16558(SB)

TEXT ·Fn16559(SB), NOSPLIT, $0-40
JMP Fn16559(SB)

TEXT ·Fn16567(SB), NOSPLIT, $0-48
JMP Fn16567(SB)

TEXT ·Fn16568(SB), NOSPLIT, $0-36
JMP Fn16568(SB)

TEXT ·Fn16579(SB), NOSPLIT, $0-40
JMP Fn16579(SB)

TEXT ·Fn16580(SB), NOSPLIT, $0-28
JMP Fn16580(SB)

