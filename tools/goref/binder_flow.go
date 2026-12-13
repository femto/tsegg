// What test/binder_flow.egg must print, from the Go code it ports:
// control-flow graph nodes, edges, flags, and node reachability flags
// produced by binder.BindSourceFile.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/binder"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

type flowDumper struct {
	ids   map[*ast.FlowNode]int
	order []*ast.FlowNode
}

func (d *flowDumper) intern(fn *ast.FlowNode) int {
	if fn == nil {
		return 0
	}
	if id, ok := d.ids[fn]; ok {
		return id
	}
	id := len(d.order) + 1
	d.ids[fn] = id
	d.order = append(d.order, fn)
	if fn.Antecedent != nil {
		d.intern(fn.Antecedent)
	}
	for l := fn.Antecedents; l != nil; l = l.Next {
		d.intern(l.Flow)
	}
	if fn.Flags&ast.FlowFlagsReduceLabel != 0 {
		rl := fn.Node.AsFlowReduceLabelData()
		d.intern(rl.Target)
		for l := rl.Antecedents; l != nil; l = l.Next {
			d.intern(l.Flow)
		}
	}
	return id
}

func getReturnFlowNode(n *ast.Node) *ast.FlowNode {
	switch n.Kind {
	case ast.KindConstructor:
		return n.AsConstructorDeclaration().ReturnFlowNode
	case ast.KindFunctionDeclaration:
		return n.AsFunctionDeclaration().ReturnFlowNode
	case ast.KindFunctionExpression:
		return n.AsFunctionExpression().ReturnFlowNode
	case ast.KindClassStaticBlockDeclaration:
		return n.AsClassStaticBlockDeclaration().ReturnFlowNode
	}
	return nil
}

func getEndFlowNode(n *ast.Node) *ast.FlowNode {
	if bd := n.BodyData(); bd != nil {
		return bd.EndFlowNode
	}
	return nil
}

func (d *flowDumper) visit(n *ast.Node) {
	var parts []string
	if fd := n.FlowNodeData(); fd != nil && fd.FlowNode != nil {
		parts = append(parts, fmt.Sprintf("flow=F%d", d.intern(fd.FlowNode)))
	}
	if ef := getEndFlowNode(n); ef != nil {
		parts = append(parts, fmt.Sprintf("endFlow=F%d", d.intern(ef)))
	}
	if rf := getReturnFlowNode(n); rf != nil {
		parts = append(parts, fmt.Sprintf("retFlow=F%d", d.intern(rf)))
	}
	if n.Kind == ast.KindCaseClause || n.Kind == ast.KindDefaultClause {
		if ff := n.AsCaseOrDefaultClause().FallthroughFlowNode; ff != nil {
			parts = append(parts, fmt.Sprintf("fallthrough=F%d", d.intern(ff)))
		}
	}
	if n.Flags&ast.NodeFlagsUnreachable != 0 {
		parts = append(parts, "UNREACHABLE")
	}
	if n.Flags&ast.NodeFlagsHasImplicitReturn != 0 {
		parts = append(parts, "IMPLICIT_RETURN")
	}
	if n.Flags&ast.NodeFlagsHasExplicitReturn != 0 {
		parts = append(parts, "EXPLICIT_RETURN")
	}
	if len(parts) > 0 {
		fmt.Printf("  %s[%d,%d] %s\n", n.Kind.String(), n.Pos(), n.End(), strings.Join(parts, " "))
	}
	n.ForEachChild(func(c *ast.Node) bool {
		d.visit(c)
		return false
	})
}

