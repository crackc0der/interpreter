package runtime

import (
	"errors"
	"fmt"
	"github.com/crackc0der/interpreter/lexer"
	"github.com/crackc0der/interpreter/parser"
	"strconv"
	"strings"
)

type Env struct{ vars map[string]string }

func NewEnv() *Env {
	return &Env{vars: make(map[string]string)}
}

func (e *Env) Declare(name, val string) {
	e.vars[name] = val
}

func (e *Env) Assign(name, val string) error {
	if _, ok := e.vars[name]; !ok {

		return fmt.Errorf("variable '%s' is not declared (use let)", name)
	}
	e.vars[name] = val
	return nil
}

func (e *Env) Get(name string) (string, bool) {
	v, ok := e.vars[name]
	return v, ok
}

func eval(expr parser.Expr, env *Env) (string, error) {
	switch e := expr.(type) {
	case *parser.StrLit:
		return e.Value, nil
	case *parser.Ident:
		val, ok := env.Get(e.Name)
		if !ok {
			return "", fmt.Errorf("unknown variable: %s", e.Name)
		}
		return val, nil
	case *parser.Binary:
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

func isNumeric(s string) bool {
	s = strings.TrimSpace(s)
	_, err := strconv.Atoi(s)
	return err == nil
}

func Execute(stmt parser.Stmt, env *Env) (interface{}, error) {
	switch s := stmt.(type) {
	case *parser.IfStmt:
		cond, err := eval(s.Condition, env)
		if err != nil {
			return nil, fmt.Errorf("in if condition: %v", err)
		}
		if cond == "true" {
			for _, stmt := range s.Then {
				if _, err := Execute(stmt, env); err != nil {
					return nil, err
				}
			}
		} else if len(s.Else) > 0 {
			for _, stmt := range s.Else {
				if _, err := Execute(stmt, env); err != nil {
					return nil, err
				}
			}
		}
		return nil, nil
	case *parser.VarDecl:
		val, err := eval(s.Value, env)
		if err != nil {
			return nil, fmt.Errorf("in variable declaration: %v", err)
		}
		env.Declare(s.Name, val)
		return nil, nil
	case *parser.Assign:
		val, err := eval(s.Value, env)
		if err != nil {
			return nil, fmt.Errorf("in assignment: %v", err)
		}
		if err := env.Assign(s.Name, val); err != nil {
			return nil, fmt.Errorf("in assignment: %v", err)
		}
		return nil, nil
	case *parser.ExprStmt:
		return eval(s.Expression, env)
	case *parser.PrintStmt:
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
