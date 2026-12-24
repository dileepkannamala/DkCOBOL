package codegen

import (
	"cobc/internal/ast"
	"cobc/internal/sema"
)

func (g *Gen) resetTemps() {
	g.tmpTop = 0
	g.boolTop = 0
	g.scratchN = 0
	g.dbTop = 0
}

func (g *Gen) emitInitValues() {
	for _, s := range g.pr.Symbols {
		if s.Section == "WS" || s.Section == "LS" {
			g.initSymValue(s, &ast.Ref{Parts: []string{s.Name}})
		}
	}
}

func (g *Gen) initSymValue(sym *sema.Symbol, ref *ast.Ref) {
	if sym.Kind == sema.KindGroup {
		for _, c := range sym.Children {
			g.initSymValue(c, &ast.Ref{Parts: []string{c.Name}})
		}
		return
	}
	if sym.Item == nil || sym.Item.Value == nil {
		return
	}
	v := sym.Item.Value
	if sym.Kind == sema.KindNumeric || sym.Kind == sema.KindNumericEdited {
		tmp := g.alloc()
		lbl := ""
		if v.IsNum {
			lbl = g.strLit(v.Num)
		} else if v.Fig == "ZERO" || v.Fig == "ZEROS" || v.Fig == "ZEROES" {
			g.line("lea rcx, [%s]", g.tmp(tmp))
			g.use("cob_num_zero")
			g.line("call cob_num_zero")
			g.storeNum(tmp, sym, ref, false)
			return
		} else if v.Str != "" {
			lbl = g.strLit(v.Str)
		} else {
			return
		}
		g.line("lea rcx, [%s]", lbl)
		g.line("lea rdx, [%s]", g.tmp(tmp))
		g.use("cob_num_from_str")
		g.line("call cob_num_from_str")
		g.storeNum(tmp, sym, ref, false)
		return
	}
	switch v.Fig {
	case "SPACE", "SPACES":
		g.fillItem(sym, ref, 32)
		return
	case "ZERO", "ZEROS", "ZEROES":
		g.fillItem(sym, ref, 48)
		return
	case "HIGH-VALUE", "HIGH-VALUES":
		g.fillItem(sym, ref, 255)
		return
	case "LOW-VALUE", "LOW-VALUES":
		g.fillItem(sym, ref, 0)
		return
	case "QUOTE", "QUOTES":
		g.fillItem(sym, ref, 34)
		return
	}
	if v.Str != "" {
		lbl := g.strLit(v.Str)
		g.line("lea r8, [%s]", lbl)
		g.line("mov r9, %d", len(v.Str))
		g.addr("rcx", sym, ref)
		g.line("mov rdx, %d", g.itemLen(sym, ref))
		g.use("cob_move_str")
		g.line("call cob_move_str")
	}
}

func (g *Gen) emitStatements(list []ast.Statement, exit string) {
	for _, s := range list {
		if pd, ok := s.(*ast.ParagraphDecl); ok {
			g.raw(".Lp_%s:", sanitize(pd.Name))
			if pd.Section {
				g.raw(".Ls_%s:", sanitize(pd.Name))
			}
			continue
		}
		g.stmtOne(s, exit)
	}
}

func (g *Gen) stmtOne(s ast.Statement, exit string) {
	g.resetTemps()
	switch v := s.(type) {
	case *ast.MoveStmt:
		g.moveStmt(v)
	case *ast.DisplayStmt:
		g.displayStmt(v)
	case *ast.AcceptStmt:
		g.acceptStmt(v)
	case *ast.ComputeStmt:
		g.computeStmt(v)
	case *ast.ArithStmt:
		g.arithStmt(v)
	case *ast.IfStmt:
		g.ifStmt(v, exit)
	case *ast.EvaluateStmt:
		g.evaluateStmt(v, exit)
	case *ast.PerformStmt:
		g.performStmt(v, exit)
	case *ast.GoToStmt:
		g.goToStmt(v)
	case *ast.StopStmt:
		g.use("cob_exit")
		g.line("mov rcx, 0")
		g.line("call cob_exit")
	case *ast.CallStmt:
		g.callStmt(v)
	case *ast.StringStmt:
		g.stringStmt(v)
	case *ast.UnstringStmt:
		g.unstringStmt(v)
	case *ast.InspectStmt:
		g.inspectStmt(v)
	case *ast.InitializeStmt:
		g.initializeStmt(v)
	case *ast.SetStmt:
		g.setStmt(v)
	case *ast.ExitStmt:
		g.exitStmt(v, exit)
	case *ast.ContinueStmt:
	case *ast.NextSentenceStmt:
		g.doExit(exit)
	case *ast.GoBackStmt:
		g.emitEpilogue()
	case *ast.OpenStmt:
		g.openStmt(v)
	case *ast.CloseStmt:
		g.closeStmt(v)
	case *ast.ReadStmt:
		g.readStmt(v, exit)
	case *ast.WriteStmt:
		g.writeStmt(v)
	case *ast.RewriteStmt:
	case *ast.DeleteStmt:
	case *ast.StartStmt:
	case *ast.DBStmt:
		g.dbStmt(v)
	}
}

func (g *Gen) doExit(exit string) {
	if exit != "" {
		g.line("jmp %s", exit)
	} else {
		g.emitEpilogue()
	}
}

func (g *Gen) exitStmt(v *ast.ExitStmt, exit string) {
	if v.Kind == "PROGRAM" {
		g.emitEpilogue()
		return
	}
	g.doExit(exit)
}

