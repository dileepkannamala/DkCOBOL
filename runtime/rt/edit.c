#include "cobolrt.h"
#include <string.h>
#include <stdio.h>

#define SYM_CR 1
#define SYM_DB 2

static __int128 pow10e(int n) {
    __int128 r = 1;
    for (int i = 0; i < n; i++) r *= 10;
    return r;
}

void cob_edit(cob_num *n, char *out, long long len, const char *pic, long long piclen, long long flags) {
    (void)flags;
    int sym[256];
    int sn = 0;
    for (long long i = 0; i < piclen && sn < 255; i++) {
        char c = pic[i];
        if (i + 1 < piclen && c == 'C' && pic[i + 1] == 'R') { sym[sn++] = SYM_CR; i++; continue; }
        if (i + 1 < piclen && c == 'D' && pic[i + 1] == 'B') { sym[sn++] = SYM_DB; i++; continue; }
        sym[sn++] = (unsigned char)c;
    }
    for (long long i = 0; i < len; i++) out[i] = ' ';

    int decIdx = -1;
    for (int i = 0; i < sn; i++) {
        if (sym[i] == '.') { decIdx = i; break; }
    }
    int intSlots = 0, fracSlots = 0;
    for (int i = 0; i < sn; i++) {
        int c = sym[i];
        if (c == '9' || c == 'Z' || c == '*' || c == '$') {
            if (decIdx < 0 || i < decIdx) intSlots++;
            else fracSlots++;
        }
    }
    if (intSlots + fracSlots == 0) {
        for (long long i = 0; i < piclen && i < len; i++) out[i] = pic[i];
        return;
    }

    int neg = n->v < 0;
    __int128 mag = neg ? -n->v : n->v;
    int effScale = n->scale;
    if (effScale < 0) { mag = mag * pow10e(-effScale); effScale = 0; }
    __int128 fs = pow10e(fracSlots);
    __int128 scaled;
    if (effScale < fracSlots) scaled = mag * pow10e(fracSlots - effScale);
    else if (effScale > fracSlots) {
        __int128 d = pow10e(effScale - fracSlots);
        scaled = mag / d;
        __int128 rem = mag % d;
        if (rem * 2 >= d) scaled += 1;
    } else {
        scaled = mag;
    }
    __int128 intPart = scaled / fs;
    __int128 fracPart = scaled % fs;

    char digitBuf[80];
    for (int i = 0; i < intSlots + fracSlots; i++) digitBuf[i] = '0';
    for (int i = intSlots - 1; i >= 0; i--) { digitBuf[i] = (char)('0' + (int)(intPart % 10)); intPart /= 10; }
    for (int i = fracSlots - 1; i >= 0; i--) { digitBuf[intSlots + i] = (char)('0' + (int)(fracPart % 10)); fracPart /= 10; }

    int firstSig = intSlots;
    for (int i = 0; i < intSlots; i++) {
        if (digitBuf[i] != '0') { firstSig = i; break; }
    }

    int isFloatingDollar = 0;
    for (int i = 0; i + 1 < sn; i++) {
        if (sym[i] == '$' && sym[i + 1] == '$') { isFloatingDollar = 1; break; }
    }

    int oi = 0;
    int di = 0;
    int floatEnded = 0;
    int firstSigPat = -1;
    for (int i = 0; i < sn && oi < (int)len; i++) {
        int c = sym[i];
        if (c == '9' || c == 'Z' || c == '*' || c == '$') {
            int inInt = (decIdx < 0 || i < decIdx);
            char d = digitBuf[di];
            di++;
            int suppress = 0;
            if (inInt && !floatEnded) {
                if (c == '9') { floatEnded = 1; }
                else if (d == '0') { suppress = 1; }
                else { floatEnded = 1; }
            }
            if (inInt && floatEnded && firstSigPat < 0) firstSigPat = i;
            if (suppress) {
                if (c == 'Z') out[oi++] = ' ';
                else if (c == '*') out[oi++] = '*';
                else out[oi++] = ' ';
            } else {
                out[oi++] = d;
            }
            continue;
        }
        if (c == ',' ) { out[oi++] = floatEnded ? ',' : ' '; continue; }
        if (c == '.') { out[oi++] = '.'; continue; }
        if (c == '/') { out[oi++] = '/'; continue; }
        if (c == 'B') { out[oi++] = ' '; continue; }
        if (c == '0') { out[oi++] = '0'; continue; }
        if (c == '+') { out[oi++] = neg ? '-' : '+'; continue; }
        if (c == '-') { out[oi++] = neg ? '-' : ' '; continue; }
        if (c == SYM_CR) { if (oi < (int)len) out[oi++] = neg ? 'C' : ' '; if (oi < (int)len) out[oi++] = neg ? 'R' : ' '; continue; }
        if (c == SYM_DB) { if (oi < (int)len) out[oi++] = neg ? 'D' : ' '; if (oi < (int)len) out[oi++] = neg ? 'B' : ' '; continue; }
        if (c == 'S' || c == 'V' || c == 'P') continue;
        out[oi++] = (char)c;
    }

    if (isFloatingDollar && firstSigPat > 0) {
        for (int i = firstSigPat - 1; i >= 0; i--) {
            if (sym[i] == '$') { out[i] = '$'; break; }
            if (sym[i] == '9' || sym[i] == 'Z' || sym[i] == '*' || sym[i] == ',') break;
        }
    }
    if (oi < (int)len) {
        for (int i = oi; i < len; i++) {
            if (out[i] == 0) out[i] = ' ';
        }
    }
}
