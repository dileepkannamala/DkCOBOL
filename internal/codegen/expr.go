package codegen

import (
	"cobc/internal/ast"
	"cobc/internal/sema"
)

func (g *Gen) addr(reg string, sym *sema.Symbol, ref *ast.Ref) {
	hasSub := ref != nil && len(ref.Subscripts) > 0
	if hasSub {
		g.evalInt(ref.Subscripts[0])
		g.line("sub rax, 1")
		g.line("imul rax, %d", sym.ElemSize)
	}
	if sym.IsLinkage {
		g.line("mov %s, [cob_lkptrs+%d]", reg, sym.LinkageIndex*8)
		if sym.Offset != 0 {
			g.line("add %s, %d", reg, sym.Offset)
		}
	} else {
		g.line("lea %s, [%s+%d]", reg, bufOf(sym.Section), sym.Offset)
	}
	if hasSub {
		g.line("add %s, rax", reg)
	}
}

func (g *Gen) itemLen(sym *sema.Symbol, ref *ast.Ref) int {
	if ref != nil && len(ref.Subscripts) > 0 {
		return sym.ElemSize
	}
	return sym.Size
}

func (g *Gen) evalInt(e ast.Expr) {
	switch v := e.(type) {
	case *ast.IntLit:
		g.line("mov rax, %s", v.Text)
	case *ast.Ident:
		sym := g.pr.Resolve(v.Ref)
		if sym != nil && sym.Kind == sema.KindIndex {
			g.addr("rcx", sym, v.Ref)
			g.line("mov rax, [rcx]")
			return
		}
		idx := g.evalNum(e)
		g.line("lea rcx, [%s]", g.tmp(idx))
		g.use("cob_to_i64")
		g.line("call cob_to_i64")
	default:
		idx := g.evalNum(e)
		g.line("lea rcx, [%s]", g.tmp(idx))
		g.use("cob_to_i64")
		g.line("call cob_to_i64")
	}
}

func exprIsNumeric(e ast.Expr) bool {
	switch v := e.(type) {
	case *ast.IntLit:
		return true
	case *ast.FigLit:
		u := v.Name
		return u == "ZERO" || u == "ZEROS" || u == "ZEROES"
	case *ast.Ident:
		return false
	case *ast.BinExpr, *ast.UnaryExpr:
		return true
	case *ast.FuncCall:
		return true
	}
	return false
}

func (g *Gen) evalNum(e ast.Expr) int {
	switch v := e.(type) {
	case *ast.IntLit:
		idx := g.alloc()
		lbl := g.strLit(v.Text)
		g.line("lea rcx, [%s]", lbl)
		g.line("lea rdx, [%s]", g.tmp(idx))
		g.use("cob_num_from_str")
		g.line("call cob_num_from_str")
		return idx
	case *ast.StrLit:
		idx := g.alloc()
		lbl := g.strLit(v.Text)
		g.line("lea rcx, [%s]", lbl)
		g.line("lea rdx, [%s]", g.tmp(idx))
		g.use("cob_num_from_str")
		g.line("call cob_num_from_str")
		return idx
	case *ast.FigLit:
		idx := g.alloc()
		g.line("lea rcx, [%s]", g.tmp(idx))
		g.use("cob_num_zero")
		g.line("call cob_num_zero")
		return idx
	case *ast.Ident:
		sym := g.pr.Resolve(v.Ref)
		idx := g.alloc()
		if sym == nil {
			return idx
		}
		g.loadNum(sym, v.Ref, idx)
		return idx
	case *ast.BinExpr:
		a := g.evalNum(v.L)
		b := g.evalNum(v.R)
		out := g.alloc()
		fn := map[string]string{"+": "cob_add", "-": "cob_sub", "*": "cob_mul", "/": "cob_div", "**": "cob_pow"}[v.Op]
		g.line("lea rcx, [%s]", g.tmp(a))
		g.line("lea rdx, [%s]", g.tmp(b))
		g.line("lea r8, [%s]", g.tmp(out))
		g.use(fn)
		g.line("call %s", fn)
		return out
	case *ast.UnaryExpr:
		a := g.evalNum(v.X)
		out := g.alloc()
		g.line("lea rcx, [%s]", g.tmp(a))
		g.line("lea rdx, [%s]", g.tmp(out))
		g.use("cob_copy")
		g.line("call cob_copy")
		if v.Op == "-" {
			g.line("lea rcx, [%s]", g.tmp(out))
			g.use("cob_neg")
			g.line("call cob_neg")
		}
		return out
	case *ast.FuncCall:
		return g.evalFuncNum(v)
	}
	idx := g.alloc()
	g.line("lea rcx, [%s]", g.tmp(idx))
	g.use("cob_num_zero")
	g.line("call cob_num_zero")
	return idx
}

