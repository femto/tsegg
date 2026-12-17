package main

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/printer"
)

func main() {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "variables and literals",
			src:  "const a = 1, b = \"hi\\n\\b\\f\\v\\u0007\\u2028\\u2029\", c = 'ok', d = 42n, r = /ab+/g;\nlet { x, y: z = 2 } = obj;\nvar [p, , ...rest] = arr;\nconst elided = [1, , 2];\nconst raw = `a\\`b\\\\c\\${d}`;\nconst t = `hello ${a + 1}!`;\n",
		},
		{
			name: "functions and expressions",
			src:  "export async function* gen(a, b = 1, ...rest) {\n    const f = (x) => x + 1;\n    const g = function named(u, v) {\n        return u ? v : - -a;\n    };\n    yield* rest;\n    return await f(a?.b?.[0]?.(new Foo(1, 2), import.meta.url));\n}\n",
		},
		{
			name: "control flow",
			src:  "function cf(n, items) {\n    if (n > 0) {\n        while (n > 0) {\n            n--;\n        }\n    } else if (n < 0) {\n        do {\n            n++;\n        } while (n < 0);\n    } else {\n        for (let i = 0; i < 3; i++) {\n            if (i === 1)\n                continue;\n        }\n    }\n    for (const k in items) {\n        switch (k) {\n            case \"a\":\n                break;\n            default:\n                throw new Error(k);\n        }\n    }\n    try {\n        return items;\n    } catch (e) {\n        return null;\n    } finally {\n        debugger;\n    }\n}\n",
		},
		{
			name: "classes",
			src:  "export class Child extends Base {\n    #secret = 1;\n    static {\n        console.log(\"init\");\n    }\n    constructor(x) {\n        super(x);\n        this.#secret = x;\n    }\n    get val() {\n        return this.#secret;\n    }\n    set val(v) {\n        this.#secret = v;\n    }\n    async run(a) {\n        return a;\n    }\n}\n",
		},
		{
			name: "modules",
			src:  "import \"side-effect\";\nimport def, { a, b as c } from \"./m.js\";\nimport * as ns from \"./ns.js\" with { type: \"json\" };\nexport * from \"./re.js\";\nexport * as rns from \"./re2.js\";\nexport { a, c as d } from \"./m.js\";\nexport default def;\n",
		},
	}

	p := printer.NewPrinter(printer.PrinterOptions{
		RemoveComments: true,
		NewLine:        core.NewLineKindLF,
	}, printer.PrintHandlers{}, nil)

	for _, tc := range cases {
		fmt.Printf("=== %s\n", tc.name)
		sf := parser.ParseSourceFile(ast.SourceFileParseOptions{
			FileName: "/test.js",
		}, tc.src, core.ScriptKindJS)
		out := p.EmitSourceFile(sf)
		fmt.Print(out)
	}
}
