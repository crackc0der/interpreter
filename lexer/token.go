package lexer

type TokenType string

const (
	TokenEof     TokenType = "EOF"
	TokenIllegal TokenType = "ILLEGAL"
	TokenNewline TokenType = "NEWLINE"

	TokenIdent  TokenType = "IDENT"
	TokenString TokenType = "STRING"
	TokenNumber TokenType = "NUMBER"

	TokenAssign       TokenType = "="
	TokenEqual        TokenType = "=="
	TokenNotEqual     TokenType = "!="
	TokenGreater      TokenType = ">"
	TokenGreaterEqual TokenType = ">="
	TokenLess         TokenType = "<"
	TokenLessEqual    TokenType = "<="
	TokenPlus         TokenType = "+"
	TokenMinus        TokenType = "-"
	TokenMultiply     TokenType = "*"
	TokenSlash        TokenType = "/"
	TokenLparen       TokenType = "("
	TokenRparen       TokenType = ")"
	TokenLbrace       TokenType = "{"
	TokenRbrace       TokenType = "}"
	TokenSemi         TokenType = ";"

	TokenLet   TokenType = "LET"
	TokenPrint TokenType = "PRINT"
	TokenIf    TokenType = "IF"
	TokenElse  TokenType = "ELSE"
)

type Token struct {
	Type    TokenType
	Lexeme  string
	Literal interface{}
	Line    int
	Column  int
}

var keywords = map[string]TokenType{
	"let":   TokenLet,
	"print": TokenPrint,
	"if":    TokenIf,
	"else":  TokenElse,
}