func (g *Gen) loadNum(sym *sema.Symbol, ref *ast.Ref, idx int) {
	g.addr("rcx", sym, ref)
	g.line("mov rdx, %d", descOf(sym))
	g.line("lea r8, [%s]", g.tmp(idx))
	g.use("cob_load")
	g.line("call cob_load")
}

func (g *Gen) storeNum(idx int, sym *sema.Symbol, ref *ast.Ref, rounded bool) {
	r := 0
	if rounded {
		r = 1
	}
	switch sym.Kind {
	case sema.KindNumericEdited:
		g.addr("rdx", sym, ref)
		g.line("lea rcx, [%s]", g.tmp(idx))
		g.line("mov r8, %d", g.itemLen(sym, ref))
		pl, plen := g.picLit(sym)
		g.line("lea r9, [%s]", pl)
		g.line("mov qword [rsp+32], %d", plen)
		g.line("mov qword [rsp+40], 0")
		g.use("cob_edit")
		g.line("call cob_edit")
	case sema.KindNumeric:
		g.addr("rdx", sym, ref)
		g.line("lea rcx, [%s]", g.tmp(idx))
		g.line("mov r8, %d", descOf(sym))
		g.line("mov r9, %d", r)
		g.use("cob_store")
		g.line("call cob_store")
	default:
		scr := g.allocScratch()
		g.line("lea rcx, [%s]", g.tmp(idx))
		g.line("lea rdx, [cob_sbuf+%d]", scr*256)
		g.line("mov r8, 255")
		g.use("cob_num_to_str")
		g.line("call cob_num_to_str")
		g.line("mov r9, rax")
		g.line("lea r8, [cob_sbuf+%d]", scr*256)
		g.addr("rcx", sym, ref)
		g.line("mov rdx, %d", g.itemLen(sym, ref))
		g.use("cob_move_str")
		g.line("call cob_move_str")
	}
}

func (g *Gen) picLit(sym *sema.Symbol) (string, int) {
	pic := ""
	if sym.Pic != nil {
		pic = sym.Pic.Raw
	}
	exp := sema.ExpandPicture(pic)
	joined := ""
	for _, s := range exp {
		joined += s
	}
	return g.strLit(joined), len(joined)
}

func (g *Gen) evalFuncNum(v *ast.FuncCall) int {
	out := g.alloc()
	name := v.Name
	numeric1 := func(fn string) int {
		a := g.evalNum(v.Args[0])
		g.line("lea rcx, [%s]", g.tmp(a))
		g.line("lea rdx, [%s]", g.tmp(out))
		g.use(fn)
		g.line("call %s", fn)
		return out
	}
	numeric2 := func(fn string) int {
		a := g.evalNum(v.Args[0])
		b := g.evalNum(v.Args[1])
		g.line("lea rcx, [%s]", g.tmp(a))
		g.line("lea rdx, [%s]", g.tmp(b))
		g.line("lea r8, [%s]", g.tmp(out))
		g.use(fn)
		g.line("call %s", fn)
		return out
	}
	switch name {
	case "INTEGER":
		return numeric1("cob_func_int")
	case "ABS":
		return numeric1("cob_func_abs")
	case "SQRT":
		return numeric1("cob_func_sqrt")
	case "MOD":
		return numeric2("cob_func_mod")
	case "MAX":
		return numeric2("cob_func_max")
	case "MIN":
		return numeric2("cob_func_min")
	case "POWER":
		return numeric2("cob_func_power")
	case "PI":
		g.line("lea rcx, [%s]", g.tmp(out))
		g.use("cob_func_pi")
		g.line("call cob_func_pi")
		return out
	case "RANDOM":
		g.use("cob_func_random")
		g.line("call cob_func_random")
		g.line("mov rcx, rax")
		g.line("mov rdx, 0")
		g.line("lea r8, [%s]", g.tmp(out))
		g.use("cob_num_from_i64")
		g.line("call cob_num_from_i64")
		return out
	case "LENGTH":
		g.emitStrOperand(v.Args[0], "rcx", "rdx")
		g.use("cob_func_length")
		g.line("call cob_func_length")
		g.line("mov rcx, rax")
		g.line("mov rdx, 0")
		g.line("lea r8, [%s]", g.tmp(out))
		g.use("cob_num_from_i64")
		g.line("call cob_num_from_i64")
		return out
	case "NUMVAL":
		g.emitStrOperand(v.Args[0], "rcx", "rdx")
		g.line("lea r8, [%s]", g.tmp(out))
		g.use("cob_func_numval")
		g.line("call cob_func_numval")
		return out
	}
	g.line("lea rcx, [%s]", g.tmp(out))
	g.use("cob_num_zero")
	g.line("call cob_num_zero")
	return out
}

