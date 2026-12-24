package lexer

import (
	"strings"

	"cobc/internal/token"
)

type Lexer struct {
	src     string
	pos     int
	line    int
	col     int
	wantPic bool
}

func New(src string) *Lexer {
	return &Lexer{src: src, line: 1, col: 1}
}

func (l *Lexer) advance() byte {
	c := l.src[l.pos]
	l.pos++
	if c == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return c
}

func (l *Lexer) peek() byte {
	if l.pos >= len(l.src) {
		return 0
	}
	return l.src[l.pos]
}

func (l *Lexer) peekAt(n int) byte {
	if l.pos+n >= len(l.src) {
		return 0
	}
	return l.src[l.pos+n]
}

func (l *Lexer) skipSpace() {
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if c == ' ' || c == '\t' || c == '\n' || c == '\f' {
			l.advance()
			continue
		}
		if c == '*' && l.peekAt(1) == '>' {
			for l.pos < len(l.src) && l.src[l.pos] != '\n' {
				l.advance()
			}
			continue
		}
		break
	}
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isWordChar(c byte) bool {
	return isLetter(c) || isDigit(c) || c == '-' || c == '_'
}

func startsDigitWord(src string, pos int) bool {
	i := pos
	for i < len(src) && isDigit(src[i]) {
		i++
	}
	if i >= len(src) || !isWordChar(src[i]) {
		return false
	}
	if src[i] == '-' || src[i] == '_' {
		return true
	}
	return isLetter(src[i])
}

func (l *Lexer) Next() token.Token {
	l.skipSpace()
	line, col := l.line, l.col
	if l.pos >= len(l.src) {
		return token.Token{Type: token.EOF, Line: line, Col: col}
	}
	if l.wantPic {
		if !l.atWord("IS") {
			l.wantPic = false
			return l.ScanPicture()
		}
	}
	c := l.src[l.pos]

	if c == '.' {
		if l.peekAt(1) == '"' || l.peekAt(1) == '\'' {
			l.advance()
			return l.scanString(line, col)
		}
	}

	if isDigit(c) {
		if startsDigitWord(l.src, l.pos) {
			return l.scanWord(line, col)
		}
		return l.scanNumber(line, col)
	}
	if c == '.' && isDigit(l.peekAt(1)) {
		return l.scanNumber(line, col)
	}

	if isLetter(c) {
		return l.scanWord(line, col)
	}

	if c == '"' || c == '\'' {
		return l.scanString(line, col)
	}

	l.advance()
	switch c {
	case '.':
		return token.Token{Type: token.PERIOD, Lit: ".", Line: line, Col: col}
	case ',':
		return token.Token{Type: token.COMMA, Lit: ",", Line: line, Col: col}
	case ';':
		return token.Token{Type: token.SEMI, Lit: ";", Line: line, Col: col}
	case '(':
		return token.Token{Type: token.LPAREN, Lit: "(", Line: line, Col: col}
	case ')':
		return token.Token{Type: token.RPAREN, Lit: ")", Line: line, Col: col}
	case '+':
		return token.Token{Type: token.PLUS, Lit: "+", Line: line, Col: col}
	case '-':
		return token.Token{Type: token.MINUS, Lit: "-", Line: line, Col: col}
	case '/':
		return token.Token{Type: token.SLASH, Lit: "/", Line: line, Col: col}
	case '&':
		return token.Token{Type: token.AMP, Lit: "&", Line: line, Col: col}
	case '*':
		if l.peek() == '*' {
			l.advance()
			return token.Token{Type: token.POWER, Lit: "**", Line: line, Col: col}
		}
		return token.Token{Type: token.STAR, Lit: "*", Line: line, Col: col}
	case ':':
		return token.Token{Type: token.COLON, Lit: ":", Line: line, Col: col}
	case '=':
		if l.peek() == '=' {
			l.advance()
		}
		return token.Token{Type: token.EQ, Lit: "=", Line: line, Col: col}
	case '<':
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.LE, Lit: "<=", Line: line, Col: col}
		}
		if l.peek() == '>' {
			l.advance()
			return token.Token{Type: token.NE, Lit: "<>", Line: line, Col: col}
		}
		return token.Token{Type: token.LT, Lit: "<", Line: line, Col: col}
	case '>':
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.GE, Lit: ">=", Line: line, Col: col}
		}
		return token.Token{Type: token.GT, Lit: ">", Line: line, Col: col}
	}
	return token.Token{Type: token.ILLEGAL, Lit: string(c), Line: line, Col: col}
}

func (l *Lexer) atWord(w string) bool {
	if l.pos+len(w) > len(l.src) {
		return false
	}
	for i := 0; i < len(w); i++ {
		c := l.src[l.pos+i]
		if c >= 'a' && c <= 'z' {
			c -= 32
		}
		if c != w[i] {
			return false
		}
	}
	if l.pos+len(w) < len(l.src) && isWordChar(l.src[l.pos+len(w)]) {
		return false
	}
	return true
}

func (l *Lexer) scanWord(line, col int) token.Token {
	start := l.pos
	for l.pos < len(l.src) && isWordChar(l.src[l.pos]) {
		l.advance()
	}
	lit := l.src[start:l.pos]
	lit = strings.TrimRight(lit, "-_")
	up := strings.ToUpper(lit)
	if up == "PIC" || up == "PICTURE" {
		l.wantPic = true
	}
	return token.Token{Type: token.WORD, Lit: lit, Line: line, Col: col}
}

func (l *Lexer) scanNumber(line, col int) token.Token {
	start := l.pos
	seenDot := false
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if isDigit(c) {
			l.advance()
			continue
		}
		if c == '.' && !seenDot && isDigit(l.peekAt(1)) {
			seenDot = true
			l.advance()
			continue
		}
		break
	}
	lit := l.src[start:l.pos]
	t := token.INT
	if seenDot {
		t = token.DEC
	}
	return token.Token{Type: t, Lit: lit, Line: line, Col: col}
}

func (l *Lexer) scanString(line, col int) token.Token {
	quote := l.src[l.pos]
	l.advance()
	var sb strings.Builder
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if c == quote {
			if l.peekAt(1) == quote {
				sb.WriteByte(quote)
				l.advance()
				l.advance()
				continue
			}
			l.advance()
			break
		}
		sb.WriteByte(c)
		l.advance()
	}
	return token.Token{Type: token.STR, Lit: sb.String(), Line: line, Col: col}
}

func (l *Lexer) ScanPicture() token.Token {
	l.skipSpace()
	line, col := l.line, l.col
	start := l.pos
	depth := 0
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if c == '(' {
			depth++
			l.advance()
			continue
		}
		if c == ')' {
			depth--
			l.advance()
			continue
		}
		if depth == 0 {
			if c == ' ' || c == '\t' || c == '\n' {
				break
			}
			if c == '.' {
				if l.peekAt(1) != '.' && !isPictureDotContinuation(l.peekAt(1)) {
					break
				}
			}
		}
		l.advance()
	}
	lit := l.src[start:l.pos]
	return token.Token{Type: token.PICTURE, Lit: lit, Line: line, Col: col}
}

func isPictureDotContinuation(c byte) bool {
	return c == '9' || c == 'X' || c == 'A' || c == 'Z' || c == 'V' || c == 'S' ||
		c == 'P' || c == '.' || c == ',' || c == '+' || c == '-' || c == '*' ||
		c == '$' || c == 'B' || c == '0' || c == '/'
}
