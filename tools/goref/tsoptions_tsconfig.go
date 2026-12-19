// Reference output for test/tsoptions_tsconfig.egg: tsoptions.GetParsedCommandLineOfConfigFile
// on each config, printing the errors (with their file and range), the file
// names, project references and the options the configs set.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/tsoptions"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

func tristate(t core.Tristate) string {
	switch t {
	case core.TSTrue:
		return "true"
	case core.TSFalse:
		return "false"
	}
	return "unknown"
}

func strs(v []string) string {
	if v == nil {
		return "nil"
	}
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = fmt.Sprintf("%q", x)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func dirs(ds []tspath.RootedDirectoryPath) string {
	if ds == nil {
		return "nil"
	}
	parts := make([]string, len(ds))
	for i, d := range ds {
		parts[i] = fmt.Sprintf("%q", string(d))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func main() {
	fs := vfstest.FromMap(map[string]string{
		"/p1/tsconfig.json": "{\n  // comment\n  \"compilerOptions\": {\n    \"target\": \"es2020\",\n    \"module\": \"NodeNext\",\n    \"strict\": true,\n    \"outDir\": \"./dist\",\n    \"lib\": [\"es2020\", \"dom\"],\n  },\n  \"include\": [\"src\"]\n}\n",
		"/p1/src/a.ts": "x",
		"/p1/src/b.tsx": "x",
		"/p1/src/c.d.ts": "x",
		"/p1/src/d.js": "x",
		"/p1/dist/out.ts": "x",
		"/p1/other.ts": "x",
		"/p2/tsconfig.json": "{\n  \"compilerOptions\": {\n    \"strcit\": true,\n    \"target\": 5,\n    \"module\": \"bogus\",\n    \"outDir\": null,\n    \"noEmit\": \"yes\",\n    \"lib\": [\"es2020\", \"nope\"],\n    \"help\": true,\n    \"Strict\": true\n  },\n  \"strict\": true,\n  \"excludes\": [\"x\"],\n  \"typeAcquisition\": { \"enabel\": true },\n  \"compileOnSave\": true\n}\n",
		"/p2/a.ts": "x",
		"/p3/tsconfig.json": "{\n  \"extends\": \"./configs/base\",\n  \"compilerOptions\": { \"strict\": false, \"declaration\": true }\n}\n",
		"/p3/configs/base.json": "{\n  \"extends\": \"./root.json\",\n  \"compilerOptions\": { \"strict\": true, \"outDir\": \"../out\", \"target\": \"es2022\" },\n  \"include\": [\"../src2\"],\n  \"compileOnSave\": true\n}\n",
		"/p3/configs/root.json": "{\n  \"compilerOptions\": { \"noEmit\": true, \"module\": \"commonjs\", \"declaration\": false }\n}\n",
		"/p3/src2/x.ts": "x",
		"/p3/src2/y.ts": "x",
		"/p3/z.ts": "x",
		"/p4/tsconfig.json": "{ \"extends\": \"./a.json\", \"compilerOptions\": { \"outDir\": null }, \"files\": [\"m.ts\"] }\n",
		"/p4/a.json": "{ \"extends\": \"./b.json\", \"compilerOptions\": { \"outDir\": \"out\" } }\n",
		"/p4/b.json": "{ \"extends\": \"./a.json\" }\n",
		"/p4/m.ts": "x",
		"/p5/tsconfig.json": "{\n  \"files\": [],\n  \"references\": [\n    { \"path\": \"../p1\" },\n    { \"path\": 3 },\n    { \"path\": \"\" },\n    { \"path\": \"../p3\", \"circular\": \"yes\" },\n    \"bad\"\n  ]\n}\n",
		"/p6/tsconfig.json": "{\n  \"files\": []\n}\n",
		"/p7/tsconfig.json": "{\n  \"include\": [\"src/**\", \"src/**/../x\", \"nothing/*.ts\"],\n  \"exclude\": [\"<b>\"]\n}\n",
		"/p8/tsconfig.json": "{\n  \"compilerOptions\": { \"allowJs\": true, \"resolveJsonModule\": true },\n  \"files\": [\"main.ts\", \"./main.ts\", \"extra/e.ts\"],\n  \"include\": [\"lib/**/*\", \"data/*.json\"]\n}\n",
		"/p8/main.ts": "x",
		"/p8/extra/e.ts": "x",
		"/p8/lib/a.ts": "x",
		"/p8/lib/a.js": "x",
		"/p8/lib/a.d.ts": "x",
		"/p8/lib/b.js": "x",
		"/p8/lib/b.d.ts": "x",
		"/p8/lib/c.jsx": "x",
		"/p8/lib/c.tsx": "x",
		"/p8/data/d.json": "{}",
		"/p8/lib/e.json": "{}",
		"/p9/tsconfig.json": "{\n  \"extends\": \"./base.json\",\n  \"compilerOptions\": { \"rootDir\": \"${configDir}/src\" }\n}\n",
		"/p9/base.json": "{\n  \"compilerOptions\": {\n    \"outDir\": \"${configDir}/dist\",\n    \"paths\": { \"@app/*\": [\"${configDir}/src/app/*\", \"./vendor/*\"] },\n    \"typeRoots\": [\"${configDir}/types\", \"./types\"]\n  },\n  \"include\": [\"${configDir}/src\"]\n}\n",
		"/p9/src/i.ts": "x",
		"/p10/tsconfig.json": "{ \"extends\": [\"./missing\", \"../p1/tsconfig.json\", \"\"], \"files\": [\"a.ts\"] }\n",
		"/p10/a.ts": "x",
		"/p11/tsconfig.json": "[ { \"compilerOptions\": { \"strict\": true } } ]\n",
		"/p11/a.ts": "x",
		"/p12/tsconfig.json": "{ \"compilerOptions\": { \"strict\": true, } \"include\": [] ",
		"/p13/jsconfig.json": "{ \"compilerOptions\": { \"noEmit\": false } }\n",
		"/p13/a.js": "x",
		"/p13/b.ts": "x",
		"/p14/tsconfig.json": "{ \"extends\": \"./empty.json\", \"compilerOptions\": { \"strict\": true } }\n",
		"/p14/empty.json": "",
		"/p14/a.ts": "x",
	}, tspath.CaseSensitive)
	for _, config := range []string{"/p1/tsconfig.json", "/p2/tsconfig.json", "/p3/tsconfig.json", "/p4/tsconfig.json", "/p5/tsconfig.json", "/p6/tsconfig.json", "/p7/tsconfig.json", "/p8/tsconfig.json", "/p9/tsconfig.json", "/p10/tsconfig.json", "/p11/tsconfig.json", "/p12/tsconfig.json", "/p13/jsconfig.json", "/p14/tsconfig.json", "/nope/tsconfig.json"} {
		fmt.Printf("=== %s\n", config)
		parsed, errs := tsoptions.GetParsedCommandLineOfConfigFile(tspath.RootedFilePath(config), &core.CompilerOptions{}, nil, fs, nil)
		for _, e := range errs {
			fmt.Printf("TS%d: %s\n", e.Code(), e.Localize(locale.Default))
		}
		if parsed == nil {
			continue
		}
		for _, e := range parsed.Errors {
			where := ""
			if e.File() != nil {
				where = fmt.Sprintf(" %s(%d,%d)", e.File().FileName(), e.Pos(), e.End())
			}
			fmt.Printf("TS%d%s: %s\n", e.Code(), where, e.Localize(locale.Default))
		}
		for _, f := range parsed.FileNames() {
			fmt.Printf("file %s\n", f)
		}
		for _, r := range parsed.ProjectReferences() {
			fmt.Printf("reference %s\n", r.Path)
		}
		o := parsed.CompilerOptions()
		fmt.Printf("target=%d module=%d strict=%s noEmit=%s declaration=%s allowJs=%s skipLibCheck=%s outDir=%q rootDir=%q maxNodeModuleJsDepth=%v\n",
			o.Target, o.Module, tristate(o.Strict), tristate(o.NoEmit), tristate(o.Declaration), tristate(o.AllowJs), tristate(o.SkipLibCheck), o.OutDir, o.RootDir, depth(o.MaxNodeModuleJsDepth))
		var paths []string
		if o.Paths != nil {
			for k, v := range o.Paths.Entries() {
				paths = append(paths, fmt.Sprintf("%q: %s", k, strs(v)))
			}
		}
		fmt.Printf("lib=%s typeRoots=%s paths={%s} pathsBasePath=%q configFilePath=%q compileOnSave=%v\n", strs(o.Lib), dirs(o.TypeRoots), strings.Join(paths, ", "), o.PathsBasePath, o.ConfigFilePath, parsed.CompileOnSave != nil && *parsed.CompileOnSave)
	}
}

func depth(p *int) string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprint(*p)
}
