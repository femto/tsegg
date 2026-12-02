// What test/diagnostics.egg must print, from the Go code it ports.
package main

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
)

func show(m *diagnostics.Message, args ...any) {
	fmt.Printf("%d %s %s: %s\n", m.Code(), m.Category().Name(), m.Key(), m.Localize(locale.Locale{}, args...))
}

func main() {
	show(diagnostics.Unterminated_string_literal)
	show(diagnostics.X_0_expected, ";")
	show(diagnostics.The_parser_expected_to_find_a_1_to_match_the_0_token_here, "{", "}")
	show(diagnostics.Asterisk_Slash_expected)
	show(diagnostics.X_0_expected, "a\xffb\xfe\xfdc")
	show(diagnostics.X_0_is_declared_but_its_value_is_never_read, "x")
	show(diagnostics.Cannot_find_name_0, "z")
}
