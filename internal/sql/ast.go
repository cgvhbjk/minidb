package sql

type Statement interface {
	statementNode()
}

type CreateTableStmt struct {
	Table   string
	Columns []ColumnDef
}

type ColumnDef struct {
	Name string
	Type string
}

type InsertStmt struct {
	Table  string
	Values []Expr
}

type SelectStmt struct {
	Columns []string // ["*"] for SELECT *
	Table   string
	Where   Expr // nil if no WHERE clause
}

type Expr interface {
	exprNode()
}

type BinaryExpr struct {
	Left  Expr
	Op    string
	Right Expr
}

type IdentExpr struct {
	Name string
}

type LiteralExpr struct {
	Value string
}

func (*CreateTableStmt) statementNode() {}
func (*InsertStmt) statementNode()      {}
func (*SelectStmt) statementNode()      {}

func (*BinaryExpr) exprNode()  {}
func (*IdentExpr) exprNode()   {}
func (*LiteralExpr) exprNode() {}
