// What test/parser.egg must print, from the Go code it ports: the trees and
// diagnostics parser.ParseSourceFile gives for test/parser_cases.txt.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

func hasText(k ast.Kind) bool {
	switch k {
	case ast.KindIdentifier, ast.KindPrivateIdentifier, ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral,
		ast.KindRegularExpressionLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return true
	}
	return false
}

func dump(n *ast.Node, depth int) {
	text := ""
	if hasText(n.Kind) {
		text = " |" + n.Text() + "|"
	}
	fmt.Printf("%s%s [%d,%d] %d%s\n", strings.Repeat("  ", depth), n.Kind.String(), n.Pos(), n.End(), n.Flags, text)
	n.ForEachChild(func(c *ast.Node) bool {
		dump(c, depth+1)
		return false
	})
}

func main() {
	data, err := os.ReadFile("../../test/parser_cases.txt")
	if err != nil {
		panic(err)
	}
	for _, c := range strings.Split(string(data), "=== ")[1:] {
		name, text, _ := strings.Cut(c, "\n")
		fmt.Printf("=== %s\n", name)
		opts := ast.SourceFileParseOptions{FileName: tspath.RootedFilePath("/" + strings.ReplaceAll(name, " ", "_") + ".ts")}
		file := parser.ParseSourceFile(opts, text, core.ScriptKindTS)
		dump(file.AsNode(), 0)
		for _, d := range file.Diagnostics() {
			fmt.Printf("error %d [%d,%d) %s\n", d.Code(), d.Pos(), d.End(), d.Localize(locale.Default))
			for _, r := range d.RelatedInformation() {
				fmt.Printf("  related %d [%d,%d) %s\n", r.Code(), r.Pos(), r.End(), r.Localize(locale.Default))
			}
		}
		fmt.Printf("nodes=%d identifiers=%d\n", file.NodeCount, file.IdentifierCount)
	}
}
