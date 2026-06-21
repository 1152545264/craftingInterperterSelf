package interpreter

import (
	"CraftingInterpreter/ast"
	"CraftingInterpreter/env"
	"fmt"
	"io"
)

type runtimeError struct {
	token ast.Token
	msg   string
}

func (r runtimeError) Error() string {
	return fmt.Sprintf("%s\n[line %d]", r.msg, r.token.Line)
}

type Interpreter struct {
	// current execution environment
	environment *env.Environment
	// global variables
	globals *env.Environment
	//standard output
	stdOut io.Writer
	//standard error
	stdErr io.Writer
	// map of "stringified" expression to depth where to find the local.
	// we cannot use the ast.Expr as the key directly, because CallExpr
	// is an unhashable type (it has a field that is a slice).
	locals map[string]int
}
