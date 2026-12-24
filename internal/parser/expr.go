package parser

import (
	"strings"

	"cobc/internal/ast"
	"cobc/internal/token"
)

func (p *Parser) mark() (int, int) { return p.pos, len(p.errs) }

func (p *Parser) reset(pos, e int) {
	p.pos = pos
	if len(p.errs) > e {
		p.errs = p.errs[:e]
	}
}

func (p *Parser) parseExpr() ast.Expr {
	return p.parseAdditive()
}

func (p *Parser) parseAdditive() ast.Expr {
	left := p.parseMultiplicative()
	for {
		t := p.cur().Type
		if t == token.PLUS {
			p.advance()
			right := p.parseMultiplicative()
			left = &ast.BinExpr{Op: "+", L: left, R: right}
		} else if t == token.MINUS {
			p.advance()
			right := p.parseMultiplicative()
			left = &ast.BinExpr{Op: "-", L: left, R: right}
		} else {
			break
		}
	}
	return left
}

func (p *Parser) parseMultiplicative() ast.Expr {
	left := p.parsePower()
	for {
		t := p.cur().Type
		if t == token.STAR {
			p.advance()
			right := p.parsePower()
			left = &ast.BinExpr{Op: "*", L: left, R: right}
		} else if t == token.SLASH {
			p.advance()
			right := p.parsePower()
			left = &ast.BinExpr{Op: "/", L: left, R: right}
		} else {
			break
		}
	}
	return left
}

func (p *Parser) parsePower() ast.Expr {
	left := p.parseUnaryExpr()
	if p.cur().Type == token.POWER {
		p.advance()
		right := p.parsePower()
		return &ast.BinExpr{Op: "**", L: left, R: right}
	}
	return left
}

func (p *Parser) parseUnaryExpr() ast.Expr {
	t := p.cur()
	if t.Type == token.MINUS {
		p.advance()
		x := p.parseUnaryExpr()
		return &ast.UnaryExpr{Op: "-", X: x}
	}
	if t.Type == token.PLUS {
		p.advance()
		return p.parseUnaryExpr()
	}
	return p.parsePrimary()
}

func (p *Parser) reservedStop() bool {
	u := p.upper()
	if u == "" || u == "FUNCTION" {
		return false
	}
	return reservedWords[u] && !figuratives[u]
}

func (p *Parser) parsePrimary() ast.Expr {
	t := p.cur()
	switch t.Type {
	case token.INT, token.DEC:
		p.advance()
		return &ast.IntLit{Text: t.Lit, Line: t.Line}
	case token.STR:
		p.advance()
		return &ast.StrLit{Text: t.Lit, Line: t.Line}
	case token.LPAREN:
		p.advance()
		e := p.parseExpr()
		if p.cur().Type == token.RPAREN {
			p.advance()
		}
		return e
	case token.WORD:
		u := p.upper()
		if u == "FUNCTION" {
			return p.parseFuncCall()
		}
		if figuratives[u] && u != "ALL" {
			p.advance()
			return &ast.FigLit{Name: u, Line: t.Line}
		}
		if u == "ALL" {
			p.advance()
			inner := p.parsePrimary()
			return &ast.FigLit{Name: "ALL", Repeat: inner, Line: t.Line}
		}
		if reservedWords[u] {
			return nil
		}
		r := p.parseRef()
		if r == nil {
			return nil
		}
		return &ast.Ident{Ref: r, Line: t.Line}
	}
	return nil
}

func (p *Parser) parseFuncCall() ast.Expr {
	line := p.cur().Line
	p.advance()
	if p.cur().Type != token.WORD {
		p.errf("expected function name")
		return nil
	}
	name := p.upper()
	p.advance()
	fc := &ast.FuncCall{Name: name, Line: line}
	if p.cur().Type == token.LPAREN {
		p.advance()
		for p.cur().Type != token.RPAREN && p.cur().Type != token.EOF && p.cur().Type != token.PERIOD {
			if p.cur().Type == token.WORD {
				u := p.upper()
				if u == "OF" {
					p.advance()
				}
			}
			e := p.parseExpr()
			if e == nil {
				break
			}
			fc.Args = append(fc.Args, e)
			if p.cur().Type == token.COMMA {
				p.advance()
				continue
			}
			if p.cur().Type != token.RPAREN {
				break
			}
		}
		if p.cur().Type == token.RPAREN {
			p.advance()
		}
	}
	return fc
}

