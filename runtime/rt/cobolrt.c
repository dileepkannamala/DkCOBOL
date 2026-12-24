#include "cobolrt.h"
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <math.h>
#include <ctype.h>
#include <time.h>

static __int128 pow10_i128(int n) {
    __int128 r = 1;
    for (int i = 0; i < n; i++) r *= 10;
    return r;
}

static int i128_digits(__int128 v) {
    if (v == 0) return 1;
    int n = 0;
    while (v > 0) { v /= 10; n++; }
    return n;
}

static void i128_fixed(__int128 v, int n, char *out) {
    for (int i = n - 1; i >= 0; i--) {
        out[i] = (char)('0' + (int)(v % 10));
        v /= 10;
    }
}

unsigned long long cob_desc(int usage, int digits, int scale, int sgn, int sep) {
    unsigned long long d = 0;
    d |= (unsigned long long)(usage & 0xff);
    d |= ((unsigned long long)(digits & 0xff)) << 8;
    d |= ((unsigned long long)((scale + 128) & 0xff)) << 16;
    if (sgn) d |= 1ULL << 24;
    if (sep) d |= 1ULL << 25;
    return d;
}

#define DESC_U(d)   ((int)((d) & 0xff))
#define DESC_DIG(d) ((int)(((d) >> 8) & 0xff))
#define DESC_SC(d)  ((int)(((d) >> 16) & 0xff) - 128)
#define DESC_SGN(d) ((int)(((d) >> 24) & 1))
#define DESC_SEP(d) ((int)(((d) >> 25) & 1))

void cob_num_zero(cob_num *out) { out->v = 0; out->scale = 0; }
void cob_num_from_i64(long long v, long long scale, cob_num *out) { out->v = v; out->scale = (int)scale; }
void cob_copy(cob_num *src, cob_num *dst) { dst->v = src->v; dst->scale = src->scale; }

void cob_num_from_str(const char *s, cob_num *out) {
    int neg = 0;
    const char *p = s;
    while (*p == ' ') p++;
    if (*p == '-') { neg = 1; p++; }
    else if (*p == '+') { p++; }
    __int128 v = 0;
    int scale = 0, seen = 0;
    for (; *p; p++) {
        if (*p == '.') { seen = 1; continue; }
        if (*p < '0' || *p > '9') continue;
        v = v * 10 + (*p - '0');
        if (seen) scale++;
    }
    out->v = neg ? -v : v;
    out->scale = scale;
}

static int comp_size(int digits) {
    if (digits <= 4) return 2;
    if (digits <= 9) return 4;
    return 8;
}

static void load_display(const unsigned char *b, int digits, int scale, int sgn, int sep, cob_num *out) {
    __int128 v = 0;
    int neg = 0, start = 0;
    if (sep) {
        if (b[0] == '-') { neg = 1; start = 1; }
        else if (b[0] == '+' || b[0] == ' ') start = 1;
    }
    for (int i = 0; i < digits; i++) v = v * 10 + (b[start + i] & 0x0f);
    if (sgn) {
        unsigned char last = b[start + digits - 1];
        int zone = last & 0xf0;
        if (zone == 0xd0 || zone == 0xb0 || zone == 0x70) neg = 1;
    }
    out->v = neg ? -v : v;
    out->scale = scale;
}

static void load_comp3(const unsigned char *b, int digits, int scale, cob_num *out) {
    int size = (digits + 2) / 2;
    int totalNib = size * 2;
    int nib[64];
    int k = 0;
    for (int i = 0; i < size; i++) {
        nib[k++] = (b[i] >> 4) & 0x0f;
        nib[k++] = b[i] & 0x0f;
    }
    int signNib = nib[totalNib - 1];
    int neg = (signNib == 0x0d || signNib == 0x0b);
    int digitNib = totalNib - 1;
    int skip = digitNib - digits;
    __int128 v = 0;
    for (int i = skip; i < digitNib; i++) v = v * 10 + nib[i];
    out->v = neg ? -v : v;
    out->scale = scale;
}

static void load_comp(const unsigned char *b, int digits, int scale, cob_num *out) {
    int sz = comp_size(digits);
    long long v = 0;
    if (sz == 2) { short s; memcpy(&s, b, 2); v = s; }
    else if (sz == 4) { int i; memcpy(&i, b, 4); v = i; }
    else { memcpy(&v, b, 8); }
    out->v = v;
    out->scale = scale;
}

