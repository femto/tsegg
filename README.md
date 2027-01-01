# tsegg

The TypeScript compiler in [Egg](https://github.com/femto/egg): a faithful
port of TypeScript 7, the Go implementation of `tsc` in
[microsoft/TypeScript](https://github.com/microsoft/TypeScript), as
[tsrs](https://github.com/oxc-project/tsrs) is in Rust. The goal is the
same diagnostics and the same output as `tsc`, and every part of the port
is checked against what the Go code does.

## Status

| Part | State |
| --- | --- |
| Scanner, parser (with JSDoc), binder | ported |
| tsconfig.json and command line parsing | ported |
| Program: file loading, module resolution, lib files | ported |
| Checker | in progress: a simplified checker with control-flow narrowing, generic inference, type operators, cross-file checking, recursive type aliases and interfaces, polymorphic `this`, errors elaborated into literals, and the lib files (merged declarations, apparent types, overloads) |
| JavaScript emit | ESNext output: type erasure, enums and namespaces, parameter properties, const enum inlining |
| `tsc` command line | ported, without `--build`, `--watch` and `--init` |

Not there yet: declaration files, source maps, the CommonJS module
transform and downleveling to targets before ESNext, import elision,
incremental builds. In the checker, a type alias or interface that refers
to itself with other type arguments built from its own (`Pair<T[]>` inside
`Pair<T>`) is expanded 8 levels deep, then `any`, where Go resolves it
lazily to any depth; and types are instantiated eagerly, so checking does
more work than Go's.

## Using it

tsegg builds with Egg's `clutch` (the commit CI uses is pinned in
[.github/workflows/ci.yml](.github/workflows/ci.yml)):

```
clutch build                     # build/tsegg
build/tsegg                      # the project of the nearest tsconfig.json
build/tsegg -p path/to/project   # or of the one named
build/tsegg --ignoreConfig --target esnext file.ts
```

`tsegg` takes `tsc`'s options, prints diagnostics as `tsc` does (plain, or
`--pretty`; `FORCE_COLOR` turns on color) and exits with its statuses: 0
without diagnostics, 1 when there are diagnostics and the emit was skipped
(`noEmitOnError`, or an output that would overwrite an input), 2 when
there are diagnostics otherwise (also with `--noEmit`, which writes
nothing).

The lib files are TypeScript's bundled `lib.*.d.ts`, in `libs/`. As Go's
build without embedded files does, `tsegg` looks for them beside its
executable, then in the repository's `libs/` (for `build/tsegg`);
`TSEGG_LIBS` names another directory.

## How it is checked

```
tools/ref.sh                # fetch the TypeScript source being ported into ts-ref/
clutch test                 # every test/NAME.egg
clutch test checker_core    # one of them
tools/goref.sh NAME         # regenerate test/NAME.expected from the Go code
```

A test `test/NAME.egg` prints what its part of the port gives, and
`test/NAME.expected` is what the Go code gives for the same input:
`tools/goref/NAME.go` is a small Go program that `tools/goref.sh` runs
inside `ts-ref/`. CI regenerates every expected output and the generated
code (`tools/gen_*.rb`) and fails on any difference, so the port cannot
drift from the Go it follows. TypeScript's own test baselines are the
specification beyond that.

[PORTING.md](PORTING.md) says how Go becomes Egg: the same functions in
the same order, and the decisions made once for what Egg says differently.

## Layout

| Path | What |
| --- | --- |
| `src/` | the port, one directory per Go package (`ast`, `parser`, `binder`, `checker`, `compiler`, `execute`, ...); `src/main.egg` is the `tsegg` command |
| `test/` | the tests and their expected outputs |
| `tools/` | the Go reference programs (`goref/`) and the generators of the generated Egg code |
| `libs/` | the bundled lib files, copied from TypeScript |
| `ts-ref/` | the TypeScript checkout being ported (fetched, not committed) |

## License

Apache License 2.0, as TypeScript, of which tsegg is a derivative work;
see [LICENSE](LICENSE) and [NOTICE](NOTICE). `libs/` keeps TypeScript's
copyright notice (`libs/CopyrightNotice.txt`).
