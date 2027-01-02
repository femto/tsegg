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
		"/r44/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\"] }",
		"/r44/a.ts":          "import { read } from \"./b\";\nexport function base(): number { return 1; }\nconst bad: string = read();\n",
		"/r44/b.ts":          "import { base } from \"./a\";\nexport function read() { return base(); }\n",
		"/r45/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\"] }",
		"/r45/a.ts":          "function read() { let value: Later; return value; }\n",
		"/r45/b.ts":          "type Later = Missing;\n",
		"/r46/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r46/main.ts":       "import D from \"./lib\";\nconst n: string = new D().x;\nconst m: number = D.s;\n",
		"/r46/lib.ts":        "export default class { get x() { return 1; } static get s() { return \"s\"; } }\n",
		"/m/tsconfig.json":   "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\", \"globals.ts\"] }",
		"/m/main.ts":         "import { num, str as s, Point, Kind, make } from \"./lib\";\nimport def from \"./defaults\";\nimport * as ns from \"./lib\";\nimport type { Shape } from \"./types\";\nimport { nope } from \"./lib\";\nimport { x } from \"./missing\";\nimport { again, viaStar } from \"./reexports\";\nconst a: string = num;\nconst b: number = s;\nconst p: Point = { x: 1, y: 2 };\nconst q: ns.Point = make(3);\nconst k: Kind = Kind.B;\nconst d: number = def;\nconst sh: Shape = { kind: \"circle\", r: 1 };\nconst g: string = G;\nconst e: string = ns.num;\nconst r1: string = again;\nconst r2: string = viaStar;\n",
		"/m/lib.ts":          "export const num = 1;\nconst internal = \"s\";\nexport { internal as str };\nexport interface Point { x: number; y: number; }\nexport enum Kind { A, B }\nexport function make(n: number): Point { return { x: n, y: n }; }\n",
		"/m/defaults.ts":     "const value: string = \"d\";\nexport default value;\n",
		"/m/types.ts":        "export type Shape = { kind: \"circle\"; r: number };\n",
		"/m/reexports.ts":    "export { num as again } from \"./lib\";\nexport * from \"./more\";\n",
		"/m/more.ts":         "export const viaStar = 5;\n",
		"/m/globals.ts":      "declare var G: number;\nlet fromScript = G;\n",
		"/s/tsconfig.json":   "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"one.ts\", \"two.ts\"] }",
		"/s/one.ts":          "function helper(n: number): string { return \"x\"; }\nconst useTwo: number = TWO;\n",
		"/s/two.ts":          "const TWO = \"two\";\nconst r: number = helper(1);\n",
		"/r1/tsconfig.json":  "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r1/main.ts":        "import * as ns from \"./lib\";\nlet x: ns.Nope = 1;\nexport {};\n",
		"/r1/lib.ts":         "export const a = 1;\n",
		"/r2/tsconfig.json":  "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r2/main.ts":        "import { sx } from \"./script\";\nexport {};\n",
		"/r2/script.ts":      "const sx = 1;\n",
		"/r3/tsconfig.json":  "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r3/main.ts":        "import { Id } from \"./lib\";\nconst n: Id<number> = 1;\nconst bad: Id<string> = 1;\n",
		"/r3/lib.ts":         "export type Id<T> = T;\n",
		"/r4/tsconfig.json":  "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r4/main.ts":        "import type { C } from \"./lib\";\nnew C();\nlet c: C;\n",
		"/r4/lib.ts":         "export class C {}\n",
		"/r5/tsconfig.json":  "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r5/main.ts":        "import * as ns from \"./lib\";\nconst n: number = ns.default;\nconst s: string = ns.default;\n",
		"/r5/lib.ts":         "export default 1;\n",
		"/r6/tsconfig.json":  "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"script.ts\", \"main.ts\"] }",
		"/r6/main.ts":        "import { Item } from \"./lib\";\nconst v: number = Item;\n",
		"/r6/lib.ts":         "export interface Item { x: number }\n",
		"/r6/script.ts":      "const Item = 1;\n",
		"/r7/tsconfig.json":  "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r7/main.ts":        "import { x } from \"./lib\";\nconst s: string = x;\n",
		"/r7/lib.ts":         "export const x = 1;\nexport * from \"./other\";\n",
		"/r7/other.ts":       "export const x = \"s\";\n",
		"/r8/tsconfig.json":  "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r8/main.ts":        "import { ns } from \"./barrel\";\ndeclare const bad: { x: string };\nconst p: ns.Point = bad;\n",
		"/r8/barrel.ts":      "export * as ns from \"./types\";\n",
		"/r8/types.ts":       "export interface Point { x: number }\n",
		"/r9/tsconfig.json":  "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r9/main.ts":        "import f from \"./lib\";\nconst s: string = f();\n",
		"/r9/lib.ts":         "export default function (): number { return 1; }\n",
		"/r10/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\"] }",
		"/r10/a.ts":          "type A = B;\nlet av: A;\n",
		"/r10/b.ts":          "type B = Missing;\n",
		"/r11/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\"] }",
		"/r11/a.ts":          "const s: string = count;\n",
		"/r11/b.ts":          "var count = 1;\n",
		"/r12/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\", \"main.ts\"] }",
		"/r12/a.ts":          "var value: string | number;\n",
		"/r12/b.ts":          "var unrelated = 1;\n",
		"/r12/main.ts":       "if (typeof value === \"string\") {\n    const s: string = value;\n}\nexport {};\n",
		"/r13/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\", \"c.ts\"] }",
		"/r13/a.ts":          "const n: number = copied;\n",
		"/r13/b.ts":          "const copied = text;\n",
		"/r13/c.ts":          "const text = \"s\";\n",
		"/r14/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r14/main.ts":       "import * as ns from \"./lib\";\ndeclare const bad: { value: string };\nconst b: ns.Box<number> = bad;\nconst ok: ns.Box<string> = bad;\n",
		"/r14/lib.ts":        "export interface Box<T> { value: T }\n",
		"/r15/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r15/a.ts":          "let dup = 1;\nlet dup = 2;\n",
		"/r16/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true, \"resolveJsonModule\": true, \"esModuleInterop\": true }, \"files\": [\"data.json\", \"main.ts\"] }",
		"/r16/main.ts":       "import data from \"./data.json\";\nconst s: string = data.n;\n",
		"/r16/data.json":     "{ \"n\": 1 }",
		"/r17/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true, \"noResolve\": true }, \"files\": [\"main.ts\", \"lib.ts\"] }",
		"/r17/main.ts":       "import { l } from \"./lib\";\nconst s: string = l;\n",
		"/r17/lib.ts":        "export const l = 1;\n",
		"/r18/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r18/main.ts":       "import * as ns from \"./lib\";\nimport { Box } from \"./lib\";\ndeclare const bad: { value: string };\nconst a: ns.Box = bad;\nconst b: Box = bad;\n",
		"/r18/lib.ts":        "export interface Box<T = number> { value: T }\n",
		"/r19/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r19/main.ts":       "import { C } from \"./barrel\";\nnew C();\nlet c: C;\n",
		"/r19/barrel.ts":     "export type { C } from \"./lib\";\n",
		"/r19/lib.ts":        "export class C {}\n",
		"/r20/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"main.ts\"] }",
		"/r20/main.ts":       "import C from \"./lib\";\nconst c = new C();\nconst s: string = c.x;\n",
		"/r20/lib.ts":        "export default class {\n    x = 1;\n}\n",
		"/r21/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"script.ts\", \"main.ts\"] }",
		"/r21/main.ts":       "import { Item as Other } from \"./lib\";\nconst v: number = Other;\n",
		"/r21/lib.ts":        "export interface Item { x: number }\n",
		"/r21/script.ts":     "const Item = 1;\n",
		"/r22/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\", \"c.ts\", \"d.ts\"] }",
		"/r22/a.ts":          "const n: number = first;\n",
		"/r22/b.ts":          "const first = second;\n",
		"/r22/c.ts":          "const second = third;\n",
		"/r22/d.ts":          "const third = \"s\";\n",
		"/r23/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r23/a.ts":          "import \"./b\";\nexport const num = 1;\n",
		"/r23/b.ts":          "import { num } from \"./a\";\nconst x: string = num;\nexport {};\n",
		"/r24/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\"] }",
		"/r24/a.ts":          "let shared = 1;\n",
		"/r24/b.ts":          "let shared = 2;\n",
		"/r25/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\"] }",
		"/r25/a.ts":          "let mixed = 1;\n",
		"/r25/b.ts":          "var mixed = 2;\n",
		"/r26/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.mts\", \"b.mts\"] }",
		"/r26/a.mts":         "const hidden = 1;\n",
		"/r26/b.mts":         "const v = hidden;\n",
		"/r27/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"b.ts\"] }",
		"/r27/a.ts":          "import \"./b\";\nexport const num = 1;\n",
		"/r27/b.ts":          "import { num } from \"./a\";\nconst x: string = num;\nexport {};\n",
		"/r28/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r28/a.ts":          "import { s } from \"./b\";\nexport const num = 1;\nconst t: number = s;\n",
		"/r28/b.ts":          "import { num } from \"./a\";\nexport const s = \"x\";\nconst x: string = num;\n",
		"/r29/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"b.ts\"] }",
		"/r29/a.ts":          "import \"./b\";\nexport const v = 1;\n",
		"/r29/b.ts":          "import { v } from \"./a\";\nlet x: string | number = \"\";\ndeclare const go: boolean;\nwhile (go) {\n    x.length;\n    x = v;\n}\nexport {};\n",
		"/r30/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"b.ts\", \"a.ts\", \"c.ts\"] }",
		"/r30/a.ts":          "export { x } from \"./b\";\nexport const fromA = 1;\n",
		"/r30/b.ts":          "import { fromA } from \"./a\";\nexport const x = fromA;\n",
		"/r30/c.ts":          "import { x } from \"./a\";\nconst s: string = x;\n",
		"/r31/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r31/a.ts":          "interface F { a: number }\ninterface G<T> { g: T }\ninterface C extends F, G<string> { b: string }\ndeclare const c: C;\nconst n: string = c.a;\nconst s: number = c.g;\n",
		"/r32/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r32/a.ts":          "interface B { x: string | number }\ninterface D extends B { x: string }\ndeclare const d: D;\nconst s: string = d.x;\n",
		"/r33/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r33/a.ts":          "interface B<T> { (n: number): T; new (s: string): T; [k: string]: T }\ninterface D extends B<string> {}\ndeclare const d: D;\nconst a: number = d(1);\nconst b: number = new d(\"x\");\nconst c: number = d[\"k\"];\n",
		"/r34/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r34/a.ts":          "type P = { a: number } & { b: string };\ninterface D extends P { c: boolean }\ndeclare const d: D;\nconst x: string = d.a;\nconst y: number = d.b;\n",
		"/r35/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r35/a.ts":          "interface Box<X extends string> { x: X }\nfunction f<T extends Box<U>, U extends string>(t: T) {}\nfunction g<T extends Box<U>, U extends number>(t: T) {}\n",
		"/r36/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r36/a.ts":          "function g<T extends T>(x: T) { x.p; }\nfunction h<A extends B, B extends A>(a: A) {}\n",
		"/r37/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r37/a.ts":          "interface Box2<T> {}\ninterface Box2<T, U = string> { value: U }\ndeclare const b: Box2<number>;\nconst s: number = b.value;\n",
		"/r38/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r38/a.ts":          "interface I { f(x: number): number }\ninterface I { f(x: number): string }\ndeclare const i: I;\nconst n: number = i.f(1);\n",
		"/r39/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\", \"b.ts\"] }",
		"/r39/a.ts":          "interface J { a: number }\ndeclare const j: J;\n",
		"/r39/b.ts":          "interface J { b: Missing }\n",
		"/r40/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r40/a.ts":          "function f<T0 extends T1, T1 extends T2, T2 extends T3, T3 extends T4, T4 extends T5, T5 extends T6, T6 extends T7, T7 extends T8, T8 extends T9, T9 extends T10, T10 extends T11, T11 extends T12, T12 extends T13, T13 extends T14, T14 extends T15, T15 extends T16, T16 extends T17, T17 extends T18, T18 extends T19, T19 extends T20, T20 extends T21, T21 extends T22, T22 extends T23, T23 extends T24, T24 extends T25, T25 extends T26, T26 extends T27, T27 extends T28, T28 extends T29, T29 extends T30, T30 extends T31, T31 extends T32, T32 extends T33, T33 extends T34, T34 extends T35, T35 extends T36, T36 extends T37, T37 extends T38, T38 extends T39, T39 extends T40, T40 extends T41, T41 extends T42, T42 extends T43, T43 extends T44, T44 extends T45, T45 extends T46, T46 extends T47, T47 extends T48, T48 extends T49, T49 extends T50, T50 extends T51, T51 extends T52, T52 extends T53, T53 extends T54, T54 extends T55, T55 extends T56, T56 extends T57, T57 extends T58, T58 extends T59, T59 extends T60, T60 extends T61, T61 extends T62, T62 extends T63, T63 extends T64, T64 extends T0>(x: T0) { x.p; }\n",
		"/r41/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r41/a.ts":          "interface Box<T extends U> {}\ninterface Box<T extends U, U = string> { value: U }\ndeclare const b: Box<string>;\nconst n: number = b.value;\n",
		"/r42/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r42/a.ts":          "interface I<T extends string> {}\ninterface I<T extends Hidden> {}\ntype Hidden = Missing;\n",
		"/r43/tsconfig.json": "{ \"compilerOptions\": { \"noLib\": true, \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/r43/a.ts":          "interface K<T, U = T extends string ? number : boolean> {}\ninterface K<T, U = T extends string ? number : boolean> {}\ninterface M<T, U = { [P in keyof T]: T[P] }> {}\ninterface M<T, U = { [P in keyof T]: T[P] }> {}\ninterface N<T, U = T extends string ? number : boolean> {}\ninterface N<T, U = T extends string ? boolean : number> {}\n",
	}, tspath.CaseSensitive)
	ctx := context.Background()
	for _, config := range []string{"/m/tsconfig.json", "/s/tsconfig.json", "/r1/tsconfig.json", "/r2/tsconfig.json", "/r3/tsconfig.json", "/r4/tsconfig.json", "/r5/tsconfig.json", "/r6/tsconfig.json", "/r7/tsconfig.json", "/r8/tsconfig.json", "/r9/tsconfig.json", "/r10/tsconfig.json", "/r11/tsconfig.json", "/r12/tsconfig.json", "/r13/tsconfig.json", "/r14/tsconfig.json", "/r15/tsconfig.json", "/r16/tsconfig.json", "/r17/tsconfig.json", "/r18/tsconfig.json", "/r19/tsconfig.json", "/r20/tsconfig.json", "/r21/tsconfig.json", "/r22/tsconfig.json", "/r23/tsconfig.json", "/r24/tsconfig.json", "/r25/tsconfig.json", "/r26/tsconfig.json", "/r27/tsconfig.json", "/r28/tsconfig.json", "/r29/tsconfig.json", "/r30/tsconfig.json", "/r31/tsconfig.json", "/r32/tsconfig.json", "/r33/tsconfig.json", "/r34/tsconfig.json", "/r35/tsconfig.json", "/r36/tsconfig.json", "/r37/tsconfig.json", "/r38/tsconfig.json", "/r39/tsconfig.json", "/r40/tsconfig.json", "/r41/tsconfig.json", "/r42/tsconfig.json", "/r43/tsconfig.json", "/r44/tsconfig.json", "/r45/tsconfig.json", "/r46/tsconfig.json"} {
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
