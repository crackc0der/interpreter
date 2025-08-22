package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type TokenType string

const (
	TOKEN_EOF     TokenType = "EOF"
	TOKEN_ILLEGAL TokenType = "ILLEGAL"
	TOKEN_NEWLINE TokenType = "NEWLINE"

	// Literals
	TOKEN_IDENT  TokenType = "IDENT"
	TOKEN_STRING TokenType = "STRING"
	TOKEN_NUMBER TokenType = "NUMBER"

	// Operators
	TOKEN_ASSIGN       TokenType = "="
	TOKEN_EQUAL        TokenType = "=="
	TOKEN_NOTEQUAL     TokenType = "!="
	TOKEN_GREATER      TokenType = ">"
	TOKEN_GREATEREQUAL TokenType = ">="
	TOKEN_LESS         TokenType = "<"
	TOKEN_LESSEQUAL    TokenType = "<="
	TOKEN_PLUS         TokenType = "+"
	TOKEN_MINUS        TokenType = "-"
	TOKEN_MULTIPLY     TokenType = "*"
	TOKEN_SLASH        TokenType = "/"
	TOKEN_LPAREN       TokenType = "("
	TOKEN_RPAREN       TokenType = ")"
	TOKEN_LBRACE       TokenType = "{"
	TOKEN_RBRACE       TokenType = "}"
	TOKEN_SEMI         TokenType = ";"

	// Keywords
	TOKEN_LET   TokenType = "LET"
	TOKEN_PRINT TokenType = "PRINT"
	TOKEN_IF    TokenType = "IF"
	TOKEN_ELSE  TokenType = "ELSE"
)

type Token struct {
	Type    TokenType
	Lexeme  string
	Literal interface{}
	Line    int
	Column  int
}

var keywords = map[string]TokenType{
	"let":   TOKEN_LET,
	"print": TOKEN_PRINT,
	"if":    TOKEN_IF,
	"else":  TOKEN_ELSE,
}

type Lexer struct {
	input     string
	pos       int
	line, col int
}

func NewLexer(s string) *Lexer {
	return &Lexer{input: s, pos: 0, line: 1, col: 1}
}

func (l *Lexer) PrintTokens() {
	l2 := &Lexer{input: l.input, pos: 0, line: 1, col: 1}
	for {
		tok := l2.NextToken()
		fmt.Printf("Token: %+v\n", tok)
		if tok.Type == TOKEN_EOF {
			break
		}
	}
}

func (l *Lexer) NextToken() Token {
	for {
		if l.eof() {
			return Token{Type: TOKEN_EOF, Lexeme: "", Line: l.line, Column: l.col}
		}

		r := l.peek()
		if r == ' ' || r == '\t' || r == '\r' {
			l.advance()
			continue
		}

		if r == '/' && l.peekNext() == '/' {
			for !l.eof() {
				if l.peek() == '\n' {
					break
				}
				l.advance()
			}
			continue
		}

		if r == '\n' {
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_NEWLINE, Lexeme: "\n", Line: line, Column: col}
		}

		// Numbers
		if unicode.IsDigit(r) {
			line, col := l.line, l.col
			start := l.pos

			l.advance()

			for l.pos < len(l.input) && unicode.IsDigit(l.peek()) {
				l.advance()
			}

			numStr := l.input[start:l.pos]

			return Token{Type: TOKEN_NUMBER, Lexeme: numStr, Line: line, Column: col}
		}

		switch r {
		case '=':
			line, col := l.line, l.col
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{Type: TOKEN_EQUAL, Lexeme: "==", Line: line, Column: col}
			}
			return Token{Type: TOKEN_ASSIGN, Lexeme: "=", Line: line, Column: col}
		case '!':
			line, col := l.line, l.col
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{Type: TOKEN_NOTEQUAL, Lexeme: "!=", Line: line, Column: col}
			}
			return Token{Type: TOKEN_ILLEGAL, Lexeme: "!", Line: line, Column: col}
		case '>':
			line, col := l.line, l.col
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{Type: TOKEN_GREATEREQUAL, Lexeme: ">=", Line: line, Column: col}
			}
			return Token{Type: TOKEN_GREATER, Lexeme: ">", Line: line, Column: col}
		case '<':
			line, col := l.line, l.col
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{Type: TOKEN_LESSEQUAL, Lexeme: "<=", Line: line, Column: col}
			}
			return Token{Type: TOKEN_LESS, Lexeme: "<", Line: line, Column: col}
		case '(':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_LPAREN, Lexeme: "(", Line: line, Column: col}
		case ')':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_RPAREN, Lexeme: ")", Line: line, Column: col}
		case '+':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_PLUS, Lexeme: "+", Line: line, Column: col}
		case '-':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_MINUS, Lexeme: "-", Line: line, Column: col}
		case '*':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_MULTIPLY, Lexeme: "*", Line: line, Column: col}
		case '/':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_SLASH, Lexeme: "/", Line: line, Column: col}
		case '{':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_LBRACE, Lexeme: "{", Line: line, Column: col}
		case '}':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_RBRACE, Lexeme: "}", Line: line, Column: col}
		case ';':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TOKEN_SEMI, Lexeme: ";", Line: line, Column: col}
		}

		if r == '"' {
			return l.scanString()
		}

		if isIdentStart(r) {
			return l.scanIdent()
		}

		line, col := l.line, l.col
		lex := string(r)
		l.advance()
		return Token{Type: TOKEN_ILLEGAL, Lexeme: lex, Line: line, Column: col}
	}
}

