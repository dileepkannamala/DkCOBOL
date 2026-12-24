package parser

import (
	"fmt"
	"strconv"
	"strings"

	"cobc/internal/ast"
	"cobc/internal/lexer"
	"cobc/internal/token"
)

type Parser struct {
	lx   *lexer.Lexer
	buf  []token.Token
	pos  int
	errs []string
}

func New(src string, format lexer.Format) *Parser {
	norm := lexer.Normalize(src, format)
	return &Parser{lx: lexer.New(norm)}
}

func (p *Parser) Errors() []string { return p.errs }

func (p *Parser) fill(n int) {
	for len(p.buf) <= p.pos+n {
		t := p.lx.Next()
		p.buf = append(p.buf, t)
	}
}

func (p *Parser) at(n int) token.Token {
	p.fill(n)
	return p.buf[p.pos+n]
}

func (p *Parser) cur() token.Token { return p.at(0) }

func (p *Parser) advance() token.Token {
	t := p.cur()
	if t.Type != token.EOF {
		p.pos++
	}
	return t
}

func (p *Parser) upper() string {
	t := p.cur()
	if t.Type == token.WORD {
		return strings.ToUpper(t.Lit)
	}
	return ""
}

func (p *Parser) is(w string) bool { return p.upper() == w }

func (p *Parser) atEndKw() bool {
	u := p.upper()
	return strings.HasPrefix(u, "END-") && len(u) > 4
}

func (p *Parser) isAt(n int, w string) bool {
	t := p.at(n)
	return t.Type == token.WORD && strings.ToUpper(t.Lit) == w
}

func (p *Parser) accept(w string) bool {
	if p.is(w) {
		p.advance()
		return true
	}
	return false
}

func (p *Parser) expect(w string) token.Token {
	if p.is(w) {
		return p.advance()
	}
	p.errf("expected %s, found %q", w, p.cur().Lit)
	return p.cur()
}

func (p *Parser) errf(f string, a ...interface{}) {
	t := p.cur()
	p.errs = append(p.errs, fmt.Sprintf("line %d: %s", t.Line, fmt.Sprintf(f, a...)))
}

func (p *Parser) skipSep() {
	for p.cur().Type == token.COMMA || p.cur().Type == token.SEMI {
		p.advance()
	}
}

func (p *Parser) optPeriod() {
	if p.cur().Type == token.PERIOD {
		p.advance()
	}
}

var divisions = map[string]bool{
	"IDENTIFICATION": true, "ENVIRONMENT": true, "DATA": true, "PROCEDURE": true,
}

func (p *Parser) Parse() *ast.Program {
	prog := &ast.Program{}
	for p.cur().Type != token.EOF {
		if p.accept("IDENTIFICATION") {
			p.expect("DIVISION")
			p.optPeriod()
			prog.ID = p.parseIdentification()
			continue
		}
		if p.accept("ENVIRONMENT") {
			p.expect("DIVISION")
			p.optPeriod()
			prog.Env = p.parseEnvironment()
			continue
		}
		if p.accept("DATA") {
			p.expect("DIVISION")
			p.optPeriod()
			prog.Data = p.parseData()
			continue
		}
		if p.accept("PROCEDURE") {
			p.expect("DIVISION")
			prog.Proc = p.parseProcedure()
			continue
		}
		if p.accept("END") {
			p.accept("PROGRAM")
			p.accept("PROGRAM-ID")
			if p.cur().Type == token.WORD {
				p.advance()
			}
			p.optPeriod()
			return prog
		}
		p.errf("unexpected token %q at top level", p.cur().Lit)
		p.advance()
	}
	if prog.ID != nil {
		prog.Name = prog.ID.ProgramID
	}
	return prog
}

func (p *Parser) parseIdentification() *ast.IdentificationDivision {
	id := &ast.IdentificationDivision{}
	for {
		if p.cur().Type == token.EOF || p.is("ENVIRONMENT") || p.is("DATA") || p.is("PROCEDURE") {
			break
		}
		switch p.upper() {
		case "PROGRAM-ID":
			p.advance()
			p.optPeriod()
			if p.cur().Type != token.EOF {
				id.ProgramID = p.cur().Lit
				p.advance()
			}
			if p.accept("IS") {
				p.accept("INITIAL")
				p.accept("COMMON")
				p.accept("RECURSIVE")
			}
			if p.accept("AS") {
				p.advance()
			}
			p.optPeriod()
		case "AUTHOR":
			id.Author = p.readCommentParagraph()
		case "INSTALLATION":
			id.Installation = p.readCommentParagraph()
		case "DATE-WRITTEN":
			id.DateWritten = p.readCommentParagraph()
		case "DATE-COMPILED":
			id.DateCompiled = p.readCommentParagraph()
		case "SECURITY":
			id.Remarks = p.readCommentParagraph()
		default:
			p.advance()
		}
	}
	return id
}

func (p *Parser) readCommentParagraph() string {
	p.advance()
	p.optPeriod()
	var sb strings.Builder
	for p.cur().Type != token.PERIOD && p.cur().Type != token.EOF {
		sb.WriteString(p.cur().Lit)
		sb.WriteString(" ")
		p.advance()
	}
	p.optPeriod()
	return strings.TrimSpace(sb.String())
}

func (p *Parser) parseEnvironment() *ast.EnvironmentDivision {
	env := &ast.EnvironmentDivision{}
	for {
		if p.cur().Type == token.EOF || p.is("DATA") || p.is("PROCEDURE") {
			break
		}
		if p.accept("CONFIGURATION") {
			p.expect("SECTION")
			p.optPeriod()
			env.SourceComputer, env.ObjectComputer = p.parseConfiguration()
			continue
		}
		if p.accept("INPUT-OUTPUT") {
			p.expect("SECTION")
			p.optPeriod()
			env.FileControls = p.parseInputOutput()
			continue
		}
		if p.is("SOURCE-COMPUTER") {
			env.SourceComputer = p.readCommentParagraph()
			continue
		}
		if p.is("OBJECT-COMPUTER") {
			env.ObjectComputer = p.readCommentParagraph()
			continue
		}
		if p.cur().Type == token.WORD && p.at(1).Type == token.PERIOD && !p.is("FILE-CONTROL") {
			p.advance()
			p.optPeriod()
			continue
		}
		p.advance()
	}
	return env
}

func (p *Parser) parseConfiguration() (string, string) {
	var src, obj string
	for {
		if p.cur().Type == token.EOF || p.is("INPUT-OUTPUT") || p.is("DATA") || p.is("PROCEDURE") {
			break
		}
		if p.accept("SOURCE-COMPUTER") {
			p.optPeriod()
			src = p.readUntilPeriodOrKeyword()
			continue
		}
		if p.accept("OBJECT-COMPUTER") {
			p.optPeriod()
			obj = p.readUntilPeriodOrKeyword()
			continue
		}
		if p.accept("SPECIAL-NAMES") {
			p.optPeriod()
			for {
				if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
					break
				}
				p.advance()
			}
			p.optPeriod()
			continue
		}
		if p.cur().Type == token.WORD && p.at(1).Type == token.PERIOD {
			p.advance()
			p.optPeriod()
			continue
		}
		p.advance()
	}
	return src, obj
}

func (p *Parser) readUntilPeriodOrKeyword() string {
	var sb strings.Builder
	for p.cur().Type != token.PERIOD && p.cur().Type != token.EOF {
		sb.WriteString(p.cur().Lit)
		sb.WriteString(" ")
		p.advance()
	}
	p.optPeriod()
	return strings.TrimSpace(sb.String())
}

