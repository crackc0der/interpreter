package parser

import "github.com/crackc0der/interpreter/lexer"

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
