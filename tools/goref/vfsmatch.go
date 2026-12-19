// Reference output for test/vfsmatch.egg: vfsmatch.ReadDirectory and
// NewSpecMatcher over a small tree, case-sensitive and not, with a
// symlinked directory.
package main

import (
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfsmatch"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

var files = []string{
	"/proj/src/a.ts",
	"/proj/src/b.tsx",
	"/proj/src/c.d.ts",
	"/proj/src/Upper.TS",
	"/proj/src/sub/d.ts",
	"/proj/src/sub/deep/e.ts",
	"/proj/src/.hidden/f.ts",
	"/proj/src/.g.ts",
	"/proj/node_modules/pkg/index.ts",
	"/proj/src/jspm_packages/j.ts",
	"/proj/src/Bower_Components/b.ts",
	"/proj/src/Ünï/ÄBC.ts",
	"/proj/src/é/x.ts",
	"/proj/lib/h.min.js",
	"/proj/lib/i.js",
	"/proj/lib/j.MIN.JS",
	"/proj/test/k.spec.ts",
	"/other/l.ts",
}

type query struct {
	includes   []string
	excludes   []string
	extensions []string
	depth      int
}

func makeFS(cs tspath.CaseSensitivity) vfs.FS {
	m := map[string]*fstest.MapFile{}
	for _, f := range files {
		m[f] = &fstest.MapFile{Data: []byte("x")}
	}
	m["/proj/linked"] = vfstest.Symlink("/proj/src/sub")
	m["/proj/src/sub/loop"] = vfstest.Symlink("/proj/src")
	return vfstest.FromMap(m, cs)
}

func main() {
	ts := []string{".ts", ".tsx", ".d.ts"}
	queries := []query{
		{[]string{"src"}, nil, ts, vfsmatch.UnlimitedDepth},
		{[]string{"**/*"}, []string{"node_modules", "test"}, ts, vfsmatch.UnlimitedDepth},
		{[]string{"src/**/*.ts"}, []string{"src/sub"}, nil, vfsmatch.UnlimitedDepth},
		{[]string{"lib/*"}, nil, []string{".js"}, vfsmatch.UnlimitedDepth},
		{[]string{"lib/*.min.js"}, nil, []string{".js"}, vfsmatch.UnlimitedDepth},
		{[]string{"src/?.ts"}, nil, nil, vfsmatch.UnlimitedDepth},
		{[]string{"**/*"}, nil, ts, 2},
		{[]string{"SRC/*.TS"}, nil, nil, vfsmatch.UnlimitedDepth},
		{[]string{"../other/*.ts", "src/sub/*"}, nil, ts, vfsmatch.UnlimitedDepth},
		{[]string{"linked/**/*"}, nil, ts, vfsmatch.UnlimitedDepth},
		{[]string{"src/**"}, nil, nil, vfsmatch.UnlimitedDepth},
		{nil, []string{"src/**/*.d.ts", "**/node_modules"}, ts, vfsmatch.UnlimitedDepth},
		{[]string{"src/.hidden/*", "src/*/deep/*.ts"}, nil, nil, vfsmatch.UnlimitedDepth},
		{[]string{"src/ünï/äbc.ts"}, nil, nil, vfsmatch.UnlimitedDepth},
		{[]string{"src/?/*.ts"}, nil, nil, vfsmatch.UnlimitedDepth},
		{[]string{"src/*/*.ts"}, nil, nil, vfsmatch.UnlimitedDepth},
	}
	for _, cs := range []tspath.CaseSensitivity{tspath.CaseSensitive, tspath.CaseInsensitive} {
		fs := makeFS(cs)
		for _, q := range queries {
			fmt.Printf("=== %s include=%s exclude=%s ext=%s depth=%d\n", cs, strings.Join(q.includes, ","), strings.Join(q.excludes, ","), strings.Join(q.extensions, ","), depthOf(q.depth))
			for _, f := range vfsmatch.ReadDirectory(fs, "/proj", q.extensions, q.excludes, q.includes, q.depth) {
				fmt.Println(f)
			}
		}
		m := vfsmatch.NewSpecMatcher([]string{"src/**/*.ts", "lib/*.js"}, "/proj", vfsmatch.UsageFiles, cs)
		for _, p := range []string{"/proj/src/a.ts", "/proj/src/sub/d.ts", "/proj/SRC/A.TS", "/proj/lib/h.min.js", "/proj/lib/i.js", "/proj/src/node_modules/x.ts", "/proj/src/.h/x.ts"} {
			fmt.Printf("spec %s %d\n", p, m.MatchIndex(p))
		}
		e := vfsmatch.NewSpecMatcher([]string{"src", "**/*.spec.ts"}, "/proj", vfsmatch.UsageExclude, cs)
		for _, p := range []string{"/proj/src", "/proj/src/a.ts", "/proj/test/k.spec.ts", "/proj/lib/i.js"} {
			fmt.Printf("exclude %s %d\n", p, e.MatchIndex(p))
		}
	}
}

func depthOf(d int) int {
	if d == vfsmatch.UnlimitedDepth {
		return -1
	}
	return d
}
