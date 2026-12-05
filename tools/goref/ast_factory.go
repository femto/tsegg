// What test/ast_factory.egg must print, from the Go code it ports: nodes
// made by ast.NodeFactory, walked with ForEachChild, with Name(),
// Modifiers(), the Is* functions and the kind guards.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
)

func dump(n *ast.Node, depth int) {
	name := "-"
	if nm := n.Name(); nm != nil {
		name = nm.Kind.String()
	}
	mods := "-"
	if m := n.Modifiers(); m != nil {
		mods = fmt.Sprintf("%d/%d", len(m.Nodes), m.ModifierFlags)
	}
	fmt.Printf("%s%s [%d,%d] flags=%d name=%s mods=%s\n", strings.Repeat("  ", depth), n.Kind.String(), n.Pos(), n.End(), n.Flags, name, mods)
	n.ForEachChild(func(c *ast.Node) bool {
		dump(c, depth+1)
		return false
	})
}

func main() {
	f := ast.NewNodeFactory(ast.NodeFactoryHooks{})
	x := f.NewIdentifier("x")
	x.Loc = core.NewTextRange(0, 1)
	num := f.NewNumericLiteral("42", ast.TokenFlagsScientific|ast.TokenFlagsUnterminated|ast.TokenFlagsHexSpecifier)
	fmt.Println("numeric flags", num.AsNumericLiteral().TokenFlags)
	plus := f.NewToken(ast.KindPlusToken)
	bin := f.NewBinaryExpression(nil, x, nil, plus, num)
	bin.Loc = core.NewTextRange(0, 6)
	trueKw := f.NewToken(ast.KindTrueKeyword)
	anyKw := f.NewToken(ast.KindAnyKeyword)
	eof := f.NewToken(ast.KindEndOfFile)
	y := f.NewIdentifier("y")
	pae := f.NewPropertyAccessExpression(bin, f.NewToken(ast.KindQuestionDotToken), y, ast.NodeFlagsOptionalChain|ast.NodeFlagsAmbient)
	ret := f.NewReturnStatement(pae)
	block := f.NewBlock(f.NewNodeList([]*ast.Node{ret, f.NewExpressionStatement(trueKw)}), true)
	ifs := f.NewIfStatement(trueKw, block, nil)
	param := f.NewParameterDeclaration(nil, nil, f.NewIdentifier("p"), nil, anyKw, nil)
	params := f.NewNodeList([]*ast.Node{param})
	params.Loc = core.NewTextRange(10, 20)
	mods := f.NewModifierList([]*ast.Node{f.NewToken(ast.KindExportKeyword), f.NewToken(ast.KindAsyncKeyword)})
	fn := f.NewFunctionDeclaration(mods, nil, f.NewIdentifier("g"), nil, params, nil, nil, f.NewBlock(f.NewNodeList([]*ast.Node{ifs}), false))
	forOf := f.NewForInOrOfStatement(ast.KindForOfStatement, nil, f.NewIdentifier("i"), f.NewIdentifier("xs"), f.NewEmptyStatement())
	alias := f.NewJSTypeAliasDeclaration(nil, f.NewIdentifier("T"), nil, f.NewToken(ast.KindStringKeyword))
	tagFirst := f.NewJSDocParameterOrPropertyTag(ast.KindJSDocParameterTag, f.NewIdentifier("param"), f.NewIdentifier("a"), false, f.NewJSDocTypeExpression(f.NewToken(ast.KindNumberKeyword)), true, nil)
	tagLast := f.NewJSDocParameterOrPropertyTag(ast.KindJSDocPropertyTag, f.NewIdentifier("param"), f.NewIdentifier("b"), true, f.NewJSDocTypeExpression(f.NewToken(ast.KindNumberKeyword)), false, nil)
	tmpl := f.NewTemplateHead("a", "a", ast.TokenFlagsUnterminated|ast.TokenFlagsScientific)
	fmt.Println("template flags", tmpl.AsTemplateHead().TemplateFlags)
	call := f.NewCallExpression(y, nil, nil, f.NewNodeList([]*ast.Node{x}), ast.NodeFlagsOptionalChain|ast.NodeFlagsLet)
	for _, n := range []*ast.Node{fn, forOf, alias, tagFirst, tagLast, call, eof} {
		dump(n, 0)
	}
	fmt.Println("is", ast.IsIfStatement(ifs), ast.IsIfStatement(fn), ast.IsForOfStatement(forOf), ast.IsForInStatement(forOf),
		ast.IsJSTypeAliasDeclaration(alias), ast.IsTypeAliasDeclaration(alias), ast.IsKeywordExpression(trueKw), ast.IsKeywordTypeNode(anyKw),
		ast.IsToken(plus), ast.IsToken(trueKw), ast.IsJSDocParameterTag(tagFirst), ast.IsJSDocPropertyTag(tagFirst))
	fmt.Println("trailing comma", params.HasTrailingComma(), block.AsBlock().Statements.HasTrailingComma())
	fmt.Println("counts", f.NodeCount(), f.TextCount())
	guards := []func(ast.Kind) bool{ast.IsTokenKind, ast.IsKeywordKind, ast.IsModifierKind, ast.IsKeywordTypeKind, ast.IsLiteralKind,
		ast.IsPunctuationKind, ast.IsTriviaKind, ast.IsBinaryOperator, ast.IsAssignmentOperator, ast.IsPrefixUnaryOperator, ast.IsJSDocNodeKind}
	for _, g := range guards {
		var b strings.Builder
		for k := ast.Kind(0); k < ast.KindCount; k++ {
			if g(k) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
		fmt.Println(b.String())
	}
}
