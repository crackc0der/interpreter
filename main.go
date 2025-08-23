package main

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/crackc0der/interpreter/lexer"
	"io"
	"os"
	"strconv"
	"strings"
)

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
		Operator lexer.TokenType
		Right    Expr
	}
)

func (StrLit) isExpr()   {}
func (Ident) isExpr()    {}
func (Binary) isExpr()   {}
func (ExprStmt) isStmt() {}

func (p *Parser) peekN(n int) lexer.Token {
	if p.current+n >= len(p.tokens) {
		return lexer.Token{Type: lexer.TokenEof}
	}
	return p.tokens[p.current+n]
}

type Parser struct {
	tokens  []lexer.Token
	current int
	errs    []error
}

func NewParser(tokens []lexer.Token) *Parser { return &Parser{tokens: tokens} }

func (p *Parser) parse() ([]Stmt, []error) {
	var stmts []Stmt
	p.current = 0

	for !p.isAtEnd() {
		for p.match(lexer.TokenNewline, lexer.TokenSemi) {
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
	if p.match(lexer.TokenIf) {
		return p.ifStatement()
	}
	if p.match(lexer.TokenLet) {
		return p.varDecl()
	}
	if p.check(lexer.TokenPrint) {
		return p.printCall()
	}
	if p.check(lexer.TokenIdent) {
		nameTok := p.advance()
		if !p.match(lexer.TokenAssign) {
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
	p.consume(lexer.TokenLparen, "expected '(' after 'if'")
	condition, err := p.expr()
	if err != nil {
		return nil, err
	}
	p.consume(lexer.TokenRparen, "expected ')' after if condition")

	if !p.match(lexer.TokenLbrace) {
		return nil, p.errorHere("expected '{' before then branch")
	}
	thenBranch, err := p.block()
	if err != nil {
		return nil, err
	}

	var elseBranch []Stmt
	if p.match(lexer.TokenElse) {
		if !p.match(lexer.TokenLbrace) {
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
	nameTok := p.consume(lexer.TokenIdent, "expected identifier after 'let'")
	if nameTok == nil {
		return nil, p.lastErr()
	}
	if !p.match(lexer.TokenAssign) {
		return nil, p.errorHere("expected '=' after variable name")
	}
	ex, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &VarDecl{Name: nameTok.Lexeme, Value: ex}, nil
}

func (p *Parser) printCall() (Stmt, error) {
	kw := p.consume(lexer.TokenPrint, "internal error: expected 'print'")
	_ = kw
	p.consumeMust(lexer.TokenLparen, "expected '(' after 'print'")
	ex, err := p.expr()
	if err != nil {
		return nil, err
	}
	p.consume(lexer.TokenRparen, "expected ')' after expression")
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

	for p.match(lexer.TokenEqual, lexer.TokenNotEqual) {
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

	for p.match(lexer.TokenGreater, lexer.TokenGreaterEqual, lexer.TokenLess, lexer.TokenLessEqual) {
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

	for p.match(lexer.TokenPlus, lexer.TokenMinus) {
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

	for p.match(lexer.TokenMultiply, lexer.TokenSlash) {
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
	if p.match(lexer.TokenString) {
		t := p.previous()
		return &StrLit{Value: t.Literal.(string)}, nil
	}
	if p.match(lexer.TokenNumber) {
		t := p.previous()
		return &StrLit{Value: t.Lexeme}, nil
	}
	if p.match(lexer.TokenIdent) {
		t := p.previous()
		return &Ident{Name: t.Lexeme}, nil
	}
	if p.match(lexer.TokenLparen) {
		expr, err := p.expr()
		if err != nil {
			return nil, err
		}
		p.consume(lexer.TokenRparen, "expected ')' after expression")
		return expr, nil
	}
	return nil, p.errorHere("expected expression")
}

func (p *Parser) block() ([]Stmt, error) {
	var statements []Stmt

	for !p.check(lexer.TokenRbrace) && !p.isAtEnd() {
		for p.match(lexer.TokenNewline, lexer.TokenSemi) {
		}
		if p.check(lexer.TokenRbrace) {
			break
		}

		stmt, err := p.statement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, stmt)

		p.consumeTerminators()
	}

	if !p.check(lexer.TokenRbrace) && !p.isAtEnd() {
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

func (p *Parser) consume(tt lexer.TokenType, msg string) *lexer.Token {
	if p.check(tt) {
		t := p.advance()
		return &t
	}
	p.errs = append(p.errs, p.errorHere(msg))
	return nil
}

func (p *Parser) consumeMust(tt lexer.TokenType, msg string) {
	if p.check(tt) {
		p.advance()
		return
	}
	p.errs = append(p.errs, p.errorHere(msg))
}

func (p *Parser) consumeTerminators() {
	for p.match(lexer.TokenNewline, lexer.TokenSemi) {
	}
}

func (p *Parser) match(types ...lexer.TokenType) bool {
	for _, tt := range types {
		if p.check(tt) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) check(tt lexer.TokenType) bool {
	if p.isAtEnd() {
		return false
	}
	return p.peek().Type == tt
}

func (p *Parser) advance() lexer.Token {
	if !p.isAtEnd() {
		p.current++
	}
	return p.previous()
}

func (p *Parser) isAtEnd() bool { return p.peek().Type == lexer.TokenEof }

func (p *Parser) peek() lexer.Token     { return p.tokens[p.current] }
func (p *Parser) previous() lexer.Token { return p.tokens[p.current-1] }

func (p *Parser) errorHere(msg string) error {
	t := p.peek()
	return fmt.Errorf("[line %d, column %d] %s", t.Line, t.Column, msg)
}

func (p *Parser) errorAt(t lexer.Token, msg string) error {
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
		if p.match(lexer.TokenNewline, lexer.TokenSemi) {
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
		case lexer.TokenPlus:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return strconv.Itoa(leftNum + rightNum), nil
			}
			return left + right, nil
		case lexer.TokenMinus:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return strconv.Itoa(leftNum - rightNum), nil
			}
			return "", errors.New("for operator minus you need use only digits")
		case lexer.TokenMultiply:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return strconv.Itoa(leftNum * rightNum), nil
			}
			return "", errors.New("for operator multiply you need use only digits")
		case lexer.TokenSlash:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				if rightNum == 0 {
					return "", errors.New("you can't devide ин zero")
				}
				return strconv.Itoa(leftNum / rightNum), nil
			}
			return "", errors.New("for operator devide you need use only digits")
		case lexer.TokenEqual:
			return fmt.Sprintf("%t", left == right), nil
		case lexer.TokenNotEqual:
			return fmt.Sprintf("%t", left != right), nil
		case lexer.TokenGreater:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return fmt.Sprintf("%t", leftNum > rightNum), nil
			}
			return fmt.Sprintf("%t", left > right), nil
		case lexer.TokenGreaterEqual:
			if isNumeric(left) && isNumeric(right) {
				leftNum, _ := strconv.Atoi(left)
				rightNum, _ := strconv.Atoi(right)
				return fmt.Sprintf("%t", leftNum >= rightNum), nil
			}
			return fmt.Sprintf("%t", left >= right), nil
		case lexer.TokenLess:
			return fmt.Sprintf("%t", left < right), nil
		case lexer.TokenLessEqual:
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
			_, _ = fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
			os.Exit(1)
		}
		input = string(data)
	} else {
		fmt.Println("Enter program (Ctrl+Z and Enter to finish):")
		input, err = readStdin()
	}

	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Input error: %v\n", err)
		os.Exit(1)
	}

	lex := lexer.NewLexer(input)
	var tokens []lexer.Token
	for {
		tok := lex.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == lexer.TokenEof {
			break
		}
	}

	parser := NewParser(tokens)
	stmts, errs := parser.parse()
	if len(errs) > 0 {
		for _, e := range errs {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", e)
		}
		os.Exit(1)
	}

	env := NewEnv()
	for _, stmt := range stmts {
		_, err := parser.execute(stmt, env)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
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