func (g *Gen) moveStmt(v *ast.MoveStmt) {
	if v.Corresponding {
		g.moveCorresponding(v)
		return
	}
	if f, ok := v.Src.(*ast.FigLit); ok {
		g.moveFig(f, v.Dsts)
		return
	}
	srcNum := g.isNumeric(v.Src)
	for _, d := range v.Dsts {
		sym := g.pr.Resolve(d)
		if sym == nil {
			continue
		}
		if sym.Kind == sema.KindNumeric || sym.Kind == sema.KindNumericEdited {
			if srcNum {
				idx := g.evalNum(v.Src)
				g.storeNum(idx, sym, d, false)
			} else {
				tmp := g.alloc()
				g.emitStrOperand(v.Src, "rcx", "rdx")
				g.line("lea r8, [%s]", g.tmp(tmp))
				g.use("cob_func_numval")
				g.line("call cob_func_numval")
				g.storeNum(tmp, sym, d, false)
			}
		} else {
			g.emitStrOperand(v.Src, "r8", "r9")
			g.addr("rcx", sym, d)
			g.line("mov rdx, %d", g.itemLen(sym, d))
			g.use("cob_move_str")
			g.line("call cob_move_str")
		}
	}
}

func (g *Gen) moveCorresponding(v *ast.MoveStmt) {
	if len(v.Dsts) == 0 {
		return
	}
	srcIdent, ok := v.Src.(*ast.Ident)
	if !ok {
		return
	}
	src := g.pr.Resolve(srcIdent.Ref)
	dst := g.pr.Resolve(v.Dsts[0])
	if src == nil || dst == nil {
		return
	}
	for _, sc := range src.Children {
		for _, dc := range dst.Children {
			if sc.Name == dc.Name && sc.Name != "FILLER" {
				ref1 := &ast.Ref{Parts: []string{sc.Name}}
				ref2 := &ast.Ref{Parts: []string{dc.Name}}
				g.copyItem(sc, ref1, dc, ref2)
			}
		}
	}
}

func (g *Gen) copyItem(src *sema.Symbol, sref *ast.Ref, dst *sema.Symbol, dref *ast.Ref) {
	if dst.Kind == sema.KindGroup {
		for _, dc := range dst.Children {
			for _, sc := range src.Children {
				if sc.Name == dc.Name {
					g.copyItem(sc, &ast.Ref{Parts: []string{sc.Name}}, dc, &ast.Ref{Parts: []string{dc.Name}})
				}
			}
		}
		return
	}
	if dst.Kind == sema.KindNumeric && src.Kind == sema.KindNumeric {
		idx := g.alloc()
		g.loadNum(src, sref, idx)
		g.storeNum(idx, dst, dref, false)
		return
	}
	g.emitStrOperand(&ast.Ident{Ref: sref}, "r8", "r9")
	g.addr("rcx", dst, dref)
	g.line("mov rdx, %d", g.itemLen(dst, dref))
	g.use("cob_move_str")
	g.line("call cob_move_str")
}

func (g *Gen) moveFig(f *ast.FigLit, dsts []*ast.Ref) {
	for _, d := range dsts {
		sym := g.pr.Resolve(d)
		if sym == nil {
			continue
		}
		switch f.Name {
		case "SPACE", "SPACES":
			g.fillItem(sym, d, 32)
		case "ZERO", "ZEROS", "ZEROES":
			if sym.Kind == sema.KindNumeric || sym.Kind == sema.KindNumericEdited {
				tmp := g.alloc()
				g.line("lea rcx, [%s]", g.tmp(tmp))
				g.use("cob_num_zero")
				g.line("call cob_num_zero")
				g.storeNum(tmp, sym, d, false)
			} else {
				g.fillItem(sym, d, 48)
			}
		case "HIGH-VALUE", "HIGH-VALUES":
			g.fillItem(sym, d, 255)
		case "LOW-VALUE", "LOW-VALUES":
			g.fillItem(sym, d, 0)
		case "QUOTE", "QUOTES":
			g.fillItem(sym, d, 34)
		case "ALL":
			ch := byte(' ')
			if l, ok := f.Repeat.(*ast.StrLit); ok && len(l.Text) > 0 {
				ch = l.Text[0]
			}
			g.fillItem(sym, d, int(ch))
		default:
			g.fillItem(sym, d, 32)
		}
	}
}

func (g *Gen) fillItem(sym *sema.Symbol, ref *ast.Ref, ch int) {
	g.addr("rcx", sym, ref)
	g.line("mov rdx, %d", g.itemLen(sym, ref))
	g.line("mov r8, %d", ch)
	g.use("cob_fill")
	g.line("call cob_fill")
}

func (g *Gen) displayItem(e ast.Expr) {
	switch v := e.(type) {
	case *ast.StrLit:
		lbl := g.strLit(v.Text)
		g.line("lea rcx, [%s]", lbl)
		g.line("mov rdx, %d", len(v.Text))
		g.use("cob_display_str")
		g.line("call cob_display_str")
	case *ast.FigLit:
		g.emitStrOperand(v, "rcx", "rdx")
		g.use("cob_display_str")
		g.line("call cob_display_str")
	case *ast.Ident:
		sym := g.pr.Resolve(v.Ref)
		if sym == nil {
			return
		}
		if sym.Kind == sema.KindNumeric {
			idx := g.evalNum(e)
			g.line("lea rcx, [%s]", g.tmp(idx))
			g.line("mov rdx, %d", descOf(sym))
			g.use("cob_display_num")
			g.line("call cob_display_num")
		} else {
			g.addr("rcx", sym, v.Ref)
			g.line("mov rdx, %d", g.itemLen(sym, v.Ref))
			g.use("cob_display_field")
			g.line("call cob_display_field")
		}
	default:
		g.numToStrBuf(e, "rcx", "rdx")
		g.use("cob_display_str")
		g.line("call cob_display_str")
	}
}

func (g *Gen) displayStmt(v *ast.DisplayStmt) {
	for _, it := range v.Items {
		g.displayItem(it)
	}
	if !v.NoAdv {
		g.use("cob_display_newline")
		g.line("call cob_display_newline")
	}
}

