// Reference output for test/execute_tsc.egg: execute.CommandLine (tsc) over
// an in-memory system, printing what it writes, its exit status and the
// files it emits (in the order they were written).
package main

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/microsoft/TypeScript/tsc/internal/execute"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

// Program.Emit writes files concurrently: the list is guarded.
type recordingFS struct {
	vfs.FS
	mu      *sync.Mutex
	written *[]string
}

func (f recordingFS) WriteFile(path tspath.RootedFilePath, data string) error {
	f.mu.Lock()
	*f.written = append(*f.written, path.AsString())
	f.mu.Unlock()
	return f.FS.WriteFile(path, data)
}

type sys struct {
	out strings.Builder
	fs  recordingFS
	cwd tspath.RootedDirectoryPath
}

func (s *sys) Writer() io.Writer                              { return &s.out }
func (s *sys) ErrorWriter() io.Writer                         { return &s.out }
func (s *sys) FS() vfs.FS                                     { return s.fs }
func (s *sys) DefaultLibraryPath() tspath.RootedDirectoryPath { return "/lib" }
func (s *sys) GetCurrentDirectory() tspath.RootedDirectoryPath {
	return s.cwd
}
func (s *sys) WriteOutputIsTTY() bool    { return false }
func (s *sys) GetWidthOfTerminal() int   { return 0 }
func (s *sys) GetEnvironmentVariable(name string) (string, bool) {
	return "", false
}
func (s *sys) Spawn(command []string, dir string, stderr io.Writer) (io.ReadWriteCloser, error) {
	return nil, fmt.Errorf("no spawn")
}
func (s *sys) Now() time.Time               { return time.Unix(0, 0) }
func (s *sys) SinceStart() time.Duration    { return 0 }

func files() map[string]string {
	return map[string]string{
		"/p1/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"module\": \"esnext\", \"target\": \"esnext\", \"outDir\": \"dist\" }, \"include\": [\"src\"] }",
		"/p1/src/a.ts":      "export enum Color {\n    Red,\n    Green = 4,\n}\nexport interface Point {\n    x: number;\n}\nexport function len(p: Point): number {\n    return p.x;\n}\n",
		"/p1/src/b.ts":      "import { Color, len } from \"./a\";\nimport type { Point } from \"./a\";\nconst p: Point = { x: 1 };\nexport const n: number = len(p) + Color.Green;\n",
		"/p1/src/c.d.ts":    "declare const ambient: number;\n",
		"/p2/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"module\": \"esnext\", \"target\": \"esnext\" }, \"files\": [\"bad.ts\", \"ok.ts\", \"../lib/lib.d.ts\"] }",
		"/lib/lib.d.ts":     "interface Array<T> {}\ninterface Boolean {}\ninterface CallableFunction {}\ninterface Function {}\ninterface IArguments {}\ninterface NewableFunction {}\ninterface Number {}\ninterface Object {}\ninterface RegExp {}\ninterface String {}\n",
		"/p2/bad.ts":        "let x: number = \"s\";\nlet y: string = 1;\n",
		"/p2/ok.ts":         "class A {\n    constructor(public v: number) {}\n}\nnew A(1);\n",
		"/p3/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"noEmitOnError\": true, \"module\": \"esnext\", \"target\": \"esnext\" }, \"files\": [\"s.ts\"] }",
		"/p3/s.ts":          "let y = (1 +;\n",
		"/p4/x.ts":          "namespace N {\n    export const k = 1;\n}\nlet z: number = N.k;\n",
		"/p5/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"noEmit\": true, \"module\": \"esnext\" }, \"files\": [\"e.ts\", \"/lib/lib.d.ts\"] }",
		"/p5/e.ts":          "let e: string = 2;\n",
		"/p6/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"bogus\": true, \"module\": \"esnext\", \"target\": \"esnext\" }, \"files\": [\"f.ts\"] }",
		"/p6/f.ts":          "export const f = 1;\n",
		"/p7/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"module\": \"esnext\", \"target\": \"esnext\", \"rootDir\": \"src\", \"outDir\": \"out\" }, \"files\": [\"src/m.mts\", \"src/sub/c.ts\"] }",
		"/p7/src/m.mts":     "export const m = 1;\n",
		"/p7/src/sub/c.ts":  "const c = 2;\n",
		"/p8/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"target\": \"esnext\" }, \"files\": [\"r.ts\", \"/lib/lib.d.ts\"] }",
		"/p9/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true \"target\": \"esnext\" }, \"files\": [\"q.ts\", \"/lib/lib.d.ts\"] }",
		"/p9/q.ts":          "export const q: number = 1;\n",
		"/p10/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"allowJs\": true, \"target\": \"esnext\" }, \"files\": [\"main.js\", \"/lib/lib.d.ts\"] }",
		"/p10/main.js": "export const m = 1;\n",
		"/p11/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"target\": \"esnext\" }, \"files\": [\"ce.ts\", \"/lib/lib.d.ts\"] }",
		"/p11/ce.ts": "const enum E { A = 1, B = \"b\", C = 3, D }\nexport const value = E.A;\nexport const other = E[\"B\"];\nexport const fourth = E.D;\nfunction local() {\n    const enum L { X = -2 }\n    return L.X;\n}\nexport const neg = local();\n",
		"/p12/main.ts": "import { u } from \"./util\";\nexport const m: number = u;\n",
		"/p12/util.native.ts": "export const u = 1;\n",
		"/p8/r.ts":          "let a = 1;\nlet a = 2;\nexport {};\n",
	}
}

type run struct {
	cwd  string
	args []string
}

func main() {
	runs := []run{
		{"/p1", nil},
		{"/", []string{"-p", "/p1/tsconfig.json"}},
		{"/", []string{"-p", "p1"}},
		{"/p2", nil},
		{"/p3", nil},
		{"/p4", []string{"--noLib", "--module", "esnext", "--target", "esnext", "x.ts"}},
		{"/p4", []string{"--noLib", "--module", "esnext", "--target", "esnext", "--outDir", "o", "x.ts"}},
		{"/p5", nil},
		{"/p6", nil},
		{"/p7", nil},
		{"/p8", nil},
		{"/p9", nil},
		{"/p10", nil},
		{"/p11", nil},
		{"/p12", []string{"--noLib", "--target", "esnext", "--moduleSuffixes", ".native,", "main.ts", "/lib/lib.d.ts"}},
		{"/p1", []string{"src/a.ts"}},
		{"/", []string{"-p", "/nope"}},
		{"/", []string{"-p", "/p4"}},
		{"/p4", []string{"--bogus", "x.ts"}},
		{"/p4", []string{"-p", "/p1", "x.ts"}},
	}
	for _, r := range runs {
		var written []string
		s := &sys{
			fs:  recordingFS{vfstest.FromMap(files(), tspath.CaseSensitive), &sync.Mutex{}, &written},
			cwd: tspath.RootedDirectoryPath(r.cwd),
		}
		fmt.Printf("=== %s: tsc %s\n", r.cwd, strings.Join(r.args, " "))
		result := execute.CommandLine(context.Background(), s, r.args, nil)
		fmt.Print(s.out.String())
		fmt.Printf("--- exit %d\n", result.Status)
		slices.Sort(written)
		for _, w := range written {
			text, _ := s.fs.ReadFile(tspath.RootedFilePath(w))
			fmt.Printf("--- %s\n%s", w, text)
		}
	}
}