func (p *Parser) parseInputOutput() []*ast.FileControl {
	var out []*ast.FileControl
	for {
		if p.cur().Type == token.EOF || p.is("DATA") || p.is("PROCEDURE") {
			break
		}
		if p.accept("FILE-CONTROL") {
			p.optPeriod()
			continue
		}
		if p.accept("SELECT") {
			fc := p.parseSelect()
			out = append(out, fc)
			continue
		}
		if p.is("REPORT") || p.is("SCREEN") {
			p.advance()
			p.accept("SECTION")
			p.optPeriod()
			continue
		}
		if p.cur().Type == token.WORD && p.at(1).Type == token.PERIOD {
			p.advance()
			p.optPeriod()
			continue
		}
		p.advance()
	}
	return out
}

func (p *Parser) parseSelect() *ast.FileControl {
	fc := &ast.FileControl{}
	if p.cur().Type == token.WORD {
		fc.SelectName = p.upper()
		p.advance()
	}
	p.accept("OPTIONAL")
	for p.cur().Type != token.PERIOD && p.cur().Type != token.EOF {
		switch p.upper() {
		case "ASSIGN":
			p.advance()
			p.accept("TO")
			fc.AssignTo = p.readNameMaybeLiteral()
		case "ORGANIZATION":
			p.advance()
			p.accept("IS")
			fc.Org = p.upper()
			p.advance()
			if fc.Org == "INDEXED" || fc.Org == "RELATIVE" {
				p.accept("RECORD")
			}
		case "ACCESS":
			p.advance()
			p.accept("MODE")
			p.accept("IS")
			w := p.upper()
			if w == "SEQUENTIAL" || w == "RANDOM" || w == "DYNAMIC" {
				fc.Access = w
				p.advance()
			}
		case "RECORD":
			p.advance()
			p.accept("KEY")
			p.accept("IS")
			fc.RecordKey = p.upper()
			p.advance()
		case "ALTERNATE":
			p.advance()
			p.accept("RECORD")
			p.accept("KEY")
			p.accept("IS")
			fc.AltKey = p.upper()
			p.advance()
		case "FILE":
			p.advance()
			p.accept("STATUS")
			p.accept("IS")
			fc.FileStatus = p.upper()
			p.advance()
		case "LINAGE":
			p.advance()
			p.accept("IS")
			p.advance()
			fc.IsLine = true
		default:
			p.advance()
		}
	}
	p.optPeriod()
	return fc
}

func (p *Parser) readNameMaybeLiteral() string {
	if p.cur().Type == token.STR {
		s := p.cur().Lit
		p.advance()
		return s
	}
	u := p.upper()
	p.advance()
	return u
}

func (p *Parser) parseData() *ast.DataDivision {
	d := &ast.DataDivision{}
	for {
		if p.cur().Type == token.EOF || p.is("PROCEDURE") {
			break
		}
		if p.accept("FILE") {
			p.expect("SECTION")
			p.optPeriod()
			d.FileSection, d.FDs = p.parseFileSection()
			continue
		}
		if p.accept("WORKING-STORAGE") {
			p.expect("SECTION")
			p.optPeriod()
			d.WorkingStorage = p.parseDataEntries()
			continue
		}
		if p.accept("LOCAL-STORAGE") {
			p.expect("SECTION")
			p.optPeriod()
			d.LocalStorage = p.parseDataEntries()
			continue
		}
		if p.accept("LINKAGE") {
			p.expect("SECTION")
			p.optPeriod()
			d.Linkage = p.parseDataEntries()
			continue
		}
		if p.is("REPORT") || p.is("SCREEN") {
			p.advance()
			p.expect("SECTION")
			p.optPeriod()
			p.parseDataEntries()
			continue
		}
		if p.cur().Type == token.WORD && p.at(1).Type == token.PERIOD {
			p.advance()
			p.optPeriod()
			continue
		}
		p.advance()
	}
	return d
}

type rawItem struct {
	item *ast.DataItem
}

func (p *Parser) parseFileSection() ([]*ast.DataItem, []*ast.FD) {
	var all []*ast.DataItem
	var fds []*ast.FD
	for {
		t := p.cur()
		if t.Type == token.EOF {
			break
		}
		if p.is("PROCEDURE") || p.is("WORKING-STORAGE") || p.is("LOCAL-STORAGE") || p.is("LINKAGE") {
			break
		}
		if t.Type == token.WORD && (p.is("FD") || p.is("SD") || p.is("RD")) {
			p.advance()
			fd := &ast.FD{}
			if p.cur().Type == token.WORD {
				fd.Name = p.upper()
				p.advance()
			}
			for p.cur().Type != token.PERIOD && p.cur().Type != token.EOF && p.cur().Type != token.INT {
				p.advance()
			}
			p.optPeriod()
			fd.Items = p.parseDataEntries()
			if len(fd.Items) > 0 {
				fd.Record = fd.Items[0]
			}
			fds = append(fds, fd)
			all = append(all, fd.Items...)
			continue
		}
		if t.Type == token.INT {
			items := p.parseDataEntries()
			if len(items) == 0 {
				break
			}
			all = append(all, items...)
			continue
		}
		break
	}
	return all, fds
}

func (p *Parser) parseDataEntries() []*ast.DataItem {
	var flat []*ast.DataItem
	for {
		t := p.cur()
		if t.Type == token.EOF {
			break
		}
		if p.is("PROCEDURE") || p.is("WORKING-STORAGE") || p.is("LOCAL-STORAGE") ||
			p.is("LINKAGE") || p.is("FILE") {
			break
		}
		if t.Type == token.WORD && isDivSectionStart(p.upper()) {
			break
		}
		if t.Type != token.INT {
			break
		}
		item := p.parseDataItem()
		if item != nil {
			flat = append(flat, item)
		}
	}
	return buildTree(flat)
}

func isDivSectionStart(u string) bool {
	switch u {
	case "IDENTIFICATION", "ENVIRONMENT", "DATA", "PROCEDURE",
		"CONFIGURATION", "INPUT-OUTPUT", "FILE-CONTROL":
		return true
	}
	return false
}

func (p *Parser) parseDataItem() *ast.DataItem {
	levelTok := p.cur()
	lvl, _ := strconv.Atoi(levelTok.Lit)
	p.advance()
	it := &ast.DataItem{Level: lvl, Line: levelTok.Line}

	if lvl == 88 {
		if p.cur().Type == token.WORD {
			it.Name = p.upper()
			p.advance()
		}
		p.parseClauses(it)
		p.optPeriod()
		return it
	}

	if p.cur().Type == token.WORD {
		u := p.upper()
		if u == "FILLER" {
			it.Filler = true
			p.advance()
		} else {
			it.Name = u
			p.advance()
		}
	}
	p.parseClauses(it)
	p.optPeriod()
	return it
}

