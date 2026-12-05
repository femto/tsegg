// What test/ast_diagnostic.egg must print, from the Go code it ports:
// ast.Diagnostic (diagnostic.go) and the operator precedences
// (precedence.go).
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
)

func show(name string, d *ast.Diagnostic) {
	fmt.Printf("%s: [%d,%d) len=%d code=%d cat=%s key=%s args=%s unnecessary=%v deprecated=%v noemit=%v source=%s\n  %s\n",
		name, d.Pos(), d.End(), d.Len(), d.Code(), d.Category().Name(), d.MessageKey(), strings.Join(d.MessageArgs(), "|"),
		d.ReportsUnnecessary(), d.ReportsDeprecated(), d.SkippedOnNoEmit(), d.Source(), d.Localize(locale.Default))
	for _, c := range d.MessageChain() {
		fmt.Printf("  chain: %d %s\n", c.Code(), c.Localize(locale.Default))
	}
	for _, r := range d.RelatedInformation() {
		fmt.Printf("  related: [%d,%d) %d %s\n", r.Pos(), r.End(), r.Code(), r.Localize(locale.Default))
	}
}

func main() {
	d := ast.NewDiagnostic(nil, core.NewTextRange(3, 7), diagnostics.X_0_expected, "{")
	r1 := ast.NewDiagnostic(nil, core.NewTextRange(1, 1), diagnostics.The_parser_expected_to_find_a_1_to_match_the_0_token_here, "{", "}")
	d.AddRelatedInfo(r1)
	other := ast.NewDiagnostic(nil, core.NewTextRange(9, 12), diagnostics.Property_assignment_expected)
	d.AddRelatedInfo(nil)
	d.AddRelatedInfo(other)
	show("d", d)
	c := ast.NewDiagnosticChain(d, diagnostics.Cannot_find_name_0, "x")
	show("chain", c)
	c2 := ast.NewDiagnosticChain(nil, diagnostics.Cannot_find_name_0, "y")
	show("chain nil", c2)
	cc := ast.NewCompilerDiagnostic(diagnostics.X_0_is_declared_but_its_value_is_never_read, "z")
	cc.SetSkippedOnNoEmit()
	cc.SetCategory(diagnostics.CategoryWarning)
	cc.SetLocation(core.NewTextRange(5, 6))
	show("compiler", cc)
	ext := ast.NewExternalDiagnostic(nil, core.NewTextRange(0, 2), "vue", diagnostics.CategorySuggestion, 42, "external text")
	show("external", ext)
	cl := d.Clone()
	cl.AddRelatedInfo(c2)
	show("clone", cl)
	show("d again", d)
	m := ast.NewDiagnostic(nil, core.NewTextRange(0, 0), diagnostics.Cannot_find_name_0, "a")
	m.SetMessageChain([]*ast.Diagnostic{c2, other})
	m.AddMessageChain(cc)
	m.AddMessageChain(nil)
	show("chains", m)
	fmt.Println("repopulate none", m.RepopulateInfo() == nil)
	m.SetRepopulateInfo(&ast.RepopulateDiagnosticInfo{Kind: ast.RepopulateModuleNotFound, ModuleReference: "mod", Mode: core.ResolutionModeESM, PackageName: "pkg"})
	mc := m.Clone()
	for _, x := range []*ast.Diagnostic{m, mc} {
		info := x.RepopulateInfo()
		fmt.Println("repopulate", info.Kind, info.ModuleReference, int32(info.Mode), info.PackageName)
	}
	for flags := ast.OperatorPrecedenceFlags(0); flags <= 2; flags++ {
		var b strings.Builder
		for k := ast.Kind(0); k < ast.KindCount; k++ {
			fmt.Fprintf(&b, "%d,", ast.GetOperatorPrecedence(k, ast.KindPlusToken, flags))
		}
		fmt.Println("node", flags, b.String())
	}
	var b strings.Builder
	for k := ast.Kind(0); k < ast.KindCount; k++ {
		fmt.Fprintf(&b, "%d,", ast.GetOperatorPrecedence(ast.KindBinaryExpression, k, 0))
	}
	fmt.Println("binary", b.String())
}
