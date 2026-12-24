package codegen

import (
	"cobc/internal/ast"
	"cobc/internal/sema"
)

func (g *Gen) isNumeric(e ast.Expr) bool {
	switch v := e.(type) {
	case *ast.IntLit:
		return true
	case *ast.FigLit:
		return v.Name == "ZERO" || v.Name == "ZEROS" || v.Name == "ZEROES"
	case *ast.Ident:
		sym := g.pr.Resolve(v.Ref)
		return sym != nil && sym.Kind == sema.KindNumeric
	case *ast.BinExpr, *ast.UnaryExpr, *ast.FuncCall:
		return true
	}
	return false
}

func setccInstr(op string) string {
	switch op {
	case "=":
		return "sete al"
	case "<>":
		return "setne al"
	case "<":
		return "setl al"
	case ">":
		return "setg al"
	case "<=":
		return "setle al"
	case ">=":
		return "setge al"
	}
	return "sete al"
}

func (g *Gen) evalCond(c ast.Condition) {
	switch v := c.(type) {
	case *ast.RelCond:
		g.condRel(v)
	case *ast.ClassCond:
		g.condClass(v)
	case *ast.SignCond:
		g.condSign(v)
	case *ast.CondNameCond:
		g.condName(v)
	case *ast.NegCond:
		g.evalCond(v.X)
		g.line("xor al, 1")
	case *ast.BinCond:
		g.condBin(v)
	case *ast.ParenCond:
		g.evalCond(v.X)
	default:
		g.line("mov al, 0")
	}
}

func (g *Gen) condRel(v *ast.RelCond) {
	if g.isNumeric(v.L) && g.isNumeric(v.R) {
		a := g.evalNum(v.L)
		b := g.evalNum(v.R)
		g.line("lea rcx, [%s]", g.tmp(a))
		g.line("lea rdx, [%s]", g.tmp(b))
		g.use("cob_cmp_num")
		g.line("call cob_cmp_num")
		g.line("cmp eax, 0")
		g.line("%s", setccInstr(v.Op))
		return
	}
	g.emitStrOperand(v.L, "r10", "r11")
	g.line("mov [cob_sa], r10")
	g.line("mov [cob_sal], r11")
	g.emitStrOperand(v.R, "r10", "r11")
	g.line("mov rcx, [cob_sa]")
	g.line("mov rdx, [cob_sal]")
	g.line("mov r8, r10")
	g.line("mov r9, r11")
	g.use("cob_cmp_str")
	g.line("call cob_cmp_str")
	g.line("cmp eax, 0")
	g.line("%s", setccInstr(v.Op))
}

func (g *Gen) condClass(v *ast.ClassCond) {
	if g.isNumeric(v.X) {
		g.line("mov al, 1")
		return
	}
	g.emitStrOperand(v.X, "rcx", "rdx")
	fn := "cob_is_numeric"
	switch v.Class {
	case "NUMERIC":
		fn = "cob_is_numeric"
	case "ALPHABETIC", "ALPHANUMERIC":
		fn = "cob_is_alphabetic"
	case "ALPHABETIC-LOWER":
		fn = "cob_is_alphabetic_lower"
	case "ALPHABETIC-UPPER":
		fn = "cob_is_alphabetic_upper"
	}
	g.use(fn)
	g.line("call %s", fn)
	g.line("test eax, eax")
	g.line("setne al")
}

func (g *Gen) condSign(v *ast.SignCond) {
	idx := g.evalNum(v.X)
	g.line("lea rcx, [%s]", g.tmp(idx))
	g.use("cob_sign")
	g.line("call cob_sign")
	g.line("cmp eax, 0")
	switch v.Sign {
	case "POSITIVE":
		g.line("setg al")
	case "NEGATIVE":
		g.line("setl al")
	case "ZERO":
		g.line("sete al")
	}
}

func (g *Gen) condName(v *ast.CondNameCond) {
	cn := g.pr.ResolveCondName(v.Ref)
	if cn == nil || cn.Parent == nil {
		g.line("mov al, 0")
		return
	}
	slot := g.allocBool()
	g.line("mov byte [cob_bool+%d], 0", slot)
	for _, val := range cn.Values {
		re := valueExpr(val)
		if re == nil {
			continue
		}
		rel := &ast.RelCond{L: &ast.Ident{Ref: &ast.Ref{Parts: []string{cn.Parent.Name}}}, Op: "=", R: re}
		g.evalCond(rel)
		g.line("or [cob_bool+%d], al", slot)
	}
	g.line("mov al, [cob_bool+%d]", slot)
}

func valueExpr(v *ast.Value) ast.Expr {
	if v == nil {
		return nil
	}
	if v.IsNum {
		return &ast.IntLit{Text: v.Num}
	}
	if v.Fig != "" {
		if v.Fig == "ALL" {
			return &ast.FigLit{Name: "ZERO"}
		}
		return &ast.FigLit{Name: v.Fig}
	}
	return &ast.StrLit{Text: v.Str}
}

func (g *Gen) condBin(v *ast.BinCond) {
	g.evalCond(v.L)
	slot := g.allocBool()
	g.line("mov [cob_bool+%d], al", slot)
	g.evalCond(v.R)
	g.line("mov cl, [cob_bool+%d]", slot)
	if v.Op == "AND" {
		g.line("and al, cl")
	} else {
		g.line("or al, cl")
	}
}
