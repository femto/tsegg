// Reference output for test/checker_crossfile.egg: the semantic diagnostics
// of programs whose files import, export and share global declarations.
package main

import (
	"context"
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/compiler"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/tsoptions"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

func printDiags(kind string, ds []*ast.Diagnostic) {
	for _, d := range ds {
		where := ""
		if d.File() != nil {
			where = fmt.Sprintf(" %s(%d,%d)", d.File().FileName(), d.Pos(), d.End())
		}
		fmt.Printf("  %s TS%d%s: %s\n", kind, d.Code(), where, d.Localize(locale.Default))
	}
}

func main() {
	fs := vfstest.FromMap(map[string]string{
		"/m/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\", \"globals.ts\"] }",
		"/m/main.ts": "import { num, str as s, Point, Kind, make } from \"./lib\";\nimport def from \"./defaults\";\nimport * as ns from \"./lib\";\nimport type { Shape } from \"./types\";\nimport { nope } from \"./lib\";\nimport { x } from \"./missing\";\nimport { again, viaStar } from \"./reexports\";\nconst a: string = num;\nconst b: number = s;\nconst p: Point = { x: 1, y: 2 };\nconst q: ns.Point = make(3);\nconst k: Kind = Kind.B;\nconst d: number = def;\nconst sh: Shape = { kind: \"circle\", r: 1 };\nconst g: string = G;\nconst e: string = ns.num;\nconst r1: string = again;\nconst r2: string = viaStar;\n",
		"/m/lib.ts": "export const num = 1;\nconst internal = \"s\";\nexport { internal as str };\nexport interface Point { x: number; y: number; }\nexport enum Kind { A, B }\nexport function make(n: number): Point { return { x: n, y: n }; }\n",
		"/m/defaults.ts": "const value: string = \"d\";\nexport default value;\n",
		"/m/types.ts": "export type Shape = { kind: \"circle\"; r: number };\n",
		"/m/reexports.ts": "export { num as again } from \"./lib\";\nexport * from \"./more\";\n",
		"/m/more.ts": "export const viaStar = 5;\n",
		"/m/globals.ts": "declare var G: number;\nlet fromScript = G;\n",
		"/s/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"one.ts\", \"two.ts\"] }",
		"/s/one.ts": "function helper(n: number): string { return \"x\"; }\nconst useTwo: number = TWO;\n",
		"/s/two.ts": "const TWO = \"two\";\nconst r: number = helper(1);\n",
	}, tspath.CaseSensitive)
	ctx := context.Background()
	for _, config := range []string{"/m/tsconfig.json", "/s/tsconfig.json"} {
		fmt.Printf("=== %s\n", config)
		parsed, errs := tsoptions.GetParsedCommandLineOfConfigFile(tspath.RootedFilePath(config), &core.CompilerOptions{}, nil, fs, nil)
		if len(errs) > 0 {
			panic(errs[0].Localize(locale.Default))
		}
		host := compiler.NewCompilerHost(fs, tspath.RootedDirectoryPath(tspath.GetDirectoryPath(config)), nil, nil, nil)
		prog := compiler.NewProgram(compiler.ProgramOptions{Config: parsed, Host: host})
		printDiags("program", prog.GetProgramDiagnostics())
		prog.BindSourceFiles()
		for _, file := range prog.GetSourceFiles() {
			fmt.Printf("file %s\n", file.FileName())
			printDiags("syntactic", prog.GetSyntacticDiagnostics(ctx, file))
			printDiags("include", prog.GetIncludeProcessorDiagnostics(file))
			printDiags("semantic", prog.GetSemanticDiagnostics(ctx, file))
		}
	}
}