func (g *Gen) acceptStmt(v *ast.AcceptStmt) {
	sym := g.pr.Resolve(v.Dst)
	if sym == nil {
		return
	}
	switch v.From {
	case "DATE":
		g.addr("rcx", sym, v.Dst)
		g.line("mov rdx, %d", descOf(sym))
		g.line("mov r8, 0")
		g.use("cob_accept_datetime")
		g.line("call cob_accept_datetime")
		return
	case "TIME":
		g.addr("rcx", sym, v.Dst)
		g.line("mov rdx, %d", descOf(sym))
		g.line("mov r8, 1")
		g.use("cob_accept_datetime")
		g.line("call cob_accept_datetime")
		return
	case "DAY":
		g.addr("rcx", sym, v.Dst)
		g.line("mov rdx, %d", descOf(sym))
		g.line("mov r8, 2")
		g.use("cob_accept_datetime")
		g.line("call cob_accept_datetime")
		return
	}
	if sym.Kind == sema.KindNumeric {
		g.line("lea rcx, [cob_sbuf]")
		g.line("mov rdx, 4096")
		g.addr("r8", sym, v.Dst)
		g.line("mov r9, %d", descOf(sym))
		g.use("cob_accept_field")
		g.line("call cob_accept_field")
		return
	}
	g.line("lea rcx, [cob_sbuf]")
	g.line("mov rdx, 4095")
	g.use("cob_accept_line")
	g.line("call cob_accept_line")
	g.line("mov r9, rax")
	g.line("lea r8, [cob_sbuf]")
	g.addr("rcx", sym, v.Dst)
	g.line("mov rdx, %d", g.itemLen(sym, v.Dst))
	g.use("cob_move_str")
	g.line("call cob_move_str")
}

func (g *Gen) computeStmt(v *ast.ComputeStmt) {
	base := g.evalNum(v.Expr)
	endL := g.label()
	for _, d := range v.Dsts {
		sym := g.pr.Resolve(d)
		if sym == nil {
			continue
		}
		idx := base
		if v.Rounded {
			idx = g.alloc()
			g.line("lea rcx, [%s]", g.tmp(base))
			g.line("lea rdx, [%s]", g.tmp(idx))
			g.use("cob_copy")
			g.line("call cob_copy")
			g.line("lea rcx, [%s]", g.tmp(idx))
			g.line("mov rsi, %d", sym.Scale)
			g.line("mov rdx, rsi")
			g.use("cob_round")
			g.line("call cob_round")
		}
		if len(v.SizeErr) > 0 && sym.Kind == sema.KindNumeric {
			g.addr("rdx", sym, d)
			g.line("lea rcx, [%s]", g.tmp(idx))
			g.line("mov r8, %d", descOf(sym))
			g.line("mov r9, 0")
			g.use("cob_store")
			g.line("call cob_store")
			g.line("test eax, eax")
			okL := g.label()
			g.line("jz %s", okL)
			g.emitStatements(v.SizeErr, endL)
			g.raw("%s:", okL)
		} else {
			g.storeNum(idx, sym, d, false)
		}
	}
	g.raw("%s:", endL)
}

func (g *Gen) arithStmt(v *ast.ArithStmt) {
	switch v.Op {
	case "ADD":
		g.arithAdd(v)
	case "SUBTRACT":
		g.arithSubtract(v)
	case "MULTIPLY":
		g.arithMultiply(v)
	case "DIVIDE":
		g.arithDivide(v)
	}
}

func (g *Gen) sumOperands(exprs []ast.Expr) int {
	if len(exprs) == 0 {
		idx := g.alloc()
		g.line("lea rcx, [%s]", g.tmp(idx))
		g.use("cob_num_zero")
		g.line("call cob_num_zero")
		return idx
	}
	acc := g.evalNum(exprs[0])
	for _, e := range exprs[1:] {
		b := g.evalNum(e)
		out := g.alloc()
		g.line("lea rcx, [%s]", g.tmp(acc))
		g.line("lea rdx, [%s]", g.tmp(b))
		g.line("lea r8, [%s]", g.tmp(out))
		g.use("cob_add")
		g.line("call cob_add")
		acc = out
	}
	return acc
}

func (g *Gen) arithAdd(v *ast.ArithStmt) {
	sum := g.sumOperands(v.Operands)
	if len(v.Giving) > 0 {
		for _, d := range v.Giving {
			sym := g.pr.Resolve(d)
			if sym != nil {
				g.storeNum(sum, sym, d, v.Rounded)
			}
		}
		return
	}
	for _, d := range v.Dsts {
		sym := g.pr.Resolve(d)
		if sym == nil {
			continue
		}
		a := g.alloc()
		g.loadNum(sym, d, a)
		out := g.alloc()
		g.line("lea rcx, [%s]", g.tmp(a))
		g.line("lea rdx, [%s]", g.tmp(sum))
		g.line("lea r8, [%s]", g.tmp(out))
		g.use("cob_add")
		g.line("call cob_add")
		g.storeNum(out, sym, d, v.Rounded)
	}
}

func (g *Gen) arithSubtract(v *ast.ArithStmt) {
	sum := g.sumOperands(v.Operands)
	sub := func(base int, dst *ast.Ref, sym *sema.Symbol) {
		out := g.alloc()
		g.line("lea rcx, [%s]", g.tmp(base))
		g.line("lea rdx, [%s]", g.tmp(sum))
		g.line("lea r8, [%s]", g.tmp(out))
		g.use("cob_sub")
		g.line("call cob_sub")
		g.storeNum(out, sym, dst, v.Rounded)
	}
	if len(v.Giving) > 0 {
		if len(v.Dsts) > 0 {
			bs := g.pr.Resolve(v.Dsts[0])
			if bs != nil {
				base := g.alloc()
				g.loadNum(bs, v.Dsts[0], base)
				for _, d := range v.Giving {
					sym := g.pr.Resolve(d)
					if sym != nil {
						sub(base, d, sym)
					}
				}
			}
		}
		return
	}
	for _, d := range v.Dsts {
		sym := g.pr.Resolve(d)
		if sym == nil {
			continue
		}
		base := g.alloc()
		g.loadNum(sym, d, base)
		sub(base, d, sym)
	}
}

