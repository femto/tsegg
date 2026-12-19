# Writes src/tsoptions/declarations_generated.egg from
# tsc/internal/tsoptions/declarations_generated.go, which TypeScript's
# tools/scripts/tsc/generate-options.ts writes from its options model: the
# same option declarations, element options, enum maps and lib tables, in
# the same order, as data the Egg code indexes.
#
#   ruby tools/gen_options.rb      # after tools/ref.sh

require_relative "names"

ROOT = File.expand_path("..", __dir__)
SRC = File.join(ROOT, "ts-ref/tsc/internal/tsoptions/declarations_generated.go")
OUT = File.join(ROOT, "src/tsoptions/declarations_generated.egg")

GO = File.read(SRC)

def egg_str(s)
  out = +'"'
  s.each_byte do |b|
    out << case b
           when 0x22 then '\\"'
           when 0x5c then "\\\\"
           when 0x20..0x7e then b.chr
           else format("\\x%02x", b)
           end
  end
  out << '"'
end

# The text of `var name = ...{` through its closing brace at column 0.
def var_block(name)
  start = GO.index(/^var #{Regexp.escape(name)} = .*\{\n/) or abort "gen_options: no var #{name}"
  body_start = GO.index("\n", start) + 1
  body_end = GO.index(/^\}\)?\n/, body_start) or abort "gen_options: unterminated var #{name}"
  GO[body_start...body_end]
end

# The option literals of a []*CommandLineOption or map[string]*CommandLineOption
# body: each `{` ... `},` at one tab, as {field => go value}.
def option_literals(body)
  opts = []
  cur = nil
  body.each_line do |line|
    if line =~ /\A\t(?:"([^"]*)": )?\{\s*\z/
      cur = {}
      cur[:key] = $1 if $1
    elsif line =~ /\A\t\},?\s*\z/
      opts << cur
      cur = nil
    elsif cur && line =~ /\A\t\t(\w+):\s+(.*?),?\s*\z/
      cur[$1] = $2
    elsif cur.nil? && line =~ /\A\t&(\w+),\s*\z/
      opts << { :ref => Names.snake($1) }
    elsif cur.nil? && line.strip != ""
      abort "gen_options: unexpected line #{line.inspect}"
    end
  end
  opts
end

def diag(v)
  v =~ /\Adiagnostics\.(\w+)\z/ or abort "gen_options: not a message: #{v}"
  "dg.#{$1.upcase}"
end

def const_of(prefix, v, module_prefix)
  v =~ /\A#{prefix}(\w+)\z/ or abort "gen_options: not #{prefix}: #{v}"
  "#{module_prefix}#{Names.screaming(prefix)}_#{Names.screaming($1)}"
end