func (p *Parser) parseClauses(it *ast.DataItem) {
	for {
		t := p.cur()
		if t.Type == token.PERIOD || t.Type == token.EOF {
			return
		}
		if t.Type == token.WORD {
			switch p.upper() {
			case "PIC", "PICTURE":
				p.advance()
				p.accept("IS")
				if p.cur().Type == token.PICTURE {
					it.Picture = p.cur().Lit
					it.HasPicture = true
					p.advance()
				} else if p.cur().Type == token.WORD || p.cur().Type == token.INT {
					it.Picture = p.cur().Lit
					it.HasPicture = true
					p.advance()
				}
				continue
			case "USAGE":
				p.advance()
				p.accept("IS")
				it.Usage = p.parseUsage()
				continue
			case "VALUE", "VALUES":
				p.advance()
				p.accept("IS")
				p.accept("ARE")
				p.parseValues(it)
				continue
			case "OCCURS":
				p.advance()
				it.Occurs = p.parseOccurs()
				continue
			case "REDEFINES":
				p.advance()
				if p.cur().Type == token.WORD {
					it.Redefines = p.upper()
					p.advance()
				}
				continue
			case "RENAMES":
				p.advance()
				a := p.upper()
				p.advance()
				it.Renames = append(it.Renames, a)
				if p.accept("THRU") || p.accept("THROUGH") {
					b := p.upper()
					p.advance()
					it.Renames = append(it.Renames, b)
				}
				continue
			case "SIGN":
				p.advance()
				p.accept("IS")
				if p.is("LEADING") || p.is("TRAILING") {
					it.Sign = p.upper()
					p.advance()
				}
				if p.accept("SEPARATE") {
					it.SignSep = true
					p.accept("CHARACTER")
				}
				continue
			case "JUSTIFIED", "JUST":
				p.advance()
				p.accept("IS")
				p.accept("RIGHT")
				it.Justified = true
				continue
			case "BLANK":
				p.advance()
				p.accept("WHEN")
				p.accept("ZERO")
				it.BlankWhenZero = true
				continue
			case "GLOBAL":
				it.Global = true
				p.advance()
				continue
			case "EXTERNAL":
				it.External = true
				p.advance()
				continue
			case "SYNCHRONIZED", "SYNC":
				p.advance()
				if p.is("LEFT") || p.is("RIGHT") {
					p.advance()
				}
				continue
			case "INDEXED":
				p.advance()
				p.accept("BY")
				for p.cur().Type == token.WORD {
					p.advance()
				}
				continue
			case "ASCENDING", "DESCENDING":
				p.advance()
				p.accept("KEY")
				p.accept("IS")
				for p.cur().Type == token.WORD {
					p.advance()
				}
				continue
			case "CONSTANT":
				p.advance()
				it.IsConstant = true
				p.accept("AS")
				continue
			case "IS":
				p.advance()
				continue
			case "TIMES":
				p.advance()
				continue
			default:
				p.advance()
				continue
			}
		}
		p.advance()
	}
}

func (p *Parser) parseUsage() string {
	var words []string
	for p.cur().Type == token.WORD {
		u := p.upper()
		if isUsageWord(u) {
			words = append(words, u)
			p.advance()
			if p.is("IS") {
				p.advance()
			}
			if u == "DISPLAY" || u == "COMP" {
				continue
			}
			continue
		}
		break
	}
	if len(words) == 0 {
		return "DISPLAY"
	}
	joined := strings.Join(words, "-")
	return normalizeUsage(joined)
}

func isUsageWord(u string) bool {
	switch {
	case u == "COMP" || u == "COMPUTATIONAL" || u == "COMP-1" || u == "COMP-2" ||
		u == "COMP-3" || u == "COMP-4" || u == "COMP-5" || u == "COMP-6":
		return true
	case u == "BINARY" || u == "PACKED-DECIMAL" || u == "DISPLAY" || u == "DISPLAY-1":
		return true
	case u == "INDEX" || u == "POINTER" || u == "FUNCTION-POINTER" || u == "PROCEDURE-POINTER":
		return true
	case u == "NATIONAL" || u == "NATIVE":
		return true
	}
	return false
}

func normalizeUsage(u string) string {
	switch u {
	case "COMP", "COMPUTATIONAL", "COMP-4", "COMP-5", "BINARY":
		return "COMP"
	case "COMP-1":
		return "COMP-1"
	case "COMP-2":
		return "COMP-2"
	case "COMP-3", "PACKED-DECIMAL":
		return "COMP-3"
	case "DISPLAY", "DISPLAY-1", "NATIONAL", "NATIVE":
		return "DISPLAY"
	case "INDEX":
		return "INDEX"
	case "POINTER", "FUNCTION-POINTER", "PROCEDURE-POINTER":
		return "POINTER"
	}
	return "DISPLAY"
}

func (p *Parser) parseValues(it *ast.DataItem) {
	for {
		v := p.parseValue()
		if v == nil {
			break
		}
		it.Values = append(it.Values, v)
		if it.Value == nil {
			it.Value = v
		}
		if p.is("THRU") || p.is("THROUGH") {
			p.advance()
			hi := p.parseValue()
			if hi != nil {
				it.Values = append(it.Values, hi)
			}
			break
		}
		if p.cur().Type == token.COMMA {
			p.advance()
			continue
		}
		if p.cur().Type == token.WORD || p.cur().Type == token.INT || p.cur().Type == token.DEC || p.cur().Type == token.STR || p.cur().Type == token.MINUS || p.cur().Type == token.PLUS {
			continue
		}
		break
	}
}

var figuratives = map[string]bool{
	"ZERO": true, "ZEROS": true, "ZEROES": true, "SPACE": true, "SPACES": true,
	"HIGH-VALUE": true, "HIGH-VALUES": true, "LOW-VALUE": true, "LOW-VALUES": true,
	"QUOTE": true, "QUOTES": true, "NULL": true, "NULLS": true, "ALL": true,
	"TAB": true, "CR": true, "LF": true, "FORMFEED": true, "RETURN-CODE": false,
}

func (p *Parser) parseValue() *ast.Value {
	t := p.cur()
	switch t.Type {
	case token.INT, token.DEC:
		p.advance()
		return &ast.Value{IsNum: true, Num: t.Lit}
	case token.STR:
		p.advance()
		return &ast.Value{Str: t.Lit}
	case token.MINUS, token.PLUS:
		sign := "-"
		if t.Type == token.PLUS {
			sign = ""
		}
		p.advance()
		n := p.cur()
		if n.Type == token.INT || n.Type == token.DEC {
			p.advance()
			return &ast.Value{IsNum: true, Num: sign + n.Lit}
		}
		return nil
	case token.WORD:
		u := p.upper()
		if u == "ALL" {
			p.advance()
			inner := p.parseValue()
			if inner != nil {
				inner.Fig = "ALL"
				return inner
			}
			return &ast.Value{Fig: "ALL"}
		}
		if figuratives[u] {
			p.advance()
			return &ast.Value{Fig: u}
		}
		p.advance()
		return &ast.Value{Str: t.Lit}
	}
	return nil
}

func (p *Parser) parseOccurs() *ast.Occurs {
	occ := &ast.Occurs{}
	if p.cur().Type == token.INT {
		n, _ := strconv.Atoi(p.cur().Lit)
		occ.Count = n
		p.advance()
	}
	if p.accept("TO") {
		if p.cur().Type == token.INT {
			p.advance()
		}
	}
	if p.cur().Type == token.INT {
		p.advance()
	}
	p.accept("TIMES")
	if p.accept("DEPENDING") {
		p.accept("ON")
		if p.cur().Type == token.WORD {
			occ.Dynamic = true
			occ.DependingOn = p.upper()
			p.advance()
		}
	}
	for {
		if p.accept("INDEXED") {
			p.accept("BY")
			for p.cur().Type == token.WORD && !isOccursTailStop(p.upper()) {
				occ.IndexedBy = append(occ.IndexedBy, p.upper())
				p.advance()
				p.skipSep()
			}
			continue
		}
		if p.is("ASCENDING") || p.is("DESCENDING") {
			asc := p.is("ASCENDING")
			p.advance()
			p.accept("KEY")
			p.accept("IS")
			for p.cur().Type == token.WORD && !isOccursTailStop(p.upper()) {
				occ.HasKey = true
				occ.Keys = append(occ.Keys, &ast.OccursKey{Name: p.upper(), Ascending: asc})
				p.advance()
				p.skipSep()
			}
			continue
		}
		break
	}
	return occ
}