func (g *Gen) arithMultiply(v *ast.ArithStmt) {
	mult := func(a, b int) int {
		out := g.alloc()
		g.line("lea rcx, [%s]", g.tmp(a))
		g.line("lea rdx, [%s]", g.tmp(b))
		g.line("lea r8, [%s]", g.tmp(out))
		g.use("cob_mul")
		g.line("call cob_mul")
		return out
	}
	a := g.evalNum(v.Operands[0])
	if len(v.Giving) > 0 {
		if len(v.Dsts) > 0 {
			bs := g.pr.Resolve(v.Dsts[0])
			if bs != nil {
				b := g.alloc()
				g.loadNum(bs, v.Dsts[0], b)
				r := mult(a, b)
				for _, d := range v.Giving {
					sym := g.pr.Resolve(d)
					if sym != nil {
						g.storeNum(r, sym, d, v.Rounded)
					}
				}
			}
		}
		return
	}
	for _, d := range v.Dsts {
		sym := g.pr.Resolve(d)
		if sym == nil {
			continue
		}
		b := g.alloc()
		g.loadNum(sym, d, b)
		r := mult(a, b)
		g.storeNum(r, sym, d, v.Rounded)
	}
}

func (g *Gen) arithDivide(v *ast.ArithStmt) {
	a := g.evalNum(v.Operands[0])
	div := func(num, den int) int {
		out := g.alloc()
		g.line("lea rcx, [%s]", g.tmp(num))
		g.line("lea rdx, [%s]", g.tmp(den))
		g.line("lea r8, [%s]", g.tmp(out))
		g.use("cob_div")
		g.line("call cob_div")
		return out
	}
	into := v.DivMode != "BY"
	if len(v.Dsts) == 0 {
		return
	}
	bs := g.pr.Resolve(v.Dsts[0])
	if bs == nil {
		return
	}
	b := g.alloc()
	g.loadNum(bs, v.Dsts[0], b)
	var quo int
	if into {
		quo = div(b, a)
	} else {
		quo = div(a, b)
	}
	if len(v.Giving) > 0 {
		for _, d := range v.Giving {
			sym := g.pr.Resolve(d)
			if sym != nil {
				g.storeNum(quo, sym, d, v.Rounded)
			}
		}
		if v.Remainder != nil {
			rs := g.pr.Resolve(v.Remainder)
			if rs != nil {
				rem := g.alloc()
				g.line("lea rcx, [%s]", g.tmp(b))
				g.line("lea rdx, [%s]", g.tmp(a))
				g.line("lea r8, [%s]", g.tmp(rem))
				g.use("cob_func_mod")
				g.line("call cob_func_mod")
				g.storeNum(rem, rs, v.Remainder, false)
			}
		}
		return
	}
	g.storeNum(quo, bs, v.Dsts[0], v.Rounded)
	if len(v.Dsts) > 1 {
		for _, d := range v.Dsts[1:] {
			sym := g.pr.Resolve(d)
			if sym == nil {
				continue
			}
			bi := g.alloc()
			g.loadNum(sym, d, bi)
			var q int
			if into {
				q = div(bi, a)
			} else {
				q = div(a, bi)
			}
			g.storeNum(q, sym, d, v.Rounded)
		}
	}
}

func (g *Gen) ifStmt(v *ast.IfStmt, exit string) {
	g.evalCond(v.Cond)
	elseL := g.label()
	endL := g.label()
	g.line("test al, al")
	g.line("jz %s", elseL)
	g.emitStatements(v.Then, exit)
	g.line("jmp %s", endL)
	g.raw("%s:", elseL)
	g.emitStatements(v.Else, exit)
	g.raw("%s:", endL)
}

func (g *Gen) evaluateStmt(v *ast.EvaluateStmt, exit string) {
	endL := g.label()
	for _, w := range v.Whens {
		if w.IsOther {
			g.emitStatements(w.Body, exit)
			g.line("jmp %s", endL)
			break
		}
		nextL := g.label()
		g.whenCond(v.Subjects, w)
		g.line("test al, al")
		g.line("jz %s", nextL)
		g.emitStatements(w.Body, exit)
		g.line("jmp %s", endL)
		g.raw("%s:", nextL)
	}
	g.raw("%s:", endL)
}

func (g *Gen) whenCond(subjects []ast.Expr, w *ast.When) {
	slot := g.allocBool()
	g.line("mov byte [cob_bool+%d], 0", slot)
	for i, obj := range w.Subjects {
		var subj ast.Expr
		if len(subjects) == 0 {
			continue
		}
		if i < len(subjects) {
			subj = subjects[i]
		} else {
			subj = subjects[len(subjects)-1]
		}
		if be, ok := obj.(*ast.BinExpr); ok && be.Op == "RANGE" {
			g.evalCond(&ast.RelCond{L: subj, Op: ">=", R: be.L})
			lo := g.allocBool()
			g.line("mov [cob_bool+%d], al", lo)
			g.evalCond(&ast.RelCond{L: subj, Op: "<=", R: be.R})
			g.line("mov cl, [cob_bool+%d]", lo)
			g.line("and al, cl")
		} else {
			g.evalCond(&ast.RelCond{L: subj, Op: "=", R: obj})
		}
		g.line("or [cob_bool+%d], al", slot)
	}
	g.line("mov al, [cob_bool+%d]", slot)
}

