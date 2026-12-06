// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.


#include "textflag.h"
#include "funcdata.h"

#define GOARCH amd64

TEXT ·__nil(SB), NOSPLIT, $0-17
    MOVB    $1, ret+16(FP)
    MOVQ    r+8(FP), AX
    MOVQ    (AX), BX
    CMPQ    BX, $0
    JNE     false
    RET
false:
    MOVB    $0, ret+16(FP)
    RET

