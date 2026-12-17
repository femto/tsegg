package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/diagnosticwriter"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

func esc(s string) string {
	return strings.ReplaceAll(s, "\x1b", "\\e")
}

func main() {
	opts := &diagnosticwriter.FormattingOptions{
		Locale:           locale.Default,
		CaseSensitivity:  tspath.CaseSensitive,
		CurrentDirectory: "/repo",
		NewLine:          "\n",
	}

	textA := "\tconst x = \"😀\";\nconst y: number = bad;\nline3\nline4\nline5\nline6\nline7\n"
	sfA := parser.ParseSourceFile(ast.SourceFileParseOptions{
		FileName: "/repo/src/a.ts",
	}, textA, core.ScriptKindTS)

	textB := "export const z = 1;\n"
	sfB := parser.ParseSourceFile(ast.SourceFileParseOptions{
		FileName: "/repo/src/b.ts",
	}, textB, core.ScriptKindTS)

	// 1. Single-line error with tab + UTF-16 emoji + message chain + related info
	chain2 := ast.NewCompilerDiagnostic(diagnostics.Identifier_expected)
	chain1 := ast.NewDiagnosticChain(chain2, diagnostics.X_0_expected, ";")
	rel := ast.NewDiagnostic(sfB, core.NewTextRange(13, 14), diagnostics.Identifier_expected)
	d1 := ast.NewDiagnostic(sfA, core.NewTextRange(12, 16), diagnostics.Type_0_is_not_assignable_to_type_1, "string", "number")
	d1.SetMessageChain([]*ast.Diagnostic{chain1})
	d1.SetRelatedInfo([]*ast.Diagnostic{rel})

	// 2. Zero-length span on line 2
	d2 := ast.NewDiagnostic(sfA, core.NewTextRange(35, 35), diagnostics.X_0_expected, ";")

	// 3. Multi-line span (> 5 lines -> ellipsis)
	d3 := ast.NewDiagnostic(sfA, core.NewTextRange(18, len(textA)-2), diagnostics.Unexpected_token)

	// 4. Global error (no file)
	dGlobal := ast.NewCompilerDiagnostic(diagnostics.Cannot_find_global_type_0, "Array")

	// 5. Binary file diagnostic (should omit snippet)
	dBin := ast.NewDiagnostic(sfB, core.NewTextRange(0, 5), diagnostics.File_appears_to_be_binary)

	// 6. Warning (not counted in error summary)
	dWarn := ast.NewDiagnostic(sfB, core.NewTextRange(0, 6), diagnostics.Identifier_expected)
	dWarn.SetCategory(diagnostics.CategoryWarning)

	// 7. Error in file B
	dB := ast.NewDiagnostic(sfB, core.NewTextRange(13, 14), diagnostics.Identifier_expected)

	fmt.Println("=== WriteFormatDiagnostics")
	var buf strings.Builder
	diagnosticwriter.WriteFormatDiagnostics(&buf, diagnosticwriter.FromASTDiagnostics([]*ast.Diagnostic{d1, dGlobal}), opts)
	fmt.Print(esc(buf.String()))

	fmt.Println("=== FormatDiagnosticsWithColorAndContext")
	buf.Reset()
	diagnosticwriter.FormatDiagnosticsWithColorAndContext(&buf, diagnosticwriter.FromASTDiagnostics([]*ast.Diagnostic{d1, d2, d3, dBin, dWarn}), opts)
	fmt.Print(esc(buf.String()))

	fmt.Println("=== WriteErrorSummaryText (0 errors)")
	buf.Reset()
	diagnosticwriter.WriteErrorSummaryText(&buf, diagnosticwriter.FromASTDiagnostics([]*ast.Diagnostic{dWarn}), opts)
	fmt.Printf("len=%d\n", buf.Len())

	fmt.Println("=== WriteErrorSummaryText (1 global)")
	buf.Reset()
	diagnosticwriter.WriteErrorSummaryText(&buf, diagnosticwriter.FromASTDiagnostics([]*ast.Diagnostic{dGlobal}), opts)
	fmt.Print(esc(buf.String()))

	fmt.Println("=== WriteErrorSummaryText (1 file)")
	buf.Reset()
	diagnosticwriter.WriteErrorSummaryText(&buf, diagnosticwriter.FromASTDiagnostics([]*ast.Diagnostic{d2}), opts)
	fmt.Print(esc(buf.String()))

	fmt.Println("=== WriteErrorSummaryText (2 in 1 file)")
	buf.Reset()
	diagnosticwriter.WriteErrorSummaryText(&buf, diagnosticwriter.FromASTDiagnostics([]*ast.Diagnostic{d1, d2}), opts)
	fmt.Print(esc(buf.String()))

	fmt.Println("=== WriteErrorSummaryText (multi-file)")
	buf.Reset()
	diagnosticwriter.WriteErrorSummaryText(&buf, diagnosticwriter.FromASTDiagnostics([]*ast.Diagnostic{dB, d1, d2}), opts)
	fmt.Print(esc(buf.String()))

	fmt.Println("=== Status & TryClearScreen")
	dWatch := ast.NewCompilerDiagnostic(diagnostics.Starting_compilation_in_watch_mode)
	buf.Reset()
	diagnosticwriter.FormatDiagnosticsStatusWithColorAndTime(&buf, "12:00:00", diagnosticwriter.WrapASTDiagnostic(dWatch), opts)
	fmt.Println(esc(buf.String()))
	buf.Reset()
	diagnosticwriter.FormatDiagnosticsStatusAndTime(&buf, "12:00:00", diagnosticwriter.WrapASTDiagnostic(dWatch), opts)
	fmt.Println(esc(buf.String()))
	buf.Reset()
	cleared := diagnosticwriter.TryClearScreen(&buf, diagnosticwriter.WrapASTDiagnostic(dWatch), &core.CompilerOptions{})
	fmt.Printf("cleared=%v out=%q\n", cleared, esc(buf.String()))
}