func (g *Gen) performStmt(v *ast.PerformStmt, exit string) {
	bodyFn := func(exitLabel string) {
		if v.Target != "" {
			g.perfDepth++
			if g.perfDepth > 40 {
				g.perfDepth--
				return
			}
			g.inlineParagraphs(v.Target, v.Through, exitLabel)
			g.perfDepth--
			return
		}
		g.emitStatements(v.Body, exitLabel)
	}
	g.performLoop(v, bodyFn)
}

func (g *Gen) inlineParagraphs(target, through, exitLabel string) {
	start, ok := g.paraIdx[target]
	if !ok {
		g.use("cob_exit")
		g.line("mov rcx, 9")
		g.line("call cob_exit")
		return
	}
	endIdx := len(g.body)
	if through != "" {
		if ti, ok := g.paraIdx[through]; ok {
			endIdx = g.nextPara(ti)
		}
	} else {
		endIdx = g.nextPara(start)
	}
	slice := g.body[start:endIdx]
	for _, s := range slice {
		if _, ok := s.(*ast.ParagraphDecl); ok {
			continue
		}
		g.stmtOne(s, exitLabel)
	}
}

func (g *Gen) nextPara(from int) int {
	for i := from + 1; i < len(g.body); i++ {
		if _, ok := g.body[i].(*ast.ParagraphDecl); ok {
			return i
		}
	}
	return len(g.body)
}

func (g *Gen) performLoop(v *ast.PerformStmt, body func(string)) {
	endL := g.label()
	g.exitStack = append(g.exitStack, endL)
	if v.Times != nil && len(v.Varying) == 0 {
		k := g.allocCtr()
		g.evalInt(v.Times)
		g.line("mov [cob_ctr+%d], rax", k*8)
		topL := g.label()
		g.raw("%s:", topL)
		g.line("cmp qword [cob_ctr+%d], 0", k*8)
		g.line("jle %s", endL)
		body(endL)
		g.line("sub qword [cob_ctr+%d], 1", k*8)
		g.line("jmp %s", topL)
		g.raw("%s:", endL)
		g.exitStack = g.exitStack[:len(g.exitStack)-1]
		return
	}
	if len(v.Varying) > 0 {
		g.emitVarying(v.Varying, v.Until, v.TestAfter, endL, body)
		g.raw("%s:", endL)
		g.exitStack = g.exitStack[:len(g.exitStack)-1]
		return
	}
	if len(v.Until) > 0 {
		topL := g.label()
		g.raw("%s:", topL)
		if !v.TestAfter {
			g.evalUntil(v.Until)
			g.line("test al, al")
			g.line("jnz %s", endL)
		}
		body(endL)
		if v.TestAfter {
			g.evalUntil(v.Until)
			g.line("test al, al")
			g.line("jnz %s", endL)
		}
		g.line("jmp %s", topL)
		g.raw("%s:", endL)
		g.exitStack = g.exitStack[:len(g.exitStack)-1]
		return
	}
	body(endL)
	g.raw("%s:", endL)
	g.exitStack = g.exitStack[:len(g.exitStack)-1]
}

func (g *Gen) evalUntil(conds []ast.Condition) {
	if len(conds) == 0 {
		g.line("mov al, 1")
		return
	}
	g.evalCond(conds[0])
	for _, c := range conds[1:] {
		slot := g.allocBool()
		g.line("mov [cob_bool+%d], al", slot)
		g.evalCond(c)
		g.line("mov cl, [cob_bool+%d]", slot)
		g.line("and al, cl")
	}
}

func (g *Gen) emitVarying(vs []*ast.Varying, until []ast.Condition, testAfter bool, endL string, body func(string)) {
	v := vs[0]
	sym := g.pr.Resolve(v.Ref)
	if sym == nil {
		return
	}
	if v.From != nil {
		idx := g.evalNum(v.From)
		g.storeNum(idx, sym, v.Ref, false)
	}
	topL := g.label()
	g.raw("%s:", topL)
	if !testAfter && len(until) > 0 {
		g.evalUntil(until)
		g.line("test al, al")
		g.line("jnz %s", endL)
	}
	if len(vs) > 1 {
		g.emitVarying(vs[1:], until, testAfter, endL, body)
	} else {
		body(endL)
	}
	if testAfter && len(until) > 0 {
		g.evalUntil(until)
		g.line("test al, al")
		g.line("jnz %s", endL)
	}
	cur := g.alloc()
	g.loadNum(sym, v.Ref, cur)
	inc := g.evalNum(v.By)
	out := g.alloc()
	g.line("lea rcx, [%s]", g.tmp(cur))
	g.line("lea rdx, [%s]", g.tmp(inc))
	g.line("lea r8, [%s]", g.tmp(out))
	g.use("cob_add")
	g.line("call cob_add")
	g.storeNum(out, sym, v.Ref, false)
	g.line("jmp %s", topL)
}

func (g *Gen) goToStmt(v *ast.GoToStmt) {
	if v.Depending != nil {
		g.evalInt(&ast.Ident{Ref: v.Depending})
		for i, t := range v.Targets {
			g.line("cmp rax, %d", i+1)
			g.line("je .Lp_%s", sanitize(t))
		}
		return
	}
	if len(v.Targets) > 0 {
		g.line("jmp .Lp_%s", sanitize(v.Targets[0]))
	}
}

