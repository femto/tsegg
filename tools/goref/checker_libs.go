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
		"/es5/tsconfig.json":            "{ \"compilerOptions\": { \"lib\": [\"es5\"], \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/es5/a.ts":                     "const xs: number[] = [1, 2, 3];\nconst n: number = xs.length;\nconst s: string = xs.join(\",\");\nconst bad: string = xs.length;\n",
		"/es2015/tsconfig.json":         "{ \"compilerOptions\": { \"lib\": [\"es2015\"], \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/es2015/a.ts":                  "let x = 1;\n",
		"/dom/tsconfig.json":            "{ \"compilerOptions\": { \"lib\": [\"es2015\", \"dom\"], \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/dom/a.ts":                     "let x = 1;\n",
		"/default/tsconfig.json":        "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/default/a.ts":                 "let x = 1;\n",
		"/async/tsconfig.json":          "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/async/a.ts":                   "declare const p: Promise<number>;\nasync function f(): Promise<void> { return 1; }\nasync function g(): Promise<number> { return p; }\nconst h = async (): Promise<number> => p;\nconst k = async (): Promise<string> => p;\nexport {};\n",
		"/overload/tsconfig.json":       "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/overload/a.ts":                "declare function f(x: number): number;\ndeclare function f(x: string): string;\nf(true);\nconst r: boolean = f(1);\n\"abc\".replace(1, 2);\nexport {};\n",
		"/recursive/tsconfig.json":      "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/recursive/a.ts":               "type Json = string | number | boolean | null | Json[] | { [k: string]: Json };\nconst ok: Json = { a: [1, \"x\", { b: true }] };\nconst bad: Json = { a: [1, undefined] };\ntype Tree<T> = { value: T; children: Tree<T>[] };\nconst t: Tree<number> = { value: 1, children: [{ value: \"x\", children: [] }] };\ndeclare const p: Promise<Promise<number>>;\nconst a: Awaited<typeof p> = 1;\nconst b: string = null as any as Awaited<Promise<number>>;\nexport {};\n",
		"/elaborate/tsconfig.json":      "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/elaborate/a.ts":               "const o: { a: number } = { a: \"x\" };\nconst n: { p: { q: string } } = { p: { q: 1 } };\nconst xs: number[] = [1, \"a\", 2];\nconst tp: [number, string] = [1, 2];\ntype Shape = { kind: \"c\"; r: number } | { kind: \"s\"; side: number };\nconst s: Shape = { kind: \"c\", r: \"big\" };\nfunction take(o: { n: number }) {}\ntake({ n: \"1\" });\nconst fn: () => number = () => \"s\";\ndeclare function mk(): number;\nconst v: number = mk;\nlet z: { a: number } = { a: 1 };\nz = { a: \"q\" };\nfunction r(): { a: number } { return { a: \"x\" }; }\nconst a1 = \"s\";\nconst sh: { a1: number } = { a1 };\ntype U = { x: number; y: number } | { z: string };\nconst u: U = { x: 1, y: \"2\" };\nconst pa: { a: number } = ({ a: \"p\" });\nconst ok1: { a: number; b?: string } = { a: 1, b: \"x\" };\nexport {};\n",
		"/recursive2/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/recursive2/a.ts":              "type LinkedList<T> = { value: T; next: LinkedList<T> | null };\nconst ll: LinkedList<string> = { value: \"a\", next: { value: 1, next: null } };\ntype A = { b: B[] };\ntype B = { a: A | null; n: number };\nconst ab: A = { b: [{ a: null, n: \"x\" }] };\ntype Pair<T> = { left: T; right: Pair<T[]> | null };\nconst pr: Pair<number> = { left: 1, right: { left: [2], right: null } };\ntype Expr = { op: \"num\"; v: number } | { op: \"add\"; l: Expr; r: Expr };\nconst e: Expr = { op: \"add\", l: { op: \"num\", v: 1 }, r: { op: \"num\", v: \"2\" } };\ntype Nested = Nested[] | string;\nconst ns: Nested = [[\"a\", [\"b\"]], 3];\nexport {};\n",
		"/review42/tsconfig.json":       "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/review42/a.ts":                "type A2 = { value: number; next: B2 | null };\ntype B2 = A2;\ndeclare const a2: A2;\nconst b2: B2 = a2;\ntype BT<T> = { value: T; left: BT<T>; right: BT<T> };\ndeclare const bt: BT<number>;\nconst btv: number = bt.left.right.value;\nconst btbad: string = bt.left.value;\ndeclare function f(x: string): number;\ndeclare function f(x: \"x\"): string;\nconst s: string = f(\"x\");\ndeclare const g: { (x: number): void; (x: string): void };\ng<boolean>(1);\ndeclare const h: { (): void; (x: string): void };\nh(1);\ntype AA = AA[];\ndeclare const aa: AA;\nconst s2: string = aa;\ntype TT = [TT];\ndeclare const tt: TT;\nconst s3: string = tt;\nexport {};\n",
		"/review42b/tsconfig.json":      "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/review42b/a.ts":               "type C1 = string extends string ? C1 : number;\ndeclare const c1: C1;\nconst c1s: string = c1;\ntype L<T = string> = { value: T; next: L };\ndeclare const lx: L<number>;\nconst ls: string = lx.next.value;\ntype R<T> = { value: T; self: R<T>; keys: keyof R<T> };\ndeclare let rx: R<number>;\nrx.self.keys = \"value\";\ntype MA<T> = { b: MB<T> };\ntype MB<U> = { a: MA<U>; value: U };\ndeclare const mx: MA<number>;\nconst mn: number = mx.b.a.b.value;\nconst mbad: string = mx.b.a.b.value;\ntype T1<A extends string> = { n: T1<number> };\ntype P<T> = [T, P<T>, P<T>];\ndeclare const pp: P<number>;\nconst pn: number = pp[1][2][0];\nconst pbad: string = pp[1][0];\nexport {};\n",
		"/review42c/tsconfig.json":      "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/review42c/a.ts":               "type T<A> = { n: T<string, number> };\ntype T2<A, B> = { n: T2<string> };\ntype T3<A, B = number> = { n: T3<string> };\ntype T4<A> = { n: T4 };\nexport {};\n",
		"/review42d/tsconfig.json":      "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/review42d/a.ts":               "type RF<T> = { value: T; next: RF<T>; fixed: RF<string> };\ndeclare const rf: RF<number>;\nconst rfs: string = rf.fixed.next.value;\nconst rfbad: number = rf.fixed.next.value;\ntype PT<T> = [T, { value: PT<T>[0] }];\ndeclare const pt: PT<number>;\nconst ptbad: string = pt[1].value;\ndeclare function f1(x: { a: number }): void;\ndeclare function f1(x: { a: boolean }): void;\ndeclare function g1(x: string): string;\ndeclare function g1(x: boolean): boolean;\nf1({ a: g1(1) });\ndeclare function h1<T extends string>(x: T): void;\ndeclare function h1<T extends boolean>(x: T): void;\nh1<number>(1);\ntype RR<A, B extends string> = { a: A; next: RR<A, number> };\nexport {};\n",
		"/review42e/tsconfig.json":      "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/review42e/a.ts":               "declare function f(x: { a: number; b: number }): void;\ndeclare function f(x: { a: boolean; b: boolean }): void;\ndeclare function g(x: number): string;\ndeclare function g(x: boolean): string;\nf({ a: \"bad\", b: g(1) });\ndeclare function k(a: string, b: string): void;\nk(1, 2);\nf(\"x\", { a: 1 } as any);\nexport {};\n",
		"/review42f/tsconfig.json":      "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/review42f/a.ts":               "type Bx<T extends { n: object }> = { v: T; w: Bx<{ n: Bx<T> }> };\ntype A3 = { b: B3<string> };\ntype B3<T> = { a: A3; value: T };\ndeclare const b3: B3<number>;\nconst s3x: string = b3.a.b.value;\nconst s3bad: number = b3.a.b.value;\ntype RU<T> = T | RU<T>[] | RU<T>[][];\ndeclare const ru: RU<number>;\nconst ru1: RU<number> = [[1], 2, [[3]]];\nconst ru2: RU<number> = [[\"x\"]];\ndeclare function h2<T extends string>(x: T): void;\ndeclare function h2<T extends boolean>(x: T): void;\nh2<number>(\"bad\");\nexport {};\n",
		"/recursive3/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/recursive3/a.ts":              "type Pair<T> = { left: T; right: Pair<T[]> | null };\ndeclare const pr: Pair<number>;\nconst l2: number[][] = pr.right!.right!.left;\nconst bad2: string = pr.right!.right!.left;\nconst prv: Pair<number> = { left: 1, right: { left: \"x\", right: null } };\ntype Box<T> = { value: T; boxed: Box<{ inner: T }> };\ndeclare const bx: Box<string>;\nconst bi: string = bx.boxed.boxed.value.inner.inner;\nconst bbad: number = bx.boxed.value.inner;\ntype C2<D extends number> = { x: C2<[0, 1, 2][D]> };\ntype C3<D extends number> = { x: C3<[\"a\", \"b\"][D]> };\ntype C4<K extends string, T extends Record<K, number>> = { y: C4<K, T> };\ntype C5<T extends string> = { z: C5<Uppercase<T>> };\nconst deep = [[1], [2, [3]]].flat(2);\nconst deepBad: string[] = [[1], [2, [3]]].flat(2);\nexport {};\n",
		"/thisparam/tsconfig.json":      "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/thisparam/a.ts":               "interface Counter { n: number; inc(this: Counter): number; }\ndeclare const c: Counter;\nconst k: number = c.inc();\ninterface Other { n: string; inc(this: Counter): number; }\ndeclare const o: Other;\no.inc();\ninterface Wrap<T> { value: T; }\ninterface WrapM<T> { value: T; unwrap<U>(this: Wrap<U>): U; }\ndeclare const w: WrapM<string>;\nconst ws: string = w.unwrap();\nconst wn: number = w.unwrap();\ndeclare function free(this: Counter, x: number): void;\nfree(1);\nexport {};\n",
		"/thisparam2/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/thisparam2/a.ts":              "import { Box as ABox } from \"./b\";\nimport { Box as BBox } from \"./c\";\ninterface Counter { n: number; inc(this: Counter): number; }\ndeclare const c: Counter;\nc[\"inc\"]();\n(c.inc)();\ninterface Other { n: string; inc(this: Counter): number; }\ndeclare const ot: Other;\not[\"inc\"]();\ntype F<T> = (this: T) => void;\ndeclare const o1: { n: number; run: F<{ n: number }> };\no1.run();\ndeclare const o2: { f(this: void): void };\no2.f();\ndeclare const ab: ABox<number>;\ndeclare function unbox<T>(x: BBox<T>): T;\nconst unboxed: number[] = unbox(ab);\ninterface Sink<T> { consume(x: T): void; }\ndeclare function combine<T>(a: Sink<T>, b: Sink<T>): T;\ndeclare const broad: Sink<string>;\ndeclare const narrow: Sink<\"a\">;\nconst combined: \"a\" = combine(broad, narrow);\ninterface Src<T> { get(): T; }\ndeclare function pick<T>(a: Src<T>): T;\ndeclare const sn: Src<number>;\nconst picked: string = pick(sn);\ndeclare function free(this: Counter, x: number): void;\nconst fz: null = free;\n",
		"/thisparam2/b.ts":              "export interface Box<T> { value: T[] }\n",
		"/thisparam2/c.ts":              "export interface Box<T> { value: T }\n",
		"/variance/tsconfig.json":       "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/variance/a.ts":                "interface PSink<T> { consume: (x: T) => void; }\ndeclare function combineP<T>(a: PSink<T>, b: PSink<T>): T;\ndeclare const pbroad: PSink<string>;\ndeclare const pnarrow: PSink<\"a\">;\nconst pc: \"a\" = combineP(pbroad, pnarrow);\ninterface Both<T> { get: () => T; set: (x: T) => void; }\ndeclare function both<T>(a: Both<T>, b: Both<T>): T;\ndeclare const bb: Both<string>;\ndeclare const bn: Both<\"a\">;\nconst bc: \"a\" = both(bb, bn);\ntype Fn<T> = { call: (x: T) => void };\ndeclare function fnc<T>(a: Fn<T>, b: Fn<T>): T;\ndeclare const fs1: Fn<string>;\ndeclare const fs2: Fn<\"a\">;\nconst fc: \"a\" = fnc(fs1, fs2);\nexport {};\n",
		"/interfaces/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/interfaces/a.ts":              "interface Node2<T> { value: T; next: Node2<T> | null; }\ndeclare const n: Node2<string>;\nconst n1: number = n.next!.value;\ninterface Plain { self: Plain; v: number; }\ndeclare const pl: Plain;\nconst p1: string = pl.self.self.v;\ninterface Tree<T> { kids: Tree<T[]>[]; v: T; }\ndeclare const tr: Tree<number>;\nconst t1: string = tr.kids[0].v;\ndeclare const pr: Promise<number>;\nconst p2: null = pr.then(v => String(v));\nconst m = new Map<string, number>();\nconst m1: number = m.get(\"a\")!;\ninterface Base { b: number; }\ninterface Derived extends Base { d: Derived; }\ndeclare const dd: Derived;\nconst d1: string = dd.d.b;\ninterface A1 { b: B1; }\ninterface B1 extends A1 { c: number; }\ndeclare const bb: B1;\nconst b1: string = bb.b.c;\ninterface Bad<T> { x: Bad; }\nconst el: string = document.createElement(\"div\").tagName;\nconst el2: number = document.body.tagName;\nconst kids: number = document.body.children.length;\nconst kid: string = document.body.children[0].tagName;\nexport {};\n",
		"/interfaces2/tsconfig.json":    "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/interfaces2/a.ts":             "interface Plain2 { v: number; copy: Plain2[\"v\"]; keys: keyof Plain2; }\ndeclare let pq: Plain2;\nconst good: number = pq.copy;\npq.keys = \"v\";\nconst bad: string = pq.copy;\ninterface Box<T extends { value: { n: number } }> { item: T; }\ninterface A { n: number; box: Box<{ value: A }>; }\ninterface Box2<T extends { value: { n: string } }> { item: T; }\ninterface A2 { n: number; box: Box2<{ value: A2 }>; }\nexport {};\n",
		"/interfaces3/tsconfig.json":    "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/interfaces3/a.ts":             "export {};\ninterface CA extends CB {}\ninterface CB extends CA {}\ntype I = C2 & { z: 1 };\ninterface C2 extends I { a: number; }\ndeclare const c2: C2;\nconst za: number = c2.a;\n",
		"/thistypes/tsconfig.json":      "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/thistypes/a.ts":               "interface Chain { n: number; add(x: number): this; self: this; }\ndeclare const ch: Chain;\nconst c1: number = ch.add(1).add(2).n;\nconst c2: string = ch.add(1).n;\nconst c3: string = ch.self.n;\ninterface Sub extends Chain { s: string; }\ndeclare const sb: Sub;\nconst s1: string = sb.add(1).s;\nconst s2: number = sb.add(1).s;\nconst m = new Map<string, number>();\nconst m1: Map<string, number> = m.set(\"a\", 1).set(\"b\", 2);\nconst m2: string = m.set(\"a\", 1);\nclass Builder { v = 0; inc(): this { this.v++; return this; } }\nclass Fancy extends Builder { f = \"x\"; }\nconst b1: string = new Fancy().inc().f;\nconst b2: number = new Fancy().inc().f;\ninterface Gen<T> { val: T; again(): this; }\ndeclare const g: Gen<string>;\nconst g1: number = g.again().val;\n\nconst r1: Chain = sb;\nconst r2: Builder = new Fancy();\ninterface Other { n: number; add(x: number): Other; self: Other; }\nconst r4: Other = ch;\nconst r5: Chain = null as any as Other;\nexport {};\n",
		"/thistypes2/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/thistypes2/a.ts":              "interface Ch2 { n: number; self: this; again(): this; }\ndeclare const ch: Ch2;\nch.self = ch;\ninterface Fluent { (): this; }\ndeclare const fl: Fluent;\nfl()();\ninterface Dict { [key: string]: this; }\ndeclare const d: Dict;\nd.foo = d;\nd[\"foo\"] = d;\nconst dk: Dict = d[\"k\"];\ndeclare const mixed: Ch2 & { extra: number };\nconst mx: number = mixed.again().extra;\ninterface MA { self: this; }\ninterface MB { self: this; }\ninterface MM<T extends MA> { a?: T; }\ninterface MM<T extends MB> { b?: T; }\nclass C { n = 0; bad(): this { return new C(); } eq(o: this) { const s: string = o; } }\nclass R { readonly n = 0; id(): this { return this; } bad() { this.n = 1; } }\ninterface Box<T> { value: T; self: this; wrap: Box<this>; }\ndeclare const box: Box<string>;\nconst good: Box<string> = box.wrap.self.value;\ninterface G { id<T extends this>(x: T): T; }\ndeclare const g: G;\ng.id<G>(g);\nexport {};\n",
		"/thistypes3/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/thistypes3/a.ts":              "interface A3 { self: this; next: B3; }\ninterface B3 { self: this; next: A3; }\ninterface MM2<T extends A3> { a?: T; }\ninterface MM2<T extends B3> { b?: T; }\ndeclare const a3: A3;\nconst b3: B3 = a3;\nconst a3b: A3 = null as any as B3;\ninterface FA extends FB {}\ninterface FB { f<T extends this, U extends FA>(x: U): U; }\ndeclare const fa: FA;\nfa.f<FA, FA>(fa);\ninterface IC { self: this; }\ninterface IN { n: number; }\ndeclare const ix: IC & IN;\nconst iy: { self: IC & IN; n: number } = ix;\nexport {};\n",
		"/thistypes4/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/thistypes4/a.ts":              "interface IC2 { self: this; next: IC2; }\ninterface IN2 { n: number; }\ndeclare const ix2: IC2 & IN2;\nconst iy2: { next: { self: IC2 & IN2 }; n: number } = ix2;\ninterface A4 { self: this; next: B4; }\ninterface B4 { self: this; next: C4; }\ninterface C4 { self: this; next: A4; }\ninterface MM3<T extends A4> { a?: T; }\ninterface MM3<T extends B4> { b?: T; }\ninterface DD { id<T = this>(): T; }\ndeclare const dd: DD;\nconst dv = dd.id();\nconst dv2: number = dv;\nconst ds: string = dd.id<string>();\ninterface DBase { id<T = this>(): T; }\ninterface DSub extends DBase { n: number; }\ndeclare const dsub: DSub;\nconst dn: string = dsub.id().n;\nexport {};\n",
		"/thistypes5/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/thistypes5/a.ts":              "class GC<T> { x!: T; m(): this { this.nope; return this; } }\nclass GP<T> { x!: T; m() { this.nope2; } }\ninterface GBase<T> { id<U = this>(): U; v: T; }\ninterface GSub<T> extends GBase<T> { n: number; }\ndeclare const gs: GSub<string>;\nconst gn: string = gs.id().n;\nexport {};\n",
		"/thistypes6/tsconfig.json":     "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/thistypes6/a.ts":              "interface B6 { m<T extends this, U = T>(): U; }\ninterface D6 extends B6 { n: number; }\ndeclare const d6: D6;\nconst r6: string = d6.m<D6>().n;\nexport {};\n",
		"/missingprops/tsconfig.json":   "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops/a.ts":            "interface P { x: number; y: number; }\ninterface Q { x: number; }\ndeclare const q: Q;\nconst p1: P = q;\nfunction take(p: P) {}\ntake(q);\nfunction ret(): P { return q; }\nconst p2: P = { x: 1 };\nconst p3: { inner: P } = { inner: { x: 1 } };\ndeclare const qi: { inner: Q };\nconst p4: { inner: P } = qi;\ninterface Big { a: number; b: number; c: number; d: number; e: number; f: number; }\nconst b1: Big = { a: 1 };\nconst b2: Big = { a: 1, b: 2, c: 3 };\ninterface Opt { x: number; y?: number; }\nconst o1: Opt = {};\nconst u1: P | string = q;\nclass K { k = 1; }\nconst k1: K = {};\nconst arr: P[] = [q];\nconst pr1: P = 1;\nconst pr2: P = [1, 2];\ninterface Seven { a: 1; b: 2; c: 3; d: 4; e: 5; f: 6; g: 7; }\nconst s7: Seven = {};\nconst tup: [number, number] = [1] as number[];\ninterface WithFn { run(): void; size: number; }\nconst fn1: WithFn = () => {};\ndeclare const xi: Q & { z: string };\nconst xi2: P = xi;\nconst lit: { a: 1; b: 2 } = { a: 1 } as { a: 1 };\nexport {};\n",
		"/missingprops2/tsconfig.json":  "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops2/a.ts":           "declare const idx: { [key: string]: number };\nconst it1: { x: number; y: number } = idx;\nconst it2: { x: number } = idx;\ndeclare const idxi: { [key: string]: number } & { z: string };\nconst it3: { x: number; z: string } = idxi;\ndeclare const arr2: string[];\nconst it4: { length: number; push(...x: string[]): number; foo: number } = arr2;\nexport {};\n",
		"/missingprops3/tsconfig.json":  "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops3/a.ts":           "declare const tp1: [number];\nconst t1: { 0: number; tag: string } = tp1;\nconst t2: { a: number; b: number } = tp1;\ninterface HasM { m(x: number): string; }\ndeclare const fx: { f: HasM[\"m\"]; g: number };\nconst t3: { f: HasM[\"m\"]; g: number; h: string } = fx;\ndeclare const om: { n: number };\nconst t4: { n: number; m?(): void; k: string } = om;\nexport {};\n",
		"/missingprops4/tsconfig.json":  "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops4/a.ts":           "declare const e0: {};\nconst q1: { \"a-b\": number } = e0;\nconst q2: { \"it's\": number; 'x\"y': string } = e0;\ndeclare const tup1: [number];\nconst q3: { 0: number } = tup1;\nconst q4: { 0: string } = tup1;\ndeclare const tup2: [number, string?];\nconst q5: { 0: number; 1?: string } = tup2;\ndeclare const tupx: [number] & { z: 1 };\nconst q6: { 0: number; z: 1 } = tupx;\nexport {};\n",
		"/missingprops5/tsconfig.json":  "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops5/a.ts":           "declare const e1: {};\nconst w1: { \"a\\nb\": number } = e1;\nconst w2: { \"t\\tb\": number; \"c\\\\d\": number } = e1;\nexport {};\n",
		"/missingprops6/tsconfig.json":  "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops6/a.ts":           "declare const e2: {};\nconst v1: { \"a\\u2028b\": number } = e2;\nconst v2: { \"a\\u2029b\": number } = e2;\nconst v3: { \"a\\u0085b\": number } = e2;\nconst v4: { \"caf\\u00e9\": number } = e2;\nexport {};\n",
		"/missingprops7/tsconfig.json":  "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops7/a.ts":           "declare const e3: {};\nconst n1: { 1.5: number } = e3;\nconst n2: { 1e+21: number; 0.5: string } = e3;\nconst n3: { \"-1\": number } = e3;\ndeclare const tr: [number, ...string[]];\nconst tr1: { 0: number; 1: string; tag: string } = tr;\ndeclare const ti: [number] & { z: 1 };\nconst ti1: { 0: number; z: 1; tag: string } = ti;\ndeclare const ms: { \"a-b\"(): number };\nconst ms1: { \"a-b\": () => number } = ms;\nclass LC { \"a-b\" = 1; \"c d\"(): number { return 2; } }\nconst lc1: { \"a-b\": number; \"c d\": () => number } = new LC();\nenum LE { \"x-y\" = 1 }\nconst le1: number = LE[\"x-y\"];\nexport {};\n",
		"/missingprops8/tsconfig.json":  "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops8/a.ts":           "class C { static \"x-y\" = 1; static m() {} a = 1; }\nconst c: C = { a: 1 };\nclass D { \"x-y\"?(): void; b = 1; }\nconst d: D = { b: 1 };\nconst e: { \"\": number } = {};\nclass E { \"\"() {} }\nconst e2: E = {};\ninterface I { \"\"(): void }\nconst i: I = {};\nenum En { \"\" = 1 }\n",
		"/missingprops9/tsconfig.json":  "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops9/a.ts":           "declare class C {\n    static x: Missing;\n    static m(p: Missing): Missing;\n}\nconst x: { \"\": number } = { \"\": 1 };\nconst x2 = { \"\": 1 };\nconst x3: { \"\": number } = x2;\nconst y: { \"a-b\"(): void; m(): number } = { \"a-b\"() {}, m() { return 1 } };\nconst y2 = { \"a-b\"() {}, m() { return 1 } };\nconst y3: { \"a-b\"(): void; m(): number } = y2;\nconst z: { m(): number } = { m() { return \"s\" } };\nconst z2: { m(): number; k: number } = {};\n",
		"/missingprops10/tsconfig.json": "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops10/a.ts":          "const a1: { m(): number } = { async m() { return 1 } };\nconst a2: { m(): Promise<number> } = { async m() { return 1 } };\nconst f1: { m(): number } = { m: async () => 1 };\nconst g1 = { m<T>(x: T) { return x } };\nconst g2: number = g1.m(1);\nconst g3: string = g1.m(1);\nconst fe = function <T>(x: T) { return x };\nconst fe2: string = fe(1);\ninterface Cmp { cmp(x: string | number): void }\nconst v1: Cmp = { cmp(x: string) {} };\nconst v2: { cmp: (x: string | number) => void } = { cmp(x: string) {} };\n",
		"/missingprops11/tsconfig.json": "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops11/a.ts":          "const bad: () => Promise<void> = async function* () {};\nconst okg = async function* () {};\ndeclare const p: PromiseLike<number>;\nconst f = async () => p;\nconst bad2: Promise<PromiseLike<number>> = f();\nconst good2: Promise<number> = f();\nclass C {\n    y = \"s\";\n    run() {\n        return { x: 1, m() { return this.x; } };\n    }\n}\nconst lit = { x: 1, m() { return this.x; } };\nconst rs: string = lit.m();\nconst ctx: { x: string; m(): string } = { x: \"a\", m() { return this.x; } };\nconst gen = function* () { yield 1; yield \"a\"; return true; };\nconst g1: Generator<number | string, boolean, unknown> = gen();\nconst g2: Generator<number, boolean, unknown> = gen();\nlet o = { id<T>(x: T) { return x; } };\no = { id<T>(x: T) { return x; } };\n",
		"/missingprops12/tsconfig.json": "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/missingprops12/a.ts":          "class C {\n    x = 1;\n    run() {\n        const obj = { f: () => this.x, bad: missingName, m() {} };\n        const s: string = obj.f();\n    }\n}\n",
		"/use/tsconfig.json":            "{ \"compilerOptions\": { \"strict\": true, \"noEmit\": true }, \"files\": [\"a.ts\"] }",
		"/use/a.ts":                     "const xs = [1, 2, 3];\nconst doubled: number[] = xs.map(x => x * 2);\nconst evens = xs.filter(x => x % 2 === 0);\nconst total: number = xs.reduce((acc, x) => acc + x, 0);\nconst label: string = \"a,b\".split(\",\").join(\"-\").toUpperCase();\nconst m = new Map<string, number>();\nm.set(\"k\", 1);\nconst got: number | undefined = m.get(\"k\");\nconst set = new Set([1, 2]);\nconst has: boolean = set.has(1);\nconst keys: string[] = Object.keys({ a: 1 });\nconst text: string = JSON.stringify({ a: 1 });\nconsole.log(label, total, evens, doubled, got, has, keys, text);\nasync function load(): Promise<number> { return 1; }\nload().then(n => n.toFixed(2));\nconst bad1: string = xs.map(x => x * 2);\nconst bad2: number = \"s\".length.toString();\nconst bad3: boolean = m.size;\n",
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
	for _, config := range []string{"/es5/tsconfig.json", "/es2015/tsconfig.json", "/dom/tsconfig.json", "/default/tsconfig.json", "/use/tsconfig.json", "/async/tsconfig.json", "/overload/tsconfig.json", "/recursive/tsconfig.json", "/elaborate/tsconfig.json", "/recursive2/tsconfig.json", "/review42/tsconfig.json", "/review42b/tsconfig.json", "/review42c/tsconfig.json", "/review42d/tsconfig.json", "/review42e/tsconfig.json", "/review42f/tsconfig.json", "/recursive3/tsconfig.json", "/thisparam/tsconfig.json", "/thisparam2/tsconfig.json", "/variance/tsconfig.json", "/interfaces/tsconfig.json", "/interfaces2/tsconfig.json", "/interfaces3/tsconfig.json", "/thistypes/tsconfig.json", "/thistypes2/tsconfig.json", "/thistypes3/tsconfig.json", "/thistypes4/tsconfig.json", "/thistypes5/tsconfig.json", "/thistypes6/tsconfig.json", "/missingprops/tsconfig.json", "/missingprops2/tsconfig.json", "/missingprops3/tsconfig.json", "/missingprops4/tsconfig.json", "/missingprops5/tsconfig.json", "/missingprops6/tsconfig.json", "/missingprops7/tsconfig.json", "/missingprops8/tsconfig.json", "/missingprops9/tsconfig.json", "/missingprops10/tsconfig.json", "/missingprops11/tsconfig.json", "/missingprops12/tsconfig.json"} {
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
