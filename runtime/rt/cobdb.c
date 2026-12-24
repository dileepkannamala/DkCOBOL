#include "sqlite3.h"
#include "cobolrt.h"
#include <string.h>
#include <stdlib.h>

#define MAXDB 32
#define MAXCUR 128

static sqlite3 *g_db[MAXDB];
static long long g_current = 0;
static sqlite3_stmt *g_cur[MAXCUR];

static sqlite3 *db_of(long long h) {
    long long i = h - 1;
    if (i < 0 || i >= MAXDB) return NULL;
    return g_db[i];
}

static __int128 pow10db(int n) {
    __int128 r = 1;
    for (int i = 0; i < n; i++) r *= 10;
    return r;
}

long long cob_db_open(const char *name, long long len) {
    char path[512];
    long long n = len < 511 ? len : 511;
    memcpy(path, name, (size_t)n);
    path[n] = 0;
    for (int i = 0; i < MAXDB; i++) {
        if (g_db[i] == NULL) {
            sqlite3 *db = NULL;
            if (sqlite3_open(path, &db) == SQLITE_OK && db != NULL) {
                g_db[i] = db;
                g_current = i + 1;
                return i + 1;
            }
            if (db) sqlite3_close(db);
            return 0;
        }
    }
    return 0;
}

void cob_db_close(long long h) {
    long long i = h - 1;
    if (i < 0 || i >= MAXDB) return;
    if (g_db[i]) {
        sqlite3_close(g_db[i]);
        g_db[i] = NULL;
    }
    if (g_current == h) g_current = 0;
}

long long cob_db_current(void) { return g_current; }

static void bind_params(sqlite3_stmt *st, long long np, cob_col *prm) {
    for (long long i = 0; i < np; i++) {
        cob_col *c = &prm[i];
        int idx = (int)i + 1;
        if (c->kind == 0) {
            const char *s = (const char *)c->p;
            long long L = c->size;
            while (L > 0 && s[L - 1] == ' ') L--;
            sqlite3_bind_text(st, idx, s, (int)L, SQLITE_TRANSIENT);
        } else if (c->kind == 1) {
            cob_num num;
            cob_load(c->p, c->desc, &num);
            sqlite3_bind_int64(st, idx, cob_to_i64(&num));
        } else {
            cob_num num;
            cob_load(c->p, c->desc, &num);
            double d = (double)num.v;
            if (num.scale > 0) d /= (double)pow10db(num.scale);
            else if (num.scale < 0) d *= (double)pow10db(-num.scale);
            sqlite3_bind_double(st, idx, d);
        }
    }
}

static void read_cols(sqlite3_stmt *st, long long nc, cob_col *cols) {
    for (long long i = 0; i < nc; i++) {
        cob_col *c = &cols[i];
        int ci = (int)i;
        if (c->kind == 0) {
            const unsigned char *t = sqlite3_column_text(st, ci);
            int bl = sqlite3_column_bytes(st, ci);
            char *d = (char *)c->p;
            long long sz = c->size;
            long long k = 0;
            for (; k < bl && k < sz; k++) d[k] = t ? (char)t[k] : ' ';
            for (; k < sz; k++) d[k] = ' ';
        } else {
            int ct = sqlite3_column_type(st, ci);
            cob_num num;
            if (ct == SQLITE_INTEGER) {
                num.v = sqlite3_column_int64(st, ci);
                num.scale = 0;
            } else if (ct == SQLITE_FLOAT) {
                double dv = sqlite3_column_double(st, ci);
                num.v = (__int128)(dv * 1000000.0);
                num.scale = 6;
            } else if (ct == SQLITE_NULL) {
                num.v = 0;
                num.scale = 0;
            } else {
                const unsigned char *t = sqlite3_column_text(st, ci);
                cob_num_from_str(t ? (const char *)t : "0", &num);
            }
            cob_store(&num, c->p, c->desc, 1);
        }
    }
}

long long cob_db_exec(long long h, const char *sql, long long len, long long np, cob_col *prm) {
    sqlite3 *db = db_of(h);
    if (!db) return -1;
    sqlite3_stmt *st = NULL;
    if (sqlite3_prepare_v2(db, sql, (int)len, &st, NULL) != SQLITE_OK) return -2;
    if (st == NULL) return 0;
    bind_params(st, np, prm);
    int rc = sqlite3_step(st);
    sqlite3_finalize(st);
    if (rc != SQLITE_DONE && rc != SQLITE_ROW) return -3;
    return sqlite3_changes(db);
}

long long cob_db_exec_cur(const char *sql, long long len) {
    if (g_current == 0) return -1;
    return cob_db_exec(g_current, sql, len, 0, NULL);
}

long long cob_db_select(long long h, const char *sql, long long len, long long np, cob_col *prm, long long nc, cob_col *cols) {
    sqlite3 *db = db_of(h);
    if (!db) return -1;
    sqlite3_stmt *st = NULL;
    if (sqlite3_prepare_v2(db, sql, (int)len, &st, NULL) != SQLITE_OK) return -2;
    bind_params(st, np, prm);
    int rc = sqlite3_step(st);
    long long ret;
    if (rc == SQLITE_ROW) { read_cols(st, nc, cols); ret = 1; }
    else if (rc == SQLITE_DONE) ret = 0;
    else ret = -3;
    sqlite3_finalize(st);
    return ret;
}

long long cob_db_cursor(long long h, const char *sql, long long len, long long np, cob_col *prm) {
    sqlite3 *db = db_of(h);
    if (!db) return 0;
    sqlite3_stmt *st = NULL;
    if (sqlite3_prepare_v2(db, sql, (int)len, &st, NULL) != SQLITE_OK) return 0;
    bind_params(st, np, prm);
    for (int i = 0; i < MAXCUR; i++) {
        if (g_cur[i] == NULL) {
            g_cur[i] = st;
            return i + 1;
        }
    }
    sqlite3_finalize(st);
    return 0;
}

long long cob_db_fetch(long long cur, long long nc, cob_col *cols) {
    long long i = cur - 1;
    if (i < 0 || i >= MAXCUR || g_cur[i] == NULL) return -1;
    int rc = sqlite3_step(g_cur[i]);
    if (rc == SQLITE_ROW) {
        read_cols(g_cur[i], nc, cols);
        return 1;
    }
    if (rc == SQLITE_DONE) return 0;
    return -1;
}

long long cob_db_close_cursor(long long cur) {
    long long i = cur - 1;
    if (i < 0 || i >= MAXCUR) return 0;
    if (g_cur[i]) {
        sqlite3_finalize(g_cur[i]);
        g_cur[i] = NULL;
    }
    return 0;
}

long long cob_db_commit(long long h) {
    sqlite3 *db = db_of(h);
    if (!db) return 0;
    return sqlite3_exec(db, "COMMIT", NULL, NULL, NULL) == SQLITE_OK ? 1 : 0;
}

long long cob_db_rollback(long long h) {
    sqlite3 *db = db_of(h);
    if (!db) return 0;
    return sqlite3_exec(db, "ROLLBACK", NULL, NULL, NULL) == SQLITE_OK ? 1 : 0;
}

void cob_db_error(void *buf, long long len) {
    char *d = (char *)buf;
    long long k = 0;
    sqlite3 *db = db_of(g_current);
    const char *msg = db ? sqlite3_errmsg(db) : "no current database connection";
    while (msg && msg[k] && k < len) { d[k] = msg[k]; k++; }
    for (; k < len; k++) d[k] = ' ';
}