func (g *Gen) callStmt(v *ast.CallStmt) {
	name := ""
	if s, ok := v.Name.(*ast.StrLit); ok {
		name = s.Text
	} else if id, ok := v.Name.(*ast.Ident); ok {
		name = id.Ref.Name()
	}
	for i, arg := range v.Using {
		reg := regArg(i)
		if reg == "" {
			break
		}
		if id, ok := arg.(*ast.Ident); ok {
			sym := g.pr.Resolve(id.Ref)
			if sym != nil {
				g.addr(reg, sym, id.Ref)
				continue
			}
		}
		g.line("xor %s, %s", reg, reg)
	}
	g.use("cob_prog_" + sanitize(name))
	g.line("call cob_prog_%s", sanitize(name))
}

func (g *Gen) stringStmt(v *ast.StringStmt) {
	sym := g.pr.Resolve(v.Dst)
	if sym == nil {
		return
	}
	ptrSym := (*sema.Symbol)(nil)
	if v.Pointer != nil {
		ptrSym = g.pr.Resolve(v.Pointer)
	}
	pos := g.allocCtr()
	g.line("mov qword [cob_ctr+%d], 1", pos*8)
	if ptrSym != nil {
		pi := g.alloc()
		g.loadNum(ptrSym, v.Pointer, pi)
		g.line("lea rcx, [%s]", g.tmp(pi))
		g.use("cob_to_i64")
		g.line("call cob_to_i64")
		g.line("mov [cob_ctr+%d], rax", pos*8)
	}
	ovL := g.label()
	doneL := g.label()
	for _, s := range v.Srcs {
		g.emitStrOperand(s.Value, "r8", "r9")
		g.addr("rcx", sym, v.Dst)
		g.line("mov rdx, %d", g.itemLen(sym, v.Dst))
		g.line("mov r10, [cob_ctr+%d]", pos*8)
		g.line("mov qword [rsp+32], r10")
		g.use("cob_str_concat")
		g.line("call cob_str_concat")
		g.line("cmp rax, 0")
		g.line("jl %s", ovL)
		g.line("mov [cob_ctr+%d], rax", pos*8)
	}
	g.line("jmp %s", doneL)
	g.raw("%s:", ovL)
	g.emitStatements(v.Overflow, doneL)
	g.raw("%s:", doneL)
	if ptrSym != nil {
		ptmp := g.alloc()
		g.line("mov rcx, [cob_ctr+%d]", pos*8)
		g.line("mov rdx, 0")
		g.line("lea r8, [%s]", g.tmp(ptmp))
		g.use("cob_num_from_i64")
		g.line("call cob_num_from_i64")
		g.storeNum(ptmp, ptrSym, v.Pointer, false)
	}
}

func (g *Gen) delimLen(e ast.Expr) int {
	switch v := e.(type) {
	case *ast.StrLit:
		return len(v.Text)
	case *ast.Ident:
		sym := g.pr.Resolve(v.Ref)
		if sym != nil {
			return g.itemLen(sym, v.Ref)
		}
	}
	return 1
}

func (g *Gen) unstringStmt(v *ast.UnstringStmt) {
	srcSym := g.pr.Resolve(v.Src)
	if srcSym == nil || len(v.Dsts) == 0 {
		return
	}
	srclen := g.itemLen(srcSym, v.Src)
	pos := g.allocCtr()
	g.line("mov qword [cob_ctr+%d], 1", pos*8)
	doneL := g.label()
	for _, d := range v.Dsts {
		ds := g.pr.Resolve(d.Ref)
		if ds == nil {
			continue
		}
		if len(v.Delims) == 0 {
			g.addr("r8", srcSym, v.Src)
			g.line("mov r9, %d", srclen)
			g.addr("rcx", ds, d.Ref)
			g.line("mov rdx, %d", g.itemLen(ds, d.Ref))
			g.use("cob_move_str")
			g.line("call cob_move_str")
			g.line("jmp %s", doneL)
			continue
		}
		noDelim := g.label()
		next := g.label()
		g.addr("rcx", srcSym, v.Src)
		g.line("mov rdx, %d", srclen)
		g.emitStrOperand(v.Delims[0], "r8", "r9")
		g.line("mov r10, [cob_ctr+%d]", pos*8)
		g.line("mov qword [rsp+32], r10")
		g.use("cob_str_find")
		g.line("call cob_str_find")
		g.line("test rax, rax")
		g.line("jz %s", noDelim)
		g.line("mov [cob_sa], rax")
		g.line("sub rax, [cob_ctr+%d]", pos*8)
		g.line("mov r9, rax")
		g.addr("r8", srcSym, v.Src)
		g.line("add r8, [cob_ctr+%d]", pos*8)
		g.line("sub r8, 1")
		g.addr("rcx", ds, d.Ref)
		g.line("mov rdx, %d", g.itemLen(ds, d.Ref))
		g.use("cob_move_str")
		g.line("call cob_move_str")
		dl := g.delimLen(v.Delims[0])
		g.line("mov r11, [cob_sa]")
		g.line("add r11, %d", dl)
		g.line("mov [cob_ctr+%d], r11", pos*8)
		g.line("jmp %s", next)
		g.raw("%s:", noDelim)
		g.line("mov r9, %d", srclen)
		g.line("sub r9, [cob_ctr+%d]", pos*8)
		g.line("add r9, 1")
		g.line("cmp r9, 0")
		g.line("jle %s", next)
		g.addr("r8", srcSym, v.Src)
		g.line("add r8, [cob_ctr+%d]", pos*8)
		g.line("sub r8, 1")
		g.addr("rcx", ds, d.Ref)
		g.line("mov rdx, %d", g.itemLen(ds, d.Ref))
		g.use("cob_move_str")
		g.line("call cob_move_str")
		g.line("mov qword [cob_ctr+%d], %d", pos*8, srclen+1)
		g.raw("%s:", next)
	}
	g.raw("%s:", doneL)
}

