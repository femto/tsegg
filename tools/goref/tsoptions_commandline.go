// Reference output for test/tsoptions_commandline.egg: tsoptions.ParseCommandLine
// on each command line, printing the raw options, file names, errors and the
// resulting values of the compiler options the cases set.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/collections"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/tsoptions"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

func formatValue(v any) string {
	switch v := v.(type) {
	case nil:
		return "null"
	case bool:
		return fmt.Sprint(v)
	case string:
		return fmt.Sprintf("%q", v)
	case int:
		return fmt.Sprint(v)
	case float64:
		return fmt.Sprint(v)
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = formatValue(x)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case []string:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = fmt.Sprintf("%q", x)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *collections.OrderedMap[string, any]:
		var parts []string
		for k, x := range v.Entries() {
			parts = append(parts, fmt.Sprintf("%q: %s", k, formatValue(x)))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	default:
		// enum values
		return fmt.Sprintf("%d", v)
	}
}

func tristate(t core.Tristate) string {
	switch t {
	case core.TSTrue:
		return "true"
	case core.TSFalse:
		return "false"
	}
	return "unknown"
}

func main() {
	fs := vfstest.FromMap(map[string]string{
		"/home/proj/args.rsp": "--strict \"src/a b.ts\"\n  --outDir out\n",
		"/home/proj/bad.rsp":  "--noEmit \"unterminated",
	}, tspath.CaseSensitive)
	cases := [][]string{
		{"a.ts", "b.ts"},
		{"--target", "es2020", "--module", "NodeNext", "--strict", "--outDir", "dist", "src/index.ts"},
		{"-p", "tsconfig.json", "--noEmit", "false", "--declaration", "true", "x.ts"},
		{"--lib", "es2020,dom,esnext.array", "--types", "node,jest", "main.ts"},
		{"--target", "es3"},
		{"--lib", "es2020,nope"},
		{"--strcit", "--outdir", "o"},
		{"--incremental", "--verbose"},
		{"--build"},
		{"--maxNodeModuleJsDepth", "2", "--maxNodeModuleJsDepth", "x"},
		{"--outDir"},
		{"--paths", "x"},
		{"--rootDirs", "a,b/c", "--typeRoots", "./types"},
		{"--locale", "ja-jp", "--locale", "not a locale"},
		{"@args.rsp", "main.ts"},
		{"@bad.rsp", "@missing.rsp"},
		{"--outDir", "//server/share"},
		{"--target", "null", "--jsx", "react-jsx", "--newLine", "LF", "--moduleDetection", "force"},
		{"--customConditions", "browser,worker", "--moduleSuffixes", ".ios,,.native,"},
		{"--lib"},
		{"--customConditions", "--moduleSuffixes", ""},
		{"--maxNodeModuleJsDepth", "9007199254740993"},
		{"--maxNodeModuleJsDepth", "99999999999999999999"},
		{"--maxNodeModuleJsDepth", "-1"},
	}
	for _, args := range cases {
		fmt.Printf("=== %s\n", strings.Join(args, " "))
		parsed := tsoptions.ParseCommandLine(args, fs, "/home/proj")
		raw := parsed.Raw.(*collections.OrderedMap[string, any])
		for k, v := range raw.Entries() {
			fmt.Printf("raw %s = %s\n", k, formatValue(v))
		}
		for _, f := range parsed.FileNames() {
			fmt.Printf("file %s\n", f)
		}
		for _, e := range parsed.Errors {
			fmt.Printf("TS%d: %s\n", e.Code(), e.Localize(locale.Default))
		}
		o := parsed.CompilerOptions()
		fmt.Printf("target=%d module=%d moduleResolution=%d jsx=%d newLine=%d moduleDetection=%d strict=%s noEmit=%s declaration=%s outDir=%q project=%q locale=%q maxNodeModuleJsDepth=%v\n",
			o.Target, o.Module, o.ModuleResolution, o.Jsx, o.NewLine, o.ModuleDetection, tristate(o.Strict), tristate(o.NoEmit), tristate(o.Declaration), o.OutDir, o.Project, o.Locale, depth(o.MaxNodeModuleJsDepth))
		fmt.Printf("lib=%s types=%s rootDirs=%s typeRoots=%s customConditions=%s moduleSuffixes=%s incremental=%s\n", strs(o.Lib), strs(o.Types), dirs(o.RootDirs), dirs(o.TypeRoots), strs(o.CustomConditions), strs(o.ModuleSuffixes), tristate(o.Incremental))
	}
}

// A []string, or nil when it is unset.
func strs(v []string) string {
	if v == nil {
		return "nil"
	}
	return formatValue(v)
}

func depth(p *int) string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprint(*p)
}

func dirs(ds []tspath.RootedDirectoryPath) string {
	parts := make([]string, len(ds))
	for i, d := range ds {
		parts[i] = fmt.Sprintf("%q", string(d))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