# The Egg CommandLineOption literal of one Go option literal.
def option_literal(o)
  known = %w[Name ShortName Kind PathKind IsFilePath IsTSConfigOnly IsCommandLineOnly Description
             DefaultValueDescription ShowInSimplifiedHelpView Category extraValidation minValue
             listPreserveFalsyValues]
  (o.keys - known - [:key]).each { |k| abort "gen_options: unknown field #{k}" }
  dv_kind = "clo.DEFAULT_VALUE_NONE"
  dv_bool = "false"
  dv_message = "0"
  dv_number = "0"
  dv_string = '""'
  if (dv = o["DefaultValueDescription"])
    case dv
    when "true", "false"
      dv_kind = "clo.DEFAULT_VALUE_BOOLEAN"
      dv_bool = dv
    when /\Adiagnostics\./
      dv_kind = "clo.DEFAULT_VALUE_MESSAGE"
      dv_message = diag(dv)
    when /\A-?\d+\z/
      dv_kind = "clo.DEFAULT_VALUE_NUMBER"
      dv_number = dv
    when /\A"(.*)"\z/
      dv_kind = "clo.DEFAULT_VALUE_STRING"
      dv_string = egg_str($1)
    when "core.TSUnknown"
      dv_kind = "clo.DEFAULT_VALUE_UNKNOWN"
    when "core.ScriptTargetLatestStandard"
      dv_kind = "clo.DEFAULT_VALUE_SCRIPT_TARGET_LATEST_STANDARD"
    else
      abort "gen_options: unknown DefaultValueDescription #{dv}"
    end
  end
  fields = {
    "name" => o["Name"],
    "short_name" => o["ShortName"] || '""',
    "kind" => const_of("CommandLineOptionType", o["Kind"], "clo."),
    "path_kind" => o["PathKind"] ? const_of("CommandLineOptionPathKind", o["PathKind"], "clo.") : "clo.COMMAND_LINE_OPTION_PATH_KIND_NONE",
    "is_file_path" => o["IsFilePath"] || "false",
    "is_tsconfig_only" => o["IsTSConfigOnly"] || "false",
    "is_command_line_only" => o["IsCommandLineOnly"] || "false",
    "description" => o["Description"] ? diag(o["Description"]) : "0",
    "default_value_kind" => dv_kind,
    "default_value_boolean" => dv_bool,
    "default_value_message" => dv_message,
    "default_value_number" => dv_number,
    "default_value_string" => dv_string,
    "show_in_simplified_help_view" => o["ShowInSimplifiedHelpView"] || "false",
    "category" => o["Category"] ? diag(o["Category"]) : "0",
    "extra_validation" => o["extraValidation"] ? "clo.EXTRA_VALIDATION_LOCALE" : "clo.EXTRA_VALIDATION_NONE",
    "min_value" => o["minValue"] || "0",
    "list_preserve_falsy_values" => o["listPreserveFalsyValues"] || "false",
  }
  abort "gen_options: option without a name" unless fields["name"]
  "clo.CommandLineOption{ " + fields.map { |k, v| ".#{k} = #{v}" }.join(", ") + " }"
end

def option_list(out, fn_name, const_name, body)
  out << "fn #{fn_name}(a: Allocator) Buf(clo.CommandLineOption) {\n"
  out << "    var b: Buf(clo.CommandLineOption) = .empty\n"
  option_literals(body).each do |o|
    out << (o[:ref] ? "    a.push(&b, #{o[:ref]}())\n" : "    a.push(&b, #{option_literal(o)})\n")
  end
  out << "    return b\n}\n\n"
  out << "const #{const_name} = comptime #{fn_name}(@comptimeAllocator())\n\n"
end

# The entries of an OrderedMap[string, any] of enum values.
def enum_entries(name)
  var_block(name).scan(/\{Key: "([^"]*)", Value: ([^}]+)\}/).map do |key, value|
    value = value.strip
    if value =~ /\A"(.*)"\z/
      [key, "0", egg_str($1)]
    else
      value =~ /\Acore\.(ModuleResolutionKind|ModuleKind|ScriptTarget|ModuleDetectionKind|JsxEmit|NewLineKind)(\w+)\z/ or
        abort "gen_options: unknown enum value #{value}"
      ["#{key}", "@as(i32, #{enum_const($1, $2)})", '""']
    end
  end
end

def enum_const(type, member)
  mod = { "ModuleResolutionKind" => "co.", "JsxEmit" => "co.", "ModuleDetectionKind" => "co.", "NewLineKind" => "co.",
          "ModuleKind" => "mk.", "ScriptTarget" => "st." }[type]
  # scripttarget.egg names ScriptTargetESNext SCRIPT_TARGET_ESNEXT.
  return "st.SCRIPT_TARGET_ESNEXT" if type == "ScriptTarget" && member == "ESNext"
  "#{mod}#{Names.screaming(type)}_#{Names.screaming(member)}"
end

out = +<<~HEAD
  // Code generated by tools/gen_options.rb from
  // tsc/internal/tsoptions/declarations_generated.go; DO NOT EDIT.
  //
  // The option declarations, list element options and enum maps of
  // tsc/internal/tsoptions/declarations_generated.go, as compile-time tables
  // (statics.egg); commandlineoption.egg and namemap.egg index them.
  uses alloc

  const clo = @import("commandlineoption.egg")
  const co = @import("../core/compileroptions.egg")
  const mk = @import("../core/modulekind.egg")
  const st = @import("../core/scripttarget.egg")
  const dg = @import("../diagnostics/diagnostics_generated.egg")
  const statics = @import("../statics.egg")

