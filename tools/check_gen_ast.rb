# Checks src/ast/ast_generated.egg against the Go file it ports,
# tsc/internal/ast/ast_generated.go: every New* has the same parameters in
# the same order, and every ForEachChild visits the same fields in the same
# order.
#
#   ruby tools/check_gen_ast.rb      # after tools/ref.sh and tools/gen_ast.rb

require_relative "names"

ROOT = File.expand_path("..", __dir__)
go = File.read(File.join(ROOT, "ts-ref/tsc/internal/ast/ast_generated.go"), encoding: "UTF-8")
egg = File.read(File.join(ROOT, "src/ast/ast_generated.egg"), encoding: "UTF-8")
bad = []

go_new = go.scan(/^func \(f \*NodeFactory\) New(\w+)\((.*?)\) \*Node \{/).to_h do |n, ps|
  [Names.snake(n), ps.split(", ").map { |p| Names.snake(p.split(" ")[0]) }]
end
egg_new = egg.scan(/^    fn new_(\w+)\(inout self: AstStore, a: Allocator(?:, )?(.*?)\) NodeId \{/).to_h do |n, ps|
  [n, ps.split(", ").map { |p| p.split(":")[0].delete_suffix("_") }]
end
egg_new.delete("node")
(go_new.keys - egg_new.keys).each { |k| bad << "no new_#{k}" }
(egg_new.keys - go_new.keys).each { |k| bad << "new_#{k} is not in Go" }
go_new.each do |k, ps|
  e = egg_new[k] or next
  bad << "new_#{k}: Go #{ps.inspect}, Egg #{e.inspect}" if ps.map { |p| p.delete_suffix("_") } != e
end

go_visit = go.scan(/^func \(node \*(\w+)\) ForEachChild\(v Visitor\) bool \{\n(.*?)\n\}/m).to_h do |n, body|
  [Names.snake(n), body.include?("forEachChild_") ? :hand : body.scan(/node\.(\w+)/).flatten.map { |f| Names.snake(f) }]
end
egg_visit = egg.scan(/^    fn for_each_child_(\w+)\(self: AstStore, node: NodeId, v: fn\(NodeId\) bool\) bool \{\n(.*?)\n    \}/m).to_h do |n, body|
  [n, body.include?("hand.for_each_child_") ? :hand : body.scan(/d\.(\w+)/).flatten.map { |f| f.delete_suffix("_") }]
end
(go_visit.keys - egg_visit.keys).each { |k| bad << "no for_each_child_#{k}" }
(egg_visit.keys - go_visit.keys).each { |k| bad << "for_each_child_#{k} is not in Go" }
go_visit.each do |k, fs|
  e = egg_visit[k] or next
  bad << "for_each_child_#{k}: Go #{fs.inspect}, Egg #{e.inspect}" if fs != e
end

abort(bad.join("\n")) unless bad.empty?
puts "ast_generated.egg: #{egg_new.size} New*, #{egg_visit.size} ForEachChild, as in Go"