void cob_load(void *field, unsigned long long desc, cob_num *out) {
    int usage = DESC_U(desc), digits = DESC_DIG(desc), scale = DESC_SC(desc);
    int sgn = DESC_SGN(desc), sep = DESC_SEP(desc);
    switch (usage) {
        case COB_U_DISPLAY: load_display((unsigned char *)field, digits, scale, sgn, sep, out); break;
        case COB_U_COMP3: load_comp3((unsigned char *)field, digits, scale, out); break;
        case COB_U_COMP: load_comp((unsigned char *)field, digits, scale, out); break;
        case COB_U_COMP1: { float f; memcpy(&f, field, 4); out->v = (__int128)f; out->scale = 0; } break;
        case COB_U_COMP2: { double d; memcpy(&d, field, 8); out->v = (__int128)d; out->scale = 0; } break;
        case COB_U_INDEX: { long long v; memcpy(&v, field, 8); out->v = v; out->scale = 0; } break;
        default: out->v = 0; out->scale = 0;
    }
}

static int scale_to(__int128 v, int fromScale, int toScale, int rounded, __int128 *out) {
    int r = toScale - fromScale;
    if (r >= 0) { *out = v * pow10_i128(r); return 0; }
    int div = -r;
    __int128 d = pow10_i128(div);
    __int128 q = v / d;
    __int128 rem = v % d;
    if (rem < 0) rem = -rem;
    if (rounded) {
        if (rem * 2 >= d) { if (v < 0) q -= 1; else q += 1; }
    }
    *out = q;
    return 0;
}

static int store_display(cob_num *n, void *field, int digits, int scale, int sgn, int sep, int rounded) {
    __int128 m;
    scale_to(n->v, n->scale, scale, rounded, &m);
    int neg = m < 0;
    __int128 mag = neg ? -m : m;
    if (i128_digits(mag) > digits) return 1;
    unsigned char *b = (unsigned char *)field;
    int start = 0;
    if (sep) { b[0] = neg ? '-' : '+'; start = 1; }
    for (int i = digits - 1; i >= 0; i--) {
        int dv = (int)(mag % 10);
        mag /= 10;
        b[start + i] = (unsigned char)(0xf0 | dv);
    }
    if (sgn && !sep) {
        if (neg) b[start + digits - 1] = (unsigned char)((b[start + digits - 1] & 0x0f) | 0xd0);
    }
    return 0;
}

static int store_comp3(cob_num *n, void *field, int digits, int scale, int rounded) {
    __int128 m;
    scale_to(n->v, n->scale, scale, rounded, &m);
    int neg = m < 0;
    __int128 mag = neg ? -m : m;
    if (i128_digits(mag) > digits) return 1;
    int size = (digits + 2) / 2;
    int totalNib = size * 2;
    int nib[64];
    for (int i = totalNib - 1; i >= 1; i--) { nib[i] = (int)(mag % 10); mag /= 10; }
    nib[0] = 0;
    nib[totalNib - 1] = neg ? 0x0d : 0x0c;
    unsigned char *b = (unsigned char *)field;
    for (int i = 0; i < size; i++) b[i] = (unsigned char)((nib[2 * i] << 4) | nib[2 * i + 1]);
    return 0;
}

static int store_comp(cob_num *n, void *field, int digits, int scale, int rounded) {
    __int128 m;
    scale_to(n->v, n->scale, scale, rounded, &m);
    int sz = comp_size(digits);
    long long v = (long long)m;
    if (sz == 2) { if (v > 32767 || v < -32768) return 1; short s = (short)v; memcpy(field, &s, 2); }
    else if (sz == 4) { if (v > 2147483647LL || v < -2147483648LL) return 1; int i = (int)v; memcpy(field, &i, 4); }
    else { memcpy(field, &v, 8); }
    return 0;
}

int cob_store(cob_num *n, void *field, unsigned long long desc, int rounded) {
    int usage = DESC_U(desc), digits = DESC_DIG(desc), scale = DESC_SC(desc);
    int sgn = DESC_SGN(desc), sep = DESC_SEP(desc);
    if (digits == 0) return 0;
    switch (usage) {
        case COB_U_DISPLAY: return store_display(n, field, digits, scale, sgn, sep, rounded);
        case COB_U_COMP3: return store_comp3(n, field, digits, scale, rounded);
        case COB_U_COMP: return store_comp(n, field, digits, scale, rounded);
        case COB_U_COMP1: { float f = (float)(double)n->v / (float)pow(10.0, n->scale); memcpy(field, &f, 4); return 0; }
        case COB_U_COMP2: { double d = (double)n->v / pow(10.0, n->scale); memcpy(field, &d, 8); return 0; }
        case COB_U_INDEX: { long long v = (long long)(n->v / pow10_i128(n->scale < 0 ? 0 : n->scale)); memcpy(field, &v, 8); return 0; }
    }
    return 0;
}

