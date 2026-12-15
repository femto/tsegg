// What test/packagejson.egg must print, from the Go code it ports:
// packagejson.Parse, Expected[T], ExportsOrImports classification,
// duplicate-key handling, and PackageJson.GetVersionPaths traces.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/packagejson"
)

func fmtExpStr(e packagejson.Expected[string]) string {
	return fmt.Sprintf("present=%v valid=%v null=%v actual=%s val=%q",
		e.IsPresent(), e.IsValid(), e.Null, e.ActualJSONType(), e.Value)
}

func fmtExportsKind(e packagejson.ExportsOrImports) string {
	if !e.IsPresent() {
		return "absent"
	}
	return fmt.Sprintf("type=%s subpaths=%v imports=%v conditions=%v",
		e.Type.String(), e.IsSubpaths(), e.IsImports(), e.IsConditions())
}

func main() {
	cases := []struct {
		name string
		json string
	}{
		{
			name: "full valid package.json",
			json: `{
				"name": "my-pkg",
				"version": "1.2.3",
				"type": "module",
				"main": "./dist/index.js",
				"types": "./dist/index.d.ts",
				"dependencies": { "a": "^1.0.0" },
				"devDependencies": { "b": "2.0.0" },
				"exports": { ".": { "import": "./esm.js", "default": "./cjs.js" } },
				"imports": { "#internal/*": "./src/*.js" },
				"typesVersions": {
					"bad-range": { "*": ["bad/*"] },
					">=5.0": { "*": ["ts5/*", "fallback/*"] }
				},
				"typescript": {
					"contentMapper": {
						"exec": ["node", "map.js"],
						"dynamicConfig": true
					}
				}
			}`,
		},
		{
			name: "wrong types and null",
			json: `{
				"name": 123,
				"version": null,
				"main": true,
				"dependencies": { "a": 1 },
				"exports": { ".": "./a.js", "default": "./b.js" },
				"typesVersions": []
			}`,
		},
		{
			name: "duplicate keys and empty conditions",
			json: `{
				"name": "first",
				"name": "second",
				"exports": {},
				"typesVersions": { "<3.0": { "*": ["old/*"] } }
			}`,
		},
		{
			name: "matching typesVersions non-object",
			json: `{
				"name": "tv-bad",
				"typesVersions": { ">=4.0": "not-an-object" }
			}`,
		},
		{
			name: "invalid json",
			json: `{bad`,
		},
		{
			name: "null root",
			json: `null`,
		},
		{
			name: "null elements in string collections",
			json: `{"dependencies":{"a":null,"b":"1"},"typescript":{"contentMapper":{"exec":["node",null]}}}`,
		},
		{
			name: "duplicate keys in dependencies map",
			json: `{"dependencies":{"a":"1","a":"2"}}`,
		},
		{
			name: "unpaired surrogate",
			json: `{"exports":"\ud800"}`,
		},
		{
			name: "overflow number",
			json: `{"exports":1e400}`,
		},
	}

	for _, tc := range cases {
		fmt.Printf("=== %s\n", tc.name)
		fields, err := packagejson.Parse([]byte(tc.json))
		if err != nil {
			fmt.Println("  parseable=false")
			continue
		}
		pj := &packagejson.PackageJson{Fields: fields, Parseable: true}
		fmt.Println("  parseable=true")
		fmt.Printf("  name: %s\n", fmtExpStr(pj.Name))
		fmt.Printf("  version: %s\n", fmtExpStr(pj.Version))
		fmt.Printf("  type: %s\n", fmtExpStr(pj.Type))
		fmt.Printf("  main: %s\n", fmtExpStr(pj.Main))
		fmt.Printf("  types: %s\n", fmtExpStr(pj.Types))
		fmt.Printf("  depsValid=%v hasA=%v hasB=%v hasC=%v\n",
			pj.Dependencies.IsValid(), pj.HasDependency("a"), pj.HasDependency("b"), pj.HasDependency("c"))
		fmt.Printf("  exports: %s\n", fmtExportsKind(pj.Exports))
		fmt.Printf("  imports: %s\n", fmtExportsKind(pj.Imports))
		fmt.Printf("  contentMapperValid=%v\n", pj.ContentMapper.IsValid())
		if cm, ok := pj.ContentMapper.GetValue(); ok {
			fmt.Printf("  cm.exec=%v cm.dynamic=%v\n", strings.Join(cm.Exec.Value, ","), cm.DynamicConfig.Value)
		}
		vp := pj.GetVersionPaths(func(msg *diagnostics.Message, args ...any) {
			fmt.Printf("  trace %d: %s\n", msg.Code(), msg.Localize(locale.Default, args...))
		})
		fmt.Printf("  versionPaths exists=%v ver=%q\n", vp.Exists(), vp.Version)
		if vp.Exists() {
			for k, ps := range vp.GetPaths().Entries() {
				fmt.Printf("    %q -> [%s]\n", k, strings.Join(ps, ","))
			}
		}
	}
}
