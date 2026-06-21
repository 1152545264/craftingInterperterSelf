package ast

type Stmt interface {
	Accept(visitor StmtVisitor) any
	StartLine() int
	EndLine() int
}

type BlockStmt struct {
	Statements []Stmt
}

func (b BlockStmt) StartLine() int {
	// TODO: implement me
	panic("implement me")
}

func (b BlockStmt) EndLine() int {
	// TODO: implement me
	panic("implement me")
}

func (b BlockStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitBlockStmt(b)
}

type Field struct {
	Name  Token
	Value Expr
	Type  Type
}

type ClassStmt struct {
	Name       Token
	SuperClass *VariableExpr
	Init       *FunctionStmt
	Methods    []FunctionStmt
	Fields     []Field
	LineStart  int
	LineEnd    int
}

func (c ClassStmt) StartLine() int {
	return c.LineStart
}

func (c ClassStmt) EndLine() int {
	return c.LineEnd
}

func (c ClassStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitClassStmt(c)
}

type ExpressionStmt struct {
	Expr Expr
}

func (e ExpressionStmt) StartLine() int {
	// TODO: implement me
	panic("implement me")
}

func (e ExpressionStmt) EndLine() int {
	// TODO: implement me
	panic("implement me")
}

func (e ExpressionStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitExpressionStmt(e)
}

type FunctionStmt struct {
	Name       Token
	Params     []Param
	Body       []Stmt
	ReturnType Type
}

func (f FunctionStmt) StartLine() int {
	// TODO implement me
	panic("implement me")
}

func (f FunctionStmt) EndLine() int {
	// TODO implement me
	panic("implement me")
}

func (f FunctionStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitFunctionStmt(f)
}

type IfStmt struct {
	Condition  Expr
	ThenBranch Stmt
	ElseBranch Stmt
}

func (b IfStmt) StartLine() int {
	// TODO implement me
	panic("implement me")
}

func (b IfStmt) EndLine() int {
	// TODO implement me
	panic("implement me")
}

func (b IfStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitIfStmt(b)
}

type PrintStmt struct {
	Expr Expr
}

func (b PrintStmt) StartLine() int {
	// TODO implement me
	panic("implement me")
}

func (b PrintStmt) EndLine() int {
	// TODO implement me
	panic("implement me")
}

func (b PrintStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitPrintStmt(b)
}

type ReturnStmt struct {
	Keyword Token
	Value   Expr
}

func (b ReturnStmt) StartLine() int {
	// TODO implement me
	panic("implement me")
}

func (b ReturnStmt) EndLine() int {
	// TODO implement me
	panic("implement me")
}

func (b ReturnStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitReturnStmt(b)
}

type WhileStmt struct {
	Condition Expr
	Body      Stmt
}

func (b WhileStmt) StartLine() int {
	// TODO implement me
	panic("implement me")
}

func (b WhileStmt) EndLine() int {
	// TODO implement me
	panic("implement me")
}

func (b WhileStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitWhileStmt(b)
}

type ContinueStmt struct {
}

func (b ContinueStmt) StartLine() int {
	// TODO implement me
	panic("implement me")
}

func (b ContinueStmt) EndLine() int {
	// TODO implement me
	panic("implement me")
}

func (b ContinueStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitContinueStmt(b)
}

type BreakStmt struct {
}

func (b BreakStmt) StartLine() int {
	// TODO implement me
	panic("implement me")
}

func (b BreakStmt) EndLine() int {
	// TODO implement me
	panic("implement me")
}

func (b BreakStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitBreakStmt(b)
}

type VarStmt struct {
	Name        Token
	Initializer Expr
	TypeDecl    Type
}

func (b VarStmt) StartLine() int {
	// TODO implement me
	panic("implement me")
}

func (b VarStmt) EndLine() int {
	// TODO implement me
	panic("implement me")
}

func (b VarStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitVarStmt(b)
}

type TypeDeclStmt struct {
	Name Token
	Base Type
}

func (b TypeDeclStmt) StartLine() int {
	// TODO implement me
	panic("implement me")
}

func (b TypeDeclStmt) EndLine() int {
	// TODO implement me
	panic("implement me")
}

func (b TypeDeclStmt) Accept(visitor StmtVisitor) any {
	return visitor.VisitTypeDeclStmt(b)
}

type StmtVisitor interface {
	VisitBlockStmt(stmt BlockStmt) any
	VisitClassStmt(stmt ClassStmt) any
	VisitExpressionStmt(stmt ExpressionStmt) any
	VisitFunctionStmt(stmt FunctionStmt) any
	VisitIfStmt(stmt IfStmt) any
	VisitPrintStmt(stmt PrintStmt) any
	VisitReturnStmt(stmt ReturnStmt) any
	VisitWhileStmt(stmt WhileStmt) any
	VisitContinueStmt(stmt ContinueStmt) any
	VisitBreakStmt(stmt BreakStmt) any
	VisitVarStmt(stmt VarStmt) any
	VisitTypeDeclStmt(stmt TypeDeclStmt) any
}