func (d *flowDumper) dumpGraph() {
	for i, fn := range d.order {
		var parts []string
		parts = append(parts, fmt.Sprintf("flags=%d", fn.Flags))
		if fn.Flags&ast.FlowFlagsSwitchClause != 0 {
			sc := fn.Node.AsFlowSwitchClauseData()
			parts = append(parts, fmt.Sprintf("switch=%s[%d,%d] clauses=[%d,%d)", sc.SwitchStatement.Kind.String(), sc.SwitchStatement.Pos(), sc.SwitchStatement.End(), sc.ClauseStart, sc.ClauseEnd))
		} else if fn.Flags&ast.FlowFlagsReduceLabel != 0 {
			rl := fn.Node.AsFlowReduceLabelData()
			var ants []string
			for l := rl.Antecedents; l != nil; l = l.Next {
				ants = append(ants, fmt.Sprintf("F%d", d.ids[l.Flow]))
			}
			parts = append(parts, fmt.Sprintf("reduce=F%d[%s]", d.ids[rl.Target], strings.Join(ants, ",")))
		} else if fn.Node != nil {
			parts = append(parts, fmt.Sprintf("node=%s[%d,%d]", fn.Node.Kind.String(), fn.Node.Pos(), fn.Node.End()))
		}
		if fn.Antecedent != nil {
			parts = append(parts, fmt.Sprintf("ant=F%d", d.ids[fn.Antecedent]))
		}
		if fn.Antecedents != nil {
			var ants []string
			for l := fn.Antecedents; l != nil; l = l.Next {
				ants = append(ants, fmt.Sprintf("F%d", d.ids[l.Flow]))
			}
			parts = append(parts, fmt.Sprintf("ants=[%s]", strings.Join(ants, ",")))
		}
		fmt.Printf("  F%d: %s\n", i+1, strings.Join(parts, " "))
	}
}

type flowCase struct {
	name string
	text string
}

func main() {
	cases := []flowCase{
		{
			name: "if logical ternary negation",
			text: "function f(x: any, y: any) {\n  if (x && !y) { return x; } else { y = 1; }\n  const z = x || y ? x : (y ?? 2);\n  return z;\n}\n",
		},
		{
			name: "loops labels break continue unreachable",
			text: "function loops(a: any, b: any) {\n  outer: while (a) {\n    if (b) break outer;\n    continue outer;\n    const dead = 1;\n  }\n  do { a = 1; } while (b);\n  for (let i = 0; i < 10; i++) { a = i; }\n  for (const k in a) { b = k; }\n  for (const v of b) { a = v; }\n  for ([a = 1] of b) { a; }\n  unused: { a = 2; }\n}\n",
		},
		{
			name: "switch fallthrough and no default",
			text: "function sw(x: number) {\n  switch (x) {\n    case 1:\n    case 2:\n      x = 10;\n    case 3:\n      return x;\n  }\n  return x;\n}\n",
		},
		{
			name: "try catch finally and iife",
			text: "function tcf(x: any) {\n  try {\n    x = 1;\n    if (x) return x;\n  } catch (e) {\n    x = 2;\n  } finally {\n    x = 3;\n  }\n  const r = (() => { x = 4; return x; })();\n  return r;\n}\nclass C {\n  x: number;\n  constructor() { this.x = 1; }\n  static { const s = 1; }\n}\n",
		},
		{
			name: "mutations optional chain destructuring calls initializers",
			text: "declare function assert(v: any): asserts v;\nfunction mut(a: any, obj: any, arr: number[], p = (a = 1)) {\n  assert(a);\n  arr[0] = 1;\n  arr.push(2);\n  a ??= 3;\n  delete obj.k;\n  [a, obj.k] = [1, 2];\n  ({ k: a = 5 } = obj);\n  const v = obj?.a?.b;\n  return v;\n}\n",
		},
	}

	for _, tc := range cases {
		fmt.Printf("=== %s\n", tc.name)
		opts := ast.SourceFileParseOptions{FileName: tspath.RootedFilePath("/flow.ts")}
		file := parser.ParseSourceFile(opts, tc.text, core.ScriptKindTS)
		binder.BindSourceFile(file)
		d := &flowDumper{ids: make(map[*ast.FlowNode]int)}
		d.visit(file.AsNode())
		d.dumpGraph()
	}
}