static void align(cob_num *a, cob_num *b, int *scale, __int128 *av, __int128 *bv) {
    int s = a->scale > b->scale ? a->scale : b->scale;
    *av = a->v;
    *bv = b->v;
    if (a->scale < s) *av = a->v * pow10_i128(s - a->scale);
    if (b->scale < s) *bv = b->v * pow10_i128(s - b->scale);
    *scale = s;
}

void cob_add(cob_num *a, cob_num *b, cob_num *out) {
    int s; __int128 av, bv; align(a, b, &s, &av, &bv);
    out->v = av + bv; out->scale = s;
}
void cob_sub(cob_num *a, cob_num *b, cob_num *out) {
    int s; __int128 av, bv; align(a, b, &s, &av, &bv);
    out->v = av - bv; out->scale = s;
}
void cob_mul(cob_num *a, cob_num *b, cob_num *out) {
    out->v = a->v * b->v;
    out->scale = a->scale + b->scale;
}
void cob_div(cob_num *a, cob_num *b, cob_num *out) {
    if (b->v == 0) { out->v = 0; out->scale = a->scale; return; }
    int extra = 10;
    __int128 num = a->v * pow10_i128(extra);
    out->v = num / b->v;
    out->scale = a->scale - b->scale + extra;
    while (out->scale > 0 && out->v % 10 == 0) { out->v /= 10; out->scale--; }
}
void cob_pow(cob_num *a, cob_num *b, cob_num *out) {
    if (b->scale == 0) {
        long long e = (long long)b->v;
        int neg = e < 0;
        if (neg) e = -e;
        __int128 r = 1, base = a->v;
        if (a->scale != 0) {
            base = a->v;
        }
        for (long long i = 0; i < e; i++) r *= base;
        out->v = r;
        out->scale = a->scale * (int)e;
        if (neg) {
            cob_num one; one.v = 1; one.scale = out->scale;
            cob_num tmp; cob_div(&one, out, &tmp);
            out->v = tmp.v; out->scale = tmp.scale;
        }
        return;
    }
    double da = (double)a->v / pow(10.0, a->scale);
    double db = (double)b->v / pow(10.0, b->scale);
    double r = pow(da, db);
    out->v = (__int128)(r * 1e9);
    out->scale = 9;
}
void cob_neg(cob_num *a) { a->v = -a->v; }
void cob_abs(cob_num *a) { if (a->v < 0) a->v = -a->v; }

int cob_cmp_num(cob_num *a, cob_num *b) {
    int s; __int128 av, bv; align(a, b, &s, &av, &bv);
    if (av < bv) return -1;
    if (av > bv) return 1;
    return 0;
}
int cob_sign(cob_num *a) { return a->v < 0 ? -1 : (a->v > 0 ? 1 : 0); }

long long cob_to_i64(cob_num *a) {
    __int128 v = a->v;
    if (a->scale > 0) v /= pow10_i128(a->scale);
    else if (a->scale < 0) v *= pow10_i128(-a->scale);
    return (long long)v;
}

long long cob_num_to_str(cob_num *a, char *buf, long long size) {
    int neg = a->v < 0;
    __int128 mag = neg ? -a->v : a->v;
    char tmp[64];
    int n = i128_digits(mag);
    if (n > 40) n = 40;
    i128_fixed(mag, n, tmp);
    long long o = 0;
    if (neg && o < size) buf[o++] = '-';
    for (int i = 0; i < n && o < size; i++) buf[o++] = tmp[i];
    return o;
}

void cob_round(cob_num *a, long long places) {
    int r = a->scale - (int)places;
    if (r <= 0) return;
    __int128 d = pow10_i128(r);
    __int128 q = a->v / d;
    __int128 rem = a->v % d;
    if (rem < 0) rem = -rem;
    if (rem * 2 >= d) { if (a->v < 0) q -= 1; else q += 1; }
    a->v = q; a->scale = (int)places;
}
void cob_trunc(cob_num *a, long long places) {
    int r = a->scale - (int)places;
    if (r <= 0) return;
    __int128 d = pow10_i128(r);
    a->v = a->v / d; a->scale = (int)places;
}

