package codegen

import (
	"fmt"
	"strconv"
	"strings"

	"cobc/internal/ast"
	"cobc/internal/sema"
)

type Gen struct {
	pr        *sema.Program
	text      strings.Builder
	data      []string
	rodata    []string
	strs      map[string]string
	strN      int
	tmpTop    int
	boolTop   int
	ctrTop    int
	labelN    int
	scratchN  int
	externs   map[string]bool
	progName  string
	exitStack []string
	perfDepth int
	body      []ast.Statement
	paraIdx   map[string]int
	dbTop     int
}

func Generate(pr *sema.Program) string {
	g := &Gen{pr: pr, strs: map[string]string{}, externs: map[string]bool{}}
	g.progName = sanitize(pr.Name)
	g.emitMain()
	g.emitProgram(pr)
	return g.finish()
}

func sanitize(s string) string {
	if s == "" {
		return "PROG"
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}

func (g *Gen) line(f string, a ...interface{}) {
	g.text.WriteString("\t" + fmt.Sprintf(f, a...) + "\n")
}

func (g *Gen) raw(f string, a ...interface{}) {
	g.text.WriteString(fmt.Sprintf(f, a...) + "\n")
}

func (g *Gen) label() string {
	g.labelN++
	return fmt.Sprintf(".L%d", g.labelN)
}

func (g *Gen) use(name string) {
	g.externs[name] = true
}

func (g *Gen) emitMain() {
	g.raw("")
	g.raw("section .text")
	g.raw("main:")
	g.line("push rbp")
	g.line("mov rbp, rsp")
	g.line("sub rsp, 64")
	g.line("call cob_prog_%s", g.progName)
	g.line("xor eax, eax")
	g.line("mov rsp, rbp")
	g.line("pop rbp")
	g.line("ret")
}

func (g *Gen) emitProgram(pr *sema.Program) {
	g.raw("")
	g.raw("cob_prog_%s:", sanitize(pr.Name))
	g.line("push rbp")
	g.line("mov rbp, rsp")
	g.line("sub rsp, 64")
	for i := range pr.Params {
		reg := regArg(i)
		if reg != "" {
			g.line("mov [cob_lkptrs+%d], %s", i*8, reg)
		}
	}
	if pr.AST.Proc == nil {
		g.emitEpilogue()
		return
	}
	g.body = pr.AST.Proc.Body
	g.paraIdx = map[string]int{}
	for i, s := range g.body {
		if pd, ok := s.(*ast.ParagraphDecl); ok {
			if _, e := g.paraIdx[pd.Name]; !e {
				g.paraIdx[pd.Name] = i
			}
		}
	}
	g.emitInitValues()
	g.emitStatements(g.body, "")
	g.emitEpilogue()
}

func (g *Gen) emitEpilogue() {
	g.line("mov rsp, rbp")
	g.line("pop rbp")
	g.line("ret")
}

func regArg(i int) string {
	switch i {
	case 0:
		return "rcx"
	case 1:
		return "rdx"
	case 2:
		return "r8"
	case 3:
		return "r9"
	}
	return ""
}

func (g *Gen) finish() string {
	g.data = append(g.data,
		"cobspaces: db 32,0",
		"cobzeros: db 48,0",
		"cobquote: db 34,0",
		"cobhigh: db 255,0",
		"coblow: db 0,0",
	)
	var sb strings.Builder
	sb.WriteString("default rel\n")
	sb.WriteString("global main\n")
	for name := range g.externs {
		sb.WriteString("extern " + name + "\n")
	}
	sb.WriteString(g.text.String())
	sb.WriteString("\nsection .data\n")
	for _, d := range g.data {
		sb.WriteString(d + "\n")
	}
	sb.WriteString("\nsection .bss\n")
	g.emitBSS(&sb)
	return sb.String()
}

func (g *Gen) emitBSS(sb *strings.Builder) {
	sb.WriteString("alignb 16\n")
	if g.pr.WSSize > 0 {
		fmt.Fprintf(sb, "WS: resb %d\n", g.pr.WSSize)
	} else {
		fmt.Fprintf(sb, "WS: resb 8\n")
	}
	if g.pr.LSSize > 0 {
		fmt.Fprintf(sb, "LS: resb %d\n", g.pr.LSSize)
	}
	sb.WriteString("alignb 16\n")
	fmt.Fprintf(sb, "FILEBUF: resb 65536\n")
	sb.WriteString("alignb 16\n")
	sb.WriteString("cob_tmp: resb 32768\n")
	sb.WriteString("cob_bool: resb 512\n")
	sb.WriteString("cob_ctr: resb 4096\n")
	sb.WriteString("alignb 16\n")
	sb.WriteString("cob_dbcols: resb 24576\n")
	sb.WriteString("alignb 16\n")
	sb.WriteString("cob_sbuf: resb 8192\n")
	sb.WriteString("cob_sa: resq 1\n")
	sb.WriteString("cob_sal: resq 1\n")
	sb.WriteString("alignb 16\n")
	sb.WriteString("cob_lkptrs: resq 64\n")
	sb.WriteString("cob_retn: resq 64\n")
}

func (g *Gen) tmp(idx int) string { return fmt.Sprintf("cob_tmp+%d", idx*32) }

func (g *Gen) alloc() int {
	idx := g.tmpTop
	g.tmpTop++
	return idx
}

func (g *Gen) allocBool() int {
	idx := g.boolTop
	g.boolTop++
	return idx
}

func (g *Gen) allocCtr() int {
	idx := g.ctrTop
	g.ctrTop++
	return idx
}

func (g *Gen) allocScratch() int {
	idx := g.scratchN
	g.scratchN++
	return idx
}

func (g *Gen) strLit(s string) string {
	if l, ok := g.strs[s]; ok {
		return l
	}
	g.strN++
	l := fmt.Sprintf("str%d", g.strN)
	g.strs[s] = l
	g.data = append(g.data, fmt.Sprintf("%s: db %s", l, dbBytes(s)))
	return l
}

func dbBytes(s string) string {
	if len(s) == 0 {
		return "0"
	}
	parts := make([]string, 0, len(s)+1)
	for i := 0; i < len(s); i++ {
		parts = append(parts, strconv.Itoa(int(s[i])))
	}
	parts = append(parts, "0")
	return strings.Join(parts, ",")
}

func descReg(code int) string {
	return strconv.Itoa(code)
}

func descOf(s *sema.Symbol) uint64 {
	var usage int
	switch s.Usage {
	case "COMP-3":
		usage = 1
	case "COMP":
		usage = 2
	case "COMP-1":
		usage = 3
	case "COMP-2":
		usage = 4
	case "INDEX", "POINTER":
		usage = 5
	}
	var d uint64
	d |= uint64(usage & 0xff)
	d |= uint64(s.Digits&0xff) << 8
	d |= uint64((s.Scale+128)&0xff) << 16
	if s.Signed {
		d |= 1 << 24
	}
	if s.SignSep {
		d |= 1 << 25
	}
	return d
}

func bufOf(section string) string {
	switch section {
	case "LS":
		return "LS"
	case "LK":
		return "cob_lkptrs"
	case "FILE":
		return "FILEBUF"
	}
	return "WS"
}
