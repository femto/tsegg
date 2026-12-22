// Reference output for test/compiler_libs.egg: the files of programs that
// load the bundled lib files (from /libs, as the noembed build reads them
// from a directory), in program order, with the program's diagnostics and
// each file's include-processor diagnostics.
package main

import (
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
			where = fmt.Sprintf(" %s(%d,%d)", d.File().FileName(), d.Pos(), d.End())
		}
		fmt.Printf("  %s TS%d%s: %s\n", kind, d.Code(), where, d.Localize(locale.Default))
	}
}

func main() {
	files := map[string]string{
		"/a/tsconfig.json": "{ \"files\": [\"a.ts\"] }",
		"/a/a.ts":          "let a = 1;\n",
		"/b/tsconfig.json": "{ \"compilerOptions\": { \"target\": \"es5\" }, \"files\": [\"b.ts\"] }",
		"/b/b.ts":          "let b = 1;\n",
		"/c/tsconfig.json": "{ \"compilerOptions\": { \"lib\": [\"es2015\", \"DOM\"] }, \"files\": [\"c.ts\"] }",
		"/c/c.ts":          "let c = 1;\n",
		"/d/tsconfig.json": "{ \"compilerOptions\": { \"lib\": [\"es5\"] }, \"files\": [\"d.ts\"] }",
		"/d/d.ts":          "/// <reference lib=\"es2017.string\" />\n/// <reference lib=\"ES2015.Promise\" />\n/// <reference lib=\"nope\" />\n/// <reference lib=\"es2015.colection\" />\nlet d = 1;\n",
		"/e/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true }, \"files\": [\"e.ts\"] }",
		"/e/e.ts":          "/// <reference lib=\"es5\" />\nlet e = 1;\n",
		"/f/tsconfig.json": "{ \"compilerOptions\": { \"target\": \"es2017\", \"lib\": [] }, \"files\": [\"f.ts\"] }",
		"/f/f.ts":          "let f = 1;\n",
		"/g/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"baseUrl\": \"./src\", \"module\": \"amd\", \"downlevelIteration\": false }, \"files\": [\"g.ts\"] }",
		"/g/g.ts":          "let g = 1;\n",
		"/h/tsconfig.json": "{ \"compilerOptions\": { \"lib\": [\"es2015.core\"] }, \"files\": [\"h.ts\"] }",
		"/h/h.ts":          "/// <reference lib=\"es2017.string\" />\nlet h = 1;\n",
		"/partial/lib.es5.d.ts": "interface Array<T> {}\n",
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
	for _, config := range []string{"/a/tsconfig.json", "/b/tsconfig.json", "/c/tsconfig.json", "/d/tsconfig.json", "/e/tsconfig.json", "/f/tsconfig.json", "/g/tsconfig.json", "/h/tsconfig.json"} {
		fmt.Printf("=== %s\n", config)
		parsed, errs := tsoptions.GetParsedCommandLineOfConfigFile(tspath.RootedFilePath(config), &core.CompilerOptions{}, nil, fs, nil)
		if len(errs) > 0 {
			panic(errs[0].Localize(locale.Default))
		}
		// /h's lib directory has none of the files it asks for.
		libPath := tspath.RootedDirectoryPath("/libs")
		if config == "/h/tsconfig.json" {
			libPath = "/partial"
		}
		host := compiler.NewCompilerHost(fs, libPath, nil, nil, nil)
		prog := compiler.NewProgram(compiler.ProgramOptions{Config: parsed, Host: host})
		printDiags("program", prog.GetProgramDiagnostics())
		for _, file := range prog.GetSourceFiles() {
			name := file.FileName().AsString()
			if strings.HasPrefix(name, "/libs/") {
				fmt.Printf("lib %s\n", strings.TrimPrefix(name, "/libs/"))
			} else if strings.HasPrefix(name, "/partial/") {
				fmt.Printf("partial %s\n", strings.TrimPrefix(name, "/partial/"))
			} else {
				fmt.Printf("file %s\n", name)
			}
			printDiags("include", prog.GetIncludeProcessorDiagnostics(file))
		}
	}
}
