// What test/binder_resolvers.egg must print, from the Go code it ports:
// NameResolver.Resolve and ReferenceResolver methods across TS scopes,
// namespaces, enums, imports, type parameters, and error cases.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/binder"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

func fmtNode(n *ast.Node) string {
	if n == nil {
		return "nil"
	}
	return fmt.Sprintf("%s[%d,%d]", n.Kind.String(), n.Pos(), n.End())
}

func fmtSym(s *ast.Symbol) string {
	if s == nil {
		return "nil"
	}
	return fmt.Sprintf("%s(flags=%d,vd=%s)", s.Name(), s.Flags(), fmtNode(s.ValueDeclaration()))
}

func collectIdentifiers(n *ast.Node, out *[]*ast.Node) {
	if n.Kind == ast.KindIdentifier {
		*out = append(*out, n)
	}
	n.ForEachChild(func(c *ast.Node) bool {
		collectIdentifiers(c, out)
		return false
	})
}

func main() {
	src := strings.Join([]string{
		`import { val } from "./m";`,
		`import type { TOnly } from "./t";`,
		`export const expVar = 1;`,
		`export function expFn() { return expVar; }`,
		`export default function defFn() { return defFn; }`,
		`namespace NS {`,
		`  export let x = 1;`,
		`  export function g() { return x + val; }`,
		`}`,
		`enum E { A = 1, B = A }`,
		`function fn<T>(p: T): T {`,
		`  const local = arguments;`,
		`  const c = 1 as const;`,
		`  const fe = function inner() { return inner; };`,
		`  return p;`,
		`}`,
		`type Unwrap<X> = X extends Promise<infer U> ? U : U;`,
		`class Box<T> {`,
		`  static bad: T;`,
		`  val: T;`,
		`  [foo<T>()]() {}`,
		`}`,
		`type UseTypeOnly = TOnly;`,
		`const refTypeOnly = TOnly;`,
	}, "\n") + "\n"

	opts := ast.SourceFileParseOptions{FileName: tspath.RootedFilePath("/res.ts")}
	file := parser.ParseSourceFile(opts, src, core.ScriptKindTS)
	binder.BindSourceFile(file)

	var idents []*ast.Node
	collectIdentifiers(file.AsNode(), &idents)

	var errs []string
	nr := &binder.NameResolver{
		CompilerOptions: core.EmptyCompilerOptions,
		Error: func(loc *ast.Node, msg *diagnostics.Message, args ...any) *ast.Diagnostic {
			errs = append(errs, fmt.Sprintf("err %d at %s", msg.Code(), fmtNode(loc)))
			return nil
		},
	}
	rr := binder.NewReferenceResolver(core.EmptyCompilerOptions, binder.ReferenceResolverHooks{})

	fmt.Println("=== NameResolver.Resolve (Value|Type|Namespace|Alias)")
	meaning := ast.SymbolFlagsValue | ast.SymbolFlagsType | ast.SymbolFlagsNamespace | ast.SymbolFlagsAlias
	for _, id := range idents {
		errs = errs[:0]
		s := nr.Resolve(id, id.Text(), meaning, diagnostics.Cannot_find_name_0, false, false)
		errStr := ""
		if len(errs) > 0 {
			errStr = " " + strings.Join(errs, "; ")
		}
		fmt.Printf("  %s[%d,%d] -> %s%s\n", id.Text(), id.Pos(), id.End(), fmtSym(s), errStr)
	}

	fmt.Println("=== ReferenceResolver")
	for _, id := range idents {
		ec0 := rr.GetReferencedExportContainer(id, false)
		ec1 := rr.GetReferencedExportContainer(id, true)
		imp := rr.GetReferencedImportDeclaration(id)
		vd := rr.GetReferencedValueDeclaration(id)
		vds := rr.GetReferencedValueDeclarations(id)
		if ec0 != nil || ec1 != nil || imp != nil || vd != nil || len(vds) > 0 {
			var vdStrs []string
			for _, d := range vds {
				vdStrs = append(vdStrs, fmtNode(d))
			}
			fmt.Printf("  %s[%d,%d] ec0=%s ec1=%s imp=%s vd=%s vds=[%s]\n",
				id.Text(), id.Pos(), id.End(),
				fmtNode(ec0), fmtNode(ec1), fmtNode(imp), fmtNode(vd),
				strings.Join(vdStrs, ","))
		}
	}
}