func (l *Lexer) scanIdent() Token {
	startLine, startCol := l.line, l.col
	var b strings.Builder
	for !l.eof() {
		r := l.peek()
		if !(isIdentPart(r)) {
			break
		}
		b.WriteRune(r)
		l.advance()
	}
	lex := b.String()
	if kw, ok := keywords[lex]; ok {
		return Token{Type: kw, Lexeme: lex, Line: startLine, Column: startCol}
	}
	return Token{Type: TOKEN_IDENT, Lexeme: lex, Line: startLine, Column: startCol}
}

func (l *Lexer) scanString() Token {
	startLine, startCol := l.line, l.col
	l.advance()
	var out strings.Builder
	for !l.eof() {
		r := l.peek()
		if r == '"' {
			l.advance()
			return Token{Type: TOKEN_STRING, Lexeme: "<string>", Literal: out.String(), Line: startLine, Column: startCol}
		}
		if r == '\\' {
			l.advance()
			if l.eof() {
				break
			}
			esc := l.peek()
			switch esc {
			case 'n':
				out.WriteByte('\n')
			case 'r':
				out.WriteByte('\r')
			case 't':
				out.WriteByte('\t')
			case '"':
				out.WriteByte('"')
			case '\\':
				out.WriteByte('\\')
			default:
				line, col := l.line, l.col
				l.advance()
				return Token{Type: TOKEN_ILLEGAL, Lexeme: "\\" + string(esc), Line: line, Column: col}
			}
			l.advance()
			continue
		}
		out.WriteRune(r)
		l.advance()
	}
	return Token{Type: TOKEN_ILLEGAL, Lexeme: "unterminated string", Line: startLine, Column: startCol}
}

func (l *Lexer) eof() bool { return l.pos >= len(l.input) }

func (l *Lexer) peek() rune {
	if l.eof() {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.pos:])
	return r
}

func (l *Lexer) peekNext() rune {
	if l.eof() {
		return 0
	}
	_, w := utf8.DecodeRuneInString(l.input[l.pos:])
	if l.pos+w >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.pos+w:])
	return r
}

