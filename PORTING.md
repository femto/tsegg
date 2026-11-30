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
  `isESSymbol` is `is_es_symbol`, `ID` is `id`.
- Types: UpperCamelCase, including unexported Go types
  (`configFileEntry` is `ConfigFileEntry`).
- Constants: SCREAMING_SNAKE_CASE. Flag constants keep their Go names
  after the prefix (`ast.KindIdentifier` is `ast.KIND_IDENTIFIER`).
- A name that is an Egg keyword gets a trailing `_`: `type_`, `error_`,
  `enum_`.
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

## What Egg lacks

Go constructs that Egg does not have yet, and how each is settled. Where
Egg needs a change, it lands in Egg first, before the code that needs it
is ported.

- **switch on integers** (about 400 switches in the checker, on
  `ast.Kind`, flags and characters). Egg gets a `switch` on integers whose
  arms are constants, several of them or an inclusive range
  (`'a'...'z'`), with an `else`. Go's `switch` is that `switch`; a Go
  `switch` with no subject is an `if` chain.
- **Distinct id types.** Egg gets distinct types,
  `const NodeId = distinct u32`: an id does not mix with a `u32` or with
  another id type, compares with `==` and is a map key.
- **Closures** (about 700 function literals in the checker, nearly all
  passed straight to a call, as in `someType(t, func(t *Type) bool { ...
  })`). Egg gets second-class closures: a function literal that borrows
  the locals it uses, passed as an argument and never stored, as a slice
  is. A Go closure that is stored is ported as a struct of what it
  captures and a function.
- **Methods across files.** `*Checker` has methods in dozens of files,
  and Egg methods live inside their type's declaration. A method is a
  method in the Go file that declares the type; one in any other file is a
  function of that file whose first parameter is the receiver:
  `func (c *Checker) getTypeOfSymbol(symbol *ast.Symbol) *Type` in
  `checker.go` and the same in `relater.go` become
  `c.get_type_of_symbol(s)` and `relater.get_type_of_symbol(&c, s)`,
  with `inout c: Checker`.
- **Interfaces and `...any`.** Go interfaces (node data, the file system,
  hosts) and the variadic arguments of diagnostics are settled when the
  first code that needs them is ported.