func isOccursTailStop(u string) bool {
	switch u {
	case "PIC", "PICTURE", "USAGE", "VALUE", "VALUES", "OCCURS", "REDEFINES",
		"SIGN", "JUSTIFIED", "JUST", "BLANK", "IS", "TIMES", "DEPENDING":
		return true
	}
	return false
}

func buildTree(flat []*ast.DataItem) []*ast.DataItem {
	var roots []*ast.DataItem
	var stack []*ast.DataItem
	var lastNon88 *ast.DataItem
	for _, it := range flat {
		if it.Level == 88 {
			if lastNon88 != nil {
				lastNon88.Cond88 = append(lastNon88.Cond88, &ast.ConditionName{
					Name: it.Name, Values: it.Values, Thru: nil,
				})
			}
			continue
		}
		if it.Level == 66 {
			roots = append(roots, it)
			continue
		}
		for len(stack) > 0 && stack[len(stack)-1].Level >= it.Level {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, it)
			it.Parent = parent
		} else {
			roots = append(roots, it)
		}
		stack = append(stack, it)
		lastNon88 = it
	}
	return roots
}

func (p *Parser) parseProcedure() *ast.ProcedureDivision {
	pd := &ast.ProcedureDivision{}
	if p.accept("USING") {
		for p.cur().Type == token.WORD && !p.is("RETURNING") {
			pd.Using = append(pd.Using, p.upper())
			p.advance()
		}
	}
	if p.accept("RETURNING") {
		if p.cur().Type == token.WORD {
			pd.Returning = p.upper()
			p.advance()
		}
	}
	p.optPeriod()
	if p.cur().Type == token.WORD && p.at(1).Type == token.PERIOD && !isStatementKeyword(p.upper()) && !p.is("DECLARATIVES") {
		p.advance()
		p.optPeriod()
	}
	for {
		t := p.cur()
		if t.Type == token.EOF {
			break
		}
		if p.is("END") && (p.isAt(1, "PROGRAM")) {
			break
		}
		if p.is("IDENTIFICATION") || p.is("ENVIRONMENT") || p.is("DATA") {
			break
		}
		if p.is("DECLARATIVES") {
			p.skipDeclaratives()
			continue
		}
		if t.Type == token.PERIOD {
			p.advance()
			continue
		}
		if t.Type == token.WORD && p.at(1).Type == token.WORD && p.isAt(1, "SECTION") && p.at(2).Type == token.PERIOD {
			pd.Body = append(pd.Body, &ast.ParagraphDecl{Name: p.upper(), Section: true, Line: t.Line})
			p.advance()
			p.advance()
			p.advance()
			continue
		}
		if t.Type == token.WORD && p.at(1).Type == token.PERIOD && !isStatementKeyword(p.upper()) {
			pd.Body = append(pd.Body, &ast.ParagraphDecl{Name: p.upper(), Line: t.Line})
			p.advance()
			p.advance()
			continue
		}
		before := p.pos
		stmts := p.parseStatementSeq(nil)
		pd.Body = append(pd.Body, stmts...)
		if p.cur().Type == token.PERIOD {
			p.advance()
		}
		if p.pos == before {
			p.advance()
		}
	}
	return pd
}

func (p *Parser) skipDeclaratives() {
	for p.cur().Type != token.EOF {
		if p.is("END") && p.isAt(1, "DECLARATIVES") {
			p.advance()
			p.advance()
			p.optPeriod()
			return
		}
		p.advance()
	}
}

func (p *Parser) parseStatementSeq(stop map[string]bool) []ast.Statement {
	var out []ast.Statement
	for {
		t := p.cur()
		if t.Type == token.EOF || t.Type == token.PERIOD {
			break
		}
		if t.Type == token.WORD {
			u := p.upper()
			if stop != nil && stop[u] {
				break
			}
			if u == "END-PROGRAM" {
				break
			}
		}
		before := p.pos
		st := p.parseStatement()
		if st != nil {
			out = append(out, st)
		}
		if p.pos == before {
			p.advance()
		}
	}
	return out
}

func (p *Parser) parseStatement() ast.Statement {
	line := p.cur().Line
	u := p.upper()
	switch u {
	case "MOVE":
		return p.parseMove(line)
	case "DISPLAY":
		return p.parseDisplay(line)
	case "ACCEPT":
		return p.parseAccept(line)
	case "COMPUTE":
		return p.parseCompute(line)
	case "ADD", "SUBTRACT", "MULTIPLY", "DIVIDE":
		return p.parseArith(u, line)
	case "IF":
		return p.parseIf(line)
	case "EVALUATE":
		return p.parseEvaluate(line)
	case "PERFORM":
		return p.parsePerform(line)
	case "GO", "GOTO":
		return p.parseGoTo(line)
	case "STOP":
		return p.parseStop(line)
	case "CALL":
		return p.parseCall(line)
	case "STRING":
		return p.parseString(line)
	case "UNSTRING":
		return p.parseUnstring(line)
	case "INSPECT":
		return p.parseInspect(line)
	case "INITIALIZE":
		return p.parseInitialize(line)
	case "SET":
		return p.parseSet(line)
	case "EXIT":
		return p.parseExit(line)
	case "CONTINUE":
		p.advance()
		return &ast.ContinueStmt{Line: line}
	case "NEXT":
		p.advance()
		p.accept("SENTENCE")
		return &ast.NextSentenceStmt{Line: line}
	case "GOBACK":
		p.advance()
		return &ast.GoBackStmt{Line: line}
	case "OPEN":
		return p.parseOpen(line)
	case "CLOSE":
		return p.parseClose(line)
	case "READ":
		return p.parseRead(line)
	case "WRITE":
		return p.parseWrite(line)
	case "REWRITE":
		return p.parseRewrite(line)
	case "DELETE":
		return p.parseDelete(line)
	case "START":
		return p.parseStart(line)
	case "SEARCH":
		p.skipToEnd()
		return nil
	case "EXEC":
		return p.parseExecSQL(line)
	case "DB-OPEN":
		return p.parseDBOpen(line)
	case "DB-CLOSE":
		return p.parseDBClose(line)
	case "DB-EXEC":
		return p.parseDBExec(line)
	case "DB-SELECT":
		return p.parseDBSelect(line)
	case "DB-CURSOR":
		return p.parseDBCursor(line)
	case "DB-FETCH":
		return p.parseDBFetch(line)
	case "DB-CLOSE-CURSOR":
		return p.parseDBCloseCursor(line)
	case "DB-COMMIT", "DB-ROLLBACK":
		return p.parseDBTrans(u, line)
	case "DB-ERROR":
		return p.parseDBError(line)
	}
	p.errf("unknown statement %q", p.cur().Lit)
	return nil
}

func isStatementKeyword(u string) bool {
	switch u {
	case "MOVE", "DISPLAY", "ACCEPT", "COMPUTE", "ADD", "SUBTRACT", "MULTIPLY",
		"DIVIDE", "IF", "EVALUATE", "PERFORM", "GO", "GOTO", "STOP", "CALL",
		"STRING", "UNSTRING", "INSPECT", "INITIALIZE", "SET", "EXIT", "CONTINUE",
		"NEXT", "GOBACK", "OPEN", "CLOSE", "READ", "WRITE", "REWRITE", "DELETE",
		"START", "SEARCH", "EXEC", "DECLARATIVES",
		"DB-OPEN", "DB-CLOSE", "DB-EXEC", "DB-SELECT", "DB-CURSOR",
		"DB-FETCH", "DB-CLOSE-CURSOR", "DB-COMMIT", "DB-ROLLBACK", "DB-ERROR":
		return true
	}
	return false
}

