// What test/tspath_path.egg must print, from the Go code it ports.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

var paths = []string{
	"", ".", "..", "/", "//", "\\", "a", "a/", "a//b", "./a", "../a", "a/./b", "a/../b", "a/b/..", "a/b/../..",
	"a/b/../../..", "/a/b/../../../c", "/a/./b/", "c:", "C:\\", "c:/a\\b/", "c:d", "//server", "//server/share/x",
	"\\\\server\\share", "file:///", "file:///c:", "file:///c:/x", "file://localhost/C%3A/y", "file:///c%3ad",
	"http://example.com", "http://example.com/a/b.ts", "^/untitled/ts-nul-authority/Untitled-1",
	"^/~ts-uri~/https/host/p", "^/~ts-uri~/https/host", "^/x", "/p/to/file.d.ts", "/p/to/file.ext/",
	"/p/to.ext/file", "x.TS", "dir/.hidden", "/a/b/./c/../d//e/", "./../x", "/../x", "...", "a/...",
	"/İstanbul/ẞig/ΣA", "/Ab\xffC", "/foo/K\u212a",
}

var exts = []string{".ts", ".d.ts", ".TS", "ext", ".js"}

func show(p string) {
	fmt.Printf("[%s]\n", p)
	fmt.Printf("  url=%v rooted=%v abs=%v enc=%d root=%d rel=%v extrel=%v dyn=%v trail=%v\n",
		tspath.IsUrl(p), tspath.IsRootedDiskPath(p), tspath.PathIsAbsolute(p), tspath.GetEncodedRootLength(p),
		tspath.GetRootLength(p), tspath.PathIsRelative(p), tspath.IsExternalModuleNameRelative(p),
		tspath.IsDynamicFileName(p), tspath.HasTrailingDirectorySeparator(p))
	fmt.Printf("  dir=%s base=%s ext=%s hasext=%v\n", tspath.GetDirectoryPath(p), tspath.GetBaseFileName(p),
		tspath.GetAnyExtensionFromPath(p, nil, tspath.CaseSensitive), tspath.HasExtension(p))
	fmt.Printf("  extci=%s extcs=%s longest=%s\n", tspath.GetAnyExtensionFromPath(p, exts, tspath.CaseInsensitive),
		tspath.GetAnyExtensionFromPath(p, exts, tspath.CaseSensitive), tspath.GetLongestExtensionFromPath(p, exts, tspath.CaseInsensitive))
	fmt.Printf("  norm=%s slashes=%s nonmod=%s lower=%s\n", tspath.NormalizePath(p), tspath.NormalizeSlashes(p),
		tspath.EnsurePathIsNonModuleName(p), tspath.ToFileNameLowerCase(p))
	fmt.Printf("  comps=%s\n", strings.Join(tspath.GetPathComponents(p), "|"))
	fmt.Printf("  ncomps=%s\n", strings.Join(tspath.GetNormalizedPathComponents(p, "/cur/dir"), "|"))
	fmt.Printf("  nabs=%s nabs0=%s\n", tspath.GetNormalizedAbsolutePath(p, "/cur/dir"), tspath.GetNormalizedAbsolutePath(p, ""))
	fmt.Printf("  resolve=%s resolve2=%s rnotrail=%s\n", tspath.ResolvePath("/base", p), tspath.ResolvePath(p),
		tspath.ResolvePathWithoutTrailingDirectorySeparator("/base", p, "x/"))
	fmt.Printf("  combine=%s combine0=%s\n", tspath.CombinePaths("a/b", p, "c"), tspath.CombinePaths(p))
	fmt.Printf("  conv=%s fromroot=%s\n", tspath.ConvertToRelativePath(p, "/a/b", tspath.CaseInsensitive),
		tspath.CaseSensitive.Canonicalize(p))
}

func pair(x, y string) {
	fmt.Printf("[%s] [%s]\n", x, y)
	fmt.Printf("  cmpci=%d cmpcs=%d cmprel=%d contci=%v contcs=%v sw=%v swcs=%v seps=%d\n",
		tspath.ComparePaths(x, y, tspath.CaseInsensitive), tspath.ComparePaths(x, y, tspath.CaseSensitive),
		tspath.ComparePathsRelativeTo(x, y, "/cur", tspath.CaseSensitive),
		tspath.ContainsPath(x, y, tspath.CaseInsensitive), tspath.ContainsPath(x, y, tspath.CaseSensitive),
		tspath.StartsWithDirectory(y, x, tspath.CaseInsensitive), tspath.StartsWithDirectory(y, x, tspath.CaseSensitive),
		tspath.CompareNumberOfDirectorySeparators(x, y))
	if (tspath.GetRootLength(x) > 0) == (tspath.GetRootLength(y) > 0) {
		fmt.Printf("  relci=%s relcs=%s relfile=%s\n", tspath.GetRelativePathFromDirectory(x, y, tspath.CaseInsensitive),
			tspath.GetRelativePathFromDirectory(x, y, tspath.CaseSensitive), tspath.GetRelativePathFromFile(x, y, tspath.CaseInsensitive))
		fmt.Printf("  resrel=%s\n", tspath.ResolveRelativePathFromDirectory(x, y, "/cur", tspath.CaseSensitive))
	}
	fmt.Printf("  url=%s nourl=%s resurl=%s\n", tspath.GetRelativePathToDirectoryOrUrl(x, y, true, tspath.CaseInsensitive),
		tspath.GetRelativePathToDirectoryOrUrl(x, y, false, tspath.CaseSensitive),
		tspath.ResolveRelativePathToDirectoryOrUrl(x, y, true, "/cur", tspath.CaseInsensitive))
	ci, okci := tspath.CaseInsensitive.TrimPrefix(y, x)
	cs, okcs := tspath.CaseSensitive.TrimPrefix(y, x)
	fmt.Printf("  trimci=%v,%s trimcs=%v,%s\n", okci, ci, okcs, cs)
}

func main() {
	for _, p := range paths {
		show(p)
	}
	pairs := [][2]string{
		{"/a/b", "/a/b/c"}, {"/A/B", "/a/b/c"}, {"/a/b/c", "/a/b"}, {"/a/b", "/a/x/y"}, {"/a/b", "/a/b"},
		{"/a/b/", "/a/b"}, {"/a/./b/../c", "/a/c/d"}, {"c:/a", "C:/a/b"}, {"c:/a", "d:/a"}, {"a/b", "a/c"},
		{"a", "b"}, {"/", "/x"}, {"", "/x"}, {"/x", ""}, {"/a/b", "a/b"}, {"/İ/x", "/i̇/x/y"}, {"/ß", "/ẞ/z"},
		{"file:///c:/a", "file:///c:/a/b"}, {"/a\\b", "/a/b/c"}, {"/a/..", "/b"}, {"/a/b/c", "/A/B/C/D"},
		{"/dir", "/dir2/x"}, {"/k", "/\u212a/x"},
	}
	for _, p := range pairs {
		pair(p[0], p[1])
	}
}
