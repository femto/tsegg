// Reference output for test/checker_libs.egg: the semantic and global
// diagnostics of programs checked with the bundled lib files (read into
// /libs). The lib files themselves have none; each file that has some is
// printed with them.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
			where = fmt.Sprintf(" %s(%d,%d)", strings.TrimPrefix(d.File().FileName().AsString(), "/libs/"), d.Pos(), d.End())
		}
		fmt.Printf("  %s TS%d%s: %s\n", kind, d.Code(), where, d.Localize(locale.Default))
	}
}

func main() {
	files := map[string]string{
		"/es5/tsconfig.json":     "{ \"compilerOptions\": { \"lib\": [\"es5\"], \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/es5/a.ts":              "const xs: number[] = [1, 2, 3];\nconst n: number = xs.length;\nconst s: string = xs.join(\",\");\nconst bad: string = xs.length;\n",
		"/es2015/tsconfig.json":  "{ \"compilerOptions\": { \"lib\": [\"es2015\"], \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/es2015/a.ts":           "let x = 1;\n",
		"/dom/tsconfig.json":     "{ \"compilerOptions\": { \"lib\": [\"es2015\", \"dom\"], \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/dom/a.ts":              "let x = 1;\n",
		"/default/tsconfig.json": "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/default/a.ts":          "let x = 1;\n",
		"/async/tsconfig.json":   "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/async/a.ts":            "declare const p: Promise<number>;\nasync function f(): Promise<void> { return 1; }\nasync function g(): Promise<number> { return p; }\nconst h = async (): Promise<number> => p;\nconst k = async (): Promise<string> => p;\nexport {};\n",
		"/use/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/use/a.ts":              "const xs = [1, 2, 3];\nconst doubled: number[] = xs.map(x => x * 2);\nconst evens = xs.filter(x => x % 2 === 0);\nconst total: number = xs.reduce((acc, x) => acc + x, 0);\nconst label: string = \"a,b\".split(\",\").join(\"-\").toUpperCase();\nconst m = new Map<string, number>();\nm.set(\"k\", 1);\nconst got: number | undefined = m.get(\"k\");\nconst set = new Set([1, 2]);\nconst has: boolean = set.has(1);\nconst keys: string[] = Object.keys({ a: 1 });\nconst text: string = JSON.stringify({ a: 1 });\nconsole.log(label, total, evens, doubled, got, has, keys, text);\nasync function load(): Promise<number> { return 1; }\nload().then(n => n.toFixed(2));\nconst bad1: string = xs.map(x => x * 2);\nconst bad2: number = \"s\".length.toString();\nconst bad3: boolean = m.size;\n",
	}
	entries, err := os.ReadDir("internal/bundled/libs")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		text, err := os.ReadFile(filepath.Join("internal/bundled/libs", e.Name()))
		if err != nil {
			panic(err)
		}
		files["/libs/"+e.Name()] = string(text)
	}
	fs := vfstest.FromMap(files, tspath.CaseSensitive)
	ctx := context.Background()
	for _, config := range []string{"/es5/tsconfig.json", "/es2015/tsconfig.json", "/dom/tsconfig.json", "/default/tsconfig.json", "/use/tsconfig.json", "/async/tsconfig.json"} {
		fmt.Printf("=== %s\n", config)
		parsed, errs := tsoptions.GetParsedCommandLineOfConfigFile(tspath.RootedFilePath(config), &core.CompilerOptions{}, nil, fs, nil)
		if len(errs) > 0 {
			panic(errs[0].Localize(locale.Default))
		}
		host := compiler.NewCompilerHost(fs, "/libs", nil, nil, nil)
		prog := compiler.NewProgram(compiler.ProgramOptions{Config: parsed, Host: host})
		printDiags("program", prog.GetProgramDiagnostics())
		printDiags("global", prog.GetGlobalDiagnostics(ctx))
		for _, file := range prog.GetSourceFiles() {
			ds := prog.GetSemanticDiagnostics(ctx, file)
			if strings.HasPrefix(file.FileName().AsString(), "/libs/") && len(ds) == 0 {
				continue
			}
			fmt.Printf("file %s\n", strings.TrimPrefix(file.FileName().AsString(), "/libs/"))
			printDiags("semantic", ds)
		}
	}
}
