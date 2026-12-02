// What test/ast_kind.egg must print, from the Go code it ports.
package main

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
)

func main() {
	for k := ast.KindUnknown; k <= ast.KindCount; k++ {
		fmt.Println(int16(k), k.String())
	}
	fmt.Println("FirstAssignment", int16(ast.KindFirstAssignment))
	fmt.Println("LastAssignment", int16(ast.KindLastAssignment))
	fmt.Println("FirstCompoundAssignment", int16(ast.KindFirstCompoundAssignment))
	fmt.Println("LastCompoundAssignment", int16(ast.KindLastCompoundAssignment))
	fmt.Println("FirstReservedWord", int16(ast.KindFirstReservedWord))
	fmt.Println("LastReservedWord", int16(ast.KindLastReservedWord))
	fmt.Println("FirstKeyword", int16(ast.KindFirstKeyword))
	fmt.Println("LastKeyword", int16(ast.KindLastKeyword))
	fmt.Println("FirstFutureReservedWord", int16(ast.KindFirstFutureReservedWord))
	fmt.Println("LastFutureReservedWord", int16(ast.KindLastFutureReservedWord))
	fmt.Println("FirstTypeNode", int16(ast.KindFirstTypeNode))
	fmt.Println("LastTypeNode", int16(ast.KindLastTypeNode))
	fmt.Println("FirstPunctuation", int16(ast.KindFirstPunctuation))
	fmt.Println("LastPunctuation", int16(ast.KindLastPunctuation))
	fmt.Println("FirstToken", int16(ast.KindFirstToken))
	fmt.Println("LastToken", int16(ast.KindLastToken))
	fmt.Println("FirstLiteralToken", int16(ast.KindFirstLiteralToken))
	fmt.Println("LastLiteralToken", int16(ast.KindLastLiteralToken))
	fmt.Println("FirstTemplateToken", int16(ast.KindFirstTemplateToken))
	fmt.Println("LastTemplateToken", int16(ast.KindLastTemplateToken))
	fmt.Println("FirstBinaryOperator", int16(ast.KindFirstBinaryOperator))
	fmt.Println("LastBinaryOperator", int16(ast.KindLastBinaryOperator))
	fmt.Println("FirstStatement", int16(ast.KindFirstStatement))
	fmt.Println("LastStatement", int16(ast.KindLastStatement))
	fmt.Println("FirstNode", int16(ast.KindFirstNode))
	fmt.Println("FirstJSDocNode", int16(ast.KindFirstJSDocNode))
	fmt.Println("LastJSDocNode", int16(ast.KindLastJSDocNode))
	fmt.Println("FirstJSDocTagNode", int16(ast.KindFirstJSDocTagNode))
	fmt.Println("LastJSDocTagNode", int16(ast.KindLastJSDocTagNode))
	fmt.Println("FirstContextualKeyword", int16(ast.KindFirstContextualKeyword))
	fmt.Println("LastContextualKeyword", int16(ast.KindLastContextualKeyword))
	fmt.Println("LastUnaryOperator", int16(ast.KindLastUnaryOperator))
	fmt.Println("FirstTriviaToken", int16(ast.KindFirstTriviaToken))
	fmt.Println("LastTriviaToken", int16(ast.KindLastTriviaToken))
}