HEAD

option_list(out, "common_options_with_build_list", "COMMON_OPTIONS_WITH_BUILD", var_block("commonOptionsWithBuild"))
option_list(out, "options_for_compiler_list", "OPTIONS_FOR_COMPILER", var_block("optionsForCompiler"))
option_list(out, "type_acquisition_decls_list", "TYPE_ACQUISITION_DECLS", var_block("typeAcquisitionDecls"))
option_list(out, "command_line_option_elements_list", "COMMAND_LINE_OPTION_ELEMENTS", var_block("commandLineOptionElements"))
# The names of the list options the elements belong to (the Go map's keys),
# which differ from the elements' own names for customConditions and plugins.
element_keys = option_literals(var_block("commandLineOptionElements")).map { |o| egg_str(o.fetch(:key)) }
out << "const COMMAND_LINE_OPTION_ELEMENT_KEYS = comptime statics.strs(@comptimeAllocator(), [_]str{ #{element_keys.join(", ")} }[0..])\n\n"
option_list(out, "options_for_build_list", "OPTIONS_FOR_BUILD", var_block("OptionsForBuild"))

# TscBuildOption is a single literal.
tsc_build = GO[/^var TscBuildOption = CommandLineOption\{\n(.*?)^\}\n/m, 1] or abort "gen_options: no TscBuildOption"
tsc_fields = tsc_build.each_line.to_h { |l| l =~ /\A\t(\w+):\s+(.*?),?\s*\z/ ? [$1, $2] : abort("gen_options: #{l.inspect}") }
out << "fn tsc_build_option() clo.CommandLineOption {\n    return #{option_literal(tsc_fields)}\n}\n\n"

# Enum maps, keyed by option name as commandLineOptionEnumMap is.
enum_map_vars = var_block("commandLineOptionEnumMap").scan(/"(\w+)":\s+(\w+),/)
out << "fn enum_entries_list(a: Allocator) Buf(clo.EnumEntry) {\n"
out << "    var b: Buf(clo.EnumEntry) = .empty\n"
enum_map_vars.each do |option, var|
  enum_entries(var).each do |key, value, file|
    out << "    a.push(&b, clo.EnumEntry{ .option = #{egg_str(option)}, .key = #{egg_str(key)}, .value = #{value}, .file = #{file} })\n"
  end
end
out << "    return b\n}\n\n"
out << "const ENUM_ENTRIES = comptime enum_entries_list(@comptimeAllocator())\n\n"

# Deprecated enum keys, as option name and key pairs.
out << "fn deprecated_enum_keys_list(a: Allocator) Buf(clo.EnumEntry) {\n"
out << "    var b: Buf(clo.EnumEntry) = .empty\n"
var_block("commandLineOptionDeprecated").scan(/"(\w+)":\s+collections\.NewSetFromItems\(([^)]*)\)/).each do |option, items|
  items.scan(/"([^"]*)"/).flatten.each do |key|
    out << "    a.push(&b, clo.EnumEntry{ .option = #{egg_str(option)}, .key = #{egg_str(key)}, .value = 0, .file = \"\" })\n"
  end
end
out << "    return b\n}\n\n"
out << "const DEPRECATED_ENUM_KEYS = comptime deprecated_enum_keys_list(@comptimeAllocator())\n\n"

# The default lib file of each target.
out << "fn target_to_lib_list(a: Allocator) Buf(clo.EnumEntry) {\n"
out << "    var b: Buf(clo.EnumEntry) = .empty\n"
var_block("targetToLibMap").scan(/core\.ScriptTarget(\w+):\s+"([^"]*)"/).each do |member, file|
  out << "    a.push(&b, clo.EnumEntry{ .option = \"target\", .key = \"\", .value = @as(i32, #{enum_const("ScriptTarget", member)}), .file = #{egg_str(file)} })\n"