func (p *Parser) skipToEnd() {
	for {
		t := p.cur()
		if t.Type == token.EOF || t.Type == token.PERIOD {
			return
		}
		if t.Type == token.WORD {
			u := p.upper()
			if strings.HasPrefix(u, "END-") && u != "END-" {
				p.advance()
				return
			}
		}
		p.advance()
	}
}

func (p *Parser) parseMove(line int) ast.Statement {
	p.advance()
	st := &ast.MoveStmt{Line: line}
	if p.accept("CORRESPONDING") || p.accept("CORR") {
		st.Corresponding = true
	}
	st.Src = p.parseExpr()
	if p.accept("TO") {
		for {
			r := p.parseRef()
			if r == nil {
				break
			}
			st.Dsts = append(st.Dsts, r)
			if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
				break
			}
			if p.reservedStop() || p.atEndKw() {
				break
			}
		}
	}
	return st
}

func (p *Parser) parseDisplay(line int) ast.Statement {
	p.advance()
	st := &ast.DisplayStmt{Line: line}
	for {
		if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
			break
		}
		if p.is("UPON") {
			p.advance()
			st.Upon = p.upper()
			p.advance()
			continue
		}
		if p.is("WITH") {
			p.advance()
			p.accept("NO")
			if p.accept("ADVANCING") {
				st.NoAdv = true
			}
			continue
		}
		if p.is("NO") {
			p.advance()
			if p.accept("ADVANCING") {
				st.NoAdv = true
			}
			continue
		}
		if p.reservedStop() || p.atEndKw() {
			break
		}
		e := p.parseExpr()
		if e == nil {
			break
		}
		st.Items = append(st.Items, e)
	}
	return st
}

func (p *Parser) parseAccept(line int) ast.Statement {
	p.advance()
	st := &ast.AcceptStmt{Line: line}
	st.Dst = p.parseRef()
	if p.accept("FROM") {
		st.From = p.upper()
		p.advance()
		if st.From == "DATE" || st.From == "TIME" || st.From == "DAY" {
			p.accept("YYYYMMDD")
			p.accept("YMMDD")
		}
	}
	return st
}

func (p *Parser) parseCompute(line int) ast.Statement {
	p.advance()
	st := &ast.ComputeStmt{Line: line}
	for {
		if p.cur().Type == token.EQ {
			break
		}
		r := p.parseRef()
		if r == nil {
			break
		}
		st.Dsts = append(st.Dsts, r)
	}
	if p.cur().Type == token.EQ {
		p.advance()
	} else {
		p.errf("COMPUTE expected =")
	}
	st.Expr = p.parseExpr()
	p.parseSizeError(&st.SizeErr, &st.NoSizeErr, "END-COMPUTE")
	return st
}

func (p *Parser) parseSizeError(onErr, notErr *[]ast.Statement, ender string) {
	if p.accept("ON") {
		if p.accept("SIZE") {
			p.accept("ERROR")
			*onErr = p.parseStatementSeq(map[string]bool{"END-" + strings.TrimPrefix(ender, "END-"): true, "NOT": true})
		} else if p.is("EXCEPTION") {
			p.advance()
			*onErr = p.parseStatementSeq(map[string]bool{ender: true, "NOT": true})
		}
	}
	if p.accept("NOT") {
		p.accept("ON")
		p.accept("SIZE")
		p.accept("ERROR")
		*notErr = p.parseStatementSeq(map[string]bool{ender: true})
	}
	if ender != "" {
		p.accept(ender)
	}
}

func (p *Parser) parseArith(op string, line int) ast.Statement {
	p.advance()
	st := &ast.ArithStmt{Op: op, Line: line}
	switch op {
	case "ADD":
		st.Operands = p.parseExprList()
		p.accept("TO")
		st.Dsts = p.parseRefList()
		if p.accept("GIVING") {
			st.Giving = p.parseRefList()
		}
	case "SUBTRACT":
		st.Operands = p.parseExprList()
		p.accept("FROM")
		st.Dsts = p.parseRefList()
		if p.accept("GIVING") {
			st.Giving = p.parseRefList()
		}
	case "MULTIPLY":
		e := p.parseExpr()
		st.Operands = []ast.Expr{e}
		p.accept("BY")
		st.Dsts = p.parseRefList()
		if p.accept("GIVING") {
			st.Giving = p.parseRefList()
		}
	case "DIVIDE":
		e := p.parseExpr()
		st.Operands = []ast.Expr{e}
		if p.accept("INTO") {
			st.DivMode = "INTO"
			st.Dsts = p.parseRefList()
			if p.accept("GIVING") {
				st.Giving = p.parseRefList()
			}
		} else if p.accept("BY") {
			st.DivMode = "BY"
			st.Dsts = p.parseRefList()
			if p.accept("GIVING") {
				st.Giving = p.parseRefList()
			}
		}
	}
	if p.accept("REMAINDER") {
		st.Remainder = p.parseRef()
	}
	if p.accept("ROUNDED") {
		st.Rounded = true
	}
	p.parseSizeError(&st.SizeErr, &st.NoSizeErr, "END-"+op)
	return st
}

func (p *Parser) parseExprList() []ast.Expr {
	var out []ast.Expr
	for {
		if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
			break
		}
		u := p.upper()
		if u == "TO" || u == "FROM" || u == "BY" || u == "GIVING" || u == "INTO" ||
			u == "ON" || u == "NOT" || u == "ROUNDED" || u == "REMAINDER" ||
			strings.HasPrefix(u, "END-") || p.reservedStop() {
			break
		}
		e := p.parseExpr()
		if e == nil {
			break
		}
		out = append(out, e)
	}
	return out
}

func (p *Parser) parseRefList() []*ast.Ref {
	var out []*ast.Ref
	for {
		if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
			break
		}
		u := p.upper()
		if u == "TO" || u == "FROM" || u == "BY" || u == "GIVING" || u == "INTO" ||
			u == "ON" || u == "NOT" || u == "ROUNDED" || u == "REMAINDER" || p.atEndKw() || p.reservedStop() {
			break
		}
		if p.cur().Type != token.WORD {
			break
		}
		r := p.parseRef()
		if r == nil {
			break
		}
		out = append(out, r)
	}
	return out
}

func (p *Parser) parseIf(line int) ast.Statement {
	p.advance()
	st := &ast.IfStmt{Line: line}
	st.Cond = p.parseCondition()
	p.accept("THEN")
	st.Then = p.parseStatementSeq(map[string]bool{"ELSE": true, "END-IF": true})
	if p.accept("ELSE") {
		st.Else = p.parseStatementSeq(map[string]bool{"END-IF": true})
	}
	p.accept("END-IF")
	return st
}

