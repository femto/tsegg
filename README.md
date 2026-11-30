# tsegg

The TypeScript compiler in [Egg](https://github.com/femto/egg): a faithful
port of TypeScript 7, the Go implementation of `tsc` in
[microsoft/TypeScript](https://github.com/microsoft/TypeScript), as
[tsrs](https://github.com/oxc-project/tsrs) is in Rust. The goal is the
same diagnostics and the same output as `tsc`, checked against
TypeScript's own test baselines.

Nothing works yet: the port starts with the scanner and moves on to the
parser, the binder, the checker and emit. [PORTING.md](PORTING.md) says how
Go becomes Egg.

```
tools/ref.sh      # fetch the TypeScript source being ported into ts-ref/
```

## License

Apache License 2.0, as TypeScript, of which tsegg is a derivative work;
see [LICENSE](LICENSE) and [NOTICE](NOTICE).
