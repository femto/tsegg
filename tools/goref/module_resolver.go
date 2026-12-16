package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/collections"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/module"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

type memHost struct {
	fs  vfs.FS
	cwd tspath.RootedDirectoryPath
}

func (h *memHost) FS() vfs.FS                                      { return h.fs }
func (h *memHost) GetCurrentDirectory() tspath.RootedDirectoryPath { return h.cwd }

func printMod(label string, rm *module.ResolvedModule) {
	if rm == nil || !rm.IsResolved() {
		fmt.Printf("  %s -> UNRESOLVED\n", label)
	} else {
		pid := ""
		if rm.PackageId.Name != "" {
			pid = rm.PackageId.String()
		}
		fmt.Printf("  %s -> file=%q ext=%q extLib=%v tsExt=%v orig=%q alt=%q pkg=%q\n",
			label, rm.ResolvedFileName, rm.Extension, rm.IsExternalLibraryImport,
			rm.ResolvedUsingTsExtension, rm.OriginalPath, rm.AlternateResult, pid)
	}
	if rm != nil {
		for _, d := range rm.ResolutionDiagnostics {
			fmt.Printf("    diag [%d] %s\n", d.Code(), d.Localize(locale.Default))
		}
	}
}

func main() {
	fs := vfstest.FromMap(map[string]any{
		"/repo/package.json": `{
			"name": "my-app",
			"version": "1.0.0",
			"type": "module",
			"exports": {
				".": "./dist/index.js",
				"./util": "./dist/util.js"
			},
			"imports": {
				"#internal": "./src/internal.ts",
				"#sub/*": "./src/sub/*.ts",
				"#ext": "pkg-types"
			}
		}`,
		"/repo/src/index.ts":                  "export const x = 1;",
		"/repo/src/util.ts":                   "export const u = 1;",
		"/repo/src/internal.ts":               "export const i = 1;",
		"/repo/src/sub/helper.ts":             "export const h = 1;",
		"/repo/src/dir/index.ts":              "export const d = 1;",
		"/repo/src/esm.mts":                   "export const m = 1;",
		"/repo/src/cjs.cts":                   "export const c = 1;",
		"/repo/src/data.json":                 `{"ok":true}`,
		"/repo/src/style.d.css.ts":            "declare const s: string; export default s;",
		"/repo/src/btn.ios.ts":                "export const ios = 1;",
		"/repo/src/btn.ts":                    "export const def = 1;",
		"/repo/gen/generated.ts":              "export const g = 1;",
		"/repo/custom-types/mytype/index.d.ts": "declare const mt: number;",

		// node_modules: pkg-types (types + peerDependencies)
		"/repo/node_modules/pkg-types/package.json": `{
			"name": "pkg-types",
			"version": "2.0.0",
			"main": "./dist/index.js",
			"types": "./dist/index.d.ts",
			"peerDependencies": {"peer-a": "^1.0.0", "peer-missing": "^1.0.0"}
		}`,
		"/repo/node_modules/pkg-types/dist/index.js":   "module.exports = {};",
		"/repo/node_modules/pkg-types/dist/index.d.ts": "export declare const a: number;",
		"/repo/node_modules/peer-a/package.json":       `{"name":"peer-a","version":"1.5.0"}`,

		// node_modules: @types/scope__lib (mangled scoped @types)
		"/repo/node_modules/@types/scope__lib/package.json": `{"name":"@types/scope__lib","version":"1.2.3","types":"index.d.ts"}`,
		"/repo/node_modules/@types/scope__lib/index.d.ts":   "export declare const scoped: boolean;",

		// node_modules: @types/node & not-needed @types/ignored
		"/repo/node_modules/@types/node/index.d.ts":       "declare module 'fs' {}",
		"/repo/node_modules/@types/ignored/package.json":  `{"name":"@types/ignored","typings":null}`,

		// node_modules: conditional exports + pattern trailers + null + fallback array
		"/repo/node_modules/cond-pkg/package.json": `{
			"name": "cond-pkg",
			"version": "3.0.0",
			"exports": {
				".": {
					"import": {"types": "./esm/index.d.mts", "default": "./esm/index.mjs"},
					"require": {"types": "./cjs/index.d.cts", "default": "./cjs/index.cjs"}
				},
				"./feat/*.js": "./dist/feat/*.js",
				"./blocked": null,
				"./fallback": ["./missing.js", "./dist/ok.js"],
				"./ver": {"types@>=5.0": "./dist/v5.d.ts", "default": "./dist/old.js"}
			}
		}`,
		"/repo/node_modules/cond-pkg/esm/index.d.mts":  "export {};",
		"/repo/node_modules/cond-pkg/cjs/index.d.cts":  "export {};",
		"/repo/node_modules/cond-pkg/dist/feat/a.d.ts": "export {};",
		"/repo/node_modules/cond-pkg/dist/ok.d.ts":     "export {};",
		"/repo/node_modules/cond-pkg/dist/v5.d.ts":     "export {};",

		// node_modules: exports resolves to JS while types exists at root (AlternateResult)
		"/repo/node_modules/alt-pkg/package.json": `{
			"name": "alt-pkg",
			"version": "1.0.0",
			"types": "./index.d.ts",
			"exports": {".": {"import": "./index.mjs"}}
		}`,
		"/repo/node_modules/alt-pkg/index.mjs":  "export const v = 1;",
		"/repo/node_modules/alt-pkg/index.d.ts": "export declare const v: number;",

		// node_modules: typesVersions
		"/repo/node_modules/tv-pkg/package.json": `{
			"name": "tv-pkg",
			"version": "1.0.0",
			"types": "index.d.ts",
			"typesVersions": {
				">=5.0": {
					"*": ["ts5/*"]
				}
			}
		}`,
		"/repo/node_modules/tv-pkg/index.d.ts":        "export declare const old: number;",
		"/repo/node_modules/tv-pkg/ts5/index.d.ts":    "export declare const v5: number;",
		"/repo/node_modules/tv-pkg/ts5/sub.d.ts":      "export declare const sub: number;",

		// node_modules: config package for ResolveConfig
		"/repo/node_modules/cfg-pkg/package.json":  `{"name":"cfg-pkg","tsconfig":"./base.json"}`,
		"/repo/node_modules/cfg-pkg/base.json":     `{"compilerOptions":{}}`,

		// symlinked package
		"/real/sym-pkg/package.json":  `{"name":"sym-pkg","version":"1.0.0","types":"index.d.ts"}`,
		"/real/sym-pkg/index.d.ts":    "export declare const s: number;",
		"/repo/node_modules/sym-pkg":  vfstest.Symlink("/real/sym-pkg"),
	}, tspath.CaseSensitive)

	host := &memHost{fs: fs, cwd: "/repo"}

	fmt.Println("=== NodeNext ESM & CJS")
	rNode := module.NewResolver(module.ResolverOptions{
		Host: host,
		CompilerOptions: &core.CompilerOptions{
			Module:           core.ModuleKindNodeNext,
			ModuleResolution: core.ModuleResolutionKindNodeNext,
			OutDir:           "/repo/dist",
			RootDir:          "/repo/src",
		},
	})
	cases := []struct {
		label string
		name  string
		file  tspath.RootedFilePath
		mode  core.ResolutionMode
	}{
		{"rel-esm-js-to-ts", "./util.js", "/repo/src/index.ts", core.ResolutionModeESM},
		{"rel-esm-extensionless", "./util", "/repo/src/index.ts", core.ResolutionModeESM},
		{"rel-cjs-extensionless", "./util", "/repo/src/index.ts", core.ResolutionModeCommonJS},
		{"rel-cjs-dir-index", "./dir", "/repo/src/index.ts", core.ResolutionModeCommonJS},
		{"rel-esm-dir-blocked", "./dir", "/repo/src/index.ts", core.ResolutionModeESM},
		{"rel-mjs-to-mts", "./esm.mjs", "/repo/src/index.ts", core.ResolutionModeESM},
		{"rel-cjs-to-cts", "./cjs.cjs", "/repo/src/index.ts", core.ResolutionModeCommonJS},
		{"rel-json", "./data.json", "/repo/src/index.ts", core.ResolutionModeESM},
		{"rel-arbitrary-css", "./style.css", "/repo/src/index.ts", core.ResolutionModeESM},
		{"nm-types-with-peers", "pkg-types", "/repo/src/index.ts", core.ResolutionModeESM},
		{"nm-scoped-at-types", "@scope/lib", "/repo/src/index.ts", core.ResolutionModeESM},
		{"exports-esm", "cond-pkg", "/repo/src/index.ts", core.ResolutionModeESM},
		{"exports-cjs", "cond-pkg", "/repo/src/index.ts", core.ResolutionModeCommonJS},
		{"exports-trailer", "cond-pkg/feat/a.js", "/repo/src/index.ts", core.ResolutionModeESM},
		{"exports-null-blocked", "cond-pkg/blocked", "/repo/src/index.ts", core.ResolutionModeESM},
		{"exports-fallback-arr", "cond-pkg/fallback", "/repo/src/index.ts", core.ResolutionModeESM},
		{"exports-versioned", "cond-pkg/ver", "/repo/src/index.ts", core.ResolutionModeESM},
		{"exports-alternate", "alt-pkg", "/repo/src/index.ts", core.ResolutionModeESM},
		{"imports-internal", "#internal", "/repo/src/index.ts", core.ResolutionModeESM},
		{"imports-wildcard", "#sub/helper", "/repo/src/index.ts", core.ResolutionModeESM},
		{"imports-external", "#ext", "/repo/src/index.ts", core.ResolutionModeESM},
		{"self-name-root", "my-app", "/repo/src/index.ts", core.ResolutionModeESM},
		{"self-name-sub", "my-app/util", "/repo/src/index.ts", core.ResolutionModeESM},
		{"typesVersions-root", "tv-pkg", "/repo/src/index.ts", core.ResolutionModeCommonJS},
		{"typesVersions-sub", "tv-pkg/sub", "/repo/src/index.ts", core.ResolutionModeCommonJS},
		{"symlink-real", "sym-pkg", "/repo/src/index.ts", core.ResolutionModeESM},
	}
	for _, tc := range cases {
		rm, _, _ := rNode.ResolveModuleName(tc.name, tc.file, tc.mode, nil)
		printMod(tc.label, rm)
	}

	fmt.Println("=== PreserveSymlinks")
	rPres := module.NewResolver(module.ResolverOptions{
		Host: host,
		CompilerOptions: &core.CompilerOptions{
			ModuleResolution: core.ModuleResolutionKindNodeNext,
			PreserveSymlinks: core.TSTrue,
		},
	})
	rmSym, _, _ := rPres.ResolveModuleName("sym-pkg", "/repo/src/index.ts", core.ResolutionModeESM, nil)
	printMod("symlink-preserved", rmSym)

	fmt.Println("=== Paths, RootDirs, ModuleSuffixes")
	pathsMap := collections.NewOrderedMapWithSizeHint[string, []string](2)
	pathsMap.Set("@/*", []string{"./src/*"})
	pathsMap.Set("exact-alias", []string{"./src/util.ts"})
	rBundler := module.NewResolver(module.ResolverOptions{
		Host: host,
		CompilerOptions: &core.CompilerOptions{
			ModuleResolution: core.ModuleResolutionKindBundler,
			Paths:            pathsMap,
			RootDirs:         []tspath.RootedDirectoryPath{"/repo/src", "/repo/gen"},
			ModuleSuffixes:   []string{".ios", ""},
		},
	})
	for _, tc := range []struct{ label, name string }{
		{"paths-wildcard", "@/util"},
		{"paths-exact", "exact-alias"},
		{"rootDirs-gen", "./generated"},
		{"suffix-ios", "./btn"},
	} {
		rm, _, _ := rBundler.ResolveModuleName(tc.name, "/repo/src/index.ts", core.ResolutionModeESM, nil)
		printMod(tc.label, rm)
	}

	fmt.Println("=== TypeReferenceDirectives")
	trNode, _ := rNode.ResolveTypeReferenceDirective("node", "/repo/src/index.ts", core.ResolutionModeESM, nil)
	fmt.Printf("  default node -> resolved=%v primary=%v file=%q\n", trNode.IsResolved(), trNode.Primary, trNode.ResolvedFileName)
	rCustomTR := module.NewResolver(module.ResolverOptions{
		Host: host,
		CompilerOptions: &core.CompilerOptions{
			ModuleResolution: core.ModuleResolutionKindBundler,
			TypeRoots:        []tspath.RootedDirectoryPath{"/repo/custom-types"},
		},
	})
	trCustom, _ := rCustomTR.ResolveTypeReferenceDirective("mytype", "/repo/src/index.ts", core.ResolutionModeESM, nil)
	fmt.Printf("  custom mytype -> resolved=%v primary=%v file=%q\n", trCustom.IsResolved(), trCustom.Primary, trCustom.ResolvedFileName)

	fmt.Println("=== ResolveConfig & AutomaticTypeDirectives")
	cfgRes := module.ResolveConfig("cfg-pkg", "/repo/tsconfig.json", fs)
	printMod("resolve-config", cfgRes)
	autoTypes := module.GetAutomaticTypeDirectiveNames(&core.CompilerOptions{Types: []string{"custom", "*"}}, "/repo", fs)
	fmt.Printf("  autoTypes=[%s]\n", strings.Join(autoTypes, ","))

	fmt.Println("=== AmbiguousRootDirDiagnostic")
	rAmb := module.NewResolver(module.ResolverOptions{
		Host: host,
		CompilerOptions: &core.CompilerOptions{
			Module:           core.ModuleKindNodeNext,
			ModuleResolution: core.ModuleResolutionKindNodeNext,
			OutDir:           "/repo/dist",
		},
	})
	rmAmb, _, _ := rAmb.ResolveModuleName("my-app", "/repo/src/index.ts", core.ResolutionModeESM, nil)
	printMod("self-name-ambiguous-root", rmAmb)

	fmt.Println("=== TraceResolution")
	rTrace := module.NewResolver(module.ResolverOptions{
		Host: host,
		CompilerOptions: &core.CompilerOptions{
			ModuleResolution: core.ModuleResolutionKindNodeNext,
			TraceResolution:  core.TSTrue,
		},
	})
	_, traces, _ := rTrace.ResolveModuleName("pkg-types", "/repo/src/index.ts", core.ResolutionModeESM, nil)
	for _, tr := range traces {
		fmt.Printf("  [%d] %s\n", tr.Message.Code(), tr.Message.Localize(locale.Default, tr.Args...))
	}
}
