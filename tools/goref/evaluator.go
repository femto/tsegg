// What test/evaluator.egg must print, from the Go code it ports:
// evaluator.NewEvaluator, AnyToString, and IsTruthy across arithmetic,
// bitwise, exponentiation, string/template, entity lookup, and flag propagation.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/evaluator"
	"github.com/microsoft/TypeScript/tsc/internal/jsnum"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

func fmtVal(v any) string {
	switch v := v.(type) {
	case nil:
		return "nil"
	case string:
		return fmt.Sprintf("str(%q)", v)
	case jsnum.Number:
		return fmt.Sprintf("num(%s)", v.String())
	case bool:
		return fmt.Sprintf("bool(%v)", v)
	case jsnum.PseudoBigInt:
		return fmt.Sprintf("bigint(%s)", v.String())
	default:
		return "unknown"
	}
}

func main() {
	exprs := []string{
		`+42`,
		`-42`,
		`~5`,
		`1 + 2 * 3 - 4 / 2`,
		`10 % 3`,
		`2 ** 10`,
		`(-2) ** 3`,
		`9 ** 0.5`,
		`2 ** 0.5`,
		`5 ** 33`,
		`10 ** -2`,
		`0.1 ** -308`,
		`2 ** -1023`,
		`2 ** -1024`,
		`2 ** -1074.75`,
		`(1 | 2) & 3 ^ 5`,
		`1 << 4`,
		`-16 >> 2`,
		`-1 >>> 0`,
		`("a" + "b") + "c"`,
		`"n=" + 42`,
		`1 + 2 + "x"`,
		"`hello ${A} and ${B} and ${flag} and ${big}`",
		"`bad ${unknown}`",
		`(1 + 2)`,
		`"one" as any`,
		`A + E.X`,
		`E["Y"] + "!"`,
		`1 / 0`,
		`(-1) ** (1 / 0)`,
		`0 ** 0`,
	}

	entityEval := func(expr *ast.Node, location *ast.Node) evaluator.Result {
		switch expr.Kind {
		case ast.KindIdentifier:
			switch expr.Text() {
			case "A":
				return evaluator.NewResult(jsnum.Number(10), false, false, false)
			case "B":
				return evaluator.NewResult("world", true, true, false)
			case "flag":
				return evaluator.NewResult(true, false, false, true)
			case "big":
				return evaluator.NewResult(jsnum.NewPseudoBigInt("12345678901234567890", false), false, false, false)
			}
		case ast.KindPropertyAccessExpression:
			if expr.Expression().Text() == "E" && expr.Name().Text() == "X" {
				return evaluator.NewResult(jsnum.Number(5), false, true, true)
			}
		case ast.KindElementAccessExpression:
			if expr.Expression().Text() == "E" {
				return evaluator.NewResult("elem", true, false, true)
			}
		}
		return evaluator.NewResult(nil, false, false, false)
	}

	evalDefault := evaluator.NewEvaluator(entityEval, 0)
	evalSkipAssert := evaluator.NewEvaluator(entityEval, ast.OEKTypeAssertions)

	src := strings.Join(exprs, ";\n") + ";\n"
	opts := ast.SourceFileParseOptions{FileName: tspath.RootedFilePath("/eval.ts")}
	file := parser.ParseSourceFile(opts, src, core.ScriptKindTS)

	fmt.Println("=== evaluate (skip=0)")
	for i, stmt := range file.Statements.Nodes {
		e := stmt.AsExpressionStatement().Expression
		r := evalDefault(e, e)
		fmt.Printf("  [%d] %s => val=%s str=%v other=%v ext=%v\n",
			i, exprs[i], fmtVal(r.Value), r.IsSyntacticallyString, r.ResolvedOtherFiles, r.HasExternalReferences)
	}

	fmt.Println("=== evaluate (skip=OEKTypeAssertions)")
	for i, text := range exprs {
		if text == `"one" as any` {
			eAssert := file.Statements.Nodes[i].AsExpressionStatement().Expression
			rAssert := evalSkipAssert(eAssert, eAssert)
			fmt.Printf("  %s => val=%s str=%v\n", text, fmtVal(rAssert.Value), rAssert.IsSyntacticallyString)
			break
		}
	}

	fmt.Println("=== AnyToString & IsTruthy")
	vals := []any{
		"",
		"abc",
		jsnum.Number(0),
		jsnum.NaN(),
		jsnum.Number(3.5),
		false,
		true,
		jsnum.PseudoBigInt{},
		jsnum.NewPseudoBigInt("42", true),
	}
	for _, v := range vals {
		fmt.Printf("  %s -> str=%q truthy=%v\n", fmtVal(v), evaluator.AnyToString(v), evaluator.IsTruthy(v))
	}
}