void cob_display_str(const char *p, long long len) {
    fwrite(p, 1, (size_t)len, stdout);
}
void cob_display_field(const char *p, long long len) {
    fwrite(p, 1, (size_t)len, stdout);
}
void cob_display_newline(void) { fputc('\n', stdout); }

void cob_display_num(cob_num *n, unsigned long long desc) {
    int digits = DESC_DIG(desc), scale = DESC_SC(desc);
    if (digits <= 0) digits = i128_digits(n->v < 0 ? -n->v : n->v);
    int neg = n->v < 0;
    __int128 mag = neg ? -n->v : n->v;
    char buf[64];
    i128_fixed(mag, digits, buf);
    if (neg) fputc('-', stdout);
    fwrite(buf, 1, (size_t)digits, stdout);
}

long long cob_accept_line(char *buf, long long maxlen) {
    if (maxlen <= 0) return 0;
    if (fgets(buf, (int)maxlen, stdin) == NULL) { buf[0] = 0; return 0; }
    long long len = (long long)strlen(buf);
    while (len > 0 && (buf[len - 1] == '\n' || buf[len - 1] == '\r')) { buf[--len] = 0; }
    return len;
}

void cob_accept_field(char *buf, long long len, void *field, unsigned long long desc) {
    long long rl = cob_accept_line(buf, len < 4095 ? len + 1 : 4096);
    cob_num n;
    cob_num_from_str(buf, &n);
    cob_store(&n, field, desc, 0);
    (void)rl;
}

int cob_cmp_str(const char *a, long long alen, const char *b, long long blen) {
    long long n = alen > blen ? alen : blen;
    for (long long i = 0; i < n; i++) {
        unsigned char ca = i < alen ? (unsigned char)a[i] : (unsigned char)' ';
        unsigned char cb = i < blen ? (unsigned char)b[i] : (unsigned char)' ';
        if (ca != cb) return ca < cb ? -1 : 1;
    }
    return 0;
}

void cob_move_str(char *dst, long long dlen, const char *src, long long slen) {
    long long n = slen < dlen ? slen : dlen;
    memcpy(dst, src, (size_t)n);
    for (long long i = n; i < dlen; i++) dst[i] = ' ';
}

void cob_fill(char *dst, long long dlen, int ch) {
    memset(dst, ch, (size_t)dlen);
}

void cob_move_pad(char *dst, long long dlen, const char *src, long long slen, int justify) {
    if (justify) {
        long long n = slen < dlen ? slen : dlen;
        long long off = dlen - n;
        for (long long i = 0; i < off; i++) dst[i] = ' ';
        memcpy(dst + off, src, (size_t)n);
    } else {
        cob_move_str(dst, dlen, src, slen);
    }
}