func (p *Parser) parseEvaluate(line int) ast.Statement {
	p.advance()
	st := &ast.EvaluateStmt{Line: line}
	for {
		if p.is("WHEN") || p.is("END-EVALUATE") || p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
			break
		}
		if p.accept("ALSO") {
			continue
		}
		e := p.parseExpr()
		if e == nil {
			break
		}
		st.Subjects = append(st.Subjects, e)
	}
	for p.is("WHEN") {
		p.advance()
		w := &ast.When{}
		if p.accept("OTHER") {
			w.IsOther = true
			st.Whens = append(st.Whens, w)
			w.Body = p.parseStatementSeq(map[string]bool{"WHEN": true, "END-EVALUATE": true})
			continue
		}
		for {
			if p.is("THRU") || p.is("THROUGH") {
				p.advance()
				hi := p.parseExpr()
				if lo := lastExpr(w.Subjects); lo != nil {
					w.Subjects = append(w.Subjects, &ast.BinExpr{Op: "RANGE", L: lo, R: hi})
				}
			} else {
				e := p.parseExpr()
				if e == nil {
					break
				}
				w.Subjects = append(w.Subjects, e)
			}
			if p.accept("ALSO") || p.cur().Type == token.COMMA {
				if p.cur().Type == token.COMMA {
					p.advance()
				}
				continue
			}
			if p.cur().Type == token.WORD && (p.is("WHEN") || p.is("END-EVALUATE")) {
				break
			}
			if p.cur().Type == token.PERIOD {
				break
			}
			break
		}
		w.Body = p.parseStatementSeq(map[string]bool{"WHEN": true, "END-EVALUATE": true})
		st.Whens = append(st.Whens, w)
	}
	p.accept("END-EVALUATE")
	return st
}

func lastExpr(es []ast.Expr) ast.Expr {
	if len(es) == 0 {
		return nil
	}
	return es[len(es)-1]
}

func (p *Parser) parsePerform(line int) ast.Statement {
	p.advance()
	st := &ast.PerformStmt{Line: line}
	p.accept("WITH")
	if p.accept("TEST") {
		if p.is("AFTER") {
			p.advance()
			st.TestAfter = true
		} else if p.is("BEFORE") {
			p.advance()
		}
	}
	if p.cur().Type == token.WORD && !isPerformControl(p.upper()) && !isStatementKeyword(p.upper()) {
		st.Target = p.upper()
		p.advance()
		if p.accept("THRU") || p.accept("THROUGH") {
			st.Through = p.upper()
			p.advance()
		}
	}
	p.parsePerformControls(st)
	if st.Target == "" {
		st.Body = p.parseStatementSeq(map[string]bool{"END-PERFORM": true})
		p.accept("END-PERFORM")
	}
	return st
}

func isPerformControl(u string) bool {
	switch u {
	case "TIMES", "VARYING", "UNTIL", "FOREVER", "TEST":
		return true
	}
	return false
}

func (p *Parser) parsePerformControls(st *ast.PerformStmt) {
	if p.cur().Type == token.INT && p.at(1).Type == token.WORD && strings.ToUpper(p.at(1).Lit) == "TIMES" {
		st.Times = &ast.IntLit{Text: p.cur().Lit, Line: p.cur().Line}
		p.advance()
		p.advance()
	} else if p.accept("TIMES") {
	} else if p.is("FOREVER") {
		p.advance()
		st.Times = &ast.IntLit{Text: "-1", Line: st.Line}
	}
	for p.accept("VARYING") {
		v := &ast.Varying{}
		v.Ref = p.parseRef()
		p.accept("FROM")
		v.From = p.parseExpr()
		p.accept("BY")
		v.By = p.parseExpr()
		st.Varying = append(st.Varying, v)
		p.accept("UNTIL")
		st.Until = append(st.Until, p.parseCondition())
	}
	for p.accept("UNTIL") {
		st.Until = append(st.Until, p.parseCondition())
	}
}

func (p *Parser) parseGoTo(line int) ast.Statement {
	p.advance()
	if p.accept("TO") {
	}
	st := &ast.GoToStmt{Line: line}
	if p.cur().Type == token.WORD && !p.is("DEPENDING") {
		st.Targets = append(st.Targets, p.upper())
		p.advance()
		for p.cur().Type == token.WORD && !p.is("DEPENDING") {
			st.Targets = append(st.Targets, p.upper())
			p.advance()
		}
	}
	if p.accept("DEPENDING") {
		p.accept("ON")
		st.Depending = p.parseRef()
	}
	return st
}

func (p *Parser) parseStop(line int) ast.Statement {
	p.advance()
	st := &ast.StopStmt{Line: line}
	if p.accept("RUN") {
		st.Kind = "RUN"
	} else if p.accept("RETURN") {
		st.Kind = "RETURN"
	} else {
		st.Kind = "RUN"
	}
	return st
}

func (p *Parser) parseCall(line int) ast.Statement {
	p.advance()
	st := &ast.CallStmt{Line: line}
	st.Name = p.parseExpr()
	if p.accept("USING") {
		for {
			if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
				break
			}
			byval := false
			if p.accept("BY") {
				if p.accept("VALUE") {
					byval = true
				} else {
					p.accept("REFERENCE")
					if p.accept("CONTENT") {
					}
				}
			}
			if isStatementKeyword(p.upper()) || p.is("RETURNING") || p.is("END-CALL") || p.is("ON") {
				break
			}
			e := p.parseExpr()
			if e == nil {
				break
			}
			st.Using = append(st.Using, e)
			st.ByValue = append(st.ByValue, byval)
		}
	}
	if p.accept("RETURNING") {
		st.Returning = p.parseRef()
	}
	if p.accept("ON") {
		p.accept("EXCEPTION")
		st.OnException = p.parseStatementSeq(map[string]bool{"NOT": true, "END-CALL": true})
	}
	if p.accept("NOT") {
		p.accept("ON")
		p.accept("EXCEPTION")
		st.NotOnException = p.parseStatementSeq(map[string]bool{"END-CALL": true})
	}
	p.accept("END-CALL")
	return st
}

func (p *Parser) parseString(line int) ast.Statement {
	p.advance()
	st := &ast.StringStmt{Line: line}
	for {
		if p.is("INTO") || p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
			break
		}
		s := &ast.StringSrc{}
		if p.accept("ALL") {
			s.All = true
		}
		s.Value = p.parseExpr()
		if s.Value == nil {
			break
		}
		if p.accept("DELIMITED") {
			p.accept("BY")
			if p.accept("SIZE") {
				s.BySize = true
			} else {
				s.Delim = p.parseExpr()
			}
		}
		st.Srcs = append(st.Srcs, s)
		if p.is("INTO") {
			break
		}
	}
	p.accept("INTO")
	st.Dst = p.parseRef()
	if p.accept("WITH") {
		p.accept("POINTER")
		st.Pointer = p.parseRef()
	}
	if p.accept("ON") {
		p.accept("OVERFLOW")
		st.Overflow = p.parseStatementSeq(map[string]bool{"NOT": true, "END-STRING": true})
	}
	if p.accept("NOT") {
		p.accept("ON")
		p.accept("OVERFLOW")
		st.NoOverflow = p.parseStatementSeq(map[string]bool{"END-STRING": true})
	}
	p.accept("END-STRING")
	return st
}

