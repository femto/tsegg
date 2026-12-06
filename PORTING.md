# Porting guide: TypeScript 7 (Go) to Egg

tsegg is a faithful port of the TypeScript 7 compiler, the Go code in
`tsc/internal/` of microsoft/TypeScript at the commit `tools/ref.sh`
pins, to [Egg](https://github.com/femto/egg). `tools/ref.sh` fetches that
source into `ts-ref/`. [tsrs](https://github.com/oxc-project/tsrs), the
Rust port of the same code, showed the approach; this guide follows its
`docs/PORTING.md` where Egg allows.

The port is **mechanical and faithful**: the same algorithms, the same
functions in the same order, the same order of operations, the same
diagnostics (code, position, message, order). Behavior that matches the Go
code is correct, and an "improvement" is a bug. Every Egg function should
be recognizable next to its Go original. Do not redesign; when Egg cannot
say what the Go says, the way around it is decided once, here, and used
everywhere.

## Acceptance

TypeScript's own tests are the specification: the 12,600 compiler and
conformance cases in `ts-ref/tsc/testdata/tests/cases/` and the baselines
the Go code produces for them in `ts-ref/tsc/testdata/baselines/reference/`
(diagnostics, types, symbols, emitted JavaScript and declarations). A
difference from a baseline is a bug in tsegg. Before the checker exists,
each stage is compared on what it produces: the scanner's tokens, the
parser's tree.

A test `test/NAME.egg` prints what its part of the port gives, and
`test/NAME.expected` is what the Go code gives: `tools/goref/NAME.go`, a
small Go program that `tools/goref.sh NAME` runs inside `ts-ref/`, where it
may import `tsc/internal` packages. CI makes every `.expected` file and
generated file again and fails if one changed.

## Layout

One directory per Go package, one Egg file per Go file, with the same base
name: `tsc/internal/scanner/scanner.go` is `src/scanner/scanner.egg`. A
very large Go file is split by line range into `name_1.egg`,
`name_2.egg`, and so on. Functions stay in the order of the Go file. Go
tests (`*_test.go`) become `test/<package>_<name>.egg`.

Files of one Go package share a namespace in Go but not in Egg: a file
imports the others it uses (`const utilities = @import("utilities.egg")`)
and qualifies their names. Imports may form cycles.

## Naming

- Functions, methods and fields: the snake_case of the Go name, always.
  An acronym run is one word: `getJSXElementType` is `get_jsx_element_type`,
  `isESSymbol` is `is_es_symbol`, `ID` is `id`; so is `JSDoc`, as in tsrs:
  `getTypeOfJSDoc` is `get_type_of_jsdoc`. `tools/names.rb` does this for
  the generators.
- Types: UpperCamelCase, including unexported Go types
  (`configFileEntry` is `ConfigFileEntry`).
- Constants: SCREAMING_SNAKE_CASE. Flag constants keep their Go names
  after the prefix (`ast.KindIdentifier` is `ast.KIND_IDENTIFIER`).
- A name that is an Egg keyword gets a trailing `_`: `type_`, `error_`,
  `enum_`. So does an unexported Go function whose snake_case is that of an
  exported one in its package (`getPathComponentsRelativeTo` next to
  `GetPathComponentsRelativeTo` is `get_path_components_relative_to_`), and
  a local or parameter named like a function of its file, which Egg does not
  let it shadow (`pathComponents` is `path_components_`).
- Go getters `Foo()` over a field `foo` are `foo()`; setters are `set_foo`.

## Memory: ids, not pointers

Go objects that are referenced by pointer, live long, refer to each other
in cycles and compare by identity (nodes, symbols, types, signatures,
flow nodes, mappers, inference contexts) live in stores that a program or
a checker owns, and are referred to by a typed 32-bit id: `NodeId`,
`SymbolId`, `TypeId`, and so on. tsrs reaches the same layout with
32-bit arena handles behind `unsafe`; in Egg an id is an index, so the port
needs no `allow unsafe`.

- An id is a `u32` index into its store. Id 0 is never handed out and is
  Go's `nil`: a Go `*T` that may be nil is the same id type, tested
  against 0.
- `node.Parent` is `p.parent(n)`: reading through an id needs the store,
  which is passed down as the Go code passes its receiver.
- Ids compare by identity, as Go pointers do.
- What Go allocates for the whole run stays allocated for the whole run,
  as in tsrs: source text is a `str`, and the front end's stores are freed
  when the program is.

## Go constructs Egg needed

Go constructs Egg did not have, and how each is settled. Where Egg needed
a change, it landed in Egg first, before the code that needs it is ported.

- **switch on integers** (about 400 switches in the checker, on
  `ast.Kind`, flags and characters): Egg's `switch` on an integer
  (femto/egg#157). Its arms are constants, several of them or an inclusive
  range (`'a'...'z'`), and it ends with an `else`. Go's `switch x` is that
  `switch`; a Go `switch` with no subject is an `if` chain.
- **Named types** (242 over integers, such as ids, `Kind` and flags; 55
  over strings, such as `tspath.Path`): Egg's distinct types
  (femto/egg#159), `const NodeId = distinct u32`. One has its base's
  operators (`flags & f != 0`), mixes with nothing else but through `@as`,
  may have methods, and is a map key when its base is.
- **Closures** (about 700 function literals in the checker, 436 passed
  straight to a call, as in `c.mapType(t, func(t *Type) *Type { ... })`, 69
  bound to a local): Egg's closures (femto/egg#162), `fn(t: TypeId) TypeId
  { ... }`. A closure reads and assigns the variables around it, as Go's
  does, and is second-class: called, passed to a function parameter (which
  borrows it), or named by a local `const`. A Go closure that is stored or
  returned is ported as a struct of what it captures and a function.
- **Methods across files.** `*Checker` has methods in dozens of files,
  and Egg methods live inside their type's declaration. A method is a
  method in the Go file that declares the type; one in any other file is a
  function of that file whose first parameter is the receiver:
  `func (c *Checker) getTypeOfSymbol(symbol *ast.Symbol) *Type` in
  `checker.go` and the same in `relater.go` become
  `c.get_type_of_symbol(s)` and `relater.get_type_of_symbol(&c, s)`,
  with `inout c: Checker`.
- **Strings built at run time** (`CombinePaths`, `NormalizePath` and
  the like, which Go's GC cleans up after): a function that builds a
  string returns an owned `Buf(u8)`, which its caller frees or keeps, also
  where Go returns its argument unchanged on a fast path; it takes text as
  `[]u8` or `str`; one that only ever returns a part of its argument
  returns a slice of it (`[]u8 from p`). A string kept for long (a source
  file's name, a long-lived map's key) is made a `str` once, with
  `a.leak`, where it is kept.
- **Go's standard library**: what tsgo uses of it is ported too, under
  `src/go/` (`strings.EqualFold`, `unicode.ToLower`, ...), with the tables
  of the Go toolchain that `tools/goref.sh` runs (`tools/gen/`). Go's
  built-in functions Egg lacks (`max`, `min`) are in `src/go/builtin.egg`.
- **Variadic and list parameters.** A Go `paths ...string` is a slice of
  slices, `paths: [][]u8` (femto/egg#169), made at the call from an array
  literal: `CombinePaths(dir, name)` is
  `tspath.combine_paths(a, dir, [_][]u8{ name }[0..])`, and a call with
  none passes `[_][]u8{ "" }[0..0]`. A `[]string` parameter that callers
  fill from fixed lists of literals (extensions) is a `[]str`. A `[]string`
  result is a `Buf(Buf(u8))`, passed on borrowed as `cs[0..]`, a
  `[]Buf(u8)`.
- **Several results.** Go's `(string, bool)` is a `?T`: null is false.
- **Package-level lists.** Egg's top-level constants hold no arrays, so a
  Go `var xs = []string{...}` is made at compile time:
  `const XS = comptime statics.strs(@comptimeAllocator(), [_]str{ ... }[0..])`
  (`src/statics.egg`; a `[][]string` is `statics.groups`, its groups
  separated by `"|"`), passed on as `XS[0..]`.
- **core's generic helpers** (`core.IfElse`, `Some`, `Find`, `Filter`, ...)
  are not ported as functions: each call is written out where it is, as an
  `if` expression or a loop, keeping Go's order of evaluation (`IfElse`
  evaluates both values first).
- **Diagnostic arguments** (`args ...any`, 523 calls in the checker):
  `diagnostics.StringifyArgs` turns them into `[]string` at once, so they
  are a `[]str`, written as an array literal at the call:
  `c.error(node, d.CANNOT_FIND_NAME_0, [_]str{ name }[0..])`. Text built for
  one (a type printed, a number) is kept with `a.leak`: diagnostics live
  until the program ends, as in Go.
- **Interfaces** (about 25, almost all hosts and plug-in points): settled
  one by one, and each is listed below. One whose implementations are a
  closed set is a `union(enum)` of them. An open one (a host, `vfs.FS`, a
  resolver) is a struct of function values, each taking the implementation's
  context as its first parameter, since an Egg function value captures
  nothing.

## The parser

- `parser.go` is one `src/parser/parser.egg`: `Parser`'s methods are its
  methods, with the receiver named `p` as in Go; `jsdoc.go`'s and
  `reparser.go`'s are functions taking `inout p: Parser`.
- `ParseSourceFile` takes the program's `AstStore` and `DiagnosticStore`
  and hands them back with the file (`ParseResult`): Go's parser owns its
  factory, and an Egg struct cannot hold a reference. Counts Go keeps per
  factory (`NodeCount`, `TextCount`) count from where the file began.
- `(*Parser).parseStatement` passed as a callback is
  `Parser.parse_statement` (femto/egg#175); a Go closure
  `func(p *Parser) bool { ... }` is `fn(inout p2: Parser) bool { ... }`.
- Go's scanner reports errors through a callback set by `SetOnError`; the
  Egg scanner keeps them, and the parser hands them to `scan_error` right
  after each call that scans (`report_scan_errors`), so they come in Go's
  order.
- Go marks a missing `NodeList` by its backing array; the parser keeps the
  ids of the lists `createMissingList` made.
- Parts not ported yet are functions that panic with `not ported: <Go
  name>` at their place in Go's order; calls into packages not ported yet
  (pragmas, external module references, the JSDoc cache) are marked
  `// not ported yet:` where Go makes them.
- Message arguments are `[_]str{ ... }[0..]`, and no arguments are
  `NO_ARGS[0..]`.

## Generated code

Go files generated from a schema are not ported: their generator is, as a
Ruby script under `tools/` that reads the same schema from `ts-ref/` and
writes the Egg file. Following a new TypeScript commit is then running it
again.

- `internal/ast/ast_generated.go` and `kind_generated.go`, from
  `tools/scripts/tsc/ast.json` by `generate-go-ast.ts`: `tools/gen_ast.rb`
  writes `src/ast/kind_generated.egg` (a `Kind` is a `distinct i16`;
  `KindIdentifier` is `KIND_IDENTIFIER`) and `src/ast/ast_generated.egg`
  (`NodeId` is a `distinct u32`, id 0 is nil). A node is a `NodeId`. Its header (kind,
  flags, position, end, parent) is a row of a `MultiArrayList`, and the data
  of each kind of node is a store of its own, which the header indexes.
  The `AstStore`, one per program, is Go's `NodeFactory`:
  `f.NewIfStatement(e, t, nil)` is `f.new_if_statement(a, e, t, ast.NODE_ID_NONE)`,
  with Go's parameters in Go's order; `n.AsIfStatement()` is
  `f.if_statement(n)`, a copy of the node's data (with Go's kind check),
  and a field is written with `f.set_if_statement_expression(n, v)`. A
  `*NodeList` is a `NodeListId` (`f.new_node_list(a, nodes)` copies the
  nodes in), `ForEachChild(v)` is `f.for_each_child(n, v)` with a closure,
  and `IsIfStatement`, `Name()`, `Modifiers()` and the kind guards
  (`IsTokenKind`) are generated too. `Update*`, `VisitEachChild`, `Clone`
  and the subtree facts come with the transformers. Nodes Go writes by hand
  (`SourceFile`) are in `src/ast/ast.egg`. `tools/check_gen_ast.rb` checks
  every `New*` and `ForEachChild` against Go's generated file.
- `internal/diagnostics/diagnostics_generated.go`, from
  `diagnosticMessages.json`: `tools/gen_diagnostics.rb`.
- `internal/stringutil/identifier_parts_generated.go` (Unicode 15.1.0
  identifier start/part range tables) is read by `tools/gen_unicode.rb`,
  which writes `src/stringutil/identifier_parts_generated.egg`.

## Interfaces

None is ported yet.