func (g *Gen) inspectStmt(v *ast.InspectStmt) {
	sym := g.pr.Resolve(v.Src)
	if sym == nil {
		return
	}
	scr := g.allocScratch()
	g.line("lea rcx, [cob_sbuf+%d]", scr*256)
	g.line("mov rdx, %d", g.itemLen(sym, v.Src))
	g.addr("r8", sym, v.Src)
	g.line("mov r9, %d", g.itemLen(sym, v.Src))
	g.use("cob_move_str")
	g.line("call cob_move_str")
	for _, t := range v.Tallying {
		ts := g.pr.Resolve(t.Target)
		if ts == nil {
			continue
		}
		tmp := g.alloc()
		switch t.Kind {
		case "CHARACTERS":
			g.line("mov rax, %d", g.itemLen(sym, v.Src))
		case "ALL", "LEADING", "FIRST":
			mode := 0
			if t.Kind == "LEADING" {
				mode = 1
			}
			g.line("lea rcx, [cob_sbuf+%d]", scr*256)
			g.line("mov rdx, %d", g.itemLen(sym, v.Src))
			g.strValToReg(t.Value, "r8", "r9")
			g.line("mov qword [rsp+32], %d", mode)
			g.use("cob_str_count")
			g.line("call cob_str_count")
		}
		g.line("mov rcx, rax")
		g.line("mov rdx, 0")
		g.line("lea r8, [%s]", g.tmp(tmp))
		g.use("cob_num_from_i64")
		g.line("call cob_num_from_i64")
		g.storeNum(tmp, ts, t.Target, false)
	}
	for _, r := range v.Replacing {
		fn := "cob_str_replace_all"
		isFirst := false
		switch r.Kind {
		case "FIRST":
			fn = "cob_str_replace_first"
			isFirst = true
		case "LEADING":
			fn = "cob_str_replace_leading"
		}
		g.line("lea rcx, [cob_sbuf+%d]", scr*256)
		g.line("mov rdx, %d", g.itemLen(sym, v.Src))
		g.strValToReg(r.From, "r8", "r9")
		g.strValToReg(r.To, "r10", "r11")
		g.line("mov qword [rsp+32], r10")
		g.line("mov qword [rsp+40], r11")
		if isFirst {
			g.line("mov qword [rsp+48], 1")
		}
		g.use(fn)
		g.line("call %s", fn)
	}
	g.addr("rcx", sym, v.Src)
	g.line("mov rdx, %d", g.itemLen(sym, v.Src))
	g.line("lea r8, [cob_sbuf+%d]", scr*256)
	g.line("mov r9, %d", g.itemLen(sym, v.Src))
	g.use("cob_move_str")
	g.line("call cob_move_str")
}

func (g *Gen) strValToReg(v *ast.Value, addrReg, lenReg string) {
	if v == nil {
		g.line("lea %s, [cobspaces]", addrReg)
		g.line("mov %s, 1", lenReg)
		return
	}
	if v.IsNum {
		lbl := g.strLit(v.Num)
		g.line("lea %s, [%s]", addrReg, lbl)
		g.line("mov %s, %d", lenReg, len(v.Num))
		return
	}
	if v.Fig != "" {
		g.line("lea %s, [cobspaces]", addrReg)
		g.line("mov %s, 1", lenReg)
		return
	}
	lbl := g.strLit(v.Str)
	g.line("lea %s, [%s]", addrReg, lbl)
	g.line("mov %s, %d", lenReg, len(v.Str))
}

func (g *Gen) initializeStmt(v *ast.InitializeStmt) {
	for _, r := range v.Refs {
		sym := g.pr.Resolve(r)
		if sym != nil {
			g.initSymbol(sym, r, v.Repls)
		}
	}
}

func (g *Gen) initSymbol(sym *sema.Symbol, ref *ast.Ref, repls []ast.InitRepl) {
	if sym.Kind == sema.KindGroup {
		for _, c := range sym.Children {
			g.initSymbol(c, &ast.Ref{Parts: []string{c.Name}}, repls)
		}
		return
	}
	cat := "ALPHANUMERIC"
	if sym.Kind == sema.KindNumeric || sym.Kind == sema.KindNumericEdited {
		cat = "NUMERIC"
	}
	for _, rp := range repls {
		if rp.Category == cat || rp.Category == "ALL" {
			if cat == "NUMERIC" && rp.Value != nil {
				tmp := g.alloc()
				if rp.Value.IsNum {
					lbl := g.strLit(rp.Value.Num)
					g.line("lea rcx, [%s]", lbl)
					g.line("lea rdx, [%s]", g.tmp(tmp))
					g.use("cob_num_from_str")
					g.line("call cob_num_from_str")
				} else {
					g.line("lea rcx, [%s]", g.tmp(tmp))
					g.use("cob_num_zero")
					g.line("call cob_num_zero")
				}
				g.storeNum(tmp, sym, ref, false)
				return
			}
		}
	}
	if cat == "NUMERIC" {
		tmp := g.alloc()
		g.line("lea rcx, [%s]", g.tmp(tmp))
		g.use("cob_num_zero")
		g.line("call cob_num_zero")
		g.storeNum(tmp, sym, ref, false)
		return
	}
	g.fillItem(sym, ref, 32)
}

