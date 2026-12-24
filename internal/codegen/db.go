package codegen

import (
	"cobc/internal/ast"
	"cobc/internal/sema"
)

func (g *Gen) dbStmt(v *ast.DBStmt) {
	switch v.Kind {
	case "OPEN":
		g.dbOpen(v)
	case "CLOSE":
		g.dbClose(v)
	case "EXEC":
		g.dbExec(v)
	case "SELECT":
		g.dbSelect(v)
	case "CURSOR":
		g.dbCursor(v)
	case "FETCH":
		g.dbFetch(v)
	case "CLOSE_CURSOR":
		g.dbCloseCursor(v)
	case "EXECSQL":
		g.emitStrOperand(v.SQL, "rcx", "rdx")
		g.use("cob_db_exec_cur")
		g.line("call cob_db_exec_cur")
	case "DB-COMMIT", "DB-ROLLBACK":
		g.dbTrans(v)
	case "ERROR":
		g.dbError(v)
	}
}

func (g *Gen) dbHandleVal(ref *ast.Ref) {
	if ref == nil {
		g.line("xor eax, eax")
		return
	}
	sym := g.pr.Resolve(ref)
	if sym == nil {
		g.line("xor eax, eax")
		return
	}
	idx := g.alloc()
	g.loadNum(sym, ref, idx)
	g.line("lea rcx, [%s]", g.tmp(idx))
	g.use("cob_to_i64")
	g.line("call cob_to_i64")
}

func (g *Gen) dbStoreInt(ref *ast.Ref) {
	if ref == nil {
		return
	}
	sym := g.pr.Resolve(ref)
	if sym == nil {
		return
	}
	g.line("mov rcx, rax")
	g.line("mov rdx, 0")
	tmp := g.alloc()
	g.line("lea r8, [%s]", g.tmp(tmp))
	g.use("cob_num_from_i64")
	g.line("call cob_num_from_i64")
	g.storeNum(tmp, sym, ref, false)
}

func (g *Gen) dbBuildCols(refs []*ast.Ref, asParam bool) (int, int) {
	base := g.dbTop
	n := 0
	for _, r := range refs {
		sym := g.pr.Resolve(r)
		if sym == nil {
			continue
		}
		var kind int
		if asParam {
			if sym.Kind == sema.KindNumeric {
				if sym.Scale > 0 {
					kind = 2
				} else {
					kind = 1
				}
			} else {
				kind = 0
			}
		} else {
			if sym.Kind == sema.KindNumeric {
				kind = 1
			} else {
				kind = 0
			}
		}
		off := (base + n) * 32
		g.addr("r11", sym, r)
		g.line("mov [cob_dbcols+%d], r11", off)
		if kind == 0 {
			g.line("mov qword [cob_dbcols+%d], 0", off+8)
			g.line("mov qword [cob_dbcols+%d], 0", off+16)
			g.line("mov qword [cob_dbcols+%d], %d", off+24, g.itemLen(sym, r))
		} else {
			g.line("mov qword [cob_dbcols+%d], %d", off+8, descOf(sym))
			g.line("mov qword [cob_dbcols+%d], %d", off+16, kind)
			g.line("mov qword [cob_dbcols+%d], 0", off+24)
		}
		n++
	}
	g.dbTop = base + n
	return base, n
}

func (g *Gen) dbPushArg(reg string, base, n int) {
	if n > 0 {
		g.line("lea %s, [cob_dbcols+%d]", reg, base*32)
	} else {
		g.line("xor %s, %s", reg, reg)
	}
}

func (g *Gen) dbOpen(v *ast.DBStmt) {
	if v.SQL == nil {
		return
	}
	g.emitStrOperand(v.SQL, "rcx", "rdx")
	g.use("cob_db_open")
	g.line("call cob_db_open")
	if len(v.Into) > 0 {
		g.dbStoreInt(v.Into[0])
	}
}

func (g *Gen) dbClose(v *ast.DBStmt) {
	g.dbHandleVal(v.Hand)
	g.line("mov rcx, rax")
	g.use("cob_db_close")
	g.line("call cob_db_close")
}