int cob_is_numeric(const char *p, long long len) {
    if (len == 0) return 0;
    for (long long i = 0; i < len; i++) {
        char c = p[i];
        if (c == ' ') { if (i != 0) return 0; continue; }
        if (c >= '0' && c <= '9') continue;
        return 0;
    }
    return 1;
}
int cob_is_alphabetic(const char *p, long long len) {
    for (long long i = 0; i < len; i++) {
        char c = p[i];
        if (!((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == ' ')) return 0;
    }
    return 1;
}
int cob_is_alphabetic_lower(const char *p, long long len) {
    for (long long i = 0; i < len; i++) {
        char c = p[i];
        if (!((c >= 'a' && c <= 'z') || c == ' ')) return 0;
    }
    return 1;
}
int cob_is_alphabetic_upper(const char *p, long long len) {
    for (long long i = 0; i < len; i++) {
        char c = p[i];
        if (!((c >= 'A' && c <= 'Z') || c == ' ')) return 0;
    }
    return 1;
}

long long cob_str_concat(char *dst, long long dlen, const char *src, long long slen, long long pos) {
    if (pos < 1) pos = 1;
    long long d = pos - 1;
    long long i = 0;
    long long overflow = 0;
    for (; i < slen; i++) {
        if (d >= dlen) { overflow = 1; break; }
        dst[d++] = src[i];
    }
    return overflow ? -1 : d + 1;
}

long long cob_str_find(const char *hay, long long hlen, const char *needle, long long nlen, long long start) {
    if (nlen == 0) return start;
    if (start < 1) start = 1;
    for (long long i = start - 1; i + nlen <= hlen; i++) {
        if (memcmp(hay + i, needle, (size_t)nlen) == 0) return i + 1;
    }
    return 0;
}

long long cob_str_replace_all(char *s, long long len, const char *from, long long flen, const char *to, long long tlen) {
    if (flen == 0) return 0;
    long long count = 0;
    char *tmp = (char *)malloc((size_t)len + 1024);
    long long oi = 0;
    long long i = 0;
    while (i < len) {
        if (i + flen <= len && memcmp(s + i, from, (size_t)flen) == 0) {
            memcpy(tmp + oi, to, (size_t)tlen);
            oi += tlen;
            i += flen;
            count++;
        } else {
            tmp[oi++] = s[i++];
        }
    }
    long long n = oi < len ? oi : len;
    memcpy(s, tmp, (size_t)n);
    for (long long j = n; j < len; j++) s[j] = ' ';
    free(tmp);
    return count;
}

long long cob_str_replace_first(char *s, long long len, const char *from, long long flen, const char *to, long long tlen, long long start) {
    if (flen == 0) return 0;
    if (start < 1) start = 1;
    for (long long i = start - 1; i + flen <= len; i++) {
        if (memcmp(s + i, from, (size_t)flen) == 0) {
            for (long long j = i; j < len - flen; j++) s[j] = s[j + flen];
            for (long long j = 0; j < flen && len - flen + j < len; j++) s[len - flen + j] = ' ';
            return i + 1;
        }
    }
    return 0;
}

long long cob_str_replace_leading(char *s, long long len, const char *from, long long flen, const char *to, long long tlen) {
    if (flen == 0) return 0;
    long long count = 0;
    while (flen <= len && memcmp(s, from, (size_t)flen) == 0) {
        for (long long j = 0; j < len - flen; j++) s[j] = s[j + flen];
        for (long long j = 0; j < flen && len - flen + j < len; j++) s[len - flen + j] = ' ';
        count++;
        if (tlen > 0) break;
    }
    return count;
}

long long cob_str_count(const char *s, long long len, const char *pat, long long plen, int mode) {
    long long count = 0;
    if (plen == 0) return 0;
    if (mode == 0) {
        for (long long i = 0; i + plen <= len; i++) {
            if (memcmp(s + i, pat, (size_t)plen) == 0) count++;
        }
    } else if (mode == 1) {
        long long i = 0;
        while (i + plen <= len && memcmp(s + i, pat, (size_t)plen) == 0) { count++; i += plen; }
    }
    return count;
}

void cob_exit(int code) { fflush(stdout); exit(code); }

void cob_accept_datetime(void *field, unsigned long long desc, int kind) {
    time_t t = time(NULL);
    struct tm *lt = localtime(&t);
    long long v = 0;
    if (kind == 0) v = (long long)(lt->tm_year + 1900) * 10000 + (lt->tm_mon + 1) * 100 + lt->tm_mday;
    else if (kind == 1) v = (long long)lt->tm_hour * 10000 + lt->tm_min * 100 + lt->tm_sec;
    else v = (long long)lt->tm_yday + 1;
    cob_num n;
    n.v = v;
    n.scale = 0;
    cob_store(&n, field, desc, 0);
}

long long cob_func_length(const char *p, long long len) { (void)p; return len; }

void cob_func_numval(const char *p, long long len, cob_num *out) {
    char buf[128];
    long long n = len < 127 ? len : 127;
    memcpy(buf, p, (size_t)n);
    buf[n] = 0;
    cob_num_from_str(buf, out);
}

void cob_func_sqrt(cob_num *a, cob_num *out) {
    double d = (double)a->v / pow(10.0, a->scale);
    double r = sqrt(d);
    long long s = 9;
    out->v = (__int128)(r * pow(10.0, s));
    out->scale = (int)s;
    while (out->scale > 0 && out->v % 10 == 0) { out->v /= 10; out->scale--; }
}
void cob_func_int(cob_num *a, cob_num *out) {
    __int128 d = pow10_i128(a->scale < 0 ? 0 : a->scale);
    if (a->scale >= 0) out->v = a->v / d;
    else out->v = a->v * pow10_i128(-a->scale);
    out->scale = 0;
}
void cob_func_abs(cob_num *a, cob_num *out) { out->v = a->v < 0 ? -a->v : a->v; out->scale = a->scale; }
void cob_func_max(cob_num *a, cob_num *b, cob_num *out) { cob_copy(cob_cmp_num(a, b) >= 0 ? a : b, out); }
void cob_func_min(cob_num *a, cob_num *b, cob_num *out) { cob_copy(cob_cmp_num(a, b) <= 0 ? a : b, out); }
void cob_func_power(cob_num *a, cob_num *b, cob_num *out) { cob_pow(a, b, out); }
void cob_func_mod(cob_num *a, cob_num *b, cob_num *out) {
    cob_num ai, bi;
    cob_func_int(a, &ai);
    cob_func_int(b, &bi);
    __int128 bv = bi.v;
    if (bv == 0) { out->v = 0; out->scale = 0; return; }
    out->v = ai.v % bv;
    out->scale = 0;
}
void cob_func_pi(cob_num *out) { out->v = 31415926535897932LL; out->scale = 16; out->v = 31415926535897932LL; }
long long cob_func_random(void) { return (long long)(rand() % 1000000); }

int cob_func_upper(const char *p, long long len, char *out) {
    for (long long i = 0; i < len; i++) out[i] = (char)toupper((unsigned char)p[i]);
    return (int)len;
}
int cob_func_lower(const char *p, long long len, char *out) {
    for (long long i = 0; i < len; i++) out[i] = (char)tolower((unsigned char)p[i]);
    return (int)len;
}
int cob_func_trim(const char *p, long long len, char *out, int mode) {
    long long s = 0, e = len;
    if (mode == 0 || mode == 2) { while (s < e && p[s] == ' ') s++; }
    if (mode == 1 || mode == 2) { while (e > s && p[e - 1] == ' ') e--; }
    long long n = e - s;
    memcpy(out, p + s, (size_t)n);
    for (long long i = n; i < len; i++) out[i] = ' ';
    return (int)len;
}
long long cob_func_find(const char *hay, long long hlen, const char *needle, long long nlen) {
    return cob_str_find(hay, hlen, needle, nlen, 1);
}

static FILE *g_files[64];
static int g_open[64];

void cob_open(int id, const char *fname, int mode) {
    if (id < 0 || id >= 64) return;
    const char *m = "rb";
    if (mode == 1) m = "wb";
    else if (mode == 2) m = "r+b";
    else if (mode == 3) m = "ab";
    g_files[id] = fopen(fname, m);
    if (!g_files[id] && mode == 2) g_files[id] = fopen(fname, "w+b");
    g_open[id] = g_files[id] != NULL;
}
long long cob_read_record(int id, char *rec, long long maxlen) {
    if (id < 0 || id >= 64 || !g_open[id]) return 0;
    if (fgets(rec, (int)maxlen, g_files[id]) == NULL) return 0;
    long long len = (long long)strlen(rec);
    while (len > 0 && (rec[len - 1] == '\n' || rec[len - 1] == '\r')) rec[--len] = 0;
    return len;
}
void cob_write_record(int id, const char *rec, long long len) {
    if (id < 0 || id >= 64) return;
    if (!g_open[id]) return;
    long long l = len;
    while (l > 0 && rec[l - 1] == ' ') l--;
    fwrite(rec, 1, (size_t)l, g_files[id]);
    fputc('\n', g_files[id]);
}
void cob_rewrite_record(int id, const char *rec, long long len) { (void)id; (void)rec; (void)len; }
void cob_close(int id) {
    if (id >= 0 && id < 64 && g_files[id]) { fclose(g_files[id]); g_files[id] = NULL; g_open[id] = 0; }
}

static int g_sort_desc, g_sort_off, g_sort_len;

static int rec_cmp(const void *a, const void *b) {
    int c = memcmp((const char *)a + g_sort_off, (const char *)b + g_sort_off, (size_t)g_sort_len);
    return g_sort_desc ? -c : c;
}

void cob_sort_records(void *base, long long count, long long size, int keyoff, int keylen, int desc) {
    g_sort_off = keyoff; g_sort_len = keylen; g_sort_desc = desc;
    qsort(base, (size_t)count, (size_t)size, rec_cmp);
}

void cob_search(void *base, long long count, long long size, int keyoff, int keylen, int desc, long long *out) {
    (void)desc;
    char *b = (char *)base;
    for (long long i = 0; i < count; i++) {
        if (memcmp(b + i * size + keyoff, b + keyoff, (size_t)keylen) >= 0) { *out = i + 1; return; }
    }
    *out = count + 1;
}
