// Reference output for test/compiler_program.egg: compiler.NewProgram over
// each config, printing its source files in order, its program diagnostics,
// and each file's syntactic, include-processor and (for files without
// imports) semantic diagnostics.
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
		"/a/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true }, \"files\": [\"main.ts\"] }",
		"/a/main.ts": "/// <reference path=\"./globals.d.ts\" />\nimport { u } from \"./util\";\nimport type { T } from \"./types\";\nimport \"./missing\";\nexport const m: T = u;\n",
		"/a/globals.d.ts": "declare var G: number;\n",
		"/a/util.ts": "import { d } from \"./dep\";\nexport const u = d;\n",
		"/a/dep.ts": "export const d = 1;\n",
		"/a/types.ts": "export type T = number;\n",
		"/b/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true }, \"include\": [\"src\"] }",
		"/b/src/x.ts": "import { s } from \"../shared/s\";\nexport const x = s;\n",
		"/b/src/y.ts": "import { x } from \"./x\";\nexport const y = x;\n",
		"/b/shared/s.ts": "export const s = 2;\n",
		"/c/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true }, \"files\": [\"a.js\", \"missing.ts\", \"c.ts\", \"img.png\"] }",
		"/c/a.js": "var a = 1;\n",
		"/c/c.ts": "/// <reference path=\"./c.ts\" />\n/// <reference path=\"./nope.ts\" />\n/// <reference path=\"./lib\" />\n/// <reference path=\"./other\" />\nlet c: number = 1;\n",
		"/c/lib.ts": "let fromLib = 1;\n",
		"/c/img.png": "x",
		"/d/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true }, \"files\": [\"bad.ts\", \"types.ts\"] }",
		"/d/bad.ts": "let x: number = \"s\";\nlet y = (1 +;\n",
		"/d/types.ts": "function f(n: string | undefined) {\n    if (n) {\n        const k: number = n;\n    }\n}\n",
		"/e/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"allowJs\": true, \"noEmit\": true }, \"files\": [\"m.ts\"] }",
		"/e/m.ts": "import { j } from \"./j\";\nimport * as p from \"pkg\";\nexport const m = j;\n",
		"/e/j.js": "export const j = 1;\n",
		"/e/node_modules/pkg/package.json": "{ \"name\": \"pkg\", \"types\": \"index.d.ts\" }",
		"/e/node_modules/pkg/index.d.ts": "export declare const p: number;\n",
		"/f/tsconfig.json":     "{ \"compilerOptions\": { \"noLib\": true, \"paths\": { \"@lib/*\": [\"./lib/*\"] } }, \"files\": [\"main.ts\"] }",
		"/f/main.ts":           "import { l } from \"@lib/l\";\nexport const m = l;\n",
		"/f/lib/l.ts":          "export const l = 1;\n",
		"/g/tsconfig.json":     "{ \"compilerOptions\": { \"noLib\": true, \"jsx\": \"react-jsx\" }, \"files\": [\"a.tsx\", \"b.tsx\"] }",
		"/g/a.tsx":             "let v = 1;\nlet w = <div />;\n",
		"/g/b.tsx":             "let v = 2;\n",
	}, tspath.CaseSensitive)
	ctx := context.Background()
	for _, config := range []string{"/a/tsconfig.json", "/b/tsconfig.json", "/c/tsconfig.json", "/d/tsconfig.json", "/e/tsconfig.json", "/f/tsconfig.json", "/g/tsconfig.json"} {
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
			if len(file.Imports()) == 0 && !ast.IsExternalModule(file) {
				printDiags("semantic", prog.GetSemanticDiagnostics(ctx, file))
			}
		}
	}
}
