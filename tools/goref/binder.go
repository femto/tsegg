// What test/binder.egg must print, from the Go code it ports:
// symbol tables (locals, exports, members) and BindDiagnostics produced by
// binder.BindSourceFile across TS and JS cases.
package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/binder"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

func dumpTable(label string, tbl ast.SymbolTable, depth int) {
	if len(tbl) == 0 {
		return
	}
	keys := make([]string, 0, len(tbl))
	for k := range tbl {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	indent := strings.Repeat("  ", depth)
	fmt.Printf("%s%s:\n", indent, label)
	for _, k := range keys {
		s := tbl[k]
		decls := make([]string, 0, len(s.Declarations()))
		for _, d := range s.Declarations() {
			decls = append(decls, fmt.Sprintf("%s[%d,%d]", d.Kind.String(), d.Pos(), d.End()))
		}
		expStr := ""
		if exp := s.ExportSymbol(); exp != nil {
			expStr = fmt.Sprintf(" exportFlags=%d", exp.Flags())
		}
		fmt.Printf("%s  |%s| flags=%d decls=%s%s\n", indent, ast.EscapeAllInternalSymbolNames(k), s.Flags(), strings.Join(decls, ","), expStr)
		dumpTable("members", s.Members(), depth+2)
		dumpTable("exports", s.Exports(), depth+2)
	}
}

func dumpContainers(n *ast.Node, depth int) {
	if locals := n.Locals(); len(locals) > 0 {
		fmt.Printf("%scontainer %s [%d,%d]\n", strings.Repeat("  ", depth), n.Kind.String(), n.Pos(), n.End())
		dumpTable("locals", locals, depth+1)
	}
	if n.Kind == ast.KindSourceFile && n.Symbol() != nil {
		dumpTable("file_exports", n.Symbol().Exports(), depth+1)
	}
	n.ForEachChild(func(c *ast.Node) bool {
		dumpContainers(c, depth+1)
		return false
	})
}

type bindCase struct {
	name       string
	fileName   string
	scriptKind core.ScriptKind
	text       string
}

func main() {
	cases := []bindCase{
		{
			name:       "variables functions blocks and merging",
			fileName:   "/vars.ts",
			scriptKind: core.ScriptKindTS,
			text:       "var a = 1; var a = 2; let b = 3;\nfunction f(x: number): void;\nfunction f(x: string): void;\nfunction f(x: any) { let b = 4; { const c = x; } }\ninterface I { a: number; }\ninterface I { b: string; }\n",
		},
		{
			name:       "class enum namespace merging",
			fileName:   "/class_ns.ts",
			scriptKind: core.ScriptKindTS,
			text:       "class C { static s = 1; p = 2; m() {} constructor(public q: number) {} }\nnamespace C { export const x = 3; }\nenum E { A, B }\nconst enum CE { X = 1 }\nnamespace CEOnly { export const enum K { V = 1 } }\n",
		},
		{
			name:       "external module exports and imports",
			fileName:   "/mod.ts",
			scriptKind: core.ScriptKindTS,
			text:       "import def, { a as b } from \"./x\";\nimport * as ns from \"./y\";\nexport const v = 1;\nexport function g() {}\nexport default class D {}\nexport * from \"./z\";\n",
		},
		{
			name:       "duplicate and strict mode diagnostics",
			fileName:   "/errors.ts",
			scriptKind: core.ScriptKindTS,
			text:       "export {};\nlet x = 1;\nlet x = 2;\nexport default 1;\nexport default 2;\nconst eval = 1;\ndelete x;\nwith ({}) {}\nlbl: const y = 1;\nclass K { #constructor() {} }\n",
		},
		{
			name:       "js commonjs and expando",
			fileName:   "/cjs.js",
			scriptKind: core.ScriptKindJS,
			text:       "function fn() {}\nfn.extra = 1;\nexports.foo = fn;\nclass J { constructor() { this.a = 1; } m() {} }\n",
		},
		{
			name:       "namespace re-export ancestor chain",
			fileName:   "/ns_reexport.ts",
			scriptKind: core.ScriptKindTS,
			text:       "type T = number;\nnamespace Outer {\n  namespace A { export { T }; }\n  namespace Scope {\n    const T = 1;\n    namespace N { export { A }; }\n  }\n}\n",
		},
	}

	for _, tc := range cases {
		fmt.Printf("=== %s\n", tc.name)
		opts := ast.SourceFileParseOptions{FileName: tspath.RootedFilePath(tc.fileName)}
		file := parser.ParseSourceFile(opts, tc.text, tc.scriptKind)
		binder.BindSourceFile(file)
		dumpContainers(file.AsNode(), 0)
		fmt.Printf("symbolCount=%d\n", file.SymbolCount)
		for _, d := range file.BindDiagnostics() {
			fmt.Printf("bind_error %d [%d,%d) %s\n", d.Code(), d.Pos(), d.End(), d.Localize(locale.Default))
			for _, r := range d.RelatedInformation() {
				fmt.Printf("  related %d [%d,%d) %s\n", r.Code(), r.Pos(), r.End(), r.Localize(locale.Default))
			}
		}
	}
}
