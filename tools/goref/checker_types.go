// Reference output for test/checker_types.egg using Go's checker.Checker.
package main

import (
	"context"
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/checker"
	"github.com/microsoft/TypeScript/tsc/internal/compiler"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/tsoptions"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

func main() {
	fmt.Println("=== type flags")
	flagSamples := []checker.TypeFlags{
		checker.TypeFlagsNone,
		checker.TypeFlagsString,
		checker.TypeFlagsBoolean | checker.TypeFlagsUnion,
		checker.TypeFlagsStringLiteral,
		checker.TypeFlagsUnion,
		checker.TypeFlagsIntersection,
		checker.TypeFlagsObject,
	}
	for _, fl := range flagSamples {
		fmt.Println(fl.String())
	}

	src := `
interface Array<T> {}
interface ReadonlyArray<T> {}

declare const t_any: any;
declare const t_unknown: unknown;
declare const t_string: string;
declare const t_number: number;
declare const t_bigint: bigint;
declare const t_boolean: boolean;
declare const t_symbol: symbol;
declare const t_void: void;
declare const t_undef: undefined;
declare const t_null: null;
declare const t_never: never;
declare const t_object: object;

declare const l_str: "hello\nworld";
declare const l_num: 42;
declare const l_neg: -3.5;
declare const l_big: -99n;
declare const l_true: true;
declare const l_false: false;

declare const u_basic: number | string;
declare const u_bool: true | false;
declare const u_never: string | never;
declare const u_any: string | any;
declare const u_unknown: string | unknown;
declare const u_subsume: "a" | string | 1 | number;
declare const u_nullable: string | null | undefined;

declare const i_never: string & number;
declare const i_lit: string & "ok";
declare const i_disjoint_lit: "a" & "b";
declare const i_unknown: string & unknown;
declare const i_any: string & any;
declare const i_obj: { a: number } & { b: string };
declare const i_null_obj: null & { a: number };
declare const i_void_str: void & string;

declare const arr_basic: number[];
declare const arr_ro: readonly string[];
declare const arr_union: (string | number)[];
declare const tup_basic: [string, number?, ...boolean[]];
declare const tup_ro: readonly [number, string];

declare const obj_empty: {};
declare const obj_props: { readonly x: number; y?: string; [k: string]: unknown };
declare const fn_basic: (a: number, b?: string, ...rest: boolean[]) => void;
declare const fn_in_union: (() => void) | null;
declare const ctor_basic: new (x: number) => object;
declare const fn_gen: <T extends string>(x: T) => T;
`

	fs := vfstest.FromMap(map[string]string{
		"/types.ts": src,
		"/tsconfig.json": `{
			"compilerOptions": { "noLib": true, "strictNullChecks": true },
			"files": ["types.ts"]
		}`,
	}, tspath.CaseSensitive)

	host := compiler.NewCompilerHost(fs, "", nil, nil, nil)
	parsed, errs := tsoptions.GetParsedCommandLineOfConfigFile("/tsconfig.json", &core.CompilerOptions{}, nil, fs, nil)
	if len(errs) > 0 {
		panic(errs[0].String())
	}
	prog := compiler.NewProgram(compiler.ProgramOptions{Config: parsed, Host: host})
	prog.BindSourceFiles()
	c, done := prog.GetTypeChecker(context.Background())
	defer done()

	file := prog.GetSourceFile("/types.ts")
	fmt.Println("=== checker types")
	for _, stmt := range file.Statements.Nodes {
		if !ast.IsVariableStatement(stmt) {
			continue
		}
		for _, decl := range stmt.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes {
			name := decl.Name().Text()
			t := c.GetTypeAtLocation(decl)
			fmt.Printf("%s: %s [%s]\n", name, c.TypeToString(t), t.Flags().String())
		}
	}
}
