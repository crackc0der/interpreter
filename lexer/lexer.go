package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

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
		if tok.Type == TokenEof {
			break
		}
	}
}

func (l *Lexer) NextToken() Token {
	for {
		if l.eof() {
			return Token{Type: TokenEof, Lexeme: "", Line: l.line, Column: l.col}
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
			return Token{Type: TokenNewline, Lexeme: "\n", Line: line, Column: col}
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

			return Token{Type: TokenNumber, Lexeme: numStr, Line: line, Column: col}
		}

		switch r {
		case '=':
			line, col := l.line, l.col
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{Type: TokenEqual, Lexeme: "==", Line: line, Column: col}
			}
			return Token{Type: TokenAssign, Lexeme: "=", Line: line, Column: col}
		case '!':
			line, col := l.line, l.col
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{Type: TokenNotEqual, Lexeme: "!=", Line: line, Column: col}
			}
			return Token{Type: TokenIllegal, Lexeme: "!", Line: line, Column: col}
		case '>':
			line, col := l.line, l.col
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{Type: TokenGreaterEqual, Lexeme: ">=", Line: line, Column: col}
			}
			return Token{Type: TokenGreater, Lexeme: ">", Line: line, Column: col}
		case '<':
			line, col := l.line, l.col
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{Type: TokenLessEqual, Lexeme: "<=", Line: line, Column: col}
			}
			return Token{Type: TokenLess, Lexeme: "<", Line: line, Column: col}
		case '(':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TokenLparen, Lexeme: "(", Line: line, Column: col}
		case ')':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TokenRparen, Lexeme: ")", Line: line, Column: col}
		case '+':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TokenPlus, Lexeme: "+", Line: line, Column: col}
		case '-':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TokenMinus, Lexeme: "-", Line: line, Column: col}
		case '*':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TokenMultiply, Lexeme: "*", Line: line, Column: col}
		case '/':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TokenSlash, Lexeme: "/", Line: line, Column: col}
		case '{':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TokenLbrace, Lexeme: "{", Line: line, Column: col}
		case '}':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TokenRbrace, Lexeme: "}", Line: line, Column: col}
		case ';':
			line, col := l.line, l.col
			l.advance()
			return Token{Type: TokenSemi, Lexeme: ";", Line: line, Column: col}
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
		return Token{Type: TokenIllegal, Lexeme: lex, Line: line, Column: col}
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
	return Token{Type: TokenIdent, Lexeme: lex, Line: startLine, Column: startCol}
}

func (l *Lexer) scanString() Token {
	startLine, startCol := l.line, l.col
	l.advance()
	var out strings.Builder
	for !l.eof() {
		r := l.peek()
		if r == '"' {
			l.advance()
			return Token{Type: TokenString, Lexeme: "<string>", Literal: out.String(), Line: startLine, Column: startCol}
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
				return Token{Type: TokenIllegal, Lexeme: "\\" + string(esc), Line: line, Column: col}
			}
			l.advance()
			continue
		}
		out.WriteRune(r)
		l.advance()
	}
	return Token{Type: TokenIllegal, Lexeme: "unterminated string", Line: startLine, Column: startCol}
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
