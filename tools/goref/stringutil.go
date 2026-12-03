// What test/stringutil.egg must print, from the Go code it ports.
package main

import (
	"fmt"
	"unicode/utf8"

	"github.com/microsoft/TypeScript/tsc/internal/stringutil"
)

func checkRange(name string, pred func(rune) bool) {
	var count int64
	var hash uint64 = 14695981039346656037
	for r := rune(0); r <= 0x10FFFF; r++ {
		if pred(r) {
			count++
			hash ^= uint64(r)
			hash *= 1099511628211
		}
	}
	fmt.Printf("%s: count=%d hash=%d\n", name, count, hash)
}

func showHex(label string, s string) {
	fmt.Printf("%s:", label)
	for i := 0; i < len(s); i++ {
		fmt.Printf(" %02x", s[i])
	}
	fmt.Println()
}

func main() {
	checkRange("id_start", stringutil.IsUnicodeIdentifierStart)
	checkRange("id_part", stringutil.IsUnicodeIdentifierPart)
	checkRange("ws_like", stringutil.IsWhiteSpaceLike)
	checkRange("ws_single", stringutil.IsWhiteSpaceSingleLine)
	checkRange("line_break", stringutil.IsLineBreak)
	checkRange("digit", stringutil.IsDigit)
	checkRange("octal", stringutil.IsOctalDigit)
	checkRange("hex", stringutil.IsHexDigit)
	checkRange("ascii_letter", stringutil.IsASCIILetter)
	checkRange("high_surr", stringutil.IsHighSurrogate)
	checkRange("low_surr", stringutil.IsLowSurrogate)
	checkRange("surr", stringutil.IsSurrogate)

	for _, cp := range []rune{0, 0xFFFF, 0x10000, 0x1F600, 0x2A6D6, 0x10FFFF, 0x110000} {
		h, l := stringutil.CodePointToSurrogatePair(cp)
		back := stringutil.SurrogatePairToCodePoint(h, l)
		fmt.Printf("pair %d -> %d %d -> %d\n", cp, h, l, back)
	}
	fmt.Printf("bad_pair %d %d\n",
		stringutil.SurrogatePairToCodePoint(0xDC00, 0xD800),
		stringutil.SurrogatePairToCodePoint(0xD800, 0xD800),
	)

	for _, r := range []rune{'A', 0x00E9, 0x2028, 0xD83D, 0xDE00, 0x1F600, -1, 0x110000} {
		enc := stringutil.EncodeJSStringRune(r)
		dec, sz := stringutil.DecodeJSStringRune(enc)
		showHex(fmt.Sprintf("enc %d dec=%d sz=%d", r, dec, sz), enc)
	}

	for _, raw := range []string{"", "\x80", "\xC2", "\xE2\x82", "\xF0\x9F\x98", "\xC0\xAF", "\xE0\x80\xAF", "\xF4\x90\x80\x80", "\xED\xA0\x80"} {
		r1, sz1 := utf8.DecodeRuneInString(raw)
		r2, sz2 := stringutil.DecodeJSStringRune(raw)
		r3, sz3 := utf8.DecodeLastRuneInString(raw)
		fmt.Printf("invalid utf8=%d,%d js=%d,%d last=%d,%d\n", r1, sz1, r2, sz2, r3, sz3)
	}
	for _, s := range []string{"A", "aé", "a€", "a😀", "a\x80"} {
		r, sz := utf8.DecodeLastRuneInString(s)
		fmt.Printf("last %d,%d\n", r, sz)
	}

	hi := stringutil.EncodeJSStringRune(0xD83D)
	lo := stringutil.EncodeJSStringRune(0xDE00)
	showHex("combine pair", stringutil.CombineSurrogatePairs("a"+hi+lo+"b"))
	showHex("combine lone_hi", stringutil.CombineSurrogatePairs("a"+hi+"b"))
	showHex("combine lone_lo", stringutil.CombineSurrogatePairs("a"+lo+"b"))
	showHex("combine hi_hi_lo", stringutil.CombineSurrogatePairs(hi+hi+lo))
	showHex("combine plain", stringutil.CombineSurrogatePairs("hello"))

	fmt.Printf("uri: %s\n", stringutil.EncodeURI("https://example.com/a b?x=1&y=中文#z"))
	fmt.Printf("bom_utf8: %q\n", stringutil.RemoveByteOrderMark("\xEF\xBB\xBFhello"))
	fmt.Printf("bom_utf16be: %q\n", stringutil.RemoveByteOrderMark("\xFE\xFFhello"))
	fmt.Printf("bom_utf16le: %q\n", stringutil.RemoveByteOrderMark("\xFF\xFEhello"))
	showHex("bom_trunc_fe", stringutil.RemoveByteOrderMark("\xFE"))
	showHex("bom_trunc_ff", stringutil.RemoveByteOrderMark("\xFF"))
	showHex("bom_trunc_ef", stringutil.RemoveByteOrderMark("\xEF\xBB"))
	fmt.Printf("bom_none: %q\n", stringutil.RemoveByteOrderMark("hello"))
	showHex("add_bom", stringutil.AddUTF8ByteOrderMark("hi"))
	showHex("add_bom_dup", stringutil.AddUTF8ByteOrderMark("\xEF\xBB\xBFhi"))
	fmt.Printf("strip: %s|%s|%s|%s|%s\n",
		stringutil.StripQuotes(`"abc"`),
		stringutil.StripQuotes(`'abc'`),
		stringutil.StripQuotes("`abc`"),
		stringutil.StripQuotes(`"abc'`),
		stringutil.StripQuotes(`"`),
	)
	fmt.Printf("trunc: %s|%s|%s\n",
		stringutil.TruncateByRunes("a中文b", 2),
		stringutil.TruncateByRunes("a中文b", 4),
		stringutil.TruncateByRunes("a中文b", 0),
	)
}
