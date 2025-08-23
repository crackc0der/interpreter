package main

import (
	"bufio"
	"fmt"
	"github.com/crackc0der/interpreter/lexer"
	"github.com/crackc0der/interpreter/parser"
	"github.com/crackc0der/interpreter/runtime"
	"io"
	"os"
	"strings"
)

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

	psr := parser.NewParser(tokens)
	stmts, errs := psr.Parse()
	if len(errs) > 0 {
		for _, e := range errs {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", e)
		}
		os.Exit(1)
	}

	env := runtime.NewEnv()
	for _, stmt := range stmts {
		_, err := runtime.Execute(stmt, env)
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