func (g *Gen) emitStrOperand(e ast.Expr, addrReg, lenReg string) {
	switch v := e.(type) {
	case *ast.StrLit:
		lbl := g.strLit(v.Text)
		g.line("lea %s, [%s]", addrReg, lbl)
		g.line("mov %s, %d", lenReg, len(v.Text))
	case *ast.FigLit:
		switch v.Name {
		case "SPACE", "SPACES":
			g.line("lea %s, [cobspaces]", addrReg)
			g.line("mov %s, 1", lenReg)
		case "ZERO", "ZEROS", "ZEROES":
			g.line("lea %s, [cobzeros]", addrReg)
			g.line("mov %s, 1", lenReg)
		case "QUOTE", "QUOTES":
			g.line("lea %s, [cobquote]", addrReg)
			g.line("mov %s, 1", lenReg)
		case "HIGH-VALUE", "HIGH-VALUES":
			g.line("lea %s, [cobhigh]", addrReg)
			g.line("mov %s, 1", lenReg)
		case "LOW-VALUE", "LOW-VALUES":
			g.line("lea %s, [coblow]", addrReg)
			g.line("mov %s, 1", lenReg)
		default:
			g.line("lea %s, [cobspaces]", addrReg)
			g.line("mov %s, 1", lenReg)
		}
	case *ast.Ident:
		sym := g.pr.Resolve(v.Ref)
		if sym == nil {
			g.line("lea %s, [cobspaces]", addrReg)
			g.line("mov %s, 1", lenReg)
			return
		}
		if sym.Kind == sema.KindNumeric {
			g.numToStrBuf(e, addrReg, lenReg)
			return
		}
		g.addr(addrReg, sym, v.Ref)
		g.line("mov %s, %d", lenReg, g.itemLen(sym, v.Ref))
	case *ast.FuncCall:
		g.emitFuncStr(v, addrReg, lenReg)
	default:
		g.numToStrBuf(e, addrReg, lenReg)
	}
}

func (g *Gen) numToStrBuf(e ast.Expr, addrReg, lenReg string) {
	scr := g.allocScratch()
	idx := g.evalNum(e)
	g.line("lea rcx, [%s]", g.tmp(idx))
	g.line("lea rdx, [cob_sbuf+%d]", scr*256)
	g.line("mov r8, 255")
	g.use("cob_num_to_str")
	g.line("call cob_num_to_str")
	g.line("lea %s, [cob_sbuf+%d]", addrReg, scr*256)
	g.line("mov %s, rax", lenReg)
}

func (g *Gen) emitFuncStr(v *ast.FuncCall, addrReg, lenReg string) {
	scr := g.allocScratch()
	switch v.Name {
	case "UPPER-CASE":
		g.emitStrOperand(v.Args[0], "rcx", "rdx")
		g.line("lea r8, [cob_sbuf+%d]", scr*256)
		g.use("cob_func_upper")
		g.line("call cob_func_upper")
		g.line("lea %s, [cob_sbuf+%d]", addrReg, scr*256)
		if lenReg != "rax" {
			g.line("mov %s, rax", lenReg)
		}
	case "LOWER-CASE":
		g.emitStrOperand(v.Args[0], "rcx", "rdx")
		g.line("lea r8, [cob_sbuf+%d]", scr*256)
		g.use("cob_func_lower")
		g.line("call cob_func_lower")
		g.line("lea %s, [cob_sbuf+%d]", addrReg, scr*256)
		if lenReg != "rax" {
			g.line("mov %s, rax", lenReg)
		}
	case "TRIM":
		g.emitStrOperand(v.Args[0], "rcx", "rdx")
		g.line("lea r8, [cob_sbuf+%d]", scr*256)
		g.line("mov r9, 2")
		g.use("cob_func_trim")
		g.line("call cob_func_trim")
		g.line("lea %s, [cob_sbuf+%d]", addrReg, scr*256)
		if lenReg != "rax" {
			g.line("mov %s, rax", lenReg)
		}
	default:
		g.line("lea %s, [cobspaces]", addrReg)
		g.line("mov %s, 1", lenReg)
	}
}
