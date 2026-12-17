// Reference output for test/transpile.egg using Go's transpile.TranspileModule.
package main

import (
	"context"
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/transpile"
)

type tsCase struct {
	name string
	src  string
}

func main() {
	cases := []tsCase{
		{
			name: "type erasure and assertions",
			src: `interface Point { x: number; y: number; }
type ID = string | number;
declare const ENV: string;
declare function externalFn(x: number): void;

function add(a: number, b: number): number;
function add(a: string, b: string): string;
function add(a: any, b: any): any {
    return a + b;
}

function withThis(this: Point, scale: number = 1): number {
    return this.x * scale;
}

const id: ID = ("abc" as string)!;
const ok = { x: 1, y: 2 } satisfies Point;
const cast = <number>id;
const res = add<number>(1, 2);
`,
		},
		{
			name: "imports and exports",
			src: `import type { Foo } from "./foo";
import { type Bar, baz } from "./bar";
import def, { type OnlyType } from "./def";
import { type AllTypes } from "./side";
export type { Foo };
export { type Bar, baz };
export const kept: number = 42;
`,
		},
		{
			name: "classes and parameter properties",
			src: `interface Named { name: string; }
abstract class Base<T> {
    abstract label: string;
    declare ambientField: number;
    [key: string]: any;
    abstract get tag(): string;
    constructor(public id: number, private readonly secret: string = "x") {}
    public abstract run(): T;
}

class Child extends Base<number> implements Named {
    public name: string;
    constructor(id: number, public override label: string, private count: number) {
        super(id);
        this.name = label;
    }
    public override run(): number {
        return this.count;
    }
}
`,
		},
		{
			name: "enums",
			src: `enum Color {
    Red,
    Green = 2,
    Blue,
    Neg = -1,
    Flags = 1 << 2,
    Derived = Green + Flags,
}

export enum Dir {
    Up = "UP",
    Down = "DOWN",
}

const enum Hidden {
    A = 1,
    B = 2,
}
`,
		},
		{
			name: "namespaces",
			src: `namespace TypeOnly {
    export interface X { a: number; }
    export type Y = string;
    import Ignored = A.B;
}

export namespace MathUtil {
    export const PI: number = 3.14;
    const internal = 2;
    export function double(n: number): number {
        return n * internal;
    }
    export class Box {
        constructor(public v: number) {}
    }
    export enum Mode {
        Fast,
        Safe,
    }
}

namespace A.B {
    export const val: number = 10;
    const src = { p: 1, q: 2 };
    export const { p, q } = src;
}

import B = A.B;
`,
		},
	}

	opts := transpile.Options{
		FileName: "module.ts",
		CompilerOptions: &core.CompilerOptions{
			Target:               core.ScriptTargetESNext,
			Module:               core.ModuleKindESNext,
			VerbatimModuleSyntax: core.TSTrue,
			RemoveComments:       core.TSTrue,
		},
	}

	ctx := context.Background()
	for _, c := range cases {
		fmt.Printf("=== %s\n", c.name)
		out := transpile.TranspileModule(ctx, c.src, opts)
		fmt.Print(out.OutputText)
	}
}
