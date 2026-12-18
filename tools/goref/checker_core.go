// Reference output for test/checker_core.egg using Go's Program.GetSemanticDiagnostics.
package main

import (
	"context"
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/compiler"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/tsoptions"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

type checkCase struct {
	name string
	src  string
}

func main() {
	cases := []checkCase{
		{
			name: "valid program (0 errors)",
			src: `interface Point {
    readonly x: number;
    y: number;
    label?: string;
}

type ID = string | number;
type AliasA = AliasB;
type AliasB = string;
interface Boxed<T> { value: T; }

function add(a: number, b: number = 1): number {
    return a + b;
}

class Box {
    constructor(public value: number, private readonly tag: string) {}
    public get(): number {
        return this.value;
    }
}

const p: Point = { x: 1, y: 2 };
const id: ID = "abc";
const sum: number = add(p.x, p.y);
const box = new Box(sum, "ok");
const v: number = box.get();
const maybe: Point | null = p;
const safeX: number = maybe!.x;
const aliasVal: AliasA = "ok";
declare const unionObj: { x: number } | { x: string };
const ux: number | string = unionObj.x;
const boxed: Boxed<string> = { value: "hi" };
`,
		},
		{
			name: "assignability and return errors",
			src: `let n: number = "hello";
const flag: boolean = 123;
let s: string = "ok";
s = 42;
function badReturn(x: number): string {
    return x;
}
function bareReturn(): number {
    return;
}
function badDefault(a: number = "no"): void {}
`,
		},
		{
			name: "names, properties, readonly, const",
			src: `interface User {
    readonly id: number;
    name: string;
}
const u: User = { id: 1, name: "Ada" };
const missing = unknownVar;
const badProp = u.age;
u.id = 2;
u = { id: 3, name: "Bob" };
`,
		},
		{
			name: "calls, arguments, operators, nullability",
			src: `interface Function { apply: any; }
function greet(name: string, times: number): string {
    return name;
}
greet(123, 2);
greet("hi");
const obj: { x: number } = { x: 1 };
obj();
const badAdd = true + false;
const badSub = "x" - true;
declare const maybeNull: { x: number } | null;
declare const maybeUndef: { x: number } | undefined;
const a = maybeNull.x;
const b = maybeUndef.x;
`,
		},
	}

	ctx := context.Background()
	for _, tc := range cases {
		fmt.Printf("=== %s\n", tc.name)
		fs := vfstest.FromMap(map[string]string{
			"/test.ts": tc.src,
			"/tsconfig.json": `{
				"compilerOptions": { "noLib": true, "strictNullChecks": true, "strictFunctionTypes": true },
				"files": ["test.ts"]
			}`,
		}, tspath.CaseSensitive)
		host := compiler.NewCompilerHost(fs, "", nil, nil, nil)
		parsed, errs := tsoptions.GetParsedCommandLineOfConfigFile("/tsconfig.json", &core.CompilerOptions{}, nil, fs, nil)
		if len(errs) > 0 {
			panic(errs[0].String())
		}
		prog := compiler.NewProgram(compiler.ProgramOptions{Config: parsed, Host: host})
		prog.BindSourceFiles()
		file := prog.GetSourceFile("/test.ts")
		diags := prog.GetSemanticDiagnostics(ctx, file)
		if len(diags) == 0 {
			fmt.Println("0 diagnostics")
		}
		for _, d := range diags {
			fmt.Printf("TS%d: %s\n", d.Code(), d.Localize(locale.Default))
		}
	}
}