func (p *Parser) parseRef() *ast.Ref {
	if p.cur().Type != token.WORD {
		return nil
	}
	r := &ast.Ref{Line: p.cur().Line}
	r.Parts = append(r.Parts, p.upper())
	p.advance()
	for {
		if p.is("OF") || p.is("IN") {
			p.advance()
			if p.cur().Type == token.WORD {
				r.Parts = append(r.Parts, p.upper())
				p.advance()
			} else {
				break
			}
			continue
		}
		break
	}
	for p.cur().Type == token.LPAREN {
		p.advance()
		first := p.parseExpr()
		if p.cur().Type == token.COLON {
			p.advance()
			second := p.parseExpr()
			r.Start = first
			r.Length = second
			if p.cur().Type == token.RPAREN {
				p.advance()
			}
			break
		}
		r.Subscripts = append(r.Subscripts, first)
		for p.cur().Type == token.COMMA {
			p.advance()
			r.Subscripts = append(r.Subscripts, p.parseExpr())
		}
		if p.cur().Type == token.RPAREN {
			p.advance()
		}
	}
	return r
}

func (p *Parser) parseCondition() ast.Condition {
	return p.parseOr()
}

func (p *Parser) parseOr() ast.Condition {
	left := p.parseAnd()
	for p.is("OR") {
		p.advance()
		right := p.parseAnd()
		left = &ast.BinCond{Op: "OR", L: left, R: right}
	}
	return left
}

func (p *Parser) parseAnd() ast.Condition {
	left := p.parseNotCond()
	for p.is("AND") {
		p.advance()
		right := p.parseNotCond()
		left = &ast.BinCond{Op: "AND", L: left, R: right}
	}
	return left
}

func (p *Parser) parseNotCond() ast.Condition {
	if p.is("NOT") {
		p.advance()
		x := p.parseNotCond()
		return &ast.NegCond{X: x}
	}
	return p.parsePrimaryCond()
}

func (p *Parser) parsePrimaryCond() ast.Condition {
	if p.cur().Type == token.LPAREN {
		pos, e := p.mark()
		p.advance()
		c := p.parseCondition()
		if c != nil && p.cur().Type == token.RPAREN {
			p.advance()
			return &ast.ParenCond{X: c}
		}
		p.reset(pos, e)
	}

	left := p.parseExpr()
	if left == nil {
		return nil
	}
	neg := false
	usedIS := false
	if p.accept("IS") {
		usedIS = true
	}
	if p.is("NOT") {
		p.advance()
		neg = true
	}
	if u := p.upper(); isClassKeyword(u) {
		p.advance()
		return wrapNeg(&ast.ClassCond{X: left, Class: u}, neg)
	}
	if u := p.upper(); isSignKeyword(u) {
		p.advance()
		return wrapNeg(&ast.SignCond{X: left, Sign: u}, neg)
	}
	op := p.parseRelationOp()
	if op != "" {
		right := p.parseExpr()
		return wrapNeg(&ast.RelCond{L: left, Op: op, R: right}, neg)
	}
	if !usedIS && !neg {
		if id, ok := left.(*ast.Ident); ok {
			return &ast.CondNameCond{Ref: id.Ref}
		}
	}
	p.errf("expected condition operator near %q", p.cur().Lit)
	return nil
}

func wrapNeg(c ast.Condition, neg bool) ast.Condition {
	if neg {
		return &ast.NegCond{X: c}
	}
	return c
}

func isClassKeyword(u string) bool {
	switch u {
	case "NUMERIC", "ALPHABETIC", "ALPHABETIC-LOWER", "ALPHABETIC-UPPER",
		"NUMERIC-EDITED", "ALPHANUMERIC", "ALPHANUMERIC-EDITED", "DBCS", "KANJI":
		return true
	}
	return false
}

func isSignKeyword(u string) bool {
	switch u {
	case "POSITIVE", "NEGATIVE", "ZERO":
		return true
	}
	return false
}

var reservedWords = map[string]bool{}

