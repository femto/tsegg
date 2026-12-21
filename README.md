# tsegg

The TypeScript compiler in [Egg](https://github.com/femto/egg): a faithful
port of TypeScript 7, the Go implementation of `tsc` in
[microsoft/TypeScript](https://github.com/microsoft/TypeScript), as
[tsrs](https://github.com/oxc-project/tsrs) is in Rust. The goal is the
same diagnostics and the same output as `tsc`, checked against
TypeScript's own test baselines.

The port has the scanner, parser, binder, a checker in progress, tsconfig
parsing, the program and JavaScript emit, behind a `tsc` command line.
[PORTING.md](PORTING.md) says how Go becomes Egg.

```
clutch build                     # build/tsegg
build/tsegg                      # the project of the nearest tsconfig.json
build/tsegg -p path/to/project   # or of the one named
build/tsegg --ignoreConfig --noLib --target esnext file.ts
```

It prints diagnostics as `tsc` does and exits with its statuses: 0 without
diagnostics, 1 when there are diagnostics and the emit was skipped
(`noEmitOnError`, or an output that would overwrite an input), 2 when
there are diagnostics otherwise (also with `--noEmit`, which writes
nothing). Not there
yet: the lib files (every program is a `noLib` one, so the global types
`Array`, `Object`, ... must be declared by the program's own files),
declaration files, source maps, the CommonJS module transform and
downleveling to targets before ESNext, import elision, `--build`,
`--watch` and incremental builds.

```
tools/ref.sh      # fetch the TypeScript source being ported into ts-ref/
```

## License

Apache License 2.0, as TypeScript, of which tsegg is a derivative work;
see [LICENSE](LICENSE) and [NOTICE](NOTICE).
