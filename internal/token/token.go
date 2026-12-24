package token

type Type int

const (
	EOF Type = iota
	ILLEGAL
	WORD
	INT
	DEC
	STR
	PICTURE
	PERIOD
	COMMA
	SEMI
	LPAREN
	RPAREN
	COLON
	PLUS
	MINUS
	STAR
	SLASH
	POWER
	EQ
	LT
	GT
	LE
	GE
	NE
	AMP
)

type Token struct {
	Type Type
	Lit  string
	Line int
	Col  int
}

var names = map[Type]string{
	EOF: "EOF", ILLEGAL: "ILLEGAL", WORD: "WORD", INT: "INT", DEC: "DEC",
	STR: "STR", PICTURE: "PICTURE", PERIOD: ".", COMMA: ",", SEMI: ";",
	LPAREN: "(", RPAREN: ")", COLON: ":", PLUS: "+", MINUS: "-", STAR: "*",
	SLASH: "/", POWER: "**", EQ: "=", LT: "<", GT: ">", LE: "<=", GE: ">=",
	NE: "<>", AMP: "&",
}

func (t Type) String() string {
	if s, ok := names[t]; ok {
		return s
	}
	return "?"
}