func (p *Parser) parseUnstring(line int) ast.Statement {
	p.advance()
	st := &ast.UnstringStmt{Line: line}
	st.Src = p.parseRef()
	if p.accept("DELIMITED") {
		p.accept("BY")
		p.accept("ALL")
		for {
			e := p.parseExpr()
			if e == nil {
				break
			}
			st.Delims = append(st.Delims, e)
			if !p.accept("OR") {
				break
			}
		}
	}
	p.accept("INTO")
	for {
		if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
			break
		}
		d := &ast.UnstringDst{}
		d.Ref = p.parseRef()
		if d.Ref == nil {
			break
		}
		if p.accept("DELIMITER") {
			p.accept("IN")
			d.Delim = p.parseRef()
		}
		if p.accept("COUNT") {
			p.accept("IN")
			d.Count = p.parseRef()
		}
		st.Dsts = append(st.Dsts, d)
		if p.is("WITH") || p.is("ON") || p.is("NOT") || p.is("TALLYING") || p.is("END-UNSTRING") {
			break
		}
		if p.cur().Type == token.WORD && !p.is("DELIMITER") && !p.is("COUNT") {
			if !isStatementKeyword(p.upper()) && !p.is("WITH") {
				continue
			}
			break
		}
		break
	}
	if p.accept("WITH") {
		p.accept("POINTER")
		st.Pointer = p.parseRef()
	}
	if p.accept("TALLYING") {
		p.accept("IN")
		st.Tallying = p.parseRef()
	}
	if p.accept("ON") {
		p.accept("OVERFLOW")
		st.Overflow = p.parseStatementSeq(map[string]bool{"NOT": true, "END-UNSTRING": true})
	}
	if p.accept("NOT") {
		p.accept("ON")
		p.accept("OVERFLOW")
		st.NoOverflow = p.parseStatementSeq(map[string]bool{"END-UNSTRING": true})
	}
	p.accept("END-UNSTRING")
	return st
}

func (p *Parser) parseInspect(line int) ast.Statement {
	p.advance()
	st := &ast.InspectStmt{Line: line}
	st.Src = p.parseRef()
	if p.accept("TALLYING") {
		for {
			t := &ast.InspectTally{}
			t.Target = p.parseRef()
			p.accept("FOR")
			switch {
			case p.accept("CHARACTERS"):
				t.Kind = "CHARACTERS"
			case p.accept("ALL"):
				t.Kind = "ALL"
				t.Value = p.parseValue()
			case p.accept("LEADING"):
				t.Kind = "LEADING"
				t.Value = p.parseValue()
			case p.accept("FIRST"):
				t.Kind = "FIRST"
				t.Value = p.parseValue()
			}
			st.Tallying = append(st.Tallying, t)
			if !p.accept("TALLYING") && !p.accept("REPLACING") {
				break
			}
			if !p.is("TALLYING") {
				break
			}
			p.accept("TALLYING")
		}
	}
	if p.accept("REPLACING") {
		for {
			r := &ast.InspectRepl{}
			switch {
			case p.accept("CHARACTERS"):
				r.Kind = "CHARACTERS"
			case p.accept("ALL"):
				r.Kind = "ALL"
			case p.accept("LEADING"):
				r.Kind = "LEADING"
			case p.accept("FIRST"):
				r.Kind = "FIRST"
			default:
				r.Kind = "ALL"
			}
			if r.Kind != "CHARACTERS" {
				r.From = p.parseValue()
			}
			p.accept("BY")
			r.To = p.parseValue()
			st.Replacing = append(st.Replacing, r)
			if !p.accept("REPLACING") {
				break
			}
		}
	}
	return st
}

func (p *Parser) parseInitialize(line int) ast.Statement {
	p.advance()
	st := &ast.InitializeStmt{Line: line}
	for {
		if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
			break
		}
		if p.is("WITH") || p.is("REPLACING") || p.is("ALL") || p.is("THEN") {
			break
		}
		if p.cur().Type != token.WORD {
			break
		}
		r := p.parseRef()
		if r == nil {
			break
		}
		st.Refs = append(st.Refs, r)
	}
	if p.accept("WITH") {
		p.accept("FILLER")
	}
	if p.accept("REPLACING") {
		for {
			cat := p.upper()
			p.advance()
			p.accept("DATA")
			p.accept("BY")
			v := p.parseValue()
			st.Repls = append(st.Repls, ast.InitRepl{Category: cat, Value: v})
			if !p.is("REPLACING") && p.cur().Type != token.WORD {
				break
			}
			if !p.accept("REPLACING") {
				break
			}
		}
	}
	return st
}

func (p *Parser) parseSet(line int) ast.Statement {
	p.advance()
	st := &ast.SetStmt{Line: line}
	for {
		if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
			break
		}
		if p.is("TO") {
			break
		}
		r := p.parseRef()
		if r == nil {
			break
		}
		st.Targets = append(st.Targets, r)
	}
	if p.accept("TO") {
		switch {
		case p.accept("TRUE"):
			st.Kind = "TRUE"
		case p.accept("FALSE"):
			st.Kind = "FALSE"
		case p.is("ON") || p.is("OFF"):
			st.Kind = strings.ToUpper(p.upper())
			p.advance()
		default:
			st.Kind = "VALUE"
			st.Value = p.parseExpr()
		}
	} else if p.accept("UP") {
		p.accept("BY")
		st.Kind = "UP"
		st.Value = p.parseExpr()
	} else if p.accept("DOWN") {
		p.accept("BY")
		st.Kind = "DOWN"
		st.Value = p.parseExpr()
	}
	return st
}

func (p *Parser) parseExit(line int) ast.Statement {
	p.advance()
	st := &ast.ExitStmt{Line: line}
	switch {
	case p.accept("PROGRAM"):
		st.Kind = "PROGRAM"
	case p.accept("PARAGRAPH"):
		st.Kind = "PARAGRAPH"
	case p.accept("PERFORM"):
		st.Kind = "PERFORM"
	case p.accept("SECTION"):
		st.Kind = "SECTION"
	case p.accept("FUNCTION"):
		st.Kind = "FUNCTION"
	}
	return st
}

func (p *Parser) parseOpen(line int) ast.Statement {
	p.advance()
	st := &ast.OpenStmt{Line: line}
	for {
		var mode string
		switch {
		case p.accept("INPUT"):
			mode = "INPUT"
		case p.accept("OUTPUT"):
			mode = "OUTPUT"
		case p.accept("I-O"):
			mode = "I-O"
		case p.accept("EXTEND"):
			mode = "EXTEND"
		default:
			return st
		}
		om := ast.OpenMode{Mode: mode}
		for p.cur().Type == token.WORD && !isOpenMode(p.upper()) {
			om.Files = append(om.Files, p.upper())
			p.advance()
		}
		st.Modes = append(st.Modes, om)
		if p.cur().Type == token.PERIOD || p.cur().Type == token.EOF {
			break
		}
	}
	return st
}

func isOpenMode(u string) bool {
	switch u {
	case "INPUT", "OUTPUT", "I-O", "EXTEND", "REVERSED", "WITH", "NO", "REWIND":
		return true
	}
	return false
}

func (p *Parser) parseClose(line int) ast.Statement {
	p.advance()
	st := &ast.CloseStmt{Line: line}
	for p.cur().Type == token.WORD && !p.is("WITH") && !p.is("FOR") && !p.is("NO") && !p.is("REEL") && !p.is("UNIT") && !p.is("REMOVAL") {
		st.Files = append(st.Files, p.upper())
		p.advance()
	}
	for p.cur().Type != token.PERIOD && p.cur().Type != token.EOF {
		p.advance()
	}
	return st
}

func (p *Parser) parseRead(line int) ast.Statement {
	p.advance()
	st := &ast.ReadStmt{Line: line}
	if p.accept("NEXT") {
		st.Next = true
	}
	if p.accept("PREVIOUS") {
	}
	st.File = p.upper()
	p.advance()
	if p.accept("RECORD") {
	}
	if p.accept("INTO") {
		st.Into = p.parseRef()
	}
	if p.accept("KEY") {
		p.accept("IS")
		st.Key = p.parseRef()
	}
	if p.accept("WITH") {
		p.accept("NO")
		p.accept("LOCK")
	}
	if p.accept("AT") {
		p.accept("END")
		st.AtEnd = p.parseStatementSeq(map[string]bool{"NOT": true, "END-READ": true})
	}
	if p.accept("NOT") {
		p.accept("AT")
		p.accept("END")
		st.NotAtEnd = p.parseStatementSeq(map[string]bool{"END-READ": true})
	}
	if p.accept("INVALID") {
		p.accept("KEY")
		st.InvalidKey = p.parseStatementSeq(map[string]bool{"NOT": true, "END-READ": true})
	}
	if p.accept("NOT") {
		p.accept("INVALID")
		p.accept("KEY")
		st.NotInvalidKey = p.parseStatementSeq(map[string]bool{"END-READ": true})
	}
	p.accept("END-READ")
	return st
}