func (l *Lexer) advance() rune {
	r, w := utf8.DecodeRuneInString(l.input[l.pos:])
	l.pos += w
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentPart(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

type (
	Stmt interface{ isStmt() }
	Expr interface{ isExpr() }
)

type (
	VarDecl struct {
		Name  string
		Value Expr
	}
	Assign struct {
		Name  string
		Value Expr
	}
	PrintStmt struct{ Expression Expr }
	Print     struct{ Value Expr }
	IfStmt    struct {
		Condition Expr
		Then      []Stmt
		Else      []Stmt
	}
)

func (VarDecl) isStmt()   {}
func (Assign) isStmt()    {}
func (PrintStmt) isStmt() {}
func (Print) isStmt()     {}
func (IfStmt) isStmt()    {}

type (
	ExprStmt struct{ Expression Expr }
	StrLit   struct{ Value string }
	Ident    struct{ Name string }
	Binary   struct {
		Left     Expr
		Operator TokenType
		Right    Expr
	}
)

func (StrLit) isExpr()   {}
func (Ident) isExpr()    {}
func (Binary) isExpr()   {}
func (ExprStmt) isStmt() {}

func (p *Parser) peekN(n int) Token {
	if p.current+n >= len(p.tokens) {
		return Token{Type: TOKEN_EOF}
	}
	return p.tokens[p.current+n]
}

type Parser struct {
	tokens  []Token
	current int
	errs    []error
}

func NewParser(tokens []Token) *Parser { return &Parser{tokens: tokens} }

func (p *Parser) parse() ([]Stmt, []error) {
	var stmts []Stmt
	p.current = 0

	for !p.isAtEnd() {
		for p.match(TOKEN_NEWLINE, TOKEN_SEMI) {
		}
		if p.isAtEnd() {
			break
		}

		st, err := p.statement()
		if err != nil {
			p.errs = append(p.errs, err)
			p.synchronize()
			continue
		}
		stmts = append(stmts, st)
		p.consumeTerminators()
	}
	return stmts, p.errs
}

func (p *Parser) statement() (Stmt, error) {
	if p.match(TOKEN_IF) {
		return p.ifStatement()
	}
	if p.match(TOKEN_LET) {
		return p.varDecl()
	}
	if p.check(TOKEN_PRINT) {
		return p.printCall()
	}
	if p.check(TOKEN_IDENT) {
		nameTok := p.advance()
		if !p.match(TOKEN_ASSIGN) {
			return nil, p.errorAt(nameTok, "expected '=' after identifier")
		}
		ex, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &Assign{Name: nameTok.Lexeme, Value: ex}, nil
	}
	return nil, p.errorHere("unexpected statement")
}

func (p *Parser) ifStatement() (Stmt, error) {
	p.consume(TOKEN_LPAREN, "expected '(' after 'if'")
	condition, err := p.expr()
	if err != nil {
		return nil, err
	}
	p.consume(TOKEN_RPAREN, "expected ')' after if condition")

	if !p.match(TOKEN_LBRACE) {
		return nil, p.errorHere("expected '{' before then branch")
	}
	thenBranch, err := p.block()
	if err != nil {
		return nil, err
	}

	var elseBranch []Stmt
	if p.match(TOKEN_ELSE) {
		if !p.match(TOKEN_LBRACE) {
			return nil, p.errorHere("expected '{' before else branch")
		}
		elseBranch, err = p.block()
		if err != nil {
			return nil, err
		}
	}

	return &IfStmt{
		Condition: condition,
		Then:      thenBranch,
		Else:      elseBranch,
	}, nil
}

func (p *Parser) varDecl() (Stmt, error) {
	nameTok := p.consume(TOKEN_IDENT, "expected identifier after 'let'")
	if nameTok == nil {
		return nil, p.lastErr()
	}
	if !p.match(TOKEN_ASSIGN) {
		return nil, p.errorHere("expected '=' after variable name")
	}
	ex, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &VarDecl{Name: nameTok.Lexeme, Value: ex}, nil
}

func (p *Parser) printCall() (Stmt, error) {
	kw := p.consume(TOKEN_PRINT, "internal error: expected 'print'")
	_ = kw
	p.consumeMust(TOKEN_LPAREN, "expected '(' after 'print'")
	ex, err := p.expr()
	if err != nil {
		return nil, err
	}
	p.consume(TOKEN_RPAREN, "expected ')' after expression")
	return &PrintStmt{Expression: ex}, nil
}

func (p *Parser) expr() (Expr, error) {
	return p.equality()
}

func (p *Parser) equality() (Expr, error) {
	expr, err := p.comparison()
	if err != nil {
		return nil, err
	}

	for p.match(TOKEN_EQUAL, TOKEN_NOTEQUAL) {
		operator := p.previous()
		right, err := p.comparison()
		if err != nil {
			return nil, err
		}
		expr = &Binary{Left: expr, Operator: operator.Type, Right: right}
	}

	return expr, nil
}

func (p *Parser) comparison() (Expr, error) {
	expr, err := p.term()
	if err != nil {
		return nil, err
	}

	for p.match(TOKEN_GREATER, TOKEN_GREATEREQUAL, TOKEN_LESS, TOKEN_LESSEQUAL) {
		operator := p.previous()
		right, err := p.term()
		if err != nil {
			return nil, err
		}
		expr = &Binary{Left: expr, Operator: operator.Type, Right: right}
	}

	return expr, nil
}

func (p *Parser) term() (Expr, error) {
	expr, err := p.factor()
	if err != nil {
		return nil, err
	}

	for p.match(TOKEN_PLUS, TOKEN_MINUS) {
		operator := p.previous()
		right, err := p.factor()
		if err != nil {
			return nil, err
		}
		expr = &Binary{Left: expr, Operator: operator.Type, Right: right}
	}

	return expr, nil
}

func (p *Parser) factor() (Expr, error) {
	expr, err := p.primary()
	if err != nil {
		return nil, err
	}

	for p.match(TOKEN_MULTIPLY, TOKEN_SLASH) {
		operator := p.previous()
		right, err := p.primary()
		if err != nil {
			return nil, err
		}
		expr = &Binary{Left: expr, Operator: operator.Type, Right: right}
	}

	return expr, nil
}

func (p *Parser) primary() (Expr, error) {
	if p.match(TOKEN_STRING) {
		t := p.previous()
		return &StrLit{Value: t.Literal.(string)}, nil
	}
	if p.match(TOKEN_NUMBER) {
		t := p.previous()
		return &StrLit{Value: t.Lexeme}, nil
	}
	if p.match(TOKEN_IDENT) {
		t := p.previous()
		return &Ident{Name: t.Lexeme}, nil
	}
	if p.match(TOKEN_LPAREN) {
		expr, err := p.expr()
		if err != nil {
			return nil, err
		}
		p.consume(TOKEN_RPAREN, "expected ')' after expression")
		return expr, nil
	}
	return nil, p.errorHere("expected expression")
}

func (p *Parser) block() ([]Stmt, error) {
	var statements []Stmt

	for !p.check(TOKEN_RBRACE) && !p.isAtEnd() {
		for p.match(TOKEN_NEWLINE, TOKEN_SEMI) {
		}
		if p.check(TOKEN_RBRACE) {
			break
		}

		stmt, err := p.statement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, stmt)

		p.consumeTerminators()
	}

	if !p.check(TOKEN_RBRACE) && !p.isAtEnd() {
		return nil, p.errorHere("expected '}' at end of block")
	}
	p.advance()
	return statements, nil
}

func (p *Parser) expressionStatement() (Stmt, error) {
	expr, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &ExprStmt{Expression: expr}, nil
}

func (p *Parser) consume(tt TokenType, msg string) *Token {
	if p.check(tt) {
		t := p.advance()
		return &t
	}
	p.errs = append(p.errs, p.errorHere(msg))
	return nil
}

func (p *Parser) consumeMust(tt TokenType, msg string) {
	if p.check(tt) {
		p.advance()
		return
	}
	p.errs = append(p.errs, p.errorHere(msg))
}

func (p *Parser) consumeTerminators() {
	for p.match(TOKEN_NEWLINE, TOKEN_SEMI) {
	}
}

func (p *Parser) match(types ...TokenType) bool {
	for _, tt := range types {
		if p.check(tt) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) check(tt TokenType) bool {
	if p.isAtEnd() {
		return false
	}
	return p.peek().Type == tt
}

func (p *Parser) advance() Token {
	if !p.isAtEnd() {
		p.current++
	}
	return p.previous()
}

func (p *Parser) isAtEnd() bool { return p.peek().Type == TOKEN_EOF }

func (p *Parser) peek() Token     { return p.tokens[p.current] }
func (p *Parser) previous() Token { return p.tokens[p.current-1] }

func (p *Parser) errorHere(msg string) error {
	t := p.peek()
	return fmt.Errorf("[line %d, column %d] %s", t.Line, t.Column, msg)
}

func (p *Parser) errorAt(t Token, msg string) error {
	return fmt.Errorf("[line %d, column %d] %s", t.Line, t.Column, msg)
}

func (p *Parser) lastErr() error {
	if len(p.errs) == 0 {
		return errors.New("parse error")
	}
	return p.errs[len(p.errs)-1]
}

func (p *Parser) synchronize() {
	for !p.isAtEnd() {
		if p.match(TOKEN_NEWLINE, TOKEN_SEMI) {
			return
		}
		p.advance()
	}
}

type Env struct{ vars map[string]string }

func NewEnv() *Env { return &Env{vars: make(map[string]string)} }

func (e *Env) Declare(name, val string) { e.vars[name] = val }

func (e *Env) Assign(name, val string) error {
	if _, ok := e.vars[name]; !ok {
		return fmt.Errorf("variable '%s' is not declared (use let)", name)
	}
	e.vars[name] = val
	return nil
}

func (e *Env) Get(name string) (string, bool) { v, ok := e.vars[name]; return v, ok }

func (p *Parser) execute(stmt Stmt, env *Env) (interface{}, error) {
	switch s := stmt.(type) {
	case *IfStmt:
		cond, err := eval(s.Condition, env)
		if err != nil {
			return nil, fmt.Errorf("in if condition: %v", err)
		}
		if cond == "true" {
			for _, stmt := range s.Then {
				if _, err := p.execute(stmt, env); err != nil {
					return nil, err
				}
			}
		} else if len(s.Else) > 0 {
			for _, stmt := range s.Else {
				if _, err := p.execute(stmt, env); err != nil {
					return nil, err
				}
			}
		}
		return nil, nil
	case *VarDecl:
		val, err := eval(s.Value, env)
		if err != nil {
			return nil, fmt.Errorf("in variable declaration: %v", err)
		}
		env.Declare(s.Name, val)
		return nil, nil
	case *Assign:
		val, err := eval(s.Value, env)
		if err != nil {
			return nil, fmt.Errorf("in assignment: %v", err)
		}
		if err := env.Assign(s.Name, val); err != nil {
			return nil, fmt.Errorf("in assignment: %v", err)
		}
		return nil, nil
	case *ExprStmt:
		return eval(s.Expression, env)
	case *PrintStmt:
		val, err := eval(s.Expression, env)
		if err != nil {
			return nil, err
		}
		fmt.Println(val)
		return nil, nil
	default:
		return nil, fmt.Errorf("unsupported statement type: %T", stmt)
	}
}

func isNumeric(s string) bool {
	s = strings.TrimSpace(s)
	_, err := strconv.Atoi(s)
	return err == nil
}

func eval(expr Expr, env *Env) (string, error) {
	switch e := expr.(type) {
	case *StrLit:
		return e.Value, nil
	case *Ident:
		val, ok := env.Get(e.Name)
		if !ok {
			return "", fmt.Errorf("unknown variable: %s", e.Name)
		}
		return val, nil
	case *Binary:
		left, err := eval(e.Left, env)
		if err != nil {
			return "", err
		}
		right, err := eval(e.Right, env)
		if err != nil {
			return "", err
		}

		switch e.Operator {
		case TOKEN_PLUS:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return strconv.Itoa(leftNum + rightNum), nil
			}
			return left + right, nil
		case TOKEN_MINUS:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return strconv.Itoa(leftNum - rightNum), nil
			}
			return "", errors.New("for operator minus you need use only digits")
		case TOKEN_MULTIPLY:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return strconv.Itoa(leftNum * rightNum), nil
			}
			return "", errors.New("for operator multiply you need use only digits")
		case TOKEN_SLASH:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				if rightNum == 0 {
					return "", errors.New("you can't devide ин zero")
				}
				return strconv.Itoa(leftNum / rightNum), nil
			}
			return "", errors.New("for operator devide you need use only digits")
		case TOKEN_EQUAL:
			return fmt.Sprintf("%t", left == right), nil
		case TOKEN_NOTEQUAL:
			return fmt.Sprintf("%t", left != right), nil
		case TOKEN_GREATER:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return fmt.Sprintf("%t", leftNum > rightNum), nil
			}
			return fmt.Sprintf("%t", left > right), nil
		case TOKEN_GREATEREQUAL:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return fmt.Sprintf("%t", leftNum >= rightNum), nil
			}
			return fmt.Sprintf("%t", left >= right), nil
		case TOKEN_LESS:
			return fmt.Sprintf("%t", left < right), nil
		case TOKEN_LESSEQUAL:
			return fmt.Sprintf("%t", left <= right), nil
		default:
			return "", fmt.Errorf("unsupported operator: %s", e.Operator)
		}
	default:
		return "", fmt.Errorf("unsupported expression type: %T", expr)
	}
}

func main() {
	args := os.Args[1:]
	var input string
	var err error

	if len(args) > 0 {
		data, err := os.ReadFile(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
			os.Exit(1)
		}
		input = string(data)
	} else {
		fmt.Println("Enter program (Ctrl+Z and Enter to finish):")
		input, err = readStdin()
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Input error: %v\n", err)
		os.Exit(1)
	}

	lexer := NewLexer(input)
	var tokens []Token
	for {
		tok := lexer.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == TOKEN_EOF {
			break
		}
	}

	parser := NewParser(tokens)
	stmts, errs := parser.parse()
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "Error: %v\n", e)
		}
		os.Exit(1)
	}

	env := NewEnv()
	for _, stmt := range stmts {
		_, err := parser.execute(stmt, env)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}

func readStdin() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	var result strings.Builder

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return "", fmt.Errorf("error reading input: %v", err)
		}
		result.WriteString(line)
	}

	return result.String(), nil
}