func (g *Gen) setStmt(v *ast.SetStmt) {
	switch v.Kind {
	case "TRUE":
		for _, r := range v.Targets {
			cn := g.pr.ResolveCondName(r)
			if cn == nil || cn.Parent == nil {
				continue
			}
			px := valueExpr(firstValue(cn.Values))
			if px == nil {
				continue
			}
			tref := &ast.Ref{Parts: []string{cn.Parent.Name}}
			if cn.Parent.Kind == sema.KindNumeric {
				idx := g.evalNum(px)
				g.storeNum(idx, cn.Parent, tref, false)
			} else {
				g.emitStrOperand(px, "r8", "r9")
				g.addr("rcx", cn.Parent, tref)
				g.line("mov rdx, %d", cn.Parent.Size)
				g.use("cob_move_str")
				g.line("call cob_move_str")
			}
		}
	case "FALSE":
		for _, r := range v.Targets {
			cn := g.pr.ResolveCondName(r)
			if cn == nil || cn.Parent == nil {
				continue
			}
			tref := &ast.Ref{Parts: []string{cn.Parent.Name}}
			if cn.Parent.Kind == sema.KindNumeric {
				idx := g.alloc()
				g.line("lea rcx, [%s]", g.tmp(idx))
				g.use("cob_num_zero")
				g.line("call cob_num_zero")
				g.storeNum(idx, cn.Parent, tref, false)
			} else {
				g.fillItem(cn.Parent, tref, 32)
			}
		}
	case "UP", "DOWN":
		op := "cob_add"
		if v.Kind == "DOWN" {
			op = "cob_sub"
		}
		for _, r := range v.Targets {
			sym := g.pr.Resolve(r)
			if sym == nil {
				continue
			}
			if sym.Kind == sema.KindIndex {
				g.evalInt(v.Value)
				g.line("mov rcx, rax")
				g.addr("rdx", sym, r)
				g.line("mov rax, [rdx]")
				if v.Kind == "UP" {
					g.line("add rax, rcx")
				} else {
					g.line("sub rax, rcx")
				}
				g.line("mov [rdx], rax")
				continue
			}
			cur := g.alloc()
			g.loadNum(sym, r, cur)
			inc := g.evalNum(v.Value)
			out := g.alloc()
			g.line("lea rcx, [%s]", g.tmp(cur))
			g.line("lea rdx, [%s]", g.tmp(inc))
			g.line("lea r8, [%s]", g.tmp(out))
			g.use(op)
			g.line("call %s", op)
			g.storeNum(out, sym, r, false)
		}
	default:
		for _, r := range v.Targets {
			sym := g.pr.Resolve(r)
			if sym == nil {
				continue
			}
			if sym.Kind == sema.KindIndex {
				g.evalInt(v.Value)
				g.addr("rcx", sym, r)
				g.line("mov [rcx], rax")
				continue
			}
			if v.Value != nil && g.isNumeric(v.Value) {
				idx := g.evalNum(v.Value)
				g.storeNum(idx, sym, r, false)
			}
		}
	}
}

func firstValue(vs []*ast.Value) *ast.Value {
	if len(vs) == 0 {
		return nil
	}
	return vs[0]
}

func (g *Gen) openStmt(v *ast.OpenStmt) {
	for _, m := range v.Modes {
		for _, f := range m.Files {
			fi := g.pr.Files[f]
			if fi == nil {
				continue
			}
			id := g.fileID(f)
			mode := 0
			switch m.Mode {
			case "OUTPUT":
				mode = 1
			case "I-O":
				mode = 2
			case "EXTEND":
				mode = 3
			}
			g.line("mov rcx, %d", id)
			lbl := g.strLit(fi.AssignTo)
			g.line("lea rdx, [%s]", lbl)
			g.line("mov r8, %d", mode)
			g.use("cob_open")
			g.line("call cob_open")
		}
	}
}

func (g *Gen) closeStmt(v *ast.CloseStmt) {
	for _, f := range v.Files {
		id := g.fileID(f)
		g.line("mov rcx, %d", id)
		g.use("cob_close")
		g.line("call cob_close")
	}
}

func (g *Gen) fileID(name string) int {
	for i, n := range g.pr.FileOrder {
		if n == name {
			return i
		}
	}
	return 0
}

func (g *Gen) readStmt(v *ast.ReadStmt, exit string) {
	fi := g.pr.Files[v.File]
	if fi == nil {
		fi = g.pr.RecByName[v.File]
	}
	if fi == nil || fi.Record == nil {
		return
	}
	id := g.fileID(fi.Name)
	rec := fi.Record
	atEndL := g.label()
	afterL := g.label()
	g.line("mov rcx, %d", id)
	g.addr("rdx", rec, &ast.Ref{Parts: []string{rec.Name}})
	g.line("mov r8, %d", rec.Size)
	g.use("cob_read_record")
	g.line("call cob_read_record")
	g.line("test rax, rax")
	g.line("jz %s", atEndL)
	g.emitStatements(v.NotAtEnd, exit)
	g.line("jmp %s", afterL)
	g.raw("%s:", atEndL)
	g.emitStatements(v.AtEnd, exit)
	g.raw("%s:", afterL)
	if v.Into != nil {
		ds := g.pr.Resolve(v.Into)
		if ds != nil {
			g.addr("rcx", ds, v.Into)
			g.line("mov rdx, %d", g.itemLen(ds, v.Into))
			g.addr("r8", rec, &ast.Ref{Parts: []string{rec.Name}})
			g.line("mov r9, %d", rec.Size)
			g.use("cob_move_str")
			g.line("call cob_move_str")
		}
	}
}

func (g *Gen) writeStmt(v *ast.WriteStmt) {
	fi := g.pr.Files[v.File]
	if fi == nil {
		fi = g.pr.RecByName[v.File]
	}
	if fi == nil {
		return
	}
	id := g.fileID(fi.Name)
	if v.From != nil {
		g.emitStrOperand(v.From, "r8", "r9")
		g.line("mov rdx, r8")
		g.line("mov r8, r9")
		g.line("mov rcx, %d", id)
		g.use("cob_write_record")
		g.line("call cob_write_record")
		return
	}
	if fi.Record == nil {
		return
	}
	g.line("mov rcx, %d", id)
	g.addr("rdx", fi.Record, &ast.Ref{Parts: []string{fi.Record.Name}})
	g.line("mov r8, %d", fi.Record.Size)
	g.use("cob_write_record")
	g.line("call cob_write_record")
}
