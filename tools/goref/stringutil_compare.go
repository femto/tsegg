// What test/stringutil_compare.egg must print, from the Go code it ports.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/stringutil"
)

func show(a, b string) {
	fmt.Printf("%x %x eq=%v ci=%d cs=%d cits=%d esl=%d pre=%v suf=%v lower=%x\n", a, b, stringutil.EquateStringCaseInsensitive(a, b), stringutil.CompareStringsCaseInsensitive(a, b), stringutil.CompareStringsCaseSensitive(a, b), stringutil.CompareStringsCaseInsensitiveThenSensitive(a, b), stringutil.CompareStringsCaseInsensitiveEslintCompatible(a, b), stringutil.HasPrefix(a, b, false), stringutil.HasSuffix(a, b, false), strings.ToLower(a))
}

func main() {
	show("ABC", "abc")
	show("abc", "abd")
	show("", "x")
	show("x", "")
	show("", "")
	show("\u212a", "k")
	show("K", "\u212a")
	show("\u017f", "S")
	show("s", "\u017f")
	show("\u00df", "\u1e9e")
	show("\u03a3", "\u03c3")
	show("\u03c3", "\u03c2")
	show("\u0130", "i")
	show("I", "\u0131")
	show("a\xffb", "A\xffB")
	show("\xff", "\xfe")
	show("__String", "Foo")
	show("Hello, W\u00f6rld", "hello, w\u00d6RLD")
	show("abc", "ABCD")
	show("file:///C:/x", "FILE:///c:/X")
}
