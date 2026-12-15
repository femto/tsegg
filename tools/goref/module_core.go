package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/collections"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/module"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

func main() {
	fmt.Println("=== PackageId")
	pids := []module.PackageId{
		{Name: "lodash", Version: "4.17.21"},
		{Name: "@types/node", SubModuleName: "fs.d.ts", Version: "20.0.0", PeerDependencies: "(peer@1.0.0)"},
	}
	for _, p := range pids {
		fmt.Printf("  name=%q str=%q\n", p.PackageName(), p.String())
	}

	fmt.Println("=== IsApplicableVersionedTypesKey")
	for _, k := range []string{"types", "types@>=3.0", "types@<3.0", "types@<=7.1", "types@not-semver", "types@*"} {
		fmt.Printf("  %q -> %v\n", k, module.IsApplicableVersionedTypesKey(k))
	}

	fmt.Println("=== NodeModulePackageRoot")
	filePaths := []tspath.RootedFilePath{
		"/a/b/index.ts",
		"/a/node_modules/pkg/dist/index.d.ts",
		"/a/node_modules/@scope/pkg/dist/index.d.ts",
		"/a/node_modules/outer/node_modules/@s/inner/index.js",
		"/a/node_modules/file.d.ts",
	}
	for _, fp := range filePaths {
		fmt.Printf("  file %q -> %q\n", fp, module.NodeModulePackageRootForFile(fp))
	}
	dirPaths := []tspath.RootedDirectoryPath{
		"/a/b",
		"/a/node_modules/pkg",
		"/a/node_modules/pkg/sub",
		"/a/node_modules/@scope/pkg",
		"/a/node_modules/@scope/pkg/sub",
		"/a/node_modules/@scope/pkg/",
	}
	for _, dp := range dirPaths {
		fmt.Printf("  dir  %q -> %q\n", dp, module.NodeModulePackageRootForDirectory(dp))
	}

	fmt.Println("=== ParsePackageName & Mangle")
	for _, mn := range []string{"pkg", "pkg/sub/file", "@scope/pkg", "@scope/pkg/sub/file", "@scope"} {
		pn, rest := module.ParsePackageName(mn)
		mangled := module.MangleScopedPackageName(pn)
		typesPkg := module.GetTypesPackageName(pn)
		back := module.GetPackageNameFromTypesPackageName(typesPkg)
		fmt.Printf("  %q -> pn=%q rest=%q mangled=%q types=%q back=%q\n", mn, pn, rest, mangled, typesPkg, back)
	}
	fmt.Printf("  non-types back: %q\n", module.GetPackageNameFromTypesPackageName("lodash"))
	fmt.Printf("  unmangle plain: %q\n", module.UnmangleScopedPackageName("lodash"))

	fmt.Println("=== ComparePatternKeys")
	pairs := [][2]string{
		{"./a", "./b"},
		{"./a/*", "./b/*"},
		{"./a/b/*", "./a/*"},
		{"./a/*", "./a"},
		{"./a/*.js", "./a/*"},
		{"./a/*", "./a/*"},
	}
	for _, pr := range pairs {
		fmt.Printf("  cmp(%q, %q) = %d\n", pr[0], pr[1], module.ComparePatternKeys(pr[0], pr[1]))
	}

	fmt.Println("=== GetResolutionDiagnostic")
	diagCases := []struct {
		label   string
		opts    core.CompilerOptions
		rm      module.ResolvedModule
		isDecl  bool
	}{
		{"ts", core.CompilerOptions{}, module.ResolvedModule{Extension: tspath.ExtensionTs}, false},
		{"dts", core.CompilerOptions{}, module.ResolvedModule{Extension: tspath.ExtensionDts}, false},
		{"extra-ext", core.CompilerOptions{}, module.ResolvedModule{Extension: ".vue", ResolvedUsingExtraExtensions: true}, false},
		{"tsx-no-jsx", core.CompilerOptions{}, module.ResolvedModule{Extension: tspath.ExtensionTsx}, false},
		{"tsx-with-jsx", core.CompilerOptions{Jsx: core.JsxEmitReact}, module.ResolvedModule{Extension: tspath.ExtensionTsx}, false},
		{"jsx-no-jsx", core.CompilerOptions{Strict: core.TSTrue}, module.ResolvedModule{Extension: tspath.ExtensionJsx}, false},
		{"jsx-strict-no-allowjs", core.CompilerOptions{Jsx: core.JsxEmitPreserve, Strict: core.TSTrue}, module.ResolvedModule{Extension: tspath.ExtensionJsx}, false},
		{"jsx-strict-allowjs", core.CompilerOptions{Jsx: core.JsxEmitPreserve, Strict: core.TSTrue, AllowJs: core.TSTrue}, module.ResolvedModule{Extension: tspath.ExtensionJsx}, false},
		{"js-default", core.CompilerOptions{}, module.ResolvedModule{Extension: tspath.ExtensionJs}, false},
		{"js-strict", core.CompilerOptions{Strict: core.TSTrue}, module.ResolvedModule{Extension: tspath.ExtensionJs}, false},
		{"js-strict-noimp-false", core.CompilerOptions{Strict: core.TSTrue, NoImplicitAny: core.TSFalse}, module.ResolvedModule{Extension: tspath.ExtensionJs}, false},
		{"json-node16", core.CompilerOptions{Module: core.ModuleKindNode16}, module.ResolvedModule{Extension: tspath.ExtensionJson}, false},
		{"json-node20", core.CompilerOptions{Module: core.ModuleKindNode20}, module.ResolvedModule{Extension: tspath.ExtensionJson}, false},
		{"json-bundler", core.CompilerOptions{ModuleResolution: core.ModuleResolutionKindBundler}, module.ResolvedModule{Extension: tspath.ExtensionJson}, false},
		{"css-normal", core.CompilerOptions{}, module.ResolvedModule{Extension: ".css"}, false},
		{"css-decl", core.CompilerOptions{}, module.ResolvedModule{Extension: ".css"}, true},
		{"css-arb", core.CompilerOptions{AllowArbitraryExtensions: core.TSTrue}, module.ResolvedModule{Extension: ".css"}, false},
	}
	for _, dc := range diagCases {
		sf := &ast.SourceFile{IsDeclarationFile: dc.isDecl}
		msg := module.GetResolutionDiagnostic(&dc.opts, &dc.rm, sf)
		code := int32(0)
		if msg != nil {
			code = msg.Code()
		}
		fmt.Printf("  %s -> %d\n", dc.label, code)
	}

	fmt.Println("=== TryGetJSExtensionForFile")
	for _, fn := range []string{"a.ts", "a.d.ts", "a.tsx", "a.js", "a.jsx", "a.json", "a.mts", "a.d.mts", "a.mjs", "a.cts", "a.d.cts", "a.cjs", "a.css"} {
		e1 := module.TryGetJSExtensionForFile(fn, &core.CompilerOptions{})
		e2 := module.TryGetJSExtensionForFile(fn, &core.CompilerOptions{Jsx: core.JsxEmitPreserve})
		fmt.Printf("  %s -> default=%q preserve=%q\n", fn, e1, e2)
	}

	fmt.Println("=== CompilerOptions")
	coCases := []struct {
		label string
		opts  core.CompilerOptions
	}{
		{"default", core.CompilerOptions{}},
		{"node16", core.CompilerOptions{Module: core.ModuleKindNode16}},
		{"nodenext", core.CompilerOptions{Module: core.ModuleKindNodeNext}},
		{"node20", core.CompilerOptions{Module: core.ModuleKindNode20}},
		{"explicit-bundler", core.CompilerOptions{Module: core.ModuleKindNode16, ModuleResolution: core.ModuleResolutionKindBundler}},
	}
	for _, cc := range coCases {
		fmt.Printf("  %s -> modRes=%s json=%v allowJs=%v exports=%v imports=%v allowTsExt=%v strictOpt=%v\n",
			cc.label, cc.opts.GetModuleResolutionKind().String(), cc.opts.GetResolveJsonModule(), cc.opts.GetAllowJS(),
			cc.opts.GetResolvePackageJsonExports(), cc.opts.GetResolvePackageJsonImports(),
			cc.opts.GetAllowImportingTsExtensions(), cc.opts.GetStrictOptionValue(core.TSUnknown))
	}
	coExtra := core.CompilerOptions{
		ResolvePackageJsonExports:       core.TSFalse,
		ResolvePackageJsonImports:       core.TSFalse,
		RewriteRelativeImportExtensions: core.TSTrue,
		Strict:                          core.TSFalse,
		CheckJs:                         core.TSTrue,
	}
	fmt.Printf("  extra -> allowJs=%v exports=%v imports=%v allowTsExt=%v strictOpt(unk)=%v strictOpt(true)=%v\n",
		coExtra.GetAllowJS(), coExtra.GetResolvePackageJsonExports(), coExtra.GetResolvePackageJsonImports(),
		coExtra.GetAllowImportingTsExtensions(), coExtra.GetStrictOptionValue(core.TSUnknown), coExtra.GetStrictOptionValue(core.TSTrue))

	roots, fromCfg := (&core.CompilerOptions{}).GetEffectiveTypeRoots("/a/b/c")
	rootStrs := make([]string, len(roots))
	for i, r := range roots {
		rootStrs[i] = r.AsString()
	}
	fmt.Printf("  typeRoots fromCfg=%v [%s]\n", fromCfg, strings.Join(rootStrs, ", "))

	rootsCfg, fromCfg2 := (&core.CompilerOptions{ConfigFilePath: "/proj/tsconfig.json"}).GetEffectiveTypeRoots("/other")
	rootCfgStrs := make([]string, len(rootsCfg))
	for i, r := range rootsCfg {
		rootCfgStrs[i] = r.AsString()
	}
	fmt.Printf("  typeRoots(cfg) fromCfg=%v [%s]\n", fromCfg2, strings.Join(rootCfgStrs, ", "))

	rootsExp, fromCfg3 := (&core.CompilerOptions{TypeRoots: []tspath.RootedDirectoryPath{"/custom/types"}}).GetEffectiveTypeRoots("/other")
	rootExpStrs := make([]string, len(rootsExp))
	for i, r := range rootsExp {
		rootExpStrs[i] = r.AsString()
	}
	fmt.Printf("  typeRoots(explicit) fromCfg=%v [%s]\n", fromCfg3, strings.Join(rootExpStrs, ", "))

	pathsMap := collections.NewOrderedMapWithSizeHint[string, []string](1)
	pathsMap.Set("@/*", []string{"./src/*"})
	fmt.Printf("  pathsBase empty=%q cwd=%q explicit=%q wildcard=%v/%v\n",
		(&core.CompilerOptions{}).GetPathsBasePath("/cwd"),
		(&core.CompilerOptions{Paths: pathsMap}).GetPathsBasePath("/cwd"),
		(&core.CompilerOptions{Paths: pathsMap, PathsBasePath: "/base"}).GetPathsBasePath("/cwd"),
		(&core.CompilerOptions{Types: []string{"node"}}).UsesWildcardTypes(),
		(&core.CompilerOptions{Types: []string{"node", "*"}}).UsesWildcardTypes())

	fmt.Println("=== ParsedPatterns")
	om := collections.NewOrderedMapWithSizeHint[string, []string](4)
	om.Set("exact", []string{"./exact.ts"})
	om.Set("@app/*", []string{"./src/*"})
	om.Set("@app/ui/*", []string{"./src/ui/*"})
	om.Set("bad/*/*", []string{"./bad/*"})
	pp := module.TryParsePatterns(om)
	for _, cand := range []string{"exact", "@app/foo", "@app/ui/btn", "bad/a/b", "other"} {
		m := module.MatchPatternOrExact(pp, cand)
		if m.IsValid() {
			fmt.Printf("  %q -> text=%q star=%d matched=%q\n", cand, m.Text, m.StarIndex, m.MatchedText(cand))
		} else {
			fmt.Printf("  %q -> none\n", cand)
		}
	}

	fmt.Println("=== StaticResolutions")
	_, errEmpty := module.NewStaticResolutions([]module.StaticResolutionEntry{{ModuleName: ""}}, false, "/repo", tspath.CaseSensitive)
	fmt.Printf("  empty err=%v\n", errEmpty != nil)
	_, errDup := module.NewStaticResolutions([]module.StaticResolutionEntry{
		{ModuleName: "dup", ContainingDirectory: "/Repo/Src"},
		{ModuleName: "dup", ContainingDirectory: "/repo/src"},
	}, false, "/repo", tspath.CaseInsensitive)
	fmt.Printf("  dup(insensitive) err=%v\n", errDup != nil)

	esm := core.ResolutionModeESM
	sr, err := module.NewStaticResolutions([]module.StaticResolutionEntry{
		{ModuleName: "provided", Result: &module.ResolvedModule{ResolvedFileName: "/global.d.ts"}},
		{ModuleName: "provided", ContainingDirectory: "/repo/src", Result: &module.ResolvedModule{ResolvedFileName: "/directory.d.ts"}},
		{ModuleName: "provided", ResolutionMode: &esm, Result: &module.ResolvedModule{ResolvedFileName: "/esm.d.ts"}},
		{ModuleName: "provided", ContainingDirectory: "/repo/src", ResolutionMode: &esm, Result: &module.ResolvedModule{ResolvedFileName: "/directory-esm.d.ts"}},
		{ModuleName: "unresolved"},
	}, false, "/repo", tspath.CaseSensitive)
	if err != nil {
		panic(err)
	}
	staticResolver := module.NewStaticResolver(nil, sr)
	srTests := []struct {
		name string
		file tspath.RootedFilePath
		mode core.ResolutionMode
	}{
		{"provided", "/repo/src/index.ts", core.ResolutionModeESM},
		{"provided", "/repo/src/index.ts", core.ResolutionModeCommonJS},
		{"provided", "/repo/other/index.ts", core.ResolutionModeESM},
		{"provided", "/repo/other/index.ts", core.ResolutionModeCommonJS},
		{"unresolved", "/repo/src/index.ts", core.ResolutionModeESM},
		{"missing", "/repo/src/index.ts", core.ResolutionModeESM},
	}
	for _, st := range srTests {
		res, _, _ := staticResolver.ResolveModuleName(st.name, st.file, st.mode, nil)
		if res == nil {
			fmt.Printf("  %s (%s, %d) -> nil\n", st.name, st.file, st.mode)
		} else {
			fmt.Printf("  %s (%s, %d) -> %q\n", st.name, st.file, st.mode, res.ResolvedFileName)
		}
	}
}
