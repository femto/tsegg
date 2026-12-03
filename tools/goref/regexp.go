// What test/regexp.egg must print, from the Go code it ports.
package main

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/scanner"
)

func check(target core.ScriptTarget, pattern string) {
	s := scanner.NewScanner()
	s.SetScriptTarget(target)
	fmt.Printf("RE [%d] %s\n", int32(target), pattern)
	s.SetOnError(func(msg *diagnostics.Message, start, length int, args ...any) {
		fmt.Printf("  ERR %d @%d+%d: %s\n", msg.Code(), start, length, msg.Localize(locale.Locale{}, args...))
	})
	s.SetText(pattern)
	s.Scan()
	tok := s.ReScanSlashToken(true)
	fmt.Printf("  %s val=%s\n", tok.String(), s.TokenValue())
}

func main() {
	latest := core.ScriptTargetLatest
	// Valid & invalid flags + version gating
	check(latest, `/abc/gimsuyd`)
	check(latest, `/abc/z`)
	check(latest, `/abc/gg`)
	check(latest, `/abc/uv`)
	check(core.ScriptTargetES2017, `/abc/s`)
	check(core.ScriptTargetES2021, `/abc/d`)
	check(core.ScriptTargetES2023, `/abc/v`)

	// Quantifiers, groups, backreferences
	check(latest, `/+a/`)
	check(latest, `/a{3,1}/`)
	check(latest, `/a{,2}/u`)
	check(latest, `/(?<a>x)(?<a>y)/`)
	check(latest, `/(?:(?<a>x)|(?<a>y))/`)
	check(core.ScriptTargetES2024, `/(?:(?<a>x)|(?<a>y))/`)
	check(core.ScriptTargetES2017, `/(?<a>x)/`)
	check(latest, `/(?<foo>x)\k<fo>/`)
	check(latest, `/\2/`)
	check(latest, `/(a)\2/`)

	// Pattern modifiers (ES2025)
	check(latest, `/(?i-m:abc)/`)
	check(latest, `/(?-:abc)/`)
	check(latest, `/(?g:abc)/`)
	check(core.ScriptTargetES2024, `/(?i:abc)/`)

	// Character classes & ranges
	check(latest, `/[z-a]/`)
	check(latest, `/[\d-a]/u`)
	check(latest, `/[a-z]/`)

	// Unicode property escapes & spelling suggestions
	check(latest, `/\p{Letter}/u`)
	check(latest, `/\p{Script=Greek}/u`)
	check(latest, `/\p{Leter}/u`)
	check(latest, `/\p{Scipt=Greek}/u`)
	check(latest, `/\p{Script=Grek1}/u`)
	check(latest, `/\p{Letter}/`)
	check(latest, `/\p{Basic_Emoji}/u`)
	check(latest, `/\p{Basic_Emoji}/v`)
	check(latest, `/\P{Basic_Emoji}/v`)

	// Unicode Sets (v-mode)
	check(latest, `/[\p{ASCII}--[0-9]]/v`)
	check(latest, `/[\p{ASCII}&&\p{Decimal_Number}]/v`)
	check(latest, `/[a--b&&c]/v`)
	check(latest, `/[&&]/v`)
	check(latest, `/[\q{ab|cd}]/v`)
	check(latest, `/[^\q{ab|cd}]/v`)
	check(latest, `/[!!]/v`)
}
