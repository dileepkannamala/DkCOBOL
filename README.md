# cobc — a native COBOL compiler for Windows x64

`cobc` is a compiler for the COBOL language that produces standalone native
64-bit Windows executables (PE32+). It is written in Go and targets the COBOL
2023 language family, covering a large practical subset of the standard with an
architecture designed to extend toward full compliance.

Unlike a COBOL interpreter, `cobc` performs a complete compilation pipeline —
lexing, parsing, semantic analysis, and native x86-64 code generation — and then
assembles and links the result into a real `.exe` that runs without any COBOL
runtime installed.

```
┌──────────────────────────────────────────────────────────────────────┐
│                          cobc (Go binary)                              │
│                                                                        │
│  source ──▶ normalize ──▶ lexer ──▶ parser ──▶ AST                      │
│             (fixed/free)                                            │    │
│                                        │                            │    │
│                                        ▼                            │    │
│                              semantic analysis                      │    │
│                    (symbol table · PICTURE→layout · USAGE)          │    │
│                                        │                            │    │
│                                        ▼                            │    │
│                          x64 code generator (NASM)                  │    │
│                                        │                            │    │
│                                        ▼                            │    │
│                                  program.asm                        │    │
└────────────────────────────────────────┬─────────────────────────────┘
                                          │  nasm -f win64
                                          ▼
                                  program.obj
                                          │  gcc (link)
                                          ▼
                       program.exe  ◀── libcobrt (COBOL runtime, C)
```

- **Front end (Go):** source normalization, lexer, recursive-descent parser, AST,
  semantic analysis (symbol tables, PICTURE interpretation, storage layout,
  qualification/subscript resolution).
- **Back end (Go → NASM):** a real x86-64 code generator emitting Win64 assembly.
- **Runtime (C):** a small library implementing arbitrary-precision decimal
  arithmetic (`__int128`), numeric editing, string operations, and file I/O.
- **Assembler/linker:** `nasm` assembles; `gcc` (MinGW-w64) links the object with
  the runtime into a native executable.

## Requirements

- Go 1.24+ (toolchain to build `cobc`)
- `nasm` on `PATH` (assembler)
- `gcc` from MinGW-w64 on `PATH` (linker; also compiles the runtime, which is
  embedded in the compiler binary and built once into the user cache)

## Build

```
go build -o cobc.exe ./cmd/cobc
```

or run `build.bat`, which also compiles every program under `examples/`.

## Usage

```
cobc [options] file.cob
```

| Option      | Meaning                                              |
|-------------|------------------------------------------------------|
| `-o name`   | Output base name (defaults to the input basename)    |
| `-free`     | Free source format (default)                         |
| `-fixed`    | Fixed source format (columns 1–6 seq, 7 indicator)  |
| `-S`        | Emit assembly only, do not assemble or link          |
| `-keep`     | Keep intermediate `.asm` and `.obj` files            |
| `-v`        | Verbose diagnostics                                  |
| `-version`  | Print version                                        |

Example:

```
cobc.exe examples\hello.cob
examples\hello.exe
> HELLO, WORLD
```

## Language coverage

### Divisions and structure
- `IDENTIFICATION DIVISION` (`PROGRAM-ID`, `AUTHOR`, `INSTALLATION`, …)
- `ENVIRONMENT DIVISION` (`CONFIGURATION SECTION`, `SOURCE/OBJECT-COMPUTER`,
  `INPUT-OUTPUT SECTION`, `FILE-CONTROL`, `SELECT` with `ORGANIZATION`,
  `ACCESS MODE`, `RECORD KEY`, `FILE STATUS`; `LINE SEQUENTIAL`)
- `DATA DIVISION`: `FILE SECTION` (`FD`), `WORKING-STORAGE`, `LOCAL-STORAGE`,
  `LINKAGE`
- `PROCEDURE DIVISION` with `USING` / `RETURNING`, paragraphs and sections,
  `DECLARATIVES` (skipped)

### Data description
- Level numbers 01–49, `77`, `88` (condition names), `66` (`RENAMES`)
- `PICTURE` clauses with `9 X A S V P Z * $ , . + - B 0 /`, `CR`/`DB`, and
  repetition `(n)`
- `USAGE` / `USAGE IS`: `DISPLAY`, `COMP`/`COMP-4`/`COMP-5`/`BINARY`,
  `COMP-1` (float), `COMP-2` (double), `COMP-3`/`PACKED-DECIMAL`, `INDEX`,
  `POINTER`
- `VALUE` / `VALUES` (numeric, alphanumeric, figurative constants `ZERO(S)`,
  `SPACE(S)`, `HIGH-VALUE(S)`, `LOW-VALUE(S)`, `QUOTE(S)`, `ALL literal`)
- `OCCURS` (with `TIMES`, `DEPENDING ON`, `INDEXED BY`, ascending/descending keys)
- `REDEFINES`
- `SIGN IS LEADING/TRAILING SEPARATE`, `JUSTIFIED`, `BLANK WHEN ZERO`,
  `GLOBAL`, `EXTERNAL`, `SYNCHRONIZED`

