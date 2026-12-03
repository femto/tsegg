// What test/scanner.egg must print, from the Go code it ports.
package main

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/scanner"
)

func scanAll(label string, src string, skipTrivia bool, lv core.LanguageVariant) {
	fmt.Printf("=== %s ===\n", label)
	s := scanner.NewScanner()
	s.SetSkipTrivia(skipTrivia)
	s.SetLanguageVariant(lv)
	s.SetOnError(func(msg *diagnostics.Message, start, length int, args ...any) {
		fmt.Printf("  ERR %d @%d+%d: %s\n", msg.Code(), start, length, msg.Localize(locale.Locale{}, args...))
	})
	s.SetText(src)
	for {
		tok := s.Scan()
		fmt.Printf("  %s [%d..%d] flags=%d text=%q val=%q\n",
			tok.String(), s.TokenStart(), s.TokenEnd(), int32(s.TokenFlags()), s.TokenText(), s.TokenValue())
		if tok == ast.KindEndOfFile {
			break
		}
	}
	for _, d := range s.CommentDirectives() {
		fmt.Printf("  DIR kind=%d [%d..%d]\n", int32(d.Kind), d.Loc.Pos(), d.Loc.End())
	}
}

func main() {
	scanAll("basic", `#!/usr/bin/env node
// @ts-expect-error test
/** @deprecated see {@link Foo} */
export const x: number = 1_000 + 0xFF + 0b1010 + 0o755 + 42n + 0b1010n + 0o755n + 0xFFn;
const s = "a\nb\x41\u0042\u{1F600}\uD83D\uDE00" + 'hi';
const id\u0031 = a?.b ?? c?.1;
#priv;
`, true, core.LanguageVariantStandard)

	scanAll("operators", `! != !== % %= & && &&= &= ( ) * *= ** **= + += ++ , - -= -- . ... / /= : ; < <= << <<= = == === => > ? ?. ?? ??= [ ] ^ ^= { | |= || ||= } ~ @`, true, core.LanguageVariantStandard)

	scanAll("errors", `0777 0888 0_1 1__2 1_ 1.5n 1e2n 123abc "unterm
"\01" "\8" "\xZZ" "\u{110000}" /* unclosed`, true, core.LanguageVariantStandard)

	scanAll("trivia", "  // hi\r\n/* a */ x", false, core.LanguageVariantStandard)

	fmt.Println("=== rescans ===")
	s := scanner.NewScanner()
	s.SetText("<< >>= >>>= >>> >= *= #a ?? `a${1}b${2}c` /ab[c/d]e/gi")
	fmt.Println("lt:", s.Scan().String(), "->", s.ReScanLessThanToken().String())
	s.Scan() // second <
	fmt.Println("gt1:", s.Scan().String(), "->", s.ReScanGreaterThanToken().String())
	fmt.Println("gt2:", s.Scan().String(), "->", s.ReScanGreaterThanToken().String())
	fmt.Println("gt3:", s.Scan().String(), "->", s.ReScanGreaterThanToken().String())
	fmt.Println("gt4:", s.Scan().String(), "->", s.ReScanGreaterThanToken().String())
	fmt.Println("ae:", s.Scan().String(), "->", s.ReScanAsteriskEqualsToken().String())
	s.Scan() // =
	fmt.Println("hash:", s.Scan().String(), "->", s.ReScanHashToken().String())
	s.Scan() // a
	fmt.Println("qq:", s.Scan().String(), "->", s.ReScanQuestionToken().String())
	s.Scan() // ?
	t1 := s.Scan()
	fmt.Printf("tpl1: %s val=%q\n", t1.String(), s.TokenValue())
	s.Scan() // 1
	s.Scan() // }
	t2 := s.ReScanTemplateToken(false)
	fmt.Printf("tpl2: %s val=%q\n", t2.String(), s.TokenValue())
	s.Scan() // 2
	s.Scan() // }
	t3 := s.ReScanTemplateToken(false)
	fmt.Printf("tpl3: %s val=%q\n", t3.String(), s.TokenValue())
	s.Scan() // /
	rx := s.ReScanSlashToken(false)
	fmt.Printf("rx: %s val=%q\n", rx.String(), s.TokenValue())

	fmt.Println("=== jsx ===")
	s.SetLanguageVariant(core.LanguageVariantJSX)
	s.SetText(`<my-el attr="a\nb">hello {x}</my-el>`)
	fmt.Println(s.Scan().String())
	s.Scan()
	fmt.Println(s.ScanJsxIdentifier().String(), s.TokenValue())
	fmt.Println(s.Scan().String(), s.TokenValue())
	fmt.Println(s.Scan().String())
	fmt.Println(s.ScanJsxAttributeValue().String(), s.TokenValue())
	fmt.Println(s.Scan().String())
	fmt.Println(s.ScanJsxToken().String(), s.TokenValue())
	fmt.Println(s.ScanJsxToken().String())
	fmt.Println(s.Scan().String(), s.TokenValue())
	fmt.Println(s.Scan().String())
	fmt.Println(s.ScanJsxToken().String())

	fmt.Println("=== helpers ===")
	fmt.Println("tok2str:", scanner.TokenToString(ast.KindConstKeyword), scanner.TokenToString(ast.KindEqualsGreaterThanToken))
	fmt.Println("str2tok:", scanner.StringToToken("const").String(), scanner.StringToToken("=>").String(), scanner.StringToToken("foo").String())
	fmt.Println("validId:", scanner.IsValidIdentifier("foo1"), scanner.IsValidIdentifier("1foo"), scanner.IsValidIdentifier("αβ"), scanner.IsValidIdentifier(""))
	fmt.Println("skip:", scanner.SkipTrivia("  // hi\n/*x*/abc", 0))
	fmt.Println("shebang:", scanner.GetShebang("#!/bin/sh\nx"))
}