func init() {
	words := []string{
		"ACCEPT", "ADD", "ADVANCING", "AFTER", "ALL", "ALPHABETIC",
		"ALPHABETIC-LOWER", "ALPHABETIC-UPPER", "ALPHANUMERIC", "ALSO", "ALTER",
		"ALTERNATE", "AND", "ARE", "ASCENDING", "ASSIGN", "AT", "BEFORE", "BINARY",
		"BLANK", "BY", "CALL", "CANCEL", "CLOSE", "COMMON", "COMP", "COMPUTE",
		"CONFIGURATION", "CONTENT", "CONTINUE", "CORR", "CORRESPONDING", "DATA",
		"DBCS", "DELETE", "DELIMITED", "DELIMITER", "DEPENDING", "DESCENDING",
		"DISPLAY", "DIVIDE", "DIVISION", "DOWN", "DYNAMIC", "ELSE", "END",
		"END-ACCEPT", "END-ADD", "END-CALL", "END-COMPUTE", "END-DELETE",
		"END-DISPLAY", "END-DIVIDE", "END-EVALUATE", "END-IF", "END-MULTIPLY",
		"END-OF-PAGE", "END-PERFORM", "END-READ", "END-RETURN", "END-REWRITE",
		"END-SEARCH", "END-START", "END-STRING", "END-SUBTRACT", "END-UNSTRING",
		"END-WRITE", "ENTRY", "ENVIRONMENT", "EQUAL", "ERROR", "EVALUATE",
		"EXCEPTION", "EXIT", "EXTEND", "EXTERNAL", "FALSE", "FD", "FILE",
		"FILE-CONTROL", "FILLER", "FIRST", "FOR", "FROM", "FUNCTION", "GIVING",
		"GLOBAL", "GO", "GOBACK", "GREATER", "I-O", "IDENTIFICATION", "IF", "IN",
		"INDEX", "INDEXED", "INITIAL", "INITIALIZE", "INITIATE", "INPUT",
		"INPUT-OUTPUT", "INSPECT", "INTO", "INVALID", "IS", "JUST", "JUSTIFIED",
		"KEY", "LEADING", "LEFT", "LESS", "LINKAGE", "LOCAL-STORAGE", "LOCK",
		"MERGE", "MOVE", "MULTIPLY", "NEGATIVE", "NEXT", "NO", "NOT", "NULL",
		"NULLS", "NUMERIC", "OBJECT-COMPUTER", "OCCURS", "OF", "OFF", "ON", "OPEN",
		"OR", "OTHER", "OUTPUT", "OVERFLOW", "PACKED-DECIMAL", "PARAGRAPH",
		"PERFORM", "PIC", "PICTURE", "POSITIONING", "POSITIVE", "PROCEDURE",
		"PROGRAM", "PROGRAM-ID", "RANDOM", "RD", "READ", "RELATIVE", "REMAINDER",
		"RENAMES", "REPLACING", "RETURN", "RETURNING", "REVERSED", "REWIND",
		"REWRITE", "RIGHT", "ROUNDED", "RUN", "SD", "SEARCH", "SECTION", "SELECT",
		"SENTENCE", "SEPARATE", "SEQUENTIAL", "SET", "SIGN", "SIZE", "SORT",
		"SPECIAL-NAMES", "START", "STOP", "STRING", "SUBTRACT", "SYNC",
		"SYNCHRONIZED", "TALLYING", "TEST", "THAN", "THEN", "THROUGH", "THRU",
		"TIMES", "TO", "TRUE", "UNIT", "UNSTRING", "UNTIL", "UP", "UPON", "USAGE",
		"USE", "USING", "VALUE", "VALUES", "VARYING", "WHEN", "WITH", "WORKING-STORAGE",
		"WRITE", "HIGH-VALUE", "HIGH-VALUES", "LOW-VALUE", "LOW-VALUES", "QUOTE", "QUOTES",
		"DB-OPEN", "DB-CLOSE", "DB-EXEC", "DB-SELECT", "DB-CURSOR", "DB-FETCH",
		"DB-CLOSE-CURSOR", "DB-COMMIT", "DB-ROLLBACK", "DB-ERROR",
	}
	for _, w := range words {
		reservedWords[w] = true
	}
}

func (p *Parser) parseRelationOp() string {
	t := p.cur()
	switch t.Type {
	case token.EQ:
		p.advance()
		return "="
	case token.LT:
		p.advance()
		return "<"
	case token.GT:
		p.advance()
		return ">"
	case token.LE:
		p.advance()
		return "<="
	case token.GE:
		p.advance()
		return ">="
	case token.NE:
		p.advance()
		return "<>"
	}
	if t.Type != token.WORD {
		return ""
	}
	u := strings.ToUpper(t.Lit)
	switch u {
	case "EQUAL", "EQUALS":
		p.advance()
		p.accept("TO")
		return "="
	case "LESS":
		p.advance()
		if p.accept("THAN") {
			if p.accept("OR") {
				p.accept("EQUAL")
				p.accept("TO")
				return "<="
			}
			return "<"
		}
		return "<"
	case "GREATER":
		p.advance()
		if p.accept("THAN") {
			if p.accept("OR") {
				p.accept("EQUAL")
				p.accept("TO")
				return ">="
			}
			return ">"
		}
		return ">"
	}
	return ""
}
