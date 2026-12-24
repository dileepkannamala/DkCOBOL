#ifndef COBOLRT_H
#define COBOLRT_H

#include <stdint.h>

#define COB_U_DISPLAY 0
#define COB_U_COMP3   1
#define COB_U_COMP    2
#define COB_U_COMP1   3
#define COB_U_COMP2   4
#define COB_U_INDEX   5

typedef struct {
    __int128 v;
    int scale;
} cob_num;

unsigned long long cob_desc(int usage, int digits, int scale, int sgn, int sep);

void cob_num_zero(cob_num *out);
void cob_num_from_i64(long long v, long long scale, cob_num *out);
void cob_num_from_str(const char *s, cob_num *out);
void cob_copy(cob_num *src, cob_num *dst);

void cob_load(void *field, unsigned long long desc, cob_num *out);
int cob_store(cob_num *n, void *field, unsigned long long desc, int rounded);

void cob_add(cob_num *a, cob_num *b, cob_num *out);
void cob_sub(cob_num *a, cob_num *b, cob_num *out);
void cob_mul(cob_num *a, cob_num *b, cob_num *out);
void cob_div(cob_num *a, cob_num *b, cob_num *out);
void cob_pow(cob_num *a, cob_num *b, cob_num *out);
void cob_neg(cob_num *a);
void cob_abs(cob_num *a);
int cob_cmp_num(cob_num *a, cob_num *b);
int cob_sign(cob_num *a);
long long cob_to_i64(cob_num *a);
long long cob_num_to_str(cob_num *a, char *buf, long long size);
void cob_round(cob_num *a, long long places);
void cob_trunc(cob_num *a, long long places);

void cob_display_str(const char *p, long long len);
void cob_display_num(cob_num *n, unsigned long long desc);
void cob_display_field(const char *p, long long len);
void cob_display_newline(void);
long long cob_accept_line(char *buf, long long maxlen);
void cob_accept_field(char *buf, long long len, void *field, unsigned long long desc);
void cob_accept_datetime(void *field, unsigned long long desc, int kind);

int cob_cmp_str(const char *a, long long alen, const char *b, long long blen);
void cob_move_str(char *dst, long long dlen, const char *src, long long slen);
void cob_fill(char *dst, long long dlen, int ch);
void cob_move_pad(char *dst, long long dlen, const char *src, long long slen, int justify);

void cob_edit(cob_num *n, char *out, long long len, const char *pic, long long piclen, long long flags);

int cob_is_numeric(const char *p, long long len);
int cob_is_alphabetic(const char *p, long long len);
int cob_is_alphabetic_lower(const char *p, long long len);
int cob_is_alphabetic_upper(const char *p, long long len);

long long cob_str_concat(char *dst, long long dlen, const char *src, long long slen, long long pos);
long long cob_str_find(const char *hay, long long hlen, const char *needle, long long nlen, long long start);
long long cob_str_replace_first(char *s, long long len, const char *from, long long flen, const char *to, long long tlen, long long start);
long long cob_str_replace_all(char *s, long long len, const char *from, long long flen, const char *to, long long tlen);
long long cob_str_replace_leading(char *s, long long len, const char *from, long long flen, const char *to, long long tlen);
long long cob_str_count(const char *s, long long len, const char *pat, long long plen, int mode);

void cob_exit(int code);

long long cob_func_length(const char *p, long long len);
void cob_func_numval(const char *p, long long len, cob_num *out);
void cob_func_sqrt(cob_num *a, cob_num *out);
void cob_func_int(cob_num *a, cob_num *out);
void cob_func_abs(cob_num *a, cob_num *out);
void cob_func_mod(cob_num *a, cob_num *b, cob_num *out);
void cob_func_max(cob_num *a, cob_num *b, cob_num *out);
void cob_func_min(cob_num *a, cob_num *b, cob_num *out);
void cob_func_power(cob_num *a, cob_num *b, cob_num *out);
void cob_func_pi(cob_num *out);
long long cob_func_random(void);
int cob_func_upper(const char *p, long long len, char *out);
int cob_func_lower(const char *p, long long len, char *out);
int cob_func_trim(const char *p, long long len, char *out, int mode);
long long cob_func_find(const char *hay, long long hlen, const char *needle, long long nlen);

void cob_open(int id, const char *fname, int mode);
long long cob_read_record(int id, char *rec, long long maxlen);
void cob_write_record(int id, const char *rec, long long len);
void cob_rewrite_record(int id, const char *rec, long long len);
void cob_close(int id);
void cob_sort_records(void *base, long long count, long long size, int keyoff, int keylen, int desc);
void cob_search(void *base, long long count, long long size, int keyoff, int keylen, int desc, long long *out);

/* --- Embedded SQLite3 database facility ---
 * No external library is required: the SQLite amalgamation is part of the
 * runtime and is linked automatically by the driver.
 *
 * A host column descriptor binds a COBOL data item for parameter input or
 * result output.  kind: 0 = alphanumeric (text), 1 = numeric integer,
 * 2 = numeric with a fractional scale (real), 3 = numeric (column type decides).
 */
typedef struct {
    void *p;                 /* address of the COBOL field / literal */
    unsigned long long desc; /* numeric descriptor (see cob_desc) */
    long long kind;          /* 0 text, 1 int, 2 real, 3 numeric-auto */
    long long size;          /* field length for text items */
} cob_col;

long long cob_db_open(const char *name, long long len);
void cob_db_close(long long h);
long long cob_db_exec(long long h, const char *sql, long long len, long long np, cob_col *prm);
long long cob_db_exec_cur(const char *sql, long long len);
long long cob_db_select(long long h, const char *sql, long long len, long long np, cob_col *prm, long long nc, cob_col *cols);
long long cob_db_cursor(long long h, const char *sql, long long len, long long np, cob_col *prm);
long long cob_db_fetch(long long cur, long long nc, cob_col *cols);
long long cob_db_close_cursor(long long cur);
long long cob_db_commit(long long h);
long long cob_db_rollback(long long h);
long long cob_db_current(void);
void cob_db_error(void *buf, long long len);


#endif