func (g *Gen) dbExec(v *ast.DBStmt) {
	pbase, np := g.dbBuildCols(v.Using, true)
	g.dbHandleVal(v.Hand)
	g.line("mov [cob_sa], rax")
	if v.SQL != nil {
		g.emitStrOperand(v.SQL, "r10", "r11")
		g.line("mov rdx, r10")
		g.line("mov r8, r11")
	} else {
		g.line("xor rdx, rdx")
		g.line("xor r8, r8")
	}
	g.line("mov r9, %d", np)
	g.dbPushArg("rax", pbase, np)
	g.line("mov [rsp+32], rax")
	g.line("mov rcx, [cob_sa]")
	g.use("cob_db_exec")
	g.line("call cob_db_exec")
	if v.Status != nil {
		g.dbStoreInt(v.Status)
	}
}

func (g *Gen) dbSelect(v *ast.DBStmt) {
	pbase, np := g.dbBuildCols(v.Using, true)
	cbase, nc := g.dbBuildCols(v.Into, false)
	g.dbHandleVal(v.Hand)
	g.line("mov [cob_sa], rax")
	if v.SQL != nil {
		g.emitStrOperand(v.SQL, "r10", "r11")
		g.line("mov rdx, r10")
		g.line("mov r8, r11")
	} else {
		g.line("xor rdx, rdx")
		g.line("xor r8, r8")
	}
	g.line("mov r9, %d", np)
	g.dbPushArg("rax", pbase, np)
	g.line("mov [rsp+32], rax")
	g.line("mov qword [rsp+40], %d", nc)
	g.dbPushArg("rax", cbase, nc)
	g.line("mov [rsp+48], rax")
	g.line("mov rcx, [cob_sa]")
	g.use("cob_db_select")
	g.line("call cob_db_select")
	if v.Status != nil {
		g.dbStoreInt(v.Status)
	}
}

func (g *Gen) dbCursor(v *ast.DBStmt) {
	pbase, np := g.dbBuildCols(v.Using, true)
	g.dbHandleVal(v.Hand)
	g.line("mov [cob_sa], rax")
	if v.SQL != nil {
		g.emitStrOperand(v.SQL, "r10", "r11")
		g.line("mov rdx, r10")
		g.line("mov r8, r11")
	} else {
		g.line("xor rdx, rdx")
		g.line("xor r8, r8")
	}
	g.line("mov r9, %d", np)
	g.dbPushArg("rax", pbase, np)
	g.line("mov [rsp+32], rax")
	g.line("mov rcx, [cob_sa]")
	g.use("cob_db_cursor")
	g.line("call cob_db_cursor")
	if len(v.Into) > 0 {
		g.dbStoreInt(v.Into[0])
	}
}

func (g *Gen) dbFetch(v *ast.DBStmt) {
	cbase, nc := g.dbBuildCols(v.Into, false)
	g.dbHandleVal(v.Hand)
	g.line("mov rcx, rax")
	g.line("mov rdx, %d", nc)
	g.dbPushArg("r8", cbase, nc)
	g.use("cob_db_fetch")
	g.line("call cob_db_fetch")
	if v.Status != nil {
		g.dbStoreInt(v.Status)
	}
}

func (g *Gen) dbCloseCursor(v *ast.DBStmt) {
	g.dbHandleVal(v.Hand)
	g.line("mov rcx, rax")
	g.use("cob_db_close_cursor")
	g.line("call cob_db_close_cursor")
}

func (g *Gen) dbTrans(v *ast.DBStmt) {
	if v.Hand != nil {
		g.dbHandleVal(v.Hand)
	} else {
		g.use("cob_db_current")
		g.line("call cob_db_current")
	}
	g.line("mov rcx, rax")
	fn := "cob_db_commit"
	if v.Kind == "DB-ROLLBACK" {
		fn = "cob_db_rollback"
	}
	g.use(fn)
	g.line("call %s", fn)
}

func (g *Gen) dbError(v *ast.DBStmt) {
	if len(v.Into) == 0 {
		return
	}
	sym := g.pr.Resolve(v.Into[0])
	if sym == nil {
		return
	}
	g.addr("rcx", sym, v.Into[0])
	g.line("mov rdx, %d", g.itemLen(sym, v.Into[0]))
	g.use("cob_db_error")
	g.line("call cob_db_error")
}