func (p *Parser) parseWrite(line int) ast.Statement {
	p.advance()
	st := &ast.WriteStmt{Line: line}
	st.File = p.upper()
	p.advance()
	if p.accept("RECORD") {
	}
	if p.accept("FROM") {
		st.From = p.parseExpr()
	}
	if p.accept("ADVANCING") {
		switch {
		case p.accept("PAGE"):
			st.Advancing = "PAGE"
		case p.cur().Type == token.INT:
			st.Advancing = p.cur().Lit
			p.advance()
		case p.is("IDENTIFIER"):
			p.advance()
			st.Advancing = "IDENT"
		default:
			st.Advancing = "1"
		}
	}
	if p.accept("AFTER") {
		p.accept("POSITIONING")
		st.AfterPos = p.parseRef()
	}
	if p.accept("BEFORE") {
		p.accept("POSITIONING")
		st.BeforePos = p.parseRef()
	}
	if p.accept("AT") {
		p.accept("END-OF-PAGE")
		p.parseStatementSeq(map[string]bool{"NOT": true, "END-WRITE": true})
	}
	if p.accept("INVALID") {
		p.accept("KEY")
		st.InvalidKey = p.parseStatementSeq(map[string]bool{"END-WRITE": true})
	}
	p.accept("END-WRITE")
	return st
}

func (p *Parser) parseRewrite(line int) ast.Statement {
	p.advance()
	st := &ast.RewriteStmt{Line: line}
	st.File = p.upper()
	p.advance()
	if p.accept("RECORD") {
	}
	if p.accept("FROM") {
		st.From = p.parseExpr()
	}
	p.accept("END-REWRITE")
	return st
}

func (p *Parser) parseDelete(line int) ast.Statement {
	p.advance()
	st := &ast.DeleteStmt{Line: line}
	st.File = p.upper()
	p.advance()
	p.accept("RECORD")
	p.accept("END-DELETE")
	return st
}

func (p *Parser) parseDBOpen(line int) ast.Statement {
	p.advance()
	st := &ast.DBStmt{Kind: "OPEN", Line: line}
	if p.cur().Type == token.STR || p.cur().Type == token.WORD {
		st.SQL = p.parseExpr()
	}
	p.accept("INTO")
	if r := p.parseRef(); r != nil {
		st.Into = append(st.Into, r)
	}
	p.accept("END-DB-OPEN")
	return st
}

func (p *Parser) parseDBClose(line int) ast.Statement {
	p.advance()
	st := &ast.DBStmt{Kind: "CLOSE", Line: line}
	st.Hand = p.parseRef()
	p.accept("END-DB-CLOSE")
	return st
}

func (p *Parser) parseDBExec(line int) ast.Statement {
	p.advance()
	st := &ast.DBStmt{Kind: "EXEC", Line: line}
	st.Hand = p.parseRef()
	st.SQL = p.parseExpr()
	if p.accept("USING") {
		st.Using = p.parseRefList()
	}
	p.accept("END-DB-EXEC")
	return st
}

func (p *Parser) parseDBSelect(line int) ast.Statement {
	p.advance()
	st := &ast.DBStmt{Kind: "SELECT", Line: line}
	st.Hand = p.parseRef()
	st.SQL = p.parseExpr()
	p.accept("INTO")
	st.Into = p.parseRefList()
	if p.accept("USING") {
		st.Using = p.parseRefList()
	}
	if p.accept("WITH") {
		p.accept("STATUS")
		st.Status = p.parseRef()
	}
	p.accept("END-DB-SELECT")
	return st
}

func (p *Parser) parseDBCursor(line int) ast.Statement {
	p.advance()
	st := &ast.DBStmt{Kind: "CURSOR", Line: line}
	st.Hand = p.parseRef()
	st.SQL = p.parseExpr()
	if p.accept("USING") {
		st.Using = p.parseRefList()
	}
	p.accept("INTO")
	if r := p.parseRef(); r != nil {
		st.Into = append(st.Into, r)
	}
	if p.accept("WITH") {
		p.accept("STATUS")
		st.Status = p.parseRef()
	}
	p.accept("END-DB-CURSOR")
	return st
}

func (p *Parser) parseDBFetch(line int) ast.Statement {
	p.advance()
	st := &ast.DBStmt{Kind: "FETCH", Line: line}
	st.Hand = p.parseRef()
	if p.accept("INTO") {
		st.Into = p.parseRefList()
	}
	if p.accept("WITH") {
		p.accept("STATUS")
		st.Status = p.parseRef()
	}
	p.accept("END-DB-FETCH")
	return st
}

func (p *Parser) parseDBCloseCursor(line int) ast.Statement {
	p.advance()
	st := &ast.DBStmt{Kind: "CLOSE_CURSOR", Line: line}
	st.Hand = p.parseRef()
	p.accept("END-DB-CLOSE-CURSOR")
	return st
}

func (p *Parser) parseDBTrans(kind string, line int) ast.Statement {
	p.advance()
	st := &ast.DBStmt{Kind: kind, Line: line}
	if p.cur().Type == token.WORD && !p.atEndKw() {
		st.Hand = p.parseRef()
	}
	p.accept("END-" + kind)
	return st
}

func (p *Parser) parseDBError(line int) ast.Statement {
	p.advance()
	st := &ast.DBStmt{Kind: "ERROR", Line: line}
	p.accept("INTO")
	if r := p.parseRef(); r != nil {
		st.Into = append(st.Into, r)
	}
	p.accept("END-DB-ERROR")
	return st
}

func (p *Parser) parseExecSQL(line int) ast.Statement {
	p.advance()
	if !p.accept("SQL") {
		p.skipToEnd()
		return nil
	}
	var sb strings.Builder
	for p.cur().Type != token.EOF {
		if p.is("END-EXEC") {
			break
		}
		t := p.cur()
		switch t.Type {
		case token.STR:
			sb.WriteString("'")
			sb.WriteString(strings.ReplaceAll(t.Lit, "'", "''"))
			sb.WriteString("'")
		default:
			sb.WriteString(t.Lit)
		}
		sb.WriteString(" ")
		p.advance()
	}
	p.accept("END-EXEC")
	return &ast.DBStmt{Kind: "EXECSQL", Line: line, SQL: &ast.StrLit{Text: strings.TrimSpace(sb.String())}}
}

func (p *Parser) parseStart(line int) ast.Statement {
	p.advance()
	st := &ast.StartStmt{Line: line}
	st.File = p.upper()
	p.advance()
	if p.accept("KEY") {
		switch {
		case p.accept("="):
			st.Op = "="
		case p.accept(">"):
			st.Op = ">"
		case p.accept(">="):
			st.Op = ">="
		case p.accept("NOT"):
		}
		p.accept("IS")
	}
	for p.cur().Type != token.PERIOD && p.cur().Type != token.EOF {
		if p.accept("INVALID") {
			p.accept("KEY")
			st.InvalidKey = p.parseStatementSeq(map[string]bool{"END-START": true})
			break
		}
		p.advance()
	}
	p.accept("END-START")
	return st
}