### Procedure statements
- `MOVE` (including `CORRESPONDING`), figurative moves
- `DISPLAY` (`UPON`, `WITH NO ADVANCING`), `ACCEPT` (console + `FROM DATE/TIME/DAY`)
- `ADD`, `SUBTRACT`, `MULTIPLY`, `DIVIDE` (with `GIVING`, `REMAINDER`,
  `ROUNDED`, `ON SIZE ERROR` / `NOT ON SIZE ERROR`)
- `COMPUTE` (with `ROUNDED`, `ON SIZE ERROR`) — full expression grammar with
  `+ - * / **`
- `IF` (`THEN`/`ELSE`/`END-IF`), `EVALUATE` (`WHEN`, `WHEN OTHER`, ranges)
- `PERFORM` — inline and out-of-line, `THRU`, `TIMES`, `VARYING`/`FROM`/`BY`,
  `UNTIL`, `WITH TEST BEFORE/AFTER`
- `GO TO` (including `DEPENDING ON`), paragraph/section inlining
- `STRING` (`DELIMITED BY SIZE`, `ON OVERFLOW`), `UNSTRING` (`DELIMITED BY`,
  multiple receivers, `WITH POINTER`)
- `INSPECT` (`TALLYING` for `CHARACTERS`/`ALL`/`LEADING`/`FIRST`, `REPLACING`)
- `INITIALIZE`, `SET` (`TO TRUE/FALSE`, `TO`, `UP/DOWN BY`)
- `CALL … USING … RETURNING`, `EXIT PROGRAM/PARAGRAPH`, `GOBACK`, `CONTINUE`,
  `NEXT SENTENCE`, `STOP RUN`/`STOP RETURN`
- File I/O: `OPEN`/`CLOSE`/`READ` (`AT END`/`NOT AT END`)/`WRITE`/`REWRITE`/
  `DELETE`/`START`
- Embedded SQLite3 database: `DB-OPEN`, `DB-CLOSE`, `DB-EXEC`, `DB-SELECT`,
  `DB-CURSOR`, `DB-FETCH`, `DB-CLOSE-CURSOR`, `DB-COMMIT`, `DB-ROLLBACK`,
  `DB-ERROR`, and `EXEC SQL … END-EXEC`

### Expressions, conditions, functions
- Relational operators (`= < > <= >= <>`, word forms `EQUAL TO`, `LESS THAN`, …)
- Class conditions: `NUMERIC`, `ALPHABETIC`, `ALPHABETIC-LOWER/-UPPER`
- Sign conditions: `POSITIVE`, `NEGATIVE`, `ZERO`
- 88-level condition names, `AND`/`OR`/`NOT`
- Intrinsic functions: `FUNCTION` `LENGTH`, `NUMVAL`, `INTEGER`, `ABS`, `SQRT`,
  `MOD`, `MAX`, `MIN`, `POWER`, `RANDOM`, `PI`, `UPPER-CASE`, `LOWER-CASE`,
  `TRIM`, `FIND`

## The runtime

The COBOL runtime (`runtime/rt/`) is compiled once into the user cache and
linked into every executable. It provides:

- `cob_num` — an arbitrary-precision decimal value (`__int128` mantissa + scale)
  with `load`/`store` conversions for DISPLAY (zoned), COMP-3 (packed), COMP
  (binary), and floating-point usages
- Decimal arithmetic: add, subtract, multiply, divide (with remainder),
  exponentiation, rounding, truncation, comparison
- Numeric editing (`ZZ,ZZ9.99`, `$`, `*`, `+`/`-`, `CR`/`DB`) and display
- String compare / move / fill, `STRING`/`UNSTRING`/`INSPECT` helpers, case
  conversion, trimming
- Console I/O and line-sequential file I/O
- Embedded SQLite3 (the amalgamation is compiled and linked automatically)

## Embedded SQLite3 database

cobc bundles the SQLite3 amalgamation directly inside the compiler and links it
into every executable. **No external database library, header, or link step is
required** — a COBOL program that uses the database just compiles and runs.

The database is reachable through native COBOL statements (a `DB` facility) and
through `EXEC SQL … END-EXEC`. Handles are ordinary numeric data items.

```
DB-OPEN   <db-name>  INTO <handle>
DB-EXEC   <handle> <sql> [ USING <param…> ]
DB-SELECT <handle> <sql> INTO <field…> [ USING <param…> ] [ WITH STATUS <s> ]
DB-CURSOR <handle> <sql> INTO <cursor> [ USING <param…> ]
DB-FETCH  <cursor> INTO <field…> [ WITH STATUS <s> ]
DB-CLOSE-CURSOR <cursor>
DB-CLOSE  <handle>
DB-COMMIT | DB-ROLLBACK [ <handle> ]
DB-ERROR  INTO <field>
EXEC SQL <sql-statement> END-EXEC
```

