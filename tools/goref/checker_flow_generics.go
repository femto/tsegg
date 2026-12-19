// Reference output for test/checker_flow_generics.egg using Go's Program.GetSemanticDiagnostics.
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
			name: "narrowing: typeof, truthiness, equality",
			src: `function f1(x: string | number) {
    if (typeof x === "string") {
        const s: number = x;
    } else {
        const n: string = x;
    }
}
function f2(x: string | undefined) {
    if (x) {
        const s: number = x;
    }
    if (x !== undefined) {
        const s2: boolean = x;
    }
    if (x === undefined) {
        return;
    }
    const after: number = x;
}
function f3(x: string | null | undefined) {
    if (x == null) {
        const n: number = x;
        return;
    }
    const s: number = x;
}
function f4(x: string | number | boolean) {
    if (typeof x === "number" || typeof x === "boolean") {
        const y: string = x;
    }
    if (typeof x !== "string" && typeof x !== "number") {
        const z: string = x;
    }
    if (!(typeof x === "string")) {
        const w: string = x;
    }
}
function f5(x: "a" | "b" | "c") {
    if (x === "a") {
        const y: "b" = x;
    } else {
        const z: "a" = x;
    }
    const t = x === "b" ? x : "c";
    const u: "a" = t;
}
function f6(o: { v: number } | null) {
    const n: number = o && o.v;
    if (o) {
        const m: string = o.v;
    }
}
`,
		},
		{
			name: "narrowing: discriminants, in, instanceof, switch",
			src: `interface Circle { kind: "circle"; radius: number; }
interface Square { kind: "square"; size: number; }
type Shape = Circle | Square;
function area(s: Shape): number {
    if (s.kind === "circle") {
        return s.radius;
    }
    return s.size;
}
function bad(s: Shape): number {
    if (s.kind === "circle") {
        return s.size;
    }
    return s.radius;
}
function sw(s: Shape): number {
    switch (s.kind) {
        case "circle":
            return s.radius;
        case "square":
            return s.size;
        default:
            const nv: never = s;
            return nv;
    }
}
function sw2(s: Shape): number {
    switch (s.kind) {
        case "circle":
            return s.size;
        default:
            return s.size;
    }
}
function sw3(x: string | number | boolean): number {
    switch (typeof x) {
        case "string":
            const a: number = x;
            return 0;
        case "number":
            return x;
    }
    const b: number = x;
    return 1;
}
interface Fish { swim: number; }
interface Bird { fly: number; }
function move(p: Fish | Bird): number {
    if ("swim" in p) {
        return p.fly;
    }
    return p.fly;
}
class Dog { bark: number = 1; }
class Cat { meow: number = 1; }
function speak(p: Dog | Cat): number {
    if (p instanceof Dog) {
        return p.meow;
    }
    return p.meow;
}
`,
		},
		{
			name: "narrowing: assignments, loops, definite assignment, closures",
			src: `function g1() {
    let x: string | number = "hi";
    const a: number = x;
    x = 42;
    const b: string = x;
}
function g2(c: boolean) {
    let x: string | number | boolean;
    x = 1;
    if (c) {
        x = "s";
    }
    const y: boolean = x;
}
function g3() {
    let v: string;
    const n: string = v;
}
function g4(c: boolean) {
    let x: string | number = 0;
    while (c) {
        x = "s";
    }
    const y: boolean = x;
}
function g5(c: boolean) {
    let x: string | number = 0;
    for (let i = 0; i < 3; i++) {
        const y: boolean = x;
        x = "s";
    }
}
declare const maybe: { v: number } | undefined;
if (maybe) {
    const f = () => maybe.v;
    const g = function () { return maybe.v; };
}
function g6(o: { p: string | undefined }) {
    if (o.p !== undefined) {
        const s: number = o.p;
    }
    const t: number = o.p;
}
`,
		},
		{
			name: "generics: inference and constraints",
			src: `function identity<T>(x: T): T { return x; }
function apply<T, U>(x: T, f: (x: T) => U): U { return f(x); }
function pair<A, B>(a: A, b: B): [A, B] { return [a, b]; }
function len<T extends { length: number }>(x: T): number { return x.length; }
const n1: number = identity("hi");
const n2: string = apply(1, (x: number) => x > 0);
const p1: [string, number] = pair(1, "x");
len(10);
len({ length: 3 });
const e1 = identity<string>(5);
const e2 = identity<number, string>(5);
function keyed<T extends string>(k: T): T { return k; }
keyed(1);
const k2: "b" = keyed("a");
interface Box<T> { value: T; }
function unbox<T>(b: Box<T>): T { return b.value; }
const ub: string = unbox({ value: 1 });
type Constrained<T extends string> = { v: T };
declare const c1: Constrained<number>;
let wid = identity("w");
wid = 3;
`,
		},
		{
			name: "type operators: keyof, indexed access, conditional, mapped",
			src: `interface Person { name: string; age: number; }
type K = keyof Person;
const k1: K = "name";
const k2: K = "email";
type AgeT = Person["age"];
declare const ag: AgeT;
const agv: string = ag;
function getProp<T, K extends keyof T>(o: T, k: K): T[K] { return o[k]; }
declare const person: Person;
const gp: string = getProp(person, "age");
getProp(person, "email");
type MyPartial<T> = { [P in keyof T]?: T[P] };
type MyPick<T, K extends keyof T> = { [P in K]: T[P] };
type MyRecord<K extends string, V> = { [P in K]: V };
type MyReadonly<T> = { readonly [P in keyof T]: T[P] };
type MyExclude<T, U> = T extends U ? never : T;
type IsString<T> = T extends string ? "yes" : "no";
type MyReturnType<T> = T extends (...args: any[]) => infer R ? R : never;
declare const partialP: MyPartial<Person>;
const pn: number = partialP.name;
declare const rec: MyRecord<"a" | "b", number>;
const ra: string = rec.a;
declare const picked: MyPick<Person, "name">;
const pa: number = picked.name;
const pb = picked.age;
declare const ro: MyReadonly<Person>;
ro.age = 3;
declare const ex: MyExclude<"a" | "b" | "c", "a">;
const exv: "a" = ex;
declare const is1: IsString<number>;
const isv: "yes" = is1;
declare const rt: MyReturnType<() => boolean>;
const rtv: string = rt;
const okPartial: MyPartial<Person> = {};
`,
		},
		{
			name: "for-in/of, type argument arity, unknown and generic narrowing",
			src: `declare const obj: { a: number; b: string };
for (const k in obj) {
    const n: number = k;
}
declare const arr: number[];
for (const x of arr) {
    const s: string = x;
}
interface Box2<T> { v: T; }
declare const b0: Box2;
type Pair<A, B = A> = { a: A; b: B };
declare const p1: Pair<string>;
const p1b: number = p1.b;
declare const p3: Pair<string, number, boolean>;
function plain(x: number): number { return x; }
plain<string>(1);
function nu(x: unknown) {
    if (x) {
        const y: number = x;
    }
}
function ng<T>(x: T) {
    if (x != null) {
        const y: number = x;
    }
}
function pick<T>(x: { a: T }): T { return x.a; }
declare const ab: { a: string } & { b: number };
const pr: number = pick(ab);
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
