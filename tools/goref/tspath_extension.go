// What test/tspath_extension.egg must print, from the Go code it ports:
// tspath/extension.go, RootedFilePath.AnyExtension of rooted_path.go, the
// script kinds of core.go and the Tristate methods of tristate.go.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

var paths = []string{
	"", "a", "a.ts", "a.TS", "a.tsx", "a.d.ts", "a.d.mts", "a.d.cts", "a.mts", "a.cts", "a.js", "a.JSX", "a.mjs",
	"a.cjs", "a.json", "a.d.json.ts", "a.d.css.ts", "dir/x.d.ts", "dir\\x.d.ts", "x.tsbuildinfo", "x.ext", "x.", ".ts",
	"/p/file.d.x.ts", "/p.d.ts/file", "/p/file.D.TS", "a.d.ts.map", "/p/a.min.js", "c:/x/y.Mjs",
}

func main() {
	for _, p := range paths {
		fmt.Printf("[%s]\n", p)
		fmt.Printf("  isTs=%v rm=%s rmAny=%s try=%s ts=%s hasTs=%v hasImpl=%v hasJs=%v hasJson=%v decl=%v\n",
			tspath.ExtensionIsTs(p), tspath.RemoveFileExtension(p), tspath.RemoveAnyFileExtension(p), tspath.TryGetExtensionFromPath(p),
			tspath.TryExtractTSExtension(p), tspath.HasTSFileExtension(p), tspath.HasImplementationTSFileExtension(p),
			tspath.HasJSFileExtension(p), tspath.HasJSONFileExtension(p), tspath.IsDeclarationFileName(p))
		fmt.Printf("  declExt=%s emit=%s oneOf=%v isOneOf=%v\n", tspath.GetDeclarationFileExtension(p), tspath.GetDeclarationEmitExtensionForPath(p),
			tspath.FileExtensionIsOneOf(p, tspath.SupportedJSExtensionsFlat), tspath.ExtensionIsOneOf(p, tspath.SupportedTSExtensionsFlat))
		fmt.Printf("  chg=%s chgNone=%s chgNoDot=%s chgAny=%s full=%s fullNone=%s fullNoDot=%s\n",
			tspath.ChangeExtension(p, ".js"), tspath.ChangeExtension(p, ""), tspath.ChangeExtension(p, "map"),
			tspath.ChangeAnyExtension(p, ".x", []string{".ext", "TS"}, tspath.CaseInsensitive),
			tspath.ChangeFullExtension(p, ".js"), tspath.ChangeFullExtension(p, ""), tspath.ChangeFullExtension(p, "js"))
		fmt.Printf("  orig=%s\n", strings.Join(tspath.GetPossibleOriginalInputExtensionForExtension(p), "|"))
		f := tspath.RootedFilePath(p)
		k := core.GetScriptKindFromFileName(f)
		fmt.Printf("  kind=%d ensure=%d default=%s anyExt=%s\n", k, core.EnsureScriptKindFromFileName(f), core.GetDefaultExtensionForScriptKind(k), f.AnyExtension(nil, tspath.CaseSensitive))
	}
	for _, t := range []core.Tristate{core.TSUnknown, core.TSFalse, core.TSTrue} {
		fmt.Printf("%d %v %v %v %v %v %d %d\n", t, t.IsTrue(), t.IsTrueOrUnknown(), t.IsFalse(), t.IsFalseOrUnknown(), t.IsUnknown(), t.DefaultIfUnknown(core.TSTrue), core.BoolToTristate(t == core.TSTrue))
	}
}
