// Reference output for test/checker_relater.egg using Go's checker.Checker.IsTypeAssignableTo.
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
	src := `
interface Array<T> { length: number; push(...items: T[]): number; }
interface ReadonlyArray<T> { readonly length: number; }

declare const t_any: any;
declare const t_unknown: unknown;
declare const t_never: never;
declare const t_void: void;
declare const t_undef: undefined;
declare const t_null: null;
declare const t_str: string;
declare const t_num: number;
declare const t_bool: boolean;
declare const t_obj: object;
declare const t_empty: {};

declare const l_a: "a";
declare const l_42: 42;
declare const l_true: true;

declare const u_sn: string | number;
declare const u_str_null: string | null;

declare const o_a: { a: number };
declare const o_b: { b: string };
declare const o_ab: { a: number; b: string };
declare const o_a_opt_b: { a: number; b?: string };
declare const o_opt_a: { a?: number };
declare const o_dict_num: { [k: string]: number };
declare const o_num_dict: { [k: number]: number };
declare const o_len: { length: number };
declare const o_ab_num: { a: number; b: number };
declare const i_a_b: { a: number } & { b: string };

declare const arr_num: number[];
declare const arr_ro_num: readonly number[];
declare const arr_sn: (string | number)[];
declare const tup_sn: [string, number];
declare const tup_s_opt_n: [string, number?];
declare const tup_s_rest_n: [string, ...number[]];
declare const tup_snn: [string, number, number];
declare const tup_ro_sn: readonly [string, number];

declare const fn_0_void: () => void;
declare const fn_0_num: () => number;
declare const fn_1_num_void: (a: number) => void;
declare const fn_2_num_str_void: (a: number, b: string) => void;
declare const fn_2_num_opt_str_void: (a: number, b?: string) => void;
declare const fn_sn_to_num: (a: string | number) => number;
declare const fn_str_to_num: (a: string) => number;
declare const fn_str_to_sn: (a: string) => string | number;
declare const ctor_num_obj: new (x: number) => object;
declare const ctor_num_ab: new (x: number) => { a: number; b: string };
declare const ctor_str_obj: new (x: string) => object;
declare const ctor_sn_obj: new (x: string | number) => object;
`

	fs := vfstest.FromMap(map[string]string{
		"/rel.ts": src,
		"/tsconfig.json": `{
			"compilerOptions": { "noLib": true, "strictNullChecks": true, "strictFunctionTypes": true },
			"files": ["rel.ts"]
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

	file := prog.GetSourceFile("/rel.ts")
	byName := map[string]*checker.Type{}
	for _, stmt := range file.Statements.Nodes {
		if !ast.IsVariableStatement(stmt) {
			continue
		}
		for _, decl := range stmt.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes {
			byName[decl.Name().Text()] = c.GetTypeAtLocation(decl)
		}
	}

	pairs := [][2]string{
		// Top, bottom, any, void, nullable
		{"t_never", "t_str"},
		{"t_str", "t_unknown"},
		{"t_unknown", "t_str"},
		{"t_any", "t_str"},
		{"t_str", "t_any"},
		{"t_any", "t_never"},
		{"t_undef", "t_void"},
		{"t_void", "t_undef"},
		{"t_null", "t_str"},
		{"t_undef", "t_str"},

		// Literals & primitives
		{"l_a", "t_str"},
		{"t_str", "l_a"},
		{"l_42", "t_num"},
		{"l_true", "t_bool"},
		{"t_bool", "l_true"},

		// object & {}
		{"o_a", "t_obj"},
		{"arr_num", "t_obj"},
		{"fn_0_void", "t_obj"},
		{"t_str", "t_obj"},
		{"t_str", "t_empty"},
		{"t_num", "t_empty"},
		{"t_null", "t_empty"},
		{"t_undef", "t_empty"},
		{"t_unknown", "t_empty"},

		// Unions & intersections
		{"t_str", "u_sn"},
		{"u_sn", "t_str"},
		{"l_a", "u_sn"},
		{"u_str_null", "t_str"},
		{"i_a_b", "o_ab"},
		{"o_ab", "i_a_b"},
		{"o_a", "i_a_b"},

		// Objects & index signatures
		{"o_ab", "o_a"},
		{"o_a", "o_ab"},
		{"o_a", "o_a_opt_b"},
		{"o_opt_a", "o_a"},
		{"o_a", "o_opt_a"},
		{"o_ab_num", "o_dict_num"},
		{"o_ab", "o_dict_num"},
		{"o_dict_num", "o_a"},
		{"o_dict_num", "o_num_dict"},
		{"arr_num", "o_len"},
		{"tup_sn", "o_len"},

		// Arrays & tuples
		{"arr_num", "arr_ro_num"},
		{"arr_ro_num", "arr_num"},
		{"arr_num", "arr_sn"},
		{"tup_sn", "arr_sn"},
		{"tup_ro_sn", "arr_sn"},
		{"tup_sn", "tup_s_opt_n"},
		{"tup_s_opt_n", "tup_sn"},
		{"tup_s_rest_n", "tup_sn"},
		{"tup_snn", "tup_s_rest_n"},

		// Functions & constructors (strictFunctionTypes)
		{"fn_0_num", "fn_0_void"},
		{"fn_0_void", "fn_0_num"},
		{"fn_1_num_void", "fn_2_num_str_void"},
		{"fn_2_num_str_void", "fn_1_num_void"},
		{"fn_2_num_str_void", "fn_2_num_opt_str_void"},
		{"fn_1_num_void", "fn_2_num_opt_str_void"},
		{"fn_sn_to_num", "fn_str_to_num"},
		{"fn_str_to_num", "fn_sn_to_num"},
		{"fn_str_to_num", "fn_str_to_sn"},
		{"fn_str_to_sn", "fn_str_to_num"},
		{"ctor_num_ab", "ctor_num_obj"},
		{"ctor_num_obj", "ctor_num_ab"},
		{"ctor_str_obj", "ctor_sn_obj"},
	}

	fmt.Println("=== assignability")
	for _, p := range pairs {
		s := byName[p[0]]
		t := byName[p[1]]
		fmt.Printf("%s -> %s: %v\n", p[0], p[1], c.IsTypeAssignableTo(s, t))
	}

	// Non-strict mode (strictNullChecks: false, strictFunctionTypes: false)
	fs2 := vfstest.FromMap(map[string]string{
		"/rel.ts": src,
		"/tsconfig.json": `{
			"compilerOptions": { "noLib": true, "strictNullChecks": false, "strictFunctionTypes": false },
			"files": ["rel.ts"]
		}`,
	}, tspath.CaseSensitive)
	host2 := compiler.NewCompilerHost(fs2, "", nil, nil, nil)
	parsed2, errs2 := tsoptions.GetParsedCommandLineOfConfigFile("/tsconfig.json", &core.CompilerOptions{}, nil, fs2, nil)
	if len(errs2) > 0 {
		panic(errs2[0].String())
	}
	prog2 := compiler.NewProgram(compiler.ProgramOptions{Config: parsed2, Host: host2})
	prog2.BindSourceFiles()
	c2, done2 := prog2.GetTypeChecker(context.Background())
	defer done2()
	file2 := prog2.GetSourceFile("/rel.ts")
	byName2 := map[string]*checker.Type{}
	for _, stmt := range file2.Statements.Nodes {
		if !ast.IsVariableStatement(stmt) {
			continue
		}
		for _, decl := range stmt.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes {
			byName2[decl.Name().Text()] = c2.GetTypeAtLocation(decl)
		}
	}
	nonStrictPairs := [][2]string{
		{"t_null", "t_str"},
		{"t_undef", "t_str"},
		{"t_null", "t_empty"},
		{"fn_str_to_num", "fn_sn_to_num"},
		{"ctor_str_obj", "ctor_sn_obj"},
	}
	fmt.Println("=== assignability (non-strict)")
	for _, p := range nonStrictPairs {
		s := byName2[p[0]]
		t := byName2[p[1]]
		fmt.Printf("%s -> %s: %v\n", p[0], p[1], c2.IsTypeAssignableTo(s, t))
	}
}