end
out << "    return b\n}\n\n"
out << "const TARGET_TO_LIB = comptime target_to_lib_list(@comptimeAllocator())\n"

Dir.mkdir(File.dirname(OUT)) unless Dir.exist?(File.dirname(OUT))
File.write(OUT, out)
puts "#{OUT.sub(ROOT + "/", "")}: #{out.lines.count} lines"

# CompilerOptions: the scalar fields of core/options_generated.go's struct,
# in its order, into the marked regions of src/core/compileroptions.egg (the
# list and map fields live in CompilerPathOptions there).
CORE_SRC = File.join(ROOT, "ts-ref/tsc/internal/core/options_generated.go")
CORE_OUT = File.join(ROOT, "src/core/compileroptions.egg")
core_go = File.read(CORE_SRC)
struct = core_go[/^type CompilerOptions struct \{\n(.*?)^\}\n/m, 1] or abort "gen_options: no CompilerOptions"
SCALAR_TYPES = {
  "Tristate" => ["ts.Tristate", "ts.TS_UNKNOWN"],
  "string" => ["str", '""'],
  "tspath.RootedDirectoryPath" => ["str", '""'],
  "tspath.RootedFilePath" => ["str", '""'],
  "tspath.RootedPath" => ["str", '""'],
  "tspath.SourceMapLocation" => ["str", '""'],
  "ModuleKind" => ["mk.ModuleKind", "mk.MODULE_KIND_NONE"],
  "ScriptTarget" => ["st.ScriptTarget", "st.SCRIPT_TARGET_NONE"],
  "ModuleResolutionKind" => ["ModuleResolutionKind", "MODULE_RESOLUTION_KIND_UNKNOWN"],
  "ModuleDetectionKind" => ["ModuleDetectionKind", "MODULE_DETECTION_KIND_NONE"],
  "NewLineKind" => ["NewLineKind", "NEW_LINE_KIND_NONE"],
  "JsxEmit" => ["JsxEmit", "JSX_EMIT_NONE"],
  "*int" => ["i64", "-1"], # -1 is Go's nil
}.freeze
fields = []
struct.each_line do |line|
  next unless line =~ /\A\t([A-Z]\w*)\s+(\S+)\s+`json:"/
  name, type = $1, $2
  next if type.start_with?("[]", "*collections.")
  egg_type, zero = SCALAR_TYPES.fetch(type) { abort "gen_options: unknown CompilerOptions field type #{type}" }
  fields << [Names.snake(name), egg_type, zero, type == "*int"]
end
width = fields.map { |f| f[0].length }.max
field_lines = fields.map { |n, t, _, ptr| "    #{n}: #{t}" + (ptr ? " // -1 when unset" : "") }.join("\n")
zero_lines = fields.map { |n, _, z, _| "        .#{n} = #{z}," }.join("\n")
core_egg = File.read(CORE_OUT)
core_egg = core_egg.sub(/(    \/\/ BEGIN fields generated by tools\/gen_options\.rb\n).*?(    \/\/ END fields generated by tools\/gen_options\.rb\n)/m) { "#{$1}#{field_lines}\n#{$2}" }
core_egg = core_egg.sub(/(        \/\/ BEGIN zero values generated by tools\/gen_options\.rb\n).*?(        \/\/ END zero values generated by tools\/gen_options\.rb\n)/m) { "#{$1}#{zero_lines}\n#{$2}" }
File.write(CORE_OUT, core_egg)
puts "#{CORE_OUT.sub(ROOT + "/", "")}: #{fields.length} CompilerOptions fields"

# parseCompilerOptions: tsoptions/options_generated.go's switch, as an Egg
# chain over the canonical option name. Scalar fields are CompilerOptions
# fields; list and map fields are CompilerPathOptions fields.
OPT_SRC = File.join(ROOT, "ts-ref/tsc/internal/tsoptions/options_generated.go")
OPT_OUT = File.join(ROOT, "src/tsoptions/options_generated.egg")
opt_go = File.read(OPT_SRC)
switch = opt_go[/^func parseCompilerOptions\(.*?\n\tswitch key \{\n(.*?)^\t\}\n/m, 1] or abort "gen_options: no parseCompilerOptions switch"
cases = switch.split(/^\tcase /).drop(1)
PATH_LISTS = {
  "customConditions" => "custom_conditions", "lib" => "lib", "moduleSuffixes" => "module_suffixes",
  "rootDirs" => "root_dirs", "typeRoots" => "type_roots", "types" => "types",
}.freeze
ENUM_TYPES = {
  "ModuleKind" => "mk.ModuleKind", "ScriptTarget" => "st.ScriptTarget", "ModuleResolutionKind" => "co.ModuleResolutionKind",
  "ModuleDetectionKind" => "co.ModuleDetectionKind", "NewLineKind" => "co.NewLineKind", "JsxEmit" => "co.JsxEmit",
}.freeze
opt_out = +<<~HEAD
  // Code generated by tools/gen_options.rb from
  // tsc/internal/tsoptions/options_generated.go; DO NOT EDIT.
  //
  // parseCompilerOptions: sets the option named key (its declared name) from
  // value, which convertJsonOption or the command line parser has checked.
  uses alloc

  const co = @import("../core/compileroptions.egg")
  const mk = @import("../core/modulekind.egg")
  const st = @import("../core/scripttarget.egg")
  const values = @import("values.egg")
  const ph = @import("parsinghelpers.egg")

  fn parse_compiler_options(a: Allocator, key: str, value: values.ValueId, store: values.ValueStore, inout options: co.CompilerOptions, inout path_options: co.CompilerPathOptions) bool {
HEAD
cases.each do |c|
  names = c[/\A((?:"\w+"(?:, )?)+):\n/, 1] or abort "gen_options: bad case #{c[0, 40].inspect}"
  names = names.scan(/"(\w+)"/).flatten
  name = names[0]
  body = c.sub(/\A[^\n]*\n/, "").sub(/\tdefault:\n\t\treturn false\n\z/, "")
  if (field = PATH_LISTS[name])
    stmt = "ph.set_string_list(a, &path_options.#{field}, store, value)"
    stmt += "\n        path_options.has_#{field} = true" if %w[type_roots types lib custom_conditions module_suffixes].include?(field)
  elsif name == "paths"
    stmt = "ph.set_paths(a, &path_options.paths, store, value)"
  elsif name == "plugins"
    stmt = "ph.set_plugin_names(a, &path_options.plugins, store, value)"
  elsif body =~ /\A\t\tallOptions\.(\w+) = (.*)\n\z/
    field, expr = Names.snake($1), $2
    rhs = case expr
          when "ParseTristate(value)" then "ph.parse_tristate(store, value)"
          when "ParseString(value)", "parseFileName(value)", "parseDirectoryName(value)", "parseFileOrDirectoryName(value)",
               "tspath.ToSourceMapLocation(ParseString(value))" then "ph.parse_string(store, value)"
          when "parseNumber(value)" then "ph.parse_number(store, value)"
          when /\AfloatOrInt32ToFlag\[core\.(\w+)\]\(value\)\z/ then "@as(#{ENUM_TYPES.fetch($1)}, ph.float_or_int32_to_flag(store, value))"
          else abort "gen_options: unknown parse #{expr}"
          end
    stmt = "options.#{field} = #{rhs}"
  else
    abort "gen_options: unknown case body for #{name}: #{body.inspect}"
  end
  cond = names.map { |n| "key == #{egg_str(n)}" }.join(" or ")
  opt_out << "    if (#{cond}) {\n        #{stmt}\n        return true\n    }\n"
end
opt_out << "    return false\n}\n"
File.write(OPT_OUT, opt_out)
puts "#{OPT_OUT.sub(ROOT + "/", "")}: #{cases.length} options"