- `<db-name>` and `<sql>` are alphanumeric literals or data items.
- `<handle>` / `<cursor>` are numeric items (e.g. `PIC 9(9) COMP`).
- `USING` binds host variables as SQL parameters (`?`), converted automatically:
  alphanumeric → text, `COMP`/integer → integer, scaled numeric → real.
- Result columns are bound to host variables by position and converted to the
  target item's usage: text into `PIC X`, integers/reals into numeric items.
- `WITH STATUS` receives `1` (row found/fetched), `0` (no more rows) or a
  negative value (error).
- `EXEC SQL …` runs on the most recently opened connection.

### Example

```cobol
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 WS-DB   PIC 9(9) COMP VALUE 0.
       01 WS-CUR  PIC 9(9) COMP VALUE 0.
       01 WS-ST   PIC S9(4) COMP VALUE 1.
       01 WS-NAME PIC X(30).
       01 WS-AGE  PIC 9(4).
       PROCEDURE DIVISION.
           DB-OPEN "people.db" INTO WS-DB.
           DB-EXEC WS-DB "CREATE TABLE IF NOT EXISTS people(name TEXT, age INTEGER)".
           DB-EXEC WS-DB "INSERT INTO people VALUES (?, ?)" USING WS-NAME WS-AGE.
           DB-CURSOR WS-DB "SELECT name, age FROM people ORDER BY age" INTO WS-CUR.
           PERFORM UNTIL WS-ST = 0
              DB-FETCH WS-CUR INTO WS-NAME WS-AGE WITH STATUS WS-ST
              IF WS-ST = 1
                 DISPLAY WS-NAME " is " WS-AGE
              END-IF
           END-PERFORM.
           DB-CLOSE-CURSOR WS-CUR.
           DB-CLOSE WS-DB.
           STOP RUN.
```

SQLite is compiled with `-DSQLITE_THREADSAFE=0 -DSQLITE_OMIT_LOAD_EXTENSION`
and statically linked, so the produced `.exe` depends only on the Windows CRT
(no `sqlite3.dll`). See `examples/test8.cob` and `examples/test9.cob`.

## Examples

See `examples/`:

| Program   | Demonstrates                                              |
|-----------|-----------------------------------------------------------|
| `hello`   | minimal program                                           |
| `test1`   | arithmetic, `COMPUTE`, `IF`, `PERFORM VARYING`            |
| `test2`   | tables/`OCCURS`, subscripts, 88-levels, `EVALUATE`, `STRING`, `COMP-3`, edited pictures, intrinsics |
| `test3`   | `INSPECT`, `UNSTRING`, `REDEFINES`, `GO TO`               |
| `test4`   | `ACCEPT` from console                                     |
| `test5`   | sequential file output                                    |
| `test6`   | sequential file input (`READ … AT END`)                   |
| `test7`   | `COMP` binary fields, `ROUNDED`, negative values          |
| `test8`   | **SQLite3**: open, DDL/DML, `DB-SELECT`, cursor `DB-FETCH` |
| `test9`   | **SQLite3**: parameterized `USING`, `EXEC SQL`, `DB-ERROR` |
| `para1`   | multiple paragraphs (free format), `PERFORM` across paragraphs |
| `para2`   | fixed format, `SECTION`, `PERFORM … THRU`                  |
| `para3`   | free format without column indentation                    |
| `para4`   | paragraph fall-through execution order                    |
| `para5`   | numeric-prefixed paragraph names (`1000-INIT`) after `STOP RUN` |

## Project layout

```
cmd/cobc/            command-line driver
internal/token/      token definitions
internal/lexer/      source normalization + lexer
internal/parser/     recursive-descent parser (statements, expressions, conditions)
internal/ast/        abstract syntax tree
internal/sema/       symbol tables, PICTURE parsing, storage layout
internal/codegen/    x86-64 (NASM Win64) code generator
internal/driver/     compile pipeline: assemble + link
runtime/rt/          COBOL runtime library (C) + SQLite3 amalgamation, embedded into cobc
examples/            sample programs
```

## Limitations / roadmap

This is a substantial, working compiler, but it is not yet a fully conforming
COBOL 2023 implementation. Notable current gaps and approximations:

- **Nested and called programs:** a program can `CALL` other programs by name,
  but multiple program units in one source file are not yet compiled together;
  `LINKAGE`/`USING` parameters are wired to the Win64 ABI.
- **Numeric storage:** `COMP-1`/`COMP-2` are approximated via `__int128`; results
  of arithmetic are capped at 38 digits.
- **Sorting/MERGE, REPORT WRITER, SCREEN SECTION, EXEC SQL/CICS/IMS** are parsed
  as no-ops or skipped.
- **`LOCAL-STORAGE`** is allocated statically (no per-call frames without
  recursion support).
- **Numeric-edited** output handles the common symbols; exotic float-picture
  (`E`) forms are approximate.
- **Abbreviated combined relations** (`IF A = 1 OR 2`) are not supported.
- Error recovery is basic: the compiler reports errors and stops.

Extending to the remaining features follows the existing structure: add tokens/
statements in `parser`, layout/typing rules in `sema`, emission in `codegen`,
and primitives in `runtime/rt`.
